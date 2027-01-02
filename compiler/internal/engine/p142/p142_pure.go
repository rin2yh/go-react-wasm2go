package p142

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p141"
	"unsafe"
)

func Fn774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var bv, b, bw, bx, d, n, i, by, bz, bA, bB, bC, S, T, A, bD int32
	var bE, bF, U, V, bG, W, bH, bI, bJ, bK, bL, bM, X, bN, bO, Y int32
	var bP, bQ, Z, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, aa, f int32
	var b2, ab, b3, b4, b5, b6, b7, b8, o, p, ac, b9, ca, cb, cc, cd int32
	var ce, cf, ad, ae, B, cg, ch, ci, af, ag, cj, ah, ck, cl, cm, cn int32
	var co, cp, ai, cq, cr, aj, cs, ct, ak, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, cD, cE, al, e, cF, am, cG, cH, cI, cJ, cK, cL, q, r int32
	var an, cM, cN, cO, cP, cQ, cR, cS int32
	var c, ao, cT, cU, cV, cW, C, cX, cY, cZ, ap, c0, c1, c2, aq, c3 int64
	var c4, c5, c6, D, c7, c8, c9, da, db, dc, s, dd, de, df, dg, dh int64
	var di, dj, dk, dl, dm, ar, dn, do, dp, dq, dr, j, as, ds, dt, du int64
	var dv, dw, t, dx, at, au, av, aw, dy, dz, dA, dB, u, dC, dD, dE int64
	var dF, dG, dH, ax, dI, dJ, ay, az, E, F, dK, dL, dM, dN, aA, aB int64
	var aC, aD, dO, dP, dQ, dR, dS, v, dT, dU, dV, dW, aE, aF, dX, aG int64
	var dY, dZ, d0, aH, aI, aJ, aK, d1, d2, d3, d4, d5, d6, aL, d7, d8 int64
	var d9, ea, eb, ec, ed, aM, aN, aO, aP, ee, ef, eg, eh, ei, ej, ek int64
	var el, aQ, em, en, eo, G, ep, eq, er, aR, es, et, eu, aS, ev, ew int64
	var ex, ey, w, aT, ez, eA, eB, eC, eD, aU, aV, x, eE, eF, eG, eH int64
	var eI, eJ, eK, eL, aW, eM, eN, eO, eP, eQ, k, aX, eR, eS, eT, eU int64
	var eV, eW, eX, l, aY, aZ, a0, H, I, eY, eZ, e0, e1, e2, e3, y int64
	var e4, e5, e6, e7, e8, e9, fa, fb, a1, fc, fd, a2, a3, J, K, fe int64
	var ff, fg, fh, fi, fj, a4, a5, L, N, fk, fl, fm, fn, fo, z, fp int64
	var fq, fr, fs, ft, fu, fv, O, fw, fx, fy, fz, a6, fA, fB, fC, a7 int64
	var a8, a9, ba, fD, fE, fF, fG, fH, fI, fJ, fK, bb, fL, fM, fN, fO int64
	var fP, fQ, fR, bc, bd, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2 int64
	var f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, be int64
	var gf, gg, bf, P, bg, gh, g, bh, bi, gi, gj, bj, gk, gl, gm, bk float64
	var bl, gn, bm, bn, gp, gq, gr, bo, Q, bp, gs, h, bq, br, gt, gu float64
	var bs, gv, gw, gx, bt, bu, gy, gz, R, gA, gB, gC, gD float64
	bv = m.G0
	b = bv - 4416
	m.G0 = b
	if 33030144 <= uint32(b+2352) {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bw-(b+2352)) < 131073 {
		goto j
	}
	Fn8678(m, b+2352)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
j:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	n = Fn10114(m, l1, 1)
	a = m.M
	i = d + n
	gf = *(*float64)(unsafe.Add(a, uint32(l8)))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = gf
	ao = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(ao)
	if uint32(base.I32_wrap_i64(ao)) < 3 {
		goto A
	}
	Fn10056(m, n)
	a = m.M
A:
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cU
	Fn10157(m, b+2336, b+1712, 710344, 5613216)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+2344))
	if bz != 72 {
		goto B
	}
	gg = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	bA = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(gg))))
	P = base.F64_convert_i32_u(bA)
C:
	bg = float64(0)
	if base.F64_gt(P, bg)|base.F64_lt(P, bg) == 1 {
		goto k
	}
d:
	ek = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = el
	Fn10157(m, b+4400, b+896, 710344, 5613792)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aQ
	em = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = em
	if base.I32_wrap_i64(aQ) != 72 {
		goto D
	}
	gr = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	cd = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(gr))))
	Q = base.F64_convert_i32_u(cd)
E:
	bp = float64(0)
	if base.F64_gt(Q, bp)|base.F64_lt(Q, bp) == 1 {
		goto l
	}
e:
	f0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f1
	Fn10157(m, b+4400, b+80, 3152, 5614368)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f5
	Fn10157(m, b+4400, b+64, 3152, 5614440)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = f6
	gD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = gD
	f7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f8
	Fn10157(m, b+2304, b+48, 3152, 5614512)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b))) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ge
	Fn9901(m, b+4400, b+32, b+16, b)
	a = m.M
	cS = m.ExcPending
	if cS == 0 {
		be = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = be
		*(*int64)(unsafe.Add(a, uint32(l0))) = be
		m.G0 = b + 4416
		return
	}
a:
	return
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 37
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = base.F64_convert_i32_u(S)
	T = d + S
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[4]))))
	gh = *(*float64)(unsafe.Add(a, uint32(T)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = cZ
	A = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	switch A {
	case 0:
		goto F
	case 1:
		g = float64(216)
		goto b
	case 2:
		goto G
	case 3:
		goto m
	case 4:
		goto H
	case 5:
		goto I
	case 6:
		goto J
	default:
	}
	if A == 67 {
		goto K
	}
	if A != 195 {
		goto m
	}
K:
	g = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = g
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ap
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ap
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = c2
	Fn9886(m, b+2032, b+1664, b+1648)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	if 1 < uint64(aq+-1) {
		goto L
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	bi = float64(0)
	if base.F64_gt(bh, bi)|base.F64_lt(bh, bi) == 1 {
		goto n
	}
o:
	dq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dr
	Fn10157(m, b+4400, b+1456, 710344, 5613432)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = j
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = as
	if j == 0 {
		goto M
	}
	gk = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	X = base.I32_trunc_sat_f64_u(gk)
	if j != 7 {
		goto p
	}
	if X != 0 {
		goto p
	}
M:
	Fn10017(m, 42, 97192)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if C == 0 {
		goto d
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cY
	bC = Fn10003(m, b+1680)
	a = m.M
	if bC == 0 {
		goto d
	}
	goto k
B:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cW
	Fn9872(m, b+4400, b+1696)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	C = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bf
	if 1 < uint64(C+-1) {
		goto N
	}
	P = bf
	goto C
G:
	g = float64(96584)
	goto b
m:
	g = float64(111656)
	goto b
H:
	g = float64(96632)
	goto b
I:
	g = float64(96616)
	goto b
J:
	g = float64(96600)
	goto b
F:
	g = float64(536)
	goto b
n:
	c5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = c6
	Fn10157(m, b+2272, b+1616, 710344, 5613288)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = D
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = c7
	if D == 0 {
		goto q
	}
	if D != 7 {
		goto O
	}
	gi = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	if base.I32_trunc_sat_f64_u(gi) == 0 {
		goto q
	}
O:
	U = 0
	V = Fn10106(m, U, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+V))) = U
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	W = d + bG
	gj = *(*float64)(unsafe.Add(a, uint32(W)+uint32(_consts[6])))
	c8 = int64(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[7]))))
	c9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = c8
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = gj
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dc
	Fn10157(m, b+2208, b+1600, 710344, 5613360)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 72
	bj = base.F64_convert_i32_u(V)
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = bj
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = di
	Fn9876(m, b+2000, b+1584, b+1568, b+1552, b+1536)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dm
	Fn9212(m, b+4400, b+1520, b+1504)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = bj
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ar
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dp
	Fn9899(m, b+4400, b+1488, b+1472)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto d
L:
	if aq == 0 {
		goto o
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = c4
	bE = Fn10003(m, b+1632)
	a = m.M
	if bE == 0 {
		goto o
	}
	goto n
q:
	Fn10017(m, 42, 97192)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ds = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	gl = *(*float64)(unsafe.Add(a, uint32(l6)))
	dv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dw
	Fn10157(m, b+2224, b+1440, 710344, 5613504)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = t
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = dx
	if t == 0 {
		goto r
	}
	gm = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	Y = base.I32_trunc_sat_f64_u(gm)
	if t != 7 {
		goto P
	}
	if Y == 0 {
		goto r
	}
P:
	bP = *(*int32)(unsafe.Add(a, _consts[8]))
	bQ = Fn10113(m, bP+6311, n)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(bQ)
	Z = base.I32_wrap_i64(t)
	if Z == 81 {
		goto Q
	}
	if Z != 72 {
		goto R
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d+Y)+12))
	if bR == 0 {
		goto S
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = at
	Fn10157(m, b+2144, b+1280, 97256, 5613576)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = av
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dB
	Fn9870(m, b+4400, b+1264, b+1248, b+1232)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
f:
	bm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aE
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = bm
	bn = bm
	aF = aE
T:
	aa = 5
	Fn9120(m, b+2160, aa)
	a = m.M
	gp = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	f = d + base.I32_trunc_sat_f64_u(gp)
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(dX)
	b2 = 50115
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(b2)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(du)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(aF)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4681419794640011264
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4694457872241655808
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = gl
	gq = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = gq
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = bn
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	if ab != 0 {
		goto U
	}
	b3 = Fn10115(m, 756848)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(b3)
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aG
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d0
	Fn9394(m, b+4400, b+1104, 2502528, b+1088)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
V:
	if base.I32_wrap_i64(j) != 72 {
		goto W
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d+X)+12))
	if b5 == 0 {
		goto X
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aH
	Fn10157(m, b+2096, b+1008, 111680, 5613720)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aJ
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d4
	Fn9870(m, b+2128, b+992, b+976, b+960)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
Y:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = ed
	goto d
g:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = v
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = v
	Fn9106(m, b+4400, b+1328, b+1312, b+1296)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto f
r:
	Fn10017(m, 42, 97192)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aA
	Fn10157(m, b+2112, b+1168, 97256, 6307944)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aC
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dR
	Fn9870(m, b+2176, b+1152, b+1136, b+1120)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	gn = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	bn = gn
	aF = dS
	goto T
Q:
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dH
	Fn8778(m, b+1936, b+1424)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if 1 < uint64(ax+-1) {
		goto Z
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	bl = float64(0)
	if base.F64_gt(bk, bl)|base.F64_lt(bk, bl) == 1 {
		goto s
	}
	goto g
S:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = u
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = u
	Fn8733(m, b+4400, b+1216, b+1200, b+1184)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto f
s:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ay
	Fn10157(m, b+4400, b+1392, 97256, 5613648)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = E
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dN
	Fn9870(m, b+4400, b+1376, b+1360, b+1344)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto f
Z:
	if ax == 0 {
		goto g
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dJ
	bV = Fn10003(m, b+1408)
	a = m.M
	if bV == 0 {
		goto g
	}
	goto s
U:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(ab)
	goto V
W:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aM
	Fn10157(m, b+2064, b+1072, 111680, 6308016)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aO
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eh
	Fn9870(m, b+4400, b+1056, b+1040, b+1024)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = ej
	goto d
X:
	b8 = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	o = Fn10049(m, b8, 72)
	a = m.M
	p = d + o
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o + 16
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d6
	Fn10109(m, o, ac, b+944)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(o)
	aL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aL
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d9
	Fn9301(m, b+4400, b+928, b+912)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = eb
	goto Y
l:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 37
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = base.F64_convert_i32_u(ad)
	ae = d + ad
	er = int64(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[4]))))
	gs = *(*float64)(unsafe.Add(a, uint32(ae)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = er
	B = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	switch B {
	case 0:
		goto aa
	case 1:
		h = float64(216)
		goto c
	case 2:
		goto ab
	case 3:
		goto t
	case 4:
		goto ac
	case 5:
		goto ad
	case 6:
		goto ae
	default:
	}
	if B == 67 {
		goto af
	}
	if B != 195 {
		goto t
	}
af:
	h = float64(2856)
c:
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = h
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aR
	es = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aR
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eu
	Fn9886(m, b+1872, b+848, b+832)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	if 1 < uint64(aS+-1) {
		goto ag
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	br = float64(0)
	if base.F64_gt(bq, br)|base.F64_lt(bq, br) == 1 {
		goto u
	}
v:
	eP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eQ
	Fn10157(m, b+4400, b+640, 710344, 5614008)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = k
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = aX
	if k == 0 {
		goto ah
	}
	gv = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	ai = base.I32_trunc_sat_f64_u(gv)
	if k != 7 {
		goto w
	}
	if ai != 0 {
		goto w
	}
ah:
	Fn10017(m, 42, 97192)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	if G == 0 {
		goto e
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eq
	cf = Fn10003(m, b+864)
	a = m.M
	if cf == 0 {
		goto e
	}
	goto l
D:
	en = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eo
	Fn9872(m, b+4400, b+880)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	G = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bo
	if 1 < uint64(G+-1) {
		goto ai
	}
	Q = bo
	goto E
ab:
	h = float64(96584)
	goto c
t:
	h = float64(111656)
	goto c
ac:
	h = float64(96632)
	goto c
ad:
	h = float64(96616)
	goto c
ae:
	h = float64(96600)
	goto c
aa:
	h = float64(536)
	goto c
u:
	ex = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ey
	Fn10157(m, b+4400, b+800, 710344, 5613864)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = w
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = aT
	if w == 0 {
		goto x
	}
	if w != 7 {
		goto aj
	}
	gt = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	if base.I32_trunc_sat_f64_u(gt) == 0 {
		goto x
	}
aj:
	af = 0
	ag = Fn10106(m, af, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+ag))) = af
	cj = *(*int32)(unsafe.Add(a, uint32(i)))
	ah = d + cj
	gu = *(*float64)(unsafe.Add(a, uint32(ah)+uint32(_consts[6])))
	ez = int64(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[7]))))
	eA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ez
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = gu
	eC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eD
	Fn10157(m, b+4400, b+784, 710344, 5613936)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = aV
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 72
	bs = base.F64_convert_i32_u(ag)
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = bs
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aV
	Fn9876(m, b+1840, b+768, b+752, b+736, b+720)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eL
	Fn9212(m, b+4400, b+704, b+688)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = bs
	aW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aW
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eO
	Fn9899(m, b+4400, b+672, b+656)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto e
ag:
	if aS == 0 {
		goto v
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ew
	ch = Fn10003(m, b+816)
	a = m.M
	if ch == 0 {
		goto v
	}
	goto u
x:
	Fn10017(m, 42, 97192)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	eR = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	gw = *(*float64)(unsafe.Add(a, uint32(l6)))
	eW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eX
	Fn10157(m, b+4400, b+624, 710344, 5614080)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = l
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = aY
	if l == 0 {
		goto y
	}
	gx = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	aj = base.I32_trunc_sat_f64_u(gx)
	if l != 7 {
		goto ak
	}
	if aj == 0 {
		goto y
	}
ak:
	cs = *(*int32)(unsafe.Add(a, _consts[8]))
	ct = Fn10113(m, cs+6312, n)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u(ct)
	ak = base.I32_wrap_i64(l)
	if ak == 81 {
		goto al
	}
	if ak != 72 {
		goto am
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d+aj)+12))
	if cu == 0 {
		goto an
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aZ
	Fn10157(m, b+4400, b+464, 97256, 5614152)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = H
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e1
	Fn9870(m, b+4400, b+448, b+432, b+416)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = e3
h:
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	gz = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	R = gz
	O = fv
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = R
	al = 6
	Fn9120(m, b+4400, al)
	a = m.M
	fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = fx
	gA = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	e = d + base.I32_trunc_sat_f64_u(gA)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4694458215839039488
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4681419794640011264
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = gw
	cF = 50115
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(cF)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(eV)
	gB = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = gB
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(fy)
	gC = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = gC
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(fz)
	*(*uint8)(unsafe.Add(a, uint32(e)+21)) = uint8(O)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(al)
	*(*float64)(unsafe.Add(a, uint32(e)+64)) = R
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	if am != 0 {
		goto ap
	}
	cG = Fn10115(m, 756904)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(cG)
	a6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a6
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fC
	Fn9394(m, b+4400, b+288, 2502600, b+272)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
aq:
	if base.I32_wrap_i64(k) != 72 {
		goto ar
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d+ai)+12))
	if cI == 0 {
		goto as
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a7
	Fn10157(m, b+2080, b+192, 111680, 5614296)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a9
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fG
	Fn9870(m, b+4400, b+176, b+160, b+144)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fI
at:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fR
	goto e
i:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = z
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = z
	Fn9106(m, b+4400, b+512, b+496, b+480)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fu
	goto h
y:
	Fn10017(m, 42, 97192)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a4
	Fn10157(m, b+4400, b+352, 97256, 6308088)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = L
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fn
	Fn9870(m, b+4400, b+336, b+320, b+304)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	gy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	R = gy
	O = fo
	goto ao
al:
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fb
	Fn8778(m, b+1776, b+608)
	a = m.M
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	if 1 < uint64(a1+-1) {
		goto au
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) == 1 {
		goto z
	}
	goto i
an:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = y
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = y
	Fn8733(m, b+4400, b+400, b+384, b+368)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = e9
	goto h
z:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a2
	Fn10157(m, b+4400, b+576, 97256, 5614224)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = J
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fh
	Fn9870(m, b+4400, b+560, b+544, b+528)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fj
	goto h
au:
	if a1 == 0 {
		goto i
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fd
	cy = Fn10003(m, b+592)
	a = m.M
	if cy == 0 {
		goto i
	}
	goto z
ap:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(am)
	goto aq
ar:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bc
	Fn10157(m, b+2048, b+256, 111680, 6308160)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fX
	Fn9870(m, b+4400, b+240, b+224, b+208)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fZ
	goto e
as:
	cL = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	q = Fn10049(m, cL, 72)
	a = m.M
	r = d + q
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q + 16
	an = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fK
	Fn10109(m, q, an, b+128)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_u(q)
	bb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bb
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fN
	Fn9301(m, b+4400, b+112, b+96)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fP
	goto at
}
func Fn1089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var b6, a, b7, b8, b9, ca, cb, d, h, c, cc, cd, ce, i, cf, cg int32
	var ch, ci, cj, ck, cl, cm, j, cn, co, cp, cq, cr, cs, ct, k, cu int32
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, l, cI, cJ int32
	var cK, cL, n, cM, cN, cO, o, cP, cQ, cR, cS, cT, cU, p, cV, cW int32
	var cX, cY, cZ, c0, q, c1, c2, c3, c4, c5, c6, c7, r, c8, c9, da int32
	var db, dc, dd, de, s, df, dg, dh, di, dj, dk, dl, t, dm, dn, do int32
	var dp, dq, u, dr, ds, dt, du, dv, dw, dx, v, dy, dz, dA, dB, w int32
	var dC, dD, dE, x, dF, dG, dH, dI, y, dJ, dK, dL, dM, dN, z, dO int32
	var dP, dQ, A, dR, dS, dT int32
	var e, B, dU, dV, C, D, dW, dX, dY, dZ, E, d0, d1, F, G, d2 int64
	var d3, H, I, d4, d5, J, K, d6, d7, L, N, d8, d9, O, P, ea int64
	var eb, Q, R, ec, ed, S, T, ee, ef, U, V, eg, eh, W, X, ei int64
	var ej, Y, Z, ek, el, aa, ab, em, en, ac, ad, eo, ep, ae, af, eq int64
	var er, ag, ah, es, et, ai, aj, eu, ev, ak, al, ew, ex, am, an, ey int64
	var ez, ao, ap, eA, eB, aq, ar, eC, eD, as, at, eE, eF, au, av, eG int64
	var eH, aw, ax, eI, eJ, ay, az, eK, eL, aA, aB, eM, eN, aC, aD, eO int64
	var eP, aE, aF, eQ, eR, aG, aH, eS, eT, aI, aJ, eU, eV, aK, aL, eW int64
	var eX, aM, aN, eY, eZ, aO, aP, e0, e1, aQ, aR, e2, e3, aS, aT, e4 int64
	var e5, aU, aV, e6, e7, aW, aX, e8, e9, aY, aZ, fa, fb, a0, a1, fc int64
	var fd, a2, a3, fe, ff, a4, a5, fg, fh, a6, a7, fi, fj, a8, a9, fk int64
	var fl, ba, bb, fm, fn, bc, bd, fo, fp, be, bf, fq, fr, bg, bh, fs int64
	var ft, bi, bj, fu, fv, bk, bl, fw, fx, bm, bn, fy, fz, bo, bp, fA int64
	var fB, bq, br, fC, fD, bs, bt, fE, fF, bu, bv, fG, fH, bw, bx, fI int64
	var fJ, by, bz, fK, fL, bA, bB, fM, fN, bC, bD, fO, fP, bE, bF, fQ int64
	var fR, bG, bH, fS, fT, bI, bJ, fU, fV, bK, bL, fW, fX, bM, bN, fY int64
	var fZ, bO, bP, f0, f1, bQ, bR, f2, f3, bS, bT, f4, f5, bU, bV, f6 int64
	var f7, bW, bX, f8, f9, bY, bZ, b0, ga, gb, b1, b2, gc, f, gd, ge int64
	var gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr int64
	var b3, b4, gs, gt, g, b5, gu float64
	b6 = m.G0
	a = b6 - 5584
	m.G0 = a
	if 33030144 <= uint32(a+3536) {
		goto f
	}
	b7 = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(b7-(a+3536)) < 131073 {
		goto f
	}
	Fn8678(m, a+3536)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto d
	}
f:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = e
	B = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	if 1 < uint64(B+-1) {
		goto g
	}
	b3 = *(*float64)(unsafe.Add(b, uint32(l4)))
	b4 = float64(0)
	if base.F64_gt(b3, b4)|base.F64_lt(b3, b4) != 1 {
		goto e
	}
h:
	dY = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = dZ
	Fn10157(m, a+3520, a+2320, 97528, 2686992)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)+3528))
	if d|128 != 195 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	gs = *(*float64)(unsafe.Add(b, uint32(a)+3520))
	c = h + base.I32_trunc_sat_f64_u(gs)
	cc = *(*int32)(unsafe.Add(b, uint32(c)))
	switch cc + -10 {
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
	default:
	case 11:
		goto s
	case 12:
		goto t
	case 15:
		goto u
	case 16:
		goto v
	case 18:
		goto w
	case 19:
		goto x
	case 21:
		goto y
	}
b:
	dQ = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if dQ == 0 {
		goto z
	}
	bZ = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = bZ
	b0 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bZ
	ga = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = gb
	Fn10004(m, l0, a+48, a+32)
	b = m.M
c:
	m.G0 = a + 5584
	return
d:
	return
e:
	ca = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if ca == 0 {
		goto A
	}
	C = 2
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = C
	D = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = C
	dW = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = dX
	Fn10004(m, l0, a+16, a)
	b = m.M
	goto c
g:
	if B == 0 {
		goto e
	}
	dU = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = dV
	b9 = Fn10003(m, a+2336)
	b = m.M
	if b9 != 0 {
		goto h
	}
	goto e
A:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto c
a:
	b1 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	if base.B2i32(b1 == 0) == 0 {
		goto B
	}
	g = float64(1)
C:
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+3520)) = g
	b5 = float64(0)
	if base.F64_gt(g, b5)|base.F64_lt(g, b5) != 0 {
		goto D
	}
	A = h + l1
	gu = *(*float64)(unsafe.Add(b, uint32(A)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+3504)) = gu
	b2 = int64(*(*uint8)(unsafe.Add(b, uint32(A)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = b2
	gc = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = gc
	Fn10157(m, a+3488, a+160, 6328, 2687064)
	b = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto d
	}
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	gd = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = gi
	Fn9876(m, a+2368, a+144, a+128, a+112, a+96)
	b = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto d
	}
	gj = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = gk
D:
	dT = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if dT == 0 {
		goto E
	}
	gl = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = gp
	Fn10004(m, l0, a+80, a+64)
	b = m.M
	goto c
w:
	if d != 195 {
		goto F
	}
	dM = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	z = dM
G:
	if z != 84 {
		goto b
	}
	bV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = bV
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = f7
	bW = 4682114685988765696
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = bV
	dO = Fn10130(m, a+2304, a+2288)
	b = m.M
	if dO != 0 {
		goto a
	}
	bX = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = bX
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = f9
	bY = 4682329640511995904
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = bX
	dP = Fn10130(m, a+2272, a+2256)
	b = m.M
	if dP != 0 {
		goto a
	}
	goto b
u:
	if d != 195 {
		goto H
	}
	dH = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	y = dH
I:
	if y != 84 {
		goto b
	}
	bP = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = bP
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = f1
	bQ = 4681786481767874560
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = bP
	dJ = Fn10130(m, a+2240, a+2224)
	b = m.M
	if dJ != 0 {
		goto a
	}
	bR = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = bR
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = f3
	bS = 4681627602337660928
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = bR
	dK = Fn10130(m, a+2208, a+2192)
	b = m.M
	if dK != 0 {
		goto a
	}
	bT = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = bT
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = f5
	bU = 4682209243988754432
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = bT
	dL = Fn10130(m, a+2176, a+2160)
	b = m.M
	if dL == 0 {
		goto b
	}
	goto a
t:
	if d != 195 {
		goto J
	}
	dD = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	x = dD
K:
	if x != 84 {
		goto b
	}
	bL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = bL
	fW = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = fX
	bM = 4681604512593477632
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = bL
	dF = Fn10130(m, a+2144, a+2128)
	b = m.M
	if dF != 0 {
		goto a
	}
	bN = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = bN
	fY = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = fZ
	bO = 4681606711616733184
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = bN
	dG = Fn10130(m, a+2112, a+2096)
	b = m.M
	if dG != 0 {
		goto a
	}
	goto b
x:
	if d != 195 {
		goto L
	}
	dA = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	w = dA
M:
	if w != 84 {
		goto b
	}
	bJ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = bJ
	fU = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = fV
	bK = 4682204296186429440
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = bJ
	dC = Fn10130(m, a+2080, a+2064)
	b = m.M
	if dC != 0 {
		goto a
	}
	goto b
s:
	if d != 195 {
		goto N
	}
	dw = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	v = dw
O:
	if v != 84 {
		goto b
	}
	bF = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = bF
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = fR
	bG = 4682163064500387840
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = bF
	dy = Fn10130(m, a+2048, a+2032)
	b = m.M
	if dy != 0 {
		goto a
	}
	bH = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = bH
	fS = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = fT
	bI = 4681754595930669056
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = bH
	dz = Fn10130(m, a+2016, a+2000)
	b = m.M
	if dz != 0 {
		goto a
	}
	goto b
j:
	if d != 195 {
		goto P
	}
	dp = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	u = dp
Q:
	if u != 84 {
		goto b
	}
	bv = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = bv
	fG = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = fH
	bw = 4682304901500370944
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = bv
	dr = Fn10130(m, a+1984, a+1968)
	b = m.M
	if dr != 0 {
		goto a
	}
	bx = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = bx
	fI = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = fJ
	by = 4682136676221321216
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = bx
	ds = Fn10130(m, a+1952, a+1936)
	b = m.M
	if ds != 0 {
		goto a
	}
	bz = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = bz
	fK = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = fL
	bA = 4682296105407348736
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = bz
	dt = Fn10130(m, a+1920, a+1904)
	b = m.M
	if dt != 0 {
		goto a
	}
	bB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = bB
	fM = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = fN
	bC = 4682306001011998720
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = bB
	du = Fn10130(m, a+1888, a+1872)
	b = m.M
	if du != 0 {
		goto a
	}
	bD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = bD
	fO = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = fP
	bE = 4682228485442240512
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = bD
	dv = Fn10130(m, a+1856, a+1840)
	b = m.M
	if dv != 0 {
		goto a
	}
	goto b
i:
	if d != 195 {
		goto R
	}
	dk = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	t = dk
S:
	if t != 84 {
		goto b
	}
	bp = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = bp
	fA = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = fB
	bq = 4682161964988760064
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = bp
	dm = Fn10130(m, a+1824, a+1808)
	b = m.M
	if dm != 0 {
		goto a
	}
	br = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = br
	fC = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = fD
	bs = 4682284560535257088
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = br
	dn = Fn10130(m, a+1792, a+1776)
	b = m.M
	if dn != 0 {
		goto a
	}
	bt = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = bt
	fE = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = fF
	bu = 4682194400581779456
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = bt
	do = Fn10130(m, a+1760, a+1744)
	b = m.M
	if do != 0 {
		goto a
	}
	goto b
l:
	if d != 195 {
		goto T
	}
	dd = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	s = dd
U:
	if s != 84 {
		goto b
	}
	bf = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = bf
	fq = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = fr
	bg = 4682157017186435072
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = bf
	df = Fn10130(m, a+1728, a+1712)
	b = m.M
	if df != 0 {
		goto a
	}
	bh = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = bh
	fs = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = ft
	bi = 4682158666453876736
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = bh
	dg = Fn10130(m, a+1696, a+1680)
	b = m.M
	if dg != 0 {
		goto a
	}
	bj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = bj
	fu = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = fv
	bk = 4682303252232929280
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = bj
	dh = Fn10130(m, a+1664, a+1648)
	b = m.M
	if dh != 0 {
		goto a
	}
	bl = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bl
	fw = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = fx
	bm = 4682160315721318400
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = bl
	di = Fn10130(m, a+1632, a+1616)
	b = m.M
	if di != 0 {
		goto a
	}
	bn = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = bn
	fy = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = fz
	bo = 4681489613628375040
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = bn
	dj = Fn10130(m, a+1600, a+1584)
	b = m.M
	if dj != 0 {
		goto a
	}
	goto b
m:
	if d != 195 {
		goto V
	}
	c6 = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	r = c6
W:
	if r != 84 {
		goto b
	}
	a5 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = a5
	fg = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = fh
	a6 = 4682155367918993408
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = a5
	c8 = Fn10130(m, a+1568, a+1552)
	b = m.M
	if c8 != 0 {
		goto a
	}
	a7 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = a7
	fi = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = fj
	a8 = 4682213092279451648
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = a7
	c9 = Fn10130(m, a+1536, a+1520)
	b = m.M
	if c9 != 0 {
		goto a
	}
	a9 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = a9
	fk = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = fl
	ba = 4682270266884096000
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = a9
	da = Fn10130(m, a+1504, a+1488)
	b = m.M
	if da != 0 {
		goto a
	}
	bb = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = bb
	fm = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = fn
	bc = 4682301602965487616
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = bb
	db = Fn10130(m, a+1472, a+1456)
	b = m.M
	if db != 0 {
		goto a
	}
	bd = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = bd
	fo = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = fp
	be = 4681752946663227392
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = bd
	dc = Fn10130(m, a+1440, a+1424)
	b = m.M
	if dc != 0 {
		goto a
	}
	goto b
q:
	if d != 195 {
		goto X
	}
	cZ = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	q = cZ
Y:
	if q != 84 {
		goto b
	}
	aV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = aV
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = e7
	aW = 4682152069384110080
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aV
	c1 = Fn10130(m, a+1408, a+1392)
	b = m.M
	if c1 != 0 {
		goto a
	}
	aX = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = aX
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = e9
	aY = 4682153718651551744
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aX
	c2 = Fn10130(m, a+1376, a+1360)
	b = m.M
	if c2 != 0 {
		goto a
	}
	aZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = aZ
	fa = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = fb
	a0 = 4682255423477121024
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = aZ
	c3 = Fn10130(m, a+1344, a+1328)
	b = m.M
	if c3 != 0 {
		goto a
	}
	a1 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = a1
	fc = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = fd
	a2 = 4682238930802704384
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = a1
	c4 = Fn10130(m, a+1312, a+1296)
	b = m.M
	if c4 != 0 {
		goto a
	}
	a3 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = a3
	fe = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = ff
	a4 = 4682113036721324032
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = a3
	c5 = Fn10130(m, a+1280, a+1264)
	b = m.M
	if c5 != 0 {
		goto a
	}
	goto b
k:
	if d != 195 {
		goto Z
	}
	cT = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	p = cT
aa:
	if p != 84 {
		goto b
	}
	aN = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = aN
	eY = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = eZ
	aO = 4682133927442251776
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = aN
	cV = Fn10130(m, a+1248, a+1232)
	b = m.M
	if cV != 0 {
		goto a
	}
	aP = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = aP
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = e1
	aQ = 4682245527872471040
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = aP
	cW = Fn10130(m, a+1216, a+1200)
	b = m.M
	if cW != 0 {
		goto a
	}
	aR = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = aR
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = e3
	aS = 4682198798628290560
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aR
	cX = Fn10130(m, a+1184, a+1168)
	b = m.M
	if cX != 0 {
		goto a
	}
	aT = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = aT
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = e5
	aU = 4682218589837590528
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = aT
	cY = Fn10130(m, a+1152, a+1136)
	b = m.M
	if cY != 0 {
		goto a
	}
	goto b
o:
	if d != 195 {
		goto ab
	}
	cN = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	o = cN
ac:
	if o != 84 {
		goto b
	}
	aF = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = aF
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = eR
	aG = 4682221338616659968
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = aF
	cP = Fn10130(m, a+1120, a+1104)
	b = m.M
	if cP != 0 {
		goto a
	}
	aH = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = aH
	eS = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = eT
	aI = 4682140524512018432
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = aH
	cQ = Fn10130(m, a+1088, a+1072)
	b = m.M
	if cQ != 0 {
		goto a
	}
	aJ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = aJ
	eU = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = eV
	aK = 4682142173779460096
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = aJ
	cR = Fn10130(m, a+1056, a+1040)
	b = m.M
	if cR != 0 {
		goto a
	}
	aL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = aL
	eW = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = eX
	aM = 4682310948814323712
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = aL
	cS = Fn10130(m, a+1024, a+1008)
	b = m.M
	if cS != 0 {
		goto a
	}
	goto b
y:
	if d != 195 {
		goto ad
	}
	cK = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	n = cK
ae:
	if n != 84 {
		goto b
	}
	aD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = aD
	eO = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = eP
	aE = 4682179007418990592
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = aD
	cM = Fn10130(m, a+992, a+976)
	b = m.M
	if cM != 0 {
		goto a
	}
	goto b
v:
	if d != 195 {
		goto af
	}
	cG = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	l = cG
ag:
	if l != 84 {
		goto b
	}
	az = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = az
	eK = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = eL
	aA = 4682170761081782272
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = az
	cI = Fn10130(m, a+960, a+944)
	b = m.M
	if cI != 0 {
		goto a
	}
	aB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = aB
	eM = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = eN
	aC = 4682324692709670912
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = aB
	cJ = Fn10130(m, a+928, a+912)
	b = m.M
	if cJ != 0 {
		goto a
	}
	goto b
n:
	if d != 195 {
		goto ah
	}
	cs = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	k = cs
ai:
	if k != 84 {
		goto b
	}
	ab = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = ab
	em = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = en
	ac = 4682188353267826688
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = ab
	cu = Fn10130(m, a+896, a+880)
	b = m.M
	if cu != 0 {
		goto a
	}
	ad = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = ad
	eo = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = ep
	ae = 4682191651802710016
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ad
	cv = Fn10130(m, a+864, a+848)
	b = m.M
	if cv != 0 {
		goto a
	}
	af = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = af
	eq = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = er
	ag = 4682143823046901760
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = af
	cw = Fn10130(m, a+832, a+816)
	b = m.M
	if cw != 0 {
		goto a
	}
	ah = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = ah
	es = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = et
	ai = 4682145472314343424
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ah
	cx = Fn10130(m, a+800, a+784)
	b = m.M
	if cx != 0 {
		goto a
	}
	aj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = aj
	eu = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ev
	ak = 4682147121581785088
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aj
	cy = Fn10130(m, a+768, a+752)
	b = m.M
	if cy != 0 {
		goto a
	}
	al = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = al
	ew = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ex
	am = 4682148770849226752
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = al
	cz = Fn10130(m, a+736, a+720)
	b = m.M
	if cz != 0 {
		goto a
	}
	an = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = an
	ey = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ez
	ao = 4682150420116668416
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = an
	cA = Fn10130(m, a+704, a+688)
	b = m.M
	if cA != 0 {
		goto a
	}
	ap = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = ap
	eA = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = eB
	aq = 4682298304430604288
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = ap
	cB = Fn10130(m, a+672, a+656)
	b = m.M
	if cB != 0 {
		goto a
	}
	ar = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = ar
	eC = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = eD
	as = 4682299953698045952
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = ar
	cC = Fn10130(m, a+640, a+624)
	b = m.M
	if cC != 0 {
		goto a
	}
	at = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = at
	eE = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = eF
	au = 4682233433244565504
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = at
	cD = Fn10130(m, a+608, a+592)
	b = m.M
	if cD != 0 {
		goto a
	}
	av = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = av
	eG = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = eH
	aw = 4681734804721369088
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = av
	cE = Fn10130(m, a+576, a+560)
	b = m.M
	if cE != 0 {
		goto a
	}
	ax = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = ax
	eI = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = eJ
	ay = 4682320844418973696
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ax
	cF = Fn10130(m, a+544, a+528)
	b = m.M
	if cF != 0 {
		goto a
	}
	goto b
p:
	if d != 195 {
		goto aj
	}
	cl = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	j = cl
ak:
	if j != 84 {
		goto b
	}
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = R
	ec = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ed
	S = 4681612209174872064
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = R
	cn = Fn10130(m, a+512, a+496)
	b = m.M
	if cn != 0 {
		goto a
	}
	T = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = T
	ee = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ef
	U = 4682248276651540480
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = T
	co = Fn10130(m, a+480, a+464)
	b = m.M
	if co != 0 {
		goto a
	}
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = V
	eg = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = eh
	W = 4682183405465501696
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = V
	cp = Fn10130(m, a+448, a+432)
	b = m.M
	if cp != 0 {
		goto a
	}
	X = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = X
	ei = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ej
	Y = 4682174609372479488
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = X
	cq = Fn10130(m, a+416, a+400)
	b = m.M
	if cq != 0 {
		goto a
	}
	Z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = Z
	ek = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = el
	aa = 4681613858442313728
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = Z
	cr = Fn10130(m, a+384, a+368)
	b = m.M
	if cr != 0 {
		goto a
	}
	goto b
r:
	if d != 195 {
		goto al
	}
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	i = cd
am:
	if i != 84 {
		goto b
	}
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = E
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = d1
	F = 4681984393860874240
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = E
	cf = Fn10130(m, a+352, a+336)
	b = m.M
	if cf != 0 {
		goto a
	}
	G = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = G
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = d3
	H = 4682280162488745984
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = G
	cg = Fn10130(m, a+320, a+304)
	b = m.M
	if cg != 0 {
		goto a
	}
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = I
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = d5
	J = 4682276314198048768
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = I
	ch = Fn10130(m, a+288, a+272)
	b = m.M
	if ch != 0 {
		goto a
	}
	K = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = K
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = d7
	L = 4682225186907357184
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = K
	ci = Fn10130(m, a+256, a+240)
	b = m.M
	if ci != 0 {
		goto a
	}
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = N
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d9
	O = 4681588019919060992
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = N
	cj = Fn10130(m, a+224, a+208)
	b = m.M
	if cj != 0 {
		goto a
	}
	P = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = P
	ea = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = eb
	Q = 4681788680791130112
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = P
	ck = Fn10130(m, a+192, a+176)
	b = m.M
	if ck != 0 {
		goto a
	}
	goto b
al:
	ce = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	i = ce
	goto am
aj:
	cm = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	j = cm
	goto ak
ah:
	ct = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	k = ct
	goto ai
af:
	cH = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	l = cH
	goto ag
ad:
	cL = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	n = cL
	goto ae
ab:
	cO = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	o = cO
	goto ac
Z:
	cU = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	p = cU
	goto aa
X:
	c0 = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	q = c0
	goto Y
V:
	c7 = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	r = c7
	goto W
T:
	de = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	s = de
	goto U
R:
	dl = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	t = dl
	goto S
P:
	dq = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	u = dq
	goto Q
N:
	dx = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	v = dx
	goto O
L:
	dB = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	w = dB
	goto M
J:
	dE = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	x = dE
	goto K
H:
	dI = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	y = dI
	goto I
F:
	dN = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	z = dN
	goto G
z:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto c
B:
	gt = *(*float64)(unsafe.Add(b, uint32(l5)))
	g = base.F64_convert_i32_u(base.B2i32(b1 == 7) & base.B2i32(base.I32_trunc_sat_f64_u(gt) == 0))
	goto C
E:
	gq = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(l0))) = gr
	goto c
}
func Fn2466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ca, b, cb, cc, cd, ce, cf, cg, ch, ao, ci, cj, ck, cl, cm, cn int32
	var ap, co, H, cp, cq, cr, cs, ct, cu, I, aq, cv, cw, cx, d, cy int32
	var cz, cA, ar, as, cB, cC, cD, at, au, l, av, cE, cF, aw, ax, cG int32
	var ay, az, cH, cI, aA, aB, cJ, cK, cL, v, cM, cN, aC, cO, cP, J int32
	var o, w, K, cQ, cR, cS, cT, cU, cV, cW, L, aD, e, cX, aE, cY int32
	var cZ, c0, x, y, aF, c1, aG, n, aH, c2, c3, p, z, N, c4, c5 int32
	var c6, aI, O, g, aJ, c7, c8, c9, P, da, db, dc, aK, dd, de, df int32
	var dg, Q, dh, aL, R, f, aM, di, dj, dk, S, dl, dm, dn, aN, do int32
	var dp, dq, q, dr, ds, dt, du, dv, dw int32
	var c, dx, dy, T, dz, dA, dB, dC, dD, U, dE, dF, aO, aP, A, dG int64
	var dH, dI, aQ, aR, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, r, dT int64
	var dU, dV, dW, dX, aS, aT, dY, dZ, s, B, aU, d0, d1, V, d2, aV int64
	var d3, d4, aW, aX, d5, W, aY, d6, d7, X, d8, aZ, C, d9, ea, eb int64
	var a0, a1, ec, ed, ee, ef, eg, Y, eh, ei, t, ej, ek, el, D, em int64
	var en, a2, a3, a4, a5, eo, ep, a6, eq, E, a7, a8, Z, aa, er, es int64
	var et, eu, ev, ew, ab, ex, ey, ez, eA, eB, a9, eC, eD, eE, eF, eG int64
	var eH, eI, eJ, eK, eL, eM, ba, eN, eO, bb, F, bc, G, bd, be, eP int64
	var eQ, eR, bf, eS, eT, eU, bg, bh, eV, eW, eX, eY, bi, eZ, e0, e1 int64
	var e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh int64
	var fi, fj, bj, fk, fl, fm, fn, fo, fp, fq, bk, fr, fs, ft, fu, bl int64
	var fv, fw, fx, fy, fz, fA, fB, bm, fC, fD, fE, fF, fG, ac, bn, bo int64
	var bp, fH, fI, bq, br, h, fJ, fK, bs, i, bt, bu, fL, fM, fN, fO int64
	var fP, fQ, fR, fS, fT, fU, fV, bv, bw, fW, bx, fX, fY, fZ, f0, by int64
	var ad, bz, bA, f1, f2, bB, bC, j, f3, f4, f5, k, bD, bE, f6, f7 int64
	var f8, f9, ga, bF, bG, gb, bH, gc, gd, ge, gf, gg, bI, bJ, ae, gh int64
	var gi, gj, bK, bL, bM, bN, bO, bP, gk, gl, gm, gn, gp, gq, gr, gs int64
	var gt, bQ, bR, gu, af, ag, bS, bT, u, bU, ah, gv, ai, bV, aj, gw float64
	var gx, ak, al, am, gy, bW, gz, gA, gB, gC, gD, bX, bY, bZ, gE, b0 float64
	var b1, gF, gG, gH, gI, gJ, gK, b2, gL, gM, gN, gO, b3, gP, b4, b5 float64
	var gQ, gR, an, gS, gT, b6, b7, gU, b8, b9 float64
	_, _, _ = cp, cJ, cK
	ca = m.G0
	b = ca - 4128
	m.G0 = b
	if 33030144 <= uint32(b+2064) {
		goto p
	}
	cb = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cb-(b+2064)) < 131073 {
		goto p
	}
	Fn8678(m, b+2064)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
p:
	c = 0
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
	dx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dy
	Fn10157(m, b+2032, b+1408, 149184, 4445880)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = T
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = dz
	if T == 0 {
		goto q
	}
	if T != 7 {
		goto A
	}
	gt = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	if base.I32_trunc_sat_f64_u(gt) == 0 {
		goto q
	}
A:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dB
	Fn10157(m, b+2016, b+1392, 222304, 4445952)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dD
	U = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	Fn10157(m, b+2000, b+1376, 511176, 4446024)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dF
	Fn10157(m, b+4112, b+1360, 475360, 4446096)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aO
	bR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = bR
	if aO != 0 {
		goto r
	}
	if base.I32_trunc_sat_f64_u(bR) != 0 {
		goto r
	}
	if U&4294967167 != 67 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(l1)
	ch = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = ch + l1
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(ao)+16)))
	gu = *(*float64)(unsafe.Add(a, uint32(ao)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = gu
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = A
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dG
	Fn9881(m, b+1920, b+1344, b+1328)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dI
	Fn10157(m, b+1904, b+1312, 472864, 4446168)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aQ
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dO
	Fn9876(m, b+1968, b+1296, b+1280, b+1264, b+1248)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
C:
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dQ
r:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dS
	Fn10157(m, b+4112, b+1232, 139232, 4446240)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = r
	dT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dV
	af = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	Fn10157(m, b+1952, b+1216, 440944, 4446312)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dX
	Fn10157(m, b+1936, b+1200, 452960, 4446384)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	ap = base.I32_trunc_sat_f64_u(af)
	ag = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if aS != 0 {
		s = aS
		u = ag
		goto s
	}
	if base.I32_trunc_sat_f64_u(ag) != 0 {
		s = 0
		u = ag
		goto s
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	if 1 < uint64(aT+-1) {
		goto D
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	bT = float64(0)
	H = base.F64_gt(bS, bT) | base.F64_lt(bS, bT)
t:
	s = 2
	u = base.F64_convert_i32_s(H)
s:
	if ap != 0 {
		goto E
	}
	bU = float64(139328)
F:
	B = 0
	cp = base.B2i32(r == B)
	if ap != 0 {
		goto G
	}
	aU = 195
H:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d1
	Fn10157(m, b+4112, b+1168, 437960, 4446456)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = V
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = d2
	aV = 0
	ah = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	if V == aV {
		goto I
	}
	W = V
	ai = ah
u:
	if r == B {
		goto J
	}
	bV = af
K:
	if r == B {
		goto L
	}
	aY = r
M:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d7
	Fn10157(m, b+4112, b+1120, 440912, 4446672)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = X
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = d8
	aj = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	if X == 0 {
		goto N
	}
	cu = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = X
	ak = aj
	d = cu
v:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ei
	Fn10157(m, b+4112, b+1008, 134080, 4446816)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = t
	ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = el
	al = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	Fn10157(m, b+1872, b+992, 446664, 4446888)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	am = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	em = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = en
	Fn10157(m, b+4112, b+976, 149184, 4446960)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = a2
	ar = b + 4112
	Fn9120(m, ar, 2)
	a = m.M
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = a4
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ep
	as = d + l1
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(as)+16)))
	gy = *(*float64)(unsafe.Add(a, uint32(as)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = a6
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eq
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = E
	Fn9881(m, ar, b+960, b+944)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a7
	Fn10157(m, b+4112, b+928, 472848, 4447032)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = Z
	er = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eu
	Fn9870(m, b+1616, b+912, b+896, b+880)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ew
	at = Fn10129(m, b+864, 520720, 4)
	a = m.M
	if at != 0 {
		goto O
	}
	bW = bV
P:
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = bQ
	if at != 0 {
		goto Q
	}
	ab = aY
R:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ab
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ex
	au = 2
	Fn9120(m, b+4112, au)
	a = m.M
	ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ez
	gz = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	l = d + base.I32_trunc_sat_f64_u(gz)
	gA = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = gA
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(eA)
	gB = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = gB
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(eB)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(au)
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14])))
	if av != 0 {
		goto S
	}
	cE = Fn10115(m, 520728)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(cE)
	a9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a9
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eE
	Fn9394(m, b+4112, b+848, 2316984, b+832)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
T:
	aw = base.I32_trunc_sat_f64_u(al)
	ax = base.I32_trunc_sat_f64_u(am)
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eI
	Fn10157(m, b+1824, b+816, 484624, 4447104)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = eK
	ay = 0
	az = Fn10106(m, ay, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+az))) = ay
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eM
	Fn10157(m, b+1760, b+800, 484624, 4447176)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	if ba == 0 {
		goto c
	}
	if ba != 7 {
		goto U
	}
	gC = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	if base.I32_trunc_sat_f64_u(gC) == 0 {
		goto c
	}
U:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eO
	Fn10157(m, b+1744, b+784, 262352, 4447248)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	if bb == 0 {
		goto c
	}
	if bb != 7 {
		goto w
	}
	gD = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	if base.I32_trunc_sat_f64_u(gD) != 0 {
		goto w
	}
c:
	aA = 0
	aB = Fn10106(m, aA, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+aB))) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(aB)
w:
	if aw != 0 {
		goto V
	}
	bX = float64(1)
W:
	F = 0
	cJ = base.B2i32(t == F)
	if aw != 0 {
		goto X
	}
	bc = 2
Y:
	if ax != 0 {
		goto Z
	}
	bY = float64(452168)
aa:
	G = 0
	cK = base.B2i32(D == G)
	if ax != 0 {
		goto ab
	}
	bd = 195
ac:
	bZ = base.F64_convert_i32_u(az)
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = bZ
	be = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = be
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eR
	Fn9212(m, b+4112, b+768, b+752)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	Fn9120(m, b+1728, 2)
	a = m.M
	gE = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	v = d + base.I32_trunc_sat_f64_u(gE)
	cM = 72
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(cM)
	*(*float64)(unsafe.Add(a, uint32(v)+24)) = bZ
	cN = 1
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(cN)
	aC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	if aC != 0 {
		goto ad
	}
	cO = Fn10115(m, 520760)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(cO)
	bf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bf
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eU
	Fn9394(m, b+4112, b+736, 2317056, b+720)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
ae:
	if t == F {
		goto af
	}
	b0 = al
ag:
	if t == F {
		goto ah
	}
	bg = t
ai:
	if D == G {
		goto aj
	}
	b1 = am
ak:
	if D == G {
		goto al
	}
	bh = D
am:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	o = Fn10049(m, J, 72)
	a = m.M
	w = d + o
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = o + 16
	K = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = K
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eW
	Fn10109(m, o, K, b+704)
	a = m.M
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eY
	Fn10109(m, o, 1, b+688)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(o)
	bi = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bi
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e1
	Fn9309(m, b+4112, b+672, b+656)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	gF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	Fn10157(m, b+4112, b+640, 451008, 4447320)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	gG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	Fn10157(m, b+4112, b+624, 451040, 4447392)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	gH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	Fn10157(m, b+4112, b+608, 444824, 4447464)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	gI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	Fn10157(m, b+4112, b+592, 451704, 4447536)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	gJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	Fn10157(m, b+4112, b+576, 444368, 4447608)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	gK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = s
	if 1 < uint64(s+-1) {
		goto an
	}
	b2 = float64(0)
	L = base.F64_gt(u, b2) | base.F64_lt(u, b2)
x:
	aD = 11
	Fn9120(m, b+1712, aD)
	a = m.M
	gL = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	e = d + base.I32_trunc_sat_f64_u(gL)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = gG
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(U)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = bQ
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = gH
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(e7)
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = gI
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(fa)
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = b0
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(fd)
	*(*float64)(unsafe.Add(a, uint32(e)+64)) = gJ
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(bg)
	*(*float64)(unsafe.Add(a, uint32(e)+72)) = b1
	*(*uint8)(unsafe.Add(a, uint32(e)+21)) = uint8(fg)
	*(*float64)(unsafe.Add(a, uint32(e)+80)) = gK
	*(*uint8)(unsafe.Add(a, uint32(e)+22)) = uint8(bh)
	*(*float64)(unsafe.Add(a, uint32(e)+96)) = base.F64_convert_i32_s(L)
	*(*uint8)(unsafe.Add(a, uint32(e)+23)) = uint8(fh)
	*(*float64)(unsafe.Add(a, uint32(e)+104)) = ai
	cX = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+88)) = uint8(cX)
	*(*uint8)(unsafe.Add(a, uint32(e)+89)) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(e)+90)) = uint8(Y)
	*(*float64)(unsafe.Add(a, uint32(e)+112)) = ak
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[16])))
	if aE != 0 {
		goto ao
	}
	cY = Fn10115(m, 520784)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(cY)
	bj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fm
	Fn9394(m, b+4112, b+544, 2317128, b+528)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
ap:
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fo
	Fn10157(m, b+1696, b+512, 484640, 4447680)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	x = Fn10049(m, J, 72)
	a = m.M
	y = d + x
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = x + 16
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fq
	Fn10109(m, x, aF, b+496)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(x)
	bk = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bk
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ft
	Fn9309(m, b+4112, b+480, b+464)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	gM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	fu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	aG = 2
	Fn9120(m, b+1680, aG)
	a = m.M
	gN = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	n = d + base.I32_trunc_sat_f64_u(gN)
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(e4)
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(fu)
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = gM
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = gF
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aG)
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	if aH != 0 {
		goto aq
	}
	c2 = Fn10115(m, 520888)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(c2)
	bl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bl
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fx
	Fn9394(m, b+4112, b+448, 2317200, b+432)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
ar:
	p = Fn10049(m, J, 72)
	a = m.M
	z = d + p
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = p + 16
	N = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = N
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fz
	Fn10109(m, p, N, b+416)
	a = m.M
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fB
	Fn10109(m, p, 1, b+400)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(p)
	bm = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bm
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fE
	Fn9309(m, b+1792, b+384, b+368)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fG
	Fn10157(m, b+4112, b+352, 518488, 4447752)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ac
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bn
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bn
	bp = ac & 4294967295
	if bp == 72 {
		goto as
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fI
	Fn9115(m, b+4112, b+336)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bq
	Fn10116(m, b+320)
	a = m.M
as:
	gO = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	aI = base.I32_trunc_sat_f64_u(gO)
	O = d + aI
	g = N
y:
	if bp != 72 {
		goto at
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if aJ <= g {
		goto d
	}
	if uint32(aJ) <= uint32(g) {
		goto e
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(c7) <= uint32(g) {
		goto e
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+c8+g<<3)))
	if h == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(h) {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = h
f:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bw
	fW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = fW
	if base.I32_wrap_i64(bw) != 0 {
		goto av
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(aI)
	bx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bx
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fX
	Fn9424(m, b+4112, b+224, g)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = fZ
av:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = f0
	by = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = by
	gR = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	Q = g + 1
	ad = by
	an = gR
aw:
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = an
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ad
	bA = ad & 4294967295
	if bA == 72 {
		goto ax
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f2
	Fn9115(m, b+4112, b+208)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bB
	Fn10116(m, b+192)
	a = m.M
ax:
	aL = base.I32_trunc_sat_f64_u(an)
	R = d + aL
	f = 0
b:
	if bA != 72 {
		goto ay
	}
	aM = *(*int32)(unsafe.Add(a, uint32(R)))
	if aM <= f {
		goto g
	}
	if uint32(aM) <= uint32(f) {
		goto h
	}
	di = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(di) <= uint32(f) {
		goto h
	}
	dj = *(*int32)(unsafe.Add(a, uint32(R)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+dj+f<<3)))
	if j == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(j) {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = j
i:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bG
	gb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = gb
	if base.I32_wrap_i64(bG) != 0 {
		goto aA
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(aL)
	bH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bH
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gc
	Fn9424(m, b+4112, b+128, f)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ge
aA:
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = gg
	q = f + 1
aB:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bI
	Fn10157(m, b+4112, b+112, 484920, 4447824)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ae
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = gh
	if 1 < uint64(ae+-1) {
		goto aC
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	b9 = float64(0)
	if base.F64_gt(b8, b9)|base.F64_lt(b8, b9) != 1 {
		f = q
		goto b
	}
z:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bK
	Fn10157(m, b+4112, b+80, 484920, 4447896)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bM
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bP
	Fn10157(m, b+1776, b+64, 484624, 4447968)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b))) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gs
	Fn9876(m, b+4112, b+48, b+32, b+16, b)
	a = m.M
	dv = m.ExcPending
	if dv == 0 {
		f = q
		goto b
	}
a:
	return
q:
	Fn10017(m, 42, 96968)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 4689017419987943424
	goto C
D:
	if base.B2i32(aT == 0) != 0 {
		H = 0
		goto t
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dZ
	co = Fn10003(m, b+1184)
	a = m.M
	H = co
	goto t
E:
	bU = af
	goto F
G:
	aU = B
	goto H
I:
	if base.I32_trunc_sat_f64_u(ah) != 0 {
		W = aV
		ai = ah
		goto u
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d4
	Fn10157(m, b+4112, b+1152, 149184, 4446528)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aW
	Fn10157(m, b+1888, b+1136, 475384, 4446600)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	gv = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	W = d5
	ai = gv
	goto u
J:
	bV = bU
	goto K
L:
	aY = aU
	goto M
N:
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if base.I32_trunc_sat_f64_u(aj) != 0 {
		Y = 0
		ak = aj
		d = I
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(l1)
	aq = I + l1
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(aq)+16)))
	gw = *(*float64)(unsafe.Add(a, uint32(aq)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = gw
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = C
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d9
	Fn9881(m, b+1856, b+1104, b+1088)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eb
	Fn10157(m, b+1840, b+1072, 472832, 4446744)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a0
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ef
	Fn9870(m, b+4112, b+1056, b+1040, b+1024)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	gx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	Y = eg
	ak = gx
	d = I
	goto v
O:
	bW = float64(139328)
	goto P
Q:
	ab = 195
	goto R
S:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(av)
	goto T
V:
	bX = al
	goto W
X:
	bc = F
	goto Y
Z:
	bY = am
	goto aa
ab:
	bd = G
	goto ac
ad:
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(aC)
	goto ae
af:
	b0 = bX
	goto ag
ah:
	bg = bc
	goto ai
aj:
	b1 = bY
	goto ak
al:
	bh = bd
	goto am
an:
	if s == 0 {
		L = K
		goto x
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fj
	cW = Fn10003(m, b+560)
	a = m.M
	L = cW
	goto x
ao:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(aE)
	goto ap
aq:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(aH)
	goto ar
e:
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bv
	goto f
d:
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	if fN != 0 {
		goto aD
	}
	gQ = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	if base.I32_trunc_sat_f64_u(gQ) == 0 {
		goto aE
	}
aD:
	Fn10117(m)
	a = m.M
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fP
	Fn9116(m, b+4112, b+272)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
aE:
	df = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if df == 0 {
		goto aF
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fT
	Fn10004(m, l0, b+256, b+240)
	a = m.M
aG:
	m.G0 = b + 4128
	return
at:
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fK
	Fn9207(m, b+4112, b+304)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	gP = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	P = d + base.I32_trunc_sat_f64_u(gP)
	da = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(da) < 3 {
		goto j
	}
	db = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(db) <= 2 {
		goto j
	}
	dc = *(*int32)(unsafe.Add(a, uint32(P)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+dc)+16))
	if i == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(i) {
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = i
k:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if 1 < uint64(bu+-1) {
		goto aI
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	b5 = float64(0)
	if base.F64_gt(b4, b5)|base.F64_lt(b4, b5) != 1 {
		goto l
	}
	goto d
au:
	if h&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto f
j:
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bt
	goto k
aH:
	if i&4398046511104 != 0 {
		aK = b + 1456
		*(*int64)(unsafe.Add(a, uint32(aK)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bs
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = b3
	Q = g
	ad = bs
	an = b3
	goto aw
aI:
	if bu == 0 {
		goto l
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fM
	dd = Fn10003(m, b+288)
	a = m.M
	if dd != 0 {
		goto d
	}
	goto l
aF:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fV
	goto aG
h:
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bF
	goto i
g:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if f8 != 0 {
		goto aJ
	}
	gU = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	if base.I32_trunc_sat_f64_u(gU) == 0 {
		g = Q
		goto y
	}
aJ:
	Fn10117(m)
	a = m.M
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ga
	Fn9116(m, b+4112, b+144)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	g = Q
	goto y
ay:
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f4
	Fn9207(m, b+4112, b+176)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	gS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	gT = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	S = d + base.I32_trunc_sat_f64_u(gT)
	dl = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(dl) < 3 {
		goto m
	}
	dm = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if uint32(dm) <= 2 {
		goto m
	}
	dn = *(*int32)(unsafe.Add(a, uint32(S)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+dn)+16))
	if k == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(k) {
		goto aK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = k
n:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	if 1 < uint64(bE+-1) {
		goto aL
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	b7 = float64(0)
	if base.F64_gt(b6, b7)|base.F64_lt(b6, b7) != 1 {
		goto o
	}
	goto g
az:
	if j&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto i
m:
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bD
	goto n
aK:
	if k&4398046511104 != 0 {
		aN = b + 1424
		*(*int64)(unsafe.Add(a, uint32(aN)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aN))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto n
o:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = f5
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = gS
	q = f
	goto aB
aL:
	if bE == 0 {
		goto o
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f7
	do = Fn10003(m, b+160)
	a = m.M
	if do != 0 {
		goto g
	}
	goto o
aC:
	if ae == 0 {
		f = q
		goto b
	}
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gj
	ds = Fn10003(m, b+96)
	a = m.M
	if ds == 0 {
		f = q
		goto b
	}
	goto z
	goto z
}
func Fn2534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var cb, b, cc, cd, d, ah, w, i, ce, cf, cg, ch, ci, ai, D, f int32
	var aj, cj, ck, ak, cl, E, cm, cn, co, al, cp, cq, cr, cs, x, y int32
	var ct, am, cu, cv, an, F, cw, cx, cy, ao, cz, cA, cB, G, cC, cD int32
	var cE, ap, H, h, aq, cF, cG, ar, cH, I, cI, cJ, cK, as, cL, cM int32
	var cN, cO, at, J, g, au, cP, cQ, av, cR, K, cS, cT, cU, aw, cV int32
	var cW, cX, z, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da int32
	var ax, v, ay, db, dc, dd, de, df, dg, L, dh, N, az, di, dj, dk int32
	var O, dl, dm, aA, P, e, aB, dn, do, aC, dp, Q, dq, dr, ds, aD int32
	var dt, du, dv, j, aE, aF, R, dw, dx, dy, aG, dz, dA, dB, dC, dD int32
	var dE, dF, dG, dH int32
	var c, aH, aI, dI, dJ, dK, dL, aJ, aK, dM, dN, dO, dP, k, dQ, dR int64
	var dS, dT, l, aL, aM, dU, dV, dW, dX, dY, dZ, d0, aN, aO, aP, d1 int64
	var aQ, d2, d3, S, aR, aS, d4, d5, aT, aU, T, aV, d6, d7, d8, d9 int64
	var ea, B, n, aW, aX, aY, eb, ec, aZ, a0, ed, ee, ef, a1, U, eg int64
	var a2, eh, ei, a3, V, W, ej, ek, el, em, a4, a5, a6, en, eo, ep int64
	var eq, o, er, es, et, eu, p, a7, a8, ev, ew, ex, ey, ez, eA, eB int64
	var eC, a9, ba, bb, eD, eE, bc, bd, q, eF, eG, X, r, be, bf, eH int64
	var eI, eJ, eK, eL, bg, Y, eM, bh, eN, bi, eO, bj, A, eP, bk, bl int64
	var eQ, eR, eS, eT, bm, bn, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3 int64
	var bo, bp, e4, e5, bq, br, bs, bt, e6, e7, e8, e9, fa, fb, bu, fc int64
	var fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, bv, bw, bx, by int64
	var fp, fq, fr, fs, bz, bA, ft, fu, bB, fv, fw, fx, fy, fz, fA, fB int64
	var bC, Z, fC, bD, fD, fE, bE, aa, fF, ab, bF, bG, bH, fG, fH, fI int64
	var fJ, s, fK, fL, fM, fN, t, bI, bJ, fO, fP, fQ, fR, fS, bK, bL int64
	var fT, bM, fU, ac, bN, u, bO, bP, fV, fW, fX, fY, bQ, bR, fZ, f0 int64
	var f1, f2, bS, bT, f3, bU, f4, f5, f6, f7, f8, bV, bW, f9, ga, gb int64
	var gc, bX, gd, ge, gf, gg, gh, gi, ad, ae, gj, gk, gl, gm int64
	var gn, gp, gq, gr, bY, bZ, gs, gt, gu, gv, gw, gx, af, b0, gy, b1 float64
	var b2, gz, b3, ag, gA, b4, b5, gB, gC, C, gD, gE, gF, b6, gG, gH float64
	var gI, b7, b8, gJ, gK, b9, ca float64
	cb = m.G0
	b = cb - 3904
	m.G0 = b
	if 33030144 <= uint32(b+1856) {
		goto F
	}
	cc = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cc-(b+1856)) < 131073 {
		goto F
	}
	Fn8678(m, b+1856)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
F:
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = 3
	w = Fn10114(m, l2, ah)
	a = m.M
	i = d + w
	gn = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = gn
	aH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+32)) = uint8(aH)
	if uint32(base.I32_wrap_i64(aH)) < uint32(ah) {
		goto O
	}
	Fn10056(m, w)
	a = m.M
O:
	gp = *(*float64)(unsafe.Add(a, uint32(l7)))
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = gp
	aI = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+48)) = uint8(aI)
	if uint32(base.I32_wrap_i64(aI)) < 3 {
		goto P
	}
	Fn10056(m, w)
	a = m.M
P:
	dI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dJ
	Fn10157(m, b+1840, b+1264, 127048, 5230104)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dL
	Fn10157(m, b+1824, b+1248, 622128, 5230176)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aJ
	gq = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	aK = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1832)))
	if aK == 72 {
		goto Q
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dN
	Fn9115(m, b+1808, b+1232)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dP
	Fn10116(m, b+1216)
	a = m.M
Q:
	ch = 0
	ci = *(*int32)(unsafe.Add(a, _consts[8]))
	ai = base.I32_trunc_sat_f64_u(gq)
	D = d + ai
	f = ch
G:
	if aK != 72 {
		goto R
	}
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	if aj <= f {
		goto d
	}
	if uint32(aj) <= uint32(f) {
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(cj) <= uint32(f) {
		goto e
	}
	ck = *(*int32)(unsafe.Add(a, uint32(D)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+ck+f<<3)))
	if k == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(k) {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = k
f:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aP
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = d1
	if base.I32_wrap_i64(aP) != 0 {
		goto T
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(ai)
	aQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aQ
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d2
	Fn9424(m, b+1776, b+1152, f)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
T:
	x = f + 1
g:
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = d3
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = S
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aR
	y = base.I32_wrap_i64(aR)
	if uint32(y+-80) < 12 {
		aW = S
		goto H
	}
	gt = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	aS = 0
	if y == 72 {
		B = aS
		goto h
	}
	if y == 195 {
		B = aS
		goto h
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d5
	Fn9115(m, b+1520, b+1136)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aT
	Fn10116(m, b+1120)
	a = m.M
	gu = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	am = base.I32_trunc_sat_f64_u(gu)
	T = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	aV = T & 4294967295
	if aV != 0 {
		goto U
	}
	if am == 0 {
		B = T
		goto h
	}
U:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d7
	Fn8912(m, b+1520, b+1088)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d9
	Fn9207(m, b+1520, b+1072)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	gv = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	G = base.B2i32(aV == 0) | base.B2i32(am != 0)
	V = ea
	af = gv
	W = T
I:
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = af
	if W != 0 {
		goto V
	}
	if G == 0 {
		goto W
	}
V:
	Fn10117(m)
	a = m.M
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ek
	Fn9116(m, b+1520, b+992)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
W:
	el = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = em
	Fn10157(m, b+1520, b+976, 623648, 5230248)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = a5
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = b0
	a6 = a5 & 4294967295
	if a6 == 72 {
		goto X
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eo
	Fn9115(m, b+1728, b+960)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eq
	Fn10116(m, b+944)
	a = m.M
X:
	ap = base.I32_trunc_sat_f64_u(b0)
	H = d + ap
	h = 0
J:
	if a6 != 72 {
		goto Y
	}
	aq = *(*int32)(unsafe.Add(a, uint32(H)))
	if aq <= h {
		goto i
	}
	if uint32(aq) <= uint32(h) {
		goto j
	}
	cF = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(cF) <= uint32(h) {
		goto j
	}
	cG = *(*int32)(unsafe.Add(a, uint32(H)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+cG+h<<3)))
	if o == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(o) {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = o
k:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = Z
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fC
	if base.I32_wrap_i64(Z) != 0 {
		bE = Z
		goto aa
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(ap)
	bD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bD
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fD
	Fn9424(m, b+1712, b+336, h)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	bE = fE
aa:
	aa = bE
	O = h + 1
ab:
	gG = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aa
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fF
	Fn10157(m, b+1520, b+320, 623672, 5230320)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ab
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bF
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bF
	bH = ab & 4294967295
	if bH == 72 {
		goto ac
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fH
	Fn9115(m, b+1664, b+304)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fJ
	Fn10116(m, b+288)
	a = m.M
ac:
	gH = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	aA = base.I32_trunc_sat_f64_u(gH)
	P = d + aA
	e = 0
b:
	if bH != 72 {
		goto ad
	}
	aB = *(*int32)(unsafe.Add(a, uint32(P)))
	if aB <= e {
		goto l
	}
	if uint32(aB) <= uint32(e) {
		goto m
	}
	dn = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(dn) <= uint32(e) {
		goto m
	}
	do = *(*int32)(unsafe.Add(a, uint32(P)+4))
	s = *(*int64)(unsafe.Add(a, uint32(d+do+e<<3)))
	if s == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(s) {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = s
n:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bL
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fT
	if base.I32_wrap_i64(bL) != 0 {
		goto af
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(aA)
	bM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bM
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fU
	Fn9424(m, b+1616, b+224, e)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
af:
	j = e + 1
o:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ac
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ac
	aE = base.I32_wrap_i64(ac)
	if aE != 72 {
		goto ag
	}
	gK = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	aF = base.I32_trunc_sat_f64_u(gK)
	R = d + aF
	dw = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(dw) < 2 {
		goto p
	}
	dx = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(dx) <= 1 {
		goto p
	}
	dy = *(*int32)(unsafe.Add(a, uint32(R)+4))
	u = *(*int64)(unsafe.Add(a, uint32(d+dy)+8))
	if u == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(u) {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = u
q:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bT
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = f3
	if base.I32_wrap_i64(bT) != 0 {
		goto ai
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(aF)
	bU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bU
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f4
	Fn9424(m, b+1584, b+144, 1)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
ai:
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = f6
K:
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f8
	Fn10157(m, b+1520, b+128, 183536, 5230392)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bV
	Fn10157(m, b+1568, b+112, 111736, 5230464)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gc
	Fn9900(m, b+1600, b+96, b+80)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if 1 < uint64(bX+-1) {
		goto aj
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	ca = float64(0)
	if base.F64_gt(b9, ca)|base.F64_lt(b9, ca) != 1 {
		e = j
		goto b
	}
L:
	gf = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gi
	Fn10157(m, b+1520, b+48, 683432, 5230536)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	gj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b))) = gm
	Fn9870(m, b+1520, b+32, b+16, b)
	a = m.M
	dH = m.ExcPending
	if dH == 0 {
		e = j
		goto b
	}
a:
	return
e:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aO
	goto f
d:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if dW != 0 {
		goto ak
	}
	gs = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	if base.I32_trunc_sat_f64_u(gs) == 0 {
		goto al
	}
ak:
	Fn10117(m)
	a = m.M
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dY
	Fn9116(m, b+1520, b+1168)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
al:
	cr = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cr == 0 {
		goto am
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d0
an:
	m.G0 = b + 3904
	return
R:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dR
	Fn9207(m, b+1520, b+1200)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = dT
	gr = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	E = d + base.I32_trunc_sat_f64_u(gr)
	cm = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(cm) < 3 {
		goto r
	}
	cn = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(cn) <= 2 {
		goto r
	}
	co = *(*int32)(unsafe.Add(a, uint32(E)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+co)+16))
	if l == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(l) {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = l
s:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	if 1 < uint64(aM+-1) {
		goto ap
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	bZ = float64(0)
	if base.F64_gt(bY, bZ)|base.F64_lt(bY, bZ) != 1 {
		x = f
		goto g
	}
	goto d
S:
	if k&4398046511104 != 0 {
		ak = b + 1520
		*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto f
r:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aL
	goto s
ao:
	if l&4398046511104 != 0 {
		al = b + 1488
		*(*int64)(unsafe.Add(a, uint32(al)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(al))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto s
ap:
	if aM == 0 {
		x = f
		goto g
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dV
	cp = Fn10003(m, b+1184)
	a = m.M
	if cp == 0 {
		x = f
		goto g
	}
	goto d
am:
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
	goto an
c:
	U = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = U
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eg
	if base.I32_wrap_i64(U) != 0 {
		a3 = U
		goto aq
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(an)
	a2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = a2
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eh
	Fn9424(m, b+1744, b+1104, 1)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	a3 = ei
aq:
	gx = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	G = 0
	V = a3
	af = gx
	W = B
	goto I
t:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = a1
	goto c
H:
	if y&-129 != 67 {
		goto ar
	}
	aX = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aX
	aY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aY
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aY
	Fn9060(m, b+1520, b+1024, b+1008)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
as:
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	gw = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	G = 0
	V = ef
	af = gw
	W = aW
	goto I
h:
	if y != 72 {
		aW = B
		goto H
	}
	an = base.I32_trunc_sat_f64_u(gt)
	F = d + an
	cw = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(cw) < 2 {
		goto t
	}
	cx = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(cx) <= 1 {
		goto t
	}
	cy = *(*int32)(unsafe.Add(a, uint32(F)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+cy)+8))
	if n == 0 {
		goto t
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1520)) = n
		goto c
	}
	if n&4398046511104 != 0 {
		ao = b + 1520
		*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ao))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto c
ar:
	aZ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aZ
	a0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = a0
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a0
	Fn9878(m, b+1520, b+1056, b+1040)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto as
j:
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bC
	goto k
i:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	if ey != 0 {
		goto at
	}
	gz = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	if base.I32_trunc_sat_f64_u(gz) == 0 {
		goto au
	}
at:
	Fn10117(m)
	a = m.M
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eA
	Fn9116(m, b+1520, b+896)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
au:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eC
	Fn10157(m, b+1520, b+880, 622176, 5230608)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ba
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = b3
	bb = ba & 4294967295
	if bb == 72 {
		goto av
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eE
	Fn9115(m, b+1520, b+864)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bc
	Fn10116(m, b+848)
	a = m.M
av:
	at = base.I32_trunc_sat_f64_u(b3)
	J = d + at
	g = 0
M:
	if bb != 72 {
		goto aw
	}
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	if au <= g {
		goto u
	}
	if uint32(au) <= uint32(g) {
		goto v
	}
	cP = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(cP) <= uint32(g) {
		goto v
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	q = *(*int64)(unsafe.Add(a, uint32(d+cQ+g<<3)))
	if q == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(q) {
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = q
w:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = Y
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = eM
	if base.I32_wrap_i64(Y) != 0 {
		bj = Y
		goto ay
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_u(at)
	bh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bh
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eN
	Fn9424(m, b+1520, b+784, g)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bi
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = eO
	bj = bi
ay:
	gC = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	z = g + 1
	A = bj
	C = gC
x:
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = A
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eP
	Fn10157(m, b+1520, b+768, 3152, 5230680)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bk
	Fn10157(m, b+1680, b+752, 139696, 5230752)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eR
	c0 = Fn10129(m, b+736, 98552, 18)
	a = m.M
	if c0 != 0 {
		goto N
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eT
	Fn10157(m, b+1520, b+720, 3152, 5230824)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bm
	Fn10157(m, b+1648, b+704, 139696, 5230896)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eV
	c3 = Fn10129(m, b+688, 98512, 12)
	a = m.M
	if c3 != 0 {
		goto N
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(i)))
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eZ
	Fn5564(m, b+1520, c4, b+368, b+352)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	g = z
	goto M
Y:
	er = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = es
	Fn9207(m, b+1520, b+928)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = eu
	gy = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	I = d + base.I32_trunc_sat_f64_u(gy)
	cI = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(cI) < 3 {
		goto y
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(cJ) <= 2 {
		goto y
	}
	cK = *(*int32)(unsafe.Add(a, uint32(I)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+cK)+16))
	if p == 0 {
		goto y
	}
	if 18444492273895866367 < uint64(p) {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = p
z:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if 1 < uint64(a8+-1) {
		goto aA
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	b2 = float64(0)
	if base.F64_gt(b1, b2)|base.F64_lt(b1, b2) != 1 {
		goto A
	}
	goto i
Z:
	if o&4398046511104 != 0 {
		ar = b + 1520
		*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ar))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto k
y:
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = a7
	goto z
az:
	if p&4398046511104 != 0 {
		as = b + 1408
		*(*int64)(unsafe.Add(a, uint32(as)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(as))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto z
A:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	aa = ex
	O = h
	goto ab
aA:
	if a8 == 0 {
		goto A
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ew
	cL = Fn10003(m, b+912)
	a = m.M
	if cL != 0 {
		goto i
	}
	goto A
v:
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bg
	goto w
u:
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	if eJ != 0 {
		goto aB
	}
	gB = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	if base.I32_trunc_sat_f64_u(gB) == 0 {
		f = x
		goto G
	}
aB:
	Fn10117(m)
	a = m.M
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eL
	Fn9116(m, b+1520, b+800)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	f = x
	goto G
aw:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eG
	Fn9207(m, b+1520, b+832)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	ag = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	gA = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	K = d + base.I32_trunc_sat_f64_u(gA)
	cS = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(cS) < 3 {
		goto B
	}
	cT = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(cT) <= 2 {
		goto B
	}
	cU = *(*int32)(unsafe.Add(a, uint32(K)+4))
	r = *(*int64)(unsafe.Add(a, uint32(d+cU)+16))
	if r == 0 {
		goto B
	}
	if 18444492273895866367 < uint64(r) {
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = r
C:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if 1 < uint64(bf+-1) {
		goto aD
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	b5 = float64(0)
	if base.F64_gt(b4, b5)|base.F64_lt(b4, b5) != 1 {
		z = g
		A = X
		C = ag
		goto x
	}
	goto u
ax:
	if q&4398046511104 != 0 {
		av = b + 1520
		*(*int64)(unsafe.Add(a, uint32(av)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(av))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto w
B:
	be = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = be
	goto C
aC:
	if r&4398046511104 != 0 {
		aw = b + 1296
		*(*int64)(unsafe.Add(a, uint32(aw)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto C
aD:
	if bf == 0 {
		z = g
		A = X
		C = ag
		goto x
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eI
	cV = Fn10003(m, b+816)
	a = m.M
	if cV == 0 {
		z = g
		A = X
		C = ag
		goto x
	}
	goto u
N:
	e0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e3
	Fn10157(m, b+1520, b+672, 135424, 5230968)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bo
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e5
	Fn10157(m, b+1520, b+656, 594632, 5231040)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bq
	Fn10157(m, b+1520, b+640, 183536, 5231112)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bs
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e7
	Fn10157(m, b+1520, b+624, 111736, 5231184)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	gD = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	e9 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fa
	Fn10157(m, b+1520, b+608, 261408, 5231256)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	gE = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	ax = 2
	Fn9120(m, b+1536, ax)
	a = m.M
	gF = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	v = d + base.I32_trunc_sat_f64_u(gF)
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(e8)
	*(*uint8)(unsafe.Add(a, uint32(v)+17)) = uint8(fb)
	*(*float64)(unsafe.Add(a, uint32(v)+32)) = gE
	*(*float64)(unsafe.Add(a, uint32(v)+24)) = gD
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	if ay != 0 {
		goto aE
	}
	db = Fn10115(m, 684704)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(db)
	bu = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bu
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fe
	Fn9394(m, b+1520, b+592, 2442336, b+576)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
aF:
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	fi = *(*int64)(unsafe.Add(a, uint32(l6)))
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fh
	Fn9876(m, b+1520, b+560, b+544, b+528, b+512)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fo
	Fn10157(m, b+1520, b+496, 3152, 5231328)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bv
	Fn10157(m, b+1520, b+480, 597000, 5231400)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bx
	Fn10157(m, b+1632, b+464, 596928, 5231472)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	L = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(L)
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = b6
	if uint32(L) < 3 {
		goto aG
	}
	Fn10056(m, w)
	a = m.M
aG:
	fp = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fs
	Fn10157(m, b+1520, b+448, 683488, 5231544)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bz
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fu
	N = Fn10114(m, w, 1)
	a = m.M
	az = d + N
	*(*uint8)(unsafe.Add(a, uint32(az)+16)) = uint8(L)
	*(*float64)(unsafe.Add(a, uint32(az)+8)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(N)
	di = Fn10113(m, ci+8262, N)
	a = m.M
	bB = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bB
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(di)
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	fy = *(*int64)(unsafe.Add(a, uint32(l6)))
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fx
	Fn9876(m, b+1520, b+432, b+416, b+400, b+384)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	g = z
	goto M
aE:
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(ay)
	goto aF
m:
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bK
	goto n
l:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if fQ != 0 {
		goto aH
	}
	gJ = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	if base.I32_trunc_sat_f64_u(gJ) == 0 {
		h = O
		goto J
	}
aH:
	Fn10117(m)
	a = m.M
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fS
	Fn9116(m, b+1520, b+240)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	h = O
	goto J
ad:
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fL
	Fn9207(m, b+1520, b+272)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fN
	gI = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	Q = d + base.I32_trunc_sat_f64_u(gI)
	dq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(dq) < 3 {
		goto D
	}
	dr = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(dr) <= 2 {
		goto D
	}
	ds = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	t = *(*int64)(unsafe.Add(a, uint32(d+ds)+16))
	if t == 0 {
		goto D
	}
	if 18444492273895866367 < uint64(t) {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = t
E:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	if 1 < uint64(bJ+-1) {
		goto aJ
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	b8 = float64(0)
	if base.F64_gt(b7, b8)|base.F64_lt(b7, b8) != 1 {
		j = e
		goto o
	}
	goto l
ae:
	if s&4398046511104 != 0 {
		aC = b + 1520
		*(*int64)(unsafe.Add(a, uint32(aC)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aC))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto n
D:
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bI
	goto E
aI:
	if t&4398046511104 != 0 {
		aD = b + 1376
		*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto E
aJ:
	if bJ == 0 {
		j = e
		goto o
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fP
	dt = Fn10003(m, b+256)
	a = m.M
	if dt == 0 {
		j = e
		goto o
	}
	goto l
p:
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bS
	goto q
ag:
	if aE&-129 != 67 {
		goto aK
	}
	bO = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bO
	bP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bP
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bP
	Fn9060(m, b+1520, b+176, b+160)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fY
	goto K
ah:
	if u&4398046511104 != 0 {
		aG = b + 1520
		*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto q
aK:
	bQ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bQ
	bR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bR
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bR
	Fn9878(m, b+1520, b+208, b+192)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = f2
	goto K
aj:
	if bX == 0 {
		e = j
		goto b
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ge
	dF = Fn10003(m, b+64)
	a = m.M
	if dF == 0 {
		e = j
		goto b
	}
	goto L
	goto L
}
func Fn8116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cq, b, cr, cs, al, c, x, ct, y, O, cu, am, an, ao, cv, cw int32
	var cx, cy, cz, ap, P, aq, Q, ar, f, as, cA, cB, at, cC, R, cD int32
	var cE, cF, au, cG, cH, s, cI, z, S, cJ, av, aw, ax, cK, cL, cM int32
	var cN, cO, cP, cQ, ay, T, g, az, cR, cS, aA, cT, U, cU, cV, cW int32
	var aB, cX, cY, cZ, c0, c1, aC, V, aD, A, B, e, aE, c2, c3, aF int32
	var c4, W, c5, c6, c7, aG, c8, c9, da, db, aH, h, dc, aI, dd, de int32
	var aJ, t, df, aK, dg, dh, di, i, dj, C, X, dk, aL, aM, aN, dl int32
	var dm, dn, do, D, Y, dp, aO, aP, aQ, dq, dr, ds, v, w, dt, aR int32
	var Z, u, du, dv, dw, aS, aT, dx, dy, dz, dA, dB, dC, dD, dE, dF int32
	var dG, aU, dH, aV, dI, aW, E, dJ, F, aa, dK, aX, aY, aZ, dL, dM int32
	var dN, dO, a0, G, dP, H, ab, dQ, a1, a2, a3, dR, dS, dT, a4, dU int32
	var I, dV, dW, a5, dX, dY, J int32
	var d, dZ, d0, d1, d2, d3, d4, a6, a7, a8, a9, d5, d6, d7, d8, d9 int64
	var ea, eb, ec, ba, bb, ed, ee, ef, eg, eh, j, ei, ej, ek, el, k int64
	var bc, bd, em, en, be, bf, eo, bg, ep, eq, er, es, et, eu, ev, ew int64
	var ex, ey, ez, eA, eB, eC, bh, eD, eE, eF, eG, eH, eI, bi, bj, bk int64
	var eJ, eK, eL, eM, l, eN, eO, eP, eQ, n, bl, bm, eR, eS, eT, eU int64
	var eV, eW, eX, eY, bn, bo, bp, bq, br, eZ, e0, bs, bt, e1, o, e2 int64
	var e3, ac, p, bu, bv, e4, e5, e6, e7, e8, e9, fa, bw, fb, fc, fd int64
	var fe, ff, fg, bx, fh, fi, fj, fk, fl, fm, by, fn, fo, fp, fq, fr int64
	var bz, ad, fs, bA, ft, bB, fu, bC, K, fv, fw, fx, bD, bE, fy, fz int64
	var bF, fA, fB, fC, fD, fE, bG, bH, fF, fG, bI, ae, fH, bJ, fI, fJ int64
	var bK, af, ag, bL, fK, fL, bM, bN, ah, bO, L, q, ai, bP, fM, fN int64
	var bQ, fO, fP, fQ, fR, fS, fT, fU, fV, bR, bS, fW, fX, fY, fZ, f0 int64
	var f1, bT, bU, f2, f3, f4, f5, bV, bW, f6, f7, f8, f9, bX, bY, ga int64
	var bZ, gb, b0, b1, r, b2, b3, gc, b4, gd, ge, gf, aj, gg, gh, b5 int64
	var gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, b6, b7, gt, gu, b8, gv int64
	var gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL int64
	var gM, gN, b9, gO, gP, gQ, gR, gS int64
	var gT, gU, gV, gW, gX, ca, cb, gY, cc, cd, ce, gZ, cf, cg, g0, ch float64
	var g1, ak, g2, ci, cj, g3, g4, ck, g5, g6, g7, N, g8, cl, cm, g9 float64
	var cn, ha, hb, hc, co, cp, hd, he, hf, hg float64
	cq = m.G0
	b = cq - 3824
	m.G0 = b
	if 33030144 <= uint32(b+1776) {
		goto A
	}
	cr = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cr-(b+1776)) < 131073 {
		goto A
	}
	Fn8678(m, b+1776)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
A:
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
	dZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = d0
	al = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	gT = *(*float64)(unsafe.Add(a, uint32(l1)))
	d1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if d1 == 7 {
		goto O
	}
	x = al
P:
	if x == 0 {
		y = al
		goto Q
	}
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = ct
Q:
	if y == 0 {
		goto B
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[19])))
	if int32(uint32(O)>>16) != y {
		goto B
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	am = c + cu
	an = O & 65535
	ao = an << 3
	d2 = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = d2
	gU = *(*float64)(unsafe.Add(a, uint32(am+ao+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = gU
R:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = a7
	a8 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = a8
	a9 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = a7
	d5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d7
	Fn9876(m, b+1472, b+1136, b+1120, b+1104, b+1088)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ea
	Fn10157(m, b+1760, b+1072, 268120, 6137016)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ec
	Fn10157(m, b+1744, b+1056, 319032, 6137088)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ba
	gV = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	bb = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1752)))
	if bb == 72 {
		goto S
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ee
	Fn9115(m, b+1728, b+1040)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eg
	Fn10116(m, b+1024)
	a = m.M
S:
	ap = base.I32_trunc_sat_f64_u(gV)
	P = c + ap
	aq = 0
	gW = *(*float64)(unsafe.Add(a, uint32(l1)))
	eh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if eh == 7 {
		goto T
	}
	Q = aq
U:
	ar = c + Q
	f = aq
d:
	if bb != 72 {
		goto V
	}
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	if as <= f {
		goto e
	}
	if uint32(as) <= uint32(f) {
		goto f
	}
	cA = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(cA) <= uint32(f) {
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(P)+4))
	j = *(*int64)(unsafe.Add(a, uint32(c+cB+f<<3)))
	if j == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(j) {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = j
g:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bf
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = eo
	if base.I32_wrap_i64(bf) != 0 {
		goto X
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(ap)
	bg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bg
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ep
	Fn9424(m, b+1680, b+976, f)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
X:
	s = f + 1
h:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = er
	if Q != 0 {
		goto Y
	}
	z = 0
Z:
	if z == 0 {
		goto C
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+6137160+z<<2&28)))
	if int32(uint32(S)>>16) != z {
		goto C
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	av = c + cJ
	aw = S & 65535
	ax = aw << 3
	es = int64(*(*uint8)(unsafe.Add(a, uint32(av+aw+ax&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = es
	gY = *(*float64)(unsafe.Add(a, uint32(av+ax+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = gY
aa:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ey
	Fn10157(m, b+1664, b+944, 183536, 6137232)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eC
	Fn9886(m, b+1408, b+928, b+912)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if 1 < uint64(bh+-1) {
		goto ab
	}
	cc = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	cd = float64(0)
	if base.F64_gt(cc, cd)|base.F64_lt(cc, cd) != 1 {
		f = s
		goto d
	}
ac:
	eF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eG
	Fn10157(m, b+1648, b+880, 268120, 6137304)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eI
	Fn10157(m, b+1472, b+864, 143416, 6137376)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bj
	ce = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = ce
	bk = bj & 4294967295
	if bk == 72 {
		goto ad
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eK
	Fn9115(m, b+1616, b+848)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eM
	Fn10116(m, b+832)
	a = m.M
ad:
	ay = base.I32_trunc_sat_f64_u(ce)
	T = c + ay
	g = 0
b:
	if bk != 72 {
		goto ae
	}
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	if az <= g {
		goto i
	}
	if uint32(az) <= uint32(g) {
		goto j
	}
	cR = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(cR) <= uint32(g) {
		goto j
	}
	cS = *(*int32)(unsafe.Add(a, uint32(T)+4))
	l = *(*int64)(unsafe.Add(a, uint32(c+cS+g<<3)))
	if l == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(l) {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = l
k:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ae
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fH
	if base.I32_wrap_i64(ae) != 0 {
		bK = ae
		goto ag
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(ay)
	bJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bJ
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fI
	Fn9424(m, b+1584, b+384, g)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	bK = fJ
ag:
	v = g + 1
	af = bK
ah:
	cn = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = cn
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = af
	w = base.I32_wrap_i64(af)
	if uint32(w+-80) < 12 {
		ai = ag
		goto D
	}
	bL = 0
	if w == 72 {
		L = bL
		goto E
	}
	if w == 195 {
		L = bL
		goto E
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fL
	Fn9115(m, b+1472, b+368)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bM
	Fn10116(m, b+352)
	a = m.M
	ha = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	aR = base.I32_trunc_sat_f64_u(ha)
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	bO = ah & 4294967295
	if bO != 0 {
		goto F
	}
	if aR != 0 {
		goto F
	}
	L = ah
E:
	if w != 72 {
		ai = L
		goto D
	}
	Z = base.I32_trunc_sat_f64_u(cn)
	u = c + Z
	du = *(*int32)(unsafe.Add(a, uint32(u)))
	if du == 0 {
		goto l
	}
	dv = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if dv == 0 {
		goto l
	}
	dw = *(*int32)(unsafe.Add(a, uint32(u)+4))
	q = *(*int64)(unsafe.Add(a, uint32(c+dw)))
	if q == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(q) {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = q
m:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bY
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ga
	if base.I32_wrap_i64(bY) != 0 {
		goto aj
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(Z)
	bZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bZ
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gb
	Fn9424(m, b+1536, b+336, 0)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
aj:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = b0
	dE = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(dE) < 2 {
		goto n
	}
	dF = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(dF) <= 1 {
		goto n
	}
	dG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	r = *(*int64)(unsafe.Add(a, uint32(c+dG)+8))
	if r == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(r) {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = r
o:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = b3
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = gc
	if base.I32_wrap_i64(b3) != 0 {
		goto al
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_u(Z)
	b4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b4
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gd
	Fn9424(m, b+1520, b+320, 1)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
al:
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = gf
	aj = L
G:
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gh
	aV = 0
	b5 = aj
am:
	if b5 != 0 {
		goto an
	}
	if aV == 0 {
		goto ao
	}
an:
	Fn10117(m)
	a = m.M
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gj
	Fn9116(m, b+1472, b+144)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
ao:
	aW = 0
	hb = *(*float64)(unsafe.Add(a, uint32(l1)))
	gk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if gk == 7 {
		goto ap
	}
	E = aW
aq:
	if E == 0 {
		F = aW
		goto ar
	}
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = dJ
ar:
	if F == 0 {
		goto H
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+6137448+F<<2&28)))
	if int32(uint32(aa)>>16) != F {
		goto H
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	aX = c + dK
	aY = aa & 65535
	aZ = aY << 3
	gl = int64(*(*uint8)(unsafe.Add(a, uint32(aX+aY+aZ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gl
	hc = *(*float64)(unsafe.Add(a, uint32(aX+aZ+aa&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = hc
as:
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gs
	Fn10157(m, b+1472, b+112, 183536, 6137520)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = b7
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b6
	Fn9886(m, b+1264, b+96, b+80)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if 1 < uint64(b8+-1) {
		goto at
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	cp = float64(0)
	if base.F64_gt(co, cp)|base.F64_lt(co, cp) != 1 {
		g = v
		goto b
	}
au:
	a0 = 0
	hd = *(*float64)(unsafe.Add(a, uint32(l1)))
	gx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if gx == 7 {
		goto av
	}
	G = a0
aw:
	if G == 0 {
		H = a0
		goto ax
	}
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(c+G)+6)))
	H = dP
ax:
	if H == 0 {
		goto I
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+6137592+H<<2&28)))
	if int32(uint32(ab)>>16) != H {
		goto I
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c+G)+12))
	a1 = c + dQ
	a2 = ab & 65535
	a3 = a2 << 3
	gy = int64(*(*uint8)(unsafe.Add(a, uint32(a1+a2+a3&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gy
	he = *(*float64)(unsafe.Add(a, uint32(a1+a3+ab&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = he
ay:
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gE
	Fn10157(m, b+1488, b+32, 183536, 6137664)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b))) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gI
	Fn9887(m, b+1472, b+16, b)
	a = m.M
	dT = m.ExcPending
	if dT == 0 {
		g = v
		goto b
	}
a:
	return
O:
	x = base.I32_trunc_sat_f64_u(gT)
	goto P
B:
	d3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d4
	Fn9162(m, b+1472, b+1152, 872160, 6136944)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto R
T:
	Q = base.I32_trunc_sat_f64_u(gW)
	goto U
J:
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	if gJ != 0 {
		goto az
	}
	hf = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	if base.I32_trunc_sat_f64_u(hf) == 0 {
		goto aA
	}
az:
	Fn10117(m)
	a = m.M
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gL
	Fn9116(m, b+1472, b+560)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
aA:
	if a4 != 0 {
		J = b + 1712
		goto K
	}
	Fn9120(m, b+1472, 2)
	a = m.M
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gN
	hg = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	I = c + base.I32_trunc_sat_f64_u(hg)
	dV = 195
	*(*uint8)(unsafe.Add(a, uint32(I)+16)) = uint8(dV)
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = 4695741345908654080
	dW = 1
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(dW)
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	if a5 != 0 {
		goto aB
	}
	dX = Fn10115(m, 897352)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(dX)
	b9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b9
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gQ
	Fn9394(m, b+1472, b+544, 2615640, b+528)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	J = b + 1760
K:
	gR = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gS
	m.G0 = b + 3824
	return
e:
	a4 = 0
	goto J
f:
	be = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = be
	goto g
V:
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ej
	Fn9207(m, b+1472, b+1008)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = el
	gX = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	R = c + base.I32_trunc_sat_f64_u(gX)
	cD = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(cD) < 3 {
		goto p
	}
	cE = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(cE) <= 2 {
		goto p
	}
	cF = *(*int32)(unsafe.Add(a, uint32(R)+4))
	k = *(*int64)(unsafe.Add(a, uint32(c+cF)+16))
	if k == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(k) {
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = k
q:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	if 1 < uint64(bd+-1) {
		goto aD
	}
	ca = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	cb = float64(0)
	if base.F64_gt(ca, cb)|base.F64_lt(ca, cb) == 1 {
		goto e
	}
	s = f
	goto h
W:
	if j&4398046511104 != 0 {
		at = b + 1472
		*(*int64)(unsafe.Add(a, uint32(at)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(at))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto g
p:
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bc
	goto q
aC:
	if k&4398046511104 != 0 {
		au = b + 1424
		*(*int64)(unsafe.Add(a, uint32(au)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(au))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto q
aD:
	if bd == 0 {
		s = f
		goto h
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = en
	cG = Fn10003(m, b+992)
	a = m.M
	if cG != 0 {
		goto e
	}
	s = f
	goto h
Y:
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(ar)+6)))
	z = cI
	goto Z
C:
	et = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eu
	Fn9162(m, b+1472, b+960, 897232, 6137160)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto aa
ab:
	if bh == 0 {
		f = s
		goto d
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = eE
	cN = Fn10003(m, b+896)
	a = m.M
	if cN == 0 {
		f = s
		goto d
	}
	goto ac
j:
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bI
	goto k
i:
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if eU != 0 {
		goto aE
	}
	g0 = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	if base.I32_trunc_sat_f64_u(g0) == 0 {
		goto aF
	}
aE:
	Fn10117(m)
	a = m.M
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eW
	Fn9116(m, b+1472, b+784)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
aF:
	eX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eY
	Fn10157(m, b+1472, b+768, 268120, 6137736)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bn
	Fn10157(m, b+1472, b+752, 625464, 6137808)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bq
	ch = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = ch
	br = bq & 4294967295
	if br == 72 {
		goto aG
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e0
	Fn9115(m, b+1472, b+736)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bs
	Fn10116(m, b+720)
	a = m.M
aG:
	aC = base.I32_trunc_sat_f64_u(ch)
	V = c + aC
	aD = 0
	g1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	e1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if e1 == 7 {
		goto aH
	}
	A = aD
aI:
	B = c + A
	e = aD
c:
	if br != 72 {
		goto aJ
	}
	aE = *(*int32)(unsafe.Add(a, uint32(V)))
	if aE <= e {
		goto r
	}
	if uint32(aE) <= uint32(e) {
		goto s
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(c2) <= uint32(e) {
		goto s
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	o = *(*int64)(unsafe.Add(a, uint32(c+c3+e<<3)))
	if o == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(o) {
		goto aK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = o
t:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ad
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fs
	if base.I32_wrap_i64(ad) != 0 {
		bC = ad
		goto aL
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(aC)
	bA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bA
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ft
	Fn9424(m, b+1472, b+512, e)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bB
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fu
	bC = bB
aL:
	g7 = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	i = e + 1
	K = bC
	N = g7
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = N
	if A != 0 {
		goto aM
	}
	C = 0
aN:
	if C == 0 {
		goto L
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+6137880+C<<2&28)))
	if int32(uint32(X)>>16) != C {
		goto L
	}
	dk = *(*int32)(unsafe.Add(a, uint32(B)+12))
	aL = c + dk
	aM = X & 65535
	aN = aM << 3
	fv = int64(*(*uint8)(unsafe.Add(a, uint32(aL+aM+aN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fv
	g8 = *(*float64)(unsafe.Add(a, uint32(aL+aN+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = g8
aO:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bD
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fz
	Fn9886(m, b+1216, b+480, b+464)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if 1 < uint64(bF+-1) {
		goto aP
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	cm = float64(0)
	if base.F64_gt(cl, cm)|base.F64_lt(cl, cm) != 1 {
		e = i
		goto c
	}
aQ:
	if A != 0 {
		goto aR
	}
	D = 0
aS:
	if D == 0 {
		goto M
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+6137952+D<<2&28)))
	if int32(uint32(Y)>>16) != D {
		goto M
	}
	dp = *(*int32)(unsafe.Add(a, uint32(B)+12))
	aO = c + dp
	aP = Y & 65535
	aQ = aP << 3
	fC = int64(*(*uint8)(unsafe.Add(a, uint32(aO+aP+aQ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fC
	g9 = *(*float64)(unsafe.Add(a, uint32(aO+aQ+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = g9
aT:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bG
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fG
	Fn9887(m, b+1472, b+416, b+400)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	e = i
	goto c
ae:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eO
	Fn9207(m, b+1472, b+816)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eQ
	gZ = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	U = c + base.I32_trunc_sat_f64_u(gZ)
	cU = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(cU) < 3 {
		goto v
	}
	cV = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if uint32(cV) <= 2 {
		goto v
	}
	cW = *(*int32)(unsafe.Add(a, uint32(U)+4))
	n = *(*int64)(unsafe.Add(a, uint32(c+cW)+16))
	if n == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(n) {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = n
w:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	if 1 < uint64(bm+-1) {
		goto aV
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	cg = float64(0)
	if base.F64_gt(cf, cg)|base.F64_lt(cf, cg) != 1 {
		goto x
	}
	goto i
af:
	if l&4398046511104 != 0 {
		aA = b + 1472
		*(*int64)(unsafe.Add(a, uint32(aA)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aA))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto k
v:
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bl
	goto w
aU:
	if n&4398046511104 != 0 {
		aB = b + 1376
		*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto w
x:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	v = g
	af = eT
	goto ah
aV:
	if bm == 0 {
		goto x
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eS
	cX = Fn10003(m, b+800)
	a = m.M
	if cX != 0 {
		goto i
	}
	goto x
aH:
	A = base.I32_trunc_sat_f64_u(g1)
	goto aI
s:
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bz
	goto t
r:
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if e6 != 0 {
		goto aW
	}
	g3 = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	if base.I32_trunc_sat_f64_u(g3) == 0 {
		goto aX
	}
aW:
	Fn10117(m)
	a = m.M
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e8
	Fn9116(m, b+1472, b+672)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
aX:
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fa
	Fn10157(m, b+1472, b+656, 268120, 6138024)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bw
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fd
	g4 = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	Fn10157(m, b+1632, b+640, 622176, 6138096)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ff
	aH = 3
	Fn9120(m, b+1600, aH)
	a = m.M
	ck = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	h = c + base.I32_trunc_sat_f64_u(ck)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = g4
	dc = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(dc)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4693593930980130816
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(bw)
	g5 = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = g5
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(fg)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	if aI != 0 {
		goto aY
	}
	dd = Fn10115(m, 897280)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(dd)
	bx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bx
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fj
	Fn9394(m, b+1472, b+624, 2615496, b+608)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
aZ:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	aJ = 2
	Fn9120(m, b+1472, aJ)
	a = m.M
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fm
	g6 = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	t = c + base.I32_trunc_sat_f64_u(g6)
	df = 195
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(df)
	*(*uint8)(unsafe.Add(a, uint32(t)+17)) = uint8(fk)
	*(*float64)(unsafe.Add(a, uint32(t)+32)) = ck
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = 4695741414628130816
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(aJ)
	aK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	if aK != 0 {
		goto a0
	}
	dg = Fn10115(m, 897320)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(dg)
	by = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = by
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fp
	Fn9394(m, b+1472, b+592, 2615568, b+576)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
a1:
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fr
	a4 = 1
	goto J
aJ:
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e3
	Fn9207(m, b+1472, b+704)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	ak = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	g2 = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	W = c + base.I32_trunc_sat_f64_u(g2)
	c5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(c5) < 3 {
		goto y
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if uint32(c6) <= 2 {
		goto y
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	p = *(*int64)(unsafe.Add(a, uint32(c+c7)+16))
	if p == 0 {
		goto y
	}
	if 18444492273895866367 < uint64(p) {
		goto a2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = p
z:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if 1 < uint64(bv+-1) {
		goto a3
	}
	ci = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	cj = float64(0)
	if base.F64_gt(ci, cj)|base.F64_lt(ci, cj) != 1 {
		i = e
		K = ac
		N = ak
		goto u
	}
	goto r
aK:
	if o&4398046511104 != 0 {
		aF = b + 1472
		*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto t
y:
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bu
	goto z
a2:
	if p&4398046511104 != 0 {
		aG = b + 1232
		*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto z
a3:
	if bv == 0 {
		i = e
		K = ac
		N = ak
		goto u
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e5
	c8 = Fn10003(m, b+688)
	a = m.M
	if c8 == 0 {
		i = e
		K = ac
		N = ak
		goto u
	}
	goto r
aY:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(aI)
	goto aZ
a0:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(aK)
	goto a1
aM:
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(B)+6)))
	C = dj
	goto aN
L:
	fw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fx
	Fn9162(m, b+1472, b+496, 897200, 6137880)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto aO
aP:
	if bF == 0 {
		e = i
		goto c
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fB
	dn = Fn10003(m, b+448)
	a = m.M
	if dn == 0 {
		e = i
		goto c
	}
	goto aQ
aR:
	do = int32(*(*uint16)(unsafe.Add(a, uint32(B)+6)))
	D = do
	goto aS
M:
	fD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fE
	Fn9162(m, b+1472, b+432, 897232, 6137952)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto aT
l:
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bX
	goto m
N:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = f1
	if aT != 67 {
		goto a4
	}
	bT = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bT
	bU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bU
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bU
	Fn9060(m, b+1472, b+176, b+160)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = f5
	aj = ai
	goto G
a5:
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bR
	bS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bS
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bS
	Fn9060(m, b+1472, b+240, b+224)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fZ
	goto N
F:
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fP
	Fn9207(m, b+1472, b+304)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fT
	Fn9207(m, b+1472, b+288)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fV
	aV = base.B2i32(bO == 0) | base.B2i32(aR != 0)
	b5 = ah
	goto am
D:
	aT = w & -129
	if aT == 67 {
		goto a5
	}
	bP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bP
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fN
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bP
	Fn9878(m, b+1552, b+272, b+256)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto N
ai:
	if q&4398046511104 != 0 {
		aS = b + 1472
		*(*int64)(unsafe.Add(a, uint32(aS)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aS))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto m
a4:
	bV = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bV
	bW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bW
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bW
	Fn9878(m, b+1472, b+208, b+192)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = f9
	aj = ai
	goto G
n:
	b2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = b2
	goto o
ak:
	if r&4398046511104 != 0 {
		aU = b + 1472
		*(*int64)(unsafe.Add(a, uint32(aU)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aU))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto o
ap:
	E = base.I32_trunc_sat_f64_u(hb)
	goto aq
H:
	gm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gn
	Fn9162(m, b+1472, b+128, 897200, 6137448)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto as
at:
	if b8 == 0 {
		g = v
		goto b
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gw
	dO = Fn10003(m, b+64)
	a = m.M
	if dO == 0 {
		g = v
		goto b
	}
	goto au
av:
	G = base.I32_trunc_sat_f64_u(hd)
	goto aw
I:
	gz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gA
	Fn9162(m, b+1472, b+48, 897232, 6137592)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto ay
aB:
	*(*uint16)(unsafe.Add(a, uint32(I)+6)) = uint16(a5)
	J = b + 1760
	goto K
}
func Fn8525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bu, b, bv, bw, C, e, W, I, X, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, bG, Y, bH, bI, Z, J, bJ, bK, bL, bM, aa, ab, ac, h int32
	var ad, K, bN, bO, bP, ae, bQ, bR, bS, bT, af, ag, i, ah, L, bU int32
	var bV, bW, ai, bX, bY, bZ, b0, aj, N, b1, b2, D, ak, j, al, O int32
	var b3, b4, b5, am, b6, b7, b8, b9, ca, cb, cc, an, k, ao, P, cd int32
	var ce, cf, ap, cg, ch, aq, ar, l, as, Q, ci, cj, ck, at, cl, cm int32
	var cn, co, cp, cq, au, av, n, aw, R, cr, cs, ct, ax, cu, cv, cw int32
	var cx, cy, S, cz, ay, E, cA, cB, cC, az, F, aA, aB, T, cD, cE int32
	var v, aC, aD, cF, cG, cH, aE, aF, aG, aH, aI, cI, aJ, aK, cJ, cK int32
	var w, cL, cM, aL, G, cN int32
	var c, aM, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, aN, cY, cZ, c0 int64
	var c1, aO, c2, c3, c4, c5, c6, c7, c8, aP, c9, da, db, dc, dd, de int64
	var df, aQ, dg, dh, di, dj, dk, dl, dm, dn, do, aR, aS, aT, dp, dq int64
	var dr, ds, dt, du, dv, o, dw, U, aU, dx, dy, dz, dA, dB, dC, dD int64
	var dE, dF, dG, dH, dI, dJ, dK, dL, x, p, dM, dN, dO, dP, dQ, dR int64
	var dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, aV, aW, d2, aX, d3, d4 int64
	var d5, aY, d6, d7, d8, d9, ea, eb, ec, ed, ee, q, ef, eg, eh, ei int64
	var aZ, a0, ej, ek, el, em, en, eo, ep, eq, a1, a2, er, es, et, eu int64
	var ev, ew, ex, ey, ez, eA, eB, eC, a3, a4, eD, a5, eE, eF, eG, eH int64
	var eI, r, eJ, eK, eL, eM, a6, a7, eN, a8, eO, eP, eQ, eR, eS, s int64
	var eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8 int64
	var a9, ba, e9, bb, fa, fb, fc, H, fd, fe, ff, fg, fh, fi, fj, fk int64
	var bc, fl, bd, be, fm, fn, fo, fp, t, fq, fr, fs, ft, fu, fv, fw int64
	var fx, fy, fz, fA, fB, fC, fD, fE, fF, bf, bg, fG, bh, fH, fI, fJ int64
	var fK, fL, bi, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY int64
	var fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge int64
	var gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv int64
	var gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, bj, bk int64
	var gK, gL, gM, gN, gO, gP int64
	var gQ, gR, bl, bm, bn, bo, gS, f, bp, gT, gU, g, gV, gW, gX, y float64
	var gY, gZ, bq, g0, z, d, g1, br, g2, g3, g4, g5, g6, g7, g8, A float64
	var g9, ha, u, B, hb, hc, bs, V, bt, hd, he, hf float64
	_ = b6
	bu = m.G0
	b = bu - 3920
	m.G0 = b
	if 33030144 <= uint32(b+1856) {
		goto w
	}
	bv = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bv-(b+1856)) < 131073 {
		goto w
	}
	Fn8678(m, b+1856)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
w:
	c = 0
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
	C = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	W = 2
	I = Fn10106(m, C, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+I))) = C
	aM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aM
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(I)
	X = Fn10106(m, C, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+X))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(X)
	bx = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bx != 72 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 1
	gQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	by = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(gQ))))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(by)
aa:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cR
	bA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bA != 72 {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 1
	gR = *(*float64)(unsafe.Add(a, uint32(l3)))
	bB = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(gR))))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(bB)
ac:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cX
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	if 1 < uint64(aN+-1) {
		goto ad
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	bm = float64(0)
	if base.F64_gt(bl, bm)|base.F64_lt(bl, bm) != 1 {
		goto g
	}
ae:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	if 1 < uint64(aO+-1) {
		goto af
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	bo = float64(0)
	if base.F64_gt(bn, bo)|base.F64_lt(bn, bo) == 1 {
		goto x
	}
y:
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gP
z:
	m.G0 = b + 3920
	return
a:
	return
Z:
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cP
	Fn9872(m, b+1760, b+1344)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto aa
ab:
	cS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cT
	Fn9872(m, b+3904, b+1328)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cV
	goto ac
g:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c1
	goto z
ad:
	if aN == 0 {
		goto g
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cZ
	bD = Fn10003(m, b+1312)
	a = m.M
	if bD != 0 {
		goto ae
	}
	goto g
x:
	gS = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	f = float64(0)
ag:
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 1
	if c4 != 1 {
		goto ah
	}
	if base.F64_le(f, gS) == 0 {
		goto A
	}
ai:
	if base.F64_gt(f, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto B
	}
	G = base.I32_trunc_sat_f64_u(f)
aj:
	if 2147483646 < uint32(G) {
		goto C
	}
	if base.F64_ne(f, base.F64_convert_i32_u(G)) != 0 {
		goto C
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gF
	Fn10112(m, I, G, b+1200)
	a = m.M
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gH
D:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gN
	hf = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	f = base.F64_add(hf, float64(1))
	goto ag
af:
	if aO == 0 {
		goto y
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c3
	bE = Fn10003(m, b+1296)
	a = m.M
	if bE == 0 {
		goto y
	}
	goto x
A:
	Y = e + l1
	bp = float64(1)
ak:
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = bp
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aP
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	if c9 != aP {
		goto al
	}
	gT = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	gU = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	if base.F64_le(gT, gU) != 0 {
		goto E
	}
am:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b))) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gD
	Fn9878(m, l0, b+16, b)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto z
ah:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c8
	bF = Fn10149(m, b+1280, b+1264)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF < 1 {
		goto ai
	}
	goto A
E:
	Z = 0
	J = Fn10106(m, Z, 2)
	a = m.M
	de = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = df
	Fn10109(m, J, Z, b+1152)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+J))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(J)
	g = float64(1)
an:
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = g
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aQ
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	if dg != aQ {
		goto ao
	}
	gV = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	gW = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	if base.F64_le(gV, gW) != 0 {
		goto F
	}
ap:
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gz
	he = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	bp = base.F64_add(he, float64(1))
	goto ak
al:
	da = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dd
	bH = Fn10149(m, b+1184, b+1168)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if 0 < bH {
		goto am
	}
	goto E
aq:
	Fn10017(m, 42, 96824)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = do
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if base.I32_wrap_i64(aR) != 4 {
		goto ar
	}
	aS = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aS
	aT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aT
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aT
	Fn9070(m, b+3904, 1, b+1088, b+1072)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ds
as:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ab != 72 {
		goto at
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	if dv != 1 {
		goto h
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	if base.F64_gt(y, float64(-1)) == 0 {
		goto G
	}
	if base.F64_lt(y, float64(4.294967296e+09)) == 0 {
		goto G
	}
	h = base.I32_trunc_sat_f64_u(y)
au:
	if 2147483646 < uint32(h) {
		goto H
	}
	if base.F64_ne(y, base.F64_convert_i32_u(h)) != 0 {
		goto H
	}
	gY = *(*float64)(unsafe.Add(a, uint32(l2)))
	ad = base.I32_trunc_sat_f64_u(gY)
	K = e + ad
	bN = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(bN) <= uint32(h) {
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(bO) <= uint32(h) {
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(K)+4))
	o = *(*int64)(unsafe.Add(a, uint32(e+bP+h<<3)))
	if o == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(o) {
		goto av
	}
	x = 1
	z = base.F64_reinterpret_i64(o)
I:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 1
	d = base.F64_add(g, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = d
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af != 72 {
		goto aw
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto J
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto J
	}
	i = base.I32_trunc_sat_f64_u(d)
ax:
	if 2147483646 < uint32(i) {
		goto K
	}
	if base.F64_ne(d, base.F64_convert_i32_u(i)) != 0 {
		goto K
	}
	g1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	ah = base.I32_trunc_sat_f64_u(g1)
	L = e + ah
	bU = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(bU) <= uint32(i) {
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if uint32(bV) <= uint32(i) {
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(L)+4))
	p = *(*int64)(unsafe.Add(a, uint32(e+bW+i<<3)))
	if p == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(p) {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = p
j:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aW
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = d2
	if base.I32_wrap_i64(aW) != 0 {
		goto az
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(ah)
	aX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aX
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d3
	Fn9424(m, b+1664, b+848, i)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
az:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = d5
k:
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = x
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	br = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	if x != 1 {
		goto aA
	}
	if aY != 1 {
		goto b
	}
	if base.F64_eq(z, br) != 0 {
		goto d
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(l1)
	ee = int64(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	g2 = *(*float64)(unsafe.Add(a, uint32(Y)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = g2
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 1
	D = *(*int32)(unsafe.Add(a, uint32(b)+1848))
	if D != 72 {
		goto aB
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto L
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto L
	}
	j = base.I32_trunc_sat_f64_u(d)
aC:
	if 2147483646 < uint32(j) {
		goto M
	}
	if base.F64_ne(d, base.F64_convert_i32_u(j)) != 0 {
		goto M
	}
	g3 = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	al = base.I32_trunc_sat_f64_u(g3)
	O = e + al
	b3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(b3) <= uint32(j) {
		goto l
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(b4) <= uint32(j) {
		goto l
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	q = *(*int64)(unsafe.Add(a, uint32(e+b5+j<<3)))
	if q == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(q) {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = q
m:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = a4
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eD
	if base.I32_wrap_i64(a4) != 0 {
		goto aE
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(al)
	a5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a5
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eE
	Fn9424(m, b+1584, b+496, j)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
aE:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eG
aF:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eI
	if base.F64_gt(g, float64(-1)) == 0 {
		goto N
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto N
	}
	k = base.I32_trunc_sat_f64_u(g)
aG:
	if 2147483646 < uint32(k) {
		goto O
	}
	if base.F64_ne(g, base.F64_convert_i32_u(k)) != 0 {
		goto O
	}
	g4 = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	ao = base.I32_trunc_sat_f64_u(g4)
	P = e + ao
	cd = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(cd) <= uint32(k) {
		goto n
	}
	ce = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(ce) <= uint32(k) {
		goto n
	}
	cf = *(*int32)(unsafe.Add(a, uint32(P)+4))
	r = *(*int64)(unsafe.Add(a, uint32(e+cf+k<<3)))
	if r == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(r) {
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = r
o:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = a7
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = eN
	if base.I32_wrap_i64(a7) != 0 {
		goto aI
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(ao)
	a8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a8
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eO
	Fn9424(m, b+1552, b+448, k)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
aI:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eQ
p:
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = d
	aq = *(*int32)(unsafe.Add(a, uint32(b)+1832))
	if aq != 72 {
		goto aJ
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto P
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto P
	}
	l = base.I32_trunc_sat_f64_u(d)
aK:
	if 2147483646 < uint32(l) {
		goto Q
	}
	if base.F64_ne(d, base.F64_convert_i32_u(l)) != 0 {
		goto Q
	}
	g5 = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	as = base.I32_trunc_sat_f64_u(g5)
	Q = e + as
	ci = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(ci) <= uint32(l) {
		goto q
	}
	cj = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(cj) <= uint32(l) {
		goto q
	}
	ck = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	s = *(*int64)(unsafe.Add(a, uint32(e+ck+l<<3)))
	if s == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(s) {
		goto aL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = s
r:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ba
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = e9
	if base.I32_wrap_i64(ba) != 0 {
		goto aM
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(as)
	bb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bb
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fa
	Fn9424(m, b+1504, b+336, l)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
aM:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fc
s:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = H
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = H
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fk
	Fn9933(m, b+3904, b+320, b+304, b+288, b+272, b+256)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bc
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fl
	if bc != 1 {
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 1
	g6 = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_add(g6, float64(1))
R:
	bi = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1768)))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+1736))
	if cy != 1 {
		goto aO
	}
	S = base.I32_wrap_i64(bi)
	if S == 72 {
		goto aP
	}
	if S == 81 {
		goto aQ
	}
	if S != 0 {
		goto aR
	}
	Fn10017(m, 42, 96824)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dk
	bJ = Fn10149(m, b+1136, b+1120)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if 0 < bJ {
		goto ap
	}
	goto F
ar:
	if aR == 1 {
		aa = b + 1808
		goto aS
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = du
	Fn9067(m, b+3904, b+1104)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aa = b + 3904
aS:
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 1
	gX = *(*float64)(unsafe.Add(a, uint32(aa)))
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_add(gX, float64(-1))
	goto as
e:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	g0 = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	x = dL
	z = g0
	goto I
h:
	dH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dK
	Fn9878(m, b+3904, b+1024, b+1008)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto e
at:
	if ab&-129 != 67 {
		goto h
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	if dC != 1 {
		goto h
	}
	dD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dG
	Fn9060(m, b+3904, b+1056, b+1040)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto e
G:
	if base.F64_gt(y, float64(0)) != 0 {
		goto aT
	}
	ac = 0
aU:
	h = ac
	goto au
aT:
	ac = -1
	goto aU
H:
	dy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dB
	Fn9878(m, b+3904, b+992, b+976)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto e
c:
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(ad)
	aU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aU
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dx
	Fn9424(m, b+3904, b+960, h)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto e
av:
	if o&4398046511104 == 0 {
		goto aV
	}
	ae = b + 3904
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
	dw = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	gZ = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	U = dw
	bq = gZ
aW:
	if base.I32_wrap_i64(U) != 0 {
		x = U
		z = bq
		goto I
	}
	goto c
aV:
	U = int64(uint64(o)>>43) & 255
	bq = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto aW
i:
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = aV
	goto j
aw:
	if af&-129 != 67 {
		goto aX
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dT
	Fn9060(m, b+3904, b+912, b+896)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dV
	goto k
J:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aY
	}
	ag = 0
aZ:
	i = ag
	goto ax
aY:
	ag = -1
	goto aZ
K:
	dM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dP
	Fn9878(m, b+1680, b+880, b+864)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto k
ay:
	if p&4398046511104 != 0 {
		ai = b + 3904
		*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ai))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto j
aX:
	dW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dZ
	Fn9878(m, b+3904, b+944, b+928)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = d1
	goto k
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = d
	au = *(*int32)(unsafe.Add(a, uint32(b)+1848))
	if au != 72 {
		goto a0
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto S
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto S
	}
	n = base.I32_trunc_sat_f64_u(d)
a1:
	if 2147483646 < uint32(n) {
		goto T
	}
	if base.F64_ne(d, base.F64_convert_i32_u(n)) != 0 {
		goto T
	}
	g7 = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	aw = base.I32_trunc_sat_f64_u(g7)
	R = e + aw
	cr = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(cr) <= uint32(n) {
		goto t
	}
	cs = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(cs) <= uint32(n) {
		goto t
	}
	ct = *(*int32)(unsafe.Add(a, uint32(R)+4))
	t = *(*int64)(unsafe.Add(a, uint32(e+ct+n<<3)))
	if t == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(t) {
		goto a2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = t
u:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bg
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fG
	if base.I32_wrap_i64(bg) != 0 {
		goto a3
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(aw)
	bh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bh
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fH
	Fn9424(m, b+1616, b+672, n)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
a3:
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fJ
v:
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fL
	goto R
aA:
	aj = base.I32_wrap_i64(aY)
	N = base.I32_wrap_i64(x)
	if N&-129 != 67 {
		goto a4
	}
	if aj&-129 == 67 {
		goto a5
	}
a4:
	if N != aj {
		goto b
	}
	if N != 4 {
		goto a6
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d9
	b1 = Fn10146(m, b+832, b+816)
	a = m.M
	if b1 == 0 {
		goto d
	}
	goto b
a6:
	if base.I32_trunc_sat_f64_u(z) == base.I32_trunc_sat_f64_u(br) {
		goto d
	}
	goto b
a5:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ed
	b2 = Fn10130(m, b+800, b+784)
	a = m.M
	if b2 == 0 {
		goto b
	}
	goto d
l:
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = a3
	goto m
a7:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eA
	Fn9878(m, b+3904, b+624, b+608)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eC
	goto p
U:
	er = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eu
	Fn9060(m, b+3904, b+560, b+544)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ew
	goto p
a8:
	en = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eq
	Fn9878(m, b+3904, b+656, b+640)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = a1
	if D&-129 != 67 {
		goto a7
	}
	goto U
M:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = em
	Fn9878(m, b+1600, b+528, b+512)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto aF
aB:
	b6 = base.B2i32(D&-129 != 67)
	if D&-129 != 67 {
		goto a8
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ei
	Fn9060(m, b+3904, b+592, b+576)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aZ
	goto U
L:
	if base.F64_gt(d, float64(0)) != 0 {
		goto a9
	}
	ak = 0
ba:
	j = ak
	goto aC
a9:
	ak = -1
	goto ba
aD:
	if q&4398046511104 != 0 {
		am = b + 3904
		*(*int64)(unsafe.Add(a, uint32(am)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto m
N:
	if base.F64_gt(g, float64(0)) != 0 {
		goto bb
	}
	an = 0
bc:
	k = an
	goto aG
bb:
	an = -1
	goto bc
n:
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = a6
	goto o
O:
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eM
	Fn9878(m, b+1568, b+480, b+464)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto p
aH:
	if r&4398046511104 != 0 {
		ap = b + 3904
		*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ap))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto o
q:
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = a9
	goto r
aJ:
	if aq&-129 != 67 {
		goto bd
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e0
	Fn9060(m, b+3904, b+400, b+384)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = e2
	goto s
P:
	if base.F64_gt(d, float64(0)) != 0 {
		goto be
	}
	ar = 0
bf:
	l = ar
	goto aK
be:
	ar = -1
	goto bf
Q:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eW
	Fn9878(m, b+1520, b+368, b+352)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto s
aL:
	if s&4398046511104 != 0 {
		at = b + 3904
		*(*int64)(unsafe.Add(a, uint32(at)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(at))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto r
bd:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e6
	Fn9878(m, b+3904, b+432, b+416)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = e8
	goto s
aN:
	bd = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bd
	be = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = be
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = be
	Fn9558(m, b+3904, b+240, b+224)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fp
	goto R
t:
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = bf
	goto u
a0:
	if au&-129 != 67 {
		goto bg
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fx
	Fn9060(m, b+3904, b+736, b+720)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fz
	goto v
S:
	if base.F64_gt(d, float64(0)) != 0 {
		goto bh
	}
	av = 0
bi:
	n = av
	goto a1
bh:
	av = -1
	goto bi
T:
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ft
	Fn9878(m, b+1632, b+704, b+688)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto v
a2:
	if t&4398046511104 != 0 {
		ax = b + 3904
		*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ax))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto u
bg:
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fD
	Fn9878(m, b+3904, b+768, b+752)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fF
	goto v
f:
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gv
	hd = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	g = base.F64_add(hd, float64(1))
	goto an
aO:
	if bi == 0 {
		goto aq
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gp
	Fn9292(m, b+3904, b+208, b+192, b+176)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gr
	w = b + 1616
	goto f
aR:
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gg
	Fn9292(m, b+3904, b+64, b+48, b+32)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gi
	w = b + 1632
	goto f
aQ:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if f0 != 1 {
		goto bj
	}
	g9 = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	u = g9
bk:
	B = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	if base.F64_gt(B, float64(-1)) == 0 {
		goto V
	}
	if base.F64_lt(B, float64(4.294967296e+09)) == 0 {
		goto V
	}
	F = base.I32_trunc_sat_f64_u(B)
bl:
	if base.F64_ne(B, base.F64_convert_i32_u(F)) != 0 {
		goto W
	}
	hb = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	aA = e + base.I32_trunc_sat_f64_u(hb)
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if aB != -1 {
		aI = aB
		goto bm
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f6
	T = b + 144
	cD = 0
	cE = m.G0
	v = cE - 16
	m.G0 = v
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	hc = *(*float64)(unsafe.Add(a, uint32(T)))
	aD = aC + base.I32_trunc_sat_f64_u(hc)
	cF = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(cF-cG+aC)))
	if cH&2147483647 == 2147483646 {
		aH = cD
		goto bn
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(T)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(v))) = f8
	aE = Fn9061(m, v)
	a = m.M
	aF = 0
	if aF < aE {
		goto bo
	}
	aG = aF
bp:
	aH = aG
bn:
	m.G0 = v + 16
	aI = aH
bm:
	if uint32(aI) <= uint32(F) {
		goto W
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto bq
	}
	aK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
br:
	*(*uint8)(unsafe.Add(a, uint32(e+cI+F)+4)) = uint8(aK)
W:
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ga
	w = b + 1632
	goto f
aP:
	g8 = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	A = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	if base.F64_gt(A, float64(-1)) == 0 {
		goto X
	}
	if base.F64_lt(A, float64(4.294967296e+09)) == 0 {
		goto X
	}
	E = base.I32_trunc_sat_f64_u(A)
bs:
	if 2147483646 < uint32(E) {
		goto Y
	}
	if base.F64_ne(A, base.F64_convert_i32_u(E)) != 0 {
		goto Y
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fN
	Fn10112(m, base.I32_trunc_sat_f64_u(g8), E, b+80)
	a = m.M
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fP
bt:
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fZ
	w = b + 1632
	goto f
X:
	if base.F64_gt(A, float64(0)) != 0 {
		goto bu
	}
	ay = 0
bv:
	E = ay
	goto bs
bu:
	ay = -1
	goto bv
Y:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fV
	Fn9292(m, b+3904, b+128, b+112, b+96)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fX
	goto bt
bj:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+1672))
	if cB != 1 {
		goto bw
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = f2
bx:
	ha = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	u = ha
	goto bk
bw:
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f4
	Fn9062(m, b+3904, b+160)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto bx
V:
	if base.F64_gt(B, float64(0)) != 0 {
		goto by
	}
	az = 0
bz:
	F = az
	goto bl
by:
	az = -1
	goto bz
bo:
	aG = aE
	goto bp
bq:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		aJ = 0
		goto bA
	}
	bs = float64(4.294967296e+09)
	V = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), bs)), u)
	if base.F64_lt(V, float64(0)) != 0 {
		goto bB
	}
	bt = V
bC:
	aJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bt))
bA:
	aK = aJ
	goto br
bB:
	bt = base.F64_add(V, bs)
	goto bC
B:
	if base.F64_gt(f, float64(0)) != 0 {
		goto bD
	}
	aL = 0
bE:
	G = aL
	goto aj
bD:
	aL = -1
	goto bE
C:
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gJ
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bk
	Fn9292(m, b+1712, b+1248, b+1232, b+1216)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto D
	goto D
}
func Fn8549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var aX, b, aY, aZ, D, E, a0, a1, a2, j, a3, a4, a5, a6, a7, a8 int32
	var a9, F, ba, bb, bc, bd, be, bf, bg, l, bh, G, bi, o, H, d int32
	var bj, I, bk, bl, bm, bn, k, bo, bp, bq, br, bs, bt, bu, J, h int32
	var K, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, p, bF, bG, bH, bI int32
	var bJ, bK, L, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var c, b6, b7, b8, b9, ca, cb, cc, cd, q, ce, cf, cg, ch, f, ci int64
	var cj, ck, cl, cm, cn, co, cp, cq, cr, N, O, cs, ct, cu, cv, cw int64
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, r, cG, P, cH, cI, cJ, cK int64
	var cL, cM, cN, cO, cP, cQ, cR, cS, s, cT, cU, cV, cW, cX, cY, cZ int64
	var e, c0, c1, c2, c3, c4, c5, c6, Q, c7, c8, c9, da, db, dc, dd int64
	var de, t, df, R, dg, dh, di, dj, dk, dl, dm, dn, do, n, dp, dq int64
	var dr, ds, dt, du, dv, dw, dx, dy, dz, S, dA, dB, dC, dD, dE, dF int64
	var dG, dH, dI, dJ, dK, dL, dM, dN, dO, u, dP, T, dQ, dR, dS, dT int64
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9 int64
	var ea, eb, U, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo int64
	var V, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, W, eB, eC int64
	var eD, eE, X, eF, eG, eH, eI, eJ, Y, Z, aa, eK, eL, eM, eN, eO int64
	var eP, eQ, eR, ab, eS, eT, eU, eV, eW, ac, ad, ae, eX, eY, eZ, e0 int64
	var e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, af, ff int64
	var ag, ah, fg, fh, fi, fj, fk, fl, ai, aj, fm, fn, v, fo, ak, fp int64
	var fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, al, fB, fC, fD, fE int64
	var fF, am, an, ao, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR int64
	var fS, w, fT, ap, fU, fV, fW, fX, fY, aq, ar, as, fZ, f0, f1, f2 int64
	var f3, f4, f5, f6, at, f7, f8, f9, ga, gb, au, av, aw, gc, gd, ge int64
	var gf, gg, gh, ax, ay, gi, gj, gk, gl, gm, gn, x, y, gp, gq, gr int64
	var gs, gt, gu, gv, gw, gx, gy, z, gz, az, gA, gB, gC, gD, gE, gF int64
	var gG, gH, gI, gJ, gK, gL, aA, aB, gM, gN, aC, aD, gO, gP, aE, aF int64
	var gQ, gR, aG, aH, gS, gT, aI, gU, gV, gW, gX, gY, aJ, aK, aL, gZ int64
	var g0, g1, g2, g3, aM, g4, aN, g5 int64
	var g6, g, g7, g8, g9, ha, A, hb, i, aO, aP, hc, hd, B, aQ, he float64
	var hf, hg, hh, hi, hj, hk, aR, aS, hl, hm, hn, ho, hp, hq, hr, hs float64
	var ht, C, hu, aT, aU, aV, hv, hw, hx, hy, aW, hz, hA float64
	_, _, _ = a9, bn, bo
	aX = m.G0
	b = aX - 4208
	m.G0 = b
	if 33030144 <= uint32(b+2144) {
		goto q
	}
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aY-(b+2144)) < 131073 {
		goto q
	}
	Fn8678(m, b+2144)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
q:
	c = 0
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
	b6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = c
	cc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cd
	q = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if q == c {
		goto r
	}
	g6 = *(*float64)(unsafe.Add(a, uint32(l5)))
	D = base.I32_trunc_sat_f64_u(g6)
	if q != 7 {
		goto I
	}
	if D == 0 {
		goto r
	}
I:
	if base.I32_wrap_i64(q) != 72 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 1
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = *(*int32)(unsafe.Add(a, uint32(E+D)))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(a0)
	j = E
K:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ch
	f = 7
	g = float64(0)
b:
	ci = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if ci != 1 {
		goto s
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if cj != 1 {
		goto s
	}
	g7 = *(*float64)(unsafe.Add(a, uint32(l6)))
	g8 = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	if base.F64_ge(g7, g8) != 0 {
		goto t
	}
L:
	s = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	a9 = base.B2i32(s != 195)
	if s != 195 {
		goto e
	}
	cT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if cT != 1 {
		goto e
	}
	A = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.F64_ge(A, float64(0)) == 0 {
		goto e
	}
	hb = *(*float64)(unsafe.Add(a, uint32(l5)))
	F = j + base.I32_trunc_sat_f64_u(hb)
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	if base.F64_lt(A, base.F64_convert_i32_s(ba)) == 0 {
		goto e
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(F+base.I32_trunc_sat_f64_u(A))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(bb)
M:
	i = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	e = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	c0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = e
	c3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c6
	Fn8550(m, b+4192, b+1376, b+1360, b+1344, b+1328)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if 1 < uint64(Q+-1) {
		goto N
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) == 1 {
		goto u
	}
v:
	bn = base.B2i32(e != 1)
	if e != 1 {
		goto O
	}
	if base.F64_eq(i, float64(92)) != 0 {
		goto w
	}
	if base.F64_eq(i, float64(8232)) != 0 {
		goto f
	}
	if base.F64_eq(i, float64(8233)) != 0 {
		goto f
	}
	if base.F64_eq(i, float64(10)) != 0 {
		goto g
	}
	if base.F64_eq(i, float64(13)) != 0 {
		goto g
	}
x:
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	if aI == 1 {
		aJ = aI
		goto P
	}
	gU = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gV
	Fn9067(m, b+4192, b+1104)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = gX
	gY = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	aJ = gY
P:
	if base.I32_wrap_i64(aJ) != 4 {
		goto Q
	}
	aK = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aK
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aL
	Fn9085(m, b+1712, b+1088)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = g2
	Fn9070(m, b+4192, 0, b+1072, b+1056)
	a = m.M
	b4 = m.ExcPending
	if b4 == 0 {
		g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
		*(*int64)(unsafe.Add(a, uint32(l6)+8)) = g3
		aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
		*(*int64)(unsafe.Add(a, uint32(l6))) = aM
		*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aM
		g4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+2040)) = g4
		goto b
	}
a:
	return
r:
	Fn10017(m, 42, 96968)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	ce = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cf
	Fn9872(m, b+2032, b+1664)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	j = a2
	goto K
c:
	do = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = do
	n = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = n
	dp = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = dq
	B = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	if n&-129 != 67 {
		goto R
	}
	l = -32
S:
	bh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[25])))
	if bh != base.I32_trunc_sat_f64_u(B) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[26]))) = 0
T:
	G = l + 4
	if G != 0 {
		l = G
		goto S
	}
R:
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = g
	dr = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	if 1 < uint64(f+-1) {
		goto U
	}
	aQ = float64(0)
	o = base.F64_gt(g, aQ) | base.F64_lt(g, aQ)
y:
	H = 6
	Fn9120(m, b+1936, H)
	a = m.M
	he = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	d = j + base.I32_trunc_sat_f64_u(he)
	hf = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = hf
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = B
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(dx)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(f)
	hg = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = hg
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(dy)
	hh = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = hh
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(dz)
	bj = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(bj)
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = base.F64_convert_i32_s(o)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(H)
	I = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	if I != 0 {
		goto V
	}
	bk = Fn10115(m, 126136)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(bk)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = S
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dC
	Fn9394(m, b+4192, b+1168, 2103288, b+1152)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
W:
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bm == 0 {
		goto X
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dG
	Fn10004(m, l0, b+1136, b+1120)
	a = m.M
Y:
	m.G0 = b + 4208
	return
t:
	co = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cr
	Fn10157(m, b+2016, b+1616, 125824, 2696280)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = N
	cs = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	ct = *(*int64)(unsafe.Add(a, uint32(l9)))
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cs
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cz
	Fn9933(m, b+4192, b+1600, b+1584, b+1568, b+1552, b+1536)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cF
	Fn9874(m, b+4192, b+1520, b+1504, b+1488)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = r
	cG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cG
	P = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	if P&4294967167 != 67 {
		goto Z
	}
	if r&4294967167 != 67 {
		goto j
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cK
	Fn10122(m, b+4192, b+1440, b+1424)
	a = m.M
	cL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cM
	goto c
s:
	ck = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cn
	a3 = Fn10149(m, b+1648, b+1632)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if 1 < uint32(a3) {
		goto L
	}
	goto t
j:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cQ
	Fn9559(m, b+4192, b+1472, b+1456)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cS
	goto c
Z:
	if P != 1 {
		goto j
	}
	if r != 1 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 1
	g9 = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	ha = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_add(g9, ha)
	goto c
e:
	cU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cX
	Fn9869(m, b+4192, b+1408, b+1392)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cZ
	goto M
u:
	c9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = de
	Fn9874(m, b+4192, b+1296, b+1280, b+1264)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = t
	df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = df
	R = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	if R&4294967167 != 67 {
		goto aa
	}
	if t&4294967167 != 67 {
		goto k
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dj
	Fn10122(m, b+2016, b+1216, b+1200)
	a = m.M
	goto c
N:
	if Q == 0 {
		goto v
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c8
	be = Fn10003(m, b+1312)
	a = m.M
	if be == 0 {
		goto v
	}
	goto u
k:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dn
	Fn9559(m, b+2016, b+1248, b+1232)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto c
aa:
	if R != 1 {
		goto k
	}
	if t != 1 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 1
	hc = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	hd = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_add(hc, hd)
	goto c
U:
	if base.B2i32(f == 0) != 0 {
		o = 0
		goto y
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dw
	bi = Fn10003(m, b+1184)
	a = m.M
	o = bi
	goto y
V:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(I)
	goto W
X:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dI
	goto Y
z:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if aB == 0 {
		goto A
	}
	if aB != 7 {
		goto ab
	}
	hz = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	if base.I32_trunc_sat_f64_u(hz) == 0 {
		goto A
	}
ab:
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gN
	Fn10157(m, b+4192, b+32, 125312, 2696928)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aD
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(l6))) = aD
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gP
	Fn10157(m, b+4192, b+16, 125880, 2697000)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aF
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(l7))) = aF
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b))) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gR
	Fn10157(m, b+4192, b, 125896, 2697072)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aH
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(l8))) = aH
	gS = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gT
	f = aA
	g = aW
	goto b
h:
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gy
	Fn10157(m, b+4192, b+144, 125872, 2696856)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = z
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gz
	az = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	if az&4294967167 != 67 {
		goto ac
	}
	if z&4294967167 != 67 {
		goto l
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gD
	Fn10122(m, b+2000, b+96, b+80)
	a = m.M
B:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gL
	aA = f
	aW = g
	goto z
g:
	e7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = e8
	bD = Fn10129(m, b+1040, 125840, 8)
	a = m.M
	if bD == 0 {
		goto ad
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fe
	Fn9874(m, b+4192, b+1024, b+1008, b+992)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = af
	ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ff
	p = base.I32_wrap_i64(af)
	if p < 6 {
		goto m
	}
	hq = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	if base.B2i32(p == 7)&base.B2i32(base.I32_trunc_sat_f64_u(hq) == 0) != 0 {
		goto m
	}
	if p|128 == 195 {
		goto m
	}
	ag = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ag
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ah
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ah
	Fn9293(m, b+4192, b+976, b+960)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = fj
ae:
	ai = 4681420894151639040
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ai
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aj
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aj
	Fn9233(m, b+4192, b+944, b+928)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = v
	fo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fo
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	if ak&4294967167 != 67 {
		goto af
	}
	if v&4294967167 != 67 {
		goto n
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fs
	Fn10122(m, b+1968, b+880, b+864)
	a = m.M
C:
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = fA
	al = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	if al == 1 {
		am = al
		goto ag
	}
	fB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fC
	Fn9067(m, b+4192, b+848)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = fE
	fF = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	am = fF
ag:
	if base.I32_wrap_i64(am) != 4 {
		goto ah
	}
	an = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = an
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ao
	Fn9085(m, b+1808, b+832)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fJ
	Fn9070(m, b+4192, 0, b+816, b+800)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = fL
ai:
	fM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fN
	if e != 1 {
		goto aj
	}
	if base.F64_eq(i, float64(13)) != 0 {
		goto D
	}
d:
	at = int64(*(*uint32)(unsafe.Add(a, uint32(l8)+8)))
	if at == 1 {
		au = at
		goto ak
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f8
	Fn9067(m, b+4192, b+688)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(l8))) = ga
	gb = int64(*(*uint32)(unsafe.Add(a, uint32(l8)+8)))
	au = gb
ak:
	if base.I32_wrap_i64(au) != 4 {
		goto al
	}
	av = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = av
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aw
	Fn9085(m, b+1744, b+672)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gf
	Fn9070(m, b+4192, 0, b+656, b+640)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(l8))) = gh
am:
	ax = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l7))) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = ay
	gi = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ay
	goto b
E:
	if base.I32_wrap_i64(e) != 1 {
		goto an
	}
	if k == 10 {
		goto g
	}
an:
	if base.I32_wrap_i64(e) != 1 {
		goto x
	}
	if k != 13 {
		goto x
	}
	goto g
f:
	X = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	if X == 1 {
		Y = X
		goto ao
	}
	eF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eG
	Fn9067(m, b+4192, b+528)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = eI
	eJ = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	Y = eJ
ao:
	if base.I32_wrap_i64(Y) != 4 {
		goto ap
	}
	Z = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = Z
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aa
	Fn9085(m, b+1904, b+512)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eN
	Fn9070(m, b+4192, 0, b+496, b+480)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = eP
aq:
	eQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = eR
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(l8)+8)))
	if ab == 1 {
		ac = ab
		goto ar
	}
	eS = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eT
	Fn9067(m, b+4192, b+464)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(l8))) = eV
	eW = int64(*(*uint32)(unsafe.Add(a, uint32(l8)+8)))
	ac = eW
ar:
	if base.I32_wrap_i64(ac) != 4 {
		goto as
	}
	ad = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ae
	Fn9085(m, b+1872, b+448)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e0
	Fn9070(m, b+4192, 0, b+432, b+416)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(l8))) = e2
at:
	e3 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l7))) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = e6
	goto b
F:
	if base.I32_wrap_i64(e) != 1 {
		goto au
	}
	if k == 8232 {
		goto f
	}
au:
	if base.I32_wrap_i64(e) != 1 {
		goto E
	}
	if k != 8233 {
		goto E
	}
	goto f
w:
	dJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dO
	Fn9874(m, b+4192, b+400, b+384, b+368)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = u
	dP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = dP
	T = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	if T&4294967167 != 67 {
		goto av
	}
	if u&4294967167 != 67 {
		goto o
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dT
	Fn10122(m, b+2016, b+320, b+304)
	a = m.M
G:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eb
	br = Fn10129(m, b+288, 125840, 8)
	a = m.M
	U = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_s(br)
	ec = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = U
	el = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = em
	Fn8551(m, b+1984, l1, b+272, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eo
	Fn10157(m, b+4192, b+176, 125872, 2696784)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = V
	ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ep
	if base.I32_wrap_i64(V) != 7 {
		goto h
	}
	hk = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	if base.I32_trunc_sat_f64_u(hk) != 0 {
		goto h
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = f
	if 1 < uint64(f+-1) {
		goto aw
	}
	aR = float64(0)
	if base.F64_gt(g, aR)|base.F64_lt(g, aR) != 1 {
		goto p
	}
	goto h
O:
	k = base.I32_trunc_sat_f64_u(i)
	bo = base.B2i32(base.I32_wrap_i64(e) != 1)
	if base.I32_wrap_i64(e) != 1 {
		goto F
	}
	if k != 92 {
		goto F
	}
	goto w
o:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dX
	Fn9559(m, b+4192, b+352, b+336)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = dZ
	goto G
av:
	if T != 1 {
		goto o
	}
	if u != 1 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 1
	hi = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	hj = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_add(hi, hj)
	goto G
p:
	es = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ex
	J = 3
	Fn9120(m, b+1952, J)
	a = m.M
	aS = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	h = j + base.I32_trunc_sat_f64_u(aS)
	hl = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = hl
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(ey)
	hm = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = hm
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(ez)
	hn = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = hn
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(eA)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(J)
	K = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	if K != 0 {
		goto ax
	}
	bv = Fn10115(m, 126040)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(bv)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eD
	Fn9394(m, b+4192, b+64, 2103216, b+48)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
ay:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	aA = eE
	aW = aS
	goto z
aw:
	if f == 0 {
		goto p
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = er
	bu = Fn10003(m, b+160)
	a = m.M
	if bu != 0 {
		goto h
	}
	goto p
ax:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(K)
	goto ay
ap:
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 1
	ho = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(l6))) = base.F64_add(ho, float64(1))
	goto aq
as:
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = 1
	hp = *(*float64)(unsafe.Add(a, uint32(l8)))
	*(*float64)(unsafe.Add(a, uint32(l8))) = base.F64_add(hp, float64(1))
	goto at
ad:
	gk = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gn
	Fn10157(m, b+4192, b+624, 125824, 2697144)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = x
	gp = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gw
	Fn9933(m, b+4192, b+608, b+592, b+576, b+560, b+544)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto b
m:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = fl
	goto ae
n:
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fw
	Fn9559(m, b+4192, b+912, b+896)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fy
	goto C
af:
	if ak != 1 {
		goto n
	}
	if v != 1 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 1
	hr = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	hs = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_add(hr, hs)
	goto C
ah:
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 1
	ht = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(l6))) = base.F64_add(ht, float64(1))
	goto ai
D:
	if s != 195 {
		goto i
	}
	fO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if fO != 1 {
		goto i
	}
	C = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.F64_ge(C, float64(0)) == 0 {
		goto i
	}
	hu = *(*float64)(unsafe.Add(a, uint32(l5)))
	L = j + base.I32_trunc_sat_f64_u(hu)
	bL = *(*int32)(unsafe.Add(a, uint32(L)))
	if base.F64_lt(C, base.F64_convert_i32_s(bL)) == 0 {
		goto i
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(L+base.I32_trunc_sat_f64_u(C))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 1
	aT = base.F64_convert_i32_u(bM)
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = aT
	aV = aT
az:
	if base.F64_eq(aV, float64(10)) != 0 {
		goto H
	}
	goto d
aj:
	if base.I32_wrap_i64(e) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(i) != 13 {
		goto d
	}
	goto D
H:
	ap = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	if ap == 1 {
		aq = ap
		goto aA
	}
	fU = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fV
	Fn9067(m, b+4192, b+752)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = fX
	fY = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	aq = fY
aA:
	if base.I32_wrap_i64(aq) != 4 {
		goto aB
	}
	ar = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ar
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = as
	Fn9085(m, b+1776, b+736)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = f2
	Fn9070(m, b+4192, 0, b+720, b+704)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = f4
aC:
	f5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = f6
	goto d
aD:
	if base.I32_wrap_i64(w) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(aU) != 10 {
		goto d
	}
	goto H
i:
	fP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fS
	Fn9869(m, b+4192, b+784, b+768)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = w
	fT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fT
	aU = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	if w != 1 {
		goto aD
	}
	aV = aU
	goto az
aB:
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 1
	hv = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(l6))) = base.F64_add(hv, float64(1))
	goto aC
al:
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = 1
	hw = *(*float64)(unsafe.Add(a, uint32(l8)))
	*(*float64)(unsafe.Add(a, uint32(l8))) = base.F64_add(hw, float64(1))
	goto am
l:
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gH
	Fn9559(m, b+4192, b+128, b+112)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gJ
	goto B
ac:
	if az != 1 {
		goto l
	}
	if z != 1 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 1
	hx = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	hy = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_add(hx, hy)
	goto B
A:
	Fn10017(m, 42, 96968)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	hA = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(l6))) = base.F64_add(hA, float64(1))
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aN
	g5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = g5
	goto b
}
func Fn9668(m *base.Module, l0 int32) {
	a := m.M
	var b7, b, b8, b9, t, c, z, V, W, X, Y, f, ca, Z, cb, cc int32
	var cd, aa, v, w, ab, ce, cf, e, cg, ac, ch, ci, A, cj, ad, B int32
	var ck, cl, cm, ae, cn, co, af, ag, C, cp, cq, cr, ah, cs, ct, cu int32
	var cv, cw, cx, cy, cz, ai, cA, aj, D, cB, cC, cD, ak, cE, cF, cG int32
	var al, am, E, cH, cI, cJ, an, cK, cL, cM, cN, cO, cP, cQ, ao, F int32
	var cR, cS, cT, ap, cU, cV, cW, aq, ar, G, cX, cY, cZ, as, c0, c1 int32
	var c2, H, c3, at, I, c4, c5, c6, au, c7, c8, c9, av, aw, J, da int32
	var db, dc, ax, dd, de, df, dg, ay, dh, di, dj, dk, dl, az, K, dm int32
	var dn, do, aA, dp, dq, dr, aB, aC, L, ds, dt, du, aD, dv, dw, dx int32
	var dy, aE, dz, aF, aG, N, x, dA, dB, dC, dD, g, aH, dE, y int32
	var d, O, aI, dF, dG, dH, dI, dJ, dK, dL, dM, dN, aJ, dO, dP, dQ int64
	var dR, dS, dT, dU, P, dV, aK, aL, dW, dX, dY, dZ, h, aM, aN, d0 int64
	var d1, d2, d3, aO, aP, d4, aQ, d5, d6, d7, i, aR, aS, d8, d9, ea int64
	var eb, aT, aU, ec, ed, ee, ef, aV, aW, eg, aX, eh, ei, ej, ek, el int64
	var em, en, aY, eo, ep, eq, er, es, Q, et, eu, ev, ew, ex, j, aZ int64
	var a0, ey, ez, eA, eB, a1, a2, eC, eD, eE, eF, a3, a4, eG, a5, eH int64
	var eI, eJ, eK, eL, k, a6, a7, eM, eN, eO, eP, a8, a9, eQ, eR, eS int64
	var eT, ba, bb, eU, bc, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5 int64
	var e6, e7, bd, be, e8, e9, l, bf, fa, fb, bg, bh, bi, fc, fd, fe int64
	var ff, bj, bk, fg, bl, fh, fi, fj, fk, fl, n, bm, bn, fm, fn, fo int64
	var fp, bo, bp, fq, fr, fs, ft, bq, br, fu, bs, fv, fw, fx, fy, fz int64
	var fA, fB, bt, o, bu, bv, fC, fD, fE, fF, bw, bx, fG, fH, fI, fJ int64
	var by, bz, fK, bA, fL, fM, fN, fO, fP, p, bB, bC, fQ, fR, fS, fT int64
	var bD, bE, fU, fV, fW, fX, bF, bG, fY, bH, fZ, f0, f1, f2, f3, f4 int64
	var f5, f6, f7, f8, q, f9, ga, gb, gc, gd, ge, R, gf, gg, r, bI int64
	var bJ, gh, gi, gj, gk, bK, bL, gl, gm, gn, gp, bM, bN, gq, bO, gr int64
	var gs, gt, gu, gv, s, bP, bQ, gw, gx, gy, gz, bR, bS, gA, gB, gC int64
	var gD, bT, bU, gE, bV, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP int64
	var gQ, gR, gS, gT, gU, gV int64
	var gW, S, T, bW, bX, bY, gX, bZ, gY, gZ, g0, g1, b0, b1, b2, g2 float64
	var g3, U, b3, b4, g4, g5, g6, g7, g8, g9, u, b5, b6, ha, hb float64
	_ = cQ
	b7 = m.G0
	b = b7 - 3968
	m.G0 = b
	if 33030144 <= uint32(b+1904) {
		goto z
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(b8-(b+1904)) < 131073 {
		goto z
	}
	Fn8678(m, b+1904)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
z:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = d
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
	t = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	z = 2
	V = Fn10106(m, t, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+V))) = t
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(V)
	W = Fn10106(m, t, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+W))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(W)
	X = Fn10106(m, t, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+X))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(X)
	Y = 5
	Fn9120(m, b+1824, Y)
	a = m.M
	gW = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	f = c + base.I32_trunc_sat_f64_u(gW)
	ca = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ca)
	*(*int32)(unsafe.Add(a, uint32(f)+17)) = 33735619
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4697656523365548032
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 4697890719342264320
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = d
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	if Z != 0 {
		goto Q
	}
	cb = Fn10115(m, 1196792)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(cb)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aI
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dH
	Fn9394(m, b+3952, b+1200, 6331128, b+1184)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
R:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dJ
	cd = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	aa = 592
	S = float64(0)
S:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = S
	v = Fn10049(m, cd, 72)
	a = m.M
	w = c + v
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = v + 16
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = ab
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dN
	Fn10109(m, v, ab, b+1168)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(v)
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aJ
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dO
	Fn9495(m, b+1776, b+1152)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dS
	Fn9665(m, b+1808, b+1136, b+1120)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+1816))
	if e == 72 {
		goto T
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dU
	Fn9872(m, b+3952, b+1104)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = P
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dV
	T = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	if P != 1 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 2
	bW = float64(1)
	ac = base.F64_eq(T, bW)
	if ac != 0 {
		goto V
	}
	bX = float64(0)
W:
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = bX
	if ac != 0 {
		goto A
	}
d:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = Q
	et = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ev
	if 1 < uint64(Q+-1) {
		goto X
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	b2 = float64(0)
	if base.F64_gt(b1, b2)|base.F64_lt(b1, b2) == 1 {
		goto B
	}
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = -4616189618054758400
Y:
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e5
	Fn9643(m, b+3952, b+688, b+672)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = e7
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	if 1 < uint64(bd+-1) {
		goto Z
	}
	U = float64(0)
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	if base.F64_gt(b3, U)|base.F64_lt(b3, U) == 1 {
		goto D
	}
	q = 1
	u = U
b:
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = q
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gb
	Fn9643(m, b+3952, b+272, b+256)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ge
	R = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = R
	if 1 < uint64(R+-1) {
		goto aa
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	b6 = float64(0)
	if base.F64_gt(b5, b6)|base.F64_lt(b5, b6) == 1 {
		goto E
	}
e:
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gP
	Fn9643(m, b+3952, b+64, b+48)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	aE = aa + -1
	if aE != 0 {
		aa = aE
		S = base.F64_add(S, float64(1))
		goto S
	}
	dz = 3
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF<<1)+uint32(_consts[31]))))
	N = aF * 12
	x = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[32])))
	dA = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[33])))
	if uint32(dA) <= uint32(x) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[32]))) = x + aG
	dB = *(*int32)(unsafe.Add(a, _consts[34]))
	dC = 72
	*(*uint8)(unsafe.Add(a, uint32(dB+int32(uint32(x)>>4)))) = uint8(dC)
	g = x
ac:
	aH = 0
	dE = *(*int32)(unsafe.Add(a, _consts[0]))
	y = dE + g
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = dz
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gR
	Fn10109(m, g, 0, b+32)
	a = m.M
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gT
	Fn10109(m, g, 1, b+16)
	a = m.M
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b))) = gV
	Fn10109(m, g, 2, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(g)
	m.G0 = b + 3968
	return
a:
	return
Q:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(Z)
	goto R
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = b0
	goto d
f:
	af = *(*int32)(unsafe.Add(a, uint32(b)+1784))
	if af != 72 {
		goto ad
	}
	gZ = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	ag = base.I32_trunc_sat_f64_u(gZ)
	C = c + ag
	cp = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(cp) < 2 {
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(cq) <= 1 {
		goto g
	}
	cr = *(*int32)(unsafe.Add(a, uint32(C)+4))
	i = *(*int64)(unsafe.Add(a, uint32(c+cr)+8))
	if i == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(i) {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = i
h:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aW
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eg
	if base.I32_wrap_i64(aW) != 0 {
		goto af
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(ag)
	aX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aX
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eh
	Fn9424(m, b+1728, b+944, 1)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
af:
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ej
G:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+1752))
	if cv != 72 {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = 1
	g0 = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	cw = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(g0))))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_u(cw)
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = 4611686018427387904
	aY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = aY
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	if eo != aY {
		goto ai
	}
	g1 = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	ai = base.F64_lt(g1, float64(2))
aj:
	b0 = base.F64_convert_i32_u(ai)
	goto F
c:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aP
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = d4
	if base.I32_wrap_i64(aP) != 0 {
		goto ak
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(ad)
	aQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aQ
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d5
	Fn9424(m, b+1744, b+1024, 0)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
ak:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = d7
	goto f
i:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = aO
	goto c
al:
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aM
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aN
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aN
	Fn9878(m, b+3952, b+1088, b+1072)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = d3
	goto f
T:
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 2
	gX = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	A = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(gX))))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(A)
	cj = base.B2i32(A == 1)
	if A == 1 {
		goto am
	}
	bZ = float64(0)
an:
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = bZ
	if cj == 0 {
		goto d
	}
	gY = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	ad = base.I32_trunc_sat_f64_u(gY)
	B = c + ad
	ck = *(*int32)(unsafe.Add(a, uint32(B)))
	if ck == 0 {
		goto i
	}
	cl = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if cl == 0 {
		goto i
	}
	cm = *(*int32)(unsafe.Add(a, uint32(B)+4))
	h = *(*int64)(unsafe.Add(a, uint32(c+cm)))
	if h == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(h) {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = h
	goto c
A:
	if e&-129 != 67 {
		goto al
	}
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = aK
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aL
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aL
	Fn9060(m, b+3952, b+1056, b+1040)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = dZ
	goto f
U:
	if base.I32_wrap_i64(P) != 1 {
		b0 = float64(0)
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 2
	ch = base.B2i32(base.I32_trunc_sat_f64_u(T) == 1)
	if base.I32_trunc_sat_f64_u(T) == 1 {
		goto ap
	}
	bY = float64(0)
aq:
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = bY
	if ch == 0 {
		goto d
	}
	goto A
V:
	bX = bW
	goto W
ap:
	bY = float64(1)
	goto aq
am:
	bZ = float64(1)
	goto an
ao:
	if h&4398046511104 != 0 {
		ae = b + 3952
		*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto c
g:
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = aV
	goto h
ad:
	if af&-129 != 67 {
		goto ar
	}
	aR = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aR
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aS
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aS
	Fn9060(m, b+3952, b+976, b+960)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eb
	goto G
ae:
	if i&4398046511104 != 0 {
		ah = b + 3952
		*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto h
ar:
	aT = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aT
	aU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aU
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aU
	Fn9878(m, b+3952, b+1008, b+992)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ef
	goto G
ag:
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = el
	Fn9872(m, b+3952, b+928)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = en
	goto ah
ai:
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = es
	cy = Fn10149(m, b+912, b+896)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	ai = base.B2i32(cy == -1)
	goto aj
B:
	if e != 72 {
		goto as
	}
	g2 = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	aj = base.I32_trunc_sat_f64_u(g2)
	D = c + aj
	cB = *(*int32)(unsafe.Add(a, uint32(D)))
	if cB == 0 {
		goto j
	}
	cC = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if cC == 0 {
		goto j
	}
	cD = *(*int32)(unsafe.Add(a, uint32(D)+4))
	j = *(*int64)(unsafe.Add(a, uint32(c+cD)))
	if j == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(j) {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = j
k:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = a4
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eG
	if base.I32_wrap_i64(a4) != 0 {
		goto au
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(aj)
	a5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a5
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eH
	Fn9424(m, b+3952, b+800, 0)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eJ
au:
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = eL
H:
	al = *(*int32)(unsafe.Add(a, uint32(b)+1784))
	if al != 72 {
		goto av
	}
	g3 = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	am = base.I32_trunc_sat_f64_u(g3)
	E = c + am
	cH = *(*int32)(unsafe.Add(a, uint32(E)))
	if cH == 0 {
		goto l
	}
	cI = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if cI == 0 {
		goto l
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	k = *(*int64)(unsafe.Add(a, uint32(c+cJ)))
	if k == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(k) {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = k
m:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bb
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eU
	if base.I32_wrap_i64(bb) != 0 {
		goto ax
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(am)
	bc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bc
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eV
	Fn9424(m, b+3952, b+720, 0)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eX
ax:
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eZ
I:
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e1
	Fn9667(m, b+1792, b+704)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto Y
X:
	if Q == 0 {
		goto C
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ex
	cA = Fn10003(m, b+880)
	a = m.M
	if cA == 0 {
		goto C
	}
	goto B
j:
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = a3
	goto k
as:
	if e&-129 != 67 {
		goto ay
	}
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aZ
	a0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = a0
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a0
	Fn9060(m, b+3952, b+832, b+816)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = eB
	goto H
at:
	if j&4398046511104 != 0 {
		ak = b + 3952
		*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto k
ay:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = a1
	a2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = a2
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a2
	Fn9878(m, b+3952, b+864, b+848)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = eF
	goto H
l:
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = ba
	goto m
av:
	if al&-129 != 67 {
		goto az
	}
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = a6
	a7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = a7
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a7
	Fn9060(m, b+3952, b+752, b+736)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eP
	goto I
aw:
	if k&4398046511104 != 0 {
		an = b + 3952
		*(*int64)(unsafe.Add(a, uint32(an)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(an))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto m
az:
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = a8
	a9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = a9
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a9
	Fn9878(m, b+3952, b+784, b+768)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eT
	goto I
D:
	cQ = base.B2i32(e != 72)
	if e != 72 {
		goto aA
	}
	g4 = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	ao = base.I32_trunc_sat_f64_u(g4)
	F = c + ao
	cR = *(*int32)(unsafe.Add(a, uint32(F)))
	if cR == 0 {
		goto n
	}
	cS = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if cS == 0 {
		goto n
	}
	cT = *(*int32)(unsafe.Add(a, uint32(F)+4))
	l = *(*int64)(unsafe.Add(a, uint32(c+cT)))
	if l == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(l) {
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = l
o:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bk
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fg
	if base.I32_wrap_i64(bk) != 0 {
		goto aC
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(ao)
	bl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bl
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fh
	Fn9424(m, b+3952, b+576, 0)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fj
aC:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fl
J:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+1800))
	if aq != 72 {
		goto aD
	}
	g5 = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	ar = base.I32_trunc_sat_f64_u(g5)
	G = c + ar
	cX = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(cX) < 2 {
		goto p
	}
	cY = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(cY) <= 1 {
		goto p
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	n = *(*int64)(unsafe.Add(a, uint32(c+cZ)+8))
	if n == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(n) {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = n
q:
	br = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = br
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fu
	if base.I32_wrap_i64(br) != 0 {
		goto aF
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(ar)
	bs = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bs
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fv
	Fn9424(m, b+3952, b+496, 1)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fx
aF:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fz
K:
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fB
	bt = 1
	H = 0
	c3 = Fn10129(m, b+480, H, H)
	a = m.M
	if c3 == H {
		goto aG
	}
	q = bt
	u = float64(0)
	goto b
Z:
	be = 1
	b4 = float64(0)
	if bd == 0 {
		q = be
		u = b4
		goto b
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e9
	cP = Fn10003(m, b+656)
	a = m.M
	if cP == 0 {
		q = be
		u = b4
		goto b
	}
	goto D
n:
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = bj
	goto o
aA:
	if e&-129 != 67 {
		goto aH
	}
	bf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bf
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fb
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bf
	Fn9060(m, b+1792, b+608, b+592)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto J
aB:
	if l&4398046511104 != 0 {
		ap = b + 3952
		*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ap))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto o
aH:
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bh
	bi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bi
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bi
	Fn9878(m, b+3952, b+640, b+624)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ff
	goto J
p:
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = bq
	goto q
aD:
	if aq&-129 != 67 {
		goto aI
	}
	bm = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bm
	bn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bn
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bn
	Fn9060(m, b+3952, b+528, b+512)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fp
	goto K
aE:
	if n&4398046511104 != 0 {
		as = b + 3952
		*(*int64)(unsafe.Add(a, uint32(as)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(as))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto q
aI:
	bo = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bo
	bp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bp
	Fn9878(m, b+3952, b+560, b+544)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ft
	goto K
aG:
	if e != 72 {
		goto aJ
	}
	g6 = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	at = base.I32_trunc_sat_f64_u(g6)
	I = c + at
	c4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if c4 == 0 {
		goto r
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if c5 == 0 {
		goto r
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	o = *(*int64)(unsafe.Add(a, uint32(c+c6)))
	if o == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(o) {
		goto aK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = o
s:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bz
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fK
	if base.I32_wrap_i64(bz) != 0 {
		goto aL
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(at)
	bA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bA
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fL
	Fn9424(m, b+3952, b+400, 0)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fN
aL:
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fP
L:
	av = *(*int32)(unsafe.Add(a, uint32(b)+1784))
	if av != 72 {
		goto aM
	}
	g7 = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	aw = base.I32_trunc_sat_f64_u(g7)
	J = c + aw
	da = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(da) < 2 {
		goto t
	}
	db = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(db) <= 1 {
		goto t
	}
	dc = *(*int32)(unsafe.Add(a, uint32(J)+4))
	p = *(*int64)(unsafe.Add(a, uint32(c+dc)+8))
	if p == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(p) {
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = p
u:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bG
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fY
	if base.I32_wrap_i64(bG) != 0 {
		goto aO
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(aw)
	bH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bH
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fZ
	Fn9424(m, b+3952, b+320, 1)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = f1
aO:
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = f3
M:
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = 0
	dg = *(*int32)(unsafe.Add(a, uint32(b)+1752))
	if dg != 195 {
		goto N
	}
	g8 = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	ay = c + base.I32_trunc_sat_f64_u(g8)
	dh = *(*int32)(unsafe.Add(a, uint32(ay)))
	if dh < 1 {
		goto N
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+4)))
	q = bt
	u = base.F64_convert_i32_u(di)
	goto b
r:
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = by
	goto s
aJ:
	if e&-129 != 67 {
		goto aP
	}
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bu
	bv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bv
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bv
	Fn9060(m, b+3952, b+432, b+416)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fF
	goto L
aK:
	if o&4398046511104 != 0 {
		au = b + 3952
		*(*int64)(unsafe.Add(a, uint32(au)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(au))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto s
aP:
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bw
	bx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bx
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bx
	Fn9878(m, b+3952, b+464, b+448)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fJ
	goto L
t:
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = bF
	goto u
aM:
	if av&-129 != 67 {
		goto aQ
	}
	bB = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bB
	bC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bC
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bC
	Fn9060(m, b+3952, b+352, b+336)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fT
	goto M
aN:
	if p&4398046511104 != 0 {
		ax = b + 3952
		*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ax))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto u
aQ:
	bD = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bD
	bE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bE
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bE
	Fn9878(m, b+3952, b+384, b+368)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fX
	goto M
N:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f7
	Fn9869(m, b+3952, b+304, b+288)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	g9 = *(*float64)(unsafe.Add(a, uint32(b)+3952))
	q = f8
	u = g9
	goto b
E:
	if e != 72 {
		goto aR
	}
	ha = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	az = base.I32_trunc_sat_f64_u(ha)
	K = c + az
	dm = *(*int32)(unsafe.Add(a, uint32(K)))
	if dm == 0 {
		goto v
	}
	dn = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if dn == 0 {
		goto v
	}
	do = *(*int32)(unsafe.Add(a, uint32(K)+4))
	r = *(*int64)(unsafe.Add(a, uint32(c+do)))
	if r == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(r) {
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = r
w:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bN
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gq
	if base.I32_wrap_i64(bN) != 0 {
		goto aT
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(az)
	bO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bO
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gr
	Fn9424(m, b+3952, b+160, 0)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gt
aT:
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gv
O:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+1784))
	if aB != 72 {
		goto aU
	}
	hb = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	aC = base.I32_trunc_sat_f64_u(hb)
	L = c + aC
	ds = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(ds) < 3 {
		goto x
	}
	dt = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if uint32(dt) <= 2 {
		goto x
	}
	du = *(*int32)(unsafe.Add(a, uint32(L)+4))
	s = *(*int64)(unsafe.Add(a, uint32(c+du)+16))
	if s == 0 {
		goto x
	}
	if 18444492273895866367 < uint64(s) {
		goto aV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = s
y:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bU
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gE
	if base.I32_wrap_i64(bU) != 0 {
		goto aW
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(aC)
	bV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bV
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gF
	Fn9424(m, b+3952, b+80, 2)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gH
aW:
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gJ
P:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gL
	goto e
aa:
	if R == 0 {
		goto e
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gg
	dl = Fn10003(m, b+240)
	a = m.M
	if dl == 0 {
		goto e
	}
	goto E
v:
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = bM
	goto w
aR:
	if e&-129 != 67 {
		goto aX
	}
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bI
	bJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bJ
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bJ
	Fn9060(m, b+3952, b+192, b+176)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gk
	goto O
aS:
	if r&4398046511104 != 0 {
		aA = b + 3952
		*(*int64)(unsafe.Add(a, uint32(aA)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aA))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto w
aX:
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bK
	bL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bL
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bL
	Fn9878(m, b+3952, b+224, b+208)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gp
	goto O
x:
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = bT
	goto y
aU:
	if aB&-129 != 67 {
		goto aY
	}
	bP = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bP
	bQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bQ
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bQ
	Fn9060(m, b+3952, b+112, b+96)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gz
	goto P
aV:
	if s&4398046511104 != 0 {
		aD = b + 3952
		*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto y
aY:
	bR = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bR
	bS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bS
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bS
	Fn9878(m, b+3952, b+144, b+128)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gD
	goto P
ab:
	dD = Fn10019(m, aG, 72)
	a = m.M
	g = dD
	goto ac
}
func Fn10106(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, u, h, i, v, w, J, b, d, K, L, N, o, O, x, p int32
	var j, P, Q, y, R, S, T, U, z, A, q, k, V, W, X, B int32
	var Y, c, e, Z, aa, ab, r, ac, C, s, l, ad, ae, D, af, ag int32
	var ah, ai, f, E, F, n, G, aj, t, ak, al int32
	var am, an, H, ao, ap, aq, ar, I, as, at int64
	_, _, _, _, _, _, _ = L, R, U, aa, af, ai, al
	if l0 < l1 {
		goto g
	}
	g = l0
h:
	u = 4
	if u < g {
		goto i
	}
	h = u
j:
	if 134217729 <= g {
		goto k
	}
	i = h << 3
	v = i + 16
	if uint32(v) < 8193 {
		goto l
	}
	w = 72
	J = m.G0
	b = J - 32
	m.G0 = b
	d = v
b:
	K = *(*int32)(unsafe.Add(a, _consts[35]))
	if K != 0 {
		goto m
	}
	Fn10023(m)
	a = m.M
	goto b
g:
	g = l1
	goto h
i:
	h = g
	goto j
k:
	aj = m.G0
	t = aj - 16
	m.G0 = t
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(h)
	ak = *(*int32)(unsafe.Add(a, _consts[36]))
	al = Fn9991(m, ak, 33555137, t)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	n = F + f
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = h
	G = f + 16
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(n))) = l0
	if i == E {
		goto n
	}
	base.MemoryFill(m, F+G, int32(0), i)
n:
	return f
l:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+23)>>3))+uint32(_consts[37]))))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[31]))))
	q = z * 12
	k = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[32])))
	V = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[33])))
	if uint32(V) <= uint32(k) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[32]))) = k + A
	W = *(*int32)(unsafe.Add(a, _consts[34]))
	X = 72
	*(*uint8)(unsafe.Add(a, uint32(W+int32(uint32(k)>>4)))) = uint8(X)
	f = k
	goto a
p:
	f = y
	goto a
q:
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = S
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	ap = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(ap) >> 20)
	T = *(*int32)(unsafe.Add(a, _consts[36]))
	U = Fn9991(m, T, 33555012, b)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 32
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[32]))) = j + x
	Q = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(j)>>4)))) = uint8(w)
	y = j
	goto c
m:
	L = 0
	am = *(*int64)(unsafe.Add(a, _consts[40]))
	an = *(*int64)(unsafe.Add(a, _consts[41]))
	H = am + an
	ao = Fn10050(m)
	a = m.M
	if H < ao {
		goto s
	}
	*(*int64)(unsafe.Add(a, _consts[40])) = 0
	Fn10051(m, H)
	a = m.M
s:
	if !(uint32(d) < 8193) {
		N = Fn10052(m, d, w)
		a = m.M
		y = N
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+7)>>3))+uint32(_consts[37]))))
	O = Fn10048(m, o)
	a = m.M
	if O == 0 {
		goto q
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[31]))))
	p = o * 12
	j = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[32])))
	P = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[33])))
	if uint32(P) <= uint32(j) {
		d = x
		goto b
	}
	goto r
o:
	B = 72
	Y = m.G0
	c = Y - 32
	m.G0 = c
	e = A
d:
	Z = *(*int32)(unsafe.Add(a, _consts[35]))
	if Z != 0 {
		goto t
	}
	Fn10023(m)
	a = m.M
	goto d
u:
	f = D
	goto a
v:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ag
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	at = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(at) >> 20)
	ah = *(*int32)(unsafe.Add(a, _consts[36]))
	ai = Fn9991(m, ah, 33555012, c)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = c + 32
	goto u
f:
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[32]))) = l + C
	ae = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(l)>>4)))) = uint8(B)
	D = l
	goto e
t:
	aa = 0
	aq = *(*int64)(unsafe.Add(a, _consts[40]))
	ar = *(*int64)(unsafe.Add(a, _consts[41]))
	I = aq + ar
	as = Fn10050(m)
	a = m.M
	if I < as {
		goto w
	}
	*(*int64)(unsafe.Add(a, _consts[40])) = 0
	Fn10051(m, I)
	a = m.M
w:
	if !(uint32(e) < 8193) {
		ab = Fn10052(m, e, B)
		a = m.M
		D = ab
		goto e
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[37]))))
	ac = Fn10048(m, r)
	a = m.M
	if ac == 0 {
		goto v
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[31]))))
	s = r * 12
	l = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[32])))
	ad = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[33])))
	if uint32(ad) <= uint32(l) {
		e = C
		goto d
	}
	goto f
	goto f
}
