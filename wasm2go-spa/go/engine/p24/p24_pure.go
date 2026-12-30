package p24

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p23"
	"unsafe"
)

func Fn44(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var c, cn, co, cp, cq, cr, cs, ct, cu, A, V, cv, cw, cx, cy, cz int64
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP int64
	var cQ, cR, W, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int64
	var c5, c6, X, c7, c8, c9, Y, da, db, dc, dd, de, Z, df, dg, dh int64
	var di, dj, dk, q, aa, ab, r, s, dl, dm, dn, do, dp, dq, ac, ad int64
	var ae, af, dr, ds, ag, dt, du, dv, dw, dx, dy, ah, ai, dz, aj, dA int64
	var dB, ak, dC, dD, dE, al, dF, dG, dH, dI, dJ, am, an, dK, dL, ao int64
	var dM, dN, dO, ap, dP, dQ, dR, dS, dT, aq, dU, dV, ar, t, dW, dX int64
	var dY, dZ, d0, d1, d2, d3, u, d4, e, as, at, au, av, d5, d6, d7 int64
	var d8, d9, aw, ea, eb, ec, ed, ee, ef, eg, ax, ay, eh, ei, ej, az int64
	var ek, aA, aB, el, em, aC, aD, en, eo, ep, eq, er, es, aE, et, eu int64
	var aF, v, aG, aH, aI, ev, ew, ex, ey, aJ, ez, eA, eB, eC, eD, eE int64
	var eF, eG, aK, eH, eI, aL, w, aM, eJ, eK, aN, aO, eL, eM, aP, eN int64
	var eO, aQ, x, aR, eP, eQ, eR, eS, eT, eU, aS, eV, aT, eW, eX, eY int64
	var eZ, e0, e1, e2, e3, e4, aU, aV, e5, e6, e7, e8, e9, aW, aX, aY int64
	var fa, fb, aZ, a0, fc, fd, a1, a2, fe, ff, fg, fh, fi, fj, fk, fl int64
	var fm, fn, a3 int64
	var fo, b, B, d, C, fp, fq, fr, a4, fs, ft, fu, fv, fw, fx, fy int32
	var fz, a5, a6, a7, a8, fA, fB, fC, a9, fD, D, fE, fF, fG, E, fH int32
	var fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, ba, bb, bc, fU int32
	var fV, fW, bd, be, bf, fX, bg, fY, fZ, f0, bh, bi, bj, f1, F, bk int32
	var f2, bl, G, f3, f4, f5, bm, f6, f7, f8, bn, bo, bp, f9, ga, gb int32
	var bq, br, bs, gc, gd, bt, bu, ge, bv, gf, gg, bw, bx, gh, gi, gj int32
	var gk, gl, gm, gn, by, bz, bA, gp, gq, gr, gs, bB, gt, bC, bD, gu int32
	var gv, gw, gx, gy, bE, gz, bF, bG, gA, bH, bI, gB, gC, gD, gE int32
	var H, bJ, I, gF, bK, bL, i, bM, J, bN, j, gG, gH, bO, bP, K float64
	var gI, y, bQ, bR, bS, k, bT, L, bU, l, bV, N, bW, bX, bY, bZ float64
	var gJ, gK, n, b0, O, b1, gL, gM, o, b2, P, b3, p, b4, Q, b5 float64
	var gN, f, b6, R, b7, b8, gO, b9, ca, gP, g, cb, S, cc, cd, ce float64
	var cf, gQ, h, cg, T, ch, ci, gR, gS, gT, gU, cj, gV, ck, cl, z float64
	var U, cm float64
	_ = fH
	c = 0
	fo = m.G0
	b = fo - 2224
	m.G0 = b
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
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	d = B + l1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3920)))
	H = *(*float64)(unsafe.Add(a, uint32(d)+3912))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = base.I64_extend_i32_u(C) & 255
	if 1 < uint32((C+-1)&255) {
		goto C
	}
	bJ = float64(0)
	if base.F64_gt(H, bJ)|base.F64_lt(H, bJ) == 1 {
		goto j
	}
c:
	gE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gE == 0 {
		goto D
	}
	fm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fn
E:
	m.G0 = b + 2224
	return
j:
	cp = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cs
	Fn736(m, b+2208, b+1632)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cu
	Fn753(m, b+2144, l1, b+1616)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	a4 = base.I32_trunc_sat_f64_u(I)
	A = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2152)))
	if A != 7 {
		goto k
	}
	if a4 != 0 {
		goto k
	}
	V = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[1]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = V
	gF = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = gF
	cv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cD
	Fn373(m, b+2208, l1, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cH
	Fn376(m, b+2208, l1, b+16, b)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	goto c
C:
	if C&255 == 0 {
		goto c
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = co
	fp = Fn2487(m, b+1648)
	a = m.M
	if fp == 0 {
		goto c
	}
	goto j
a:
	return
k:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cR
	Fn178(m, b+1888, l1, b+1600, b+1584, b+1568, b+1552, b+1536)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	if 1 < uint64(W+-1) {
		goto F
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	bL = float64(0)
	if base.F64_gt(bK, bL)|base.F64_lt(bK, bL) == 1 {
		goto l
	}
m:
	c0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = c3
	Fn376(m, b+2208, l1, b+1456, b+1440)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if c4 == 1 {
		a5 = l5
		goto G
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = c6
	Fn1001(m, b+2208, b+1424)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	a5 = b + 2208
G:
	i = *(*float64)(unsafe.Add(a, uint32(a5)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto H
	}
	a7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
I:
	j = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 1
	a8 = a7 & 4
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(a8)
	if a8 == 0 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = j
	X = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[3]))))
	gG = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = X
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = c9
	Fn1696(m, b+1872, b+1408, b+1392)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = -4616189618054758400
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = Y
	da = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	if da != Y {
		goto K
	}
	gH = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	a9 = base.F64_gt(gH, float64(-1))
L:
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(a9)
J:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	if 1 < uint64(Z+-1) {
		goto M
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	bP = float64(0)
	if base.F64_gt(bO, bP)|base.F64_lt(bO, bP) == 1 {
		goto n
	}
o:
	a1 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = a1
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = a2
	fe = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	fj = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a2
	fk = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fl
	Fn373(m, b+2208, l1, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	goto c
l:
	cU = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cV
	Fn2612(m, b+2128, b+1504, 82496, 1180088)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cZ
	Fn1693(m, b+2208, b+1488, b+1472)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	goto c
F:
	if W == 0 {
		goto m
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cT
	fv = Fn2487(m, b+1520)
	a = m.M
	if fv == 0 {
		goto m
	}
	goto l
H:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		a6 = 0
		goto N
	}
	bM = float64(4.294967296e+09)
	J = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), bM)), i)
	if base.F64_lt(J, float64(0)) != 0 {
		goto O
	}
	bN = J
P:
	a6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bN))
N:
	a7 = a6
	goto I
O:
	bN = base.F64_add(J, bM)
	goto P
K:
	db = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = de
	fB = Fn2606(m, b+1376, b+1360)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	a9 = base.B2i32(fB == -1)
	goto L
n:
	if A != 7 {
		goto Q
	}
	if a4 == 0 {
		U = I
		goto p
	}
Q:
	K = I
	D = base.B2i32(A == 7)
q:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = di
	Fn154(m, b+2080, l1, b+1328)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b)+2088))
	if fF != 7 {
		goto R
	}
	gI = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	if base.I32_trunc_sat_f64_u(gI) == 0 {
		goto b
	}
R:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dk
	Fn2612(m, b+2112, b+1312, 87784, 1180160)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	q = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	if q != 1 {
		goto S
	}
	if base.F64_eq(y, float64(3)) != 0 {
		goto r
	}
	if base.F64_eq(y, float64(31)) != 0 {
		goto d
	}
	if base.F64_eq(y, float64(13)) != 0 {
		goto d
	}
b:
	eP = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eS
	Fn736(m, b+2208, b+368)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eU
	Fn753(m, b+2192, l1, b+352)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = aS
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = eV
	if base.I32_wrap_i64(aS) == 7 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 0
s:
	ck = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	cl = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	if aV != 1 {
		goto U
	}
	if aU != 1 {
		goto e
	}
	if base.F64_eq(ck, cl) != 0 {
		goto g
	}
e:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = e9
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aW
	aX = aW & 4294967295
	aY = 7
	bH = base.B2i32(aX == aY)
	z = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if aX != aY {
		K = z
		D = bH
		goto q
	}
	if base.I32_trunc_sat_f64_u(z) != 0 {
		K = z
		D = bH
		goto q
	}
	U = z
p:
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 2
	bI = base.I32_trunc_sat_f64_u(U)
	if bI != 0 {
		goto V
	}
	cm = float64(0)
W:
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = cm
	if bI == 0 {
		goto c
	}
X:
	fa = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fb
	Fn2612(m, b+2208, b+224, 82496, 1180808)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aZ
	fc = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fd
	Fn1693(m, b+2208, b+208, b+192)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	goto c
M:
	if Z == 0 {
		goto o
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dg
	fD = Fn2487(m, b+1344)
	a = m.M
	if fD == 0 {
		goto o
	}
	goto n
Y:
	if D&1 != 0 {
		U = K
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4607182418800017408
	goto X
h:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eG
	Fn699(m, b+2208, l1, b+496)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = j
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2544)))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aK
	cf = *(*float64)(unsafe.Add(a, uint32(d)+2536))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = cf
	if aK == 1 {
		h = cf
		goto Z
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eI
	Fn1001(m, b+2208, b+480)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	gQ = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	h = gQ
Z:
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto aa
	}
	bz = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 2
	bA = bz & 6
	if bA != 0 {
		goto ac
	}
	ci = float64(1)
ad:
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = ci
	if bA != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = j
	aL = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aL
	gR = *(*float64)(unsafe.Add(a, uint32(d)+2328))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aL
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = j
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = w
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2336)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aM
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eJ
	Fn1693(m, b+1904, b+464, b+448)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	if eK != 1 {
		goto ae
	}
	gS = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	gq = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+3552)) = uint8(gq)
	*(*float64)(unsafe.Add(a, uint32(d)+3544)) = base.F64_add(gS, float64(500))
t:
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aQ
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = x
	aR = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aR
	Fn91(m, b+2208, l1, b+400, b+384)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	goto b
u:
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2544)))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aE
	ca = *(*float64)(unsafe.Add(a, uint32(d)+2536))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = ca
	if aE == 1 {
		g = ca
		goto af
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eu
	Fn1001(m, b+2192, b+1168)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	gP = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	g = gP
af:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto ag
	}
	bx = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
ah:
	if bx&6 != 0 {
		goto ai
	}
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aF
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = v
	aG = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aG
	Fn91(m, b+2160, l1, b+1152, b+1136)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
ai:
	aH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aH
	aI = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aI
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aH
	Fn428(m, b+2208, b+1120, b+1104)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ey
	Fn2612(m, b+2208, b+1088, 87824, 1179656)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	if 1 < uint64(aJ+-1) {
		goto aj
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	ce = float64(0)
	if base.F64_gt(cd, ce)|base.F64_lt(cd, ce) == 1 {
		goto v
	}
	goto b
w:
	aC = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = aC
	aD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aD
	en = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aD
	Fn696(m, b+2208, l1, b+1216, b+1200, b+1184)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = es
	goto u
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 2
	gO = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	bv = base.I32_trunc_sat_f64_u(gO)
	if bv != 0 {
		goto al
	}
	b9 = float64(0)
am:
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = b9
	if bv == 0 {
		goto u
	}
	goto w
r:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dq
	Fn2612(m, b+2096, b+1024, 87856, 1180232)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ac
	Fn2612(m, b+2208, b+1008, 69792, 1180304)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ae
	Fn2612(m, b+2064, b+992, 87936, 1180376)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ds
	Fn2612(m, b+2048, b+976, 94072, 1180448)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if 1 < uint64(ag+-1) {
		goto an
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	bR = float64(0)
	if base.F64_gt(bQ, bR)|base.F64_lt(bQ, bR) == 1 {
		goto x
	}
	goto b
d:
	aa = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = aa
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ab
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = r
	s = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = s
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aa
	Fn367(m, b+2176, l1, b+1296, b+1280, b+1264, b+1248)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = do
	Fn681(m, b+2000, l1, b+1232)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+2008))
	if fK == 7 {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = 4607182418800017408
	goto w
S:
	E = base.I32_trunc_sat_f64_u(y)
	fH = base.B2i32(base.I32_wrap_i64(q) != 1)
	if base.I32_wrap_i64(q) != 1 {
		goto ao
	}
	if E == 3 {
		goto r
	}
ao:
	if base.I32_wrap_i64(q) != 1 {
		goto ap
	}
	if E == 31 {
		goto d
	}
ap:
	if base.I32_wrap_i64(q) != 1 {
		goto b
	}
	if E != 13 {
		goto b
	}
	goto d
x:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dw
	Fn2612(m, b+2016, b+944, 87720, 1180520)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dy
	Fn409(m, b+2032, b+928)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	if ah != 1 {
		goto aq
	}
	if base.F64_eq(bS, float64(0)) != 0 {
		goto b
	}
aq:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ai
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dz
	if base.I32_wrap_i64(ai) == 0 {
		goto ar
	}
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aj
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dB
	ak = 4680764485709856768
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aj
	Fn1139(m, b+1984, b+912, b+896, 639743193)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if dC == 1 {
		ba = b + 1984
		goto as
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dE
	Fn1001(m, b+2192, b+880)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	ba = b + 2192
as:
	k = *(*float64)(unsafe.Add(a, uint32(ba)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto at
	}
	bc = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
au:
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_s(bc | 2)
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = al
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = al
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dH
	Fn1531(m, b+2208, b+864, 87720, b+848, 1180592, 1)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = dJ
	am = 4680962947558670336
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = am
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = an
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dL
	Fn1139(m, b+2208, b+832, b+816, -30831259)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ao
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dM
	if ao == 1 {
		bd = b + 1984
		goto av
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dO
	Fn1001(m, b+2192, b+800)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	bd = b + 2192
av:
	l = *(*float64)(unsafe.Add(a, uint32(bd)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto aw
	}
	bf = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
ax:
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_s(bf | 2)
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ap
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ap
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dR
	Fn1531(m, b+2208, b+784, 90608, b+768, 1180664, 1)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = dT
	bX = bS
	bg = base.B2i32(ah == 1)
ay:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	if 1 < uint64(aq+-1) {
		goto az
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	bZ = float64(0)
	if base.F64_gt(bY, bZ)|base.F64_lt(bY, bZ) == 1 {
		goto y
	}
	goto h
an:
	if ag == 0 {
		goto b
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = du
	fP = Fn2487(m, b+960)
	a = m.M
	if fP == 0 {
		goto b
	}
	goto x
ar:
	Fn2501(m, 42, 67560)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		bb = 0
		goto aA
	}
	bT = float64(4.294967296e+09)
	L = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), bT)), k)
	if base.F64_lt(L, float64(0)) != 0 {
		goto aB
	}
	bU = L
aC:
	bb = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bU))
aA:
	bc = bb
	goto au
aB:
	bU = base.F64_add(L, bT)
	goto aC
aw:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		be = 0
		goto aD
	}
	bV = float64(4.294967296e+09)
	N = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), bV)), l)
	if base.F64_lt(N, float64(0)) != 0 {
		goto aE
	}
	bW = N
aF:
	be = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bW))
aD:
	bf = be
	goto ax
aE:
	bW = base.F64_add(N, bV)
	goto aF
y:
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = j
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(d)+640)))
	gJ = *(*float64)(unsafe.Add(a, uint32(d)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = gJ
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = t
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dY
	Fn1682(m, b+1968, b+736, b+720, b+704)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	if dZ == 1 {
		bh = b + 1968
		goto aG
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d1
	Fn1001(m, b+2208, b+688)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	bh = b + 2208
aG:
	gK = *(*float64)(unsafe.Add(a, uint32(bh)))
	n = base.F64_sub(float64(31), gK)
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto aH
	}
	bj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
aI:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d3
	Fn2612(m, b+2208, b+672, 90632, 1180736)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = u
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = d4
	F = int32(1) << (uint(bj) % 32)
	bk = base.I32_wrap_i64(u)
	if bk == 72 {
		goto aJ
	}
	if bk != 0 {
		goto aK
	}
	Fn2501(m, 42, 67560)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	if aq == 0 {
		goto h
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dV
	fY = Fn2487(m, b+752)
	a = m.M
	if fY == 0 {
		goto h
	}
	goto y
aH:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		bi = 0
		goto aL
	}
	b0 = float64(4.294967296e+09)
	O = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), b0)), n)
	if base.F64_lt(O, float64(0)) != 0 {
		goto aM
	}
	b1 = O
aN:
	bi = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b1))
aL:
	bj = bi
	goto aI
aM:
	b1 = base.F64_add(O, b0)
	goto aN
z:
	if bg&1 != 0 {
		f = bX
		goto aO
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = em
	Fn1001(m, b+2208, b+512)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	gN = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	f = gN
aO:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto aP
	}
	bu = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
aQ:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 1
	b8 = base.F64_convert_i32_s(bu & int32(int64(F)^int64(int32(-1))))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = b8
	bX = b8
	bg = 1
	goto ay
f:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ay
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = eh
	if ay == 1 {
		bq = b + 1952
		goto aR
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ej
	Fn1001(m, b+2208, b+656)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	bq = b + 2208
aR:
	p = *(*float64)(unsafe.Add(a, uint32(bq)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto aS
	}
	bs = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
aT:
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_s(int32(int64(bs) | int64(F)))
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = az
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ek
	Fn2578(m, bl, 1, b+640)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aA
	goto z
i:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = ax
	goto f
aK:
	if u == 0 {
		goto A
	}
	if u != 7 {
		goto aU
	}
	gM = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	if base.I32_trunc_sat_f64_u(gM) == 0 {
		goto A
	}
aU:
	as = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = as
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = at
	Fn1041(m, b+2208, b+624)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = av
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = au
	Fn1121(m, b+1952, b+608, b+592)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	if d7 == 1 {
		bn = b + 1952
		goto aV
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d9
	Fn1001(m, b+2192, b+576)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	bn = b + 2192
aV:
	o = *(*float64)(unsafe.Add(a, uint32(bn)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto aW
	}
	bp = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
aX:
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_s(int32(int64(bp) | int64(F)))
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aw
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aw
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ee
	Fn1126(m, b+2208, b+560, b+544, b+528)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = eg
	goto z
aJ:
	gL = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	bl = base.I32_trunc_sat_f64_u(gL)
	G = B + bl
	f3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(f3) < 2 {
		goto i
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(f4) <= 1 {
		goto i
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	e = *(*int64)(unsafe.Add(a, uint32(B+f5)+8))
	if e == 0 {
		goto i
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+2208)) = e
		goto f
	}
	if e&4398046511104 != 0 {
		bm = b + 2208
		*(*int64)(unsafe.Add(a, uint32(bm)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bm))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto f
A:
	Fn2501(m, 42, 96544)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		bo = 0
		goto aY
	}
	b2 = float64(4.294967296e+09)
	P = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), b2)), o)
	if base.F64_lt(P, float64(0)) != 0 {
		goto aZ
	}
	b3 = P
a0:
	bo = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b3))
aY:
	bp = bo
	goto aX
aZ:
	b3 = base.F64_add(P, b2)
	goto a0
aS:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		br = 0
		goto a1
	}
	b4 = float64(4.294967296e+09)
	Q = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), b4)), p)
	if base.F64_lt(Q, float64(0)) != 0 {
		goto a2
	}
	b5 = Q
a3:
	br = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b5))
a1:
	bs = br
	goto aT
a2:
	b5 = base.F64_add(Q, b4)
	goto a3
aP:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		bt = 0
		goto a4
	}
	b6 = float64(4.294967296e+09)
	R = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), b6)), f)
	if base.F64_lt(R, float64(0)) != 0 {
		goto a5
	}
	b7 = R
a6:
	bt = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b7))
a4:
	bu = bt
	goto aQ
a5:
	b7 = base.F64_add(R, b6)
	goto a6
al:
	b9 = float64(1)
	goto am
ag:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		bw = 0
		goto a7
	}
	cb = float64(4.294967296e+09)
	S = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), cb)), g)
	if base.F64_lt(S, float64(0)) != 0 {
		goto a8
	}
	cc = S
a9:
	bw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cc))
a7:
	bx = bw
	goto ah
a8:
	cc = base.F64_add(S, cb)
	goto a9
v:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eE
	Fn428(m, b+2192, b+1056, b+1040)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	goto b
aj:
	if aJ == 0 {
		goto b
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eA
	gk = Fn2487(m, b+1072)
	a = m.M
	if gk == 0 {
		goto b
	}
	goto v
aa:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		by = 0
		goto ba
	}
	cg = float64(4.294967296e+09)
	T = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), cg)), h)
	if base.F64_lt(T, float64(0)) != 0 {
		goto bb
	}
	ch = T
bc:
	by = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ch))
ba:
	bz = by
	goto ab
bb:
	ch = base.F64_add(T, cg)
	goto bc
ac:
	ci = float64(0)
	goto ad
ae:
	aN = 4647503709213818880
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aN
	aO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aO
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aO
	Fn1501(m, b+2208, b+432, b+416)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	gT = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*uint8)(unsafe.Add(a, uint32(d)+3552)) = uint8(aP)
	*(*float64)(unsafe.Add(a, uint32(d)+3544)) = gT
	if uint32(base.I32_wrap_i64(aP)) < 3 {
		goto t
	}
	gs = 0
	bB = *(*int32)(unsafe.Add(a, _consts[5]))
	if bB == gs {
		goto B
	}
	if uint32(l1) < uint32(bB) {
		goto bd
	}
	gt = *(*int32)(unsafe.Add(a, _consts[6]))
	bC = int32(uint32(l1) >> 5)
	bD = gt + bC&134217472 + bC&224
	eN = *(*int64)(unsafe.Add(a, uint32(bD)))
	eO = *(*int64)(unsafe.Add(a, uint32(bD)+16))
	if eN&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(eO^-1) == 0 {
		goto B
	}
bd:
	gu = *(*int32)(unsafe.Add(a, _consts[7]))
	gv = 1
	*(*uint8)(unsafe.Add(a, uint32(gu+int32(uint32(l1)>>9)))) = uint8(gv)
B:
	goto t
T:
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 2
	gU = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	bE = base.I32_trunc_sat_f64_u(gU)
	if bE != 0 {
		goto be
	}
	cj = float64(1)
bf:
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = cj
	if bE != 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = j
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[1]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = aT
	gV = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = gV
	eW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aT
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e4
	Fn373(m, b+2208, l1, b+336, b+320, b+304, b+288, b+272)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	goto s
be:
	cj = float64(0)
	goto bf
g:
	goto Y
U:
	bF = base.I32_wrap_i64(aU)
	bG = base.I32_wrap_i64(aV)
	if bG&-129 != 67 {
		goto bg
	}
	if bF&-129 == 67 {
		goto bh
	}
bg:
	if bG != bF {
		goto e
	}
	if base.I32_trunc_sat_f64_u(ck) != base.I32_trunc_sat_f64_u(cl) {
		goto e
	}
	goto g
bh:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e8
	gA = Fn2594(m, b+256, b+240)
	a = m.M
	if gA != 0 {
		goto g
	}
	goto e
V:
	cm = float64(1)
	goto W
D:
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
	*(*int64)(unsafe.Add(a, uint32(l0))) = a3
	goto E
}
func Fn49(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, bs, bt, t, bu, bv, bw, bx, by, bz, u, bA, bB, bC, bD, bE int64
	var v, bF, bG, bH, bI, bJ, w, bK, bL, x, y, bM, bN, z, A, bO int64
	var bP, B, C, D, bQ, bR, E, bS, bT, F, G, bU, bV, H, I, bW int64
	var bX, J, K, bY, bZ, L, N, O, b0, b1, b2, b3, b4, b5, b6, b7 int64
	var b8, b9, ca, cb, cc, cd, ce, P, Q, cf, cg, ch, ci, cj, R, S int64
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, T, cy int64
	var cz, U, V, cA, cB, W, X, Y, cC, cD, Z, aa, cE, cF, ab, cG int64
	var cH, ac, ad, ae, cI, cJ, af, cK, cL, ag, ah, ai, cM, cN, cO, cP int64
	var cQ, cR, cS, aj, ak, cT, cU, al, am, cV, cW, cX, cY, cZ, c0, an int64
	var c1, c2, ao, ap, aq, c3, c4, ar, as, c5, c6, at, c7, c8, au, av int64
	var aw, c9, da, ax, db, dc, ay, az, dd, de, aA, df, dg, dh, di, dj int64
	var h, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy int64
	var dz, aB, aC, dA, aD, dB, dC, dD, dE, dF, dG, dH, dI, dJ, aE, aF int64
	var dK, dL, dM, dN, aG, dO, dP, dQ, aH, aI, dR, dS, dT, dU, dV, dW int64
	var aJ, aK, dX, dY, aL, aM, dZ, d0, d1, d2, d3, d4, d5, d6, aN, aO int64
	var d7, d8, d9, aP, aQ, ea, eb, ec, ed, ee, ef, aR, aS, aT, eg, eh int64
	var aU, aV, ei, ej, ek, el, em, en, p, eo, aW, aX, ep, eq, er, es int64
	var et, eu, aY, aZ, a0, ev, ew, ex, ey, ez, eA, q, eB, eC, eD, eE int64
	var eF, eG, eH, eI, g, a1, eJ, eK, eL, a2 int64
	var eM, a, eN, eO, eP, k, e, eQ, eR, i, d, eS, eT, eU, a3, eV int32
	var eW, eX, eY, eZ, e0, a4, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa int32
	var fb, fc, fd, fe, a5, ff, fg, fh, a6, fi, fj, fk, fl, fm, a7, fn int32
	var fo, fp, fq, a8, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC int32
	var fD, fE, fF, fG, r, a9, j, ba, s, fH, fI, fJ, bb, fK, fL, fM int32
	var fN, fO, fP, fQ, l, fR, fS, fT, bc, bd, fU, fV, fW, fX, fY, fZ int32
	var be, bf, f0, f1, bg, f2, f3, f4, bh, f5, f6, bi, f7, f8, f9, ga int32
	var gb, o, gc, n, bj, gd, ge int32
	var gf, gg, gh, gi, gj, gk, gl, gm, gn, bk, f, bl, gp, bm, gq, bn float64
	var gr, bo, bp, gs, gt, bq, br, gu, gv, gw, gx, gy float64
	c = 0
	eM = m.G0
	a = eM - 2784
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = c
	bs = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = bt
	Fn2612(m, a+2768, a+1952, 87856, 1379024)
	b = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = t
	gf = *(*float64)(unsafe.Add(b, uint32(a)+2768))
	*(*float64)(unsafe.Add(b, uint32(a)+2720)) = gf
	bu = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = bv
	Fn2612(m, a+2768, a+1936, 68448, 1379096)
	b = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bw
	gg = *(*float64)(unsafe.Add(b, uint32(a)+2768))
	*(*float64)(unsafe.Add(b, uint32(a)+2704)) = gg
	bx = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = by
	Fn2612(m, a+2768, a+1920, 87976, 1379168)
	b = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	gh = *(*float64)(unsafe.Add(b, uint32(a)+2768))
	bz = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	e = k + l1
	u = int64(*(*uint8)(unsafe.Add(b, uint32(e)+688)))
	gi = *(*float64)(unsafe.Add(b, uint32(e)+680))
	*(*float64)(unsafe.Add(b, uint32(a)+2672)) = gi
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = bz
	*(*float64)(unsafe.Add(b, uint32(a)+2688)) = gh
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = u
	bA = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = u
	bC = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = bE
	Fn1685(m, a+2768, a+1904, a+1888, a+1872)
	b = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	v = int64(*(*uint8)(unsafe.Add(b, uint32(e)+704)))
	gj = *(*float64)(unsafe.Add(b, uint32(e)+696))
	*(*float64)(unsafe.Add(b, uint32(a)+2672)) = gj
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = v
	bF = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = v
	bH = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = bJ
	Fn1685(m, a+2768, a+1856, a+1840, a+1824)
	b = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(a)+2712))
	if i|128 != 195 {
		goto b
	}
	gk = *(*float64)(unsafe.Add(b, uint32(a)+2704))
	d = k + base.I32_trunc_sat_f64_u(gk)
	eS = *(*int32)(unsafe.Add(b, uint32(d)))
	switch eS + -3 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		goto A
	default:
	}
b:
	dM = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = dN
	Fn2612(m, a+2768, a+512, 69488, 1379888)
	b = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = aG
	bn = *(*float64)(unsafe.Add(b, uint32(a)+2768))
	*(*float64)(unsafe.Add(b, uint32(a)+2704)) = bn
	l = base.I32_wrap_i64(aG)
	switch l + -1 {
	case 0, 3:
		goto m
	case 1, 2:
		goto c
	default:
	}
	if l == 195 {
		goto m
	}
	if l != 67 {
		goto c
	}
m:
	dO = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = dP
	Fn2612(m, a+2768, a+496, 92872, 1379960)
	b = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = dQ
	gr = *(*float64)(unsafe.Add(b, uint32(a)+2768))
	*(*float64)(unsafe.Add(b, uint32(a)+2672)) = gr
	if uint32(l) < 6 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(bn) != 0 {
		goto B
	}
	if l == 7 {
		goto f
	}
B:
	if (l|128)&255 == 195 {
		goto f
	}
	aH = 4674111890605998080
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = aH
	aI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = aI
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = dS
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aI
	Fn1127(m, a+2768, a+480, a+464)
	b = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = dU
C:
	aJ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = aJ
	aK = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aJ
	dX = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = dY
	Fn1168(m, a+2096, a+448, a+432)
	b = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	bo = *(*float64)(unsafe.Add(b, uint32(a)+2672))
	aL = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	bp = *(*float64)(unsafe.Add(b, uint32(a)+2096))
	aM = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	if aM != 1 {
		goto D
	}
	if aL != 1 {
		goto d
	}
	if base.F64_ne(bo, bp) != 0 {
		goto d
	}
c:
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ef
	Fn2612(m, a+2672, a+208, 92616, 1380176)
	b = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	if aR != 0 {
		goto E
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = 0
n:
	em = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = en
	Fn2612(m, a+2768, a+128, 92152, 1380248)
	b = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = p
	eo = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = eo
	if p != 0 {
		goto F
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = 0
o:
	et = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = eu
	Fn2612(m, a+2608, a+80, 92824, 1380320)
	b = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	if aY != 0 {
		goto G
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = 0
p:
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = eA
	Fn2612(m, a+2768, a+32, 92584, 1380392)
	b = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = q
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = eB
	if q == 0 {
		goto g
	}
	if q != 7 {
		goto H
	}
	gx = *(*float64)(unsafe.Add(b, uint32(a)+2576))
	if base.I32_trunc_sat_f64_u(gx) == 0 {
		goto g
	}
H:
	eC = int64(*(*uint8)(unsafe.Add(b, uint32(e)+1984)))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = eC
	gy = *(*float64)(unsafe.Add(b, uint32(e)+1976))
	*(*float64)(unsafe.Add(b, uint32(a)+2544)) = gy
	if base.I32_wrap_i64(t) == 0 {
		goto I
	}
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a))) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = eG
	Fn1531(m, a+2768, a+16, 93920, a, 1380464, 1)
	b = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
g:
	a2 = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = a2
	*(*int64)(unsafe.Add(b, uint32(l0))) = a2
	m.G0 = a + 2784
	return
a:
	return
q:
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2672)) = bk
	goto b
J:
	aE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = aE
	aF = 4679409887384436736
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = aE
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = dL
	Fn278(m, a+2768, l1, a+800, a+784)
	b = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	goto b
r:
	bk = base.F64_convert_i32_u(l1)
	f = float64(0)
K:
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2704)) = f
	az = int64(*(*uint8)(unsafe.Add(b, uint32(e)+1968)))
	bl = *(*float64)(unsafe.Add(b, uint32(e)+1960))
	*(*float64)(unsafe.Add(b, uint32(a)+2656)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = az
	if az != 72 {
		goto L
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = 1
	fD = *(*int32)(unsafe.Add(b, uint32(k+base.I32_trunc_sat_f64_u(bl))))
	*(*float64)(unsafe.Add(b, uint32(a)+2640)) = base.F64_convert_i32_u(fD)
M:
	*(*float64)(unsafe.Add(b, uint32(a)+2768)) = f
	aA = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = aA
	df = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	if df != aA {
		goto N
	}
	gp = *(*float64)(unsafe.Add(b, uint32(a)+2640))
	if base.F64_lt(f, gp) != 0 {
		goto s
	}
	goto q
O:
	ax = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = ax
	db = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = dc
	ay = 4681434088291172352
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = ax
	fC = Fn2594(m, a+1088, a+1072)
	b = m.M
	if fC == 0 {
		goto b
	}
	goto r
h:
	av = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = av
	aw = 4681447282430705664
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = av
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = da
	Fn278(m, a+2768, l1, a+640, a+624)
	b = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	goto b
P:
	at = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = at
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = c8
	au = 4681442884384194560
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = at
	fA = Fn2594(m, a+672, a+656)
	b = m.M
	if fA == 0 {
		goto b
	}
	goto h
Q:
	an = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = an
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = c2
	ao = 4681441784872566784
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = an
	fx = Fn2594(m, a+608, a+592)
	b = m.M
	if fx == 0 {
		goto b
	}
	ap = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = ap
	aq = 4680876635895889920
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = ap
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = c4
	Fn278(m, a+2768, l1, a+576, a+560)
	b = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	ar = 4680886531500539904
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = ar
	as = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = as
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = c6
	Fn278(m, a+2768, l1, a+544, a+528)
	b = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	goto b
A:
	if i != 195 {
		goto R
	}
	fp = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	a8 = fp
S:
	if a8 != 116 {
		goto b
	}
	af = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = af
	cK = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = cL
	ag = 4681147115756322816
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = af
	fr = Fn2594(m, a+1808, a+1792)
	b = m.M
	if fr == 0 {
		goto b
	}
	ah = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = ah
	ai = 4680915118802862080
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = ah
	cM = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = cN
	Fn278(m, a+2768, l1, a+1776, a+1760)
	b = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = cP
	Fn2612(m, a+2768, a+1744, 4392, 1379672)
	b = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = cQ
	gn = *(*float64)(unsafe.Add(b, uint32(a)+2768))
	*(*float64)(unsafe.Add(b, uint32(a)+2672)) = gn
	cR = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = cS
	Fn2612(m, a+2768, a+1728, 93024, 1379744)
	b = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = aj
	cT = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = cU
	Fn2612(m, a+2768, a+1712, 69488, 1379816)
	b = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = am
	cV = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = c0
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = am
	Fn734(m, a+2768, l1, a+1696, a+1680, a+1664, a+1648)
	b = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	goto b
z:
	if i != 195 {
		goto T
	}
	fl = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	a7 = fl
U:
	if a7 != 100 {
		goto b
	}
	ab = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = ab
	cG = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = cH
	ac = 4681446182919077888
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = ab
	fn = Fn2594(m, a+1632, a+1616)
	b = m.M
	if fn == 0 {
		goto b
	}
	ad = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = ad
	ae = 4680879934430773248
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = ad
	cI = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = cJ
	Fn278(m, a+2768, l1, a+1600, a+1584)
	b = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	goto b
i:
	X = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = X
	Y = 4679409887384436736
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = X
	cC = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = cD
	Fn278(m, a+2768, l1, a+1472, a+1456)
	b = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	Z = 4681447282430705664
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = Z
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aa
	cE = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = cF
	Fn278(m, a+2768, l1, a+1440, a+1424)
	b = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto b
w:
	if i != 195 {
		goto V
	}
	fg = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	a6 = fg
W:
	if a6 != 108 {
		goto b
	}
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = V
	cA = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = cB
	W = 4680792523256365056
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = V
	fi = Fn2594(m, a+1568, a+1552)
	b = m.M
	if fi == 0 {
		goto b
	}
	goto i
v:
	if i != 195 {
		goto X
	}
	fd = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	a5 = fd
Y:
	if a5 != 105 {
		goto b
	}
	T = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = T
	cy = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = cz
	U = 4681429140488847360
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = T
	ff = Fn2594(m, a+1536, a+1520)
	b = m.M
	if ff != 0 {
		goto i
	}
	goto b
x:
	if i != 195 {
		goto Z
	}
	eZ = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	a4 = eZ
aa:
	switch a4&65535 + -97 {
	case 0:
		goto ab
	default:
		goto b
	case 4:
		goto ac
	case 8:
		goto ad
	case 21:
		goto O
	}
y:
	if i != 195 {
		goto ae
	}
	eT = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	a3 = eT
af:
	switch a3&65535 + -100 {
	case 0:
		goto Q
	default:
		goto b
	case 5:
		goto P
	case 11:
		goto ag
	case 15:
		goto ah
	}
ae:
	eU = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	a3 = eU
	goto af
ah:
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = y
	bM = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bN
	z = 4674738612233830400
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = y
	eW = Fn2594(m, a+832, a+816)
	b = m.M
	if eW != 0 {
		goto J
	}
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = A
	bO = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bP
	B = 4680882133454028800
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = A
	eX = Fn2594(m, a+768, a+752)
	b = m.M
	if eX == 0 {
		goto b
	}
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = C
	D = 4680915118802862080
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = C
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bR
	Fn278(m, a+2768, l1, a+736, a+720)
	b = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	goto b
ag:
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = w
	bK = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bL
	x = 4665051914793123840
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = w
	eV = Fn2594(m, a+704, a+688)
	b = m.M
	if eV != 0 {
		goto h
	}
	goto b
Z:
	e0 = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	a4 = e0
	goto aa
ad:
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = I
	bW = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = bX
	J = 4681436287314427904
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = I
	e3 = Fn2594(m, a+1504, a+1488)
	b = m.M
	if e3 != 0 {
		goto i
	}
	K = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = K
	bY = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = bZ
	L = 4674215244699009024
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = K
	e4 = Fn2594(m, a+1408, a+1392)
	b = m.M
	if e4 == 0 {
		goto b
	}
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = N
	O = 4680915118802862080
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = N
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = b1
	Fn278(m, a+2768, l1, a+1376, a+1360)
	b = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = b3
	Fn2612(m, a+2768, a+1344, 4392, 1379240)
	b = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = b4
	gl = *(*float64)(unsafe.Add(b, uint32(a)+2768))
	*(*float64)(unsafe.Add(b, uint32(a)+2672)) = gl
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = b6
	Fn2612(m, a+2656, a+1328, 93024, 1379312)
	b = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = ca
	Fn2612(m, a+2624, a+1312, 94136, 1379384)
	b = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = ce
	Fn2612(m, a+2768, a+1296, 93072, 1379456)
	b = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = P
	cf = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = cg
	Fn2612(m, a+2768, a+1280, 68448, 1379528)
	b = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = ch
	gm = *(*float64)(unsafe.Add(b, uint32(a)+2768))
	*(*float64)(unsafe.Add(b, uint32(a)+2560)) = gm
	ci = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = cj
	Fn2612(m, a+2544, a+1264, 320, 1379600)
	b = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	R = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = R
	S = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = S
	ck = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = S
	Fn732(m, a+2768, l1, a+1248, a+1232, a+1216, a+1200, a+1184, a+1168, a+1152, a+1136)
	b = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	goto b
ab:
	G = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = G
	bU = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bV
	H = 4681435187802800128
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = G
	e2 = Fn2594(m, a+1120, a+1104)
	b = m.M
	if e2 != 0 {
		goto r
	}
	goto b
ac:
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = E
	bS = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bT
	F = 4681437386826055680
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = E
	e1 = Fn2594(m, a+864, a+848)
	b = m.M
	if e1 != 0 {
		goto h
	}
	goto b
X:
	fe = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	a5 = fe
	goto Y
V:
	fh = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	a6 = fh
	goto W
T:
	fm = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	a7 = fm
	goto U
R:
	fq = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	a8 = fq
	goto S
L:
	dd = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = de
	Fn1690(m, a+2640, a+1056)
	b = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	goto M
s:
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2624)) = bk
	r = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1968)))
	bm = *(*float64)(unsafe.Add(b, uint32(e)+1960))
	*(*float64)(unsafe.Add(b, uint32(a)+2608)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = base.I64_extend_i32_u(r)
	if r != 72 {
		goto ai
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto t
	}
	j = base.I32_trunc_sat_f64_u(f)
aj:
	if 2147483646 < uint32(j) {
		goto u
	}
	if base.F64_ne(f, base.F64_convert_i32_u(j)) != 0 {
		goto u
	}
	ba = base.I32_trunc_sat_f64_u(bm)
	s = k + ba
	fH = *(*int32)(unsafe.Add(b, uint32(s)))
	if uint32(fH) <= uint32(j) {
		goto j
	}
	fI = *(*int32)(unsafe.Add(b, uint32(s)+8))
	if uint32(fI) <= uint32(j) {
		goto j
	}
	fJ = *(*int32)(unsafe.Add(b, uint32(s)+4))
	h = *(*int64)(unsafe.Add(b, uint32(k+fJ+j<<3)))
	if h == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(h) {
		goto ak
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = h
k:
	aC = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = aC
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = dA
	if base.I32_wrap_i64(aC) != 0 {
		goto al
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2256)) = base.F64_convert_i32_u(ba)
	aD = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = aD
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = dB
	Fn1583(m, a+2576, a+912, j)
	b = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
al:
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = dD
l:
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = dH
	Fn278(m, a+2768, l1, a+896, a+880)
	b = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = dJ
	gq = *(*float64)(unsafe.Add(b, uint32(a)+2624))
	f = base.F64_add(gq, float64(1))
	goto K
N:
	dg = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = dj
	fF = Fn2606(m, a+1040, a+1024)
	b = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	if fF != -1 {
		goto q
	}
	goto s
j:
	aB = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = aB
	goto k
ai:
	if r&127 != 67 {
		goto am
	}
	do = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = dr
	Fn1086(m, a+2768, a+976, a+960)
	b = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = dt
	goto l
t:
	if base.F64_gt(f, float64(0)) != 0 {
		goto an
	}
	a9 = 0
ao:
	j = a9
	goto aj
an:
	a9 = -1
	goto ao
u:
	dk = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = dn
	Fn1683(m, a+2592, a+944, a+928)
	b = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	goto l
ak:
	if h&4398046511104 != 0 {
		bb = a + 2768
		*(*int64)(unsafe.Add(b, uint32(bb)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(bb))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2768)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto k
am:
	du = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = dx
	Fn1683(m, a+2768, a+1008, a+992)
	b = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = dz
	goto l
e:
	gb = int32(*(*uint8)(unsafe.Add(b, _consts[8])))
	o = Fn2481(m, gb, 72)
	b = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	n = k + o
	*(*int64)(unsafe.Add(b, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(n)+4)) = o + 16
	bj = 0
	*(*int32)(unsafe.Add(b, uint32(n))) = bj
	eH = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = eI
	Fn2575(m, o, bj, a+288)
	b = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(n))) = 2
	*(*int64)(unsafe.Add(b, uint32(n)+24)) = -2234207627640831
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = g
	*(*float64)(unsafe.Add(b, uint32(a)+1968)) = base.F64_convert_i32_u(o)
	a1 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = g
	eJ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	eK = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = a1
	eL = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = eL
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = eK
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = eJ
	Fn682(m, a+2768, l1, a+272, a+256, a+240, a+224)
	b = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	goto g
f:
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = dW
	goto C
d:
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = d4
	Fn2612(m, a+2768, a+384, 92992, 1380032)
	b = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	fW = *(*int32)(unsafe.Add(b, uint32(a)+2776))
	if fW != 2 {
		goto ap
	}
	gs = *(*float64)(unsafe.Add(b, uint32(a)+2768))
	if base.I32_trunc_sat_f64_u(gs) == 1 {
		goto c
	}
ap:
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = d6
	Fn2612(m, a+2768, a+368, 92872, 1380104)
	b = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aO
	gt = *(*float64)(unsafe.Add(b, uint32(a)+2768))
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = d7
	*(*float64)(unsafe.Add(b, uint32(a)+2736)) = gt
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = aO
	Fn250(m, a+2752, l1, a+352)
	b = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = d9
	Fn250(m, a+2768, l1, a+336)
	b = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	bq = *(*float64)(unsafe.Add(b, uint32(a)+2768))
	aP = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	br = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	if aQ != 1 {
		goto aq
	}
	if aP != 1 {
		goto e
	}
	if base.F64_ne(bq, br) != 0 {
		goto e
	}
	goto c
D:
	bc = base.I32_wrap_i64(aL)
	bd = base.I32_wrap_i64(aM)
	if bd&-129 != 67 {
		goto ar
	}
	if bc&-129 == 67 {
		goto as
	}
ar:
	if bd != bc {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bo) != base.I32_trunc_sat_f64_u(bp) {
		goto d
	}
	goto c
as:
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = d2
	fU = Fn2594(m, a+416, a+400)
	b = m.M
	if fU != 0 {
		goto c
	}
	goto d
aq:
	be = base.I32_wrap_i64(aP)
	bf = base.I32_wrap_i64(aQ)
	if bf&-129 != 67 {
		goto at
	}
	if be&-129 == 67 {
		goto au
	}
at:
	if bf != be {
		goto e
	}
	if base.I32_trunc_sat_f64_u(bq) == base.I32_trunc_sat_f64_u(br) {
		goto c
	}
	goto e
au:
	ea = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ed
	f0 = Fn2594(m, a+320, a+304)
	b = m.M
	if f0 == 0 {
		goto e
	}
	goto c
E:
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = 2
	gu = *(*float64)(unsafe.Add(b, uint32(a)+2672))
	bg = base.B2i32(aR != 7) | base.B2i32(base.I32_trunc_sat_f64_u(gu) != 0)
	*(*float64)(unsafe.Add(b, uint32(a)+2656)) = base.F64_convert_i32_u(bg)
	if bg != 1 {
		goto n
	}
	aS = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = aS
	aT = 4680872237849378816
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aS
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = eh
	Fn278(m, a+2768, l1, a+192, a+176)
	b = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	aU = 4680879934430773248
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = aU
	aV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aV
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ej
	Fn278(m, a+2768, l1, a+160, a+144)
	b = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = el
	goto n
F:
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = 2
	gv = *(*float64)(unsafe.Add(b, uint32(a)+2640))
	bh = base.B2i32(p != 7) | base.B2i32(base.I32_trunc_sat_f64_u(gv) != 0)
	*(*float64)(unsafe.Add(b, uint32(a)+2624)) = base.F64_convert_i32_u(bh)
	if bh != 1 {
		goto o
	}
	aW = 4680884332477284352
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = aW
	aX = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aX
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = eq
	Fn278(m, a+2768, l1, a+112, a+96)
	b = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = es
	goto o
G:
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = 2
	gw = *(*float64)(unsafe.Add(b, uint32(a)+2608))
	bi = base.B2i32(aY != 7) | base.B2i32(base.I32_trunc_sat_f64_u(gw) != 0)
	*(*float64)(unsafe.Add(b, uint32(a)+2592)) = base.F64_convert_i32_u(bi)
	if bi != 1 {
		goto p
	}
	aZ = 4681222982058639360
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = aZ
	a0 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = a0
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ew
	Fn278(m, a+2768, l1, a+64, a+48)
	b = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = ey
	goto p
I:
	Fn2501(m, 42, 67560)
	b = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var d, cy, cz, cA, cB, cC, cD, cE, cF, W, X, cG, cH, cI, cJ, Y int64
	var Z, cK, cL, cM, cN, aa, ab, cO, cP, cQ, cR, ac, ad, cS, cT, cU int64
	var cV, cW, ae, cX, cY, cZ, c0, c1, af, ag, c2, c3, ah, c4, c5, c6 int64
	var ai, c7, c8, c9, da, db, aj, ak, dc, dd, al, de, df, dg, am, dh int64
	var di, dj, dk, dl, an, ao, dm, dn, do, dp, dq, dr, ap, aq, ds, dt int64
	var ar, as, du, dv, at, au, dw, av, dx, dy, aw, u, ax, dz, dA, dB int64
	var dC, dD, ay, az, aA, aB, dE, dF, dG, dH, dI, dJ, aC, aD, dK, dL int64
	var dM, dN, aE, dO, aF, aG, aH, aI, dP, dQ, dR, dS, dT, dU, dV, dW int64
	var aJ, aK, dX, dY, dZ, d0, d1, d2, f, d3, d4, d5, d6, d7, d8, d9 int64
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, aL, aM, el, aN, em int64
	var en, eo, ep, eq, er, aO, aP, aQ, aR, aS, aT, es, et, eu, ev, ew int64
	var ex, ey, ez, aU, aV, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int64
	var eL, eM, eN, eO, eP, g, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ int64
	var e0, e1, e2, e3, e4, e5, e6, e7, aW, aX, e8, aY, e9, fa, fb, aZ int64
	var a0, a1, fc, fd, a2, fe, ff, fg, a3, fh, fi, fj, fk, fl, fm, a4 int64
	var a5, fn, fo, fp, fq, fr, fs, C, ft, fu, fv, fw, fx, fy, a6, D int64
	var fz, fA, fB, a7, a8, fC, fD, a9, fE, fF, fG, fH, fI, fJ, fK, fL int64
	var fM, fN, fO, ba, fP, fQ, fR, bb int64
	var fS, a, fT, fU, fV, fW, fX, fY, fZ, f0, bc, bd, be, bf, bg, f1 int32
	var f2, f3, bh, bi, bj, bk, bl, f4, f5, f6, bm, bn, bo, bp, bq, f7 int32
	var f8, f9, ga, gb, gc, br, bs, bt, bu, bv, bw, t, bx, E, gd, ge int32
	var by, bz, bA, bB, gf, bC, v, gg, gh, gi, bD, gj, bE, w, gk, gl int32
	var gm, x, bF, h, bG, F, gn, gp, gq, bH, gr, gs, gt, gu, G, gv int32
	var bI, y, gw, gx, gy, z, A, gz, gA, gB, gC, gD, bJ, i, gE, gF int32
	var gG, bK, gH, gI, gJ, gK, bL, gL, gM, bM, bN, bO, gN, gO, bP, bQ int32
	var gP, bR, gQ, gR, gS, gT, gU, bS, bT, bU, gV, bV, bW, gW, bX, bY int32
	var gX, bZ, b0, gY, gZ int32
	var l, b1, H, b2, B, b3, I, b4, n, b5, J, b6, b7, K, b8, o float64
	var b9, L, ca, cb, N, cc, p, cd, O, ce, cf, P, cg, g0, g1, c float64
	var ch, Q, ci, g2, g3, g4, g5, g6, e, g7, g8, g9, cj, q, ck, R float64
	var cl, ha, hb, hc, cm, cn, hd, co, cp, he, hf, r, cq, S, cr, hg float64
	var j, cs, T, ct, hh, k, cu, U, cv, s, cw, V, cx float64
	_ = gz
	d = 0
	fS = m.G0
	a = fS - 2128
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = d
	cy = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = cz
	Fn2612(m, a+2096, a+1440, 87720, 1331432)
	b = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = l4
	fU = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if fU == 0 {
		goto D
	}
	cC = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = cF
	Fn1531(m, a+2080, a+1424, 87720, a+1408, 1331504, 1)
	b = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	W = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = W
	X = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = X
	cG = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	cH = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = cH
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = cG
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = X
	Fn1531(m, a+1952, a+1392, 90568, a+1376, 1331576, 1)
	b = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = cJ
	Y = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = Y
	Z = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = Z
	cK = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = cL
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = Z
	Fn1531(m, a+1952, a+1360, 90592, a+1344, 1331648, 1)
	b = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = cN
	aa = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = aa
	ab = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = ab
	cO = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = cP
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = ab
	Fn1531(m, a+1952, a+1328, 90696, a+1312, 1331720, 1)
	b = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = cR
	ac = 4680971743651692544
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = ac
	ad = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = ad
	cS = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = cT
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = ad
	Fn1139(m, a+2016, a+1296, a+1280, 917785176)
	b = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	if cU == 1 {
		bc = a + 2016
		goto E
	}
	cV = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = cW
	Fn1001(m, a+1856, a+1264)
	b = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	bc = a + 1856
E:
	l = *(*float64)(unsafe.Add(b, uint32(bc)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto F
	}
	be = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
G:
	B = base.F64_abs(l4)
	if base.F64_lt(B, float64(9.223372036854776e+18)) == 0 {
		goto H
	}
	bg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l4))
I:
	ae = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = ae
	*(*float64)(unsafe.Add(b, uint32(a)+1872)) = base.F64_convert_i32_s(bg & be)
	cX = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = cZ
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = ae
	Fn1531(m, a+1952, a+1248, 90736, a+1232, 1331792, 1)
	b = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = c1
	af = 4680962947558670336
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = af
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = ag
	c2 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = c3
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = ag
	Fn1139(m, a+1952, a+1216, a+1200, -30831259)
	b = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = ah
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = c4
	if ah == 1 {
		bh = a + 2016
		goto J
	}
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = c6
	Fn1001(m, a+1856, a+1184)
	b = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	bh = a + 1856
J:
	n = *(*float64)(unsafe.Add(b, uint32(bh)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto K
	}
	bj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
L:
	if base.F64_lt(B, float64(9.223372036854776e+18)) == 0 {
		goto M
	}
	bl = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l4))
N:
	ai = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = ai
	*(*float64)(unsafe.Add(b, uint32(a)+1824)) = base.F64_convert_i32_s(bl & bj)
	c7 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = c9
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ai
	Fn1531(m, a+1952, a+1168, 90608, a+1152, 1331864, 1)
	b = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = db
	aj = 4681202091337711616
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = aj
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = ak
	dc = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = dd
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = ak
	Fn1139(m, a+1952, a+1136, a+1120, 118560404)
	b = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = al
	de = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = de
	if al == 1 {
		bm = a + 2016
		goto O
	}
	df = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = dg
	Fn1001(m, a+1856, a+1104)
	b = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	bm = a + 1856
O:
	o = *(*float64)(unsafe.Add(b, uint32(bm)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto P
	}
	bo = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
Q:
	if base.F64_lt(B, float64(9.223372036854776e+18)) == 0 {
		goto R
	}
	bq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l4))
S:
	am = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = am
	*(*float64)(unsafe.Add(b, uint32(a)+1792)) = base.F64_convert_i32_s(bq & bo)
	dh = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = dj
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = am
	Fn1531(m, a+1952, a+1088, 94088, a+1072, 1331936, 1)
	b = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = dl
	an = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = an
	ao = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = ao
	dm = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = dn
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = ao
	Fn1531(m, a+1952, a+1056, 88440, a+1040, 1332008, 1)
	b = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = dr
	Fn2612(m, a+1952, a+1024, 90632, 1332080)
	b = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = ap
	ds = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = dt
	Fn2612(m, a+1952, a+1008, 90712, 1332152)
	b = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = ar
	du = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = dv
	Fn2612(m, a+1952, a+992, 90672, 1332224)
	b = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = au
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = dw
	av = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = av
	if av == 1 {
		br = a + 2096
		goto T
	}
	dx = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = dy
	Fn1001(m, a+1952, a+976)
	b = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	br = a + 1952
T:
	p = *(*float64)(unsafe.Add(b, uint32(br)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto U
	}
	bt = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
V:
	if base.F64_lt(B, float64(9.223372036854776e+18)) == 0 {
		goto W
	}
	bv = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l4))
X:
	bw = bt & (bv ^ -1)
	if bw < 1 {
		goto l
	}
	t = *(*int32)(unsafe.Add(b, _consts[0]))
	bx = t + l1
	E = bw
Y:
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = base.F64_convert_i32_u(l1)
	aw = int64(*(*uint8)(unsafe.Add(b, uint32(bx)+640)))
	g0 = *(*float64)(unsafe.Add(b, uint32(bx)+632))
	*(*float64)(unsafe.Add(b, uint32(a)+2080)) = g0
	*(*float64)(unsafe.Add(b, uint32(a)+2016)) = base.F64_convert_i32_u(E)
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = aw
	ax = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = ax
	dz = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = dA
	Fn1682(m, a+2000, a+960, a+944, a+928)
	b = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	if dB == 1 {
		by = a + 2000
		goto Z
	}
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = dD
	Fn1001(m, a+1952, a+912)
	b = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	by = a + 1952
Z:
	g1 = *(*float64)(unsafe.Add(b, uint32(by)))
	c = base.F64_sub(float64(31), g1)
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto aa
	}
	bA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
ab:
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = c
	bB = *(*int32)(unsafe.Add(b, uint32(a)+2072))
	if bB == 72 {
		goto ac
	}
	if bB != 0 {
		goto ad
	}
	Fn2501(m, 42, 67560)
	b = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
D:
	Fn2501(m, 42, 67560)
	b = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		bd = 0
		goto ae
	}
	b1 = float64(4.294967296e+09)
	H = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), b1)), l)
	if base.F64_lt(H, float64(0)) != 0 {
		goto af
	}
	b2 = H
ag:
	bd = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b2))
ae:
	be = bd
	goto G
af:
	b2 = base.F64_add(H, b1)
	goto ag
H:
	if 9218868437227405311 < base.I64_reinterpret_f64(l4)&9223372036854775807 {
		bf = 0
		goto ah
	}
	b3 = float64(4.294967296e+09)
	I = base.F64_copysign(base.F64_sub(l4, base.F64_mul(base.F64_trunc(base.F64_mul(l4, float64(2.3283064365386963e-10))), b3)), l4)
	if base.F64_lt(I, float64(0)) != 0 {
		goto ai
	}
	b4 = I
aj:
	bf = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b4))
ah:
	bg = bf
	goto I
ai:
	b4 = base.F64_add(I, b3)
	goto aj
K:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		bi = 0
		goto ak
	}
	b5 = float64(4.294967296e+09)
	J = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), b5)), n)
	if base.F64_lt(J, float64(0)) != 0 {
		goto al
	}
	b6 = J
am:
	bi = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b6))
ak:
	bj = bi
	goto L
al:
	b6 = base.F64_add(J, b5)
	goto am
M:
	if 9218868437227405311 < base.I64_reinterpret_f64(l4)&9223372036854775807 {
		bk = 0
		goto an
	}
	b7 = float64(4.294967296e+09)
	K = base.F64_copysign(base.F64_sub(l4, base.F64_mul(base.F64_trunc(base.F64_mul(l4, float64(2.3283064365386963e-10))), b7)), l4)
	if base.F64_lt(K, float64(0)) != 0 {
		goto ao
	}
	b8 = K
ap:
	bk = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b8))
an:
	bl = bk
	goto N
ao:
	b8 = base.F64_add(K, b7)
	goto ap
P:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		bn = 0
		goto aq
	}
	b9 = float64(4.294967296e+09)
	L = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), b9)), o)
	if base.F64_lt(L, float64(0)) != 0 {
		goto ar
	}
	ca = L
as:
	bn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ca))
aq:
	bo = bn
	goto Q
ar:
	ca = base.F64_add(L, b9)
	goto as
R:
	if 9218868437227405311 < base.I64_reinterpret_f64(l4)&9223372036854775807 {
		bp = 0
		goto at
	}
	cb = float64(4.294967296e+09)
	N = base.F64_copysign(base.F64_sub(l4, base.F64_mul(base.F64_trunc(base.F64_mul(l4, float64(2.3283064365386963e-10))), cb)), l4)
	if base.F64_lt(N, float64(0)) != 0 {
		goto au
	}
	cc = N
av:
	bp = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cc))
at:
	bq = bp
	goto S
au:
	cc = base.F64_add(N, cb)
	goto av
U:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		bs = 0
		goto aw
	}
	cd = float64(4.294967296e+09)
	O = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), cd)), p)
	if base.F64_lt(O, float64(0)) != 0 {
		goto ax
	}
	ce = O
ay:
	bs = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ce))
aw:
	bt = bs
	goto V
ax:
	ce = base.F64_add(O, cd)
	goto ay
W:
	if 9218868437227405311 < base.I64_reinterpret_f64(l4)&9223372036854775807 {
		bu = 0
		goto az
	}
	cf = float64(4.294967296e+09)
	P = base.F64_copysign(base.F64_sub(l4, base.F64_mul(base.F64_trunc(base.F64_mul(l4, float64(2.3283064365386963e-10))), cf)), l4)
	if base.F64_lt(P, float64(0)) != 0 {
		goto aA
	}
	cg = P
aB:
	bu = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cg))
az:
	bv = bu
	goto X
aA:
	cg = base.F64_add(P, cf)
	goto aB
l:
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 2
	fm = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	ha = *(*float64)(unsafe.Add(b, uint32(l5)))
	bQ = base.B2i32(fm != 1) | base.F64_ne(ha, float64(0))
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = base.F64_convert_i32_u(bQ)
	if bQ != 1 {
		goto aC
	}
	a4 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = a4
	a5 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = a5
	fn = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = fq
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = a4
	Fn131(m, a+1952, l1, a+208, a+192, a+176)
	b = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
aC:
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 2
	fr = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	hb = *(*float64)(unsafe.Add(b, uint32(l7)))
	bR = base.B2i32(fr != 1) | base.F64_ne(hb, float64(0))
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = base.F64_convert_i32_u(bR)
	if bR != 1 {
		goto aD
	}
	fs = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	hc = *(*float64)(unsafe.Add(b, uint32(l6)))
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = base.F64_convert_i32_u(base.B2i32(fs == 1) & base.F64_eq(hc, float64(0)))
aD:
	C = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = C
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = ft
	if 1 < uint64(C+-1) {
		goto aE
	}
	cm = *(*float64)(unsafe.Add(b, uint32(a)+2096))
	cn = float64(0)
	if base.F64_gt(cm, cn)|base.F64_lt(cm, cn) == 1 {
		goto m
	}
b:
	D = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = D
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = fz
	if 1 < uint64(D+-1) {
		goto aF
	}
	co = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	cp = float64(0)
	if base.F64_gt(co, cp)|base.F64_lt(co, cp) == 1 {
		goto n
	}
c:
	bb = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bb
	*(*int64)(unsafe.Add(b, uint32(l0))) = bb
	m.G0 = a + 2128
	return
aa:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		bz = 0
		goto aG
	}
	ch = float64(4.294967296e+09)
	Q = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), ch)), c)
	if base.F64_lt(Q, float64(0)) != 0 {
		goto aH
	}
	ci = Q
aI:
	bz = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ci))
aG:
	bA = bz
	goto ab
aH:
	ci = base.F64_add(Q, ch)
	goto aI
d:
	aE = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = aE
	dO = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = dO
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2080)) = c
	bD = base.I32_wrap_i64(aE)
	if bD == 72 {
		goto aJ
	}
	if bD != 0 {
		goto aK
	}
	Fn2501(m, 42, 67560)
	b = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	aC = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = aC
	aD = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = aD
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = dN
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = aD
	Fn1126(m, a+1952, a+832, a+816, a+800)
	b = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	goto d
ac:
	g2 = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	if base.F64_gt(c, float64(-1)) == 0 {
		goto o
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto o
	}
	v = base.I32_trunc_sat_f64_u(c)
aL:
	if 2147483646 < uint32(v) {
		goto p
	}
	if base.F64_ne(c, base.F64_convert_i32_u(v)) != 0 {
		goto p
	}
	ay = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = ay
	az = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ay
	Fn2578(m, base.I32_trunc_sat_f64_u(g2), v, a+848)
	b = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = 0
	goto d
o:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aM
	}
	bC = 0
aN:
	v = bC
	goto aL
aM:
	bC = -1
	goto aN
p:
	aA = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = aA
	aB = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = aB
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = dH
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = aB
	Fn1126(m, a+1952, a+896, a+880, a+864)
	b = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = dJ
	goto d
q:
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = c
	x = *(*int32)(unsafe.Add(b, uint32(a)+2040))
	if x != 72 {
		goto aO
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto r
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto r
	}
	h = base.I32_trunc_sat_f64_u(c)
aP:
	if 2147483646 < uint32(h) {
		goto s
	}
	if base.F64_ne(c, base.F64_convert_i32_u(h)) != 0 {
		goto s
	}
	g4 = *(*float64)(unsafe.Add(b, uint32(a)+2032))
	bG = base.I32_trunc_sat_f64_u(g4)
	F = t + bG
	gn = *(*int32)(unsafe.Add(b, uint32(F)))
	if uint32(gn) <= uint32(h) {
		goto e
	}
	gp = *(*int32)(unsafe.Add(b, uint32(F)+8))
	if uint32(gp) <= uint32(h) {
		goto e
	}
	gq = *(*int32)(unsafe.Add(b, uint32(F)+4))
	f = *(*int64)(unsafe.Add(b, uint32(t+gq+h<<3)))
	if f == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(f) {
		goto aQ
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = f
f:
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = aM
	el = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = el
	if base.I32_wrap_i64(aM) != 0 {
		goto aR
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1648)) = base.F64_convert_i32_u(bG)
	aN = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aN
	em = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = em
	Fn1583(m, a+1952, a+576, h)
	b = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = eo
aR:
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = eq
g:
	er = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = er
	aO = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = aO
	g5 = *(*float64)(unsafe.Add(b, uint32(a)+1984))
	G = base.I32_trunc_sat_f64_u(g5)
	aP = aO & 4294967295
	if aP != 7 {
		goto aS
	}
	if G == 0 {
		goto h
	}
aS:
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = c
	if x == 72 {
		goto aT
	}
	if x != 0 {
		goto aU
	}
	Fn2501(m, 42, 67560)
	b = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	aJ = -4616189618054758400
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = aJ
	aK = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = aK
	dX = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = d0
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aK
	Fn1126(m, a+1952, a+720, a+704, a+688)
	b = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = d2
	goto q
aJ:
	g3 = *(*float64)(unsafe.Add(b, uint32(a)+2096))
	if base.F64_gt(c, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto t
	}
	w = base.I32_trunc_sat_f64_u(c)
aV:
	if 2147483646 < uint32(w) {
		goto u
	}
	if base.F64_ne(c, base.F64_convert_i32_u(w)) != 0 {
		goto u
	}
	aF = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = aF
	aG = -4616189618054758400
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = aF
	Fn2578(m, base.I32_trunc_sat_f64_u(g3), w, a+736)
	b = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = -4616189618054758400
aW:
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = dW
	goto q
t:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aX
	}
	bE = 0
aY:
	w = bE
	goto aV
aX:
	bE = -1
	goto aY
u:
	aH = -4616189618054758400
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = aH
	aI = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = aI
	dP = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = dS
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aI
	Fn1126(m, a+1952, a+784, a+768, a+752)
	b = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = dU
	goto aW
e:
	aL = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = aL
	goto f
aO:
	if x&-129 != 67 {
		goto aZ
	}
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = ec
	Fn1086(m, a+1952, a+640, a+624)
	b = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = ee
	goto g
r:
	if base.F64_gt(c, float64(0)) != 0 {
		goto a0
	}
	bF = 0
a1:
	h = bF
	goto aP
a0:
	bF = -1
	goto a1
s:
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = d6
	Fn1683(m, a+1952, a+608, a+592)
	b = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = d8
	goto g
aQ:
	if f&4398046511104 != 0 {
		bH = a + 1952
		*(*int64)(unsafe.Add(b, uint32(bH)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(bH))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1952)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto f
aZ:
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = ei
	Fn1683(m, a+1952, a+672, a+656)
	b = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = ek
	goto g
h:
	bP = E & int32(int64(int32(1)<<(uint(bA)%32))^int64(int32(-1)))
	if 0 < bP {
		E = bP
		goto Y
	}
	goto l
v:
	z = t + G
	A = base.I32_wrap_i64(aP)
	e = float64(0)
a2:
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = e
	gz = base.B2i32(A != 72)
	if A != 72 {
		goto a3
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = 1
	gA = *(*int32)(unsafe.Add(b, uint32(z)))
	*(*float64)(unsafe.Add(b, uint32(a)+2080)) = base.F64_convert_i32_u(gA)
a4:
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	if eK != 1 {
		goto w
	}
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	if eL != 1 {
		goto w
	}
	g7 = *(*float64)(unsafe.Add(b, uint32(a)+2096))
	g8 = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	if base.F64_lt(g7, g8) != 0 {
		goto x
	}
	goto h
aU:
	aU = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = aU
	aV = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = aV
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = eD
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aV
	Fn1126(m, a+1952, a+496, a+480, a+464)
	b = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = eF
	goto v
aT:
	g6 = *(*float64)(unsafe.Add(b, uint32(a)+2032))
	if base.F64_gt(c, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto y
	}
	y = base.I32_trunc_sat_f64_u(c)
a5:
	if 2147483646 < uint32(y) {
		goto z
	}
	if base.F64_ne(c, base.F64_convert_i32_u(y)) != 0 {
		goto z
	}
	aQ = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = aQ
	aR = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aQ
	Fn2578(m, base.I32_trunc_sat_f64_u(g6), y, a+512)
	b = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = 0
a6:
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = ez
	goto v
y:
	if base.F64_gt(c, float64(0)) != 0 {
		goto a7
	}
	bI = 0
a8:
	y = bI
	goto a5
a7:
	bI = -1
	goto a8
z:
	aS = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = aS
	aT = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aT
	es = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ev
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aT
	Fn1126(m, a+1952, a+560, a+544, a+528)
	b = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = ex
	goto a6
a9:
	Fn2501(m, 42, 67560)
	b = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	eG = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = eH
	Fn1690(m, a+1952, a+448)
	b = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = eJ
	goto a4
x:
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2016)) = e
	if A != 72 {
		goto ba
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto A
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto A
	}
	i = base.I32_trunc_sat_f64_u(e)
bb:
	if 2147483646 < uint32(i) {
		goto B
	}
	if base.F64_ne(e, base.F64_convert_i32_u(i)) != 0 {
		goto B
	}
	gE = *(*int32)(unsafe.Add(b, uint32(z)))
	if uint32(gE) <= uint32(i) {
		goto i
	}
	gF = *(*int32)(unsafe.Add(b, uint32(z)+8))
	if uint32(gF) <= uint32(i) {
		goto i
	}
	gG = *(*int32)(unsafe.Add(b, uint32(z)+4))
	g = *(*int64)(unsafe.Add(b, uint32(t+gG+i<<3)))
	if g == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(g) {
		goto bc
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = g
j:
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = aX
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = e8
	if base.I32_wrap_i64(aX) != 0 {
		goto bd
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1584)) = base.F64_convert_i32_u(G)
	aY = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aY
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = e9
	Fn1583(m, a+1968, a+304, i)
	b = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
bd:
	fa = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = fb
k:
	aZ = int64(*(*uint32)(unsafe.Add(b, uint32(a)+2008)))
	if aZ != 7 {
		goto be
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = 2
	g9 = *(*float64)(unsafe.Add(b, uint32(a)+2000))
	bL = base.I32_trunc_sat_f64_u(g9)
	if bL != 0 {
		goto bf
	}
	cj = float64(0)
bg:
	*(*float64)(unsafe.Add(b, uint32(a)+2016)) = cj
	if bL != 0 {
		goto C
	}
bh:
	e = base.F64_add(e, float64(1))
	goto a2
w:
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = eP
	gC = Fn2606(m, a+432, a+416)
	b = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	if gC != -1 {
		goto h
	}
	goto x
i:
	aW = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = aW
	goto j
ba:
	if A&-129 != 67 {
		goto bi
	}
	eW = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = eZ
	Fn1086(m, a+1952, a+368, a+352)
	b = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = e1
	goto k
A:
	if base.F64_gt(e, float64(0)) != 0 {
		goto bj
	}
	bJ = 0
bk:
	i = bJ
	goto bb
bj:
	bJ = -1
	goto bk
B:
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = eT
	Fn1683(m, a+1952, a+336, a+320)
	b = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = eV
	goto k
bc:
	if g&4398046511104 != 0 {
		bK = a + 1952
		*(*int64)(unsafe.Add(b, uint32(bK)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(bK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1952)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto j
bi:
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = e5
	Fn1683(m, a+1952, a+400, a+384)
	b = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = e7
	goto k
C:
	a0 = 4680946454884253696
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = a0
	a1 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = a1
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = fd
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = a1
	Fn1139(m, a+1952, a+288, a+272, 203438902)
	b = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = a2
	fe = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = fe
	if a2 == 1 {
		bM = a + 1968
		goto bl
	}
	ff = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = fg
	Fn1001(m, a+1856, a+256)
	b = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	bM = a + 1856
bl:
	q = *(*float64)(unsafe.Add(b, uint32(bM)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto bm
	}
	bO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
bn:
	*(*float64)(unsafe.Add(b, uint32(a)+1552)) = base.F64_convert_i32_s(bO & -536870913)
	a3 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = a3
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = fi
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = a3
	fj = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = fj
	Fn1531(m, a+1952, a+240, 90368, a+224, 1332296, 1)
	b = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = fl
	goto bh
be:
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = 4607182418800017408
	if aZ == 0 {
		goto a9
	}
	goto C
bf:
	cj = float64(1)
	goto bg
bm:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		bN = 0
		goto bo
	}
	ck = float64(4.294967296e+09)
	R = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), ck)), q)
	if base.F64_lt(R, float64(0)) != 0 {
		goto bp
	}
	cl = R
bq:
	bN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cl))
bo:
	bO = bN
	goto bn
bp:
	cl = base.F64_add(R, ck)
	goto bq
m:
	fw = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = fx
	Fn2612(m, a+1952, a+144, 87784, 1332368)
	b = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = fy
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = 2
	hd = *(*float64)(unsafe.Add(b, uint32(a)+2016))
	*(*float64)(unsafe.Add(b, uint32(a)+2080)) = base.F64_convert_i32_u(base.B2i32(a6 != 1) | base.F64_ne(hd, float64(0)))
	goto b
aE:
	if C == 0 {
		goto b
	}
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = fv
	gQ = Fn2487(m, a+160)
	b = m.M
	if gQ == 0 {
		goto b
	}
	goto m
n:
	a7 = 4680960198779600896
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = a7
	a8 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = a8
	fC = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = fD
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = a8
	Fn1139(m, a+1952, a+112, a+96, -1053101416)
	b = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = a9
	fE = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	he = *(*float64)(unsafe.Add(b, uint32(l7)))
	hf = *(*float64)(unsafe.Add(b, uint32(a)+2112))
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	if a9 == 1 {
		bS = a + 1968
		goto br
	}
	fH = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = fI
	Fn1001(m, a+1856, a+80)
	b = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	bS = a + 1856
br:
	r = *(*float64)(unsafe.Add(b, uint32(bS)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto bs
	}
	bU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
bt:
	if fF == 1 {
		j = he
		goto bu
	}
	fJ = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = fK
	Fn1001(m, a+1488, a+64)
	b = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	hg = *(*float64)(unsafe.Add(b, uint32(a)+1488))
	j = hg
bu:
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto bv
	}
	bW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
bw:
	if fG == 1 {
		k = hf
		goto bx
	}
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = fM
	Fn1001(m, a+1472, a+48)
	b = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	hh = *(*float64)(unsafe.Add(b, uint32(a)+1472))
	k = hh
bx:
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto by
	}
	bY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
bz:
	fN = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = fO
	Fn1001(m, a+1456, a+32)
	b = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(b, uint32(a)+1456))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto bA
	}
	b0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
bB:
	ba = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = ba
	*(*float64)(unsafe.Add(b, uint32(a)+1504)) = base.F64_convert_i32_s((b0|(bY^-1))&bW | bU)
	fP = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a))) = fR
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ba
	Fn1531(m, a+1952, a+16, 90568, a, 1332440, 1)
	b = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	goto c
aF:
	if D == 0 {
		goto c
	}
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = fB
	gS = Fn2487(m, a+128)
	b = m.M
	if gS == 0 {
		goto c
	}
	goto n
bs:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		bT = 0
		goto bC
	}
	cq = float64(4.294967296e+09)
	S = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), cq)), r)
	if base.F64_lt(S, float64(0)) != 0 {
		goto bD
	}
	cr = S
bE:
	bT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cr))
bC:
	bU = bT
	goto bt
bD:
	cr = base.F64_add(S, cq)
	goto bE
bv:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		bV = 0
		goto bF
	}
	cs = float64(4.294967296e+09)
	T = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), cs)), j)
	if base.F64_lt(T, float64(0)) != 0 {
		goto bG
	}
	ct = T
bH:
	bV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ct))
bF:
	bW = bV
	goto bw
bG:
	ct = base.F64_add(T, cs)
	goto bH
by:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		bX = 0
		goto bI
	}
	cu = float64(4.294967296e+09)
	U = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), cu)), k)
	if base.F64_lt(U, float64(0)) != 0 {
		goto bJ
	}
	cv = U
bK:
	bX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cv))
bI:
	bY = bX
	goto bz
bJ:
	cv = base.F64_add(U, cu)
	goto bK
bA:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		bZ = 0
		goto bL
	}
	cw = float64(4.294967296e+09)
	V = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), cw)), s)
	if base.F64_lt(V, float64(0)) != 0 {
		goto bM
	}
	cx = V
bN:
	bZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cx))
bL:
	b0 = bZ
	goto bB
bM:
	cx = base.F64_add(V, cw)
	goto bN
}
func Fn444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, ao, b, B, C, q, r, D, E, F, ap, aq, i, l, n, o int32
	var ar, s, t, as, at, G, H, au, av, I, u, v, k, J, aw, ax int32
	var K, ay, L, az, N, O, P, c, d, e, f, g, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, w, x, y, aW, Q, R, z, S, T, aX, A, aY, aZ, a0 int32
	var a1, a2, a3 int32
	var h, U, a4, a5, a6, V, a7, W, X, Y, Z, aa, a8, a9, ba, bb int64
	var ab, ac, ad, bc, bd, ae, be, bf, p, bg, bh, bi, bj, af, ag, ah int64
	var bk, bl, bm, bn, bo, bp, ai, bq, br, bs, bt, aj, bu, bv, bw, bx int64
	var by, bz, bA, bB, bC, ak, bD, bE, bF, bG, bH, bI, bJ, bK, bL, al int64
	var bM, bN int64
	var bO, bP, bQ, bR, am, an, bS, bT, bU, bV float64
	_, _, _, _, _ = av, aw, aG, aI, aK
	j = 0
	ao = m.G0
	b = ao - 688
	m.G0 = b
	B = -1
	C = j
	q = j
	r = j
	D = j
	E = j
	F = j
j:
	if B == 1 {
		P = C
		c = q
		d = r
		e = D
		f = E
		g = F
		goto f
	}
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = ap
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	i = aq + l1
	bO = *(*float64)(unsafe.Add(a, uint32(i)+88))
	U = int64(*(*uint8)(unsafe.Add(a, uint32(i)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+632)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = r
	l = b + 640
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = l
	n = i + 96
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = n
	o = i + 88
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = U
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a4
	Fn2612(m, b+616, b+312, 67848, 1094984)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a6
	V = int64(*(*uint8)(unsafe.Add(a, uint32(i)+112)))
	bP = *(*float64)(unsafe.Add(a, uint32(i)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+632)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = o
	s = i + 112
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = s
	t = i + 104
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = V
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a7
	Fn2612(m, b+496, b+296, 72416, 1095056)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = 0
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	H = G + 1
	*(*int32)(unsafe.Add(a, _consts[9])) = H
	W = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = at
	au = *(*int32)(unsafe.Add(a, _consts[10]))
	if G < au {
		L = H
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = o
	av = 0
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	if I <= u {
		J = u
		goto k
	}
	v = u
l:
	if v != 0 {
		goto m
	}
	k = 8
n:
	if k < I {
		v = k
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = k
	J = k
k:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[11]))
	K = Fn906(m, ax, J*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[11])) = K
	if K != 0 {
		goto o
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 688
	return
p:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bN
	goto c
q:
	if ak == 0 {
		goto r
	}
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bL
	goto c
a:
	aW = int32(m.ExcTag)
	bJ = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aW == 0 {
		goto s
	}
	m.ExcPending = 1
t:
	return
f:
	if P != 0 {
		goto u
	}
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int64)(unsafe.Add(a, uint32(e))) = Y
	bQ = *(*float64)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+632)) = bQ
	if Y != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = g
	Fn2501(m, 42, 67560)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
g:
	az = *(*int32)(unsafe.Add(a, _consts[11]))
	N = az + L*164 + -164
	O = b + 332
	if O == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	P = 0
	c = s
	d = t
	e = l
	f = n
	g = o
	goto f
o:
	ay = *(*int32)(unsafe.Add(a, _consts[9]))
	L = ay
	goto g
m:
	k = v << 1
	goto n
w:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int64)(unsafe.Add(a, uint32(e))) = ah
	bS = *(*float64)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+632)) = bS
	if ah != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = g
	Fn2501(m, 42, 67560)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
e:
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = aL + -1
	goto d
u:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = aJ + -1
	af = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = af
	ag = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = 1
	goto d
v:
	Z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Z
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = g
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Z
	Fn1531(m, b+480, b+280, 67848, b+264, 1095128, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bb
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ab
	bR = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bR
	if ab != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = g
	Fn2501(m, 42, 67560)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
y:
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ac
	ad = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = g
	bc = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ac
	Fn1531(m, b+448, b+248, 72416, b+232, 1095200, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(ae+-1) {
		goto z
	}
	am = *(*float64)(unsafe.Add(a, uint32(l4)))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) != 1 {
		goto e
	}
A:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = g
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	Fn1693(m, b+416, b+200, b+184)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = aH + -1
	bi = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = 2
	goto d
z:
	if ae == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = g
	be = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bf
	aE = Fn2487(m, b+216)
	a = m.M
	if aE == 0 {
		goto e
	}
	goto A
x:
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = g
	bk = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bn
	Fn1531(m, b+368, b+168, 67848, b+152, 1095272, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bp
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ai
	bT = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bT
	if ai != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = g
	Fn2501(m, 42, 67560)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = g
	bq = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bt
	Fn1531(m, b+352, b+136, 72416, b+120, 1095344, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = d
	bU = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	bu = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bu
	Fn2612(m, b+528, b+104, 72408, 1095416)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = g
	bv = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bw
	Fn2612(m, b+512, b+88, 72256, 1095488)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = g
	bx = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	Fn1693(m, b+336, b+72, b+56)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+596))
	if aT != 1 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = g
	bB = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bC
	Fn2499(m, b+8)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
C:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+596))
	ak = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if aV != 2 {
		goto q
	}
	if ak == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = g
	bD = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bG
	w = b + 40
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if x < 6 {
		goto h
	}
	if x&2147483519 == 67 {
		goto h
	}
	bV = *(*float64)(unsafe.Add(a, uint32(w)))
	if base.B2i32(x != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bV) != 0) != 0 {
		y = w
		goto D
	}
h:
	y = b + 24
D:
	bH = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bI
	goto c
s:
	Q = int32(bJ)
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	z = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = b + 332
	T = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if T == 0 {
		goto i
	}
	if S == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if aX == S {
		goto E
	}
	A = 0
F:
	if A != 0 {
		aY = *(*int32)(unsafe.Add(a, uint32(b)+684))
		aZ = *(*int32)(unsafe.Add(a, uint32(b)+680))
		a0 = *(*int32)(unsafe.Add(a, uint32(b)+676))
		a1 = *(*int32)(unsafe.Add(a, uint32(b)+672))
		a2 = *(*int32)(unsafe.Add(a, uint32(b)+668))
		B = A
		C = R
		q = a2
		r = a1
		D = a0
		E = aZ
		F = aY
		goto j
	}
	Fn20(m, z, R)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	A = T
	goto F
r:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	goto c
}
func Fn450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, bv, b, aq, F, J, d, f, g, h, i, e, bw, bx, by, bz int32
	var bA, bB, K, w, x, s, t, bC, ar, bD, as, at, aa, L, bE, bF int32
	var bG, bH, N, bI, bJ, O, au, av, aw, D, bK, bL, bM, bN, bO, bP int32
	var ax, ay, bQ, bR, az, ab, ac, G, aA, bS, bT, aB, bU, aC, bV, aD int32
	var aE, ad, P, Q, R, S, T, bW, ae, af, bX, aF, bY, bZ, aG, ag int32
	var ah, H, aH, b0, b1, aI, b2, aJ, b3, aK, aL, U, aM, C, u, y int32
	var z, l, V, b4, b5, aN, b6, b7, b8, b9, ca, cb, cc, cd, aO, ce int32
	var E, n, v, o, p, j, cf, aP, cg, ch, ci, cj, ck, ai, cl, cm int32
	var cn, co, cp, cq, aQ, aj, cr, cs, ct, aR, aS, cu, cv, aT, ak, al int32
	var I, aU, cw, cx, aV, cy, aW, cz, aX, aY, aZ, a0, cA, cB, cC, cD int32
	var cE, cF, cG, cH, cI, a1, a2, am, a3, a4, cJ, an, cK, cL, cM, cN int32
	var cO, cP, cQ int32
	var k, a5, a6, q, cR, cS, cT, W, A, cU, a7, a8, r, cV, a9, cW float64
	var ba, bb, cX, cY float64
	var c, cZ, c0, c1, c2, c3, c4, bc, bd, c5, c6, be, bf, c7, c8, ao int64
	var c9, da, db, bg, dc, bh, bi, dd, de, df, dg, bj, bk, dh, di, dj int64
	var dk, bl, dl, dm, dn, do, dp, dq, bm, bn, X, dr, ds, dt, du, dv int64
	var dw, dx, ap, dy, Y, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int64
	var dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, bo, dV, dW, dX, dY int64
	var dZ, d0, d1, d2, d3, d4, bp, d5, d6, d7, d8, d9, ea, eb, ec, bq int64
	var br, Z, ed, ee, ef, eg, bs, bt, eh, ei, ej, ek, el, em, en, eo int64
	var ep, eq, er, bu int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bP, bR, bS, bX, bZ, b0, b9, ce, ct, cv, cw, cC, cE
	B = 0
	bv = m.G0
	b = bv - 1264
	m.G0 = b
	aq = -1
	F = B
	J = B
	d = B
	f = B
	g = B
	h = B
	i = B
	k = float64(0)
p:
	switch aq + -1 {
	case 0:
		ad = J
		P = d
		Q = f
		R = g
		S = h
		T = i
		W = k
		goto e
	case 1:
		U = F
		aM = J
		C = d
		u = f
		y = g
		z = h
		l = i
		A = k
		goto f
	case 2:
		aZ = J
		goto g
	default:
	}
	c = 0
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
	e = F & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1235)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1256)) = k
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c0
	Fn2612(m, b+1200, b+696, 73920, 1267280)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1256)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+1235)) = uint8(e)
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c4
	Fn2612(m, b+1008, b+680, 91392, 1267352)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1256)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+1235)) = uint8(e)
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c6
	Fn2612(m, b+992, b+664, 97256, 1267424)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1256)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+1235)) = uint8(e)
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c8
	Fn2612(m, b+976, b+648, 100368, 1267496)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ao
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c9
	if 1 < uint64(ao+-1) {
		goto q
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) == 1 {
		goto h
	}
i:
	ct = 0
	aR = *(*int32)(unsafe.Add(a, _consts[9]))
	aS = aR + 1
	*(*int32)(unsafe.Add(a, _consts[9])) = aS
	cu = *(*int32)(unsafe.Add(a, _consts[10]))
	if aR < cu {
		aW = aS
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1256)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+1235)) = uint8(e)
	cv = 0
	aT = *(*int32)(unsafe.Add(a, _consts[9]))
	ak = *(*int32)(unsafe.Add(a, _consts[10]))
	if aT <= ak {
		aU = ak
		goto r
	}
	al = ak
s:
	if al != 0 {
		goto t
	}
	I = 8
u:
	if I < aT {
		al = I
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = I
	aU = I
r:
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[11]))
	aV = Fn906(m, cx, aU*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[11])) = aV
	if aV != 0 {
		goto v
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(l0))) = bu
	m.G0 = b + 1264
	return
c:
	goto w
a:
	cI = int32(m.ExcTag)
	er = int64(m.ExcVals[0])
	m.ExcPending = 0
	if cI == 0 {
		goto x
	}
	m.ExcPending = 1
y:
	return
g:
	if aZ != 0 {
		goto z
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = br
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1256)) = k
	a0 = F & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1235)) = uint8(a0)
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eg
	Fn1689(m, b+768, b+104, b+88, b+72, b+56)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1256)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+1235)) = uint8(a0)
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ek = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bt
	Fn451(m, b+736, l1, b+40, b+24, b+8)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = cD + -1
	goto c
b:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cf = *(*int32)(unsafe.Add(a, uint32(n)))
	if cf == 7 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(j))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = 4607182418800017408
B:
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1256)) = r
	cg = E & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1235)) = uint8(cg)
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dU
	Fn2612(m, b+800, b+280, 69320, 1064888)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+800))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(j))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(base.B2i32(ci != 7) | base.B2i32(base.I32_trunc_sat_f64_u(cW) != 0))
C:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if 1 < uint64(bo+-1) {
		goto D
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	bb = float64(0)
	if base.F64_gt(ba, bb)|base.F64_lt(ba, bb) == 1 {
		goto l
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = r
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bp
	cX = *(*float64)(unsafe.Add(a, uint32(p)))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = cX
	if bp != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1256)) = r
	cp = E & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1235)) = uint8(cp)
	Fn2501(m, 42, 67560)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto b
F:
	ce = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = ae + -1
	dR = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dR
	dS = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dS
	E = af
	n = P
	v = Q
	o = R
	p = S
	j = T
	r = W
	goto k
f:
	if aM != 0 {
		goto G
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bn
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1256)) = A
	V = U & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1235)) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = X
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = du
	Fn1689(m, b+1056, b+472, b+456, b+440, b+424)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = A
	dv = int64(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*int64)(unsafe.Add(a, uint32(u))) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = z
	cU = *(*float64)(unsafe.Add(a, uint32(z)))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cU
	*(*uint8)(unsafe.Add(a, uint32(b)+1235)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1256)) = A
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dx
	Fn2612(m, b+880, b+408, 67856, 1267784)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ap
	dy = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dy
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	if base.I32_wrap_i64(ap) == 7 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(l))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = 4607182418800017408
I:
	*(*int64)(unsafe.Add(a, uint32(u))) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = a7
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1256)) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+1235)) = uint8(V)
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Y
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dE
	Fn1689(m, b+848, b+392, b+376, b+360, b+344)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1256)) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+1235)) = uint8(V)
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dI = *(*int64)(unsafe.Add(a, uint32(l3)))
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dH
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dK
	Fn451(m, b+832, l1, b+328, b+312, b+296)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[9]))
	aO = b8 + -1
K:
	*(*int32)(unsafe.Add(a, _consts[9])) = aO + -1
	E = U
	n = C
	v = u
	o = y
	p = z
	j = l
	r = A
	goto k
e:
	bW = 0
	ae = *(*int32)(unsafe.Add(a, _consts[9]))
	af = base.B2i32(ad == bW)
	if ad != 0 {
		goto F
	}
	bX = 0
	aF = ae + 1
	*(*int32)(unsafe.Add(a, _consts[9])) = aF
	bY = *(*int32)(unsafe.Add(a, _consts[10]))
	if ae < bY {
		aJ = aF
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = P
	*(*uint8)(unsafe.Add(a, uint32(b)+1235)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+1256)) = W
	bZ = 0
	aG = *(*int32)(unsafe.Add(a, _consts[9]))
	ag = *(*int32)(unsafe.Add(a, _consts[10]))
	if aG <= ag {
		aH = ag
		goto L
	}
	ah = ag
M:
	if ah != 0 {
		goto N
	}
	H = 8
O:
	if H < aG {
		ah = H
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = H
	aH = H
L:
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[11]))
	aI = Fn906(m, b1, aH*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[11])) = aI
	if aI != 0 {
		goto P
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 37
	q = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = q
	bB = *(*int32)(unsafe.Add(a, _consts[0]))
	K = bB + l1
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(K)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bg
	cR = *(*float64)(unsafe.Add(a, uint32(K)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+1235)) = uint8(e)
	w = b + 1128
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = w
	x = b + 1144
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+1256)) = q
	s = K + 2752
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = s
	t = K + 2744
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bg
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dc
	Fn2612(m, b+960, b+616, 67848, 1267568)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+1256)) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+1235)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bi
	ar = b + 1136
	bD = 2
	as = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(as<<1)+uint32(_consts[15]))))
	aa = as * 12
	L = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[16])))
	bE = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[17])))
	if uint32(bE) <= uint32(L) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[16]))) = L + at
	bF = *(*int32)(unsafe.Add(a, _consts[18]))
	bG = 7
	*(*uint8)(unsafe.Add(a, uint32(bF+int32(uint32(L)>>4)))) = uint8(bG)
	N = L
R:
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ar))) = base.F64_convert_i32_u(N)
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[0]))
	O = bJ + N
	*(*uint16)(unsafe.Add(a, uint32(O)+2)) = uint16(bD)
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(bI)
	*(*int64)(unsafe.Add(a, uint32(O)+4)) = 65536
	au = N + 16
	av = 2147483647
	if uint32(au) < uint32(av) {
		goto S
	}
	aw = av
T:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aw
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = de
	D = b + 1160
	bK = *(*int32)(unsafe.Add(a, uint32(b)+1160))
	if bK != 7 {
		goto U
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.I32_trunc_sat_f64_u(cS) == 0 {
		goto V
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+1256)) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+1235)) = uint8(e)
	df = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dg
	Fn2612(m, b+944, b+600, 69320, 1267640)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bj
W:
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+1256)) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+1235)) = uint8(e)
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dk
	Fn1531(m, b+928, b+584, 69320, b+568, 1064816, 1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = q
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bl
	cT = *(*float64)(unsafe.Add(a, uint32(t)))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cT
	if bl != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+1256)) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+1235)) = uint8(e)
	Fn2501(m, 42, 67560)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto b
q:
	if ao == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1256)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+1235)) = uint8(e)
	da = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = db
	bA = Fn2487(m, b+632)
	a = m.M
	if bA == 0 {
		goto i
	}
	goto h
Q:
	bH = Fn2503(m, at, 7)
	a = m.M
	N = bH
	goto R
S:
	aw = au
	goto T
V:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = 0
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+1256)) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+1235)) = uint8(e)
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = do
	Fn1531(m, b+912, b+552, 67848, b+536, 1267712, 1)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = 0
	ax = *(*int32)(unsafe.Add(a, _consts[9]))
	ay = ax + 1
	*(*int32)(unsafe.Add(a, _consts[9])) = ay
	dp = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dq
	bQ = *(*int32)(unsafe.Add(a, _consts[10]))
	if ax < bQ {
		aC = ay
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+1256)) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+1235)) = uint8(e)
	bR = 0
	az = *(*int32)(unsafe.Add(a, _consts[9]))
	ab = *(*int32)(unsafe.Add(a, _consts[10]))
	if az <= ab {
		aA = ab
		goto Y
	}
	ac = ab
Z:
	if ac != 0 {
		goto aa
	}
	G = 8
ab:
	if G < az {
		ac = G
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = G
	aA = G
Y:
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[11]))
	aB = Fn906(m, bT, aA*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[11])) = aB
	if aB != 0 {
		goto ac
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bV = *(*int32)(unsafe.Add(a, _consts[11]))
	aD = bV + aC*164 + -164
	aE = b + 716
	if aE == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	ad = 0
	P = D
	Q = w
	R = s
	S = t
	T = x
	W = q
	goto e
ac:
	bU = *(*int32)(unsafe.Add(a, _consts[9]))
	aC = bU
	goto n
aa:
	G = ac << 1
	goto ab
ad:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	b3 = *(*int32)(unsafe.Add(a, _consts[11]))
	aK = b3 + aJ*164 + -164
	aL = b + 716
	if aL == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	U = af
	aM = 0
	C = P
	u = Q
	y = R
	z = S
	l = T
	A = W
	goto f
P:
	b2 = *(*int32)(unsafe.Add(a, _consts[9]))
	aJ = b2
	goto m
N:
	H = ah << 1
	goto O
ae:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = ca + -1
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1256)) = A
	cb = U & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1235)) = uint8(cb)
	dL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dO = *(*int64)(unsafe.Add(a, uint32(l3)))
	dP = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dN
	dQ = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dQ
	Fn452(m, b+816, b, b+520, b+504, b+488)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, _consts[9]))
	aO = cd
	goto K
H:
	*(*int64)(unsafe.Add(a, uint32(l))) = 2
	aN = base.I32_trunc_sat_f64_u(a7)
	if aN != 0 {
		goto af
	}
	a8 = float64(0)
ag:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = a8
	if aN == 0 {
		goto J
	}
	goto I
af:
	a8 = float64(1)
	goto ag
A:
	cV = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(j))) = 2
	aP = base.I32_trunc_sat_f64_u(cV)
	if aP != 0 {
		goto ah
	}
	a9 = float64(0)
ai:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = a9
	if aP == 0 {
		goto C
	}
	goto B
ah:
	a9 = float64(1)
	goto ai
l:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dY
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1256)) = r
	ai = E & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1235)) = uint8(ai)
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d0
	Fn2612(m, b+1040, b+248, 69320, 1064960)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if cm != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1256)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+1235)) = uint8(ai)
	Fn2501(m, 42, 67560)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto b
D:
	if bo == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1256)) = r
	cj = E & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1235)) = uint8(cj)
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dW
	ck = Fn2487(m, b+264)
	a = m.M
	if ck == 0 {
		goto d
	}
	goto l
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1256)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+1235)) = uint8(ai)
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d4
	Fn1531(m, b+1024, b+232, 69320, b+216, 1269080, 1)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto d
E:
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1256)) = r
	aQ = 1
	aj = E & aQ
	*(*uint8)(unsafe.Add(a, uint32(b)+1235)) = uint8(aj)
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d8
	Fn1531(m, b+784, b+200, 67848, b+184, 1269152, aQ)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ea
	if aj != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1256)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+1235)) = uint8(aj)
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ec
	Fn2499(m, b+168)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto b
j:
	cz = *(*int32)(unsafe.Add(a, _consts[11]))
	aX = cz + aW*164 + -164
	aY = b + 716
	if aY == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	aZ = 0
	goto g
v:
	cy = *(*int32)(unsafe.Add(a, _consts[9]))
	aW = cy
	goto j
t:
	I = al << 1
	goto u
ak:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	cE = 0
	cF = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = cF + -1
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1256)) = k
	cG = F & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1235)) = uint8(cG)
	el = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eo = *(*int64)(unsafe.Add(a, uint32(l3)))
	ep = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = en
	eq = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eq
	Fn452(m, b+720, b, b+152, b+136, b+120)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto c
x:
	a1 = int32(er)
	m.G0 = b
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+4)))
	am = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = b + 716
	a4 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if a4 == 0 {
		goto o
	}
	if a3 == 0 {
		goto o
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(am)))
	if cJ == a3 {
		goto al
	}
	an = 0
am:
	if an != 0 {
		cY = *(*float64)(unsafe.Add(a, uint32(b)+1256))
		cK = *(*int32)(unsafe.Add(a, uint32(b)+1252))
		cL = *(*int32)(unsafe.Add(a, uint32(b)+1248))
		cM = *(*int32)(unsafe.Add(a, uint32(b)+1244))
		cN = *(*int32)(unsafe.Add(a, uint32(b)+1240))
		cO = *(*int32)(unsafe.Add(a, uint32(b)+1236))
		cP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1235)))
		aq = an
		F = cP
		J = a2
		d = cO
		f = cN
		g = cM
		h = cL
		i = cK
		k = cY
		goto p
	}
	Fn20(m, am, a2)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	an = a4
	goto am
}
func Fn451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, u, v, ab, ac, w, ad, ae, x, af, ag, y, g, z, A, ah int64
	var ai, aj, ak, al, am, an, ao, ap, B, h, C, D, aq, ar, as, at int64
	var au, o, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, aO, aP, aQ, E int64
	var aR, b, aS, F, G, p, l, aT, aU, aV, aW, e, aX, n, H, I int32
	var aY, J, aZ, K, L, a0, k, a1, N, a2, O, P, a3, a4, a5, Q int32
	var a6, R, S, a7, a8, q, i, a9, ba, c, T, r, bb, bc, bd, U int32
	var be, bf, V, j, bg, bh, d, W, s, bi, bj, bk, X, bl, Y, bm int32
	var bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, t, bB, bC, Z, aa, bD float64
	f = 0
	aR = m.G0
	b = aR - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[15]))))
	p = F * 12
	l = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16])))
	aT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[17])))
	if uint32(aT) <= uint32(l) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16]))) = l + G
	aU = *(*int32)(unsafe.Add(a, _consts[18]))
	aV = 37
	*(*uint8)(unsafe.Add(a, uint32(aU+int32(uint32(l)>>4)))) = uint8(aV)
	e = l
l:
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aX+e))) = l1
	n = e + 32
	H = 0
m:
	I = 0
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	J = aY + n
	*(*uint8)(unsafe.Add(a, uint32(J+-16))) = uint8(I)
	u = 0
	*(*int64)(unsafe.Add(a, uint32(J+-24))) = u
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	K = aZ + n
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(K+-8))) = u
	L = H + 2
	if 2 != L {
		n = n + 32
		H = L
		goto m
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(a0+e)+4)) = 2
	k = aS + e
	bw = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = bw
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(v)
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto d
	}
	a1 = 0
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	if N == a1 {
		goto d
	}
	if uint32(e) < uint32(N) {
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[6]))
	O = int32(uint32(e) >> 5)
	P = a2 + O&134217472 + O&224
	ab = *(*int64)(unsafe.Add(a, uint32(P)))
	ac = *(*int64)(unsafe.Add(a, uint32(P)+16))
	if ab&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(ac^-1) == 0 {
		goto d
	}
n:
	a3 = *(*int32)(unsafe.Add(a, _consts[7]))
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(a3+int32(uint32(e)>>9)))) = uint8(a4)
d:
	bx = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = bx
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(k)+32)) = uint8(w)
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto e
	}
	a5 = 0
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	if Q == a5 {
		goto e
	}
	if uint32(e) < uint32(Q) {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[6]))
	R = int32(uint32(e) >> 5)
	S = a6 + R&134217472 + R&224
	ad = *(*int64)(unsafe.Add(a, uint32(S)))
	ae = *(*int64)(unsafe.Add(a, uint32(S)+16))
	if ad&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(ae^-1) == 0 {
		goto e
	}
o:
	a7 = *(*int32)(unsafe.Add(a, _consts[7]))
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(a7+int32(uint32(e)>>9)))) = uint8(a8)
e:
	x = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if x != 7 {
		goto p
	}
	by = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(by) == 0 {
		goto f
	}
p:
	q = base.I32_wrap_i64(x)
	if q != 33 {
		goto q
	}
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ag
	i = b + 272
	a9 = 0
	ba = m.G0
	c = ba - 48
	m.G0 = c
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	bz = *(*float64)(unsafe.Add(a, uint32(b+240)))
	r = T + base.I32_trunc_sat_f64_u(bz)
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	if bb == a9 {
		goto r
	}
	bc = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if bc != 0 {
		goto s
	}
r:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = y
b:
	A = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = A
	ah = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ah
	U = base.I32_wrap_i64(A)
	if U == 33 {
		goto t
	}
	if U != 6 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665034322607079424
h:
	m.G0 = c + 48
	ak = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = al
	be = Fn2593(m, b+224, 7576, 6)
	a = m.M
	t = base.F64_convert_i32_s(be)
v:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = t
	if base.F64_eq(t, float64(0)) != 0 {
		goto f
	}
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = an
	Fn2612(m, b+352, b+208, 31232, 1267856)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if V != 33 {
		goto w
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	j = b + 256
	bg = 0
	bh = m.G0
	d = bh - 48
	m.G0 = d
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	bB = *(*float64)(unsafe.Add(a, uint32(b+192)))
	s = W + base.I32_trunc_sat_f64_u(bB)
	bi = *(*int32)(unsafe.Add(a, uint32(s)))
	if bi == bg {
		goto x
	}
	bj = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if bj != 0 {
		goto y
	}
x:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = B
c:
	D = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = D
	aq = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aq
	X = base.I32_wrap_i64(D)
	if X == 33 {
		goto z
	}
	if X != 6 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665034322607079424
i:
	m.G0 = d + 48
	at = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = au
	bl = Fn2593(m, b+176, 7560, 8)
	a = m.M
	aa = base.F64_convert_i32_s(bl)
B:
	if base.F64_eq(aa, float64(0)) != 0 {
		goto f
	}
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if o == 0 {
		goto j
	}
	if o != 7 {
		goto C
	}
	bD = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(bD) == 0 {
		goto j
	}
C:
	Y = *(*int32)(unsafe.Add(a, _consts[19]))
	bm = Fn2579(m, Y+422, e)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(bm)
	bo = Fn2579(m, Y+423, e)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(bo)
	if base.I32_wrap_i64(o) != 32 {
		goto D
	}
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	Fn1421(m, b+304, b+80, b+64, b+48)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
g:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	m.G0 = b + 368
	return
k:
	aW = Fn2503(m, G, 37)
	a = m.M
	e = aW
	goto l
j:
	Fn2501(m, 42, 68376)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bt = *(*int32)(unsafe.Add(a, uint32(k)))
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aQ
	Fn453(m, b+352, bt, b+32, b+16, b)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto g
q:
	t = base.F64_convert_i32_u(base.B2i32(2 < uint32(q&-5)) & base.B2i32(q&-129 != 67))
	goto v
s:
	bd = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = *(*int64)(unsafe.Add(a, uint32(T+bd)))
	if g == 0 {
		z = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = z
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = z
		goto b
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
		goto b
	}
	if g&4398046511104 != 0 {
		Fn2482(m, c+32, g)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto b
u:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665051914793123840
	goto h
t:
	ai = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aj
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	bA = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bA))
	goto h
a:
	return
w:
	if V == 6 {
		goto E
	}
	Z = float64(0)
F:
	aa = Z
	goto B
y:
	bk = *(*int32)(unsafe.Add(a, uint32(s)+4))
	h = *(*int64)(unsafe.Add(a, uint32(W+bk)))
	if h == 0 {
		C = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = C
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = C
		goto c
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
		goto c
	}
	if h&4398046511104 != 0 {
		Fn2482(m, d+32, h)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto c
A:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665051914793123840
	goto i
z:
	ar = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = as
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	bC = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bC))
	goto i
E:
	Z = float64(1)
	goto F
D:
	aB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aC
	Fn2612(m, b+288, b+160, 31232, 1476152)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aF
	Fn1689(m, b+304, b+144, b+128, b+112, b+96)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d, e, s, t, u, v, w, x, y, z, A, B, C, D, E int64
	var F, f, g, G, H, h, i, I, J, K, L, j, k, N, O, P int64
	var Q, R, S, T, U, V, W, X, Y, l int64
	var Z, b, aa, ab, ac, ad, ae, af, ag, ah, n, o, ai, aj, ak, al int32
	var am, an, ao, ap int32
	var p, q, r float64
	c = 0
	Z = m.G0
	b = Z - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa == 0 {
		goto e
	}
	d = 4679447270779781120
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	Fn1531(m, b+320, b+272, 68536, b+256, 1267928, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	Fn1531(m, b+320, b+240, 4392, b+224, 1268000, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	Fn454(m, b+320, b+208)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ae == 0 {
		goto f
	}
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	Fn1531(m, b+320, b+192, 97256, b+176, 1268144, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	Fn2612(m, b+320, b+160, 68600, 1268216)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+320))
	f = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l3))) = p
	g = f & 4294967295
	if g != 7 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(p) == 0 {
		goto d
	}
g:
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	Fn2612(m, b+352, b+144, 4208, 1268288)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	q = *(*float64)(unsafe.Add(a, uint32(l3)))
	r = *(*float64)(unsafe.Add(a, uint32(b)+352))
	i = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if i != 1 {
		goto h
	}
	if h != 1 {
		goto b
	}
	if base.F64_ne(r, q) != 0 {
		goto b
	}
c:
	j = 7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = k
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	Fn1531(m, b+336, b+96, 68600, b+80, 1268360, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
d:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	m.G0 = b + 368
	return
i:
	Fn2501(m, 42, 67560)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	P = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	Fn2612(m, b+336, b+64, 4208, 1268432)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if g == 0 {
		goto i
	}
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	Fn1531(m, b+320, b+48, 4208, b+32, 1268504, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Fn450(m, b+320, l1, b+16, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto d
f:
	Fn2501(m, 42, 67560)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2501(m, 42, 67560)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	n = base.I32_wrap_i64(h)
	o = base.I32_wrap_i64(i)
	if o&-129 != 67 {
		goto j
	}
	if n&-129 == 67 {
		goto k
	}
j:
	if o != n {
		goto b
	}
	if base.I32_trunc_sat_f64_u(r) == base.I32_trunc_sat_f64_u(q) {
		goto c
	}
	goto b
k:
	I = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	ai = Fn2594(m, b+128, b+112)
	a = m.M
	if ai == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, X, bG, bH, Y, Z, x, bI, bJ, bK, bL, aa, bM, y, z, bN int64
	var bO, ab, bP, bQ, bR, bS, ac, bT, ad, bU, bV, bW, bX, ae, af, bY int64
	var bZ, b0, ag, j, b1, b2, b3, b4, k, b5, b6, b7, b8, b9, ca, cb int64
	var cc, cd, ce, cf, cg, ch, ci, A, cj, ck, cl, cm, cn, B, co, cp int64
	var cq, cr, cs, ct, cu, ah, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int64
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, C int64
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, ai, aj, c7 int64
	var c8, ak, c9, da, db, al, am, l, an, ao, ap, dc, g, dd, de, df int64
	var dg, dh, di, D, dj, dk, dl, dm, dn, do, dp, dq, dr, n, ds, dt int64
	var du, dv, dw, dx, dy, dz, aq, dA, ar, dB, dC, dD, dE, dF, dG, dH int64
	var dI, dJ, dK, dL, dM, dN, as, at, dO, dP, dQ, dR, dS, dT, dU, dV int64
	var dW, dX, E, dY, dZ, d0, d1, d2, d3, d4, d5, d6, o, d7, d8, d9 int64
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, au, ej, ek, el, em, en, eo int64
	var ep, eq, er, es, et, eu, ev, ew, ex, av, ey, ez, eA, eB, eC, eD int64
	var eE, eF, eG, eH, eI, eJ, eK, aw, ax, eL, eM, eN, eO, eP, eQ, ay int64
	var az, eR, eS, eT, aA, eU, eV, aB, eW, eX, eY, aC, eZ, e0, aD, e1 int64
	var e2, e3 int64
	var e4, b, e, aE, aF, F, s, e5, e6, e7, e8, f, e9, aG, fa, aH int32
	var fb, d, fc, aI, fd, aJ, aK, fe, ff, fg, t, fh, G, fi, fj, fk int32
	var fl, fm, aL, fn, aM, H, fo, fp, fq, fr, fs, ft, aN, aO, I, fu int32
	var fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, J, fG, aP, fH, fI int32
	var aQ, aR, K, fJ, fK, fL, fM, aS, aT, aU, L, fN, fO, fP, fQ, aV int32
	var aW, aX, N, u, fR, fS, fT, r, v, aY, fU, fV, fW, fX, fY, aZ int32
	var fZ, f0, f1, f2, f3, f4, f5, a0, f6, f7, f8, f9, ga, gb, gc, a1 int32
	var gd, ge, gf, gg, gh, gi, gj, a2, gk, a3, O, gl, gm, gn, gp, gq int32
	var gr, gs, gt, gu, gv, gw, gx, gy, a4, a5, P, gz, gA, gB, gC, a6 int32
	var a7, a8, Q, gD, a9, gE, gF, gG, ba, bb, bc, R, gH, bd, gI, gJ int32
	var gK, gL, be, gM, S, h, T, bf, bg, gN, gO, p, gP, gQ, bh, bi float64
	var bj, bk, gR, bl, bm, gS, U, i, bn, bo, V, bp, gT, bq, gU, br float64
	var bs, gV, w, bt, bu, gW, bv, gX, q, bw, bx, gY, by, W, bz, gZ float64
	var g0, g1, g2, bA, bB, g3, g4, bC, bD, g5, bE, bF float64
	c = 0
	e4 = m.G0
	b = e4 - 2032
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aE<<1)+uint32(_consts[15]))))
	F = aE * 12
	s = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[16])))
	e5 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[17])))
	if uint32(e5) <= uint32(s) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[16]))) = s + aF
	e6 = *(*int32)(unsafe.Add(a, _consts[18]))
	e7 = 37
	*(*uint8)(unsafe.Add(a, uint32(e6+int32(uint32(s)>>4)))) = uint8(e7)
	f = s
H:
	e9 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(e9+f))) = l1
	aG = 0
	fa = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = fa + f + aG
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aH)+16)) = uint8(aG)
	fb = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(fb+f)+4)) = 1
	d = e + f
	gK = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = gK
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(X)
	if uint32(base.I32_wrap_i64(X)) < 3 {
		goto f
	}
	fc = 0
	aI = *(*int32)(unsafe.Add(a, _consts[5]))
	if aI == fc {
		goto f
	}
	if uint32(f) < uint32(aI) {
		goto I
	}
	fd = *(*int32)(unsafe.Add(a, _consts[6]))
	aJ = int32(uint32(f) >> 5)
	aK = fd + aJ&134217472 + aJ&224
	bG = *(*int64)(unsafe.Add(a, uint32(aK)))
	bH = *(*int64)(unsafe.Add(a, uint32(aK)+16))
	if bG&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(bH^-1) == 0 {
		goto f
	}
I:
	fe = *(*int32)(unsafe.Add(a, _consts[7]))
	ff = 1
	*(*uint8)(unsafe.Add(a, uint32(fe+int32(uint32(f)>>9)))) = uint8(ff)
f:
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if Y == 0 {
		goto p
	}
	if Y != 7 {
		goto J
	}
	gL = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(gL) == 0 {
		goto p
	}
J:
	Z = 7
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = x
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bL
	fg = 0
	t = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn1691(m, b+1936, b+1488)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1960)))
	if aa != 7 {
		goto K
	}
	if base.I32_trunc_sat_f64_u(be) == 0 {
		i = float64(0)
		goto c
	}
K:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	gM = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	y = bM
	z = aa
	G = fg
	S = be
	h = float64(0)
	T = gM
q:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bO
	Fn2612(m, b+1984, b+1472, 4384, 1132352)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if 1 < uint64(ab+-1) {
		goto L
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) != 1 {
		goto g
	}
	i = h
c:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cT
	Fn2612(m, b+2016, b+1056, 4384, 1132784)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = C
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = cU
	if 1 < uint64(C+-1) {
		goto M
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	bo = float64(0)
	if base.F64_gt(bn, bo)|base.F64_lt(bn, bo) == 1 {
		goto r
	}
s:
	fY = *(*int32)(unsafe.Add(a, uint32(b)+1960))
	if fY != 7 {
		goto t
	}
	gV = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	if base.I32_trunc_sat_f64_u(gV) != 0 {
		goto t
	}
	aZ = 0
	w = i
N:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = di
	Fn2612(m, b+2016, b+432, 4384, 1132856)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = D
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dj
	if 1 < uint64(D+-1) {
		goto O
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) != 1 {
		goto h
	}
P:
	aC = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aC
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(e+ba)))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(bb)
	bc = e + bb
	R = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+2048)))
	g5 = *(*float64)(unsafe.Add(a, uint32(bc)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = base.I64_extend_i32_u(R) & 255
	if 1 < uint32((R+-1)&255) {
		goto Q
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	bF = float64(0)
	if base.F64_gt(bE, bF)|base.F64_lt(bE, bF) == 1 {
		goto i
	}
b:
	m.G0 = b + 2032
	return
G:
	e8 = Fn2503(m, aF, 37)
	a = m.M
	f = e8
	goto H
p:
	aV = 72
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aW<<1)+uint32(_consts[15]))))
	N = aW * 12
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[16])))
	fR = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[17])))
	if uint32(fR) <= uint32(u) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[16]))) = u + aX
	fS = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*uint8)(unsafe.Add(a, uint32(fS+int32(uint32(u)>>4)))) = uint8(aV)
	r = u
S:
	v = e + r
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = r + 16
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = aY
	al = 4639516856749654016
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = al
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	Fn2574(m, r, aY, b+144)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = l
	an = 4639516856749654016
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = l
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ao
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(r)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dc
	Fn776(m, b+1984, b+128, b+112, b+96, b+80)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = de
	Fn984(m, b+1648, b+64, b+48, b+32, b+16)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b))) = dg
	Fn2499(m, b)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
T:
	i = U
	goto c
g:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bS
	Fn2612(m, b+2016, b+1440, 30856, 1132424)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ac
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bT
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = h
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ad
	if ac != ad {
		goto U
	}
	gN = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	if base.F64_gt(gN, h) != 0 {
		goto u
	}
V:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bZ
	Fn2612(m, b+1904, b+1392, 87808, 1132496)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = b0
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ag
	gO = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	j = ag
	p = gO
	aM = base.B2i32(base.I32_wrap_i64(z) == 7)
	H = base.B2i32(base.I32_trunc_sat_f64_u(S) == 0)
W:
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = b4
	Fn2612(m, b+1920, b+1376, 4392, 1132568)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	if G&1 != 0 {
		goto X
	}
	fp = Fn2579(m, t+360, f)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(fp)
X:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = k
	fr = *(*int32)(unsafe.Add(a, uint32(d)))
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = k
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ce
	Fn28(m, b+1888, b+1360, fr, b+1344, b+1328, b+1312, b+1296, b+1280, b+1264)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	ft = *(*int32)(unsafe.Add(a, uint32(b)+1896))
	if ft != 7 {
		goto v
	}
	gP = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	if base.I32_trunc_sat_f64_u(gP) != 0 {
		goto v
	}
	if aM != 0 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = 0
	i = h
	goto c
L:
	if ab == 0 {
		goto g
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bQ
	fj = Fn2487(m, b+1456)
	a = m.M
	if fj != 0 {
		i = h
		goto c
	}
	goto g
u:
	ae = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ae
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ae
	aL = 1
	j = y
	p = T
	aM = aL
	H = aL
	goto W
U:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bX
	fl = Fn2606(m, b+1424, b+1408)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	if fl != 1 {
		goto V
	}
	goto u
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 37
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(aN)
	aO = e + aN
	I = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+16)))
	gQ = *(*float64)(unsafe.Add(a, uint32(aO)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = gQ
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = base.I64_extend_i32_u(I) & 255
	if 1 < uint32((I+-1)&255) {
		goto Z
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	bi = float64(0)
	if base.F64_gt(bh, bi)|base.F64_lt(bh, bi) == 1 {
		goto w
	}
j:
	A = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = A
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cj
	if 1 < uint64(A+-1) {
		goto aa
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	bk = float64(0)
	if base.F64_gt(bj, bk)|base.F64_lt(bj, bk) == 1 {
		goto x
	}
k:
	B = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = B
	co = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = co
	if 1 < uint64(B+-1) {
		goto ab
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	bm = float64(0)
	if base.F64_gt(bl, bm)|base.F64_lt(bl, bm) == 1 {
		goto y
	}
l:
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = h
	fB = *(*int32)(unsafe.Add(a, uint32(d)))
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cy = *(*int64)(unsafe.Add(a, uint32(l3)))
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cx
	Fn499(m, b+2016, fB, b+1152, b+1136, b+1120)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(l3))) = cB
	fD = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	switch fD {
	case 0:
		goto ac
	default:
	case 7:
		goto ad
	}
ae:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cH
	Fn1531(m, b+2016, b+1104, 87808, b+1088, 1132712, 1)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cJ
	J = b + 1920
af:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = cN
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = j
	cO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cP
	Fn1691(m, b+2016, b+1072)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cR
	U = base.F64_add(h, float64(1))
	aP = 1
	if base.I32_wrap_i64(j) != 7 {
		y = j
		z = j
		G = aP
		S = p
		h = U
		T = p
		goto q
	}
	if base.I32_trunc_sat_f64_u(p) != 0 {
		y = j
		z = j
		G = aP
		S = p
		h = U
		T = p
		goto q
	}
	goto T
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(H)
	if H == 0 {
		i = h
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = p
	i = h
	goto c
w:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ci
	goto j
Z:
	if I&255 == 0 {
		goto j
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cg
	fu = Fn2487(m, b+1248)
	a = m.M
	if fu == 0 {
		goto j
	}
	goto w
x:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cn
	Fn2612(m, b+1856, b+1216, 87824, 1132640)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 2
	fx = *(*int32)(unsafe.Add(a, uint32(b)+1864))
	gR = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(base.B2i32(fx == 7) & base.B2i32(base.I32_trunc_sat_f64_u(gR) == 0))
	goto k
aa:
	if A == 0 {
		goto k
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cl
	fv = Fn2487(m, b+1232)
	a = m.M
	if fv == 0 {
		goto k
	}
	goto x
y:
	fz = *(*int32)(unsafe.Add(a, uint32(d)))
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cu
	Fn497(m, b+2016, fz, b+1184, b+1168)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	goto l
ab:
	if B == 0 {
		goto l
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cq
	fy = Fn2487(m, b+1200)
	a = m.M
	if fy == 0 {
		goto l
	}
	goto y
ac:
	Fn2501(m, 42, 67560)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	gS = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if base.I32_trunc_sat_f64_u(gS) != 0 {
		goto ae
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cD
	J = b + 1888
	goto af
r:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = cY
	aR = e + aQ
	K = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+16)))
	V = *(*float64)(unsafe.Add(a, uint32(aR)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = base.I64_extend_i32_u(K) & 255
	if 1 < uint32((K+-1)&255) {
		goto ag
	}
	bp = float64(0)
	if base.F64_gt(V, bp)|base.F64_lt(V, bp) == 1 {
		goto z
	}
d:
	aj = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aj
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(aS)
	aT = *(*int32)(unsafe.Add(a, uint32(e+aS)))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(aT)
	aU = e + aT
	L = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+2048)))
	gU = *(*float64)(unsafe.Add(a, uint32(aU)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = base.I64_extend_i32_u(L) & 255
	if 1 < uint32((L+-1)&255) {
		goto ah
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	bs = float64(0)
	if base.F64_gt(br, bs)|base.F64_lt(br, bs) == 1 {
		goto A
	}
	goto b
M:
	if C == 0 {
		goto s
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cW
	fI = Fn2487(m, b+1040)
	a = m.M
	if fI == 0 {
		goto s
	}
	goto r
z:
	fK = *(*int32)(unsafe.Add(a, uint32(b)+2008))
	if fK != 7 {
		goto m
	}
	gT = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	if base.I32_trunc_sat_f64_u(gT) == 0 {
		goto d
	}
m:
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c4
	Fn497(m, b+2016, aQ, b+1008, b+992)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c6
	Fn2612(m, b+2016, b+976, 87808, 1113056)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ai
	bq = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = bq
	if base.I32_wrap_i64(ai) != 7 {
		goto m
	}
	if base.I32_trunc_sat_f64_u(bq) != 0 {
		goto m
	}
	goto d
ag:
	if K&255 == 0 {
		goto d
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c0
	fJ = Fn2487(m, b+1024)
	a = m.M
	if fJ == 0 {
		goto d
	}
	goto z
A:
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = i
	fO = *(*int32)(unsafe.Add(a, uint32(d)))
	fP = *(*int32)(unsafe.Add(a, uint32(e+fO)))
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	da = *(*int64)(unsafe.Add(a, uint32(l2)))
	db = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c9
	Fn494(m, b+1856, fP, b+944, b+928)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	goto b
ah:
	if L&255 == 0 {
		goto b
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c8
	fN = Fn2487(m, b+960)
	a = m.M
	if fN == 0 {
		goto b
	}
	goto A
R:
	fT = Fn2503(m, aX, aV)
	a = m.M
	r = fT
	goto S
t:
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dT
	Fn498(m, b+2016, b+912)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = dV
	a1 = 0
	q = i
ai:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dX
	Fn2612(m, b+2016, b+896, 4384, 1133072)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = E
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dY
	if 1 < uint64(E+-1) {
		goto aj
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	bx = float64(0)
	if base.F64_gt(bw, bx)|base.F64_lt(bw, bx) != 1 {
		goto n
	}
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 37
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(a4)
	a5 = e + a4
	P = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+16)))
	g2 = *(*float64)(unsafe.Add(a, uint32(a5)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = base.I64_extend_i32_u(P) & 255
	if 1 < uint32((P+-1)&255) {
		goto al
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	bB = float64(0)
	if base.F64_gt(bA, bB)|base.F64_lt(bA, bB) == 1 {
		goto B
	}
o:
	aA = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aA
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(a6)
	a7 = *(*int32)(unsafe.Add(a, uint32(e+a6)))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(a7)
	a8 = e + a7
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+2048)))
	g4 = *(*float64)(unsafe.Add(a, uint32(a8)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = base.I64_extend_i32_u(Q) & 255
	if 1 < uint32((Q+-1)&255) {
		goto am
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) == 1 {
		goto C
	}
	goto b
h:
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dp
	Fn2612(m, b+2016, b+352, 4392, 1132928)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dr
	if aZ&1 != 0 {
		goto an
	}
	f2 = Fn2579(m, t+359, f)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(f2)
an:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = n
	f4 = *(*int32)(unsafe.Add(a, uint32(d)))
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = n
	du = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dz
	Fn27(m, b+2016, b+336, f4, b+320, b+304, b+288, b+272, b+256)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aq
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = dA
	if base.I32_wrap_i64(aq) == 7 {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = 4607182418800017408
ap:
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = w
	f6 = *(*int32)(unsafe.Add(a, uint32(d)))
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dE = *(*int64)(unsafe.Add(a, uint32(l3)))
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dD
	Fn499(m, b+2016, f6, b+240, b+224, b+208)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(l3))) = dH
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	switch f8 {
	case 0:
		goto aq
	default:
	case 7:
		goto ar
	}
as:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dN
	Fn1531(m, b+2016, b+192, 87808, b+176, 1133000, 1)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
at:
	as = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = as
au:
	dO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dP
	Fn1691(m, b+2016, b+160)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = dR
	aZ = 1
	w = base.F64_add(w, float64(1))
	goto N
O:
	if D == 0 {
		goto h
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dl
	f0 = Fn2487(m, b+416)
	a = m.M
	if f0 != 0 {
		goto P
	}
	goto h
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 2
	gW = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	a0 = base.I32_trunc_sat_f64_u(gW)
	if a0 != 0 {
		goto av
	}
	bv = float64(0)
aw:
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = bv
	if a0 == 0 {
		goto au
	}
	goto ap
av:
	bv = float64(1)
	goto aw
aq:
	Fn2501(m, 42, 67560)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	gX = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if base.I32_trunc_sat_f64_u(gX) != 0 {
		goto as
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dJ
	goto at
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = q
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d4
	Fn2612(m, b+2016, b+768, 4392, 1133144)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = d6
	if a1&1 != 0 {
		goto ax
	}
	gg = Fn2579(m, t+361, f)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(gg)
ax:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = o
	gi = *(*int32)(unsafe.Add(a, uint32(d)))
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = o
	eb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ei
	Fn29(m, b+2016, b+752, gi, b+736, b+720, b+704, b+688, b+672, b+656, b+640)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = au
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ej
	if base.I32_wrap_i64(au) == 7 {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = 4607182418800017408
az:
	gk = *(*int32)(unsafe.Add(a, uint32(d)))
	a3 = e + gk
	O = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+16)))
	W = *(*float64)(unsafe.Add(a, uint32(a3)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = base.I64_extend_i32_u(O) & 255
	if 1 < uint32((O+-1)&255) {
		goto aA
	}
	bz = float64(0)
	if base.F64_gt(W, bz)|base.F64_lt(W, bz) == 1 {
		goto D
	}
e:
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = av
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = q
	gt = *(*int32)(unsafe.Add(a, uint32(d)))
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eB = *(*int64)(unsafe.Add(a, uint32(l3)))
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eA
	Fn499(m, b+2016, gt, b+528, b+512, b+496)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(l3))) = eE
	gv = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	switch gv {
	case 0:
		goto aB
	default:
	case 7:
		goto aC
	}
aD:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eK
	Fn1531(m, b+2016, b+480, 87808, b+464, 1133432, 1)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
aE:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aw
aF:
	eL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eM
	Fn1691(m, b+2016, b+448)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eO
	a1 = 1
	q = base.F64_add(q, float64(1))
	goto ai
aj:
	if E == 0 {
		goto n
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d0
	ge = Fn2487(m, b+880)
	a = m.M
	if ge != 0 {
		goto ak
	}
	goto n
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = 2
	gY = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	a2 = base.I32_trunc_sat_f64_u(gY)
	if a2 != 0 {
		goto aG
	}
	by = float64(0)
aH:
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = by
	if a2 == 0 {
		goto aF
	}
	goto az
aG:
	by = float64(1)
	goto aH
D:
	em = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = en
	Fn2612(m, b+1776, b+608, 87824, 1133216)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	gn = *(*int32)(unsafe.Add(a, uint32(b)+1784))
	if gn != 7 {
		goto aI
	}
	gZ = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	if base.I32_trunc_sat_f64_u(gZ) == 0 {
		goto e
	}
aI:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ep
	Fn2612(m, b+2016, b+592, 68296, 1133288)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	gq = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if gq != 7 {
		goto E
	}
	g0 = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	if base.I32_trunc_sat_f64_u(g0) != 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = q
aJ:
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ex
	Fn1701(m, b+2016, b+560, b+544)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	goto e
aA:
	if O&255 == 0 {
		goto e
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = el
	gl = Fn2487(m, b+624)
	a = m.M
	if gl == 0 {
		goto e
	}
	goto D
E:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = er
	Fn2612(m, b+1744, b+576, 68296, 1133360)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = et
	goto aJ
aB:
	Fn2501(m, 42, 67560)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	g1 = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if base.I32_trunc_sat_f64_u(g1) != 0 {
		goto aD
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eG
	goto aE
F:
	Fn2501(m, 42, 68376)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	if ay == 0 {
		goto F
	}
	if ay != 7 {
		goto aK
	}
	g3 = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	if base.I32_trunc_sat_f64_u(g3) == 0 {
		goto F
	}
aK:
	gA = Fn2579(m, t+365, f)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(gA)
	az = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = az
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eT
	Fn1700(m, b+2016, b+848, b+832)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	goto o
al:
	if P&255 == 0 {
		goto o
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eQ
	gz = Fn2487(m, b+864)
	a = m.M
	if gz == 0 {
		goto o
	}
	goto B
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = q
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aB
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(a9)
	gE = *(*int32)(unsafe.Add(a, uint32(e+a9)))
	eW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aB
	Fn494(m, b+2016, gE, b+800, b+784)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	goto b
am:
	if Q&255 == 0 {
		goto b
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eV
	gD = Fn2487(m, b+816)
	a = m.M
	if gD == 0 {
		goto b
	}
	goto C
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = w
	aD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aD
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(bd)
	gI = *(*int32)(unsafe.Add(a, uint32(e+bd)))
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aD
	Fn494(m, b+2016, gI, b+384, b+368)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	goto b
Q:
	if R&255 == 0 {
		goto b
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e0
	gH = Fn2487(m, b+400)
	a = m.M
	if gH == 0 {
		goto b
	}
	goto i
	goto i
}
func Fn547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var c, bI, bJ, bK, bL, bM, bN, bO, I, bP, bQ, bR, J, bS, bT, K int64
	var bU, bV, L, N, O, g, P, Q, R, S, bW, bX, bY, bZ, b0, b1 int64
	var b2, T, U, V, W, b3, b4, X, b5, b6, b7, b8, b9, ca, cb, cc int64
	var cd, ce, d, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr int64
	var cs, ct, cu, Y, Z, cv, aa, cw, cx, cy, ab, ac, ad, ae, af, ag int64
	var ah, ai, aj, ak, cz, cA, cB, cC, cD, cE, al, am, an, ao, cF, cG int64
	var cH, cI, cJ, cK, cL, cM, q, cN, cO, cP, cQ, cR, ap, cS, cT, aq int64
	var ar, as, at, au, av, aw, ax, cU, cV, cW, cX, cY, cZ, ay, az, c0 int64
	var c1, c2, c3, c4, c5, c6, c7, aA, aB, r, s, aC, aD, c8, c9, da int64
	var db, dc, dd, t, de, df, dg, dh, di, u, dj, aE, dk, dl, dm, dn int64
	var aF, aG, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, aH, dA int64
	var dB, dC, dD, dE, dF, aI, dG, dH, dI, dJ, dK, dL, aJ, dM, dN, aK int64
	var dO, dP, aL, aM, aN, aO, dQ, dR, dS, dT, dU, dV, aP, aQ, dW, dX int64
	var dY, dZ, d0, d1, d2, d3, aR, d4, d5, d6, d7, d8, d9, ea, eb, ec int64
	var ed, ee, aS, aT, v, w, aU, aV, ef, eg, eh, ei, aW, aX, x, y int64
	var aY, aZ, ej, ek, el, em, a0, en, eo, ep, eq, z, A, a1, a2, er int64
	var es, a3, a4, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, a5, eD, eE int64
	var eF, eG, eH, B, C, a6, a7, eI, eJ, eK, eL, eM, eN, eO, eP, eQ int64
	var eR, eS, eT, eU, eV, a8, eW, a9, ba, eX, eY, bb, eZ, e0, e1, bc int64
	var e2, e3, e4, e5, e6, bd int64
	var e7, a, e8, e9, fa, be, bf, bg, k, h, fb, fc, fd, fe, ff, fg int32
	var fh, bh, l, n, fi, fj, fk, fl, fm, bi, e, fn, fo, fp, bj, fq int32
	var fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG int32
	var fH, fI, fJ, fK, fL, bk, bl, fM, o, fN, fO, fP, fQ, fR, fS, fT int32
	var fU, fV, fW, fX, fY, D, fZ, E, f0, f1, f2, f3, f4, f5, f6, f7 int32
	var f8, f9, ga, gb, p, gc, gd, ge, gf, gg, gh, bm, bn, bo, gi, gj int32
	var gk int32
	var i, bp, F, bq, G, gl, br, bs, gm, gn, f, gp, gq, bt, bu, bv float64
	var bw, bx, by, bz, bA, bB, gr, gs, bC, bD, bE, bF, gt, j, bG, H float64
	var bH float64
	_ = fi
	c = 0
	e7 = m.G0
	a = e7 - 2464
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = c
	bI = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = bJ
	Fn2612(m, a+2448, a+1856, 97256, 1322072)
	b = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = bL
	Fn2612(m, a+2432, a+1840, 98264, 1322144)
	b = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	if bM == 1 {
		be = a + 2432
		goto w
	}
	bN = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = bO
	Fn1001(m, a+2208, a+1824)
	b = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	be = a + 2208
w:
	i = *(*float64)(unsafe.Add(b, uint32(be)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto x
	}
	bg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
y:
	if bg&4 != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = 37
	G = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+2400)) = G
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	h = k + l1
	I = int64(*(*uint8)(unsafe.Add(b, uint32(h)+uint32(_consts[21]))))
	gl = *(*float64)(unsafe.Add(b, uint32(h)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(b, uint32(a)+2384)) = gl
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = I
	bP = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = bR
	Fn1680(m, a+2416, a+1808, a+1792)
	b = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	if 1 < uint64(J+-1) {
		goto A
	}
	br = *(*float64)(unsafe.Add(b, uint32(a)+2416))
	bs = float64(0)
	if base.F64_gt(br, bs)|base.F64_lt(br, bs) == 1 {
		goto g
	}
h:
	N = 4678149297303191552
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = N
	O = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = O
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = g
	P = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = g
	Fn986(m, a+2208, a+1728, a+1712, a+1696)
	b = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2400)) = G
	S = int64(*(*uint8)(unsafe.Add(b, uint32(h)+uint32(_consts[21]))))
	gm = *(*float64)(unsafe.Add(b, uint32(h)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(b, uint32(a)+2384)) = gm
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = S
	bW = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = Q
	Fn1687(m, a+2208, a+1680, a+1664, a+1648)
	b = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = b2
	Fn2612(m, a+2384, a+1632, 94168, 1322216)
	b = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	T = 4682099292825976832
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = T
	U = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = W
	b3 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	b4 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = b3
	Fn1682(m, a+2352, a+1616, a+1600, a+1584)
	b = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = 0
	gn = *(*float64)(unsafe.Add(b, uint32(a)+2352))
	bh = base.I32_trunc_sat_f64_u(gn)
	l = k + bh
	n = *(*int32)(unsafe.Add(b, uint32(a)+2360))
	fi = base.B2i32(n != 72)
	f = float64(0)
B:
	X = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = X
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = X
	if n != 72 {
		goto C
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = 1
	fj = *(*int32)(unsafe.Add(b, uint32(l)))
	*(*float64)(unsafe.Add(b, uint32(a)+2384)) = base.F64_convert_i32_u(fj)
D:
	ca = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	if ca != 1 {
		goto E
	}
	gp = *(*float64)(unsafe.Add(b, uint32(a)+2384))
	if base.F64_lt(f, gp) != 0 {
		goto i
	}
F:
	q = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = q
	cN = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = cN
	if 1 < uint64(q+-1) {
		goto G
	}
	bu = *(*float64)(unsafe.Add(b, uint32(a)+2368))
	bv = float64(0)
	if base.F64_gt(bu, bv)|base.F64_lt(bu, bv) == 1 {
		goto j
	}
b:
	c6 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = c7
	Fn2612(m, a+2400, a+1328, 92000, 1322576)
	b = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = aA
	Fn2612(m, a+2208, a+1312, 95928, 1322648)
	b = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = s
	aC = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = aC
	aD = 4681474220465586176
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = r
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = c9
	Fn1682(m, a+2304, a+1296, a+1280, a+1264)
	b = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = dd
	Fn1680(m, a+2208, a+1248, a+1232)
	b = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = t
	de = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = de
	if 1 < uint64(t+-1) {
		goto H
	}
	by = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	bz = float64(0)
	if base.F64_gt(by, bz)|base.F64_lt(by, bz) != 1 {
		goto c
	}
k:
	u = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = u
	dj = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = dj
	bA = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	aE = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	bB = *(*float64)(unsafe.Add(b, uint32(a)+2368))
	if u != 1 {
		goto I
	}
	o = base.B2i32(aE == 1) & base.F64_eq(bA, bB)
l:
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+2400)) = base.F64_convert_i32_s(o)
	if o == 0 {
		goto m
	}
	aF = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = aF
	aG = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = aG
	do = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = dp
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = aF
	dq = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = dr
	Fn1687(m, a+2208, a+1168, a+1152, a+1136)
	b = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
m:
	ds = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = dx
	Fn1687(m, a+2208, a+1120, a+1104, a+1088)
	b = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = dz
	Fn2612(m, a+2208, a+1072, 68920, 1322720)
	b = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = aH
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = dA
	if base.I32_wrap_i64(aH) != 1 {
		goto J
	}
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = dC
K:
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = 1
	gr = *(*float64)(unsafe.Add(b, uint32(a)+2208))
	*(*float64)(unsafe.Add(b, uint32(a)+2336)) = base.F64_add(gr, float64(1))
	dF = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = dF
	aI = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = aI
	if base.I32_wrap_i64(aI) == 0 {
		goto L
	}
	dG = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = dJ
	Fn1531(m, a+2208, a+1040, 68920, a+1024, 1322792, 1)
	b = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = dL
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2400)) = G
	aJ = int64(*(*uint8)(unsafe.Add(b, uint32(h)+uint32(_consts[23]))))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = aJ
	gs = *(*float64)(unsafe.Add(b, uint32(h)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(b, uint32(a)+2384)) = gs
	if aJ != 6 {
		goto M
	}
	dM = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = dN
	Fn1507(m, a+1968, a+944)
	b = m.M
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	if 1 < uint64(aK+-1) {
		goto N
	}
	bC = *(*float64)(unsafe.Add(b, uint32(a)+1968))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) == 1 {
		goto n
	}
o:
	fY = int32(*(*uint8)(unsafe.Add(b, _consts[8])))
	D = Fn2481(m, fY, 72)
	b = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	E = k + D
	*(*int64)(unsafe.Add(b, uint32(E)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(E)+4)) = D + 16
	*(*int32)(unsafe.Add(b, uint32(E))) = 0
	aR = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = aR
	*(*float64)(unsafe.Add(b, uint32(a)+1952)) = base.F64_convert_i32_u(D)
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	d7 = *(*int64)(unsafe.Add(b, uint32(l3)))
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = d8
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = d7
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = d6
	Fn1138(m, a+2208, a+848, a+832, a+816)
	b = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = ea
O:
	eb = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = ec
P:
	ed = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = ee
	aS = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = aT
	Fn2612(m, a+2208, a+800, 82112, 1322936)
	b = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = w
	aU = 4681447282430705664
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = aU
	aV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = v
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = ei
	Fn1689(m, a+2208, a+784, a+768, a+752, a+736)
	b = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aX
	Fn2612(m, a+2208, a+720, 82112, 1323008)
	b = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = y
	aY = 4679409887384436736
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = aY
	aZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = x
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = em
	Fn1689(m, a+2208, a+704, a+688, a+672, a+656)
	b = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	if 1 < uint64(a0+-1) {
		goto Q
	}
	bE = *(*float64)(unsafe.Add(b, uint32(a)+2320))
	bF = float64(0)
	if base.F64_gt(bE, bF)|base.F64_lt(bE, bF) == 1 {
		goto p
	}
q:
	eB = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = eC
	Fn2612(m, a+2208, a+512, 72672, 1323296)
	b = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = a5
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = eD
	if a5 != 1 {
		p = l4
		goto r
	}
	gt = *(*float64)(unsafe.Add(b, uint32(a)+2384))
	if base.F64_ne(gt, float64(9)) != 0 {
		p = l4
		goto r
	}
	eE = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = eF
	Fn2612(m, a+2208, a+496, 88264, 1323368)
	b = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = eH
	p = a + 2288
r:
	B = *(*int64)(unsafe.Add(b, uint32(p)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = B
	C = *(*int64)(unsafe.Add(b, uint32(p)))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = B
	Fn2612(m, a+2208, a+480, 97272, 1323440)
	b = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = a6
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = eJ
	Fn2612(m, a+2240, a+464, 93304, 1323512)
	b = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = eR
	Fn1689(m, a+2208, a+448, a+432, a+416, a+400)
	b = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = eT
R:
	eU = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = eV
	Fn2612(m, a+2208, a+384, 97256, 1323584)
	b = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = a8
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = eW
	if base.I32_wrap_i64(a8) == 0 {
		goto S
	}
	a9 = 4681489063872561152
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = a9
	ba = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = ba
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = eY
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ba
	Fn1139(m, a+2208, a+368, a+352, 775144822)
	b = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = bb
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = eZ
	if bb == 1 {
		bm = a + 2224
		goto T
	}
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = e1
	Fn1001(m, a+1872, a+336)
	b = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	bm = a + 1872
T:
	j = *(*float64)(unsafe.Add(b, uint32(bm)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto U
	}
	bo = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
V:
	*(*float64)(unsafe.Add(b, uint32(a)+1888)) = base.F64_convert_i32_s(bo | 4)
	bc = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = bc
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = e3
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bc
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = e4
	Fn1531(m, a+2208, a+320, 98264, a+304, 1323656, 1)
	b = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
z:
	gj = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if gj == 0 {
		goto W
	}
	e5 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = e6
X:
	m.G0 = a + 2464
	return
a:
	return
x:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		bf = 0
		goto Y
	}
	bp = float64(4.294967296e+09)
	F = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), bp)), i)
	if base.F64_lt(F, float64(0)) != 0 {
		goto Z
	}
	bq = F
aa:
	bf = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bq))
Y:
	bg = bf
	goto y
Z:
	bq = base.F64_add(F, bp)
	goto aa
S:
	Fn2501(m, 42, 67560)
	b = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	K = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = K
	bU = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = bV
	L = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = K
	Fn1680(m, a+2368, a+1760, a+1744)
	b = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	goto b
A:
	if J == 0 {
		goto h
	}
	bS = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = bT
	fc = Fn2487(m, a+1776)
	b = m.M
	if fc == 0 {
		goto h
	}
	goto g
C:
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = b7
	Fn1690(m, a+2208, a+1568)
	b = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = b9
	goto D
i:
	if n != 72 {
		goto ab
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto s
	}
	e = base.I32_trunc_sat_f64_u(f)
ac:
	if 2147483646 < uint32(e) {
		goto t
	}
	if base.F64_ne(f, base.F64_convert_i32_u(e)) != 0 {
		goto t
	}
	fn = *(*int32)(unsafe.Add(b, uint32(l)))
	if uint32(fn) <= uint32(e) {
		goto d
	}
	fo = *(*int32)(unsafe.Add(b, uint32(l)+8))
	if uint32(fo) <= uint32(e) {
		goto d
	}
	fp = *(*int32)(unsafe.Add(b, uint32(l)+4))
	d = *(*int64)(unsafe.Add(b, uint32(k+fp+e<<3)))
	if d == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(d) {
		goto ad
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = d
e:
	Z = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = Z
	cv = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = cv
	if base.I32_wrap_i64(Z) != 0 {
		goto ae
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2112)) = base.F64_convert_i32_u(bh)
	aa = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aa
	cw = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cw
	Fn1583(m, a+2288, a+192, e)
	b = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
ae:
	cx = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = cy
f:
	ab = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ab
	Fn2612(m, a+2208, a+176, 94288, 1322288)
	b = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ad
	fv = Fn2593(m, a+160, 97224, 4)
	b = m.M
	if fv != 0 {
		goto af
	}
	af = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = af
	Fn2612(m, a+2272, a+144, 95928, 1322360)
	b = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	ah = 4679769977442533376
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = ah
	ai = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aj
	cz = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cA
	Fn1682(m, a+2096, a+128, a+112, a+96)
	b = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = cC
	fy = Fn2593(m, a+80, 107192, 7)
	b = m.M
	if fy != 0 {
		goto ag
	}
af:
	cD = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cE
	Fn2612(m, a+2208, a+64, 98192, 1322432)
	b = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = al
	Fn2612(m, a+2208, a+48, 72968, 1322504)
	b = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = ao
	cF = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cG
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = an
	cH = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a))) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cI
	Fn1687(m, a+2208, a+32, a+16, a)
	b = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = cK
ag:
	cL = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = cM
	gq = *(*float64)(unsafe.Add(b, uint32(a)+2336))
	bt = base.F64_add(gq, float64(1))
	*(*float64)(unsafe.Add(b, uint32(a)+2320)) = bt
	f = bt
	goto B
E:
	cb = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = ce
	fl = Fn2606(m, a+1552, a+1536)
	b = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	if fl != -1 {
		goto F
	}
	goto i
d:
	Y = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = Y
	goto e
ab:
	if n&-129 != 67 {
		goto ah
	}
	cj = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cm
	Fn1086(m, a+2208, a+256, a+240)
	b = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = co
	goto f
s:
	if base.F64_gt(f, float64(0)) != 0 {
		goto ai
	}
	bi = 0
aj:
	e = bi
	goto ac
ai:
	bi = -1
	goto aj
t:
	cf = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ci
	Fn1683(m, a+2336, a+224, a+208)
	b = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto f
ad:
	if d&4398046511104 != 0 {
		bj = a + 2208
		*(*int64)(unsafe.Add(b, uint32(bj)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(bj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2208)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto e
ah:
	cp = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cs
	Fn1683(m, a+2208, a+288, a+272)
	b = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = cu
	goto f
j:
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = cR
	Fn1507(m, a+2064, a+1504)
	b = m.M
	ap = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	if 1 < uint64(ap+-1) {
		goto ak
	}
	bw = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	bx = float64(0)
	if base.F64_gt(bw, bx)|base.F64_lt(bw, bx) == 1 {
		goto u
	}
v:
	ay = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = ay
	az = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = az
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = c1
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = az
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = c3
	Fn1397(m, a+2208, a+1376, a+1360, a+1344)
	b = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = c5
	goto b
G:
	if q == 0 {
		goto b
	}
	cO = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = cP
	fC = Fn2487(m, a+1520)
	b = m.M
	if fC == 0 {
		goto b
	}
	goto j
u:
	aq = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = ar
	as = 4663635743816548352
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = as
	at = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = at
	Fn1139(m, a+2208, a+1472, a+1456, 1512546099)
	b = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = av
	aw = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = aw
	ax = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = au
	cU = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = cX
	Fn1689(m, a+2208, a+1440, a+1424, a+1408, a+1392)
	b = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = cZ
	goto b
ak:
	if ap == 0 {
		goto v
	}
	cS = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = cT
	fD = Fn2487(m, a+1488)
	b = m.M
	if fD == 0 {
		goto v
	}
	goto u
c:
	dh = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = di
	goto k
H:
	if t == 0 {
		goto c
	}
	df = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = dg
	fL = Fn2487(m, a+1216)
	b = m.M
	if fL != 0 {
		goto k
	}
	goto c
I:
	bk = base.I32_wrap_i64(aE)
	bl = base.I32_wrap_i64(u)
	if bl&-129 != 67 {
		goto al
	}
	if bk&-129 == 67 {
		dk = *(*int64)(unsafe.Add(b, uint32(a)+2408))
		*(*int64)(unsafe.Add(b, uint32(a)+1208)) = dk
		dl = *(*int64)(unsafe.Add(b, uint32(a)+2400))
		*(*int64)(unsafe.Add(b, uint32(a)+1200)) = dl
		dm = *(*int64)(unsafe.Add(b, uint32(a)+2368))
		*(*int64)(unsafe.Add(b, uint32(a)+1184)) = dm
		dn = *(*int64)(unsafe.Add(b, uint32(a)+2376))
		*(*int64)(unsafe.Add(b, uint32(a)+1192)) = dn
		fM = Fn2594(m, a+1200, a+1184)
		b = m.M
		o = fM
		goto l
	}
al:
	if bl != bk {
		*(*int64)(unsafe.Add(b, uint32(a)+2408)) = 2
		*(*int64)(unsafe.Add(b, uint32(a)+2400)) = 0
		goto m
	}
	o = base.B2i32(base.I32_trunc_sat_f64_u(bA) == base.I32_trunc_sat_f64_u(bB))
	goto l
J:
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = dE
	Fn989(m, a+2208, a+1056)
	b = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	goto K
L:
	Fn2501(m, 42, 67560)
	b = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	aP = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = aP
	Fn2612(m, a+2224, a+1008, 69336, 1478168)
	b = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = d1
	Fn1682(m, a+2208, a+992, a+976, a+960)
	b = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = d3
	goto P
n:
	aL = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = aL
	Fn2612(m, a+2256, a+912, 69336, 1322864)
	b = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = aN
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = dT
	Fn1682(m, a+2208, a+896, a+880, a+864)
	b = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = dV
	goto O
N:
	if aK == 0 {
		goto o
	}
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = dP
	fS = Fn2487(m, a+928)
	b = m.M
	if fS == 0 {
		goto o
	}
	goto n
p:
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = eq
	Fn2612(m, a+2208, a+624, 91752, 1323080)
	b = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = z
	Fn2612(m, a+2208, a+608, 97272, 1323152)
	b = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = a1
	er = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = es
	Fn2612(m, a+2208, a+592, 97008, 1323224)
	b = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = a4
	et = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ey
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = a4
	Fn1689(m, a+2208, a+576, a+560, a+544, a+528)
	b = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = eA
	goto R
Q:
	if a0 == 0 {
		goto q
	}
	en = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = eo
	f5 = Fn2487(m, a+640)
	b = m.M
	if f5 == 0 {
		goto q
	}
	goto p
U:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		bn = 0
		goto am
	}
	bG = float64(4.294967296e+09)
	H = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), bG)), j)
	if base.F64_lt(H, float64(0)) != 0 {
		goto an
	}
	bH = H
ao:
	bn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bH))
am:
	bo = bn
	goto V
an:
	bH = base.F64_add(H, bG)
	goto ao
W:
	bd = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bd
	*(*int64)(unsafe.Add(b, uint32(l0))) = bd
	goto X
}
func Fn554(m *base.Module, l0 int32) {
	a := m.M
	var hb, hc, b, e, bt, bu, a3, A, hd, he, hf, hg, c, hh, B, bv int32
	var bw, hi, bx, hj, by, bz, hk, d, hl, hm, bA, hn, bB, bC, ho, hp int32
	var hq, hr, bD, hs, bE, bF, ht, hu, hv, hw, bG, hx, bH, bI, hy, hz int32
	var hA, hB, bJ, hC, bK, bL, hD, hE, hF, hG, bM, hH, bN, bO, hI, hJ int32
	var hK, hL, hM, hN, bP, hO, bQ, bR, hP, hQ, f, hR, hS, hT, hU, bS int32
	var hV, bT, bU, hW, hX, hY, hZ, bV, h0, bW, bX, a4, C, h1, h2, h3 int32
	var h4, D, h5, h6, E, bY, bZ, b0, F, h7, h8, b1, h9, ia, ib, b2 int32
	var b3, a5, G, ic, id, ie, ig, j, ih, H, b4, b5, ii, b6, ij, b7 int32
	var b8, ik, I, il, b9, im, ca, cb, in, io, ip, k, iq, ir, is, it int32
	var cc, iu, cd, ce, iv, iw, ix, iy, cf, iz, cg, ch, a6, J, iA, iB int32
	var iC, iD, K, iE, iF, L, ci, cj, ck, N, iG, iH, cl, iI, iJ, iK int32
	var cm, cn, a7, O, iL, iM, iN, iO, l, iP, P, co, cp, iQ, cq, iR int32
	var cr, cs, iS, Q, iT, ct, iU, cu, cv, iV, iW, iX, iY, iZ, i0, i1 int32
	var cw, i2, cx, cy, i3, i4, i5, i6, cz, i7, cA, cB, a8, R, i8, i9 int32
	var ja, jb, S, jc, jd, T, cC, cD, cE, U, je, jf, cF, jg, jh, ji int32
	var cG, cH, a9, V, jj, jk, jl, jm, n, jn, W, cI, cJ, jo, cK, jp int32
	var cL, cM, jq, X, jr, cN, js, cO, cP, jt, ju, jv, jw, jx, jy, jz int32
	var cQ, jA, cR, cS, jB, jC, jD, jE, cT, jF, cU, cV, ba, Y, jG, jH int32
	var jI, jJ, Z, jK, jL, aa, cW, cX, cY, ab, jM, jN, cZ, jO, jP, jQ int32
	var c0, c1, bb, ac, jR, jS, jT, jU, o, jV, ad, c2, c3, jW, c4, jX int32
	var c5, c6, jY, ae, jZ, c7, j0, c8, c9, j1, j2, j3, j4, j5, j6, j7 int32
	var da, j8, db, dc, bc, af, j9, ka, kb, kc, ag, kd, ke, ah, dd, de int32
	var df, ai, kf, kg, dg, kh, ki, kj, dh, di, bd, aj, kk, kl, km, kn int32
	var p, ko, ak, dj, dk, kp, dl, kq, dm, dn, kr, al, ks, do, kt, dp int32
	var dq, ku, kv, kw, kx, ky, kz, kA, dr, kB, ds, dt, kC, kD, kE, kF int32
	var du, kG, dv, dw, be, am, kH, kI, kJ, kK, an, kL, kM, ao, dx, dy int32
	var dz, ap, kN, kO, dA, kP, kQ, kR, dB, dC, bf, aq, kS, kT, kU, kV int32
	var q, kW, ar, dD, dE, kX, dF, kY, dG, dH, kZ, as, k0, dI, k1, dJ int32
	var dK, k2, k3, k4, k5, k6, k7, k8, dL, k9, dM, dN, la, lb, lc, ld int32
	var dO, le, dP, dQ, bg, at, lf, lg, lh, li, au, lj, lk, av, dR, dS int32
	var dT, aw, ll, lm, dU, ln, lo, lp, dV, dW, bh, ax, lq, lr, ls, lt int32
	var r, lu, ay, dX, dY, lv, dZ, lw, d0, d1, lx, az, ly, d2, lz, d3 int32
	var d4, lA, lB, lC, lD, lE, lF, lG, d5, lH, d6, d7, lI, lJ, lK, lL int32
	var d8, lM, d9, ea, bi, aA, lN, lO, lP, lQ, aB, lR, lS, aC, eb, ec int32
	var ed, aD, lT, lU, ee, lV, lW, lX, ef, eg, bj, aE, lY, lZ, l1, l2 int32
	var s, l3, aF, eh, ei, l4, ej, l5, ek, el, l6, aG, l7, em, l8, en int32
	var eo, l9, ma, mb, mc, md, me, mf, ep, mg, eq, er, mh, mi, mj, mk int32
	var es, ml, et, eu, bk, aH, mm, mn, mo, mp, aI, mq, mr, aJ, ev, ew int32
	var ex, aK, ms, mt, ey, mu, mv, mw, ez, eA, bl, aL, mx, my, mz, mA int32
	var t, mB, aM, eB, eC, mC, eD, mD, eE, eF, mE, aN, mF, eG, mG, eH int32
	var eI, mH, mI, mJ, mK, mL, mM, mN, eJ, mO, eK, eL, mP, mQ, mR, mS int32
	var eM, mT, eN, eO, bm, aO, mU, mV, mW, mX, aP, mY, mZ, aQ, eP, eQ int32
	var eR, aR, m0, m1, eS, m2, m3, m4, eT, eU, bn, aS, m5, m6, m7, m8 int32
	var u, m9, aT, eV, eW, na, eX, nb, eY, eZ, nc, aU, nd, e0, ne, e1 int32
	var e2, nf, ng, nh, ni, nj, nk, nl, nm, e3, nn, e4, e5, no, np, nq int32
	var nr, ns, nt, nu, e6, nv, e7, e8, nw, nx, ny, nz, nA, nB, nC, nD int32
	var z, bo, nE, i, e9, nF, fa, bp, nG, nH, nI, nJ, nK, nL, nM, nN int32
	var fb, fc, nO, nP, nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ, fd, n0 int32
	var fe, ff, n1, n2, n3, n4, n5, n6, fg, n7, fh, fi, n8, n9, fj, oa int32
	var fk, fl, bq, aV, ob, oc, od, oe, aW, of, og, aX, fm, fn, fo, oh int32
	var fp, oi, fq, fr, oj, ok, ol, om, on, oo, fs, ft, br, aY, op, oq int32
	var or, os, h, fu, ot, aZ, ou, ov, ow, ox, oy, oz, oA, oB, oC, oD int32
	var oE, oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS, oT int32
	var oU, oV, oW, oX, oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7, o8, o9 int32
	var pa, pb, pc, pd, pe, pf, pg, ph, pi, pj, pk, pl int32
	var g, fv, pm, pn, po, pp, pq, pr, ps, pt, pu, pv, fw, pw, fx, px int64
	var py, pz, pA, fy, pB, pC, pD, fz, fA, pE, pF, pG, pH, pI, pJ, fB int64
	var pK, pL, pM, fC, fD, pN, pO, pP, pQ, pR, pS, fE, pT, pU, pV, fF int64
	var fG, pW, pX, pY, pZ, p0, p1, fH, p2, p3, p4, fI, fJ, p5, p6, p7 int64
	var p8, fK, p9, qa, qb, fL, fM, qc, qd, qe, qf, qg, qh, fN, qi, qj int64
	var qk, fO, fP, ql, qm, qn, qo, qp, qq, fQ, qr, qs, qt, fR, fS, qu int64
	var qv, qw, qx, qy, qz, fT, qA, qB, qC, fU, fV, qD, qE, qF, qG, qH int64
	var qI, fW, qJ, qK, qL, fX, fY, qM, qN, qO, qP, qQ, qR, fZ, qS, qT int64
	var qU, f0, f1, qV, qW, a0, qX, qY, v, qZ, q0, f2, q1, q2, a1, q3 int64
	var q4, f3, f4, w, a2, q5, q6, f5, f6, x, f7, q7, q8, f8, q9, ra int64
	var rb, rc, rd, f9, re, ga, rf, rg, gb, gc, rh, ri, rj, rk, gd, y int64
	var ge, gf, gg, gh, rl, rm, rn, ro, rp, rq, gi, rr, rs, rt, ru, rv int64
	var rw, rx, ry, rz, rA, gj, gk, rB, rC, rD, rE, gl, gm, gn, rF, rG int64
	var rH, gp, gq, gr, rI, rJ, rK, rL, rM, rN, rO, bs, rP, rQ, rR, rS int64
	var rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2, r3, r4, r5, gs, r6, gt int64
	var r7, gu, r8, gv, r9, sa, sb, gw, gx, sc, sd, gy, gz, se, sf, sg int64
	var sh, si, sj, sk, sl, sm, sn, so, sp, sq, sr, ss, st, gA, su, gB int64
	var sv, gC, sw, gD, sx, gE, sy, gF, sz, gG, sA, gH, sB, sC, sD, sE int64
	var sF, gI int64
	var sG, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX float64
	var gY, gZ, g0, g1, g2, g3, sH, sI, g4, g5, g6, sJ, sK, g7, g8, g9 float64
	var ha, sL float64
	hb = 0
	g = 0
	hc = m.G0
	b = hc - 2272
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = g
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(bt<<1)+uint32(_consts[15]))))
	a3 = bt * 12
	A = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[16])))
	hd = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[17])))
	if uint32(hd) <= uint32(A) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[16]))) = A + bu
	he = *(*int32)(unsafe.Add(a, _consts[18]))
	hf = 37
	*(*uint8)(unsafe.Add(a, uint32(he+int32(uint32(A)>>4)))) = uint8(hf)
	c = A
P:
	hh = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(hh+c))) = hb
	B = c + 32
	bv = 0
Q:
	bw = 0
	hi = *(*int32)(unsafe.Add(a, _consts[0]))
	bx = hi + B
	*(*uint8)(unsafe.Add(a, uint32(bx+-16))) = uint8(bw)
	fv = 0
	*(*int64)(unsafe.Add(a, uint32(bx+-24))) = fv
	hj = *(*int32)(unsafe.Add(a, _consts[0]))
	by = hj + B
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(bw)
	*(*int64)(unsafe.Add(a, uint32(by+-8))) = fv
	bz = bv + 2
	if 20 != bz {
		B = B + 32
		bv = bz
		goto Q
	}
	hk = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(hk+c)+4)) = 20
	d = e + c
	hl = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(hl)
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 4678296631861313536
	hm = 0
	bA = *(*int32)(unsafe.Add(a, _consts[5]))
	if bA == hm {
		goto s
	}
	if uint32(c) < uint32(bA) {
		goto R
	}
	hn = *(*int32)(unsafe.Add(a, _consts[6]))
	bB = int32(uint32(c) >> 5)
	bC = hn + bB&134217472 + bB&224
	pm = *(*int64)(unsafe.Add(a, uint32(bC)))
	pn = *(*int64)(unsafe.Add(a, uint32(bC)+16))
	if pm&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(pn^-1) == 0 {
		goto s
	}
R:
	ho = *(*int32)(unsafe.Add(a, _consts[7]))
	hp = 1
	*(*uint8)(unsafe.Add(a, uint32(ho+int32(uint32(c)>>9)))) = uint8(hp)
s:
	hq = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(hq)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 4678298830884569088
	hr = 0
	bD = *(*int32)(unsafe.Add(a, _consts[5]))
	if bD == hr {
		goto t
	}
	if uint32(c) < uint32(bD) {
		goto S
	}
	hs = *(*int32)(unsafe.Add(a, _consts[6]))
	bE = int32(uint32(c) >> 5)
	bF = hs + bE&134217472 + bE&224
	po = *(*int64)(unsafe.Add(a, uint32(bF)))
	pp = *(*int64)(unsafe.Add(a, uint32(bF)+16))
	if po&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(pp^-1) == 0 {
		goto t
	}
S:
	ht = *(*int32)(unsafe.Add(a, _consts[7]))
	hu = 1
	*(*uint8)(unsafe.Add(a, uint32(ht+int32(uint32(c)>>9)))) = uint8(hu)
t:
	hv = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(hv)
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 4678299930396196864
	hw = 0
	bG = *(*int32)(unsafe.Add(a, _consts[5]))
	if bG == hw {
		goto u
	}
	if uint32(c) < uint32(bG) {
		goto T
	}
	hx = *(*int32)(unsafe.Add(a, _consts[6]))
	bH = int32(uint32(c) >> 5)
	bI = hx + bH&134217472 + bH&224
	pq = *(*int64)(unsafe.Add(a, uint32(bI)))
	pr = *(*int64)(unsafe.Add(a, uint32(bI)+16))
	if pq&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(pr^-1) == 0 {
		goto u
	}
T:
	hy = *(*int32)(unsafe.Add(a, _consts[7]))
	hz = 1
	*(*uint8)(unsafe.Add(a, uint32(hy+int32(uint32(c)>>9)))) = uint8(hz)
u:
	hA = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(hA)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 4678301029907824640
	hB = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[5]))
	if bJ == hB {
		goto v
	}
	if uint32(c) < uint32(bJ) {
		goto U
	}
	hC = *(*int32)(unsafe.Add(a, _consts[6]))
	bK = int32(uint32(c) >> 5)
	bL = hC + bK&134217472 + bK&224
	ps = *(*int64)(unsafe.Add(a, uint32(bL)))
	pt = *(*int64)(unsafe.Add(a, uint32(bL)+16))
	if ps&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(pt^-1) == 0 {
		goto v
	}
U:
	hD = *(*int32)(unsafe.Add(a, _consts[7]))
	hE = 1
	*(*uint8)(unsafe.Add(a, uint32(hD+int32(uint32(c)>>9)))) = uint8(hE)
v:
	hF = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(hF)
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = 4678302129419452416
	hG = 0
	bM = *(*int32)(unsafe.Add(a, _consts[5]))
	if bM == hG {
		goto w
	}
	if uint32(c) < uint32(bM) {
		goto V
	}
	hH = *(*int32)(unsafe.Add(a, _consts[6]))
	bN = int32(uint32(c) >> 5)
	bO = hH + bN&134217472 + bN&224
	pu = *(*int64)(unsafe.Add(a, uint32(bO)))
	pv = *(*int64)(unsafe.Add(a, uint32(bO)+16))
	if pu&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(pv^-1) == 0 {
		goto w
	}
V:
	hI = *(*int32)(unsafe.Add(a, _consts[7]))
	hJ = 1
	*(*uint8)(unsafe.Add(a, uint32(hI+int32(uint32(c)>>9)))) = uint8(hJ)
w:
	hK = Fn1328(m)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = base.F64_convert_i32_u(hK)
	fw = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fw
	pw = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = pw
	Fn2612(m, b+2032, b+1392, 67016, 1052216)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	sG = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(fx)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = sG
	if uint32(base.I32_wrap_i64(fx)) < 3 {
		goto c
	}
	hN = 0
	bP = *(*int32)(unsafe.Add(a, _consts[5]))
	if bP == hN {
		goto c
	}
	if uint32(c) < uint32(bP) {
		goto W
	}
	hO = *(*int32)(unsafe.Add(a, _consts[6]))
	bQ = int32(uint32(c) >> 5)
	bR = hO + bQ&134217472 + bQ&224
	px = *(*int64)(unsafe.Add(a, uint32(bR)))
	py = *(*int64)(unsafe.Add(a, uint32(bR)+16))
	if px&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(py^-1) == 0 {
		goto c
	}
W:
	hP = *(*int32)(unsafe.Add(a, _consts[7]))
	hQ = 1
	*(*uint8)(unsafe.Add(a, uint32(hP+int32(uint32(c)>>9)))) = uint8(hQ)
c:
	f = *(*int32)(unsafe.Add(a, _consts[19]))
	hR = Fn2579(m, f+4, c)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	hT = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+112)) = uint8(hT)
	*(*float64)(unsafe.Add(a, uint32(d)+104)) = base.F64_convert_i32_u(hR)
	hU = 0
	bS = *(*int32)(unsafe.Add(a, _consts[5]))
	if bS == hU {
		goto x
	}
	if uint32(c) < uint32(bS) {
		goto X
	}
	hV = *(*int32)(unsafe.Add(a, _consts[6]))
	bT = int32(uint32(c) >> 5)
	bU = hV + bT&134217472 + bT&224
	pz = *(*int64)(unsafe.Add(a, uint32(bU)))
	pA = *(*int64)(unsafe.Add(a, uint32(bU)+16))
	if pz&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(pA^-1) == 0 {
		goto x
	}
X:
	hW = *(*int32)(unsafe.Add(a, _consts[7]))
	hX = 1
	*(*uint8)(unsafe.Add(a, uint32(hW+int32(uint32(c)>>9)))) = uint8(hX)
x:
	hY = Fn2579(m, f+7, 0)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = 6
	gJ = base.F64_convert_i32_u(hY)
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = gJ
	bV = b + 2240
	h0 = 2
	bW = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(bW<<1)+uint32(_consts[15]))))
	a4 = bW * 12
	C = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[16])))
	h1 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[17])))
	if uint32(h1) <= uint32(C) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[16]))) = C + bX
	h2 = *(*int32)(unsafe.Add(a, _consts[18]))
	h3 = 7
	*(*uint8)(unsafe.Add(a, uint32(h2+int32(uint32(C)>>4)))) = uint8(h3)
	D = C
Z:
	*(*int64)(unsafe.Add(a, uint32(bV)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bV))) = base.F64_convert_i32_u(D)
	h5 = 0
	h6 = *(*int32)(unsafe.Add(a, _consts[0]))
	E = h6 + D
	*(*uint16)(unsafe.Add(a, uint32(E)+2)) = uint16(h0)
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(h5)
	*(*int64)(unsafe.Add(a, uint32(E)+4)) = 65536
	bY = D + 16
	bZ = 2147483647
	if uint32(bY) < uint32(bZ) {
		goto aa
	}
	b0 = bZ
ab:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = b0
	gK = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	F = e + base.I32_trunc_sat_f64_u(gK)
	h7 = 6
	*(*uint8)(unsafe.Add(a, uint32(F)+16)) = uint8(h7)
	*(*float64)(unsafe.Add(a, uint32(F)+24)) = gJ
	h8 = 1
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(h8)
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	if b1 != 0 {
		goto ac
	}
	h9 = Fn2581(m, 70632)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(h9)
	fy = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fy
	pB = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = pD
	Fn1456(m, b+2032, b+1376, 1054088, b+1360)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
ad:
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	b2 = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(b2<<1)+uint32(_consts[15]))))
	a5 = b2 * 12
	G = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[16])))
	ic = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[17])))
	if uint32(ic) <= uint32(G) {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[16]))) = G + b3
	id = *(*int32)(unsafe.Add(a, _consts[18]))
	ie = 37
	*(*uint8)(unsafe.Add(a, uint32(id+int32(uint32(G)>>4)))) = uint8(ie)
	j = G
af:
	ih = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ih+j))) = c
	H = j + 32
	b4 = 0
ag:
	b5 = 0
	ii = *(*int32)(unsafe.Add(a, _consts[0]))
	b6 = ii + H
	*(*uint8)(unsafe.Add(a, uint32(b6+-16))) = uint8(b5)
	fA = 0
	*(*int64)(unsafe.Add(a, uint32(b6+-24))) = fA
	ij = *(*int32)(unsafe.Add(a, _consts[0]))
	b7 = ij + H
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(b5)
	*(*int64)(unsafe.Add(a, uint32(b7+-8))) = fA
	b8 = b4 + 2
	if 2 != b8 {
		H = H + 32
		b4 = b8
		goto ag
	}
	ik = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ik+j)+4)) = 2
	I = e + j
	*(*uint8)(unsafe.Add(a, uint32(I)+32)) = uint8(fz)
	*(*float64)(unsafe.Add(a, uint32(I)+24)) = gK
	if uint32(base.I32_wrap_i64(fz)) < 3 {
		goto d
	}
	il = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[5]))
	if b9 == il {
		goto d
	}
	if uint32(j) < uint32(b9) {
		goto ah
	}
	im = *(*int32)(unsafe.Add(a, _consts[6]))
	ca = int32(uint32(j) >> 5)
	cb = im + ca&134217472 + ca&224
	pE = *(*int64)(unsafe.Add(a, uint32(cb)))
	pF = *(*int64)(unsafe.Add(a, uint32(cb)+16))
	if pE&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(j)>>4)))%64))&(pF^-1) == 0 {
		goto d
	}
ah:
	in = *(*int32)(unsafe.Add(a, _consts[7]))
	io = 1
	*(*uint8)(unsafe.Add(a, uint32(in+int32(uint32(j)>>9)))) = uint8(io)
d:
	ip = 0
	*(*uint8)(unsafe.Add(a, uint32(I)+16)) = uint8(ip)
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 0
	k = f + 3
	iq = Fn2579(m, k, j)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	is = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+128)) = uint8(is)
	*(*float64)(unsafe.Add(a, uint32(d)+120)) = base.F64_convert_i32_u(iq)
	it = 0
	cc = *(*int32)(unsafe.Add(a, _consts[5]))
	if cc == it {
		goto y
	}
	if uint32(c) < uint32(cc) {
		goto ai
	}
	iu = *(*int32)(unsafe.Add(a, _consts[6]))
	cd = int32(uint32(c) >> 5)
	ce = iu + cd&134217472 + cd&224
	pG = *(*int64)(unsafe.Add(a, uint32(ce)))
	pH = *(*int64)(unsafe.Add(a, uint32(ce)+16))
	if pG&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(pH^-1) == 0 {
		goto y
	}
ai:
	iv = *(*int32)(unsafe.Add(a, _consts[7]))
	iw = 1
	*(*uint8)(unsafe.Add(a, uint32(iv+int32(uint32(c)>>9)))) = uint8(iw)
y:
	ix = Fn2579(m, f+76, c)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = 6
	gL = base.F64_convert_i32_u(ix)
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = gL
	cf = b + 2032
	iz = 2
	cg = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(cg<<1)+uint32(_consts[15]))))
	a6 = cg * 12
	J = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[16])))
	iA = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[17])))
	if uint32(iA) <= uint32(J) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[16]))) = J + ch
	iB = *(*int32)(unsafe.Add(a, _consts[18]))
	iC = 7
	*(*uint8)(unsafe.Add(a, uint32(iB+int32(uint32(J)>>4)))) = uint8(iC)
	K = J
ak:
	*(*int64)(unsafe.Add(a, uint32(cf)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cf))) = base.F64_convert_i32_u(K)
	iE = 0
	iF = *(*int32)(unsafe.Add(a, _consts[0]))
	L = iF + K
	*(*uint16)(unsafe.Add(a, uint32(L)+2)) = uint16(iz)
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(iE)
	*(*int64)(unsafe.Add(a, uint32(L)+4)) = 65536
	ci = K + 16
	cj = 2147483647
	if uint32(ci) < uint32(cj) {
		goto al
	}
	ck = cj
am:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ck
	pI = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = pJ
	gM = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	N = e + base.I32_trunc_sat_f64_u(gM)
	iG = 6
	*(*uint8)(unsafe.Add(a, uint32(N)+16)) = uint8(iG)
	*(*float64)(unsafe.Add(a, uint32(N)+24)) = gL
	iH = 1
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(iH)
	cl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	if cl != 0 {
		goto an
	}
	iI = Fn2581(m, 70688)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(iI)
	fB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fB
	pK = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = pM
	Fn1456(m, b+2032, b+1344, 1054160, b+1328)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
ao:
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	cm = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(cm<<1)+uint32(_consts[15]))))
	a7 = cm * 12
	O = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[16])))
	iL = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[17])))
	if uint32(iL) <= uint32(O) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[16]))) = O + cn
	iM = *(*int32)(unsafe.Add(a, _consts[18]))
	iN = 37
	*(*uint8)(unsafe.Add(a, uint32(iM+int32(uint32(O)>>4)))) = uint8(iN)
	l = O
aq:
	iP = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(iP+l))) = c
	P = l + 32
	co = 0
ar:
	cp = 0
	iQ = *(*int32)(unsafe.Add(a, _consts[0]))
	cq = iQ + P
	*(*uint8)(unsafe.Add(a, uint32(cq+-16))) = uint8(cp)
	fD = 0
	*(*int64)(unsafe.Add(a, uint32(cq+-24))) = fD
	iR = *(*int32)(unsafe.Add(a, _consts[0]))
	cr = iR + P
	*(*uint8)(unsafe.Add(a, uint32(cr))) = uint8(cp)
	*(*int64)(unsafe.Add(a, uint32(cr+-8))) = fD
	cs = co + 2
	if 2 != cs {
		P = P + 32
		co = cs
		goto ar
	}
	iS = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(iS+l)+4)) = 2
	Q = e + l
	*(*uint8)(unsafe.Add(a, uint32(Q)+32)) = uint8(fC)
	*(*float64)(unsafe.Add(a, uint32(Q)+24)) = gM
	if uint32(base.I32_wrap_i64(fC)) < 3 {
		goto e
	}
	iT = 0
	ct = *(*int32)(unsafe.Add(a, _consts[5]))
	if ct == iT {
		goto e
	}
	if uint32(l) < uint32(ct) {
		goto as
	}
	iU = *(*int32)(unsafe.Add(a, _consts[6]))
	cu = int32(uint32(l) >> 5)
	cv = iU + cu&134217472 + cu&224
	pN = *(*int64)(unsafe.Add(a, uint32(cv)))
	pO = *(*int64)(unsafe.Add(a, uint32(cv)+16))
	if pN&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l)>>4)))%64))&(pO^-1) == 0 {
		goto e
	}
as:
	iV = *(*int32)(unsafe.Add(a, _consts[7]))
	iW = 1
	*(*uint8)(unsafe.Add(a, uint32(iV+int32(uint32(l)>>9)))) = uint8(iW)
e:
	iX = 0
	*(*uint8)(unsafe.Add(a, uint32(Q)+16)) = uint8(iX)
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 0
	iY = Fn2579(m, k, l)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	i0 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+176)) = uint8(i0)
	gN = base.F64_convert_i32_u(iY)
	*(*float64)(unsafe.Add(a, uint32(d)+168)) = gN
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = gN
	i1 = 0
	cw = *(*int32)(unsafe.Add(a, _consts[5]))
	if cw == i1 {
		goto z
	}
	if uint32(c) < uint32(cw) {
		goto at
	}
	i2 = *(*int32)(unsafe.Add(a, _consts[6]))
	cx = int32(uint32(c) >> 5)
	cy = i2 + cx&134217472 + cx&224
	pP = *(*int64)(unsafe.Add(a, uint32(cy)))
	pQ = *(*int64)(unsafe.Add(a, uint32(cy)+16))
	if pP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(pQ^-1) == 0 {
		goto z
	}
at:
	i3 = *(*int32)(unsafe.Add(a, _consts[7]))
	i4 = 1
	*(*uint8)(unsafe.Add(a, uint32(i3+int32(uint32(c)>>9)))) = uint8(i4)
z:
	i5 = Fn2579(m, f+77, 0)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = 6
	gO = base.F64_convert_i32_u(i5)
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = gO
	cz = b + 2032
	i7 = 2
	cA = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(cA<<1)+uint32(_consts[15]))))
	a8 = cA * 12
	R = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[16])))
	i8 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[17])))
	if uint32(i8) <= uint32(R) {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[16]))) = R + cB
	i9 = *(*int32)(unsafe.Add(a, _consts[18]))
	ja = 7
	*(*uint8)(unsafe.Add(a, uint32(i9+int32(uint32(R)>>4)))) = uint8(ja)
	S = R
av:
	*(*int64)(unsafe.Add(a, uint32(cz)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cz))) = base.F64_convert_i32_u(S)
	jc = 0
	jd = *(*int32)(unsafe.Add(a, _consts[0]))
	T = jd + S
	*(*uint16)(unsafe.Add(a, uint32(T)+2)) = uint16(i7)
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(jc)
	*(*int64)(unsafe.Add(a, uint32(T)+4)) = 65536
	cC = S + 16
	cD = 2147483647
	if uint32(cC) < uint32(cD) {
		goto aw
	}
	cE = cD
ax:
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = cE
	pR = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = pS
	gP = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	U = e + base.I32_trunc_sat_f64_u(gP)
	je = 6
	*(*uint8)(unsafe.Add(a, uint32(U)+16)) = uint8(je)
	*(*float64)(unsafe.Add(a, uint32(U)+24)) = gO
	jf = 1
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(jf)
	cF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	if cF != 0 {
		goto ay
	}
	jg = Fn2581(m, 70848)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(jg)
	fE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fE
	pT = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = pV
	Fn1456(m, b+2032, b+1312, 1054304, b+1296)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
az:
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	cG = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(cG<<1)+uint32(_consts[15]))))
	a9 = cG * 12
	V = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[16])))
	jj = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[17])))
	if uint32(jj) <= uint32(V) {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[16]))) = V + cH
	jk = *(*int32)(unsafe.Add(a, _consts[18]))
	jl = 37
	*(*uint8)(unsafe.Add(a, uint32(jk+int32(uint32(V)>>4)))) = uint8(jl)
	n = V
aB:
	jn = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(jn+n))) = c
	W = n + 32
	cI = 0
aC:
	cJ = 0
	jo = *(*int32)(unsafe.Add(a, _consts[0]))
	cK = jo + W
	*(*uint8)(unsafe.Add(a, uint32(cK+-16))) = uint8(cJ)
	fG = 0
	*(*int64)(unsafe.Add(a, uint32(cK+-24))) = fG
	jp = *(*int32)(unsafe.Add(a, _consts[0]))
	cL = jp + W
	*(*uint8)(unsafe.Add(a, uint32(cL))) = uint8(cJ)
	*(*int64)(unsafe.Add(a, uint32(cL+-8))) = fG
	cM = cI + 2
	if 2 != cM {
		W = W + 32
		cI = cM
		goto aC
	}
	jq = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(jq+n)+4)) = 2
	X = e + n
	*(*uint8)(unsafe.Add(a, uint32(X)+32)) = uint8(fF)
	*(*float64)(unsafe.Add(a, uint32(X)+24)) = gP
	if uint32(base.I32_wrap_i64(fF)) < 3 {
		goto f
	}
	jr = 0
	cN = *(*int32)(unsafe.Add(a, _consts[5]))
	if cN == jr {
		goto f
	}
	if uint32(n) < uint32(cN) {
		goto aD
	}
	js = *(*int32)(unsafe.Add(a, _consts[6]))
	cO = int32(uint32(n) >> 5)
	cP = js + cO&134217472 + cO&224
	pW = *(*int64)(unsafe.Add(a, uint32(cP)))
	pX = *(*int64)(unsafe.Add(a, uint32(cP)+16))
	if pW&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(n)>>4)))%64))&(pX^-1) == 0 {
		goto f
	}
aD:
	jt = *(*int32)(unsafe.Add(a, _consts[7]))
	ju = 1
	*(*uint8)(unsafe.Add(a, uint32(jt+int32(uint32(n)>>9)))) = uint8(ju)
f:
	jv = 0
	*(*uint8)(unsafe.Add(a, uint32(X)+16)) = uint8(jv)
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 0
	jw = Fn2579(m, k, n)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	jy = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+144)) = uint8(jy)
	*(*float64)(unsafe.Add(a, uint32(d)+136)) = base.F64_convert_i32_u(jw)
	jz = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[5]))
	if cQ == jz {
		goto A
	}
	if uint32(c) < uint32(cQ) {
		goto aE
	}
	jA = *(*int32)(unsafe.Add(a, _consts[6]))
	cR = int32(uint32(c) >> 5)
	cS = jA + cR&134217472 + cR&224
	pY = *(*int64)(unsafe.Add(a, uint32(cS)))
	pZ = *(*int64)(unsafe.Add(a, uint32(cS)+16))
	if pY&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(pZ^-1) == 0 {
		goto A
	}
aE:
	jB = *(*int32)(unsafe.Add(a, _consts[7]))
	jC = 1
	*(*uint8)(unsafe.Add(a, uint32(jB+int32(uint32(c)>>9)))) = uint8(jC)
A:
	jD = Fn2579(m, f+79, c)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = 6
	gQ = base.F64_convert_i32_u(jD)
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = gQ
	cT = b + 2032
	jF = 2
	cU = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(cU<<1)+uint32(_consts[15]))))
	ba = cU * 12
	Y = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[16])))
	jG = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[17])))
	if uint32(jG) <= uint32(Y) {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[16]))) = Y + cV
	jH = *(*int32)(unsafe.Add(a, _consts[18]))
	jI = 7
	*(*uint8)(unsafe.Add(a, uint32(jH+int32(uint32(Y)>>4)))) = uint8(jI)
	Z = Y
aG:
	*(*int64)(unsafe.Add(a, uint32(cT)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cT))) = base.F64_convert_i32_u(Z)
	jK = 0
	jL = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = jL + Z
	*(*uint16)(unsafe.Add(a, uint32(aa)+2)) = uint16(jF)
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(jK)
	*(*int64)(unsafe.Add(a, uint32(aa)+4)) = 65536
	cW = Z + 16
	cX = 2147483647
	if uint32(cW) < uint32(cX) {
		goto aH
	}
	cY = cX
aI:
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = cY
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = p1
	gR = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	ab = e + base.I32_trunc_sat_f64_u(gR)
	jM = 6
	*(*uint8)(unsafe.Add(a, uint32(ab)+16)) = uint8(jM)
	*(*float64)(unsafe.Add(a, uint32(ab)+24)) = gQ
	jN = 1
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(jN)
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	if cZ != 0 {
		goto aJ
	}
	jO = Fn2581(m, 70912)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(jO)
	fH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fH
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = p4
	Fn1456(m, b+2032, b+1280, 1054376, b+1264)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
aK:
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	c0 = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(c0<<1)+uint32(_consts[15]))))
	bb = c0 * 12
	ac = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[16])))
	jR = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[17])))
	if uint32(jR) <= uint32(ac) {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[16]))) = ac + c1
	jS = *(*int32)(unsafe.Add(a, _consts[18]))
	jT = 37
	*(*uint8)(unsafe.Add(a, uint32(jS+int32(uint32(ac)>>4)))) = uint8(jT)
	o = ac
aM:
	jV = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(jV+o))) = c
	ad = o + 32
	c2 = 0
aN:
	c3 = 0
	jW = *(*int32)(unsafe.Add(a, _consts[0]))
	c4 = jW + ad
	*(*uint8)(unsafe.Add(a, uint32(c4+-16))) = uint8(c3)
	fJ = 0
	*(*int64)(unsafe.Add(a, uint32(c4+-24))) = fJ
	jX = *(*int32)(unsafe.Add(a, _consts[0]))
	c5 = jX + ad
	*(*uint8)(unsafe.Add(a, uint32(c5))) = uint8(c3)
	*(*int64)(unsafe.Add(a, uint32(c5+-8))) = fJ
	c6 = c2 + 2
	if 2 != c6 {
		ad = ad + 32
		c2 = c6
		goto aN
	}
	jY = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(jY+o)+4)) = 2
	ae = e + o
	*(*uint8)(unsafe.Add(a, uint32(ae)+32)) = uint8(fI)
	*(*float64)(unsafe.Add(a, uint32(ae)+24)) = gR
	if uint32(base.I32_wrap_i64(fI)) < 3 {
		goto g
	}
	jZ = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[5]))
	if c7 == jZ {
		goto g
	}
	if uint32(o) < uint32(c7) {
		goto aO
	}
	j0 = *(*int32)(unsafe.Add(a, _consts[6]))
	c8 = int32(uint32(o) >> 5)
	c9 = j0 + c8&134217472 + c8&224
	p5 = *(*int64)(unsafe.Add(a, uint32(c9)))
	p6 = *(*int64)(unsafe.Add(a, uint32(c9)+16))
	if p5&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(o)>>4)))%64))&(p6^-1) == 0 {
		goto g
	}
aO:
	j1 = *(*int32)(unsafe.Add(a, _consts[7]))
	j2 = 1
	*(*uint8)(unsafe.Add(a, uint32(j1+int32(uint32(o)>>9)))) = uint8(j2)
g:
	j3 = 0
	*(*uint8)(unsafe.Add(a, uint32(ae)+16)) = uint8(j3)
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 0
	j4 = Fn2579(m, k, o)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(j4)
	j6 = Fn2579(m, f+80, 0)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = 6
	gS = base.F64_convert_i32_u(j6)
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = gS
	da = b + 2032
	j8 = 2
	db = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(db<<1)+uint32(_consts[15]))))
	bc = db * 12
	af = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[16])))
	j9 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[17])))
	if uint32(j9) <= uint32(af) {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[16]))) = af + dc
	ka = *(*int32)(unsafe.Add(a, _consts[18]))
	kb = 7
	*(*uint8)(unsafe.Add(a, uint32(ka+int32(uint32(af)>>4)))) = uint8(kb)
	ag = af
aQ:
	*(*int64)(unsafe.Add(a, uint32(da)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(da))) = base.F64_convert_i32_u(ag)
	kd = 0
	ke = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = ke + ag
	*(*uint16)(unsafe.Add(a, uint32(ah)+2)) = uint16(j8)
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(kd)
	*(*int64)(unsafe.Add(a, uint32(ah)+4)) = 65536
	dd = ag + 16
	de = 2147483647
	if uint32(dd) < uint32(de) {
		goto aR
	}
	df = de
aS:
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = df
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = p8
	gT = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	ai = e + base.I32_trunc_sat_f64_u(gT)
	kf = 6
	*(*uint8)(unsafe.Add(a, uint32(ai)+16)) = uint8(kf)
	*(*float64)(unsafe.Add(a, uint32(ai)+24)) = gS
	kg = 1
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(kg)
	dg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	if dg != 0 {
		goto aT
	}
	kh = Fn2581(m, 71936)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(kh)
	fK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fK
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = qb
	Fn1456(m, b+2032, b+1248, 1054664, b+1232)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
aU:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	dh = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	di = int32(*(*uint16)(unsafe.Add(a, uint32(dh<<1)+uint32(_consts[15]))))
	bd = dh * 12
	aj = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[16])))
	kk = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[17])))
	if uint32(kk) <= uint32(aj) {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[16]))) = aj + di
	kl = *(*int32)(unsafe.Add(a, _consts[18]))
	km = 37
	*(*uint8)(unsafe.Add(a, uint32(kl+int32(uint32(aj)>>4)))) = uint8(km)
	p = aj
aW:
	ko = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ko+p))) = c
	ak = p + 32
	dj = 0
aX:
	dk = 0
	kp = *(*int32)(unsafe.Add(a, _consts[0]))
	dl = kp + ak
	*(*uint8)(unsafe.Add(a, uint32(dl+-16))) = uint8(dk)
	fM = 0
	*(*int64)(unsafe.Add(a, uint32(dl+-24))) = fM
	kq = *(*int32)(unsafe.Add(a, _consts[0]))
	dm = kq + ak
	*(*uint8)(unsafe.Add(a, uint32(dm))) = uint8(dk)
	*(*int64)(unsafe.Add(a, uint32(dm+-8))) = fM
	dn = dj + 2
	if 2 != dn {
		ak = ak + 32
		dj = dn
		goto aX
	}
	kr = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(kr+p)+4)) = 2
	al = e + p
	*(*uint8)(unsafe.Add(a, uint32(al)+32)) = uint8(fL)
	*(*float64)(unsafe.Add(a, uint32(al)+24)) = gT
	if uint32(base.I32_wrap_i64(fL)) < 3 {
		goto h
	}
	ks = 0
	do = *(*int32)(unsafe.Add(a, _consts[5]))
	if do == ks {
		goto h
	}
	if uint32(p) < uint32(do) {
		goto aY
	}
	kt = *(*int32)(unsafe.Add(a, _consts[6]))
	dp = int32(uint32(p) >> 5)
	dq = kt + dp&134217472 + dp&224
	qc = *(*int64)(unsafe.Add(a, uint32(dq)))
	qd = *(*int64)(unsafe.Add(a, uint32(dq)+16))
	if qc&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(p)>>4)))%64))&(qd^-1) == 0 {
		goto h
	}
aY:
	ku = *(*int32)(unsafe.Add(a, _consts[7]))
	kv = 1
	*(*uint8)(unsafe.Add(a, uint32(ku+int32(uint32(p)>>9)))) = uint8(kv)
h:
	kw = 0
	*(*uint8)(unsafe.Add(a, uint32(al)+16)) = uint8(kw)
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = 0
	kx = Fn2579(m, k, p)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	kz = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+160)) = uint8(kz)
	*(*float64)(unsafe.Add(a, uint32(d)+152)) = base.F64_convert_i32_u(kx)
	kA = 0
	dr = *(*int32)(unsafe.Add(a, _consts[5]))
	if dr == kA {
		goto B
	}
	if uint32(c) < uint32(dr) {
		goto aZ
	}
	kB = *(*int32)(unsafe.Add(a, _consts[6]))
	ds = int32(uint32(c) >> 5)
	dt = kB + ds&134217472 + ds&224
	qe = *(*int64)(unsafe.Add(a, uint32(dt)))
	qf = *(*int64)(unsafe.Add(a, uint32(dt)+16))
	if qe&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(qf^-1) == 0 {
		goto B
	}
aZ:
	kC = *(*int32)(unsafe.Add(a, _consts[7]))
	kD = 1
	*(*uint8)(unsafe.Add(a, uint32(kC+int32(uint32(c)>>9)))) = uint8(kD)
B:
	kE = Fn2579(m, f+105, c)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = 6
	gU = base.F64_convert_i32_u(kE)
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = gU
	du = b + 2032
	kG = 2
	dv = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(dv<<1)+uint32(_consts[15]))))
	be = dv * 12
	am = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[16])))
	kH = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[17])))
	if uint32(kH) <= uint32(am) {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[16]))) = am + dw
	kI = *(*int32)(unsafe.Add(a, _consts[18]))
	kJ = 7
	*(*uint8)(unsafe.Add(a, uint32(kI+int32(uint32(am)>>4)))) = uint8(kJ)
	an = am
a1:
	*(*int64)(unsafe.Add(a, uint32(du)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(du))) = base.F64_convert_i32_u(an)
	kL = 0
	kM = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = kM + an
	*(*uint16)(unsafe.Add(a, uint32(ao)+2)) = uint16(kG)
	*(*uint16)(unsafe.Add(a, uint32(ao))) = uint16(kL)
	*(*int64)(unsafe.Add(a, uint32(ao)+4)) = 65536
	dx = an + 16
	dy = 2147483647
	if uint32(dx) < uint32(dy) {
		goto a2
	}
	dz = dy
a3:
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = dz
	qg = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = qh
	gV = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	ap = e + base.I32_trunc_sat_f64_u(gV)
	kN = 6
	*(*uint8)(unsafe.Add(a, uint32(ap)+16)) = uint8(kN)
	*(*float64)(unsafe.Add(a, uint32(ap)+24)) = gU
	kO = 1
	*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(kO)
	dA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	if dA != 0 {
		goto a4
	}
	kP = Fn2581(m, 72000)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(kP)
	fN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fN
	qi = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = qk
	Fn1456(m, b+2032, b+1216, 1054736, b+1200)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
a5:
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	dB = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(dB<<1)+uint32(_consts[15]))))
	bf = dB * 12
	aq = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[16])))
	kS = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[17])))
	if uint32(kS) <= uint32(aq) {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[16]))) = aq + dC
	kT = *(*int32)(unsafe.Add(a, _consts[18]))
	kU = 37
	*(*uint8)(unsafe.Add(a, uint32(kT+int32(uint32(aq)>>4)))) = uint8(kU)
	q = aq
a7:
	kW = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(kW+q))) = c
	ar = q + 32
	dD = 0
a8:
	dE = 0
	kX = *(*int32)(unsafe.Add(a, _consts[0]))
	dF = kX + ar
	*(*uint8)(unsafe.Add(a, uint32(dF+-16))) = uint8(dE)
	fP = 0
	*(*int64)(unsafe.Add(a, uint32(dF+-24))) = fP
	kY = *(*int32)(unsafe.Add(a, _consts[0]))
	dG = kY + ar
	*(*uint8)(unsafe.Add(a, uint32(dG))) = uint8(dE)
	*(*int64)(unsafe.Add(a, uint32(dG+-8))) = fP
	dH = dD + 2
	if 2 != dH {
		ar = ar + 32
		dD = dH
		goto a8
	}
	kZ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(kZ+q)+4)) = 2
	as = e + q
	*(*uint8)(unsafe.Add(a, uint32(as)+32)) = uint8(fO)
	*(*float64)(unsafe.Add(a, uint32(as)+24)) = gV
	if uint32(base.I32_wrap_i64(fO)) < 3 {
		goto i
	}
	k0 = 0
	dI = *(*int32)(unsafe.Add(a, _consts[5]))
	if dI == k0 {
		goto i
	}
	if uint32(q) < uint32(dI) {
		goto a9
	}
	k1 = *(*int32)(unsafe.Add(a, _consts[6]))
	dJ = int32(uint32(q) >> 5)
	dK = k1 + dJ&134217472 + dJ&224
	ql = *(*int64)(unsafe.Add(a, uint32(dK)))
	qm = *(*int64)(unsafe.Add(a, uint32(dK)+16))
	if ql&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(q)>>4)))%64))&(qm^-1) == 0 {
		goto i
	}
a9:
	k2 = *(*int32)(unsafe.Add(a, _consts[7]))
	k3 = 1
	*(*uint8)(unsafe.Add(a, uint32(k2+int32(uint32(q)>>9)))) = uint8(k3)
i:
	k4 = 0
	*(*uint8)(unsafe.Add(a, uint32(as)+16)) = uint8(k4)
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = 0
	k5 = Fn2579(m, k, q)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	k7 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+208)) = uint8(k7)
	*(*float64)(unsafe.Add(a, uint32(d)+200)) = base.F64_convert_i32_u(k5)
	k8 = 0
	dL = *(*int32)(unsafe.Add(a, _consts[5]))
	if dL == k8 {
		goto C
	}
	if uint32(c) < uint32(dL) {
		goto ba
	}
	k9 = *(*int32)(unsafe.Add(a, _consts[6]))
	dM = int32(uint32(c) >> 5)
	dN = k9 + dM&134217472 + dM&224
	qn = *(*int64)(unsafe.Add(a, uint32(dN)))
	qo = *(*int64)(unsafe.Add(a, uint32(dN)+16))
	if qn&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(qo^-1) == 0 {
		goto C
	}
ba:
	la = *(*int32)(unsafe.Add(a, _consts[7]))
	lb = 1
	*(*uint8)(unsafe.Add(a, uint32(la+int32(uint32(c)>>9)))) = uint8(lb)
C:
	lc = Fn2579(m, f+106, c)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = 6
	gW = base.F64_convert_i32_u(lc)
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = gW
	dO = b + 2032
	le = 2
	dP = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(dP<<1)+uint32(_consts[15]))))
	bg = dP * 12
	at = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[16])))
	lf = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[17])))
	if uint32(lf) <= uint32(at) {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[16]))) = at + dQ
	lg = *(*int32)(unsafe.Add(a, _consts[18]))
	lh = 7
	*(*uint8)(unsafe.Add(a, uint32(lg+int32(uint32(at)>>4)))) = uint8(lh)
	au = at
bc:
	*(*int64)(unsafe.Add(a, uint32(dO)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(dO))) = base.F64_convert_i32_u(au)
	lj = 0
	lk = *(*int32)(unsafe.Add(a, _consts[0]))
	av = lk + au
	*(*uint16)(unsafe.Add(a, uint32(av)+2)) = uint16(le)
	*(*uint16)(unsafe.Add(a, uint32(av))) = uint16(lj)
	*(*int64)(unsafe.Add(a, uint32(av)+4)) = 65536
	dR = au + 16
	dS = 2147483647
	if uint32(dR) < uint32(dS) {
		goto bd
	}
	dT = dS
be:
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = dT
	qp = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = qq
	gX = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	aw = e + base.I32_trunc_sat_f64_u(gX)
	ll = 6
	*(*uint8)(unsafe.Add(a, uint32(aw)+16)) = uint8(ll)
	*(*float64)(unsafe.Add(a, uint32(aw)+24)) = gW
	lm = 1
	*(*uint16)(unsafe.Add(a, uint32(aw))) = uint16(lm)
	dU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	if dU != 0 {
		goto bf
	}
	ln = Fn2581(m, 73616)
	a = m.M
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(ln)
	fQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fQ
	qr = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = qt
	Fn1456(m, b+2032, b+1184, 1055456, b+1168)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
bg:
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	dV = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(dV<<1)+uint32(_consts[15]))))
	bh = dV * 12
	ax = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[16])))
	lq = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[17])))
	if uint32(lq) <= uint32(ax) {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[16]))) = ax + dW
	lr = *(*int32)(unsafe.Add(a, _consts[18]))
	ls = 37
	*(*uint8)(unsafe.Add(a, uint32(lr+int32(uint32(ax)>>4)))) = uint8(ls)
	r = ax
bi:
	lu = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(lu+r))) = c
	ay = r + 32
	dX = 0
bj:
	dY = 0
	lv = *(*int32)(unsafe.Add(a, _consts[0]))
	dZ = lv + ay
	*(*uint8)(unsafe.Add(a, uint32(dZ+-16))) = uint8(dY)
	fS = 0
	*(*int64)(unsafe.Add(a, uint32(dZ+-24))) = fS
	lw = *(*int32)(unsafe.Add(a, _consts[0]))
	d0 = lw + ay
	*(*uint8)(unsafe.Add(a, uint32(d0))) = uint8(dY)
	*(*int64)(unsafe.Add(a, uint32(d0+-8))) = fS
	d1 = dX + 2
	if 2 != d1 {
		ay = ay + 32
		dX = d1
		goto bj
	}
	lx = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(lx+r)+4)) = 2
	az = e + r
	*(*uint8)(unsafe.Add(a, uint32(az)+32)) = uint8(fR)
	*(*float64)(unsafe.Add(a, uint32(az)+24)) = gX
	if uint32(base.I32_wrap_i64(fR)) < 3 {
		goto j
	}
	ly = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[5]))
	if d2 == ly {
		goto j
	}
	if uint32(r) < uint32(d2) {
		goto bk
	}
	lz = *(*int32)(unsafe.Add(a, _consts[6]))
	d3 = int32(uint32(r) >> 5)
	d4 = lz + d3&134217472 + d3&224
	qu = *(*int64)(unsafe.Add(a, uint32(d4)))
	qv = *(*int64)(unsafe.Add(a, uint32(d4)+16))
	if qu&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(r)>>4)))%64))&(qv^-1) == 0 {
		goto j
	}
bk:
	lA = *(*int32)(unsafe.Add(a, _consts[7]))
	lB = 1
	*(*uint8)(unsafe.Add(a, uint32(lA+int32(uint32(r)>>9)))) = uint8(lB)
j:
	lC = 0
	*(*uint8)(unsafe.Add(a, uint32(az)+16)) = uint8(lC)
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = 0
	lD = Fn2579(m, k, r)
	a = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	lF = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+192)) = uint8(lF)
	*(*float64)(unsafe.Add(a, uint32(d)+184)) = base.F64_convert_i32_u(lD)
	lG = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[5]))
	if d5 == lG {
		goto D
	}
	if uint32(c) < uint32(d5) {
		goto bl
	}
	lH = *(*int32)(unsafe.Add(a, _consts[6]))
	d6 = int32(uint32(c) >> 5)
	d7 = lH + d6&134217472 + d6&224
	qw = *(*int64)(unsafe.Add(a, uint32(d7)))
	qx = *(*int64)(unsafe.Add(a, uint32(d7)+16))
	if qw&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(qx^-1) == 0 {
		goto D
	}
bl:
	lI = *(*int32)(unsafe.Add(a, _consts[7]))
	lJ = 1
	*(*uint8)(unsafe.Add(a, uint32(lI+int32(uint32(c)>>9)))) = uint8(lJ)
D:
	lK = Fn2579(m, f+125, c)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = 6
	gY = base.F64_convert_i32_u(lK)
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = gY
	d8 = b + 2032
	lM = 2
	d9 = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(d9<<1)+uint32(_consts[15]))))
	bi = d9 * 12
	aA = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[16])))
	lN = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[17])))
	if uint32(lN) <= uint32(aA) {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[16]))) = aA + ea
	lO = *(*int32)(unsafe.Add(a, _consts[18]))
	lP = 7
	*(*uint8)(unsafe.Add(a, uint32(lO+int32(uint32(aA)>>4)))) = uint8(lP)
	aB = aA
bn:
	*(*int64)(unsafe.Add(a, uint32(d8)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(d8))) = base.F64_convert_i32_u(aB)
	lR = 0
	lS = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = lS + aB
	*(*uint16)(unsafe.Add(a, uint32(aC)+2)) = uint16(lM)
	*(*uint16)(unsafe.Add(a, uint32(aC))) = uint16(lR)
	*(*int64)(unsafe.Add(a, uint32(aC)+4)) = 65536
	eb = aB + 16
	ec = 2147483647
	if uint32(eb) < uint32(ec) {
		goto bo
	}
	ed = ec
bp:
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = ed
	qy = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = qy
	qz = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = qz
	gZ = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	aD = e + base.I32_trunc_sat_f64_u(gZ)
	lT = 6
	*(*uint8)(unsafe.Add(a, uint32(aD)+16)) = uint8(lT)
	*(*float64)(unsafe.Add(a, uint32(aD)+24)) = gY
	lU = 1
	*(*uint16)(unsafe.Add(a, uint32(aD))) = uint16(lU)
	ee = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	if ee != 0 {
		goto bq
	}
	lV = Fn2581(m, 73736)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(lV)
	fT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fT
	qA = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = qC
	Fn1456(m, b+2032, b+1152, 1055600, b+1136)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
br:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	ef = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(ef<<1)+uint32(_consts[15]))))
	bj = ef * 12
	aE = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[16])))
	lY = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[17])))
	if uint32(lY) <= uint32(aE) {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[16]))) = aE + eg
	lZ = *(*int32)(unsafe.Add(a, _consts[18]))
	l1 = 37
	*(*uint8)(unsafe.Add(a, uint32(lZ+int32(uint32(aE)>>4)))) = uint8(l1)
	s = aE
bt:
	l3 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l3+s))) = c
	aF = s + 32
	eh = 0
bu:
	ei = 0
	l4 = *(*int32)(unsafe.Add(a, _consts[0]))
	ej = l4 + aF
	*(*uint8)(unsafe.Add(a, uint32(ej+-16))) = uint8(ei)
	fV = 0
	*(*int64)(unsafe.Add(a, uint32(ej+-24))) = fV
	l5 = *(*int32)(unsafe.Add(a, _consts[0]))
	ek = l5 + aF
	*(*uint8)(unsafe.Add(a, uint32(ek))) = uint8(ei)
	*(*int64)(unsafe.Add(a, uint32(ek+-8))) = fV
	el = eh + 2
	if 2 != el {
		aF = aF + 32
		eh = el
		goto bu
	}
	l6 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l6+s)+4)) = 2
	aG = e + s
	*(*uint8)(unsafe.Add(a, uint32(aG)+32)) = uint8(fU)
	*(*float64)(unsafe.Add(a, uint32(aG)+24)) = gZ
	if uint32(base.I32_wrap_i64(fU)) < 3 {
		goto k
	}
	l7 = 0
	em = *(*int32)(unsafe.Add(a, _consts[5]))
	if em == l7 {
		goto k
	}
	if uint32(s) < uint32(em) {
		goto bv
	}
	l8 = *(*int32)(unsafe.Add(a, _consts[6]))
	en = int32(uint32(s) >> 5)
	eo = l8 + en&134217472 + en&224
	qD = *(*int64)(unsafe.Add(a, uint32(eo)))
	qE = *(*int64)(unsafe.Add(a, uint32(eo)+16))
	if qD&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(s)>>4)))%64))&(qE^-1) == 0 {
		goto k
	}
bv:
	l9 = *(*int32)(unsafe.Add(a, _consts[7]))
	ma = 1
	*(*uint8)(unsafe.Add(a, uint32(l9+int32(uint32(s)>>9)))) = uint8(ma)
k:
	mb = 0
	*(*uint8)(unsafe.Add(a, uint32(aG)+16)) = uint8(mb)
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 0
	mc = Fn2579(m, k, s)
	a = m.M
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	me = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+224)) = uint8(me)
	*(*float64)(unsafe.Add(a, uint32(d)+216)) = base.F64_convert_i32_u(mc)
	mf = 0
	ep = *(*int32)(unsafe.Add(a, _consts[5]))
	if ep == mf {
		goto E
	}
	if uint32(c) < uint32(ep) {
		goto bw
	}
	mg = *(*int32)(unsafe.Add(a, _consts[6]))
	eq = int32(uint32(c) >> 5)
	er = mg + eq&134217472 + eq&224
	qF = *(*int64)(unsafe.Add(a, uint32(er)))
	qG = *(*int64)(unsafe.Add(a, uint32(er)+16))
	if qF&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(qG^-1) == 0 {
		goto E
	}
bw:
	mh = *(*int32)(unsafe.Add(a, _consts[7]))
	mi = 1
	*(*uint8)(unsafe.Add(a, uint32(mh+int32(uint32(c)>>9)))) = uint8(mi)
E:
	mj = Fn2579(m, f+127, c)
	a = m.M
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = 6
	g0 = base.F64_convert_i32_u(mj)
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = g0
	es = b + 2032
	ml = 2
	et = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(et<<1)+uint32(_consts[15]))))
	bk = et * 12
	aH = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[16])))
	mm = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[17])))
	if uint32(mm) <= uint32(aH) {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[16]))) = aH + eu
	mn = *(*int32)(unsafe.Add(a, _consts[18]))
	mo = 7
	*(*uint8)(unsafe.Add(a, uint32(mn+int32(uint32(aH)>>4)))) = uint8(mo)
	aI = aH
by:
	*(*int64)(unsafe.Add(a, uint32(es)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(es))) = base.F64_convert_i32_u(aI)
	mq = 0
	mr = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = mr + aI
	*(*uint16)(unsafe.Add(a, uint32(aJ)+2)) = uint16(ml)
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(mq)
	*(*int64)(unsafe.Add(a, uint32(aJ)+4)) = 65536
	ev = aI + 16
	ew = 2147483647
	if uint32(ev) < uint32(ew) {
		goto bz
	}
	ex = ew
bA:
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = ex
	qH = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = qI
	g1 = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	aK = e + base.I32_trunc_sat_f64_u(g1)
	ms = 6
	*(*uint8)(unsafe.Add(a, uint32(aK)+16)) = uint8(ms)
	*(*float64)(unsafe.Add(a, uint32(aK)+24)) = g0
	mt = 1
	*(*uint16)(unsafe.Add(a, uint32(aK))) = uint16(mt)
	ey = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	if ey != 0 {
		goto bB
	}
	mu = Fn2581(m, 106304)
	a = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(mu)
	fW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fW
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = qL
	Fn1456(m, b+2032, b+1120, 1068992, b+1104)
	a = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
bC:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	ez = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(ez<<1)+uint32(_consts[15]))))
	bl = ez * 12
	aL = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[16])))
	mx = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[17])))
	if uint32(mx) <= uint32(aL) {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[16]))) = aL + eA
	my = *(*int32)(unsafe.Add(a, _consts[18]))
	mz = 37
	*(*uint8)(unsafe.Add(a, uint32(my+int32(uint32(aL)>>4)))) = uint8(mz)
	t = aL
bE:
	mB = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(mB+t))) = c
	aM = t + 32
	eB = 0
bF:
	eC = 0
	mC = *(*int32)(unsafe.Add(a, _consts[0]))
	eD = mC + aM
	*(*uint8)(unsafe.Add(a, uint32(eD+-16))) = uint8(eC)
	fY = 0
	*(*int64)(unsafe.Add(a, uint32(eD+-24))) = fY
	mD = *(*int32)(unsafe.Add(a, _consts[0]))
	eE = mD + aM
	*(*uint8)(unsafe.Add(a, uint32(eE))) = uint8(eC)
	*(*int64)(unsafe.Add(a, uint32(eE+-8))) = fY
	eF = eB + 2
	if 2 != eF {
		aM = aM + 32
		eB = eF
		goto bF
	}
	mE = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(mE+t)+4)) = 2
	aN = e + t
	*(*uint8)(unsafe.Add(a, uint32(aN)+32)) = uint8(fX)
	*(*float64)(unsafe.Add(a, uint32(aN)+24)) = g1
	if uint32(base.I32_wrap_i64(fX)) < 3 {
		goto l
	}
	mF = 0
	eG = *(*int32)(unsafe.Add(a, _consts[5]))
	if eG == mF {
		goto l
	}
	if uint32(t) < uint32(eG) {
		goto bG
	}
	mG = *(*int32)(unsafe.Add(a, _consts[6]))
	eH = int32(uint32(t) >> 5)
	eI = mG + eH&134217472 + eH&224
	qM = *(*int64)(unsafe.Add(a, uint32(eI)))
	qN = *(*int64)(unsafe.Add(a, uint32(eI)+16))
	if qM&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(t)>>4)))%64))&(qN^-1) == 0 {
		goto l
	}
bG:
	mH = *(*int32)(unsafe.Add(a, _consts[7]))
	mI = 1
	*(*uint8)(unsafe.Add(a, uint32(mH+int32(uint32(t)>>9)))) = uint8(mI)
l:
	mJ = 0
	*(*uint8)(unsafe.Add(a, uint32(aN)+16)) = uint8(mJ)
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = 0
	mK = Fn2579(m, k, t)
	a = m.M
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	mM = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+240)) = uint8(mM)
	*(*float64)(unsafe.Add(a, uint32(d)+232)) = base.F64_convert_i32_u(mK)
	mN = 0
	eJ = *(*int32)(unsafe.Add(a, _consts[5]))
	if eJ == mN {
		goto F
	}
	if uint32(c) < uint32(eJ) {
		goto bH
	}
	mO = *(*int32)(unsafe.Add(a, _consts[6]))
	eK = int32(uint32(c) >> 5)
	eL = mO + eK&134217472 + eK&224
	qO = *(*int64)(unsafe.Add(a, uint32(eL)))
	qP = *(*int64)(unsafe.Add(a, uint32(eL)+16))
	if qO&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(qP^-1) == 0 {
		goto F
	}
bH:
	mP = *(*int32)(unsafe.Add(a, _consts[7]))
	mQ = 1
	*(*uint8)(unsafe.Add(a, uint32(mP+int32(uint32(c)>>9)))) = uint8(mQ)
F:
	mR = Fn2579(m, f+882, c)
	a = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = 6
	g2 = base.F64_convert_i32_u(mR)
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = g2
	eM = b + 2032
	mT = 2
	eN = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(eN<<1)+uint32(_consts[15]))))
	bm = eN * 12
	aO = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[16])))
	mU = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[17])))
	if uint32(mU) <= uint32(aO) {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[16]))) = aO + eO
	mV = *(*int32)(unsafe.Add(a, _consts[18]))
	mW = 7
	*(*uint8)(unsafe.Add(a, uint32(mV+int32(uint32(aO)>>4)))) = uint8(mW)
	aP = aO
bJ:
	*(*int64)(unsafe.Add(a, uint32(eM)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(eM))) = base.F64_convert_i32_u(aP)
	mY = 0
	mZ = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = mZ + aP
	*(*uint16)(unsafe.Add(a, uint32(aQ)+2)) = uint16(mT)
	*(*uint16)(unsafe.Add(a, uint32(aQ))) = uint16(mY)
	*(*int64)(unsafe.Add(a, uint32(aQ)+4)) = 65536
	eP = aP + 16
	eQ = 2147483647
	if uint32(eP) < uint32(eQ) {
		goto bK
	}
	eR = eQ
bL:
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = eR
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = qR
	g3 = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	aR = e + base.I32_trunc_sat_f64_u(g3)
	m0 = 6
	*(*uint8)(unsafe.Add(a, uint32(aR)+16)) = uint8(m0)
	*(*float64)(unsafe.Add(a, uint32(aR)+24)) = g2
	m1 = 1
	*(*uint16)(unsafe.Add(a, uint32(aR))) = uint16(m1)
	eS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	if eS != 0 {
		goto bM
	}
	m2 = Fn2581(m, 106368)
	a = m.M
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(m2)
	fZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fZ
	qS = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = qU
	Fn1456(m, b+2032, b+1088, 1069136, b+1072)
	a = m.M
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
bN:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	eT = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(eT<<1)+uint32(_consts[15]))))
	bn = eT * 12
	aS = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[16])))
	m5 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[17])))
	if uint32(m5) <= uint32(aS) {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[16]))) = aS + eU
	m6 = *(*int32)(unsafe.Add(a, _consts[18]))
	m7 = 37
	*(*uint8)(unsafe.Add(a, uint32(m6+int32(uint32(aS)>>4)))) = uint8(m7)
	u = aS
bP:
	m9 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(m9+u))) = c
	aT = u + 32
	eV = 0
bQ:
	eW = 0
	na = *(*int32)(unsafe.Add(a, _consts[0]))
	eX = na + aT
	*(*uint8)(unsafe.Add(a, uint32(eX+-16))) = uint8(eW)
	f1 = 0
	*(*int64)(unsafe.Add(a, uint32(eX+-24))) = f1
	nb = *(*int32)(unsafe.Add(a, _consts[0]))
	eY = nb + aT
	*(*uint8)(unsafe.Add(a, uint32(eY))) = uint8(eW)
	*(*int64)(unsafe.Add(a, uint32(eY+-8))) = f1
	eZ = eV + 2
	if 2 != eZ {
		aT = aT + 32
		eV = eZ
		goto bQ
	}
	nc = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(nc+u)+4)) = 2
	aU = e + u
	*(*uint8)(unsafe.Add(a, uint32(aU)+32)) = uint8(f0)
	*(*float64)(unsafe.Add(a, uint32(aU)+24)) = g3
	if uint32(base.I32_wrap_i64(f0)) < 3 {
		goto m
	}
	nd = 0
	e0 = *(*int32)(unsafe.Add(a, _consts[5]))
	if e0 == nd {
		goto m
	}
	if uint32(u) < uint32(e0) {
		goto bR
	}
	ne = *(*int32)(unsafe.Add(a, _consts[6]))
	e1 = int32(uint32(u) >> 5)
	e2 = ne + e1&134217472 + e1&224
	qV = *(*int64)(unsafe.Add(a, uint32(e2)))
	qW = *(*int64)(unsafe.Add(a, uint32(e2)+16))
	if qV&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(u)>>4)))%64))&(qW^-1) == 0 {
		goto m
	}
bR:
	nf = *(*int32)(unsafe.Add(a, _consts[7]))
	ng = 1
	*(*uint8)(unsafe.Add(a, uint32(nf+int32(uint32(u)>>9)))) = uint8(ng)
m:
	nh = 0
	*(*uint8)(unsafe.Add(a, uint32(aU)+16)) = uint8(nh)
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = 0
	ni = Fn2579(m, k, u)
	a = m.M
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 6
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a0
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(ni)
	qX = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = qY
	Fn1693(m, b+2256, b+1056, b+1040)
	a = m.M
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = v
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = q0
	Fn555(m, b+2176, c, b+1024, b+1008, b+992)
	a = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	sH = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	*(*float64)(unsafe.Add(a, uint32(d)+248)) = sH
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*uint8)(unsafe.Add(a, uint32(d)+256)) = uint8(f2)
	if uint32(base.I32_wrap_i64(f2)) < 3 {
		goto n
	}
	nm = 0
	e3 = *(*int32)(unsafe.Add(a, _consts[5]))
	if e3 == nm {
		goto n
	}
	if uint32(c) < uint32(e3) {
		goto bS
	}
	nn = *(*int32)(unsafe.Add(a, _consts[6]))
	e4 = int32(uint32(c) >> 5)
	e5 = nn + e4&134217472 + e4&224
	q1 = *(*int64)(unsafe.Add(a, uint32(e5)))
	q2 = *(*int64)(unsafe.Add(a, uint32(e5)+16))
	if q1&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(q2^-1) == 0 {
		goto n
	}
bS:
	no = *(*int32)(unsafe.Add(a, _consts[7]))
	np = 1
	*(*uint8)(unsafe.Add(a, uint32(no+int32(uint32(c)>>9)))) = uint8(np)
n:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = a1
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = q4
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = a1
	Fn1693(m, b+2032, b+976, b+960)
	a = m.M
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = f4
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = f3
	Fn555(m, b+2160, c, b+944, b+928, b+912)
	a = m.M
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a2
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = q6
	Fn1693(m, b+2032, b+896, b+880)
	a = m.M
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = f6
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = f5
	Fn555(m, b+2032, c, b+864, b+848, b+832)
	a = m.M
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	sI = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(d)+304)) = uint8(f7)
	*(*float64)(unsafe.Add(a, uint32(d)+296)) = sI
	if uint32(base.I32_wrap_i64(f7)) < 3 {
		goto o
	}
	nu = 0
	e6 = *(*int32)(unsafe.Add(a, _consts[5]))
	if e6 == nu {
		goto o
	}
	if uint32(c) < uint32(e6) {
		goto bT
	}
	nv = *(*int32)(unsafe.Add(a, _consts[6]))
	e7 = int32(uint32(c) >> 5)
	e8 = nv + e7&134217472 + e7&224
	q7 = *(*int64)(unsafe.Add(a, uint32(e8)))
	q8 = *(*int64)(unsafe.Add(a, uint32(e8)+16))
	if q7&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(q8^-1) == 0 {
		goto o
	}
bT:
	nw = *(*int32)(unsafe.Add(a, _consts[7]))
	nx = 1
	*(*uint8)(unsafe.Add(a, uint32(nw+int32(uint32(c)>>9)))) = uint8(nx)
o:
	ny = Fn2579(m, f+902, 0)
	a = m.M
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	g4 = base.F64_convert_i32_u(ny)
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = g4
	f8 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = f8
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = q9
	Fn2612(m, b+2032, b+816, 328, 1317248)
	a = m.M
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	ra = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = rd
	Fn2612(m, b+2032, b+800, 69048, 1317320)
	a = m.M
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = f9
	re = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = re
	if base.I32_wrap_i64(f9) != 7 {
		goto G
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if 1 < uint64(ga+-1) {
		goto bU
	}
	g5 = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	g6 = float64(0)
	if base.F64_gt(g5, g6)|base.F64_lt(g5, g6) != 1 {
		goto p
	}
G:
	rj = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = rk
	z = b + 1696
	bo = b + 768
	nE = m.G0
	i = nE - 48
	m.G0 = i
	e9 = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	if e9 == 6 {
		goto bV
	}
	if e9 != 33 {
		goto bW
	}
	nF = 0
	fa = *(*int32)(unsafe.Add(a, _consts[0]))
	sJ = *(*float64)(unsafe.Add(a, uint32(bo)))
	bp = fa + base.I32_trunc_sat_f64_u(sJ)
	nG = *(*int32)(unsafe.Add(a, uint32(bp)))
	if nG == nF {
		goto bX
	}
	nH = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	if nH != 0 {
		goto bY
	}
bX:
	gd = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = gd
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = gd
b:
	gf = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = gg
	*(*int64)(unsafe.Add(a, uint32(i))) = gg
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = gf
	Fn1221(m, z, i)
	a = m.M
H:
	m.G0 = i + 48
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	if 1 < uint64(gh+-1) {
		goto bZ
	}
	g7 = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	g8 = float64(0)
	if base.F64_gt(g7, g8)|base.F64_lt(g7, g8) == 1 {
		goto I
	}
J:
	Fn2501(m, 42, 106488)
	a = m.M
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	hg = Fn2503(m, bu, 37)
	a = m.M
	c = hg
	goto P
a:
	return
Y:
	h4 = Fn2503(m, bX, 7)
	a = m.M
	D = h4
	goto Z
aa:
	b0 = bY
	goto ab
ac:
	*(*uint16)(unsafe.Add(a, uint32(F)+6)) = uint16(b1)
	goto ad
ae:
	ig = Fn2503(m, b3, 37)
	a = m.M
	j = ig
	goto af
aj:
	iD = Fn2503(m, ch, 7)
	a = m.M
	K = iD
	goto ak
al:
	ck = ci
	goto am
an:
	*(*uint16)(unsafe.Add(a, uint32(N)+6)) = uint16(cl)
	goto ao
ap:
	iO = Fn2503(m, cn, 37)
	a = m.M
	l = iO
	goto aq
au:
	jb = Fn2503(m, cB, 7)
	a = m.M
	S = jb
	goto av
aw:
	cE = cC
	goto ax
ay:
	*(*uint16)(unsafe.Add(a, uint32(U)+6)) = uint16(cF)
	goto az
aA:
	jm = Fn2503(m, cH, 37)
	a = m.M
	n = jm
	goto aB
aF:
	jJ = Fn2503(m, cV, 7)
	a = m.M
	Z = jJ
	goto aG
aH:
	cY = cW
	goto aI
aJ:
	*(*uint16)(unsafe.Add(a, uint32(ab)+6)) = uint16(cZ)
	goto aK
aL:
	jU = Fn2503(m, c1, 37)
	a = m.M
	o = jU
	goto aM
aP:
	kc = Fn2503(m, dc, 7)
	a = m.M
	ag = kc
	goto aQ
aR:
	df = dd
	goto aS
aT:
	*(*uint16)(unsafe.Add(a, uint32(ai)+6)) = uint16(dg)
	goto aU
aV:
	kn = Fn2503(m, di, 37)
	a = m.M
	p = kn
	goto aW
a0:
	kK = Fn2503(m, dw, 7)
	a = m.M
	an = kK
	goto a1
a2:
	dz = dx
	goto a3
a4:
	*(*uint16)(unsafe.Add(a, uint32(ap)+6)) = uint16(dA)
	goto a5
a6:
	kV = Fn2503(m, dC, 37)
	a = m.M
	q = kV
	goto a7
bb:
	li = Fn2503(m, dQ, 7)
	a = m.M
	au = li
	goto bc
bd:
	dT = dR
	goto be
bf:
	*(*uint16)(unsafe.Add(a, uint32(aw)+6)) = uint16(dU)
	goto bg
bh:
	lt = Fn2503(m, dW, 37)
	a = m.M
	r = lt
	goto bi
bm:
	lQ = Fn2503(m, ea, 7)
	a = m.M
	aB = lQ
	goto bn
bo:
	ed = eb
	goto bp
bq:
	*(*uint16)(unsafe.Add(a, uint32(aD)+6)) = uint16(ee)
	goto br
bs:
	l2 = Fn2503(m, eg, 37)
	a = m.M
	s = l2
	goto bt
bx:
	mp = Fn2503(m, eu, 7)
	a = m.M
	aI = mp
	goto by
bz:
	ex = ev
	goto bA
bB:
	*(*uint16)(unsafe.Add(a, uint32(aK)+6)) = uint16(ey)
	goto bC
bD:
	mA = Fn2503(m, eA, 37)
	a = m.M
	t = mA
	goto bE
bI:
	mX = Fn2503(m, eO, 7)
	a = m.M
	aP = mX
	goto bJ
bK:
	eR = eP
	goto bL
bM:
	*(*uint16)(unsafe.Add(a, uint32(aR)+6)) = uint16(eS)
	goto bN
bO:
	m8 = Fn2503(m, eU, 37)
	a = m.M
	u = m8
	goto bP
q:
	Fn2501(m, 42, 106544)
	a = m.M
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	gj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = gj
	gk = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gk
	rB = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = rC
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gj
	rD = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = rE
	Fn1516(m, b+2032, b+592, b+576, b+560, 0)
	a = m.M
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	nS = Fn2579(m, f+884, 0)
	a = m.M
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(nS)
	gl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gl
	gm = 4681030567523778560
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gm
	gn = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gn
	rF = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = rF
	rG = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = rG
	rH = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = rH
	Fn1264(m, b+2032, b+544, b+528, b+512)
	a = m.M
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	nV = Fn2579(m, f+885, 0)
	a = m.M
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(nV)
	gp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gp
	gq = 4679536331221630976
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gq
	gr = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gr
	rI = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = rI
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = rK
	Fn1264(m, b+2032, b+496, b+480, b+464)
	a = m.M
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	nY = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+320)) = uint8(nY)
	*(*float64)(unsafe.Add(a, uint32(d)+312)) = g4
	nZ = 0
	fd = *(*int32)(unsafe.Add(a, _consts[5]))
	if fd == nZ {
		goto L
	}
	if uint32(c) < uint32(fd) {
		goto b0
	}
	n0 = *(*int32)(unsafe.Add(a, _consts[6]))
	fe = int32(uint32(c) >> 5)
	ff = n0 + fe&134217472 + fe&224
	rL = *(*int64)(unsafe.Add(a, uint32(ff)))
	rM = *(*int64)(unsafe.Add(a, uint32(ff)+16))
	if rL&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(rM^-1) == 0 {
		goto L
	}
b0:
	n1 = *(*int32)(unsafe.Add(a, _consts[7]))
	n2 = 1
	*(*uint8)(unsafe.Add(a, uint32(n1+int32(uint32(c)>>9)))) = uint8(n2)
L:
	n3 = Fn2579(m, f+886, c)
	a = m.M
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	n5 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+272)) = uint8(n5)
	*(*float64)(unsafe.Add(a, uint32(d)+264)) = base.F64_convert_i32_u(n3)
	n6 = 0
	fg = *(*int32)(unsafe.Add(a, _consts[5]))
	if fg == n6 {
		goto M
	}
	if uint32(c) < uint32(fg) {
		goto b1
	}
	n7 = *(*int32)(unsafe.Add(a, _consts[6]))
	fh = int32(uint32(c) >> 5)
	fi = n7 + fh&134217472 + fh&224
	rN = *(*int64)(unsafe.Add(a, uint32(fi)))
	rO = *(*int64)(unsafe.Add(a, uint32(fi)+16))
	if rN&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(rO^-1) == 0 {
		goto M
	}
b1:
	n8 = *(*int32)(unsafe.Add(a, _consts[7]))
	n9 = 1
	*(*uint8)(unsafe.Add(a, uint32(n8+int32(uint32(c)>>9)))) = uint8(n9)
M:
	fj = b + 2032
	oa = 2
	fk = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(fk<<1)+uint32(_consts[15]))))
	bq = fk * 12
	aV = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[16])))
	ob = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[17])))
	if uint32(ob) <= uint32(aV) {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[16]))) = aV + fl
	oc = *(*int32)(unsafe.Add(a, _consts[18]))
	od = 7
	*(*uint8)(unsafe.Add(a, uint32(oc+int32(uint32(aV)>>4)))) = uint8(od)
	aW = aV
b3:
	*(*int64)(unsafe.Add(a, uint32(fj)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(fj))) = base.F64_convert_i32_u(aW)
	of = 0
	og = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = og + aW
	*(*uint16)(unsafe.Add(a, uint32(aX)+2)) = uint16(oa)
	*(*uint16)(unsafe.Add(a, uint32(aX))) = uint16(of)
	*(*int64)(unsafe.Add(a, uint32(aX)+4)) = 65536
	fm = aW + 16
	fn = 2147483647
	if uint32(fm) < uint32(fn) {
		goto b4
	}
	fo = fn
b5:
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = fo
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bs
	rP = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = rP
	sL = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	*(*uint8)(unsafe.Add(a, uint32(d)+288)) = uint8(bs)
	*(*float64)(unsafe.Add(a, uint32(d)+280)) = sL
	if uint32(base.I32_wrap_i64(bs)) < 3 {
		goto r
	}
	oh = 0
	fp = *(*int32)(unsafe.Add(a, _consts[5]))
	if fp == oh {
		goto r
	}
	if uint32(c) < uint32(fp) {
		goto b6
	}
	oi = *(*int32)(unsafe.Add(a, _consts[6]))
	fq = int32(uint32(c) >> 5)
	fr = oi + fq&134217472 + fq&224
	rQ = *(*int64)(unsafe.Add(a, uint32(fr)))
	rR = *(*int64)(unsafe.Add(a, uint32(fr)+16))
	if rQ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(rR^-1) == 0 {
		goto r
	}
b6:
	oj = *(*int32)(unsafe.Add(a, _consts[7]))
	ok = 1
	*(*uint8)(unsafe.Add(a, uint32(oj+int32(uint32(c)>>9)))) = uint8(ok)
r:
	rS = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = rS
	rT = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = rU
	rV = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = rV
	Fn2612(m, b+2032, b+448, 70712, 1318184)
	a = m.M
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	rW = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = rW
	rX = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = rX
	om = *(*int32)(unsafe.Add(a, uint32(b)+2264))
	if om == 0 {
		goto b7
	}
	rY = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = rY
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r1
	Fn1531(m, b+2032, b+432, 106808, b+416, 1318256, 1)
	a = m.M
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = r2
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = r3
	r4 = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = r4
	r5 = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = r5
	oo = 18
	fs = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(fs<<1)+uint32(_consts[15]))))
	br = fs * 12
	aY = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[16])))
	op = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[17])))
	if uint32(op) <= uint32(aY) {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[16]))) = aY + ft
	oq = *(*int32)(unsafe.Add(a, _consts[18]))
	or = 72
	*(*uint8)(unsafe.Add(a, uint32(oq+int32(uint32(aY)>>4)))) = uint8(or)
	h = aY
b9:
	fu = 0
	ot = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = ot + h
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = fu
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = oo
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fu
	ou = Fn2579(m, f+887, 0)
	a = m.M
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(ou)
	gs = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gs
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r6
	Fn2578(m, h, 0, b+400)
	a = m.M
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	ox = Fn2579(m, f+888, c)
	a = m.M
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(ox)
	gt = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gt
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r7
	Fn2578(m, h, 1, b+384)
	a = m.M
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	oA = Fn2579(m, f+890, c)
	a = m.M
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(oA)
	gu = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gu
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = r8
	Fn2578(m, h, 2, b+368)
	a = m.M
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	oD = Fn2579(m, f+891, c)
	a = m.M
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(oD)
	gv = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gv
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = r9
	Fn2578(m, h, 3, b+352)
	a = m.M
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	sa = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = sb
	Fn2612(m, b+2032, b+336, 70416, 1318760)
	a = m.M
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gw
	Fn2578(m, h, 4, b+320)
	a = m.M
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	sc = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = sc
	sd = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = sd
	Fn2612(m, b+2032, b+304, 70288, 1318832)
	a = m.M
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gy
	Fn2578(m, h, 5, b+288)
	a = m.M
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	se = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = se
	sf = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = sf
	Fn2612(m, b+2112, b+272, 70392, 1318904)
	a = m.M
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	sg = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = sh
	Fn2578(m, h, 6, b+256)
	a = m.M
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	si = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = si
	sj = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = sj
	Fn2612(m, b+2096, b+240, 70224, 1318976)
	a = m.M
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	sk = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = sk
	sl = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = sl
	Fn2578(m, h, 7, b+224)
	a = m.M
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	sm = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = sm
	sn = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = sn
	Fn2612(m, b+2080, b+208, 69504, 1319048)
	a = m.M
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	so = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = so
	sp = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = sp
	Fn2578(m, h, 8, b+192)
	a = m.M
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
	sq = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = sr
	Fn2612(m, b+2064, b+176, 70328, 1319120)
	a = m.M
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	ss = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ss
	st = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = st
	Fn2578(m, h, 9, b+160)
	a = m.M
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	oS = Fn2579(m, f+892, c)
	a = m.M
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(oS)
	gA = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gA
	su = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = su
	Fn2578(m, h, 10, b+144)
	a = m.M
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	oV = Fn2579(m, f+893, c)
	a = m.M
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(oV)
	gB = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gB
	sv = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = sv
	Fn2578(m, h, 11, b+128)
	a = m.M
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	oY = Fn2579(m, f+894, 0)
	a = m.M
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(oY)
	gC = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gC
	sw = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = sw
	Fn2578(m, h, 12, b+112)
	a = m.M
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	o1 = Fn2579(m, f+896, 0)
	a = m.M
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(o1)
	gD = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gD
	sx = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = sx
	Fn2578(m, h, 13, b+96)
	a = m.M
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	o4 = Fn2579(m, f+897, 0)
	a = m.M
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(o4)
	gE = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gE
	sy = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = sy
	Fn2578(m, h, 14, b+80)
	a = m.M
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
	o7 = Fn2579(m, f+898, c)
	a = m.M
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(o7)
	gF = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gF
	sz = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = sz
	Fn2578(m, h, 15, b+64)
	a = m.M
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	pa = Fn2579(m, f+899, c)
	a = m.M
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(pa)
	gG = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gG
	sA = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = sA
	Fn2578(m, h, 16, b+48)
	a = m.M
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
	pd = Fn2579(m, f+900, c)
	a = m.M
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(pd)
	gH = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gH
	sB = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = sB
	Fn2578(m, h, 17, b+32)
	a = m.M
	pf = m.ExcPending
	if pf != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_u(h)
	pg = *(*int32)(unsafe.Add(a, uint32(b)+2264))
	if pg == 0 {
		goto ca
	}
	sC = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = sC
	sD = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b))) = sE
	sF = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = sF
	Fn1531(m, b+2032, b+16, 106824, b, 1319768, 1)
	a = m.M
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	gI = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gI
	*(*int64)(unsafe.Add(a, uint32(l0))) = gI
	m.G0 = b + 2272
	return
p:
	gb = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gb
	gc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gc
	rh = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ri
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gb
	Fn1148(m, b+2032, b+624, b+608)
	a = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	goto K
bU:
	if ga == 0 {
		goto p
	}
	rf = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = rg
	nC = Fn2487(m, b+784)
	a = m.M
	if nC != 0 {
		goto G
	}
	goto p
bV:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 2
	nJ = *(*int32)(unsafe.Add(a, _consts[0]))
	sK = *(*float64)(unsafe.Add(a, uint32(bo)))
	nK = *(*int32)(unsafe.Add(a, uint32(nJ+base.I32_trunc_sat_f64_u(sK))))
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(nK)+uint32(_consts[39]))))
	*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_convert_i32_u(int32(uint32(nL)>>4) & 1)
	goto H
bW:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	goto H
bY:
	nI = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	y = *(*int64)(unsafe.Add(a, uint32(fa+nI)))
	if y == 0 {
		ge = 0
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = ge
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = ge
		goto b
	}
	if !(18444492273895866367 < uint64(y)) {
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = y
		goto b
	}
	if y&4398046511104 != 0 {
		Fn2482(m, i+32, y)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto b
I:
	rn = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ro
	Fn2612(m, b+2128, b+736, 328, 1317392)
	a = m.M
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	rp = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = rq
	fb = b + 1680
	*(*int64)(unsafe.Add(a, uint32(fb)+8)) = 2
	fc = *(*int32)(unsafe.Add(a, uint32(b+720)+8))
	*(*float64)(unsafe.Add(a, uint32(fb))) = base.F64_convert_i32_u(base.B2i32(5 < fc) & base.B2i32(fc&-129 != 67))
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if 1 < uint64(gi+-1) {
		goto cb
	}
	g9 = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	ha = float64(0)
	if base.F64_gt(g9, ha)|base.F64_lt(g9, ha) == 1 {
		goto N
	}
	goto q
bZ:
	if gh == 0 {
		goto J
	}
	rl = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = rm
	nM = Fn2487(m, b+752)
	a = m.M
	if nM == 0 {
		goto J
	}
	goto I
N:
	rt = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = rw
	Fn1148(m, b+2032, b+688, b+672)
	a = m.M
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	rx = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ry
	rz = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = rA
	Fn1148(m, b+2032, b+656, b+640)
	a = m.M
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	goto K
cb:
	if gi == 0 {
		goto q
	}
	rr = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = rr
	rs = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = rs
	nO = Fn2487(m, b+704)
	a = m.M
	if nO == 0 {
		goto q
	}
	goto N
b2:
	oe = Fn2503(m, fl, 7)
	a = m.M
	aW = oe
	goto b3
b4:
	fo = fm
	goto b5
ca:
	Fn2501(m, 42, 67560)
	a = m.M
	pj = m.ExcPending
	if pj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	Fn2501(m, 42, 67560)
	a = m.M
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	os = Fn2503(m, ft, 72)
	a = m.M
	h = os
	goto b9
}
func Fn757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var g, c4, aQ, c5, c6, aR, x, aS, aT, c7, c8, c9, da, db, dc, dd int64
	var aU, de, df, dg, dh, aV, di, dj, dk, dl, dm, dn, do, aW, dp, dq int64
	var dr, ds, dt, du, dv, dw, aX, dx, dy, dz, aY, dA, dB, dC, dD, aZ int64
	var dE, dF, dG, dH, a0, dI, dJ, dK, dL, a1, dM, dN, dO, a2, dP, dQ int64
	var dR, dS, dT, a3, dU, dV, dW, a4, dX, dY, dZ, d0, d1, a5, d2, d3 int64
	var d4, a6, d5, d6, d7, d8, d9, a7, ea, eb, ec, a8, ed, ee, ef, eg int64
	var eh, a9, ei, ej, ek, ba, el, em, en, eo, ep, eq, er, es, et, eu int64
	var ev, aj, bb, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI int64
	var eJ, eK, eL, bc, bd, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW int64
	var eX, eY, eZ, e0, e1, e2, be, bf, e3, e4, e5, e6, e7, e8, e9, fa int64
	var fb, fc, fd, fe, ff, fg, fh, fi, fj, aF, bg, fk, fl, fm, fn, fo int64
	var fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, ak, bh int64
	var fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, bi, y, bj, bk, fO int64
	var fP, fQ, fR, fS, bl, bm, fT, fU, bn, fV, fW, fX, fY, fZ, f0, f1 int64
	var bo, f2, f3, f4, bp, f5, f6, f7, f8, f9, bq, ga, gb, gc, br, gd int64
	var ge, gf, gg, gh, bs, gi, gj, gk, bt, gl, gm, gn, gp, gq, bu, gr int64
	var gs, gt, bv, gu, gv, gw, gx, gy, bw, gz, gA, gB, bx, gC, gD, gE int64
	var gF, gG, by, bz, bA, gH, gI, bB, gJ, gK, gL, gM, gN, gO, gP, bC int64
	var z, bD, bE, gQ, gR, gS, gT, gU, gV, gW, bF, bG, gX, gY, bH, bI int64
	var j, bJ, bK, bL, gZ, bM, bN, h, bO, g0, g1, g2, g3, g4, g5, g6 int64
	var g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm int64
	var hn, ho, hp, hq, hr, hs, bP, bQ, bR, bS, ht, hu, hv, hw, hx, hy int64
	var hz, hA, hB, hC, bT, bU, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM int64
	var hN, hO, hP, hQ, hR, hS, hT int64
	var hU, b, V, B, hV, hW, d, bV, aG, hX, hY, hZ, bW, h0, h1, h2 int32
	var h3, bX, h4, h5, h6, h7, h8, h9, al, c, am, bY, ia, an, bZ, ib int32
	var ao, b0, ic, W, C, id, k, b1, b2, ie, ap, X, D, ig, l, b3 int32
	var b4, ih, aq, Y, E, ii, n, b5, b6, ij, ar, Z, F, ik, o, b7 int32
	var b8, il, as, aa, G, im, p, b9, ca, in, at, io, cb, ip, cc, cd int32
	var ce, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, cf, cg, iC int32
	var iD, iE, iF, ch, iG, ci, cj, aH, au, iH, iI, iJ, iK, av, iL, iM int32
	var aw, ck, cl, cm, A, iN, cn, iO, iP, iQ, iR, iS, H, iT, iU, e int32
	var co, aI, iV, iW, iX, cp, iY, ab, I, iZ, q, cq, cr, i0, ax, i1 int32
	var ac, J, i2, r, cs, ct, i3, ay, ad, K, i4, s, cu, cv, i5, az int32
	var ae, L, i6, t, cw, cx, i7, aA, af, N, i8, u, cy, cz, i9, aB int32
	var ag, O, ja, v, cA, cB, jb, aC, ah, P, jc, w, cC, cD, jd, aD int32
	var cE, Q, je, jf, f, cF, aJ, jg, jh, ji, cG, jj, jk, jl, jm, jn int32
	var jo, R, jp, aE, cH, jq, jr, js, jt, ju, jv, cI, cJ, cK, jw, jx int32
	var jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL int32
	var jM, jN, cL, cM, cN, cO, i, jO, cP, cQ, cR, cS, ai, aK, cT, aL float64
	var cU, aM, cV, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1 float64
	var j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, S, T, cW, aN float64
	var cX, ke, kf, kg, cY, aO, cZ, kh, ki, kj, kk, c0, c1, kl, km, kn float64
	var ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD float64
	var kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT float64
	var U, c2, aP, c3, kU float64
	g = 0
	hU = m.G0
	b = hU - 2592
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = g
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = c4
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = g
	V = base.I32_wrap_i64(aQ)
	if V != 33 {
		goto I
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = c6
	B = b + 2400
	hV = 0
	hW = m.G0
	d = hW - 48
	m.G0 = d
	bV = *(*int32)(unsafe.Add(a, _consts[0]))
	jM = *(*float64)(unsafe.Add(a, uint32(b+1920)))
	aG = bV + base.I32_trunc_sat_f64_u(jM)
	hX = *(*int32)(unsafe.Add(a, uint32(aG)))
	if hX == hV {
		goto J
	}
	hY = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if hY != 0 {
		goto K
	}
J:
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aR
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aR
e:
	aT = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aT
	c7 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = c7
	bW = base.I32_wrap_i64(aT)
	if bW == 33 {
		goto L
	}
	if bW != 6 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(B))) = 4665034322607079424
C:
	m.G0 = d + 48
	da = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = db
	h0 = Fn2593(m, b+1904, 7560, 8)
	a = m.M
	cM = base.F64_convert_i32_s(h0)
N:
	if base.F64_eq(cM, float64(0)) != 0 {
		goto O
	}
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dd
	Fn756(m, b+2512, b+176)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	if 1 < uint64(aU+-1) {
		goto P
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	cO = float64(0)
	if base.F64_gt(cN, cO)|base.F64_lt(cN, cO) == 1 {
		goto D
	}
b:
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ha
	Fn755(m, b+2576, l1, b+144, b+128, b+112, b+96)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(l3))) = hc
	jx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if jx == 0 {
		goto Q
	}
	hd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hg
	Fn1531(m, b+2576, b+80, 87872, b+64, 1122416, 1)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	hh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hk
	Fn1531(m, b+2576, b+48, 68448, b+32, 1122488, 1)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b))) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ho
	Fn1531(m, b+2576, b+16, 88040, b, 1122560, 1)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	hp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hq
d:
	m.G0 = b + 2592
	return
I:
	if V == 6 {
		goto R
	}
	cL = float64(0)
S:
	cM = cL
	goto N
K:
	hZ = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	x = *(*int64)(unsafe.Add(a, uint32(bV+hZ)))
	if x == 0 {
		aS = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = aS
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = aS
		goto e
	}
	if !(18444492273895866367 < uint64(x)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = x
		goto e
	}
	if x&4398046511104 != 0 {
		Fn2482(m, d+32, x)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto e
M:
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(B))) = 4665051914793123840
	goto C
L:
	c8 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = c9
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 195
	jN = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(jN))
	goto C
R:
	cL = float64(1)
	goto S
T:
	Fn2501(m, 42, 67560)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bT
	bU = 4629418941960159232
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bU
	hD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = hI
	Fn755(m, l2, l1, b+1856, b+1840, b+1824, b+1808)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	hJ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = hJ
	kU = *(*float64)(unsafe.Add(a, uint32(c)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = kU
	jI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if jI == 0 {
		goto T
	}
	hK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = hN
	Fn1531(m, b+2480, b+1792, 87872, b+1776, 1121480, 1)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = hR
	Fn1531(m, b+2464, b+1760, 88040, b+1744, 1121552, 1)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	hS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hT
	goto d
m:
	hr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = hs
	Fn2612(m, b+2512, b+1696, 69488, 1121624)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	bP = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bP
	bQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bQ
	ht = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = hw
	Fn755(m, b+2544, l1, b+1680, b+1664, b+1648, b+1632)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	jE = *(*int32)(unsafe.Add(a, uint32(b)+2552))
	if jE == 0 {
		goto U
	}
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = hA
	Fn1531(m, b+2560, b+1616, 88040, b+1600, 1119464, 1)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hC
	goto d
O:
	i = base.F64_convert_i32_u(l1)
	if V&-129 != 67 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = i
	dg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = dh
	h3 = *(*int32)(unsafe.Add(a, _consts[0]))
	bX = h3 + l1
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(bX)+432)))
	jO = *(*float64)(unsafe.Add(a, uint32(bX)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = jO
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aV
	di = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = di
	Fn2612(m, b+2448, b+304, 69792, 1121408)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dm = *(*int64)(unsafe.Add(a, uint32(l4)))
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dl
	do = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = do
	Fn546(m, b+2384, b+288, b+272, b+256)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if 1 < uint64(aW+-1) {
		goto W
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	cQ = float64(0)
	if base.F64_gt(cP, cQ)|base.F64_lt(cP, cQ) != 1 {
		goto n
	}
	ai = float64(26)
f:
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = ai
	aX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = aX
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = dx
	goto b
a:
	return
D:
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = 4607182418800017408
	goto b
P:
	if aU == 0 {
		goto b
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = df
	h2 = Fn2487(m, b+160)
	a = m.M
	if h2 == 0 {
		goto b
	}
	goto D
V:
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 37
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = dz
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	c = al + l1
	aK = *(*float64)(unsafe.Add(a, uint32(c)+216))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = base.I64_extend_i32_u(am)
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = aK
	cT = *(*float64)(unsafe.Add(a, uint32(l2)))
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aY != 1 {
		goto X
	}
	if am != 1 {
		goto g
	}
	if base.F64_eq(cT, aK) != 0 {
		goto l
	}
g:
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 37
	aL = *(*float64)(unsafe.Add(a, uint32(c)+136))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = base.I64_extend_i32_u(an)
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = aL
	cU = *(*float64)(unsafe.Add(a, uint32(l2)))
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aZ != 1 {
		goto Y
	}
	if an != 1 {
		goto h
	}
	if base.F64_eq(cU, aL) != 0 {
		goto m
	}
h:
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 37
	aM = *(*float64)(unsafe.Add(a, uint32(c)+168))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = base.I64_extend_i32_u(ao)
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = aM
	cV = *(*float64)(unsafe.Add(a, uint32(l2)))
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a0 != 1 {
		goto Z
	}
	if ao != 1 {
		goto i
	}
	if base.F64_eq(cV, aM) != 0 {
		goto o
	}
i:
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 37
	jP = *(*float64)(unsafe.Add(a, uint32(c)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = jP
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = a1
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = a1
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dO
	W = b + 1536
	C = b + 1520
	id = m.G0
	k = id - 32
	m.G0 = k
	a2 = *(*int64)(unsafe.Add(a, uint32(W)+8))
	if a2 != 1 {
		goto aa
	}
	dP = *(*int64)(unsafe.Add(a, uint32(C)+8))
	jQ = *(*float64)(unsafe.Add(a, uint32(W)))
	jR = *(*float64)(unsafe.Add(a, uint32(C)))
	ap = base.B2i32(dP == 1) & base.F64_eq(jQ, jR)
p:
	m.G0 = k + 32
	if ap != 0 {
		goto ab
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 37
	jU = *(*float64)(unsafe.Add(a, uint32(c)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = jU
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = a3
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = a3
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dW
	X = b + 1360
	D = b + 1344
	ig = m.G0
	l = ig - 32
	m.G0 = l
	a4 = *(*int64)(unsafe.Add(a, uint32(X)+8))
	if a4 != 1 {
		goto ac
	}
	dX = *(*int64)(unsafe.Add(a, uint32(D)+8))
	jV = *(*float64)(unsafe.Add(a, uint32(X)))
	jW = *(*float64)(unsafe.Add(a, uint32(D)))
	aq = base.B2i32(dX == 1) & base.F64_eq(jV, jW)
q:
	m.G0 = l + 32
	if aq != 0 {
		goto ad
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 37
	jZ = *(*float64)(unsafe.Add(a, uint32(c)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = jZ
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = a5
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = a5
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = d4
	Y = b + 1200
	E = b + 1184
	ii = m.G0
	n = ii - 32
	m.G0 = n
	a6 = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if a6 != 1 {
		goto ae
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(E)+8))
	j0 = *(*float64)(unsafe.Add(a, uint32(Y)))
	j1 = *(*float64)(unsafe.Add(a, uint32(E)))
	ar = base.B2i32(d5 == 1) & base.F64_eq(j0, j1)
r:
	m.G0 = n + 32
	if ar != 0 {
		goto af
	}
	j4 = *(*float64)(unsafe.Add(a, uint32(c)+1768))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = j4
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1776)))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = a7
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a7
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ec
	Z = b + 1040
	F = b + 1024
	ik = m.G0
	o = ik - 32
	m.G0 = o
	a8 = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	if a8 != 1 {
		goto ag
	}
	ed = *(*int64)(unsafe.Add(a, uint32(F)+8))
	j5 = *(*float64)(unsafe.Add(a, uint32(Z)))
	j6 = *(*float64)(unsafe.Add(a, uint32(F)))
	as = base.B2i32(ed == 1) & base.F64_eq(j5, j6)
s:
	m.G0 = o + 32
	if as != 0 {
		goto ah
	}
	j9 = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = j9
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = a9
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = a9
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ek
	aa = b + 1008
	G = b + 992
	im = m.G0
	p = im - 32
	m.G0 = p
	ba = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	if ba != 1 {
		goto ai
	}
	el = *(*int64)(unsafe.Add(a, uint32(G)+8))
	ka = *(*float64)(unsafe.Add(a, uint32(aa)))
	kb = *(*float64)(unsafe.Add(a, uint32(G)))
	at = base.B2i32(el == 1) & base.F64_eq(ka, kb)
t:
	m.G0 = p + 32
	if at == 0 {
		goto aj
	}
ah:
	eq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if eq == 1 {
		cb = l6
		goto ak
	}
	er = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = es
	Fn1001(m, b+2576, b+976)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	cb = b + 2576
ak:
	S = *(*float64)(unsafe.Add(a, uint32(cb)))
	if base.F64_lt(base.F64_abs(S), float64(9.223372036854776e+18)) == 0 {
		goto al
	}
	cg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(S))
am:
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aF
	*(*float64)(unsafe.Add(a, uint32(l2))) = base.F64_convert_i32_s(cg | 32)
	bg = 4629137466983448576
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bg
	fk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fp
	Fn755(m, b+2576, l1, b+960, b+944, b+928, b+912)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(l2))) = fr
	fs = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = fs
	kh = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = kh
	iD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if iD == 0 {
		goto an
	}
	ft = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fw
	Fn1531(m, b+2480, b+896, 87872, b+880, 1122128, 1)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fA
	Fn1531(m, b+2464, b+864, 88040, b+848, 1122200, 1)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = fC
	ch = b + 2432
	iG = 4
	ci = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(ci<<1)+uint32(_consts[15]))))
	aH = ci * 12
	au = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[16])))
	iH = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[17])))
	if uint32(iH) <= uint32(au) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[16]))) = au + cj
	iI = *(*int32)(unsafe.Add(a, _consts[18]))
	iJ = 7
	*(*uint8)(unsafe.Add(a, uint32(iI+int32(uint32(au)>>4)))) = uint8(iJ)
	av = au
ap:
	*(*int64)(unsafe.Add(a, uint32(ch)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ch))) = base.F64_convert_i32_u(av)
	iL = 0
	iM = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = iM + av
	*(*uint16)(unsafe.Add(a, uint32(aw)+2)) = uint16(iG)
	*(*uint16)(unsafe.Add(a, uint32(aw))) = uint16(iL)
	*(*int64)(unsafe.Add(a, uint32(aw)+4)) = 65536
	ck = av + 16
	cl = 2147483647
	if uint32(ck) < uint32(cl) {
		goto aq
	}
	cm = cl
ar:
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = cm
	ki = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	A = al + base.I32_trunc_sat_f64_u(ki)
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 117901063
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = ak
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = ak
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = ak
	*(*int64)(unsafe.Add(a, uint32(A)+48)) = ak
	iN = 4
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(iN)
	cn = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[41])))
	if cn != 0 {
		goto as
	}
	iO = Fn2581(m, 88328)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(iO)
	bh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bh
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fF
	Fn1456(m, b+2576, b+832, 1058336, b+816)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
at:
	iR = *(*int32)(unsafe.Add(a, uint32(b)+2456))
	if iR == 0 {
		goto au
	}
	fG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fJ
	Fn1531(m, b+2576, b+800, 87856, b+784, 1122272, 1)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fL
	goto d
n:
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ds
	cR = float64(27)
	h7 = Fn2593(m, b+224, 88256, 4)
	a = m.M
	if h7 != 0 {
		ai = cR
		goto f
	}
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = du
	h8 = Fn2593(m, b+208, 88264, 4)
	a = m.M
	if h8 != 0 {
		ai = cR
		goto f
	}
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dw
	h9 = Fn2593(m, b+192, 88272, 4)
	a = m.M
	if h9 != 0 {
		goto av
	}
	cS = float64(5)
aw:
	ai = cS
	goto f
W:
	if aW == 0 {
		goto n
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dq
	h6 = Fn2487(m, b+240)
	a = m.M
	if h6 == 0 {
		goto n
	}
	ai = float64(26)
	goto f
av:
	cS = float64(27)
	goto aw
X:
	bY = base.I32_wrap_i64(aY)
	if bY&-129 != 67 {
		goto ax
	}
	if am&127 == 67 {
		goto ay
	}
ax:
	if bY != am {
		goto g
	}
	if base.I32_trunc_sat_f64_u(cT) != base.I32_trunc_sat_f64_u(aK) {
		goto g
	}
	goto l
ay:
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dD
	ia = Fn2594(m, b+1888, b+1872)
	a = m.M
	if ia != 0 {
		goto l
	}
	goto g
Y:
	bZ = base.I32_wrap_i64(aZ)
	if bZ&-129 != 67 {
		goto az
	}
	if an&127 == 67 {
		goto aA
	}
az:
	if bZ != an {
		goto h
	}
	if base.I32_trunc_sat_f64_u(cU) != base.I32_trunc_sat_f64_u(aL) {
		goto h
	}
	goto m
aA:
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dH
	ib = Fn2594(m, b+1728, b+1712)
	a = m.M
	if ib != 0 {
		goto m
	}
	goto h
o:
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = 4620693217682128896
	bO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bO
	g0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if g0 == bO {
		cI = l6
		goto aB
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = g2
	Fn1001(m, b+2576, b+1552)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	cI = b + 2576
aB:
	U = *(*float64)(unsafe.Add(a, uint32(cI)))
	if base.F64_lt(base.F64_abs(U), float64(9.223372036854776e+18)) == 0 {
		goto aC
	}
	cK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(U))
aD:
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l6))) = base.F64_convert_i32_s(cK | 24)
	goto b
Z:
	b0 = base.I32_wrap_i64(a0)
	if b0&-129 != 67 {
		goto aE
	}
	if ao&127 == 67 {
		goto aF
	}
aE:
	if b0 != ao {
		goto i
	}
	if base.I32_trunc_sat_f64_u(cV) != base.I32_trunc_sat_f64_u(aM) {
		goto i
	}
	goto o
aF:
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dL
	ic = Fn2594(m, b+1584, b+1568)
	a = m.M
	if ic != 0 {
		goto o
	}
	goto i
E:
	jo = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	R = Fn2481(m, jo, 72)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	aE = al + R
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = R + 16
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(aE))) = cH
	bF = 4638777984935788544
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bF
	bG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bF
	Fn2574(m, R, cH, b+480)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gY
	Fn2575(m, R, 1, b+464)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	bH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bH
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bH
	Fn2574(m, R, 2, b+448)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = 3
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = j
	bJ = 4638777984935788544
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bJ
	bK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bK
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(R)
	bL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bL
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gZ
	Fn776(m, b+2576, b+432, b+416, b+400, b+384)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bN
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = h
	Fn984(m, l4, b+368, b+352, b+336, b+320)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	goto b
c:
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = gW
	goto E
F:
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = 4642648265865560064
	goto c
au:
	Fn2501(m, 42, 67560)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn2501(m, 42, 67560)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	Fn2501(m, 42, 67560)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	Fn2501(m, 42, 67560)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	Fn2501(m, 42, 67560)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	if V != 33 {
		goto aJ
	}
	fM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fN
	H = b + 2192
	iT = 0
	iU = m.G0
	e = iU - 48
	m.G0 = e
	co = *(*int32)(unsafe.Add(a, _consts[0]))
	kj = *(*float64)(unsafe.Add(a, uint32(b+768)))
	aI = co + base.I32_trunc_sat_f64_u(kj)
	iV = *(*int32)(unsafe.Add(a, uint32(aI)))
	if iV == iT {
		goto aK
	}
	iW = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if iW != 0 {
		goto aL
	}
aK:
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bi
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bi
j:
	bk = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bk
	fO = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = fO
	cp = base.I32_wrap_i64(bk)
	if cp == 33 {
		goto aM
	}
	if cp != 6 {
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(H))) = 4665034322607079424
G:
	m.G0 = e + 48
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fS
	iY = Fn2593(m, b+752, 7576, 6)
	a = m.M
	c1 = base.F64_convert_i32_s(iY)
aO:
	if base.F64_eq(c1, float64(0)) != 0 {
		goto u
	}
	bl = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bl
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bl
	fT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fU
	ab = b + 736
	I = b + 720
	iZ = m.G0
	q = iZ - 32
	m.G0 = q
	bn = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	if bn != 1 {
		goto aP
	}
	fV = *(*int64)(unsafe.Add(a, uint32(I)+8))
	kl = *(*float64)(unsafe.Add(a, uint32(ab)))
	km = *(*float64)(unsafe.Add(a, uint32(I)))
	ax = base.B2i32(fV == 1) & base.F64_eq(kl, km)
v:
	m.G0 = q + 32
	if ax != 0 {
		goto u
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f1
	Fn2612(m, b+2496, b+704, 68240, 1122344)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 37
	kp = *(*float64)(unsafe.Add(a, uint32(c)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = kp
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bo
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bo
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f4
	ac = b + 688
	J = b + 672
	i2 = m.G0
	r = i2 - 32
	m.G0 = r
	bp = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	if bp != 1 {
		goto aQ
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(J)+8))
	kq = *(*float64)(unsafe.Add(a, uint32(ac)))
	kr = *(*float64)(unsafe.Add(a, uint32(J)))
	ay = base.B2i32(f5 == 1) & base.F64_eq(kq, kr)
w:
	m.G0 = r + 32
	if ay != 0 {
		goto aR
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 37
	ku = *(*float64)(unsafe.Add(a, uint32(c)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = ku
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(c)+288)))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bq
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bq
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gc
	ad = b + 656
	K = b + 640
	i4 = m.G0
	s = i4 - 32
	m.G0 = s
	br = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	if br != 1 {
		goto aS
	}
	gd = *(*int64)(unsafe.Add(a, uint32(K)+8))
	kv = *(*float64)(unsafe.Add(a, uint32(ad)))
	kw = *(*float64)(unsafe.Add(a, uint32(K)))
	az = base.B2i32(gd == 1) & base.F64_eq(kv, kw)
x:
	m.G0 = s + 32
	if az != 0 {
		goto aT
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 37
	kz = *(*float64)(unsafe.Add(a, uint32(c)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = kz
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(c)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bs
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bs
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gk
	ae = b + 624
	L = b + 608
	i6 = m.G0
	t = i6 - 32
	m.G0 = t
	bt = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	if bt != 1 {
		goto aU
	}
	gl = *(*int64)(unsafe.Add(a, uint32(L)+8))
	kA = *(*float64)(unsafe.Add(a, uint32(ae)))
	kB = *(*float64)(unsafe.Add(a, uint32(L)))
	aA = base.B2i32(gl == 1) & base.F64_eq(kA, kB)
y:
	m.G0 = t + 32
	if aA != 0 {
		goto aV
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 37
	kE = *(*float64)(unsafe.Add(a, uint32(c)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = kE
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(c)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bu
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bu
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gt
	af = b + 592
	N = b + 576
	i8 = m.G0
	u = i8 - 32
	m.G0 = u
	bv = *(*int64)(unsafe.Add(a, uint32(af)+8))
	if bv != 1 {
		goto aW
	}
	gu = *(*int64)(unsafe.Add(a, uint32(N)+8))
	kF = *(*float64)(unsafe.Add(a, uint32(af)))
	kG = *(*float64)(unsafe.Add(a, uint32(N)))
	aB = base.B2i32(gu == 1) & base.F64_eq(kF, kG)
z:
	m.G0 = u + 32
	if aB != 0 {
		goto aX
	}
	kJ = *(*float64)(unsafe.Add(a, uint32(c)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = kJ
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(c)+352)))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bw
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bw
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gB
	ag = b + 560
	O = b + 544
	ja = m.G0
	v = ja - 32
	m.G0 = v
	bx = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	if bx != 1 {
		goto aY
	}
	gC = *(*int64)(unsafe.Add(a, uint32(O)+8))
	kK = *(*float64)(unsafe.Add(a, uint32(ag)))
	kL = *(*float64)(unsafe.Add(a, uint32(O)))
	aC = base.B2i32(gC == 1) & base.F64_eq(kK, kL)
A:
	m.G0 = v + 32
	if aC == 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = 4625196817309499392
	goto b
al:
	if 9218868437227405311 < base.I64_reinterpret_f64(S)&9223372036854775807 {
		cf = 0
		goto aZ
	}
	cY = float64(4.294967296e+09)
	aO = base.F64_copysign(base.F64_sub(S, base.F64_mul(base.F64_trunc(base.F64_mul(S, float64(2.3283064365386963e-10))), cY)), S)
	if base.F64_lt(aO, float64(0)) != 0 {
		goto a0
	}
	cZ = aO
a1:
	cf = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cZ))
aZ:
	cg = cf
	goto am
af:
	be = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = be
	bf = 4626041242239631360
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bf
	e3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = e8
	Fn755(m, l2, l1, b+1168, b+1152, b+1136, b+1120)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	e9 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = e9
	kg = *(*float64)(unsafe.Add(a, uint32(c)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = kg
	iz = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if iz == 0 {
		goto aG
	}
	fa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fd
	Fn1531(m, b+2480, b+1104, 87872, b+1088, 1121984, 1)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fh
	Fn1531(m, b+2464, b+1072, 88040, b+1056, 1122056, 1)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fj
	goto d
ad:
	bc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bc
	bd = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bd
	eM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eR
	Fn755(m, l2, l1, b+1328, b+1312, b+1296, b+1280)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	eS = int64(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = eS
	kf = *(*float64)(unsafe.Add(a, uint32(c)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = kf
	iv = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if iv == 0 {
		goto aH
	}
	eT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eW
	Fn1531(m, b+2480, b+1264, 87872, b+1248, 1121840, 1)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = e0
	Fn1531(m, b+2464, b+1232, 88040, b+1216, 1121912, 1)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e2
	goto d
ab:
	et = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if et == 1 {
		cc = l6
		goto a2
	}
	eu = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ev
	Fn1001(m, b+2576, b+1504)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	cc = b + 2576
a2:
	T = *(*float64)(unsafe.Add(a, uint32(cc)))
	if base.F64_lt(base.F64_abs(T), float64(9.223372036854776e+18)) == 0 {
		goto a3
	}
	ce = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(T))
a4:
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_s(ce | 2)
	bb = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aj
	ew = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aj
	Fn755(m, l2, l1, b+1488, b+1472, b+1456, b+1440)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = i
	eB = int64(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = eB
	ke = *(*float64)(unsafe.Add(a, uint32(c)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = ke
	ir = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ir == 0 {
		goto aI
	}
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = eF
	Fn1531(m, b+2432, b+1424, 87872, b+1408, 1121696, 1)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = eJ
	Fn1531(m, b+2576, b+1392, 88040, b+1376, 1121768, 1)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eL
	goto d
aa:
	b1 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	b2 = base.I32_wrap_i64(a2)
	if b2&-129 != 67 {
		goto a5
	}
	if b1&-129 == 67 {
		dQ = *(*int64)(unsafe.Add(a, uint32(W)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = dQ
		dR = *(*int64)(unsafe.Add(a, uint32(W)))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = dR
		dS = *(*int64)(unsafe.Add(a, uint32(C)))
		*(*int64)(unsafe.Add(a, uint32(k))) = dS
		dT = *(*int64)(unsafe.Add(a, uint32(C)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = dT
		ie = Fn2594(m, k+16, k)
		a = m.M
		ap = ie
		goto p
	}
a5:
	if b2 != b1 {
		ap = 0
		goto p
	}
	jS = *(*float64)(unsafe.Add(a, uint32(W)))
	jT = *(*float64)(unsafe.Add(a, uint32(C)))
	ap = base.B2i32(base.I32_trunc_sat_f64_u(jS) == base.I32_trunc_sat_f64_u(jT))
	goto p
ac:
	b3 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	b4 = base.I32_wrap_i64(a4)
	if b4&-129 != 67 {
		goto a6
	}
	if b3&-129 == 67 {
		dY = *(*int64)(unsafe.Add(a, uint32(X)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+24)) = dY
		dZ = *(*int64)(unsafe.Add(a, uint32(X)))
		*(*int64)(unsafe.Add(a, uint32(l)+16)) = dZ
		d0 = *(*int64)(unsafe.Add(a, uint32(D)))
		*(*int64)(unsafe.Add(a, uint32(l))) = d0
		d1 = *(*int64)(unsafe.Add(a, uint32(D)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = d1
		ih = Fn2594(m, l+16, l)
		a = m.M
		aq = ih
		goto q
	}
a6:
	if b4 != b3 {
		aq = 0
		goto q
	}
	jX = *(*float64)(unsafe.Add(a, uint32(X)))
	jY = *(*float64)(unsafe.Add(a, uint32(D)))
	aq = base.B2i32(base.I32_trunc_sat_f64_u(jX) == base.I32_trunc_sat_f64_u(jY))
	goto q
ae:
	b5 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	b6 = base.I32_wrap_i64(a6)
	if b6&-129 != 67 {
		goto a7
	}
	if b5&-129 == 67 {
		d6 = *(*int64)(unsafe.Add(a, uint32(Y)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+24)) = d6
		d7 = *(*int64)(unsafe.Add(a, uint32(Y)))
		*(*int64)(unsafe.Add(a, uint32(n)+16)) = d7
		d8 = *(*int64)(unsafe.Add(a, uint32(E)))
		*(*int64)(unsafe.Add(a, uint32(n))) = d8
		d9 = *(*int64)(unsafe.Add(a, uint32(E)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = d9
		ij = Fn2594(m, n+16, n)
		a = m.M
		ar = ij
		goto r
	}
a7:
	if b6 != b5 {
		ar = 0
		goto r
	}
	j2 = *(*float64)(unsafe.Add(a, uint32(Y)))
	j3 = *(*float64)(unsafe.Add(a, uint32(E)))
	ar = base.B2i32(base.I32_trunc_sat_f64_u(j2) == base.I32_trunc_sat_f64_u(j3))
	goto r
ag:
	b7 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	b8 = base.I32_wrap_i64(a8)
	if b8&-129 != 67 {
		goto a8
	}
	if b7&-129 == 67 {
		ee = *(*int64)(unsafe.Add(a, uint32(Z)+8))
		*(*int64)(unsafe.Add(a, uint32(o)+24)) = ee
		ef = *(*int64)(unsafe.Add(a, uint32(Z)))
		*(*int64)(unsafe.Add(a, uint32(o)+16)) = ef
		eg = *(*int64)(unsafe.Add(a, uint32(F)))
		*(*int64)(unsafe.Add(a, uint32(o))) = eg
		eh = *(*int64)(unsafe.Add(a, uint32(F)+8))
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = eh
		il = Fn2594(m, o+16, o)
		a = m.M
		as = il
		goto s
	}
a8:
	if b8 != b7 {
		as = 0
		goto s
	}
	j7 = *(*float64)(unsafe.Add(a, uint32(Z)))
	j8 = *(*float64)(unsafe.Add(a, uint32(F)))
	as = base.B2i32(base.I32_trunc_sat_f64_u(j7) == base.I32_trunc_sat_f64_u(j8))
	goto s
ai:
	b9 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ca = base.I32_wrap_i64(ba)
	if ca&-129 != 67 {
		goto a9
	}
	if b9&-129 == 67 {
		em = *(*int64)(unsafe.Add(a, uint32(aa)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+24)) = em
		en = *(*int64)(unsafe.Add(a, uint32(aa)))
		*(*int64)(unsafe.Add(a, uint32(p)+16)) = en
		eo = *(*int64)(unsafe.Add(a, uint32(G)))
		*(*int64)(unsafe.Add(a, uint32(p))) = eo
		ep = *(*int64)(unsafe.Add(a, uint32(G)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = ep
		in = Fn2594(m, p+16, p)
		a = m.M
		at = in
		goto t
	}
a9:
	if ca != b9 {
		at = 0
		goto t
	}
	kc = *(*float64)(unsafe.Add(a, uint32(aa)))
	kd = *(*float64)(unsafe.Add(a, uint32(G)))
	at = base.B2i32(base.I32_trunc_sat_f64_u(kc) == base.I32_trunc_sat_f64_u(kd))
	goto t
a3:
	if 9218868437227405311 < base.I64_reinterpret_f64(T)&9223372036854775807 {
		cd = 0
		goto ba
	}
	cW = float64(4.294967296e+09)
	aN = base.F64_copysign(base.F64_sub(T, base.F64_mul(base.F64_trunc(base.F64_mul(T, float64(2.3283064365386963e-10))), cW)), T)
	if base.F64_lt(aN, float64(0)) != 0 {
		goto bb
	}
	cX = aN
bc:
	cd = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cX))
ba:
	ce = cd
	goto a4
bb:
	cX = base.F64_add(aN, cW)
	goto bc
a0:
	cZ = base.F64_add(aO, cY)
	goto a1
ao:
	iK = Fn2503(m, cj, 7)
	a = m.M
	av = iK
	goto ap
aq:
	cm = ck
	goto ar
as:
	*(*uint16)(unsafe.Add(a, uint32(A)+6)) = uint16(cn)
	goto at
aJ:
	if 2 < uint32(V&-5) {
		goto bd
	}
	c0 = float64(0)
be:
	c1 = c0
	goto aO
aL:
	iX = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	y = *(*int64)(unsafe.Add(a, uint32(co+iX)))
	if y == 0 {
		bj = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = bj
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = bj
		goto j
	}
	if !(18444492273895866367 < uint64(y)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = y
		goto j
	}
	if y&4398046511104 != 0 {
		Fn2482(m, e+32, y)
		a = m.M
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto j
aN:
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(H))) = 4665051914793123840
	goto G
aM:
	fP = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = fQ
	Fn1283(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 195
	kk = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(kk))
	goto G
bd:
	c0 = float64(1)
	goto be
u:
	by = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = by
	bz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = 4628855992006737920
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = by
	gH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gI
	ah = b + 528
	P = b + 512
	jc = m.G0
	w = jc - 32
	m.G0 = w
	bB = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	if bB != bz {
		goto bf
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(P)+8))
	kO = *(*float64)(unsafe.Add(a, uint32(ah)))
	kP = *(*float64)(unsafe.Add(a, uint32(P)))
	aD = base.B2i32(gJ == 1) & base.F64_eq(kO, kP)
B:
	m.G0 = w + 32
	if aD == 0 {
		goto bg
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4657935875538157568
	goto E
aP:
	cq = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cr = base.I32_wrap_i64(bn)
	if cr&-129 != 67 {
		goto bh
	}
	if cq&-129 == 67 {
		fW = *(*int64)(unsafe.Add(a, uint32(ab)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+24)) = fW
		fX = *(*int64)(unsafe.Add(a, uint32(ab)))
		*(*int64)(unsafe.Add(a, uint32(q)+16)) = fX
		fY = *(*int64)(unsafe.Add(a, uint32(I)))
		*(*int64)(unsafe.Add(a, uint32(q))) = fY
		fZ = *(*int64)(unsafe.Add(a, uint32(I)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = fZ
		i0 = Fn2594(m, q+16, q)
		a = m.M
		ax = i0
		goto v
	}
bh:
	if cr != cq {
		ax = 0
		goto v
	}
	kn = *(*float64)(unsafe.Add(a, uint32(ab)))
	ko = *(*float64)(unsafe.Add(a, uint32(I)))
	ax = base.B2i32(base.I32_trunc_sat_f64_u(kn) == base.I32_trunc_sat_f64_u(ko))
	goto v
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = 4624070917402656768
	goto b
aV:
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = 4622382067542392832
	goto b
aT:
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = 4621256167635550208
	goto b
aR:
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = 4621819117588971520
	goto b
aQ:
	cs = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ct = base.I32_wrap_i64(bp)
	if ct&-129 != 67 {
		goto bi
	}
	if cs&-129 == 67 {
		f6 = *(*int64)(unsafe.Add(a, uint32(ac)+8))
		*(*int64)(unsafe.Add(a, uint32(r)+24)) = f6
		f7 = *(*int64)(unsafe.Add(a, uint32(ac)))
		*(*int64)(unsafe.Add(a, uint32(r)+16)) = f7
		f8 = *(*int64)(unsafe.Add(a, uint32(J)))
		*(*int64)(unsafe.Add(a, uint32(r))) = f8
		f9 = *(*int64)(unsafe.Add(a, uint32(J)+8))
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = f9
		i3 = Fn2594(m, r+16, r)
		a = m.M
		ay = i3
		goto w
	}
bi:
	if ct != cs {
		ay = 0
		goto w
	}
	ks = *(*float64)(unsafe.Add(a, uint32(ac)))
	kt = *(*float64)(unsafe.Add(a, uint32(J)))
	ay = base.B2i32(base.I32_trunc_sat_f64_u(ks) == base.I32_trunc_sat_f64_u(kt))
	goto w
aS:
	cu = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cv = base.I32_wrap_i64(br)
	if cv&-129 != 67 {
		goto bj
	}
	if cu&-129 == 67 {
		ge = *(*int64)(unsafe.Add(a, uint32(ad)+8))
		*(*int64)(unsafe.Add(a, uint32(s)+24)) = ge
		gf = *(*int64)(unsafe.Add(a, uint32(ad)))
		*(*int64)(unsafe.Add(a, uint32(s)+16)) = gf
		gg = *(*int64)(unsafe.Add(a, uint32(K)))
		*(*int64)(unsafe.Add(a, uint32(s))) = gg
		gh = *(*int64)(unsafe.Add(a, uint32(K)+8))
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = gh
		i5 = Fn2594(m, s+16, s)
		a = m.M
		az = i5
		goto x
	}
bj:
	if cv != cu {
		az = 0
		goto x
	}
	kx = *(*float64)(unsafe.Add(a, uint32(ad)))
	ky = *(*float64)(unsafe.Add(a, uint32(K)))
	az = base.B2i32(base.I32_trunc_sat_f64_u(kx) == base.I32_trunc_sat_f64_u(ky))
	goto x
aU:
	cw = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cx = base.I32_wrap_i64(bt)
	if cx&-129 != 67 {
		goto bk
	}
	if cw&-129 == 67 {
		gm = *(*int64)(unsafe.Add(a, uint32(ae)+8))
		*(*int64)(unsafe.Add(a, uint32(t)+24)) = gm
		gn = *(*int64)(unsafe.Add(a, uint32(ae)))
		*(*int64)(unsafe.Add(a, uint32(t)+16)) = gn
		gp = *(*int64)(unsafe.Add(a, uint32(L)))
		*(*int64)(unsafe.Add(a, uint32(t))) = gp
		gq = *(*int64)(unsafe.Add(a, uint32(L)+8))
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = gq
		i7 = Fn2594(m, t+16, t)
		a = m.M
		aA = i7
		goto y
	}
bk:
	if cx != cw {
		aA = 0
		goto y
	}
	kC = *(*float64)(unsafe.Add(a, uint32(ae)))
	kD = *(*float64)(unsafe.Add(a, uint32(L)))
	aA = base.B2i32(base.I32_trunc_sat_f64_u(kC) == base.I32_trunc_sat_f64_u(kD))
	goto y
aW:
	cy = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cz = base.I32_wrap_i64(bv)
	if cz&-129 != 67 {
		goto bl
	}
	if cy&-129 == 67 {
		gv = *(*int64)(unsafe.Add(a, uint32(af)+8))
		*(*int64)(unsafe.Add(a, uint32(u)+24)) = gv
		gw = *(*int64)(unsafe.Add(a, uint32(af)))
		*(*int64)(unsafe.Add(a, uint32(u)+16)) = gw
		gx = *(*int64)(unsafe.Add(a, uint32(N)))
		*(*int64)(unsafe.Add(a, uint32(u))) = gx
		gy = *(*int64)(unsafe.Add(a, uint32(N)+8))
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = gy
		i9 = Fn2594(m, u+16, u)
		a = m.M
		aB = i9
		goto z
	}
bl:
	if cz != cy {
		aB = 0
		goto z
	}
	kH = *(*float64)(unsafe.Add(a, uint32(af)))
	kI = *(*float64)(unsafe.Add(a, uint32(N)))
	aB = base.B2i32(base.I32_trunc_sat_f64_u(kH) == base.I32_trunc_sat_f64_u(kI))
	goto z
aY:
	cA = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cB = base.I32_wrap_i64(bx)
	if cB&-129 != 67 {
		goto bm
	}
	if cA&-129 == 67 {
		gD = *(*int64)(unsafe.Add(a, uint32(ag)+8))
		*(*int64)(unsafe.Add(a, uint32(v)+24)) = gD
		gE = *(*int64)(unsafe.Add(a, uint32(ag)))
		*(*int64)(unsafe.Add(a, uint32(v)+16)) = gE
		gF = *(*int64)(unsafe.Add(a, uint32(O)))
		*(*int64)(unsafe.Add(a, uint32(v))) = gF
		gG = *(*int64)(unsafe.Add(a, uint32(O)+8))
		*(*int64)(unsafe.Add(a, uint32(v)+8)) = gG
		jb = Fn2594(m, v+16, v)
		a = m.M
		aC = jb
		goto A
	}
bm:
	if cB != cA {
		aC = 0
		goto A
	}
	kM = *(*float64)(unsafe.Add(a, uint32(ag)))
	kN = *(*float64)(unsafe.Add(a, uint32(O)))
	aC = base.B2i32(base.I32_trunc_sat_f64_u(kM) == base.I32_trunc_sat_f64_u(kN))
	goto A
bg:
	cE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch cE {
	case 0:
		goto bn
	case 1:
		goto bo
	case 2:
		goto bp
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto bq
	case 5:
		goto br
	case 6:
		goto bs
	case 33:
		goto bt
	case 67:
		goto F
	default:
	}
	if cE == 195 {
		goto F
	}
bq:
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = 4665051914793123840
	goto c
bf:
	cC = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cD = base.I32_wrap_i64(bB)
	if cD&-129 != 67 {
		goto bu
	}
	if cC&-129 == 67 {
		gK = *(*int64)(unsafe.Add(a, uint32(ah)+8))
		*(*int64)(unsafe.Add(a, uint32(w)+24)) = gK
		gL = *(*int64)(unsafe.Add(a, uint32(ah)))
		*(*int64)(unsafe.Add(a, uint32(w)+16)) = gL
		gM = *(*int64)(unsafe.Add(a, uint32(P)))
		*(*int64)(unsafe.Add(a, uint32(w))) = gM
		gN = *(*int64)(unsafe.Add(a, uint32(P)+8))
		*(*int64)(unsafe.Add(a, uint32(w)+8)) = gN
		jd = Fn2594(m, w+16, w)
		a = m.M
		aD = jd
		goto B
	}
bu:
	if cD != cC {
		aD = 0
		goto B
	}
	kQ = *(*float64)(unsafe.Add(a, uint32(ah)))
	kR = *(*float64)(unsafe.Add(a, uint32(P)))
	aD = base.B2i32(base.I32_trunc_sat_f64_u(kQ) == base.I32_trunc_sat_f64_u(kR))
	goto B
bt:
	gO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gP
	Q = b + 2576
	je = 0
	jf = m.G0
	f = jf - 48
	m.G0 = f
	cF = *(*int32)(unsafe.Add(a, _consts[0]))
	kS = *(*float64)(unsafe.Add(a, uint32(b+496)))
	aJ = cF + base.I32_trunc_sat_f64_u(kS)
	jg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if jg == je {
		goto bv
	}
	jh = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if jh != 0 {
		goto bw
	}
bv:
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = bC
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bC
k:
	bE = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bE
	gQ = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = gQ
	cG = base.I32_wrap_i64(bE)
	if cG == 33 {
		goto bx
	}
	if cG != 6 {
		goto by
	}
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(Q))) = 4665034322607079424
H:
	m.G0 = f + 48
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gU
	goto c
br:
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = 4679407688361181184
	goto c
bs:
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = 4665034322607079424
	goto c
bn:
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = 4657900691166068736
	goto c
bp:
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = 4679406588849553408
	goto c
bo:
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = 4658340495817179136
	goto c
bw:
	ji = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	z = *(*int64)(unsafe.Add(a, uint32(cF+ji)))
	if z == 0 {
		bD = 0
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = bD
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = bD
		goto k
	}
	if !(18444492273895866367 < uint64(z)) {
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = z
		goto k
	}
	if z&4398046511104 != 0 {
		Fn2482(m, f+32, z)
		a = m.M
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto k
by:
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(Q))) = 4665051914793123840
	goto H
bx:
	gR = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = gS
	Fn1283(m, f+32, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 195
	kT = *(*float64)(unsafe.Add(a, uint32(f)+32))
	*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(kT))
	goto H
aC:
	if 9218868437227405311 < base.I64_reinterpret_f64(U)&9223372036854775807 {
		cJ = 0
		goto bz
	}
	c2 = float64(4.294967296e+09)
	aP = base.F64_copysign(base.F64_sub(U, base.F64_mul(base.F64_trunc(base.F64_mul(U, float64(2.3283064365386963e-10))), c2)), U)
	if base.F64_lt(aP, float64(0)) != 0 {
		goto bA
	}
	c3 = aP
bB:
	cJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c3))
bz:
	cK = cJ
	goto aD
bA:
	c3 = base.F64_add(aP, c2)
	goto bB
Q:
	Fn2501(m, 42, 67560)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn2501(m, 42, 67560)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2441(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e int32
	_ = e
	c = m.G0
	b = c - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16784422
	*(*int32)(unsafe.Add(a, uint32(b))) = 16784570
	d = *(*int32)(unsafe.Add(a, _consts[42]))
	e = Fn2475(m, d, 16784588, b)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
