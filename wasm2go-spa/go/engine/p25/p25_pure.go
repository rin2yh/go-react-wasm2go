package p25

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p24"
	"unsafe"
)

func Fn125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, ca, cb, cc, cd, t, aa, ab, ce, cf, ac, ad, cg, ch, ci, ae int64
	var C, cj, ck, cl, cm, cn, D, af, co, cp, cq, cr, cs, ct, cu, cv int64
	var cw, ag, ah, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ int64
	var ai, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY int64
	var cZ, c0, c1, c2, c3, aj, ak, c4, c5, c6, c7, c8, c9, da, db, dc int64
	var dd, de, df, dg, dh, al, di, dj, dk, dl, dm, dn, do, dp, am, dq int64
	var dr, ds, dt, an, ao, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int64
	var dF, ap, dG, dH, dI, dJ, aq, ar, dK, dL, dM, dN, dO, dP, dQ, dR int64
	var dS, dT, as, at, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int64
	var d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int64
	var em, en, eo, au, av, ep, eq, er, es, et, eu, E, ev, ew, ex, ey int64
	var ez, F, eA, aw, ax, eB, eC, ay, az, eD, eE, aA, aB, aC, aD, eF int64
	var eG, aE, aF, eH, eI, G, eJ, eK, eL, eM, eN, H, eO, eP, eQ, eR int64
	var eS, I, eT, aG, aH, eU, eV, aI, eW, eX, aJ, eY, eZ, e0, e1, e2 int64
	var e3, e4, e5, aK, e6, e7, e8, e9, aL, aM, fa, fb, J, fc, fd, fe int64
	var ff, fg, aN, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, aO int64
	var aP int64
	var ft, b, fu, e, fv, fw, fx, aQ, fy, aR, aS, K, v, fz, fA, fB int32
	var fC, w, fD, fE, x, aT, aU, aV, aW, f, fF, aX, fG, fH, fI, fJ int32
	var fK, fL, fM, L, fN, fO, fP, aY, aZ, a0, fQ, fR, fS, a1, a2, a3 int32
	var fT, a4, a5, a6, fU, fV, fW, fX, fY, fZ, a7, a8, a9, f0, ba, bb int32
	var bc, f1, f2, bd, be, bf, f3, f4, bg, bh, bi, f5, bj, bk, f6, f7 int32
	var f8, bl, bm, bn, bo, f9, bp, bq, N, y, ga, gb, gc, gd, z, ge int32
	var gf, A, br, bs, bt, O, u, gg, gh, bu, gi, gj, gk, gl, gm, gn int32
	var gp, gq, gr, bv, bw, bx, gs, by, bz, bA, gt, gu, gv, gw, gx, gy int32
	var B, gz, gA, gB, gC, gD, gE, gF, gG, d, gH, gI, gJ, gK, gL, gM int32
	var gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, g, gX, gY, gZ, g0, g1 int32
	var g2 int32
	var g3, bB, g4, bC, bD, g5, h, bE, P, bF, g6, i, bG, Q, bH, j float64
	var bI, R, bJ, g7, k, bK, S, bL, l, bM, T, bN, n, bO, U, bP float64
	var o, bQ, V, bR, p, bS, W, bT, q, bU, X, bV, g8, bW, g9, ha float64
	var r, bX, Y, bY, s, bZ, Z, b0, hb, b1, b2, b3, hc, hd, b4, b5 float64
	var b6, b7, b8, he, hf, b9 float64
	c = 0
	ft = m.G0
	b = ft - 1776
	m.G0 = b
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
	ca = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cb
	Fn2612(m, b+1680, b+1440, 69488, 1422008)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cd
	g3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	e = base.I32_trunc_sat_f64_u(g3)
	t = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if t != 7 {
		goto e
	}
	if e != 0 {
		goto e
	}
	aa = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aa
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aa
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 2
	if e != 0 {
		goto l
	}
	bB = float64(1)
m:
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = bB
	if e != 0 {
		goto f
	}
	cg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ch
	Fn2612(m, b+1760, b+1408, 87856, 1422152)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ci
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 2
	g4 = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(ae) == 7) & base.B2i32(base.I32_trunc_sat_f64_u(g4) == 0))
f:
	C = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = C
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cj
	if 1 < uint64(C+-1) {
		goto n
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) == 1 {
		goto g
	}
b:
	cv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cw
	Fn2612(m, b+1760, b+1312, 88000, 1422296)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ag
	fM = Fn2593(m, b+1296, 92728, 6)
	a = m.M
	if fM == 0 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L != 9 {
		goto p
	}
	cx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cy
	Fn1099(m, b+1760, b+1264)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cA
q:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if cF == 1 {
		aY = b + 1648
		goto r
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cH
	Fn1001(m, b+1760, b+1248)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	aY = b + 1760
r:
	h = *(*float64)(unsafe.Add(a, uint32(aY)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto s
	}
	a0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
t:
	if a0&128 == 0 {
		goto u
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+1672))
	if fQ != 7 {
		goto v
	}
	g6 = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	if base.I32_trunc_sat_f64_u(g6) == 0 {
		goto w
	}
v:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cJ
	Fn2612(m, b+1760, b+1232, 109984, 1422440)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ai
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cK
	if ai == 1 {
		a1 = b + 1616
		goto x
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cM
	Fn1001(m, b+1760, b+1216)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	a1 = b + 1760
x:
	i = *(*float64)(unsafe.Add(a, uint32(a1)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto y
	}
	a3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
z:
	cN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if cN == 1 {
		a4 = l4
		goto A
	}
	cO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cP
	Fn1001(m, b+1744, b+1200)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	a4 = b + 1744
A:
	j = *(*float64)(unsafe.Add(a, uint32(a4)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	a6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_s(a6 | a3)
D:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cT
	if t != 7 {
		goto E
	}
	if e == 0 {
		goto F
	}
E:
	cU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cX
	Fn2612(m, b+1760, b+1184, 87840, 1422512)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cZ
	fV = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if fV == 0 {
		goto G
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c3
	Fn1531(m, b+1760, b+1168, 87840, b+1152, 1422584, 1)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ak
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(l5))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = 0
H:
	fX = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if fX != 7 {
		goto I
	}
	g7 = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(g7) == 0 {
		goto J
	}
I:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c7
	Fn2612(m, b+1760, b+1136, 88040, 1422656)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if da == 1 {
		a7 = b + 1632
		goto K
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dc
	Fn1001(m, b+1760, b+1120)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	a7 = b + 1760
K:
	k = *(*float64)(unsafe.Add(a, uint32(a7)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto L
	}
	a9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
M:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if dd == 1 {
		ba = b + 1616
		goto N
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = df
	Fn1001(m, b+1744, b+1104)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	ba = b + 1744
N:
	l = *(*float64)(unsafe.Add(a, uint32(ba)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto O
	}
	bc = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
P:
	dg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dh
	Fn2612(m, b+1760, b+1088, 88024, 1422728)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = al
	di = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = di
	if al == 1 {
		bd = b + 1600
		goto Q
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dk
	Fn1001(m, b+1760, b+1072)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	bd = b + 1760
Q:
	n = *(*float64)(unsafe.Add(a, uint32(bd)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto R
	}
	bf = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
S:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(bc | a9 | bf)
	dl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dm
	Fn2612(m, b+1584, b+1056, 87808, 1422800)
	a = m.M
	f3 = m.ExcPending
	if f3 == 0 {
		dn = *(*int64)(unsafe.Add(a, uint32(b)+1592))
		*(*int64)(unsafe.Add(a, uint32(l5)+8)) = dn
		do = *(*int64)(unsafe.Add(a, uint32(b)+1584))
		*(*int64)(unsafe.Add(a, uint32(l5))) = do
		goto H
	}
a:
	return
e:
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cf
	Fn2612(m, b+1648, b+1424, 87936, 1422080)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ac
	if t == 7 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = 0
	goto f
l:
	bB = float64(0)
	goto m
c:
	m.G0 = b + 1776
	return
d:
	fj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fq
	Fn121(m, b+1760, l1, b+64, b+48, b+32, b+16)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fs
	Fn2612(m, b+1760, b, 87840, 1424024)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = aP
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(l0))) = aP
	goto c
h:
	if base.I32_wrap_i64(aK) != 7 {
		goto T
	}
	if base.I32_trunc_sat_f64_u(b8) == 0 {
		goto U
	}
T:
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e9
	Fn110(m, b+1584, l1, b+768, b+752)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
V:
	fh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fi
	Fn113(m, b+1760, l1, b+656)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	goto d
i:
	eW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eX
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	aJ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1672)))
	if aJ != 7 {
		goto W
	}
	if base.I32_trunc_sat_f64_u(b7) == 0 {
		goto X
	}
W:
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eZ
	Fn2612(m, b+1552, b+816, 99552, 1423592)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = e1
Y:
	e2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e5
	Fn104(m, b+1600, l1, b+800, b+784)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	aK = aJ
	b8 = b7
	goto h
Z:
	Fn2501(m, 42, 67560)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn2501(m, 42, 67560)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn2501(m, 42, 67560)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn2501(m, 42, 67560)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn2501(m, 42, 67560)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn2501(m, 42, 67560)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cn
	aQ = b + 1616
	fy = 4
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1)+uint32(_consts[1]))))
	K = aR * 12
	v = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[2])))
	fz = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[3])))
	if uint32(fz) <= uint32(v) {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[2]))) = v + aS
	fA = *(*int32)(unsafe.Add(a, _consts[4]))
	fB = 7
	*(*uint8)(unsafe.Add(a, uint32(fA+int32(uint32(v)>>4)))) = uint8(fB)
	w = v
af:
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aQ))) = base.F64_convert_i32_u(w)
	fD = 0
	fE = *(*int32)(unsafe.Add(a, _consts[5]))
	x = fE + w
	*(*uint16)(unsafe.Add(a, uint32(x)+2)) = uint16(fy)
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(fD)
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = 65536
	aT = w + 16
	aU = 2147483647
	if uint32(aT) < uint32(aU) {
		goto ag
	}
	aV = aU
ah:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aV
	aW = *(*int32)(unsafe.Add(a, _consts[5]))
	g5 = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	f = aW + base.I32_trunc_sat_f64_u(g5)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 117901057
	D = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = D
	fF = 4
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(fF)
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[6])))
	if aX != 0 {
		goto ai
	}
	fG = Fn2581(m, 110512)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(fG)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = af
	co = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cq
	Fn1456(m, b+1760, b+1376, 1072592, b+1360)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
aj:
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if fJ == 0 {
		goto ad
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cu
	Fn1531(m, b+1600, b+1344, 87856, b+1328, 1422224, 1)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	goto b
n:
	if C == 0 {
		goto b
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cl
	fx = Fn2487(m, b+1392)
	a = m.M
	if fx == 0 {
		goto b
	}
	goto g
ae:
	fC = Fn2503(m, aS, 7)
	a = m.M
	w = fC
	goto af
ag:
	aV = aT
	goto ah
ai:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(aX)
	goto aj
o:
	gu = *(*int32)(unsafe.Add(a, uint32(b)+1672))
	if gu != 7 {
		goto ak
	}
	hb = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	if base.I32_trunc_sat_f64_u(hb) == 0 {
		goto al
	}
ak:
	el = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eo
	Fn2612(m, b+1760, b+480, 99552, 1423880)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = av
	ep = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = au
	Fn104(m, b+1760, l1, b+464, b+448)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eu
	Fn110(m, b+1760, l1, b+432, b+416)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	gy = *(*int32)(unsafe.Add(a, _consts[5]))
	B = gy + l1
	b1 = *(*float64)(unsafe.Add(a, uint32(B)+2664))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = b1
	E = int64(*(*uint8)(unsafe.Add(a, uint32(B)+2672)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = E
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ev
	Fn2612(m, b+1728, b+400, 69792, 1408328)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ez
	Fn96(m, b+1712, l1, b+384, b+368)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(B)+2680))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = b2
	F = int64(*(*uint8)(unsafe.Add(a, uint32(B)+2688)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = F
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eA
	Fn2612(m, b+1712, b+352, 69792, 1408400)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ax
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aw
	Fn96(m, b+1712, l1, b+336, b+320)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	gD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gD == 0 {
		goto Z
	}
	ay = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ay
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = az
	eD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eD
	Fn1531(m, b+1760, b+304, 87936, b+288, 1423952, 1)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aA
	goto d
p:
	cB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cC
	Fn2612(m, b+1760, b+1280, 32800, 1422368)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cE
	goto q
s:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		aZ = 0
		goto am
	}
	bE = float64(4.294967296e+09)
	P = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), bE)), h)
	if base.F64_lt(P, float64(0)) != 0 {
		goto an
	}
	bF = P
ao:
	aZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bF))
am:
	a0 = aZ
	goto t
an:
	bF = base.F64_add(P, bE)
	goto ao
u:
	ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if ap == 1 {
		bl = l4
		goto ap
	}
	dG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dH
	Fn1001(m, b+1760, b+896)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	bl = b + 1760
ap:
	q = *(*float64)(unsafe.Add(a, uint32(bl)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto aq
	}
	bn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
ar:
	if bn&536870912 == 0 {
		goto as
	}
	dI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dJ
	bo = b + 1632
	f9 = 2
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(bp<<1)+uint32(_consts[1]))))
	N = bp * 12
	y = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[2])))
	ga = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[3])))
	if uint32(ga) <= uint32(y) {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[2]))) = y + bq
	gb = *(*int32)(unsafe.Add(a, _consts[4]))
	gc = 7
	*(*uint8)(unsafe.Add(a, uint32(gb+int32(uint32(y)>>4)))) = uint8(gc)
	z = y
au:
	*(*int64)(unsafe.Add(a, uint32(bo)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bo))) = base.F64_convert_i32_u(z)
	ge = 0
	gf = *(*int32)(unsafe.Add(a, _consts[5]))
	A = gf + z
	*(*uint16)(unsafe.Add(a, uint32(A)+2)) = uint16(f9)
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(ge)
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = 65536
	br = z + 16
	bs = 2147483647
	if uint32(br) < uint32(bs) {
		goto av
	}
	bt = bs
aw:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bt
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	g8 = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	u = O + base.I32_trunc_sat_f64_u(g8)
	gg = 1793
	*(*uint16)(unsafe.Add(a, uint32(u)+16)) = uint16(gg)
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = aq
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = aq
	gh = 2
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(gh)
	bu = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[8])))
	if bu != 0 {
		goto ax
	}
	gi = Fn2581(m, 110624)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(gi)
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ar
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dM
	Fn1456(m, b+1760, b+880, 1072808, b+864)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
ay:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+1656))
	if gl == 0 {
		goto ab
	}
	dN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dQ
	Fn1531(m, b+1760, b+848, 87936, b+832, 1423520, 1)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dS
	if t == 7 {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = 4607182418800017408
	goto i
w:
	cQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cR
	goto D
y:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		a2 = 0
		goto aA
	}
	bG = float64(4.294967296e+09)
	Q = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), bG)), i)
	if base.F64_lt(Q, float64(0)) != 0 {
		goto aB
	}
	bH = Q
aC:
	a2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bH))
aA:
	a3 = a2
	goto z
aB:
	bH = base.F64_add(Q, bG)
	goto aC
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		a5 = 0
		goto aD
	}
	bI = float64(4.294967296e+09)
	R = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), bI)), j)
	if base.F64_lt(R, float64(0)) != 0 {
		goto aE
	}
	bJ = R
aF:
	a5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bJ))
aD:
	a6 = a5
	goto C
aE:
	bJ = base.F64_add(R, bI)
	goto aF
j:
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dF
	Fn126(m, l0, l1, b+976, b+960, b+944, b+928, b+912)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	goto c
F:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	if L == 0 {
		goto ac
	}
	an = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = an
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ao
	du = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = an
	Fn1531(m, b+1632, b+1008, 87840, b+992, 1422872, 1)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	goto j
J:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dp
	am = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = am
	if am == 1 {
		bg = b + 1632
		goto aG
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dr
	Fn1001(m, b+1760, b+1040)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	bg = b + 1760
aG:
	o = *(*float64)(unsafe.Add(a, uint32(bg)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto aH
	}
	bi = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
aI:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dt
	Fn1001(m, b+1744, b+1024)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto aJ
	}
	bk = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
aK:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l5))) = base.F64_convert_i32_s(bi & (bk ^ -1))
	goto j
L:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		a8 = 0
		goto aL
	}
	bK = float64(4.294967296e+09)
	S = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), bK)), k)
	if base.F64_lt(S, float64(0)) != 0 {
		goto aM
	}
	bL = S
aN:
	a8 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bL))
aL:
	a9 = a8
	goto M
aM:
	bL = base.F64_add(S, bK)
	goto aN
O:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		bb = 0
		goto aO
	}
	bM = float64(4.294967296e+09)
	T = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), bM)), l)
	if base.F64_lt(T, float64(0)) != 0 {
		goto aP
	}
	bN = T
aQ:
	bb = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bN))
aO:
	bc = bb
	goto P
aP:
	bN = base.F64_add(T, bM)
	goto aQ
R:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		be = 0
		goto aR
	}
	bO = float64(4.294967296e+09)
	U = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), bO)), n)
	if base.F64_lt(U, float64(0)) != 0 {
		goto aS
	}
	bP = U
aT:
	be = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bP))
aR:
	bf = be
	goto S
aS:
	bP = base.F64_add(U, bO)
	goto aT
aH:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		bh = 0
		goto aU
	}
	bQ = float64(4.294967296e+09)
	V = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), bQ)), o)
	if base.F64_lt(V, float64(0)) != 0 {
		goto aV
	}
	bR = V
aW:
	bh = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bR))
aU:
	bi = bh
	goto aI
aV:
	bR = base.F64_add(V, bQ)
	goto aW
aJ:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		bj = 0
		goto aX
	}
	bS = float64(4.294967296e+09)
	W = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), bS)), p)
	if base.F64_lt(W, float64(0)) != 0 {
		goto aY
	}
	bT = W
aZ:
	bj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bT))
aX:
	bk = bj
	goto aK
aY:
	bT = base.F64_add(W, bS)
	goto aZ
aq:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		bm = 0
		goto a0
	}
	bU = float64(4.294967296e+09)
	X = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), bU)), q)
	if base.F64_lt(X, float64(0)) != 0 {
		goto a1
	}
	bV = X
a2:
	bm = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bV))
a0:
	bn = bm
	goto ar
a1:
	bV = base.F64_add(X, bU)
	goto a2
as:
	if L == 0 {
		goto aa
	}
	as = 4737786807993761792
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = as
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = at
	dU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = at
	Fn1531(m, b+1760, b+640, 88040, b+624, 1423736, 1)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = d1
	gp = *(*int32)(unsafe.Add(a, uint32(b)+1672))
	if gp != 7 {
		goto a3
	}
	ha = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	if base.I32_trunc_sat_f64_u(ha) == 0 {
		goto a4
	}
a3:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d3
	Fn2612(m, b+1584, b+608, 109984, 1423808)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	if d4 == 1 {
		bv = b + 1584
		goto a5
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d6
	Fn1001(m, b+1760, b+592)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	bv = b + 1760
a5:
	r = *(*float64)(unsafe.Add(a, uint32(bv)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto a6
	}
	bx = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
a7:
	if ap == 1 {
		by = l4
		goto a8
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d8
	Fn1001(m, b+1744, b+576)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	by = b + 1744
a8:
	s = *(*float64)(unsafe.Add(a, uint32(by)))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto a9
	}
	bA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
ba:
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_s(bA | bx)
bb:
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ee = *(*int64)(unsafe.Add(a, uint32(l3)))
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ed
	eh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ek
	Fn126(m, l0, l1, b+560, b+544, b+528, b+512, b+496)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	goto c
at:
	gd = Fn2503(m, bq, 7)
	a = m.M
	z = gd
	goto au
av:
	bt = br
	goto aw
ax:
	*(*uint16)(unsafe.Add(a, uint32(u)+6)) = uint16(bu)
	goto ay
az:
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 2
	if e != 0 {
		goto bc
	}
	bW = float64(0)
bd:
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = bW
	if e != 0 {
		goto i
	}
	dT = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1672)))
	g9 = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	aK = dT
	b8 = g9
	goto h
bc:
	bW = float64(1)
	goto bd
a4:
	d9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ea
	goto bb
a6:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		bw = 0
		goto be
	}
	bX = float64(4.294967296e+09)
	Y = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), bX)), r)
	if base.F64_lt(Y, float64(0)) != 0 {
		goto bf
	}
	bY = Y
bg:
	bw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bY))
be:
	bx = bw
	goto a7
bf:
	bY = base.F64_add(Y, bX)
	goto bg
a9:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		bz = 0
		goto bh
	}
	bZ = float64(4.294967296e+09)
	Z = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), bZ)), s)
	if base.F64_lt(Z, float64(0)) != 0 {
		goto bi
	}
	b0 = Z
bj:
	bz = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b0))
bh:
	bA = bz
	goto ba
bi:
	b0 = base.F64_add(Z, bZ)
	goto bj
al:
	if t == 7 {
		goto bk
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = 4607182418800017408
bl:
	aC = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aC
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aD
	eF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aC
	Fn104(m, b+1632, l1, b+272, b+256)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
bm:
	gG = *(*int32)(unsafe.Add(a, _consts[5]))
	d = gG + l1
	hc = *(*float64)(unsafe.Add(a, uint32(d)+2632))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = hc
	hd = *(*float64)(unsafe.Add(a, uint32(d)+2616))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = hd
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2640)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aE
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2624)))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aF
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eI
	Fn96(m, b+1728, l1, b+240, b+224)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(d)+2648))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = b4
	G = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2656)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eJ
	Fn2612(m, b+1728, b+208, 69792, 1423232)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eN
	Fn96(m, b+1712, l1, b+192, b+176)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(d)+2664))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = b5
	H = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2672)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eO
	Fn2612(m, b+1728, b+160, 69792, 1408328)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eS
	Fn96(m, b+1712, l1, b+144, b+128)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(d)+2680))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = b6
	I = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2688)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eT
	Fn2612(m, b+1712, b+112, 69792, 1408400)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aH
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	Fn96(m, b+1712, l1, b+96, b+80)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aI
	goto d
bk:
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 2
	if e != 0 {
		goto bn
	}
	b3 = float64(0)
bo:
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = b3
	if e == 0 {
		goto bm
	}
	goto bl
bn:
	b3 = float64(1)
	goto bo
X:
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = 0
	goto Y
U:
	g = O + l1
	he = *(*float64)(unsafe.Add(a, uint32(g)+2632))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = he
	hf = *(*float64)(unsafe.Add(a, uint32(g)+2616))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = hf
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2640)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aL
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2624)))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aM
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fb
	Fn96(m, b+1728, l1, b+736, b+720)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(g)+2648))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = b9
	J = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2656)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = J
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fc
	Fn2612(m, b+1728, b+704, 69792, 1423232)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fg
	Fn96(m, b+1712, l1, b+688, b+672)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aN
	goto V
}
func Fn138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, cm, cn, ac, as, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int64
	var cz, cA, at, y, cB, cC, cD, cE, cF, au, cG, cH, cI, cJ, cK, cL int64
	var av, aw, ax, cM, cN, cO, ay, cP, cQ, cR, cS, cT, cU, cV, cW, cX int64
	var cY, az, cZ, c0, c1, c2, c3, s, c4, c5, c6, c7, aA, aB, c8, j int64
	var c9, da, aC, aD, db, dc, dd, de, aE, aF, df, dg, dh, di, aG, aH int64
	var dj, dk, dl, dm, dn, aI, do, dp, dq, dr, ds, dt, aJ, du, dv, dw int64
	var dx, dy, ad, dz, dA, aK, aL, aM, z, dB, dC, dD, dE, dF, k, dG int64
	var dH, aN, dI, dJ, aO, aP, aQ, dK, aR, dL, ae, dM, dN, aS, aT, dO int64
	var dP, dQ, dR, aU, dS, aV, h, aW, aX, aY, aZ, dT, dU, dV, dW, dX int64
	var dY, dZ, d0, d1, d2, a0, a1, a2, a3, d3, af, a4, a5, a6, a7, d4 int64
	var ag, a8, a9, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, ba, eg int64
	var eh, ei, ej, ek, el, em, en, eo, ep, eq, er, bb, es, et, eu, ev int64
	var ew, bc, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, bd, eJ int64
	var eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, be int64
	var eZ, b, e0, bf, bg, e1, e2, e3, e4, f, d, A, e5, bh, e6, B int32
	var e7, bi, e8, C, e9, fa, fb, fc, fd, fe, bj, ff, bk, bl, ah, D int32
	var fg, fh, fi, fj, E, fk, fl, F, bm, bn, bo, l, fm, bp, fn, fo int32
	var fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, bq, fC, br int32
	var bs, ai, G, fD, fE, fF, fG, H, fH, fI, I, bt, bu, bv, g, fJ int32
	var bw, fK, fL, fM, t, aj, fN, fO, fP, fQ, bx, fR, by, bz, fS, fT int32
	var fU, fV, fW, fX, fY, u, ak, fZ, e, bA, f0, bB, al, f1, f2, f3 int32
	var f4, f5, f6, f7, bC, f8, bD, bE, am, J, f9, ga, gb, gc, K, gd int32
	var ge, L, bF, bG, bH, gf, gg, gh, gi, gj, gk, gl, gm, bI, gn, bJ int32
	var bK, an, N, gp, gq, gr, gs, O, gt, gu, P, bL, bM, bN, n, gv int32
	var bO, gw, gx, gy, gz, bP, gA, bQ, bR, ao, Q, gB, gC, gD, gE, R int32
	var gF, gG, S, bS, bT, bU, o, gH, bV, gI, gJ, gK, gL, T, gM, U int32
	var bW, gN, gO, gP, bX, gQ, bY, bZ, ap, V, gR, gS, gT, gU, W, gV int32
	var gW, X, b0, b1, b2, p, gX, b3, gY, gZ, g0, g1, g2, g3, g4, g5 int32
	var aq, b4, g6, g7, g8, b5, i, b6, g9, v, b7, ar, ha, hb, Y, b8 float64
	var hc, hd, b9, ca, he, hf, hg, q, cb, hh, Z, cc, cd, hi, ce, hj float64
	var hk, hl, aa, r, cf, hm, hn, ho, ab, cg, ch, hp, hq, hr, ci, cj float64
	var hs, ht, hu, ck, cl, w, x, hv, hw, hx, hy, hz, hA, hB, hC, hD float64
	var hE, hF, hG, hH, hI float64
	c = 0
	eZ = m.G0
	b = eZ - 1648
	m.G0 = b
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
	cm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cn
	Fn2612(m, b+1632, b+1160, 67944, 1170872)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = aq
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	b4 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if ac != 1 {
		goto E
	}
	if as != 1 {
		goto c
	}
	if base.F64_ne(aq, b4) != 0 {
		goto c
	}
q:
	cs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ct
	Fn2612(m, b+1632, b+1112, 82056, 1170944)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
F:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	g8 = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	b5 = g8
	at = cA
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = at
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = b5
	f = *(*int32)(unsafe.Add(a, _consts[5]))
	d = f + l1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1488)))
	i = *(*float64)(unsafe.Add(a, uint32(d)+1480))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = i
	y = base.I64_extend_i32_u(A) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = y
	if 1 < uint32((A+-1)&255) {
		goto H
	}
	b6 = float64(0)
	if base.F64_gt(i, b6)|base.F64_lt(i, b6) != 1 {
		goto e
	}
	v = i
r:
	b7 = float64(0)
	if base.F64_gt(v, b7)|base.F64_lt(v, b7) != 1 {
		goto s
	}
	Y = v
t:
	b8 = float64(0)
	if base.F64_gt(Y, b8)|base.F64_lt(Y, b8) == 1 {
		goto b
	}
I:
	av = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1504)))
	hc = *(*float64)(unsafe.Add(a, uint32(d)+1496))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = av
	aw = 4681292251291189248
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aw
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ax
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cM
	Fn1090(m, b+1632, b+968, b+952)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	hd = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	if base.F64_eq(hd, float64(0)) != 0 {
		goto f
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cO
	Fn137(m, b+1632, b+936)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if 1 < uint64(ay+-1) {
		goto J
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	ca = float64(0)
	if base.F64_gt(b9, ca)|base.F64_lt(b9, ca) == 1 {
		goto u
	}
f:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c3
	Fn2612(m, b+1632, b+840, 94816, 1172096)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	s = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = q
	if 1 < uint64(s+-1) {
		goto K
	}
	cb = float64(0)
	if base.F64_gt(q, cb)|base.F64_lt(q, cb) == 1 {
		goto v
	}
	Z = q
	j = s
g:
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = j
	if 1 < uint64(j+-1) {
		goto L
	}
	cc = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	cd = float64(0)
	if base.F64_gt(cc, cd)|base.F64_lt(cc, cd) != 1 {
		goto h
	}
w:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = de
	Fn2612(m, b+1632, b+744, 95480, 1172312)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aE
	df = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dg
	Fn1693(m, b+1600, b+728, b+712)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = di
	Fn2612(m, b+1632, b+696, 95496, 1172384)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aG
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dk
	Fn2612(m, b+1632, b+680, 95512, 1172456)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	hi = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	Fn2612(m, b+1632, b+664, 95528, 1172528)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aI
	ce = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = ce
	do = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dp
	Fn2612(m, b+1504, b+648, 95544, 1172600)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dr
	bq = b + 1472
	fC = 4
	br = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(br<<1)+uint32(_consts[1]))))
	ai = br * 12
	G = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[2])))
	fD = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[3])))
	if uint32(fD) <= uint32(G) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[2]))) = G + bs
	fE = *(*int32)(unsafe.Add(a, _consts[4]))
	fF = 7
	*(*uint8)(unsafe.Add(a, uint32(fE+int32(uint32(G)>>4)))) = uint8(fF)
	H = G
N:
	*(*int64)(unsafe.Add(a, uint32(bq)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bq))) = base.F64_convert_i32_u(H)
	fH = 0
	fI = *(*int32)(unsafe.Add(a, _consts[5]))
	I = fI + H
	*(*uint16)(unsafe.Add(a, uint32(I)+2)) = uint16(fC)
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(fH)
	*(*int64)(unsafe.Add(a, uint32(I)+4)) = 65536
	bt = H + 16
	bu = 2147483647
	if uint32(bt) < uint32(bu) {
		goto O
	}
	bv = bu
P:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bv
	hj = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	g = f + base.I32_trunc_sat_f64_u(hj)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = hi
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(ds)
	hk = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = hk
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = ce
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(dn)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(aI)
	hl = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = hl
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(dt)
	fJ = 4
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(fJ)
	bw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	if bw != 0 {
		goto Q
	}
	fK = Fn2581(m, 95560)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(fK)
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aJ
	du = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dw
	Fn1456(m, b+1632, b+632, 1061216, b+616)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	t = b + 1472
i:
	aa = base.F64_convert_i32_u(l1)
	dx = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dy
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1520)))
	r = *(*float64)(unsafe.Add(a, uint32(d)+1512))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = r
	ad = base.I64_extend_i32_u(aj) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ad
	if 1 < uint32((aj+-1)&255) {
		goto R
	}
	cf = float64(0)
	if base.F64_gt(r, cf)|base.F64_lt(r, cf) == 1 {
		goto x
	}
	ab = r
	k = ad
j:
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = k
	if 1 < uint64(k+-1) {
		goto S
	}
	cg = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	ch = float64(0)
	if base.F64_gt(cg, ch)|base.F64_lt(cg, ch) != 1 {
		goto k
	}
b:
	be = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = be
	*(*int64)(unsafe.Add(a, uint32(l0))) = be
	m.G0 = b + 1648
	return
a:
	return
c:
	cu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cv
	Fn2612(m, b+1632, b+1096, 72672, 1171016)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if cw != 1 {
		goto y
	}
	g6 = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	if base.F64_ne(g6, float64(9)) != 0 {
		goto y
	}
	cx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	g7 = *(*float64)(unsafe.Add(a, uint32(l4)))
	b5 = g7
	at = cx
	goto G
E:
	bf = base.I32_wrap_i64(as)
	bg = base.I32_wrap_i64(ac)
	if bg&-129 != 67 {
		goto T
	}
	if bf&-129 == 67 {
		goto U
	}
T:
	if bg != bf {
		goto c
	}
	if base.I32_trunc_sat_f64_u(aq) == base.I32_trunc_sat_f64_u(b4) {
		goto q
	}
	goto c
U:
	co = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cr
	e1 = Fn2594(m, b+1144, b+1128)
	a = m.M
	if e1 == 0 {
		goto c
	}
	goto q
y:
	cy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cz
	Fn2612(m, b+1632, b+1080, 94816, 1171088)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	goto F
l:
	Fn2501(m, 42, 68104)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn2501(m, 42, 67560)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = i
	if uint32(A&255) < 3 {
		Y = i
		goto t
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cL
	e9 = Fn2487(m, b+1032)
	a = m.M
	if e9 != 0 {
		goto b
	}
	goto I
s:
	ar = *(*float64)(unsafe.Add(a, uint32(d)+1496))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1504)))
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cF
	Fn132(m, b+1632, b+1016)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = base.I64_extend_i32_u(B)
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = ar
	au = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if B != 1 {
		goto X
	}
	ha = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	C = base.B2i32(au != 1) | base.F64_ne(ar, ha)
m:
	Y = base.F64_convert_i32_u(C)
	goto t
Y:
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = y
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cD
	e6 = Fn2487(m, b+1048)
	a = m.M
	if e6 != 0 {
		goto W
	}
	goto s
e:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1504)))
	if bh != 0 {
		goto Z
	}
	v = float64(1)
	goto r
H:
	if A&255 == 0 {
		goto e
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cC
	e5 = Fn2487(m, b+1064)
	a = m.M
	if e5 != 0 {
		goto Y
	}
	goto e
Z:
	g9 = *(*float64)(unsafe.Add(a, uint32(d)+1496))
	v = base.F64_convert_i32_u(base.B2i32(bh == 7) & base.B2i32(base.I32_trunc_sat_f64_u(g9) == 0))
	goto r
X:
	bi = base.I32_wrap_i64(au)
	if B&127 != 67 {
		goto aa
	}
	if bi&-129 == 67 {
		cG = *(*int64)(unsafe.Add(a, uint32(b)+1624))
		*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cG
		cH = *(*int64)(unsafe.Add(a, uint32(b)+1616))
		*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cH
		cI = *(*int64)(unsafe.Add(a, uint32(b)+1632))
		*(*int64)(unsafe.Add(a, uint32(b)+984)) = cI
		cJ = *(*int64)(unsafe.Add(a, uint32(b)+1640))
		*(*int64)(unsafe.Add(a, uint32(b)+992)) = cJ
		e8 = Fn2594(m, b+1000, b+984)
		a = m.M
		C = base.B2i32(e8 == 0)
		goto m
	}
aa:
	if B != bi {
		C = 1
		goto m
	}
	hb = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	C = base.B2i32(base.I32_trunc_sat_f64_u(ar) != base.I32_trunc_sat_f64_u(hb))
	goto m
u:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cS
	Fn2612(m, b+1632, b+904, 95400, 1171952)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cU
	he = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	Fn2612(m, b+1584, b+888, 95424, 1172024)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cX
	bj = b + 1552
	ff = 2
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(bk<<1)+uint32(_consts[1]))))
	ah = bk * 12
	D = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[2])))
	fg = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[3])))
	if uint32(fg) <= uint32(D) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[2]))) = D + bl
	fh = *(*int32)(unsafe.Add(a, _consts[4]))
	fi = 7
	*(*uint8)(unsafe.Add(a, uint32(fh+int32(uint32(D)>>4)))) = uint8(fi)
	E = D
ac:
	*(*int64)(unsafe.Add(a, uint32(bj)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bj))) = base.F64_convert_i32_u(E)
	fk = 0
	fl = *(*int32)(unsafe.Add(a, _consts[5]))
	F = fl + E
	*(*uint16)(unsafe.Add(a, uint32(F)+2)) = uint16(ff)
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(fk)
	*(*int64)(unsafe.Add(a, uint32(F)+4)) = 65536
	bm = E + 16
	bn = 2147483647
	if uint32(bm) < uint32(bn) {
		goto ad
	}
	bo = bn
ae:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bo
	hf = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	l = f + base.I32_trunc_sat_f64_u(hf)
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(cV)
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = he
	hg = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = hg
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(cY)
	fm = 2
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(fm)
	bp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	if bp != 0 {
		goto af
	}
	fn = Fn2581(m, 95448)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(fn)
	az = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = az
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c1
	Fn1456(m, b+1632, b+872, 1061144, b+856)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	t = b + 1552
	goto i
J:
	if ay == 0 {
		goto f
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cQ
	fc = Fn2487(m, b+920)
	a = m.M
	if fc == 0 {
		goto f
	}
	goto u
ab:
	fj = Fn2503(m, bl, 7)
	a = m.M
	E = fj
	goto ac
ad:
	bo = bm
	goto ae
af:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(bp)
	t = b + 1552
	goto i
v:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c7
	Fn2612(m, b+1632, b+808, 94816, 1172168)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aA
	Fn2612(m, b+1568, b+792, 94840, 1172240)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	hh = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	Z = hh
	j = c8
	goto g
K:
	if s == 0 {
		Z = q
		j = 0
		goto g
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c5
	fr = Fn2487(m, b+824)
	a = m.M
	if fr == 0 {
		Z = q
		j = s
		goto g
	}
	goto v
h:
	aC = 4679405489337925632
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aC
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aD
	Fn1510(m, b+1632, b+760, -199021106)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dc
	goto w
L:
	if j == 0 {
		goto h
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = da
	fu = Fn2487(m, b+776)
	a = m.M
	if fu != 0 {
		goto w
	}
	goto h
M:
	fG = Fn2503(m, bs, 7)
	a = m.M
	H = fG
	goto N
O:
	bv = bt
	goto P
Q:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(bw)
	t = b + 1472
	goto i
x:
	aK = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aK
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = aa
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1536)))
	hm = *(*float64)(unsafe.Add(a, uint32(d)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = hm
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aL
	hn = *(*float64)(unsafe.Add(a, uint32(d)+1512))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = hn
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1520)))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aM
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = z
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aM
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = z
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dE
	Fn1689(m, b+1632, b+584, b+568, b+552, b+536)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	ho = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	ab = ho
	k = dF
	goto j
R:
	if aj&255 == 0 {
		ab = r
		k = 0
		goto j
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dA
	fN = Fn2487(m, b+600)
	a = m.M
	if fN == 0 {
		ab = r
		k = ad
		goto j
	}
	goto x
k:
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = aa
	hp = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	*(*float64)(unsafe.Add(a, uint32(d)+1512)) = hp
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 37
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*uint8)(unsafe.Add(a, uint32(d)+1520)) = uint8(aN)
	if uint32(base.I32_wrap_i64(aN)) < 3 {
		goto n
	}
	fQ = 0
	bx = *(*int32)(unsafe.Add(a, _consts[11]))
	if bx == fQ {
		goto n
	}
	if uint32(l1) < uint32(bx) {
		goto ag
	}
	fR = *(*int32)(unsafe.Add(a, _consts[12]))
	by = int32(uint32(l1) >> 5)
	bz = fR + by&134217472 + by&224
	dI = *(*int64)(unsafe.Add(a, uint32(bz)))
	dJ = *(*int64)(unsafe.Add(a, uint32(bz)+16))
	if dI&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(dJ^-1) == 0 {
		goto n
	}
ag:
	fS = *(*int32)(unsafe.Add(a, _consts[13]))
	fT = 1
	*(*uint8)(unsafe.Add(a, uint32(fS+int32(uint32(l1)>>9)))) = uint8(fT)
n:
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 37
	hq = *(*float64)(unsafe.Add(a, uint32(d)+1544))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = hq
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1552)))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aO
	aP = 4681306544942350336
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aP
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aQ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dK
	Fn752(m, b+1632, l1, b+504, b+488)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aR
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dL
	ae = aR & 4294967295
	if ae != 72 {
		goto ah
	}
	hr = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	fV = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(hr))))
	cj = base.F64_convert_i32_u(fV)
ai:
	if base.F64_gt(cj, float64(0)) != 0 {
		goto z
	}
	goto b
S:
	if k == 0 {
		goto k
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dH
	fP = Fn2487(m, b+520)
	a = m.M
	if fP != 0 {
		goto b
	}
	goto k
z:
	hs = *(*float64)(unsafe.Add(a, uint32(d)+1368))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = hs
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1376)))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aU
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dS
	u = b + 1280
	ak = b + 424
	fZ = m.G0
	e = fZ - 48
	m.G0 = e
	bA = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if bA == 6 {
		goto aj
	}
	if bA != 33 {
		goto ak
	}
	f0 = 0
	bB = *(*int32)(unsafe.Add(a, _consts[5]))
	ht = *(*float64)(unsafe.Add(a, uint32(ak)))
	al = bB + base.I32_trunc_sat_f64_u(ht)
	f1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if f1 == f0 {
		goto al
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if f2 != 0 {
		goto am
	}
al:
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aV
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aV
d:
	aX = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aY
	*(*int64)(unsafe.Add(a, uint32(e))) = aY
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aX
	Fn1221(m, u, e)
	a = m.M
A:
	m.G0 = e + 48
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if 1 < uint64(aZ+-1) {
		goto an
	}
	ck = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	cl = float64(0)
	if base.F64_gt(ck, cl)|base.F64_lt(ck, cl) == 1 {
		goto B
	}
	goto l
ao:
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dR
	fX = Fn2606(m, b+456, b+440)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	if fX != -1 {
		goto b
	}
	goto z
ah:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dN
	Fn1690(m, b+1632, b+472)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	ci = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = ci
	aT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aT
	if aS != aT {
		goto ao
	}
	cj = ci
	goto ai
aj:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	f4 = *(*int32)(unsafe.Add(a, _consts[5]))
	hu = *(*float64)(unsafe.Add(a, uint32(ak)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4+base.I32_trunc_sat_f64_u(hu))))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(f5)+uint32(_consts[14]))))
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_convert_i32_u(int32(uint32(f6)>>4) & 1)
	goto A
ak:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(u))) = 0
	goto A
am:
	f3 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	h = *(*int64)(unsafe.Add(a, uint32(bB+f3)))
	if h == 0 {
		aW = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = aW
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = aW
		goto d
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = h
		goto d
	}
	if h&4398046511104 != 0 {
		Fn2482(m, e+32, h)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
B:
	bC = b + 1632
	f8 = 4
	bD = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(bD<<1)+uint32(_consts[1]))))
	am = bD * 12
	J = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[2])))
	f9 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[3])))
	if uint32(f9) <= uint32(J) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[2]))) = J + bE
	ga = *(*int32)(unsafe.Add(a, _consts[4]))
	gb = 7
	*(*uint8)(unsafe.Add(a, uint32(ga+int32(uint32(J)>>4)))) = uint8(gb)
	K = J
aq:
	*(*int64)(unsafe.Add(a, uint32(bC)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bC))) = base.F64_convert_i32_u(K)
	gd = 0
	ge = *(*int32)(unsafe.Add(a, _consts[5]))
	L = ge + K
	*(*uint16)(unsafe.Add(a, uint32(L)+2)) = uint16(f8)
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(gd)
	*(*int64)(unsafe.Add(a, uint32(L)+4)) = 65536
	bF = K + 16
	bG = 2147483647
	if uint32(bF) < uint32(bG) {
		goto ar
	}
	bH = bG
as:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bH
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dY
	Fn2612(m, b+1488, b+392, 328, 1173104)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d2
	Fn1148(m, b+1632, b+376, b+360)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = -2190227162529792
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = -536561674265256
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = -536561674259080
	w = *(*float64)(unsafe.Add(a, uint32(l3)))
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a1 = a0 + -1
	if 3 < uint64(a1) {
		goto o
	}
	switch base.I32_wrap_i64(a1) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto at
	}
	a2 = base.I64_reinterpret_f64(w)
	if 18444492273895866367 < uint64(a2) {
		goto au
	}
	a3 = a2
av:
	af = a3
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = af
	x = *(*float64)(unsafe.Add(a, uint32(l4)))
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	a5 = a4 + -1
	if 3 < uint64(a5) {
		goto p
	}
	switch base.I32_wrap_i64(a5) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto aw
	}
	a6 = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(a6) {
		goto ax
	}
	a7 = a6
ay:
	ag = a7
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ag
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a9
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a9
	Fn1718(m, l3, b+344, b+328, b+312, 5, b+1240)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	gk = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gk != 72 {
		goto az
	}
	hv = *(*float64)(unsafe.Add(a, uint32(l2)))
	gl = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(hv))+12))
	if gl == 0 {
		goto aA
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ea
	Fn2612(m, b+1632, b+200, 68512, 1173176)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = eb
	hw = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = hw
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ed
	hx = *(*float64)(unsafe.Add(a, uint32(l3)))
	ee = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bI = b + 1408
	gn = 2
	bJ = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(bJ<<1)+uint32(_consts[1]))))
	an = bJ * 12
	N = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[2])))
	gp = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[3])))
	if uint32(gp) <= uint32(N) {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[2]))) = N + bK
	gq = *(*int32)(unsafe.Add(a, _consts[4]))
	gr = 7
	*(*uint8)(unsafe.Add(a, uint32(gq+int32(uint32(N)>>4)))) = uint8(gr)
	O = N
aC:
	*(*int64)(unsafe.Add(a, uint32(bI)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bI))) = base.F64_convert_i32_u(O)
	gt = 0
	gu = *(*int32)(unsafe.Add(a, _consts[5]))
	P = gu + O
	*(*uint16)(unsafe.Add(a, uint32(P)+2)) = uint16(gn)
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(gt)
	*(*int64)(unsafe.Add(a, uint32(P)+4)) = 65536
	bL = O + 16
	bM = 2147483647
	if uint32(bL) < uint32(bM) {
		goto aD
	}
	bN = bM
aE:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bN
	hy = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	n = f + base.I32_trunc_sat_f64_u(hy)
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(ee)
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(ef)
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = hx
	hz = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = hz
	gv = 2
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(gv)
	bO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	if bO != 0 {
		goto aF
	}
	gw = Fn2581(m, 95624)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1224)) = base.F64_convert_i32_u(gw)
	ba = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ba
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ei
	Fn1456(m, b+1632, b+184, 1061288, b+168)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
aG:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	em = *(*int64)(unsafe.Add(a, uint32(l2)))
	en = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = el
	Fn1682(m, b+1632, b+152, b+136, b+120)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
aH:
	hD = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eA
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = hD
aI:
	eU = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1504)))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eU
	hI = *(*float64)(unsafe.Add(a, uint32(d)+1496))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = hI
	g2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g2 == 0 {
		goto V
	}
	eV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eY
	Fn1531(m, b+1632, b+24, 82352, b+8, 1173320, 1)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	goto b
an:
	if aZ == 0 {
		goto l
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dU
	f7 = Fn2487(m, b+408)
	a = m.M
	if f7 == 0 {
		goto l
	}
	goto B
ap:
	gc = Fn2503(m, bE, 7)
	a = m.M
	K = gc
	goto aq
ar:
	bH = bF
	goto as
o:
	af = a0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -2251799813685248
	goto C
at:
	if base.F64_ge(w, float64(0)) == 0 {
		goto aJ
	}
	if base.F64_lt(w, float64(4.294967296e+09)) != 0 {
		goto o
	}
aJ:
	d3 = Fn2603(m, w)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	af = d3
	goto C
au:
	a3 = 9221120237041090560
	goto av
p:
	ag = a4<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	goto D
aw:
	if base.F64_ge(x, float64(0)) == 0 {
		goto aK
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto p
	}
aK:
	d4 = Fn2603(m, x)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	ag = d4
	goto D
ax:
	a7 = 9221120237041090560
	goto ay
az:
	eB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eE
	Fn2612(m, b+1632, b+296, 68512, 1470464)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eF
	hE = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = hE
	eG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = eH
	hF = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	bX = b + 1392
	gQ = 2
	bY = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(bY<<1)+uint32(_consts[1]))))
	ap = bY * 12
	V = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[2])))
	gR = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[3])))
	if uint32(gR) <= uint32(V) {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[2]))) = V + bZ
	gS = *(*int32)(unsafe.Add(a, _consts[4]))
	gT = 7
	*(*uint8)(unsafe.Add(a, uint32(gS+int32(uint32(V)>>4)))) = uint8(gT)
	W = V
aM:
	*(*int64)(unsafe.Add(a, uint32(bX)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bX))) = base.F64_convert_i32_u(W)
	gV = 0
	gW = *(*int32)(unsafe.Add(a, _consts[5]))
	X = gW + W
	*(*uint16)(unsafe.Add(a, uint32(X)+2)) = uint16(gQ)
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(gV)
	*(*int64)(unsafe.Add(a, uint32(X)+4)) = 65536
	b0 = W + 16
	b1 = 2147483647
	if uint32(b0) < uint32(b1) {
		goto aN
	}
	b2 = b1
aO:
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = b2
	hG = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	p = f + base.I32_trunc_sat_f64_u(hG)
	hH = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	*(*float64)(unsafe.Add(a, uint32(p)+24)) = hH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(eI)
	*(*uint8)(unsafe.Add(a, uint32(p)+17)) = uint8(ae)
	*(*float64)(unsafe.Add(a, uint32(p)+32)) = hF
	gX = 2
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(gX)
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	if b3 != 0 {
		goto aP
	}
	gY = Fn2581(m, 112088)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = base.F64_convert_i32_u(gY)
	bd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bd
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eL
	Fn1456(m, b+1632, b+280, 1173248, b+264)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
aQ:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eP = *(*int64)(unsafe.Add(a, uint32(l2)))
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eO
	Fn1682(m, b+1632, b+248, b+232, b+216)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = eT
	goto aI
aA:
	ep = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = eq
	hA = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	bP = b + 1440
	gA = 2
	bQ = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(bQ<<1)+uint32(_consts[1]))))
	ao = bQ * 12
	Q = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[2])))
	gB = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[3])))
	if uint32(gB) <= uint32(Q) {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[2]))) = Q + bR
	gC = *(*int32)(unsafe.Add(a, _consts[4]))
	gD = 7
	*(*uint8)(unsafe.Add(a, uint32(gC+int32(uint32(Q)>>4)))) = uint8(gD)
	R = Q
aS:
	*(*int64)(unsafe.Add(a, uint32(bP)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bP))) = base.F64_convert_i32_u(R)
	gF = 0
	gG = *(*int32)(unsafe.Add(a, _consts[5]))
	S = gG + R
	*(*uint16)(unsafe.Add(a, uint32(S)+2)) = uint16(gA)
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(gF)
	*(*int64)(unsafe.Add(a, uint32(S)+4)) = 65536
	bS = R + 16
	bT = 2147483647
	if uint32(bS) < uint32(bT) {
		goto aT
	}
	bU = bT
aU:
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bU
	hB = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	o = f + base.I32_trunc_sat_f64_u(hB)
	er = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(er)
	*(*uint8)(unsafe.Add(a, uint32(o)+17)) = uint8(ae)
	hC = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = hC
	*(*float64)(unsafe.Add(a, uint32(o)+32)) = hA
	gH = 2
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(gH)
	bV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
	if bV != 0 {
		goto aV
	}
	gI = Fn2581(m, 95656)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1208)) = base.F64_convert_i32_u(gI)
	bb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bb
	es = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eu
	Fn1456(m, b+1632, b+104, 1061360, b+88)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
aW:
	gL = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	T = Fn2481(m, gL, 72)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	U = f + T
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = T + 16
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(U))) = bW
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ew
	Fn2575(m, T, bW, b+72)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = 1
	bc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bc
	*(*float64)(unsafe.Add(a, uint32(b)+1192)) = base.F64_convert_i32_u(T)
	ex = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ey = *(*int64)(unsafe.Add(a, uint32(l2)))
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ex
	Fn1136(m, b+1632, b+56, b+40)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	goto aH
aB:
	gs = Fn2503(m, bK, 7)
	a = m.M
	O = gs
	goto aC
aD:
	bN = bL
	goto aE
aF:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(bO)
	goto aG
aR:
	gE = Fn2503(m, bR, 7)
	a = m.M
	R = gE
	goto aS
aT:
	bU = bS
	goto aU
aV:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(bV)
	goto aW
aL:
	gU = Fn2503(m, bZ, 7)
	a = m.M
	W = gU
	goto aM
aN:
	b2 = b0
	goto aO
aP:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(b3)
	goto aQ
}
func Fn403(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, h, aL, aM, aN, I, J, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var aX, aY, aZ, a0, a1, D, a2, K, a3, a4, a5, a6, L, N, a7, a8 int64
	var a9, ba, bb, bc, bd, be, bf, O, bg, bh, P, bi, bj, bk, bl, bm int64
	var r, Q, R, bn, bo, S, bp, bq, br, i, bs, bt, bu, bv, bw, bx int64
	var by, bz, bA, bB, T, U, V, bC, bD, bE, bF, bG, bH, bI, bJ, bK int64
	var W, X, Y, bL, bM, bN, bO, bP, Z, aa, bQ, ab, bR, bS, bT, bU int64
	var bV, j, bW, bX, bY, bZ, b0, b1, ac, ad, b2, ae, b3, b4, b5, b6 int64
	var b7, b8, b9, ca, cb, af, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int64
	var cm, cn, co, cp, cq, ag, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int64
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int64
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int64
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, ah int64
	var ai, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA int64
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int64
	var dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int64
	var d7, d8, d9, ea, eb, aj, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int64
	var em, ak, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA int64
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ int64
	var eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6 int64
	var e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm int64
	var fn int64
	var fo, a, fp, fq, fr, fs, al, ft, fu, fv, fw, am, an, fx, fy, fz int32
	var fA, fB, fC, ao, ap, aq, s, e, fD, fE, fF, fG, E, ar, k, as int32
	var F, fH, fI, fJ, at, fK, fL, fM, fN, fO, fP, au, l, av, G, fQ int32
	var fR, fS, aw, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, ax, t int32
	var f4, f5, f6, f7, u, f8, ay, v, f9, ga, gb, gc, gd, az, w, ge int32
	var gf, gg, gh, x, gi, aA, y, gj, gk, gl, gm, gn, gp, gq, gr, gs int32
	var gt, aB, z, gu, gv, gw, gx, A, gy, aC, B, gz, gA, gB, gC int32
	var gD, aD, gE, aE, aF, aG, gF, n, aH, H, aI, aJ, gG, gH, aK, d float64
	var gI, C, g, gJ, f, gK, gL, gM, gN, gO, o, gP, gQ, p, gR, gS float64
	var gT, gU, gV, q, gW float64
	c = 0
	fo = m.G0
	a = fo - 1888
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = c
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
	h = int64(*(*uint32)(unsafe.Add(b, uint32(l2)+8)))
	if h != 72 {
		goto M
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = 1
	fp = 0
	fq = *(*int32)(unsafe.Add(b, _consts[5]))
	gD = *(*float64)(unsafe.Add(b, uint32(l2)))
	fr = *(*int32)(unsafe.Add(b, uint32(fq+base.I32_trunc_sat_f64_u(gD))))
	aD = base.F64_convert_i32_u(fr)
	*(*float64)(unsafe.Add(b, uint32(a)+1840)) = aD
	al = fp
	aE = aD
N:
	if al != 0 {
		goto n
	}
	if base.F64_ne(aE, float64(0)) != 0 {
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
O:
	m.G0 = a + 1888
	return
M:
	aL = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = aM
	Fn1690(m, a+1840, a+1584)
	b = m.M
	fs = m.ExcPending
	if fs == 0 {
		aN = *(*int64)(unsafe.Add(b, uint32(a)+1848))
		gE = *(*float64)(unsafe.Add(b, uint32(a)+1840))
		al = base.B2i32(aN != 1)
		aE = gE
		goto N
	}
a:
	return
n:
	I = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = I
	J = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = J
	aO = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = I
	Fn1683(m, a+1824, a+1568, a+1552)
	b = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	if h != 72 {
		goto P
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = aR
	Fn1227(m, a+1872, a+1488)
	b = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = aT
Q:
	D = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = D
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = a2
	aF = *(*float64)(unsafe.Add(b, uint32(a)+1840))
	K = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	aG = *(*float64)(unsafe.Add(b, uint32(a)+1824))
	if D != 1 {
		goto R
	}
	if K != 1 {
		goto c
	}
	if base.F64_eq(aF, aG) != 0 {
		goto b
	}
c:
	L = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = L
	N = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = N
	a7 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = L
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = ba
	Fn1685(m, a+1872, a+1440, a+1424, a+1408)
	b = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = 0
	if h != 72 {
		goto S
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = 1
	fz = *(*int32)(unsafe.Add(b, _consts[5]))
	gF = *(*float64)(unsafe.Add(b, uint32(l2)))
	fA = *(*int32)(unsafe.Add(b, uint32(fz+base.I32_trunc_sat_f64_u(gF))))
	*(*float64)(unsafe.Add(b, uint32(a)+1840)) = base.F64_convert_i32_u(fA)
T:
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = bf
	O = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = O
	if O == 1 {
		ao = a + 1776
		goto U
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = bh
	Fn1001(m, a+1872, a+1376)
	b = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	ao = a + 1872
U:
	n = *(*float64)(unsafe.Add(b, uint32(ao)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto V
	}
	aq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
W:
	aJ = base.F64_convert_i32_u(int32(uint32(aq) >> 1))
	s = *(*int32)(unsafe.Add(b, _consts[5]))
	e = base.I32_wrap_i64(h)
d:
	*(*float64)(unsafe.Add(b, uint32(a)+1872)) = aJ
	P = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = P
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	if bi != P {
		goto X
	}
	gG = *(*float64)(unsafe.Add(b, uint32(a)+1792))
	if base.F64_lt(gG, aJ) == 0 {
		goto b
	}
Y:
	r = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	if r != 1 {
		goto Z
	}
	gH = *(*float64)(unsafe.Add(b, uint32(a)+1792))
	*(*float64)(unsafe.Add(b, uint32(a)+1840)) = base.F64_add(gH, float64(1))
	E = a + 1840
o:
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = 1
	aK = *(*float64)(unsafe.Add(b, uint32(E)))
	d = base.F64_add(base.F64_add(aK, aK), float64(-1))
	*(*float64)(unsafe.Add(b, uint32(a)+1840)) = d
	if e != 72 {
		goto aa
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto p
	}
	k = base.I32_trunc_sat_f64_u(d)
ab:
	if 2147483646 < uint32(k) {
		goto q
	}
	if base.F64_ne(d, base.F64_convert_i32_u(k)) != 0 {
		goto q
	}
	gI = *(*float64)(unsafe.Add(b, uint32(l2)))
	as = base.I32_trunc_sat_f64_u(gI)
	F = s + as
	fH = *(*int32)(unsafe.Add(b, uint32(F)))
	if uint32(fH) <= uint32(k) {
		goto e
	}
	fI = *(*int32)(unsafe.Add(b, uint32(F)+8))
	if uint32(fI) <= uint32(k) {
		goto e
	}
	fJ = *(*int32)(unsafe.Add(b, uint32(F)+4))
	i = *(*int64)(unsafe.Add(b, uint32(s+fJ+k<<3)))
	if i == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(i) {
		goto ac
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = i
f:
	aa = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = aa
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = bQ
	if base.I32_wrap_i64(aa) != 0 {
		goto ad
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1616)) = base.F64_convert_i32_u(as)
	ab = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = ab
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = bR
	Fn1583(m, a+1728, a+1120, k)
	b = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
ad:
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = bT
ae:
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = 1
	g = base.F64_add(d, float64(1))
	*(*float64)(unsafe.Add(b, uint32(a)+1712)) = g
	if base.F64_gt(g, float64(-1)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto r
	}
	l = base.I32_trunc_sat_f64_u(g)
af:
	if 2147483646 < uint32(l) {
		goto s
	}
	if base.F64_ne(g, base.F64_convert_i32_u(l)) != 0 {
		goto s
	}
	gJ = *(*float64)(unsafe.Add(b, uint32(l2)))
	av = base.I32_trunc_sat_f64_u(gJ)
	G = s + av
	fQ = *(*int32)(unsafe.Add(b, uint32(G)))
	if uint32(fQ) <= uint32(l) {
		goto g
	}
	fR = *(*int32)(unsafe.Add(b, uint32(G)+8))
	if uint32(fR) <= uint32(l) {
		goto g
	}
	fS = *(*int32)(unsafe.Add(b, uint32(G)+4))
	j = *(*int64)(unsafe.Add(b, uint32(s+fS+l<<3)))
	if j == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(j) {
		goto ag
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = j
h:
	ad = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = ad
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = b2
	if base.I32_wrap_i64(ad) != 0 {
		goto ah
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1600)) = base.F64_convert_i32_u(av)
	ae = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = ae
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = b3
	Fn1583(m, a+1872, a+1072, l)
	b = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = b5
ah:
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = b7
	f = g
i:
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = cb
	Fn402(m, a+1872, a+1056, a+1040)
	b = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = 0
	af = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = af
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	if cc != af {
		goto ai
	}
	gK = *(*float64)(unsafe.Add(b, uint32(a)+1872))
	if base.F64_lt(gK, float64(0)) != 0 {
		goto t
	}
aj:
	ed = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	if ed != 1 {
		goto u
	}
	ee = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	if ee != 1 {
		goto u
	}
	gS = *(*float64)(unsafe.Add(b, uint32(a)+1712))
	gT = *(*float64)(unsafe.Add(b, uint32(a)+1776))
	if base.F64_lt(gS, gT) == 0 {
		goto b
	}
ak:
	ej = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = em
	Fn402(m, a+1872, a+960, a+944)
	b = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = 0
	ak = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = ak
	en = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	if en != ak {
		goto al
	}
	gU = *(*float64)(unsafe.Add(b, uint32(a)+1872))
	if base.F64_lt(gU, float64(0)) == 0 {
		goto b
	}
am:
	if base.I32_wrap_i64(r) != 1 {
		goto an
	}
	if e == 72 {
		goto ao
	}
	if e != 0 {
		goto ap
	}
	Fn2501(m, 42, 67560)
	b = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	aU = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = aV
	Fn2612(m, a+1744, a+1536, 111960, 1467584)
	b = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aZ
	Fn1693(m, a+1872, a+1520, a+1504)
	b = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = a1
	goto Q
b:
	fm = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(l0))) = fn
	goto O
R:
	am = base.I32_wrap_i64(K)
	an = base.I32_wrap_i64(D)
	if an&-129 != 67 {
		goto aq
	}
	if am&-129 == 67 {
		goto ar
	}
aq:
	if an != am {
		goto c
	}
	if base.I32_trunc_sat_f64_u(aF) != base.I32_trunc_sat_f64_u(aG) {
		goto c
	}
	goto b
ar:
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = a6
	fx = Fn2594(m, a+1472, a+1456)
	b = m.M
	if fx != 0 {
		goto b
	}
	goto c
S:
	bb = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = bc
	Fn1690(m, a+1872, a+1392)
	b = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = be
	goto T
V:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		ap = 0
		goto as
	}
	aH = float64(4.294967296e+09)
	H = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), aH)), n)
	if base.F64_lt(H, float64(0)) != 0 {
		goto at
	}
	aI = H
au:
	ap = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aI))
as:
	aq = ap
	goto W
at:
	aI = base.F64_add(H, aH)
	goto au
av:
	Fn2501(m, 42, 67560)
	b = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = bm
	fD = Fn2606(m, a+1360, a+1344)
	b = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	if fD != -1 {
		goto b
	}
	goto Y
Z:
	Q = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = Q
	R = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = R
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = R
	Fn1501(m, a+1872, a+1328, a+1312)
	b = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = S
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = bp
	if S == 1 {
		E = a + 1840
		goto o
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = br
	Fn1001(m, a+1872, a+1296)
	b = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	E = a + 1872
	goto o
e:
	Z = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = Z
	goto f
aa:
	C = base.F64_add(d, float64(1))
	if e&-129 == 67 {
		goto aw
	}
	by = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = bB
	Fn1683(m, a+1872, a+1280, a+1264)
	b = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = U
	*(*float64)(unsafe.Add(b, uint32(a)+1712)) = C
	V = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = T
	bC = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = V
	Fn1683(m, a+1872, a+1248, a+1232)
	b = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = bG
	f = C
	goto i
p:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ax
	}
	ar = 0
ay:
	k = ar
	goto ab
ax:
	ar = -1
	goto ay
q:
	bs = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = bv
	Fn1683(m, a+1872, a+1152, a+1136)
	b = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = bx
	goto ae
ac:
	if i&4398046511104 != 0 {
		at = a + 1872
		*(*int64)(unsafe.Add(b, uint32(at)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(at))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1872)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto f
aw:
	bH = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = bK
	Fn1086(m, a+1872, a+1216, a+1200)
	b = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = X
	*(*float64)(unsafe.Add(b, uint32(a)+1712)) = C
	Y = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = W
	bL = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = Y
	Fn1086(m, a+1872, a+1184, a+1168)
	b = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = bP
	f = C
	goto i
r:
	if base.F64_gt(g, float64(0)) != 0 {
		goto az
	}
	au = 0
aA:
	l = au
	goto af
az:
	au = -1
	goto aA
g:
	ac = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = ac
	goto h
s:
	bW = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = bZ
	Fn1683(m, a+1872, a+1104, a+1088)
	b = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = b1
	f = g
	goto i
ag:
	if j&4398046511104 != 0 {
		aw = a + 1872
		*(*int64)(unsafe.Add(b, uint32(aw)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1872)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto h
t:
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	if ch != 1 {
		goto v
	}
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	if ci != 1 {
		goto v
	}
	gL = *(*float64)(unsafe.Add(b, uint32(a)+1712))
	gM = *(*float64)(unsafe.Add(b, uint32(a)+1776))
	if base.F64_lt(gL, gM) != 0 {
		goto w
	}
j:
	if base.I32_wrap_i64(r) != 1 {
		goto aB
	}
	if e == 72 {
		goto aC
	}
	if e != 0 {
		goto aD
	}
	Fn2501(m, 42, 67560)
	b = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = cg
	fW = Fn2606(m, a+1024, a+1008)
	b = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	if fW != 1 {
		goto aj
	}
	goto t
w:
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = cq
	Fn402(m, a+1872, a+592, a+576)
	b = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = 0
	ag = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = ag
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	if cr != ag {
		goto aE
	}
	gN = *(*float64)(unsafe.Add(b, uint32(a)+1872))
	if base.F64_lt(gN, float64(0)) == 0 {
		goto j
	}
aF:
	if base.I32_wrap_i64(r) != 1 {
		goto aG
	}
	if e == 72 {
		goto aH
	}
	if e != 0 {
		goto aI
	}
	Fn2501(m, 42, 67560)
	b = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = cm
	fY = Fn2606(m, a+624, a+608)
	b = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	if fY != -1 {
		goto j
	}
	goto w
aE:
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = cv
	f1 = Fn2606(m, a+560, a+544)
	b = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	if f1 != 1 {
		goto j
	}
	goto aF
aJ:
	Fn2501(m, 42, 67560)
	b = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cY = *(*int64)(unsafe.Add(b, uint32(u)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(u)))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = cZ
	if e == 72 {
		goto aK
	}
	if e != 0 {
		goto aL
	}
	Fn2501(m, 42, 67560)
	b = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	if h == 0 {
		goto aJ
	}
	cQ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cV
	Fn1126(m, a+1872, a+256, a+240, a+224)
	b = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = cX
	u = a + 1696
	goto k
aI:
	cI = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cN
	Fn1126(m, a+1872, a+144, a+128, a+112)
	b = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = cP
	u = a + 1728
	goto k
aH:
	gO = *(*float64)(unsafe.Add(b, uint32(l2)))
	o = *(*float64)(unsafe.Add(b, uint32(a)+1792))
	if base.F64_gt(o, float64(-1)) == 0 {
		goto x
	}
	if base.F64_lt(o, float64(4.294967296e+09)) == 0 {
		goto x
	}
	t = base.I32_trunc_sat_f64_u(o)
aM:
	if 2147483646 < uint32(t) {
		goto y
	}
	if base.F64_ne(o, base.F64_convert_i32_u(t)) != 0 {
		goto y
	}
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cx
	Fn2578(m, base.I32_trunc_sat_f64_u(gO), t, a+160)
	b = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = cz
aN:
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = cH
	u = a + 1728
	goto k
x:
	if base.F64_gt(o, float64(0)) != 0 {
		goto aO
	}
	ax = 0
aP:
	t = ax
	goto aM
aO:
	ax = -1
	goto aP
y:
	cA = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cF
	Fn1126(m, a+1696, a+208, a+192, a+176)
	b = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	goto aN
z:
	ah = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = ah
	goto d
aL:
	de = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = de
	df = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a))) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = dj
	Fn1126(m, a+1872, a+32, a+16, a)
	b = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = dl
	goto z
aK:
	gP = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.F64_gt(f, float64(-1)) == 0 {
		goto A
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto A
	}
	v = base.I32_trunc_sat_f64_u(f)
aQ:
	if 2147483646 < uint32(v) {
		goto B
	}
	if base.F64_ne(f, base.F64_convert_i32_u(v)) != 0 {
		goto B
	}
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c1
	Fn2578(m, base.I32_trunc_sat_f64_u(gP), v, a+48)
	b = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = c3
aR:
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = dd
	goto z
A:
	if base.F64_gt(f, float64(0)) != 0 {
		goto aS
	}
	ay = 0
aT:
	v = ay
	goto aQ
aS:
	ay = -1
	goto aT
B:
	c4 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c9
	Fn1126(m, a+1872, a+96, a+80, a+64)
	b = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = db
	goto aR
aU:
	Fn2501(m, 42, 67560)
	b = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dQ = *(*int64)(unsafe.Add(b, uint32(x)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(x)))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = dR
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1728)) = d
	if e == 72 {
		goto aV
	}
	if e != 0 {
		goto aW
	}
	Fn2501(m, 42, 67560)
	b = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	if h == 0 {
		goto aU
	}
	dI = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = dN
	Fn1126(m, a+1872, a+528, a+512, a+496)
	b = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = dP
	x = a + 1696
	goto l
aD:
	dA = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = dF
	Fn1126(m, a+1872, a+416, a+400, a+384)
	b = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = dH
	x = a + 1728
	goto l
aC:
	gQ = *(*float64)(unsafe.Add(b, uint32(l2)))
	p = *(*float64)(unsafe.Add(b, uint32(a)+1792))
	if base.F64_gt(p, float64(-1)) == 0 {
		goto C
	}
	if base.F64_lt(p, float64(4.294967296e+09)) == 0 {
		goto C
	}
	w = base.I32_trunc_sat_f64_u(p)
aX:
	if 2147483646 < uint32(w) {
		goto D
	}
	if base.F64_ne(p, base.F64_convert_i32_u(w)) != 0 {
		goto D
	}
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dn
	Fn2578(m, base.I32_trunc_sat_f64_u(gQ), w, a+432)
	b = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = dp
aY:
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = dz
	x = a + 1728
	goto l
C:
	if base.F64_gt(p, float64(0)) != 0 {
		goto aZ
	}
	az = 0
a0:
	w = az
	goto aX
aZ:
	az = -1
	goto a0
D:
	dq = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = dv
	Fn1126(m, a+1872, a+480, a+464, a+448)
	b = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = dx
	goto aY
E:
	*(*float64)(unsafe.Add(b, uint32(a)+1792)) = d
	aj = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = aj
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = ec
	goto d
aW:
	d4 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = d9
	Fn1126(m, a+1872, a+304, a+288, a+272)
	b = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = eb
	goto E
aV:
	gR = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.F64_gt(d, float64(-1)) == 0 {
		goto F
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto F
	}
	y = base.I32_trunc_sat_f64_u(d)
a1:
	if 2147483646 < uint32(y) {
		goto G
	}
	if base.F64_ne(d, base.F64_convert_i32_u(y)) != 0 {
		goto G
	}
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = dT
	Fn2578(m, base.I32_trunc_sat_f64_u(gR), y, a+320)
	b = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = dV
a2:
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = d3
	goto E
F:
	if base.F64_gt(d, float64(0)) != 0 {
		goto a3
	}
	aA = 0
a4:
	y = aA
	goto a1
a3:
	aA = -1
	goto a4
G:
	dW = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = d1
	Fn1126(m, a+1680, a+368, a+352, a+336)
	b = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	goto a2
u:
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = ei
	gn = Fn2606(m, a+992, a+976)
	b = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	if gn != -1 {
		goto b
	}
	goto ak
al:
	eo = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = er
	gr = Fn2606(m, a+928, a+912)
	b = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	if gr != 1 {
		goto b
	}
	goto am
m:
	eW = *(*int64)(unsafe.Add(b, uint32(A)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(A)))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = eX
	if e == 72 {
		goto a5
	}
	if e != 0 {
		goto a6
	}
	Fn2501(m, 42, 67560)
	b = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	if h == 0 {
		goto av
	}
	eO = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = eT
	Fn1126(m, a+1872, a+896, a+880, a+864)
	b = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = eV
	A = a + 1680
	goto m
ap:
	eG = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = eL
	Fn1126(m, a+1872, a+784, a+768, a+752)
	b = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = eN
	A = a + 1744
	goto m
ao:
	gV = *(*float64)(unsafe.Add(b, uint32(l2)))
	q = *(*float64)(unsafe.Add(b, uint32(a)+1792))
	if base.F64_gt(q, float64(-1)) == 0 {
		goto H
	}
	if base.F64_lt(q, float64(4.294967296e+09)) == 0 {
		goto H
	}
	z = base.I32_trunc_sat_f64_u(q)
a7:
	if 2147483646 < uint32(z) {
		goto I
	}
	if base.F64_ne(q, base.F64_convert_i32_u(z)) != 0 {
		goto I
	}
	es = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = et
	Fn2578(m, base.I32_trunc_sat_f64_u(gV), z, a+800)
	b = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = ev
a8:
	eE = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = eF
	A = a + 1744
	goto m
H:
	if base.F64_gt(q, float64(0)) != 0 {
		goto a9
	}
	aB = 0
ba:
	z = aB
	goto a7
a9:
	aB = -1
	goto ba
I:
	ew = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = eB
	Fn1126(m, a+1872, a+848, a+832, a+816)
	b = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = eD
	goto a8
J:
	fk = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = fl
	goto d
a6:
	fc = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = fh
	Fn1126(m, a+1872, a+672, a+656, a+640)
	b = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = fj
	goto J
a5:
	gW = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.F64_gt(f, float64(-1)) == 0 {
		goto K
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto K
	}
	B = base.I32_trunc_sat_f64_u(f)
bb:
	if 2147483646 < uint32(B) {
		goto L
	}
	if base.F64_ne(f, base.F64_convert_i32_u(B)) != 0 {
		goto L
	}
	eY = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = eZ
	Fn2578(m, base.I32_trunc_sat_f64_u(gW), B, a+688)
	b = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = e1
bc:
	fa = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = fb
	goto J
K:
	if base.F64_gt(f, float64(0)) != 0 {
		goto bd
	}
	aC = 0
be:
	B = aC
	goto bb
bd:
	aC = -1
	goto be
L:
	e2 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = e7
	Fn1126(m, a+1872, a+736, a+720, a+704)
	b = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = e9
	goto bc
}
func Fn572(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, aj, cc, cd, ce, cf, ak, cg, ch, ci, cj, f, ck, N, al, cl int64
	var cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, O, cz, cA int64
	var am, an, ao, ap, aq, cB, cC, cD, cE, ar, as, cF, cG, cH, cI, at int64
	var au, cJ, cK, cL, cM, av, cN, cO, cP, cQ, g, cR, P, aw, cS, cT int64
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, Q, c6, c7, ax int64
	var ay, az, aA, aB, c8, c9, da, db, aC, aD, dc, dd, de, df, aE, aF int64
	var dg, dh, di, dj, aG, dk, dl, dm, dn, aH, do, dp, dq, dr, h, ds int64
	var R, aI, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG int64
	var S, dH, dI, aJ, aK, aL, aM, aN, dJ, dK, dL, dM, aO, aP, dN, dO int64
	var dP, dQ, aQ, aR, dR, dS, dT, dU, aS, dV, dW, dX, dY, i, dZ, T int64
	var aT, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, U int64
	var ee, ef, aU, aV, aW, aX, aY, eg, eh, ei, ej, aZ, a0, ek, el, em int64
	var en, a1, a2, eo, ep, eq, er, a3, es, et, eu, ev, j, ew, V, a4 int64
	var ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, W, eL int64
	var eM, a5, a6, a7, eN, eO, eP, eQ, a8, a9, ba, bb, eR, eS, eT, eU int64
	var bc, bd, eV, eW, eX, eY, be int64
	var eZ, b, e, c, A, bf, e0, X, e1, e2, bg, k, bh, Y, e3, e4 int32
	var e5, e6, bi, e7, e8, e9, fa, fb, bj, fc, bk, bl, fd, fe, B, ff int32
	var bm, C, fg, fh, fi, fj, Z, fk, fl, bn, l, bo, aa, fm, fn, fo int32
	var fp, bp, fq, fr, fs, ft, fu, bq, fv, br, bs, fw, fx, D, fy, bt int32
	var E, fz, fA, fB, fC, fD, fE, F, bu, fF, ab, fG, fH, bv, n, bw int32
	var ac, fI, fJ, fK, fL, bx, fM, fN, fO, fP, fQ, by, fR, bz, bA, fS int32
	var fT, G, fU, bB, H, fV, fW, fX, fY, ad, fZ, f0, bC, o, bD, ae int32
	var f1, f2, f3, f4, bE, f5, f6, f7, f8, f9, bF, ga, bG, bH, gb, gc int32
	var I, gd, bI, J, ge, gf, gg, gh, af, gi, gj, bJ, p, bK, ag, gk int32
	var gl, gm, gn, bL, gp, gq, gr, gs, gt, bM, gu, bN, bO, gv, gw, K int32
	var gx, bP, L, gy, gz, gA, gB, gC, gD, gE int32
	var ah, bQ, bR, gF, gG, q, gH, bS, gI, bT, bU, v, bV, gJ, gK, r float64
	var gL, bW, gM, bX, bY, w, ai, bZ, b0, gN, gO, s, gP, b1, gQ, b2 float64
	var b3, x, b4, gR, gS, t, gT, b5, gU, b6, b7, y, b8, gV, gW, u float64
	var gX, b9, gY, ca, cb, z float64
	d = 0
	eZ = m.G0
	b = eZ - 2128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = d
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
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = d
	e = *(*int32)(unsafe.Add(a, _consts[5]))
	c = e + l1
d:
	ah = *(*float64)(unsafe.Add(a, uint32(c)+1848))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1856)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = base.I64_extend_i32_u(A)
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = ah
	bQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aj != 1 {
		goto ab
	}
	if A != 1 {
		goto b
	}
	if base.F64_ne(bQ, ah) != 0 {
		goto b
	}
r:
	bR = *(*float64)(unsafe.Add(a, uint32(c)+1816))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = bR
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1824)))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = base.I64_extend_i32_u(X) & 255
	gF = *(*float64)(unsafe.Add(a, uint32(c)+1800))
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1808)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = gF
	if ak != 1 {
		goto ac
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ch
ad:
	gG = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	e2 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1808)) = uint8(e2)
	q = base.F64_add(gG, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(c)+1800)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = q
	if X&255 != 72 {
		goto ae
	}
	if base.F64_gt(q, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(q, float64(4.294967296e+09)) == 0 {
		goto s
	}
	k = base.I32_trunc_sat_f64_u(q)
af:
	if 2147483646 < uint32(k) {
		goto t
	}
	if base.F64_ne(q, base.F64_convert_i32_u(k)) != 0 {
		goto t
	}
	bh = base.I32_trunc_sat_f64_u(bR)
	Y = e + bh
	e3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(e3) <= uint32(k) {
		goto e
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(e4) <= uint32(k) {
		goto e
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	f = *(*int64)(unsafe.Add(a, uint32(e+e5+k<<3)))
	if f == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(f) {
		goto ag
	}
	e6 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1856)) = uint8(e6)
	*(*int64)(unsafe.Add(a, uint32(c)+1848)) = f
u:
	bU = *(*float64)(unsafe.Add(a, uint32(c)+1816))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = bU
	am = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1808)))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = am
	v = *(*float64)(unsafe.Add(a, uint32(c)+1800))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = v
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1824)))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = base.I64_extend_i32_u(B)
	if am != 1 {
		goto ah
	}
	if B == 72 {
		goto ai
	}
	if B != 0 {
		goto aj
	}
	Fn2501(m, 42, 67560)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ai = *(*float64)(unsafe.Add(a, uint32(c)+1928))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1936)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = base.I64_extend_i32_u(F)
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = ai
	bZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aG != 1 {
		goto ak
	}
	if F != 1 {
		goto c
	}
	if base.F64_ne(bZ, ai) != 0 {
		goto c
	}
v:
	b0 = *(*float64)(unsafe.Add(a, uint32(c)+1880))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = b0
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1888)))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = base.I64_extend_i32_u(ab) & 255
	gN = *(*float64)(unsafe.Add(a, uint32(c)+1864))
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1872)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aH
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = gN
	if aH != 1 {
		goto al
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dp
am:
	gO = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	fH = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1872)) = uint8(fH)
	s = base.F64_add(gO, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(c)+1864)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = s
	if ab&255 != 72 {
		goto an
	}
	if base.F64_gt(s, float64(-1)) == 0 {
		goto w
	}
	if base.F64_lt(s, float64(4.294967296e+09)) == 0 {
		goto w
	}
	n = base.I32_trunc_sat_f64_u(s)
ao:
	if 2147483646 < uint32(n) {
		goto x
	}
	if base.F64_ne(s, base.F64_convert_i32_u(n)) != 0 {
		goto x
	}
	bw = base.I32_trunc_sat_f64_u(b0)
	ac = e + bw
	fI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(fI) <= uint32(n) {
		goto f
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if uint32(fJ) <= uint32(n) {
		goto f
	}
	fK = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	h = *(*int64)(unsafe.Add(a, uint32(e+fK+n<<3)))
	if h == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(h) {
		goto ap
	}
	fL = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1936)) = uint8(fL)
	*(*int64)(unsafe.Add(a, uint32(c)+1928)) = h
y:
	b3 = *(*float64)(unsafe.Add(a, uint32(c)+1880))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = b3
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1872)))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aJ
	x = *(*float64)(unsafe.Add(a, uint32(c)+1864))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = x
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1888)))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = base.I64_extend_i32_u(G)
	if aJ != 1 {
		goto aq
	}
	if G == 72 {
		goto ar
	}
	if G != 0 {
		goto as
	}
	Fn2501(m, 42, 67560)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn2501(m, 42, 67560)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Fn2501(m, 42, 67560)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	bf = base.I32_wrap_i64(aj)
	if bf&-129 != 67 {
		goto av
	}
	if A&127 == 67 {
		goto aw
	}
av:
	if bf != A {
		goto b
	}
	if base.I32_trunc_sat_f64_u(bQ) == base.I32_trunc_sat_f64_u(ah) {
		goto r
	}
	goto b
aw:
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cf
	e0 = Fn2594(m, b+1488, b+1472)
	a = m.M
	if e0 == 0 {
		goto b
	}
	goto r
ac:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cj
	Fn989(m, b+1904, b+1456)
	a = m.M
	e1 = m.ExcPending
	if e1 == 0 {
		goto ad
	}
a:
	return
z:
	*(*uint8)(unsafe.Add(a, uint32(c)+1856)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(c)+1848)) = bT
	if uint32(base.I32_wrap_i64(O)) < 3 {
		goto u
	}
	fb = 0
	bj = *(*int32)(unsafe.Add(a, _consts[11]))
	if bj == fb {
		goto A
	}
	if uint32(l1) < uint32(bj) {
		goto ax
	}
	fc = *(*int32)(unsafe.Add(a, _consts[12]))
	bk = int32(uint32(l1) >> 5)
	bl = fc + bk&134217472 + bk&224
	cz = *(*int64)(unsafe.Add(a, uint32(bl)))
	cA = *(*int64)(unsafe.Add(a, uint32(bl)+16))
	if cz&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(cA^-1) == 0 {
		goto A
	}
ax:
	fd = *(*int32)(unsafe.Add(a, _consts[13]))
	fe = 1
	*(*uint8)(unsafe.Add(a, uint32(fd+int32(uint32(l1)>>9)))) = uint8(fe)
A:
	goto u
g:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	gI = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	bT = gI
	O = cy
	goto z
ae:
	if X&127 != 67 {
		goto ay
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ct
	Fn1086(m, b+2112, b+1408, b+1392)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto g
s:
	if base.F64_gt(q, float64(0)) != 0 {
		goto az
	}
	bg = 0
aA:
	k = bg
	goto af
az:
	bg = -1
	goto aA
t:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cp
	Fn1683(m, b+2112, b+1376, b+1360)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	goto g
e:
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(bh)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = al
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cl
	Fn1583(m, b+2112, b+1344, k)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	goto g
ag:
	if f&4398046511104 == 0 {
		goto aB
	}
	bi = b + 2112
	*(*int64)(unsafe.Add(a, uint32(bi)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bi))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	ck = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2120)))
	gH = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	bS = gH
	N = ck
aC:
	if base.I32_wrap_i64(N) != 0 {
		bT = bS
		O = N
		goto z
	}
	goto e
aB:
	bS = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	N = int64(uint64(f)>>43) & 255
	goto aC
ay:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cx
	Fn1683(m, b+2112, b+1440, b+1424)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	goto g
h:
	bV = *(*float64)(unsafe.Add(a, uint32(c)+1816))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = bV
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1824)))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = base.I64_extend_i32_u(Z) & 255
	gJ = *(*float64)(unsafe.Add(a, uint32(c)+1800))
	av = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1808)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = av
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = gJ
	if av != 1 {
		goto aD
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cO
aE:
	gK = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	fl = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1808)) = uint8(fl)
	r = base.F64_add(gK, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(c)+1800)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = r
	if Z&255 != 72 {
		goto aF
	}
	if base.F64_gt(r, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(r, float64(4.294967296e+09)) == 0 {
		goto B
	}
	l = base.I32_trunc_sat_f64_u(r)
aG:
	if 2147483646 < uint32(l) {
		goto C
	}
	if base.F64_ne(r, base.F64_convert_i32_u(l)) != 0 {
		goto C
	}
	bo = base.I32_trunc_sat_f64_u(bV)
	aa = e + bo
	fm = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(fm) <= uint32(l) {
		goto i
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if uint32(fn) <= uint32(l) {
		goto i
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	g = *(*int64)(unsafe.Add(a, uint32(e+fo+l<<3)))
	if g == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(g) {
		goto aH
	}
	fp = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1840)) = uint8(fp)
	*(*int64)(unsafe.Add(a, uint32(c)+1832)) = g
D:
	bY = *(*float64)(unsafe.Add(a, uint32(c)+1816))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = bY
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1808)))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ax
	w = *(*float64)(unsafe.Add(a, uint32(c)+1800))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = w
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1824)))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = base.I64_extend_i32_u(D)
	if ax != 1 {
		goto aI
	}
	if D == 72 {
		goto aJ
	}
	if D != 0 {
		goto aK
	}
	Fn2501(m, 42, 67560)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	if B == 0 {
		goto au
	}
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = at
	au = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = au
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = au
	Fn1126(m, b+2112, b+1328, b+1312, b+1296)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	goto h
aj:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ar
	as = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = as
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = as
	Fn1126(m, b+2112, b+1216, b+1200, b+1184)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	goto h
ai:
	if base.F64_gt(v, float64(-1)) == 0 {
		goto E
	}
	if base.F64_lt(v, float64(4.294967296e+09)) == 0 {
		goto E
	}
	C = base.I32_trunc_sat_f64_u(v)
aL:
	if 2147483646 < uint32(C) {
		goto F
	}
	if base.F64_ne(v, base.F64_convert_i32_u(C)) != 0 {
		goto F
	}
	an = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = an
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = an
	Fn2578(m, base.I32_trunc_sat_f64_u(bU), C, b+1232)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	goto h
E:
	if base.F64_gt(v, float64(0)) != 0 {
		goto aM
	}
	bm = 0
aN:
	C = bm
	goto aL
aM:
	bm = -1
	goto aN
F:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ap
	aq = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aq
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aq
	Fn1126(m, b+2112, b+1280, b+1264, b+1248)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	goto h
aD:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cQ
	Fn989(m, b+1904, b+1168)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto aE
G:
	*(*uint8)(unsafe.Add(a, uint32(c)+1840)) = uint8(Q)
	*(*float64)(unsafe.Add(a, uint32(c)+1832)) = bX
	if uint32(base.I32_wrap_i64(Q)) < 3 {
		goto D
	}
	fu = 0
	bq = *(*int32)(unsafe.Add(a, _consts[11]))
	if bq == fu {
		goto H
	}
	if uint32(l1) < uint32(bq) {
		goto aO
	}
	fv = *(*int32)(unsafe.Add(a, _consts[12]))
	br = int32(uint32(l1) >> 5)
	bs = fv + br&134217472 + br&224
	c6 = *(*int64)(unsafe.Add(a, uint32(bs)))
	c7 = *(*int64)(unsafe.Add(a, uint32(bs)+16))
	if c6&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(c7^-1) == 0 {
		goto H
	}
aO:
	fw = *(*int32)(unsafe.Add(a, _consts[13]))
	fx = 1
	*(*uint8)(unsafe.Add(a, uint32(fw+int32(uint32(l1)>>9)))) = uint8(fx)
H:
	goto D
j:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	gM = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	bX = gM
	Q = c5
	goto G
aF:
	if Z&127 != 67 {
		goto aP
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c0
	Fn1086(m, b+2112, b+1120, b+1104)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	goto j
B:
	if base.F64_gt(r, float64(0)) != 0 {
		goto aQ
	}
	bn = 0
aR:
	l = bn
	goto aG
aQ:
	bn = -1
	goto aR
C:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cW
	Fn1683(m, b+2112, b+1088, b+1072)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	goto j
i:
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(bo)
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aw
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cS
	Fn1583(m, b+2112, b+1056, l)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto j
aH:
	if g&4398046511104 == 0 {
		goto aS
	}
	bp = b + 2112
	*(*int64)(unsafe.Add(a, uint32(bp)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bp))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	cR = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2120)))
	gL = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	bW = gL
	P = cR
aT:
	if base.I32_wrap_i64(P) != 0 {
		bX = bW
		Q = P
		goto G
	}
	goto i
aS:
	bW = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	P = int64(uint64(g)>>43) & 255
	goto aT
aP:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c4
	Fn1683(m, b+2112, b+1152, b+1136)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	goto j
aI:
	if D == 0 {
		goto at
	}
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = aE
	aF = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aF
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aF
	Fn1126(m, b+2112, b+1040, b+1024, b+1008)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	goto d
aK:
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = aC
	aD = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aD
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aD
	Fn1126(m, b+2112, b+928, b+912, b+896)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	goto d
aJ:
	if base.F64_gt(w, float64(-1)) == 0 {
		goto I
	}
	if base.F64_lt(w, float64(4.294967296e+09)) == 0 {
		goto I
	}
	E = base.I32_trunc_sat_f64_u(w)
aU:
	if 2147483646 < uint32(E) {
		goto J
	}
	if base.F64_ne(w, base.F64_convert_i32_u(E)) != 0 {
		goto J
	}
	ay = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ay
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ay
	Fn2578(m, base.I32_trunc_sat_f64_u(bY), E, b+944)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	goto d
I:
	if base.F64_gt(w, float64(0)) != 0 {
		goto aV
	}
	bt = 0
aW:
	E = bt
	goto aU
aV:
	bt = -1
	goto aW
J:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = aA
	aB = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aB
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aB
	Fn1126(m, b+2112, b+992, b+976, b+960)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	goto d
c:
	be = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = be
	*(*int64)(unsafe.Add(a, uint32(l0))) = be
	m.G0 = b + 2128
	return
aX:
	Fn2501(m, 42, 67560)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	Fn2501(m, 42, 67560)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	Fn2501(m, 42, 67560)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	bu = base.I32_wrap_i64(aG)
	if bu&-129 != 67 {
		goto a0
	}
	if F&127 == 67 {
		goto a1
	}
a0:
	if bu != F {
		goto c
	}
	if base.I32_trunc_sat_f64_u(bZ) == base.I32_trunc_sat_f64_u(ai) {
		goto v
	}
	goto c
a1:
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dn
	fF = Fn2594(m, b+880, b+864)
	a = m.M
	if fF == 0 {
		goto c
	}
	goto v
al:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dr
	Fn989(m, b+1904, b+848)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	goto am
K:
	*(*uint8)(unsafe.Add(a, uint32(c)+1936)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(c)+1928)) = b2
	if uint32(base.I32_wrap_i64(S)) < 3 {
		goto y
	}
	fQ = 0
	by = *(*int32)(unsafe.Add(a, _consts[11]))
	if by == fQ {
		goto L
	}
	if uint32(l1) < uint32(by) {
		goto a2
	}
	fR = *(*int32)(unsafe.Add(a, _consts[12]))
	bz = int32(uint32(l1) >> 5)
	bA = fR + bz&134217472 + bz&224
	dH = *(*int64)(unsafe.Add(a, uint32(bA)))
	dI = *(*int64)(unsafe.Add(a, uint32(bA)+16))
	if dH&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(dI^-1) == 0 {
		goto L
	}
a2:
	fS = *(*int32)(unsafe.Add(a, _consts[13]))
	fT = 1
	*(*uint8)(unsafe.Add(a, uint32(fS+int32(uint32(l1)>>9)))) = uint8(fT)
L:
	goto y
k:
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	gQ = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	b2 = gQ
	S = dG
	goto K
an:
	if ab&127 != 67 {
		goto a3
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dB
	Fn1086(m, b+2112, b+800, b+784)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	goto k
w:
	if base.F64_gt(s, float64(0)) != 0 {
		goto a4
	}
	bv = 0
a5:
	n = bv
	goto ao
a4:
	bv = -1
	goto a5
x:
	du = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dx
	Fn1683(m, b+2112, b+768, b+752)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	goto k
f:
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_u(bw)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aI
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dt
	Fn1583(m, b+2112, b+736, n)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	goto k
ap:
	if h&4398046511104 == 0 {
		goto a6
	}
	bx = b + 2112
	*(*int64)(unsafe.Add(a, uint32(bx)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bx))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	ds = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2120)))
	gP = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	b1 = gP
	R = ds
a7:
	if base.I32_wrap_i64(R) != 0 {
		b2 = b1
		S = R
		goto K
	}
	goto f
a6:
	b1 = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	R = int64(uint64(h)>>43) & 255
	goto a7
a3:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dF
	Fn1683(m, b+2112, b+832, b+816)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	goto k
l:
	b4 = *(*float64)(unsafe.Add(a, uint32(c)+1880))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = b4
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1888)))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = base.I64_extend_i32_u(ad) & 255
	gR = *(*float64)(unsafe.Add(a, uint32(c)+1864))
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1872)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = gR
	if aS != 1 {
		goto a8
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dW
a9:
	gS = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	f0 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1872)) = uint8(f0)
	t = base.F64_add(gS, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(c)+1864)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = t
	if ad&255 != 72 {
		goto ba
	}
	if base.F64_gt(t, float64(-1)) == 0 {
		goto M
	}
	if base.F64_lt(t, float64(4.294967296e+09)) == 0 {
		goto M
	}
	o = base.I32_trunc_sat_f64_u(t)
bb:
	if 2147483646 < uint32(o) {
		goto N
	}
	if base.F64_ne(t, base.F64_convert_i32_u(o)) != 0 {
		goto N
	}
	bD = base.I32_trunc_sat_f64_u(b4)
	ae = e + bD
	f1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(f1) <= uint32(o) {
		goto m
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if uint32(f2) <= uint32(o) {
		goto m
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+f3+o<<3)))
	if i == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(i) {
		goto bc
	}
	f4 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1920)) = uint8(f4)
	*(*int64)(unsafe.Add(a, uint32(c)+1912)) = i
O:
	b7 = *(*float64)(unsafe.Add(a, uint32(c)+1880))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = b7
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1872)))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aU
	y = *(*float64)(unsafe.Add(a, uint32(c)+1864))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = y
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1888)))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = base.I64_extend_i32_u(I)
	if aU != 1 {
		goto bd
	}
	if I == 72 {
		goto be
	}
	if I != 0 {
		goto bf
	}
	Fn2501(m, 42, 67560)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	if G == 0 {
		goto aZ
	}
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = aQ
	aR = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aR
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aR
	Fn1126(m, b+2112, b+720, b+704, b+688)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	goto l
as:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = aO
	aP = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aP
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aP
	Fn1126(m, b+2112, b+608, b+592, b+576)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	goto l
ar:
	if base.F64_gt(x, float64(-1)) == 0 {
		goto P
	}
	if base.F64_lt(x, float64(4.294967296e+09)) == 0 {
		goto P
	}
	H = base.I32_trunc_sat_f64_u(x)
bg:
	if 2147483646 < uint32(H) {
		goto Q
	}
	if base.F64_ne(x, base.F64_convert_i32_u(H)) != 0 {
		goto Q
	}
	aK = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aK
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aK
	Fn2578(m, base.I32_trunc_sat_f64_u(b3), H, b+624)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	goto l
P:
	if base.F64_gt(x, float64(0)) != 0 {
		goto bh
	}
	bB = 0
bi:
	H = bB
	goto bg
bh:
	bB = -1
	goto bi
Q:
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aM
	aN = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aN
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aN
	Fn1126(m, b+2112, b+672, b+656, b+640)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	goto l
a8:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dY
	Fn989(m, b+1904, b+560)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	goto a9
R:
	*(*uint8)(unsafe.Add(a, uint32(c)+1920)) = uint8(U)
	*(*float64)(unsafe.Add(a, uint32(c)+1912)) = b6
	if uint32(base.I32_wrap_i64(U)) < 3 {
		goto O
	}
	f9 = 0
	bF = *(*int32)(unsafe.Add(a, _consts[11]))
	if bF == f9 {
		goto S
	}
	if uint32(l1) < uint32(bF) {
		goto bj
	}
	ga = *(*int32)(unsafe.Add(a, _consts[12]))
	bG = int32(uint32(l1) >> 5)
	bH = ga + bG&134217472 + bG&224
	ee = *(*int64)(unsafe.Add(a, uint32(bH)))
	ef = *(*int64)(unsafe.Add(a, uint32(bH)+16))
	if ee&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ef^-1) == 0 {
		goto S
	}
bj:
	gb = *(*int32)(unsafe.Add(a, _consts[13]))
	gc = 1
	*(*uint8)(unsafe.Add(a, uint32(gb+int32(uint32(l1)>>9)))) = uint8(gc)
S:
	goto O
n:
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	gU = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	b6 = gU
	U = ed
	goto R
ba:
	if ad&127 != 67 {
		goto bk
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d8
	Fn1086(m, b+2112, b+512, b+496)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	goto n
M:
	if base.F64_gt(t, float64(0)) != 0 {
		goto bl
	}
	bC = 0
bm:
	o = bC
	goto bb
bl:
	bC = -1
	goto bm
N:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d4
	Fn1683(m, b+2112, b+480, b+464)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	goto n
m:
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(bD)
	aT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aT
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d0
	Fn1583(m, b+2112, b+448, o)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	goto n
bc:
	if i&4398046511104 == 0 {
		goto bn
	}
	bE = b + 2112
	*(*int64)(unsafe.Add(a, uint32(bE)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	dZ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2120)))
	gT = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	b5 = gT
	T = dZ
bo:
	if base.I32_wrap_i64(T) != 0 {
		b6 = b5
		U = T
		goto R
	}
	goto m
bn:
	b5 = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	T = int64(uint64(i)>>43) & 255
	goto bo
bk:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ec
	Fn1683(m, b+2112, b+544, b+528)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	goto n
o:
	b8 = *(*float64)(unsafe.Add(a, uint32(c)+1880))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = b8
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1888)))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = base.I64_extend_i32_u(af) & 255
	gV = *(*float64)(unsafe.Add(a, uint32(c)+1864))
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1872)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = a3
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = gV
	if a3 != 1 {
		goto bp
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = et
bq:
	gW = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	gj = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1872)) = uint8(gj)
	u = base.F64_add(gW, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(c)+1864)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = u
	if af&255 != 72 {
		goto br
	}
	if base.F64_gt(u, float64(-1)) == 0 {
		goto T
	}
	if base.F64_lt(u, float64(4.294967296e+09)) == 0 {
		goto T
	}
	p = base.I32_trunc_sat_f64_u(u)
bs:
	if 2147483646 < uint32(p) {
		goto U
	}
	if base.F64_ne(u, base.F64_convert_i32_u(p)) != 0 {
		goto U
	}
	bK = base.I32_trunc_sat_f64_u(b8)
	ag = e + bK
	gk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(gk) <= uint32(p) {
		goto p
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if uint32(gl) <= uint32(p) {
		goto p
	}
	gm = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+gm+p<<3)))
	if j == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(j) {
		goto bt
	}
	gn = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1904)) = uint8(gn)
	*(*int64)(unsafe.Add(a, uint32(c)+1896)) = j
V:
	cb = *(*float64)(unsafe.Add(a, uint32(c)+1880))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = cb
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1872)))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = a5
	z = *(*float64)(unsafe.Add(a, uint32(c)+1864))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = z
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1888)))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = base.I64_extend_i32_u(K)
	if a5 != 1 {
		goto bu
	}
	if K == 72 {
		goto bv
	}
	if K != 0 {
		goto bw
	}
	Fn2501(m, 42, 67560)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	if I == 0 {
		goto aY
	}
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = a1
	a2 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = a2
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a2
	Fn1126(m, b+2112, b+432, b+416, b+400)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	goto o
bf:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aZ
	a0 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = a0
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a0
	Fn1126(m, b+2112, b+320, b+304, b+288)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	goto o
be:
	if base.F64_gt(y, float64(-1)) == 0 {
		goto W
	}
	if base.F64_lt(y, float64(4.294967296e+09)) == 0 {
		goto W
	}
	J = base.I32_trunc_sat_f64_u(y)
bx:
	if 2147483646 < uint32(J) {
		goto X
	}
	if base.F64_ne(y, base.F64_convert_i32_u(J)) != 0 {
		goto X
	}
	aV = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aV
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aV
	Fn2578(m, base.I32_trunc_sat_f64_u(b7), J, b+336)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	goto o
W:
	if base.F64_gt(y, float64(0)) != 0 {
		goto by
	}
	bI = 0
bz:
	J = bI
	goto bx
by:
	bI = -1
	goto bz
X:
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aX
	aY = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aY
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aY
	Fn1126(m, b+2112, b+384, b+368, b+352)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	goto o
bp:
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ev
	Fn989(m, b+1904, b+272)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	goto bq
Y:
	*(*uint8)(unsafe.Add(a, uint32(c)+1904)) = uint8(W)
	*(*float64)(unsafe.Add(a, uint32(c)+1896)) = ca
	if uint32(base.I32_wrap_i64(W)) < 3 {
		goto V
	}
	gt = 0
	bM = *(*int32)(unsafe.Add(a, _consts[11]))
	if bM == gt {
		goto Z
	}
	if uint32(l1) < uint32(bM) {
		goto bA
	}
	gu = *(*int32)(unsafe.Add(a, _consts[12]))
	bN = int32(uint32(l1) >> 5)
	bO = gu + bN&134217472 + bN&224
	eL = *(*int64)(unsafe.Add(a, uint32(bO)))
	eM = *(*int64)(unsafe.Add(a, uint32(bO)+16))
	if eL&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(eM^-1) == 0 {
		goto Z
	}
bA:
	gv = *(*int32)(unsafe.Add(a, _consts[13]))
	gw = 1
	*(*uint8)(unsafe.Add(a, uint32(gv+int32(uint32(l1)>>9)))) = uint8(gw)
Z:
	goto V
q:
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	gY = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	ca = gY
	W = eK
	goto Y
br:
	if af&127 != 67 {
		goto bB
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eF
	Fn1086(m, b+2112, b+224, b+208)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	goto q
T:
	if base.F64_gt(u, float64(0)) != 0 {
		goto bC
	}
	bJ = 0
bD:
	p = bJ
	goto bs
bC:
	bJ = -1
	goto bD
U:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eB
	Fn1683(m, b+2112, b+192, b+176)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	goto q
p:
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(bK)
	a4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a4
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ex
	Fn1583(m, b+2112, b+160, p)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	goto q
bt:
	if j&4398046511104 == 0 {
		goto bE
	}
	bL = b + 2112
	*(*int64)(unsafe.Add(a, uint32(bL)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	ew = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2120)))
	gX = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	b9 = gX
	V = ew
bF:
	if base.I32_wrap_i64(V) != 0 {
		ca = b9
		W = V
		goto Y
	}
	goto p
bE:
	b9 = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	V = int64(uint64(j)>>43) & 255
	goto bF
bB:
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eJ
	Fn1683(m, b+2112, b+256, b+240)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	goto q
bu:
	if K == 0 {
		goto aX
	}
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bc
	bd = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bd
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bd
	Fn1126(m, b+2112, b+144, b+128, b+112)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	goto b
bw:
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ba
	bb = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bb
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eU
	*(*int64)(unsafe.Add(a, uint32(b))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bb
	Fn1126(m, b+2112, b+32, b+16, b)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	goto b
bv:
	if base.F64_gt(z, float64(-1)) == 0 {
		goto aa
	}
	if base.F64_lt(z, float64(4.294967296e+09)) == 0 {
		goto aa
	}
	L = base.I32_trunc_sat_f64_u(z)
bG:
	if 2147483646 < uint32(L) {
		goto bH
	}
	if base.F64_eq(z, base.F64_convert_i32_u(L)) != 0 {
		goto bI
	}
bH:
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = a6
	a7 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = a7
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	Fn1126(m, b+2112, b+96, b+80, b+64)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	goto b
aa:
	if base.F64_gt(z, float64(0)) != 0 {
		goto bJ
	}
	bP = 0
bK:
	L = bP
	goto bG
bJ:
	bP = -1
	goto bK
bI:
	a8 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = a8
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	Fn2578(m, base.I32_trunc_sat_f64_u(cb), L, b+48)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn723(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, cj, ck, i, cl, cm, cn, co, y, cp, cq, aa, ab, k, ac, ad int64
	var ae, cr, af, ag, d, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC int64
	var cD, cE, cF, cG, cH, cI, J, ah, cJ, cK, K, ai, cL, cM, L, aj int64
	var cN, cO, cP, cQ, ak, al, cR, cS, N, am, cT, cU, cV, cW, cX, cY int64
	var cZ, c0, an, ao, ap, c1, c2, aq, c3, c4, c5, c6, c7, c8, c9, da int64
	var ar, db, dc, dd, de, df, dg, dh, di, as, at, dj, dk, au, dl, dm int64
	var dn, av, aw, ax, ay, do, dp, dq, dr, ds, q, az, aA, l, aB, aC int64
	var aD, dt, e, du, dv, dw, dx, aE, aF, n, aG, aH, aI, dy, aJ, aK int64
	var f, dz, dA, dB, dC, aL, aM, dD, dE, O, aN, dF, dG, dH, dI, dJ int64
	var dK, dL, dM, dN, dO, aO, aP, P, dP, dQ, dR, aQ, dS, dT, dU, dV int64
	var dW, dX, dY, dZ, aR, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea int64
	var eb, ec, ed, ee, ef, aS, aT, Q, eg, eh, ei, aU, ej, ek, el, em int64
	var en, eo, ep, eq, aV, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB int64
	var eC, eD, eE, R, eF, aW, eG, eH, eI, eJ, aX, aY, o, aZ, a0, a1 int64
	var eK, g, eL, eM, eN, eO, a2, a3, p, a4, a5, a6, eP, a7, a8, h int64
	var eQ, eR int64
	var eS, b, eT, eU, eV, S, eW, a9, ba, bb, T, z, eX, eY, eZ, s int32
	var A, bc, e0, e1, e2, e3, bd, e4, e5, e6, e7, e8, e9, be, bf, fa int32
	var fb, bg, bh, bi, bj, fc, bk, fd, fe, bl, ff, fg, fh, fi, fj, fk int32
	var bm, bn, fl, fm, bo, bp, bq, U, B, fn, fo, fp, t, C, br, fq int32
	var fr, fs, ft, fu, bs, bt, bu, V, D, fv, fw, fx, u, E, bv, fy int32
	var fz, fA, fB, fC, fD, bw, bx, fE, fF, by, bz, bA, bB, fG, bC, fH int32
	var bD, fI, fJ, fK, bE, bF, bG, bH, fL, bI, fM, bJ, fN, fO, fP, bK int32
	var bL, fQ, fR, bM, bN, bO, W, F, fS, fT, fU, v, G, bP, fV, fW int32
	var fX, fY, fZ, bQ, bR, bS, X, H, f0, f1, f2, w, I, bT, f3, f4 int32
	var f5, f6 int32
	var j, bU, x, f7, f8, f9, ga, gb, Y, bV, bW, bX, bY, bZ, b0, b1 float64
	var gc, b2, b3, gd, r, Z, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd float64
	var ce, cf, cg, ch, ci float64
	c = 0
	eS = m.G0
	b = eS - 2432
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = c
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
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ck
	Fn2612(m, b+2384, b+1536, 87824, 1307672)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	i = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = j
	if 1 < uint64(i+-1) {
		goto K
	}
	bU = float64(0)
	if base.F64_gt(j, bU)|base.F64_lt(j, bU) != 1 {
		goto o
	}
L:
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = j
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = cG
j:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cI
	Fn2612(m, b+2416, b+1504, 4488, 1307744)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = J
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = ah
	if base.I32_wrap_i64(J) != 7 {
		goto M
	}
	f9 = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	if base.I32_trunc_sat_f64_u(f9) == 0 {
		goto v
	}
M:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cK
	Fn2612(m, b+2416, b+1488, 87824, 1307816)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = K
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = ai
	if base.I32_wrap_i64(K) != 7 {
		goto w
	}
	ga = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	if base.I32_trunc_sat_f64_u(ga) != 0 {
		goto w
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cM
	Fn2612(m, b+2416, b+448, 4488, 1307888)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = L
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = aj
	if base.I32_wrap_i64(L) != 7 {
		goto N
	}
	gb = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	if base.I32_trunc_sat_f64_u(gb) == 0 {
		goto v
	}
N:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = cO
	goto j
a:
	return
p:
	fZ = *(*int32)(unsafe.Add(a, _consts[5]))
	bQ = 72
	bR = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(bR<<1)+uint32(_consts[1]))))
	X = bR * 12
	H = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[2])))
	f0 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[3])))
	if uint32(f0) <= uint32(H) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[2]))) = H + bS
	f1 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(f1+int32(uint32(H)>>4)))) = uint8(bQ)
	w = H
P:
	I = fZ + w
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = w + 16
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = bT
	a2 = 4640853862889029632
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = a2
	a3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a2
	Fn2574(m, w, bT, b+816)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = p
	a4 = 4640853862889029632
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = a4
	a5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = a5
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(w)
	a6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a6
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eP
	Fn776(m, b+2416, b+800, b+784, b+768, b+752)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = a8
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = h
	Fn984(m, b+1888, b+736, b+720, b+704, b+688)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eR
	Fn2499(m, b+672)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = b + 2432
	return
o:
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = co
	Fn719(m, b+2416, b+192)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	y = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	S = base.I32_wrap_i64(y)
	if S != 7 {
		goto Q
	}
	if base.I32_trunc_sat_f64_u(x) == 0 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = x
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = cq
S:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+2424))
	if S&-129 != 67 {
		goto x
	}
	if bd&-129 != 67 {
		goto x
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cA
	e4 = Fn2594(m, b+176, b+160)
	a = m.M
	if e4 != 0 {
		goto r
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 0
T:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cE
	goto q
K:
	if i == 0 {
		goto o
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cm
	eU = Fn2487(m, b+1520)
	a = m.M
	if eU != 0 {
		goto L
	}
	goto o
r:
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = cC
	goto T
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = x
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = y
	if y != 1 {
		goto S
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	if cw != 1 {
		goto k
	}
	f7 = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	if base.F64_ne(x, f7) != 0 {
		goto k
	}
	goto r
R:
	eW = *(*int32)(unsafe.Add(a, _consts[5]))
	a9 = 72
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(ba<<1)+uint32(_consts[1]))))
	T = ba * 12
	z = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[2])))
	eX = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[3])))
	if uint32(eX) <= uint32(z) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[2]))) = z + bb
	eY = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(eY+int32(uint32(z)>>4)))) = uint8(a9)
	s = z
V:
	A = eW + s
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = s + 16
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	aa = 4640818678516940800
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = aa
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	Fn2574(m, s, bc, b+144)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = k
	ac = 4640818678516940800
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = ac
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(s)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cr
	Fn776(m, b+2416, b+128, b+112, b+96, b+80)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ag
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	Fn984(m, b+2176, b+64, b+48, b+32, b+16)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b))) = ct
	Fn2499(m, b)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	eZ = Fn2503(m, bb, a9)
	a = m.M
	s = eZ
	goto V
x:
	if S != bd {
		goto k
	}
	f8 = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	if base.I32_trunc_sat_f64_u(x) == base.I32_trunc_sat_f64_u(f8) {
		goto r
	}
	goto k
W:
	fR = *(*int32)(unsafe.Add(a, _consts[5]))
	bM = 72
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(bN<<1)+uint32(_consts[1]))))
	W = bN * 12
	F = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[2])))
	fS = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[3])))
	if uint32(fS) <= uint32(F) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[2]))) = F + bO
	fT = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(fT+int32(uint32(F)>>4)))) = uint8(bM)
	v = F
Y:
	G = fR + v
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = v + 16
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = bP
	aX = 4640889047261118464
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aX
	aY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aX
	Fn2574(m, v, bP, b+608)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = o
	aZ = 4640889047261118464
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = o
	a0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = a0
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(v)
	a1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a1
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eK
	Fn776(m, b+2304, b+592, b+576, b+560, b+544)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eM
	Fn984(m, b+1744, b+528, b+512, b+496, b+480)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eO
	Fn2499(m, b+464)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dC
	Fn2612(m, b+2416, b+1104, 4488, 1308248)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aL
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dE
	Fn2612(m, b+2416, b+1088, 4488, 1308320)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	O = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = Z
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if aN != 1 {
		goto Z
	}
	if O != 1 {
		goto l
	}
	if base.F64_eq(b4, Z) != 0 {
		goto s
	}
l:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = dM
m:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eE
	Fn2612(m, b+2416, b+656, 87824, 1308680)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = R
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = eF
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	ch = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	ci = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	if R != 1 {
		goto aa
	}
	if aW != 1 {
		goto n
	}
	if base.F64_eq(ci, ch) != 0 {
		goto j
	}
n:
	goto W
t:
	fu = *(*int32)(unsafe.Add(a, _consts[5]))
	bs = 72
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(bt<<1)+uint32(_consts[1]))))
	V = bt * 12
	D = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[2])))
	fv = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3])))
	if uint32(fv) <= uint32(D) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[2]))) = D + bu
	fw = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(fw+int32(uint32(D)>>4)))) = uint8(bs)
	u = D
ac:
	E = fu + u
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = u + 16
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = bv
	aE = 4640818678516940800
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = aE
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aE
	Fn2574(m, u, bv, b+1264)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = n
	aG = 4640818678516940800
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = aG
	aH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = aH
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_u(u)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aI
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dy
	Fn776(m, b+2416, b+1248, b+1232, b+1216, b+1200)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = aK
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = f
	Fn984(m, b+2032, b+1184, b+1168, b+1152, b+1136)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dA
	Fn2499(m, b+1120)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	fm = *(*int32)(unsafe.Add(a, _consts[5]))
	bo = 72
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(bp<<1)+uint32(_consts[1]))))
	U = bp * 12
	B = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[2])))
	fn = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[3])))
	if uint32(fn) <= uint32(B) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[2]))) = B + bq
	fo = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(fo+int32(uint32(B)>>4)))) = uint8(bo)
	t = B
ae:
	C = fm + t
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = t + 16
	br = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	az = 4640818678516940800
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = az
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = az
	Fn2574(m, t, br, b+352)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = l
	aB = 4640818678516940800
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = l
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(t)
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aD
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dt
	Fn776(m, b+2304, b+336, b+320, b+304, b+288)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	du = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dv
	Fn984(m, b+1600, b+272, b+256, b+240, b+224)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dx
	Fn2499(m, b+208)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*float64)(unsafe.Add(a, uint32(l0))) = r
	goto q
v:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dk
	Fn2612(m, b+2416, b+432, 87784, 1308752)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = au
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = dl
	if au != 1 {
		goto y
	}
	gc = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	if base.F64_ne(gc, float64(3)) != 0 {
		goto y
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dn
	Fn2612(m, b+2416, b+416, 87856, 1308824)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = av
	Fn2612(m, b+2304, b+400, 69792, 1308896)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if ay != 1 {
		goto af
	}
	if ax != 1 {
		r = j
		q = i
		goto b
	}
	if base.F64_eq(b2, b3) != 0 {
		goto u
	}
	r = j
	q = i
	goto b
w:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cQ
	Fn2612(m, b+2416, b+1472, 87840, 1307960)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ak
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cS
	Fn2612(m, b+2416, b+1456, 87840, 1308032)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	N = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = Y
	bV = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	am = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if am != 1 {
		goto ag
	}
	if N != 1 {
		goto c
	}
	if base.F64_ne(bV, Y) != 0 {
		goto c
	}
z:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cY
	Fn2612(m, b+2288, b+1408, 87840, 1308104)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = c0
	bW = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	bX = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	an = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	bg = base.I32_wrap_i64(an)
	bh = -129
	bi = 67
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	bj = base.I32_wrap_i64(ao)
ah:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if 1 < uint64(ap+-1) {
		goto ai
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	bZ = float64(0)
	if base.F64_gt(bY, bZ)|base.F64_lt(bY, bZ) == 1 {
		goto A
	}
	goto t
ag:
	be = base.I32_wrap_i64(N)
	bf = base.I32_wrap_i64(am)
	if bf&-129 != 67 {
		goto aj
	}
	if be&-129 == 67 {
		goto ak
	}
aj:
	if bf != be {
		goto c
	}
	if base.I32_trunc_sat_f64_u(bV) == base.I32_trunc_sat_f64_u(Y) {
		goto z
	}
	goto c
ak:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cW
	fa = Fn2594(m, b+1440, b+1424)
	a = m.M
	if fa == 0 {
		goto c
	}
	goto z
A:
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if aq != 1 {
		goto al
	}
	if ao != 1 {
		goto d
	}
	if base.F64_ne(b0, bX) != 0 {
		goto d
	}
B:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c8
	Fn722(m, b+2416, b, b+1344)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = da
	goto q
ai:
	if ap == 0 {
		goto t
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c2
	fc = Fn2487(m, b+1392)
	a = m.M
	if fc == 0 {
		goto t
	}
	goto A
d:
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if ar != 1 {
		goto am
	}
	if an != 1 {
		goto e
	}
	if base.F64_ne(b1, bW) != 0 {
		goto e
	}
C:
	df = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dg
	Fn722(m, b+2416, b, b+1296)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	r = j
	q = i
	goto b
al:
	bk = base.I32_wrap_i64(aq)
	if bk&-129 != 67 {
		goto an
	}
	if bj&bh == bi {
		goto ao
	}
an:
	if bk != bj {
		goto d
	}
	if base.I32_trunc_sat_f64_u(b0) == base.I32_trunc_sat_f64_u(bX) {
		goto B
	}
	goto d
ao:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c6
	fd = Fn2594(m, b+1376, b+1360)
	a = m.M
	if fd == 0 {
		goto d
	}
	goto B
e:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = di
	Fn2612(m, b+2416, b+1280, 87808, 1308176)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = as
	goto ah
am:
	bl = base.I32_wrap_i64(ar)
	if bl&-129 != 67 {
		goto ap
	}
	if bg&bh == bi {
		goto aq
	}
ap:
	if bl != bg {
		goto e
	}
	if base.I32_trunc_sat_f64_u(b1) == base.I32_trunc_sat_f64_u(bW) {
		goto C
	}
	goto e
aq:
	db = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = de
	ff = Fn2594(m, b+1328, b+1312)
	a = m.M
	if ff == 0 {
		goto e
	}
	goto C
u:
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gd = *(*float64)(unsafe.Add(a, uint32(l2)))
	r = gd
	q = ds
	goto b
af:
	bm = base.I32_wrap_i64(ax)
	bn = base.I32_wrap_i64(ay)
	if bn&-129 != 67 {
		goto ar
	}
	if bm&-129 == 67 {
		goto as
	}
ar:
	if bn != bm {
		r = j
		q = i
		goto b
	}
	if base.I32_trunc_sat_f64_u(b2) == base.I32_trunc_sat_f64_u(b3) {
		goto u
	}
	r = j
	q = i
	goto b
as:
	do = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dr
	fl = Fn2594(m, b+384, b+368)
	a = m.M
	if fl == 0 {
		r = j
		q = i
		goto b
	}
	goto u
ad:
	fp = Fn2503(m, bq, bo)
	a = m.M
	t = fp
	goto ae
ab:
	fx = Fn2503(m, bu, bs)
	a = m.M
	u = fx
	goto ac
s:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dO
	Fn2612(m, b+2288, b+1040, 87840, 1308392)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	by = base.I32_wrap_i64(aO)
	bz = -129
	bA = 67
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	bB = base.I32_wrap_i64(aP)
at:
	P = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = P
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = dP
	if 1 < uint64(P+-1) {
		goto au
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	b8 = float64(0)
	if base.F64_gt(b7, b8)|base.F64_lt(b7, b8) == 1 {
		goto D
	}
E:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ed
	Fn2612(m, b+2416, b+928, 87840, 1308536)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = ef
	cb = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	cc = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	bE = base.I32_wrap_i64(aS)
	bF = -129
	bG = 67
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	bH = base.I32_wrap_i64(aT)
av:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = Q
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = eg
	if 1 < uint64(Q+-1) {
		goto aw
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	ce = float64(0)
	if base.F64_gt(cd, ce)|base.F64_lt(cd, ce) == 1 {
		goto F
	}
	goto p
Z:
	bw = base.I32_wrap_i64(O)
	bx = base.I32_wrap_i64(aN)
	if bx&-129 != 67 {
		goto ax
	}
	if bw&-129 == 67 {
		goto ay
	}
ax:
	if bx != bw {
		goto l
	}
	if base.I32_trunc_sat_f64_u(b4) != base.I32_trunc_sat_f64_u(Z) {
		goto l
	}
	goto s
ay:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dI
	fE = Fn2594(m, b+1072, b+1056)
	a = m.M
	if fE != 0 {
		goto s
	}
	goto l
D:
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if aQ != 1 {
		goto az
	}
	if aP != 1 {
		goto f
	}
	if base.F64_ne(b9, b6) != 0 {
		goto f
	}
G:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = dZ
	goto m
au:
	if P == 0 {
		goto E
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dR
	fG = Fn2487(m, b+1024)
	a = m.M
	if fG == 0 {
		goto E
	}
	goto D
f:
	ca = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if aR != 1 {
		goto aA
	}
	if aO != 1 {
		goto g
	}
	if base.F64_ne(ca, b5) != 0 {
		goto g
	}
H:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = d7
	goto m
az:
	bC = base.I32_wrap_i64(aQ)
	if bC&-129 != 67 {
		goto aB
	}
	if bB&bz == bA {
		goto aC
	}
aB:
	if bC != bB {
		goto f
	}
	if base.I32_trunc_sat_f64_u(b9) == base.I32_trunc_sat_f64_u(b6) {
		goto G
	}
	goto f
aC:
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dV
	fH = Fn2594(m, b+1008, b+992)
	a = m.M
	if fH == 0 {
		goto f
	}
	goto G
g:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d9
	Fn2612(m, b+2416, b+944, 87808, 1308464)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = eb
	goto at
aA:
	bD = base.I32_wrap_i64(aR)
	if bD&-129 != 67 {
		goto aD
	}
	if by&bz == bA {
		goto aE
	}
aD:
	if bD != by {
		goto g
	}
	if base.I32_trunc_sat_f64_u(ca) == base.I32_trunc_sat_f64_u(b5) {
		goto H
	}
	goto g
aE:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d3
	fI = Fn2594(m, b+976, b+960)
	a = m.M
	if fI == 0 {
		goto g
	}
	goto H
F:
	cf = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if aU != 1 {
		goto aF
	}
	if aT != 1 {
		goto h
	}
	if base.F64_ne(cf, cc) != 0 {
		goto h
	}
I:
	en = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = eq
	goto m
aw:
	if Q == 0 {
		goto p
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ei
	fL = Fn2487(m, b+912)
	a = m.M
	if fL == 0 {
		goto p
	}
	goto F
h:
	cg = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if aV != 1 {
		goto aG
	}
	if aS != 1 {
		goto i
	}
	if base.F64_ne(cg, cb) != 0 {
		goto i
	}
J:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ey
	goto m
aF:
	bI = base.I32_wrap_i64(aU)
	if bI&-129 != 67 {
		goto aH
	}
	if bH&bF == bG {
		goto aI
	}
aH:
	if bI != bH {
		goto h
	}
	if base.I32_trunc_sat_f64_u(cf) == base.I32_trunc_sat_f64_u(cc) {
		goto I
	}
	goto h
aI:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = em
	fM = Fn2594(m, b+896, b+880)
	a = m.M
	if fM == 0 {
		goto h
	}
	goto I
i:
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eA
	Fn2612(m, b+2416, b+832, 87808, 1308608)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = eC
	goto av
aG:
	bJ = base.I32_wrap_i64(aV)
	if bJ&-129 != 67 {
		goto aJ
	}
	if bE&bF == bG {
		goto aK
	}
aJ:
	if bJ != bE {
		goto i
	}
	if base.I32_trunc_sat_f64_u(cg) == base.I32_trunc_sat_f64_u(cb) {
		goto J
	}
	goto i
aK:
	er = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eu
	fN = Fn2594(m, b+864, b+848)
	a = m.M
	if fN == 0 {
		goto i
	}
	goto J
aa:
	bK = base.I32_wrap_i64(aW)
	bL = base.I32_wrap_i64(R)
	if bL&-129 != 67 {
		goto aL
	}
	if bK&-129 == 67 {
		goto aM
	}
aL:
	if bL != bK {
		goto n
	}
	if base.I32_trunc_sat_f64_u(ci) == base.I32_trunc_sat_f64_u(ch) {
		goto j
	}
	goto n
aM:
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eJ
	fQ = Fn2594(m, b+640, b+624)
	a = m.M
	if fQ != 0 {
		goto j
	}
	goto n
X:
	fU = Fn2503(m, bO, bM)
	a = m.M
	v = fU
	goto Y
O:
	f2 = Fn2503(m, bS, bQ)
	a = m.M
	w = f2
	goto P
}
func Fn967(m *base.Module) {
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
	a2 = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(a2) < 2 {
		a3 = mg
		goto K
	}
	er = a2 + -1
	es = 3
	et = er & es
	mi = 0
	eu = *(*int32)(unsafe.Add(a, _consts[20]))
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
	bq = *(*int32)(unsafe.Add(a, _consts[21]))
	if bq == mj {
		ai = a3
		goto L
	}
	eE = bq & 3
	mk = 0
	eF = *(*int32)(unsafe.Add(a, _consts[22]))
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
	br = *(*int32)(unsafe.Add(a, _consts[23]))
	base.MemoryCopy(m, b+224, int32(17068976), int32(512))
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
	mm = *(*int32)(unsafe.Add(a, _consts[24]))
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
	mo = Fn906(m, bs, eR<<2)
	a = m.M
	cS = mo
	eS = eR
bk:
	*(*int32)(unsafe.Add(a, uint32(cS+a4<<2))) = bt
	mp = *(*int32)(unsafe.Add(a, _consts[19]))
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
	*(*int64)(unsafe.Add(a, _consts[25])) = lh
	*(*int64)(unsafe.Add(a, _consts[26])) = lh
	*(*float64)(unsafe.Add(a, _consts[27])) = base.F64_convert_i32_u(bu)
	*(*float64)(unsafe.Add(a, _consts[28])) = base.F64_convert_i32_u(a6)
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
	mq = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(bv+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(eW)&65535)%64))+-4))) = mq
	*(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[29]))) = bv
bm:
	ms = 0
	mt = *(*int32)(unsafe.Add(a, _consts[30]))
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
	mD = *(*int32)(unsafe.Add(a, _consts[30]))
	if uint32(fh) < uint32(mD) {
		e1 = fh
		bw = bw + 16
		goto bo
	}
bn:
	mE = 0
	mF = *(*int32)(unsafe.Add(a, _consts[31]))
	if mF == mE {
		goto bq
	}
	fi = 0
	fj = fi
	cW = fi
br:
	mG = *(*int32)(unsafe.Add(a, _consts[32]))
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
	mH = *(*int32)(unsafe.Add(a, _consts[11]))
	if uint32(fo) < uint32(mH) {
		fp = fn
		goto bu
	}
R:
	mI = Fn2540(m, cv, fm)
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
	Fn2482(m, al, l)
	a = m.M
	so = *(*int64)(unsafe.Add(a, uint32(al)+8))
	ll = so
bw:
	fq = base.I32_wrap_i64(ll)
	if uint32(fq) < 3 {
		goto S
	}
	s7 = *(*float64)(unsafe.Add(a, uint32(al)))
	Fn2513(m, s7, fq)
	a = m.M
S:
	m.G0 = al + 16
P:
	fr = fj + 1
	mK = *(*int32)(unsafe.Add(a, _consts[31]))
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
	mN = *(*int32)(unsafe.Add(a, _consts[21]))
	if mN == mM {
		goto T
	}
	fs = 0
	cX = fs
	ft = fs
bx:
	mO = *(*int32)(unsafe.Add(a, _consts[22]))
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
	mP = *(*int32)(unsafe.Add(a, _consts[11]))
	if uint32(fy) < uint32(mP) {
		fz = fx
		goto bA
	}
W:
	mQ = Fn2540(m, cw, fw)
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
	Fn2482(m, am, n)
	a = m.M
	sr = *(*int64)(unsafe.Add(a, uint32(am)+8))
	lm = sr
bC:
	fA = base.I32_wrap_i64(lm)
	if uint32(fA) < 3 {
		goto X
	}
	s8 = *(*float64)(unsafe.Add(a, uint32(am)))
	Fn2513(m, s8, fA)
	a = m.M
X:
	m.G0 = am + 16
U:
	fB = ft + 1
	mS = *(*int32)(unsafe.Add(a, _consts[21]))
	if uint32(fB) < uint32(mS) {
		cX = cX + 8
		ft = fB
		goto bx
	}
T:
	mT = *(*int32)(unsafe.Add(a, _consts[19]))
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
	mU = *(*int32)(unsafe.Add(a, _consts[24]))
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(mU+cY))))
	if mV != 0 {
		goto bE
	}
	mW = 0
	mX = *(*int32)(unsafe.Add(a, _consts[33]))
	mY = *(*int32)(unsafe.Add(a, uint32(mX+cZ)))
	if mY == mW {
		goto e
	}
bE:
	mZ = *(*int32)(unsafe.Add(a, _consts[20]))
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
	m0 = *(*int32)(unsafe.Add(a, _consts[11]))
	if uint32(fG) < uint32(m0) {
		fH = fF
		goto bH
	}
Z:
	m1 = Fn2540(m, cx, fE)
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
	Fn2482(m, an, o)
	a = m.M
	su = *(*int64)(unsafe.Add(a, uint32(an)+8))
	ln = su
bJ:
	fI = base.I32_wrap_i64(ln)
	if uint32(fI) < 3 {
		goto aa
	}
	s9 = *(*float64)(unsafe.Add(a, uint32(an)))
	Fn2513(m, s9, fI)
	a = m.M
aa:
	m.G0 = an + 16
e:
	fJ = cY + 1
	m3 = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(fJ) < uint32(m3) {
		cY = fJ
		cZ = cZ + 4
		c0 = c0 + 8
		goto bD
	}
l:
	fK = *(*int32)(unsafe.Add(a, _consts[34]))
	if fK < 1 {
		goto bK
	}
	m4 = 0
	fL = fK + -1
	*(*int32)(unsafe.Add(a, _consts[34])) = fL
	m5 = *(*int32)(unsafe.Add(a, _consts[35]))
	fM = m5 + fL<<3
	m6 = *(*int32)(unsafe.Add(a, uint32(fM)))
	m7 = *(*int32)(unsafe.Add(a, uint32(fM)+4))
	Fn2515(m, m6, m7)
	a = m.M
	goto l
N:
	goto bm
bl:
	eY = 16
	eZ = 32 - base.I32_clz(int32(uint32(cU+65543)>>(uint(eY)%32))+-1)
	e0 = eZ & 65535 << 2
	mr = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(bv+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(eZ)&65535)%64))<<(uint(eY)%32)+-4))) = mr
	*(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[36]))) = bv
	goto N
O:
	mz = *(*int32)(unsafe.Add(a, _consts[22]))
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
	mA = *(*int32)(unsafe.Add(a, _consts[11]))
	if uint32(fe) < uint32(mA) {
		ff = fd
		goto bN
	}
ac:
	mB = Fn2540(m, cu, fc)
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
	Fn2482(m, ak, k)
	a = m.M
	sl = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	lk = sl
bP:
	fg = base.I32_wrap_i64(lk)
	if uint32(fg) < 3 {
		goto ad
	}
	s6 = *(*float64)(unsafe.Add(a, uint32(ak)))
	Fn2513(m, s6, fg)
	a = m.M
ad:
	m.G0 = ak + 16
	goto d
bp:
	mu = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(mu) <= uint32(cV) {
		goto m
	}
	mv = *(*int32)(unsafe.Add(a, _consts[20]))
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
	mw = *(*int32)(unsafe.Add(a, _consts[11]))
	if uint32(e7) < uint32(mw) {
		e8 = e6
		goto bS
	}
af:
	mx = Fn2540(m, ct, e5)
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
	Fn2482(m, aj, j)
	a = m.M
	si = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	lj = si
bU:
	e9 = base.I32_wrap_i64(lj)
	if uint32(e9) < 3 {
		goto ag
	}
	s5 = *(*float64)(unsafe.Add(a, uint32(aj)))
	Fn2513(m, s5, e9)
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
	nb = Fn2561(m)
	a = m.M
	nc = *(*int32)(unsafe.Add(a, _consts[37]))
	nd = Fn2554(m, nc)
	a = m.M
	if nb|nd == 0 {
		goto ah
	}
n:
	fQ = *(*int32)(unsafe.Add(a, _consts[34]))
	if fQ < 1 {
		goto bW
	}
	ne = 0
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, _consts[34])) = fR
	nf = *(*int32)(unsafe.Add(a, _consts[35]))
	fS = nf + fR<<3
	ng = *(*int32)(unsafe.Add(a, uint32(fS)))
	nh = *(*int32)(unsafe.Add(a, uint32(fS)+4))
	Fn2515(m, ng, nh)
	a = m.M
	goto n
bK:
	m8 = 0
	fN = *(*int32)(unsafe.Add(a, _consts[38]))
	if fN == m8 {
		goto bV
	}
	m9 = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = fN + -1
	fO = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = (fO + 1) & 15
	fP = fO << 4
	ta = *(*float64)(unsafe.Add(a, uint32(fP)+uint32(_consts[40])))
	na = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[41])))
	Fn2516(m, ta, na)
	a = m.M
	goto l
ah:
	O = *(*int32)(unsafe.Add(a, _consts[19]))
	lo = base.I64_extend_i32_u(O) * base.I64_extend_i32_u(int32(1))
	if base.I32_wrap_i64(int64(uint64(lo)>>32)) != 0 {
		goto bX
	}
	ao = base.I32_wrap_i64(lo)
	c1 = Fn904(m, ao+16, 4)
	a = m.M
	if c1 != 0 {
		goto bY
	}
bX:
	no = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = 48
	f = no
o:
	if uint32(br) <= uint32(ai) {
		goto bZ
	}
	nq = Fn968(m, f)
	a = m.M
	if nq == 0 {
		goto ai
	}
b0:
	nr = *(*int32)(unsafe.Add(a, _consts[19]))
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
	nt = *(*int32)(unsafe.Add(a, _consts[20]))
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
	nu = *(*int32)(unsafe.Add(a, _consts[11]))
	if uint32(f5) < uint32(nu) {
		f6 = f4
		goto b4
	}
ak:
	nv = Fn2540(m, cy, f3)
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
	Fn2482(m, aq, p)
	a = m.M
	sx = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	lp = sx
b6:
	f7 = base.I32_wrap_i64(lp)
	if uint32(f7) < 3 {
		goto al
	}
	tc = *(*float64)(unsafe.Add(a, uint32(aq)))
	Fn2513(m, tc, f7)
	a = m.M
al:
	m.G0 = aq + 16
q:
	f8 = c4 + 1
	nx = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(f8) < uint32(nx) {
		c4 = f8
		c5 = c5 + 8
		goto b1
	}
p:
	f9 = *(*int32)(unsafe.Add(a, _consts[34]))
	if f9 < 1 {
		goto b7
	}
	ny = 0
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, _consts[34])) = ga
	nz = *(*int32)(unsafe.Add(a, _consts[35]))
	gb = nz + ga<<3
	nA = *(*int32)(unsafe.Add(a, uint32(gb)))
	nB = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	Fn2515(m, nA, nB)
	a = m.M
	goto p
b8:
	nl = Fn2561(m)
	a = m.M
	nm = *(*int32)(unsafe.Add(a, _consts[37]))
	nn = Fn2554(m, nm)
	a = m.M
	if nl|nn != 0 {
		goto n
	}
	goto ah
bW:
	ni = 0
	fT = *(*int32)(unsafe.Add(a, _consts[38]))
	if fT == ni {
		goto b8
	}
	nj = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = fT + -1
	fU = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = (fU + 1) & 15
	fV = fU << 4
	tb = *(*float64)(unsafe.Add(a, uint32(fV)+uint32(_consts[40])))
	nk = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[41])))
	Fn2516(m, tb, nk)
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
	c9 = Fn904(m, gy+16, 4)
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
	gA = *(*int32)(unsafe.Add(a, _consts[20]))
	gB = *(*int32)(unsafe.Add(a, _consts[24]))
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
	bC = *(*int32)(unsafe.Add(a, _consts[30]))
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
	*(*float64)(unsafe.Add(a, _consts[27])) = cz
	ls = 3
	*(*int64)(unsafe.Add(a, _consts[25])) = ls
	n7 = 0
	*(*int64)(unsafe.Add(a, _consts[26])) = ls
	*(*float64)(unsafe.Add(a, _consts[28])) = base.F64_convert_i32_u(g)
	gW = 2
	m.Host.Op(m, int32(14), gW)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, _consts[19]))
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
	n9 = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(n9+as<<3))) = 0
	oa = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*uint8)(unsafe.Add(a, uint32(oa+as))) = uint8(gY)
	ob = *(*int32)(unsafe.Add(a, _consts[33]))
	gZ = ob + as<<2
	oc = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if oc == gY {
		goto cu
	}
	od = 0
	g0 = *(*int32)(unsafe.Add(a, _consts[21]))
	if g0 == od {
		goto cv
	}
	oe = 0
	of = *(*int32)(unsafe.Add(a, _consts[43]))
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
	oh = *(*int32)(unsafe.Add(a, _consts[21]))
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
	oi = *(*int32)(unsafe.Add(a, _consts[19]))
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
	dh = Fn904(m, at+16, 4)
	a = m.M
	if dh != 0 {
		goto cz
	}
cy:
	oj = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = 48
	i = oj
s:
	lu = base.I64_extend_i32_u(dg) * base.I64_extend_i32_u(int32(1))
	if base.I32_wrap_i64(int64(uint64(lu)>>32)) != 0 {
		goto cA
	}
	av = base.I32_wrap_i64(lu)
	dk = Fn904(m, av+16, 4)
	a = m.M
	if dk != 0 {
		goto cB
	}
cA:
	ol = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = 48
	s = ol
h:
	hi = Fn968(m, f)
	a = m.M
	on = *(*int32)(unsafe.Add(a, _consts[19]))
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
	op = *(*int32)(unsafe.Add(a, _consts[20]))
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
	oq = *(*int32)(unsafe.Add(a, _consts[11]))
	if uint32(hp) < uint32(oq) {
		hq = ho
		goto cF
	}
ap:
	or = Fn2540(m, cA, hn)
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
	ht = *(*int32)(unsafe.Add(a, _consts[19]))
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
	ov = *(*int32)(unsafe.Add(a, _consts[20]))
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
	ow = *(*int32)(unsafe.Add(a, _consts[11]))
	if uint32(hA) < uint32(ow) {
		hB = hz
		goto cJ
	}
ar:
	ox = Fn2540(m, cB, hy)
	a = m.M
	hB = ox
cJ:
	if hB != 0 {
		goto as
	}
	oy = *(*int32)(unsafe.Add(a, _consts[24]))
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(oy+a8))))
	if oz&1 != 0 {
		goto at
	}
	oA = *(*int32)(unsafe.Add(a, _consts[33]))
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
	oE = *(*int32)(unsafe.Add(a, _consts[20]))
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
	oF = *(*int32)(unsafe.Add(a, _consts[11]))
	if uint32(hG) < uint32(oF) {
		hH = hF
		goto cM
	}
av:
	oG = Fn2540(m, cC, hE)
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
	Fn2482(m, az, q)
	a = m.M
	sH = *(*int64)(unsafe.Add(a, uint32(az)+8))
	lv = sH
cO:
	hI = base.I32_wrap_i64(lv)
	if uint32(hI) < 3 {
		goto aw
	}
	tf = *(*float64)(unsafe.Add(a, uint32(az)))
	Fn2513(m, tf, hI)
	a = m.M
aw:
	m.G0 = az + 16
	w = bJ
a:
	hJ = a8 + 1
	oI = *(*int32)(unsafe.Add(a, _consts[19]))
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
	hK = *(*int32)(unsafe.Add(a, _consts[21]))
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
	oK = *(*int32)(unsafe.Add(a, _consts[22]))
	r = *(*int64)(unsafe.Add(a, uint32(oK+dq)))
	if r == 0 {
		ba = bL
		bb = a9
		goto v
	}
	oL = *(*int32)(unsafe.Add(a, _consts[43]))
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
	oN = *(*int32)(unsafe.Add(a, _consts[11]))
	if uint32(hR) < uint32(oN) {
		hS = hQ
		goto cS
	}
ay:
	oO = Fn2540(m, cD, hP)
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
	Fn2482(m, aA, r)
	a = m.M
	sK = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	lw = sK
cV:
	hT = base.I32_wrap_i64(lw)
	if uint32(hT) < 3 {
		goto az
	}
	tg = *(*float64)(unsafe.Add(a, uint32(aA)))
	Fn2513(m, tg, hT)
	a = m.M
az:
	m.G0 = aA + 16
	hU = 1
cT:
	oQ = *(*int32)(unsafe.Add(a, _consts[21]))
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
	hX = *(*int32)(unsafe.Add(a, _consts[34]))
	if hX < 1 {
		goto cW
	}
	oR = 0
	hY = hX + -1
	*(*int32)(unsafe.Add(a, _consts[34])) = hY
	oS = *(*int32)(unsafe.Add(a, _consts[35]))
	hZ = oS + hY<<3
	oT = *(*int32)(unsafe.Add(a, uint32(hZ)))
	oU = *(*int32)(unsafe.Add(a, uint32(hZ)+4))
	Fn2515(m, oT, oU)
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
	nT = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(bx+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(gm)&65535)%64))+-4))) = nT
	*(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[29]))) = bx
cY:
	nV = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[44]))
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
	nW = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(by+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(gt)&65535)%64))+-4))) = nW
	*(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[29]))) = by
c0:
	nY = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = nY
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
	nF = Fn2561(m)
	a = m.M
	nG = *(*int32)(unsafe.Add(a, _consts[37]))
	nH = Fn2554(m, nG)
	a = m.M
	if nF|nH == 0 {
		goto aC
	}
w:
	gf = *(*int32)(unsafe.Add(a, _consts[34]))
	if gf < 1 {
		goto c2
	}
	nI = 0
	gg = gf + -1
	*(*int32)(unsafe.Add(a, _consts[34])) = gg
	nJ = *(*int32)(unsafe.Add(a, _consts[35]))
	gh = nJ + gg<<3
	nK = *(*int32)(unsafe.Add(a, uint32(gh)))
	nL = *(*int32)(unsafe.Add(a, uint32(gh)+4))
	Fn2515(m, nK, nL)
	a = m.M
	goto w
b7:
	nC = 0
	gc = *(*int32)(unsafe.Add(a, _consts[38]))
	if gc == nC {
		goto c1
	}
	nD = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = gc + -1
	gd = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = (gd + 1) & 15
	ge = gd << 4
	td = *(*float64)(unsafe.Add(a, uint32(ge)+uint32(_consts[40])))
	nE = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[41])))
	Fn2516(m, td, nE)
	a = m.M
	goto p
aC:
	nS = Fn968(m, f)
	a = m.M
	if nS != 0 {
		goto b0
	}
	goto ai
c3:
	nP = Fn2561(m)
	a = m.M
	nQ = *(*int32)(unsafe.Add(a, _consts[37]))
	nR = Fn2554(m, nQ)
	a = m.M
	if nP|nR != 0 {
		goto w
	}
	goto aC
c2:
	nM = 0
	gi = *(*int32)(unsafe.Add(a, _consts[38]))
	if gi == nM {
		goto c3
	}
	nN = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = gi + -1
	gj = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = (gj + 1) & 15
	gk = gj << 4
	te = *(*float64)(unsafe.Add(a, uint32(gk)+uint32(_consts[40])))
	nO = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[41])))
	Fn2516(m, te, nO)
	a = m.M
	goto w
aA:
	goto cY
cX:
	gp = 16
	gq = 32 - base.I32_clz(int32(uint32(c6+65543)>>(uint(gp)%32))+-1)
	gr = gq & 65535 << 2
	nU = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(bx+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(gq)&65535)%64))<<(uint(gp)%32)+-4))) = nU
	*(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[36]))) = bx
	goto aA
aB:
	goto c0
cZ:
	gv = 16
	gw = 32 - base.I32_clz(int32(uint32(c8+65543)>>(uint(gv)%32))+-1)
	gx = gw & 65535 << 2
	nX = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(by+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(gw)&65535)%64))<<(uint(gv)%32)+-4))) = nX
	*(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[36]))) = by
	goto aB
cc:
	nZ = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = 48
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
	pc = *(*int32)(unsafe.Add(a, _consts[45]))
	lx = base.I64_extend_i32_u(int32(uint32(pc)>>4)+1) * base.I64_extend_i32_u(int32(2))
	if base.I32_wrap_i64(int64(uint64(lx)>>32)) != 0 {
		goto db
	}
	aB = base.I32_wrap_i64(lx)
	ds = Fn904(m, aB+16, 4)
	a = m.M
	if ds != 0 {
		goto dc
	}
db:
	pd = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = 48
	bM = pd
x:
	*(*int32)(unsafe.Add(a, _consts[46])) = bM
	ly = base.I64_extend_i32_u(int32(65001)) * base.I64_extend_i32_u(int32(4))
	if base.I32_wrap_i64(int64(uint64(ly)>>32)) != 0 {
		goto dd
	}
	aD = base.I32_wrap_i64(ly)
	dv = Fn904(m, aD+16, 4)
	a = m.M
	if dv != 0 {
		goto de
	}
dd:
	pf = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = 48
	bN = pf
y:
	*(*int32)(unsafe.Add(a, _consts[47])) = bN
	bO = *(*int32)(unsafe.Add(a, _consts[19]))
	lz = base.I64_extend_i32_u(bO) * base.I64_extend_i32_u(int32(4))
	if base.I32_wrap_i64(int64(uint64(lz)>>32)) != 0 {
		goto df
	}
	aF = base.I32_wrap_i64(lz)
	dy = Fn904(m, aF+16, 4)
	a = m.M
	if dy != 0 {
		goto dg
	}
df:
	ph = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = 48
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
	pk = *(*int32)(unsafe.Add(a, _consts[24]))
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(pk+aH))))
	if pl&1 != 0 {
		goto aD
	}
	pm = *(*int32)(unsafe.Add(a, _consts[33]))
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
	it = *(*int32)(unsafe.Add(a, _consts[34]))
	if it < 1 {
		goto dj
	}
	pq = 0
	iu = it + -1
	*(*int32)(unsafe.Add(a, _consts[34])) = iu
	pr = *(*int32)(unsafe.Add(a, _consts[35]))
	iv = pr + iu<<3
	ps = *(*int32)(unsafe.Add(a, uint32(iv)))
	pt = *(*int32)(unsafe.Add(a, uint32(iv)+4))
	Fn2515(m, ps, pt)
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
	oY = Fn2561(m)
	a = m.M
	oZ = *(*int32)(unsafe.Add(a, _consts[37]))
	o0 = Fn2554(m, oZ)
	a = m.M
	if oY|o0 == 0 {
		goto aF
	}
B:
	h3 = *(*int32)(unsafe.Add(a, _consts[34]))
	if h3 < 1 {
		goto dl
	}
	o1 = 0
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, _consts[34])) = h4
	o2 = *(*int32)(unsafe.Add(a, _consts[35]))
	h5 = o2 + h4<<3
	o3 = *(*int32)(unsafe.Add(a, uint32(h5)))
	o4 = *(*int32)(unsafe.Add(a, uint32(h5)+4))
	Fn2515(m, o3, o4)
	a = m.M
	goto B
cW:
	oV = 0
	h0 = *(*int32)(unsafe.Add(a, _consts[38]))
	if h0 == oV {
		goto dk
	}
	oW = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = h0 + -1
	h1 = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = (h1 + 1) & 15
	h2 = h1 << 4
	th = *(*float64)(unsafe.Add(a, uint32(h2)+uint32(_consts[40])))
	oX = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[41])))
	Fn2516(m, th, oX)
	a = m.M
	goto u
aF:
	if hW != 0 {
		goto h
	}
	goto da
dm:
	o8 = Fn2561(m)
	a = m.M
	o9 = *(*int32)(unsafe.Add(a, _consts[37]))
	pa = Fn2554(m, o9)
	a = m.M
	if o8|pa != 0 {
		goto B
	}
	goto aF
dl:
	o5 = 0
	h6 = *(*int32)(unsafe.Add(a, _consts[38]))
	if h6 == o5 {
		goto dm
	}
	o6 = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = h6 + -1
	h7 = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = (h7 + 1) & 15
	h8 = h7 << 4
	ti = *(*float64)(unsafe.Add(a, uint32(h8)+uint32(_consts[40])))
	o7 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[41])))
	Fn2516(m, ti, o7)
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
	qg = *(*int32)(unsafe.Add(a, _consts[21]))
	if qg != 0 {
		goto dw
	}
	dS = 0
	b5 = dS
	md = float64(0)
	bk = dS
	bl = dS
C:
	jn = *(*int32)(unsafe.Add(a, _consts[34]))
	if jn < 1 {
		goto dx
	}
	qP = 0
	jo = jn + -1
	*(*int32)(unsafe.Add(a, _consts[34])) = jo
	qQ = *(*int32)(unsafe.Add(a, _consts[35]))
	jp = qQ + jo<<3
	qR = *(*int32)(unsafe.Add(a, uint32(jp)))
	qS = *(*int32)(unsafe.Add(a, uint32(jp)+4))
	Fn2515(m, qR, qS)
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
	pR = *(*int32)(unsafe.Add(a, _consts[24]))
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
	pT = *(*int32)(unsafe.Add(a, _consts[20]))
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
	iO = *(*int32)(unsafe.Add(a, _consts[34]))
	if iO < 1 {
		goto dA
	}
	pU = 0
	iP = iO + -1
	*(*int32)(unsafe.Add(a, _consts[34])) = iP
	pV = *(*int32)(unsafe.Add(a, _consts[35]))
	iQ = pV + iP<<3
	pW = *(*int32)(unsafe.Add(a, uint32(iQ)))
	pX = *(*int32)(unsafe.Add(a, uint32(iQ)+4))
	Fn2515(m, pW, pX)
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
	pF = Fn906(m, aI, iI<<2)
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
	pG = Fn906(m, aJ, iK<<2)
	a = m.M
	dG = pG
	iL = iK
dC:
	*(*int32)(unsafe.Add(a, uint32(dG+S<<2))) = dE
	pH = *(*int32)(unsafe.Add(a, _consts[20]))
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
	pJ = Fn2560(m, c)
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
	pM = *(*int32)(unsafe.Add(a, _consts[11]))
	if uint32(bS) < uint32(pM) {
		dH = iM
		goto aJ
	}
	pN = *(*int32)(unsafe.Add(a, _consts[45]))
	if uint32(pN) <= uint32(bS) {
		dH = iM
		goto aJ
	}
	pO = *(*int32)(unsafe.Add(a, _consts[46]))
	pP = int32(*(*uint16)(unsafe.Add(a, uint32(pO+int32(uint32(bS)>>3)&536870910))))
	dH = pP
aJ:
	Fn964(m, dH)
	a = m.M
dH:
	m.G0 = c + 80
	pQ = *(*int32)(unsafe.Add(a, _consts[19]))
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
	iA = *(*int32)(unsafe.Add(a, _consts[34]))
	if iA < 1 {
		goto dI
	}
	py = 0
	iB = iA + -1
	*(*int32)(unsafe.Add(a, _consts[34])) = iB
	pz = *(*int32)(unsafe.Add(a, _consts[35]))
	iC = pz + iB<<3
	pA = *(*int32)(unsafe.Add(a, uint32(iC)))
	pB = *(*int32)(unsafe.Add(a, uint32(iC)+4))
	Fn2515(m, pA, pB)
	a = m.M
	goto j
dJ:
	px = *(*int32)(unsafe.Add(a, uint32(dC)))
	iz = *(*int32)(unsafe.Add(a, uint32(i+px<<2)))
	*(*int32)(unsafe.Add(a, _consts[48])) = iz
	dE = iz
	iH = Q
	goto aH
dj:
	pu = 0
	iw = *(*int32)(unsafe.Add(a, _consts[38]))
	if iw == pu {
		goto dJ
	}
	pv = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = iw + -1
	ix = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = (ix + 1) & 15
	iy = ix << 4
	tj = *(*float64)(unsafe.Add(a, uint32(iy)+uint32(_consts[40])))
	pw = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[41])))
	Fn2516(m, tj, pw)
	a = m.M
	goto aE
dK:
	bR = Q + base.B2i32(uint32(Q) < 65000)
	*(*int32)(unsafe.Add(a, _consts[48])) = bR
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
	iD = *(*int32)(unsafe.Add(a, _consts[38]))
	if iD == pC {
		goto dK
	}
	pD = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = iD + -1
	iE = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = (iE + 1) & 15
	iF = iE << 4
	tk = *(*float64)(unsafe.Add(a, uint32(iF)+uint32(_consts[40])))
	pE = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[41])))
	Fn2516(m, tk, pE)
	a = m.M
	goto j
dM:
	Fn2482(m, c+48, t)
	a = m.M
	sO = int64(*(*uint32)(unsafe.Add(a, uint32(c)+56)))
	tl = *(*float64)(unsafe.Add(a, uint32(c)+48))
	cE = tl
	lB = sO
	goto dF
E:
	Fn2542(m, t)
	a = m.M
	goto dH
dE:
	Fn2482(m, c+64, t)
	a = m.M
	sM = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = sN
	pL = Fn2560(m, c+16)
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
	pK = Fn2560(m, c+32)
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
	*(*int32)(unsafe.Add(a, _consts[48])) = iU
	if aP != aS {
		dJ = bg
		iW = aS
		goto dP
	}
	iV = aS<<1 + 64
	p1 = Fn906(m, bg, iV<<2)
	a = m.M
	dJ = p1
	iW = iV
dP:
	*(*int32)(unsafe.Add(a, uint32(dJ+aP<<2))) = bT
	p2 = *(*int32)(unsafe.Add(a, _consts[48]))
	if aQ != aR {
		dK = bh
		iY = aR
		goto dQ
	}
	iX = aR<<1 + 64
	p3 = Fn906(m, bh, iX<<2)
	a = m.M
	dK = p3
	iY = iX
dQ:
	*(*int32)(unsafe.Add(a, uint32(dK+aQ<<2))) = p2
	p4 = *(*int32)(unsafe.Add(a, _consts[20]))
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
	p6 = Fn2560(m, d)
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
	p9 = *(*int32)(unsafe.Add(a, _consts[11]))
	if uint32(bW) < uint32(p9) {
		dL = iZ
		goto aL
	}
	qa = *(*int32)(unsafe.Add(a, _consts[45]))
	if uint32(qa) <= uint32(bW) {
		dL = iZ
		goto aL
	}
	qb = *(*int32)(unsafe.Add(a, _consts[46]))
	qc = int32(*(*uint16)(unsafe.Add(a, uint32(qb+int32(uint32(bW)>>3)&536870910))))
	dL = qc
aL:
	Fn964(m, dL)
	a = m.M
dV:
	m.G0 = d + 80
	qd = 0
	qe = *(*int32)(unsafe.Add(a, _consts[19]))
	qf = *(*int32)(unsafe.Add(a, _consts[24]))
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
	iR = *(*int32)(unsafe.Add(a, _consts[38]))
	if iR == pY {
		goto dO
	}
	pZ = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = iR + -1
	iS = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = (iS + 1) & 15
	iT = iS << 4
	tm = *(*float64)(unsafe.Add(a, uint32(iT)+uint32(_consts[40])))
	p0 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[41])))
	Fn2516(m, tm, p0)
	a = m.M
	goto aG
dW:
	Fn2482(m, d+48, u)
	a = m.M
	sT = int64(*(*uint32)(unsafe.Add(a, uint32(d)+56)))
	tn = *(*float64)(unsafe.Add(a, uint32(d)+48))
	cF = tn
	lD = sT
	goto dT
F:
	Fn2542(m, u)
	a = m.M
	goto dV
dS:
	Fn2482(m, d+64, u)
	a = m.M
	sR = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = sS
	p8 = Fn2560(m, d+16)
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
	p7 = Fn2560(m, d+32)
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
	qh = *(*int32)(unsafe.Add(a, _consts[22]))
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
	qi = *(*int32)(unsafe.Add(a, _consts[43]))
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
	qj = *(*int32)(unsafe.Add(a, _consts[11]))
	if uint32(i6) < uint32(qj) {
		i7 = i5
		goto d1
	}
aN:
	qk = Fn2540(m, cG, i4)
	a = m.M
	i7 = qk
d1:
	if i7 == 0 {
		goto G
	}
	ql = *(*int32)(unsafe.Add(a, _consts[22]))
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
	qm = *(*int32)(unsafe.Add(a, _consts[11]))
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
	qn = *(*int32)(unsafe.Add(a, _consts[45]))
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
	qo = *(*int32)(unsafe.Add(a, _consts[46]))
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
	qO = *(*int32)(unsafe.Add(a, _consts[21]))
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
	qr = *(*int32)(unsafe.Add(a, _consts[43]))
	qs = *(*int32)(unsafe.Add(a, uint32(qr+bj)))
aP:
	i9 = *(*int32)(unsafe.Add(a, _consts[34]))
	if i9 < 1 {
		goto d4
	}
	qt = 0
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, _consts[34])) = ja
	qu = *(*int32)(unsafe.Add(a, _consts[35]))
	jb = qu + ja<<3
	qv = *(*int32)(unsafe.Add(a, uint32(jb)))
	qw = *(*int32)(unsafe.Add(a, uint32(jb)+4))
	Fn2515(m, qv, qw)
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
	*(*int32)(unsafe.Add(a, _consts[48])) = dU
	if y != C {
		dV = E
		ji = C
		goto ea
	}
	jh = C<<1 + 64
	qD = Fn906(m, E, jh<<2)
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
	qE = Fn906(m, F, jj<<2)
	a = m.M
	dW = qE
	jk = jj
eb:
	*(*int32)(unsafe.Add(a, uint32(dW+z<<2))) = dU
	qF = *(*int32)(unsafe.Add(a, _consts[22]))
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
	qH = Fn2560(m, e)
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
	qK = *(*int32)(unsafe.Add(a, _consts[11]))
	if uint32(b4) < uint32(qK) {
		dX = jl
		goto aR
	}
	qL = *(*int32)(unsafe.Add(a, _consts[45]))
	if uint32(qL) <= uint32(b4) {
		dX = jl
		goto aR
	}
	qM = *(*int32)(unsafe.Add(a, _consts[46]))
	qN = int32(*(*uint16)(unsafe.Add(a, uint32(qM+int32(uint32(b4)>>3)&536870910))))
	dX = qN
aR:
	Fn964(m, dX)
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
	jc = *(*int32)(unsafe.Add(a, _consts[38]))
	if jc == qx {
		goto d7
	}
	qy = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = jc + -1
	jd = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = (jd + 1) & 15
	je = jd << 4
	tp = *(*float64)(unsafe.Add(a, uint32(je)+uint32(_consts[40])))
	qz = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[41])))
	Fn2516(m, tp, qz)
	a = m.M
	goto aP
d8:
	qA = *(*int32)(unsafe.Add(a, _consts[43]))
	qB = *(*int32)(unsafe.Add(a, uint32(qA+bj)))
	qC = *(*int32)(unsafe.Add(a, uint32(D+qB<<2)))
	jg = A
	dU = qC
	goto d9
eh:
	Fn2482(m, e+48, v)
	a = m.M
	s0 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+56)))
	tq = *(*float64)(unsafe.Add(a, uint32(e)+48))
	cI = tq
	lH = s0
	goto ee
H:
	Fn2542(m, v)
	a = m.M
	goto eg
ed:
	Fn2482(m, e+64, v)
	a = m.M
	sY = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = sY
	sZ = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = sZ
	qJ = Fn2560(m, e+16)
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
	qI = Fn2560(m, e+32)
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
	*(*int32)(unsafe.Add(a, _consts[48])) = qW
I:
	jt = *(*int32)(unsafe.Add(a, _consts[34]))
	if jt < 1 {
		goto ej
	}
	qX = 0
	ju = jt + -1
	*(*int32)(unsafe.Add(a, _consts[34])) = ju
	qY = *(*int32)(unsafe.Add(a, _consts[35]))
	jv = qY + ju<<3
	qZ = *(*int32)(unsafe.Add(a, uint32(jv)))
	q0 = *(*int32)(unsafe.Add(a, uint32(jv)+4))
	Fn2515(m, qZ, q0)
	a = m.M
	goto I
dx:
	qT = 0
	jq = *(*int32)(unsafe.Add(a, _consts[38]))
	if jq == qT {
		goto ei
	}
	qU = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = jq + -1
	jr = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = (jr + 1) & 15
	js = jr << 4
	tr = *(*float64)(unsafe.Add(a, uint32(js)+uint32(_consts[40])))
	qV = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[41])))
	Fn2516(m, tr, qV)
	a = m.M
	goto C
ek:
	ri = 0
	rj = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1 < uint32(rj) {
		goto el
	}
	rk = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = b5
	bo = ri
	bp = rk
aS:
	rC = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[46]))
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
	rD = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b9+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(jU)&65535)%64))+-4))) = rD
	*(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[29]))) = b9
en:
	jZ = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = jZ
	d4 = *(*int32)(unsafe.Add(a, _consts[47]))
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
	rF = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(ca+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(j1)&65535)%64))+-4))) = rF
	*(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[29]))) = ca
ep:
	cb = 0
	*(*int32)(unsafe.Add(a, _consts[50])) = cb
	*(*int32)(unsafe.Add(a, _consts[51])) = cb
	*(*int32)(unsafe.Add(a, _consts[48])) = cb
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
	rH = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(cc+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(j7)&65535)%64))+-4))) = rH
	*(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[29]))) = cc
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
	rJ = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(cd+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kd)&65535)%64))+-4))) = rJ
	*(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[29]))) = cd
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
	rL = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(ce+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kj)&65535)%64))+-4))) = rL
	*(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[29]))) = ce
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
	rN = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(cf+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kp)&65535)%64))+-4))) = rN
	*(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[29]))) = cf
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
	rP = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(cg+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kv)&65535)%64))+-4))) = rP
	*(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[29]))) = cg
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
	rR = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(ch+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kB)&65535)%64))+-4))) = rR
	*(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[29]))) = ch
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
	rT = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(ci+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kH)&65535)%64))+-4))) = rT
	*(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[29]))) = ci
eD:
	rV = 0
	ed = *(*int32)(unsafe.Add(a, _consts[44]))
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
	rW = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(cj+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kN)&65535)%64))+-4))) = rW
	*(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[29]))) = cj
eF:
	kS = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = kS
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
	rY = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(ck+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kU)&65535)%64))+-4))) = rY
	*(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[29]))) = ck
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
	r0 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(cl+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(k0)&65535)%64))+-4))) = r0
	*(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[29]))) = cl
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
	r2 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(cm+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(k6)&65535)%64))+-4))) = r2
	*(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[29]))) = cm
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
	r4 = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(cn+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(lc)&65535)%64))+-4))) = r4
	*(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[29]))) = cn
eN:
	base.MemoryCopy(m, int32(17068976), b+224, int32(512))
	*(*int32)(unsafe.Add(a, _consts[52])) = 1
	goto am
eO:
	q4 = Fn2561(m)
	a = m.M
	q5 = *(*int32)(unsafe.Add(a, _consts[37]))
	q6 = Fn2554(m, q5)
	a = m.M
	if q4|q6 == 0 {
		goto a7
	}
J:
	jz = *(*int32)(unsafe.Add(a, _consts[34]))
	if jz < 1 {
		goto eP
	}
	q7 = 0
	jA = jz + -1
	*(*int32)(unsafe.Add(a, _consts[34])) = jA
	q8 = *(*int32)(unsafe.Add(a, _consts[35]))
	jB = q8 + jA<<3
	q9 = *(*int32)(unsafe.Add(a, uint32(jB)))
	ra = *(*int32)(unsafe.Add(a, uint32(jB)+4))
	Fn2515(m, q9, ra)
	a = m.M
	goto J
ej:
	q1 = 0
	jw = *(*int32)(unsafe.Add(a, _consts[38]))
	if jw == q1 {
		goto eO
	}
	q2 = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = jw + -1
	jx = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = (jx + 1) & 15
	jy = jx << 4
	ts = *(*float64)(unsafe.Add(a, uint32(jy)+uint32(_consts[40])))
	q3 = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[41])))
	Fn2516(m, ts, q3)
	a = m.M
	goto I
a7:
	rh = Fn968(m, f)
	a = m.M
	if rh != 0 {
		goto I
	}
	goto ek
eQ:
	re = Fn2561(m)
	a = m.M
	rf = *(*int32)(unsafe.Add(a, _consts[37]))
	rg = Fn2554(m, rf)
	a = m.M
	if re|rg != 0 {
		goto J
	}
	goto a7
eP:
	rb = 0
	jC = *(*int32)(unsafe.Add(a, _consts[38]))
	if jC == rb {
		goto eQ
	}
	rc = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = jC + -1
	jD = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = (jD + 1) & 15
	jE = jD << 4
	tt = *(*float64)(unsafe.Add(a, uint32(jE)+uint32(_consts[40])))
	rd = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[41])))
	Fn2516(m, tt, rd)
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
	rn = *(*int32)(unsafe.Add(a, _consts[20]))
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
	ro = *(*int32)(unsafe.Add(a, _consts[11]))
	if uint32(jJ) < uint32(ro) {
		jK = jI
		goto eU
	}
a9:
	rp = Fn2540(m, cJ, jH)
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
	rq = Fn906(m, ab, jL<<2)
	a = m.M
	dZ = rq
	jM = jL
eV:
	*(*int32)(unsafe.Add(a, uint32(dZ+G<<2))) = b7
	rr = *(*int32)(unsafe.Add(a, _consts[20]))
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
	rs = *(*int32)(unsafe.Add(a, _consts[11]))
	if uint32(b8) < uint32(rs) {
		d0 = jO
		goto bb
	}
	rt = *(*int32)(unsafe.Add(a, _consts[45]))
	if uint32(rt) <= uint32(b8) {
		d0 = jO
		goto bb
	}
	ru = *(*int32)(unsafe.Add(a, _consts[46]))
	rv = int32(*(*uint16)(unsafe.Add(a, uint32(ru+int32(uint32(b8)>>3)&536870910))))
	d0 = rv
bb:
	if H != I {
		d1 = aa
		jQ = I
		goto eY
	}
	jP = I<<1 + 64
	rw = Fn906(m, aa, jP<<2)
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
	rx = *(*int32)(unsafe.Add(a, _consts[19]))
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
	*(*int32)(unsafe.Add(a, _consts[49])) = K + b5
	if K == ry {
		bo = L
		bp = N
		goto aS
	}
	h = 3
	*(*int64)(unsafe.Add(a, _consts[53])) = h
	*(*int64)(unsafe.Add(a, _consts[54])) = h
	*(*float64)(unsafe.Add(a, _consts[55])) = md
	*(*int64)(unsafe.Add(a, _consts[56])) = h
	*(*int64)(unsafe.Add(a, _consts[57])) = h
	*(*int64)(unsafe.Add(a, _consts[58])) = h
	*(*int64)(unsafe.Add(a, _consts[59])) = h
	*(*int64)(unsafe.Add(a, _consts[60])) = h
	*(*int64)(unsafe.Add(a, _consts[61])) = h
	*(*int64)(unsafe.Add(a, _consts[62])) = h
	*(*int64)(unsafe.Add(a, _consts[63])) = h
	*(*int64)(unsafe.Add(a, _consts[64])) = h
	*(*int64)(unsafe.Add(a, _consts[65])) = h
	*(*int64)(unsafe.Add(a, _consts[25])) = h
	rz = 0
	*(*int64)(unsafe.Add(a, _consts[26])) = h
	*(*float64)(unsafe.Add(a, _consts[66])) = base.F64_convert_i32_u(bl)
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(b5)
	*(*float64)(unsafe.Add(a, _consts[68])) = base.F64_convert_i32_u(bk)
	*(*float64)(unsafe.Add(a, _consts[69])) = base.F64_convert_i32_u(dR)
	*(*float64)(unsafe.Add(a, _consts[70])) = base.F64_convert_i32_u(aU)
	*(*float64)(unsafe.Add(a, _consts[71])) = base.F64_convert_i32_u(dQ)
	*(*float64)(unsafe.Add(a, _consts[72])) = base.F64_convert_i32_u(aT)
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(aZ)
	*(*float64)(unsafe.Add(a, _consts[74])) = base.F64_convert_i32_u(L)
	*(*float64)(unsafe.Add(a, _consts[27])) = base.F64_convert_i32_u(K)
	*(*float64)(unsafe.Add(a, _consts[28])) = base.F64_convert_i32_u(N)
	rA = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*float64)(unsafe.Add(a, _consts[75])) = base.F64_convert_i32_u(rA)
	rB = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*float64)(unsafe.Add(a, _consts[77])) = base.F64_convert_i32_u(rB)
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
	rE = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b9+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(jX)&65535)%64))<<(uint(jW)%32)+-4))) = rE
	*(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[36]))) = b9
	goto aT
aU:
	goto ep
eo:
	j3 = 16
	j4 = 32 - base.I32_clz(int32(uint32(d5+65543)>>(uint(j3)%32))+-1)
	j5 = j4 & 65535 << 2
	rG = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(ca+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(j4)&65535)%64))<<(uint(j3)%32)+-4))) = rG
	*(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[36]))) = ca
	goto aU
aV:
	goto er
eq:
	j9 = 16
	ka = 32 - base.I32_clz(int32(uint32(d6+65543)>>(uint(j9)%32))+-1)
	kb = ka & 65535 << 2
	rI = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(cc+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(ka)&65535)%64))<<(uint(j9)%32)+-4))) = rI
	*(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[36]))) = cc
	goto aV
aW:
	goto et
es:
	kf = 16
	kg = 32 - base.I32_clz(int32(uint32(d7+65543)>>(uint(kf)%32))+-1)
	kh = kg & 65535 << 2
	rK = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(cd+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kg)&65535)%64))<<(uint(kf)%32)+-4))) = rK
	*(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[36]))) = cd
	goto aW
aX:
	goto ev
eu:
	kl = 16
	km = 32 - base.I32_clz(int32(uint32(d8+65543)>>(uint(kl)%32))+-1)
	kn = km & 65535 << 2
	rM = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(ce+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(km)&65535)%64))<<(uint(kl)%32)+-4))) = rM
	*(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[36]))) = ce
	goto aX
aY:
	goto ex
ew:
	kr = 16
	ks = 32 - base.I32_clz(int32(uint32(d9+65543)>>(uint(kr)%32))+-1)
	kt = ks & 65535 << 2
	rO = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(cf+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(ks)&65535)%64))<<(uint(kr)%32)+-4))) = rO
	*(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[36]))) = cf
	goto aY
aZ:
	goto ez
ey:
	kx = 16
	ky = 32 - base.I32_clz(int32(uint32(ea+65543)>>(uint(kx)%32))+-1)
	kz = ky & 65535 << 2
	rQ = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(cg+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(ky)&65535)%64))<<(uint(kx)%32)+-4))) = rQ
	*(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[36]))) = cg
	goto aZ
a0:
	goto eB
eA:
	kD = 16
	kE = 32 - base.I32_clz(int32(uint32(eb+65543)>>(uint(kD)%32))+-1)
	kF = kE & 65535 << 2
	rS = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(ch+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kE)&65535)%64))<<(uint(kD)%32)+-4))) = rS
	*(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[36]))) = ch
	goto a0
a1:
	goto eD
eC:
	kJ = 16
	kK = 32 - base.I32_clz(int32(uint32(ec+65543)>>(uint(kJ)%32))+-1)
	kL = kK & 65535 << 2
	rU = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(ci+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kK)&65535)%64))<<(uint(kJ)%32)+-4))) = rU
	*(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[36]))) = ci
	goto a1
a2:
	goto eF
eE:
	kP = 16
	kQ = 32 - base.I32_clz(int32(uint32(ee+65543)>>(uint(kP)%32))+-1)
	kR = kQ & 65535 << 2
	rX = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(cj+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kQ)&65535)%64))<<(uint(kP)%32)+-4))) = rX
	*(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[36]))) = cj
	goto a2
a3:
	goto eH
eG:
	kW = 16
	kX = 32 - base.I32_clz(int32(uint32(ef+65543)>>(uint(kW)%32))+-1)
	kY = kX & 65535 << 2
	rZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(ck+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kX)&65535)%64))<<(uint(kW)%32)+-4))) = rZ
	*(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[36]))) = ck
	goto a3
a4:
	goto eJ
eI:
	k2 = 16
	k3 = 32 - base.I32_clz(int32(uint32(eg+65543)>>(uint(k2)%32))+-1)
	k4 = k3 & 65535 << 2
	r1 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(cl+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(k3)&65535)%64))<<(uint(k2)%32)+-4))) = r1
	*(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[36]))) = cl
	goto a4
a5:
	goto eL
eK:
	k8 = 16
	k9 = 32 - base.I32_clz(int32(uint32(eh+65543)>>(uint(k8)%32))+-1)
	la = k9 & 65535 << 2
	r3 = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(cm+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(k9)&65535)%64))<<(uint(k8)%32)+-4))) = r3
	*(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[36]))) = cm
	goto a5
a6:
	goto eN
eM:
	le = 16
	lf = 32 - base.I32_clz(int32(uint32(ei+65543)>>(uint(le)%32))+-1)
	lg = lf & 65535 << 2
	r5 = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(cn+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(lf)&65535)%64))<<(uint(le)%32)+-4))) = r5
	*(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[36]))) = cn
	goto a6
}
func Fn1153(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var gk, b, gl, ch, gm, o, g, gn, gp, ci, al, a6, cj, w, am, a7 int32
	var ck, cl, cm, cn, a8, co, a9, J, cp, cq, cr, cs, an, ba, K, ct int32
	var cu, cv, bb, bc, cw, cx, cy, cz, cA, gq, gr, gs, gt, cB, ao, gu int32
	var ap, aq, cC, cD, cE, L, bd, cF, cG, be, bf, cH, cI, cJ, cK, cL int32
	var bg, gv, ar, gw, gx, gy, gz, c, as, bh, cM, x, bi, cN, cO, cP int32
	var cQ, bj, cR, bk, N, cS, cT, cU, cV, at, bl, O, cW, cX, cY, bm int32
	var bn, cZ, c0, c1, c2, c3, gA, gB, gC, gD, gE, gF, au, bo, c4, y int32
	var av, bp, c5, c6, c7, c8, bq, c9, br, P, da, db, dc, dd, aw, bs int32
	var Q, de, df, dg, bt, bu, dh, di, dj, dk, dl, bv, ax, dm, dn, gG int32
	var do, ay, bw, gH, dp, bx, dq, dr, R, ds, dt, p, du, h, z, az int32
	var gI, by, S, dv, dw, dx, dy, aA, dz, gJ, gK, dA, dB, T, bz, gL int32
	var dC, gM, dD, dE, gN, dF, aB, gO, bA, bB, aC, dG, dH, gP, aD, bC int32
	var aE, gQ, dI, U, dJ, dK, gR, dL, dM, gS, dN, bD, gT, gU, dO, bE int32
	var dP, dQ, V, dR, gV, gW, bF, bG, bH, gX, dS, gY, A, gZ, dT, g0 int32
	var g1, aF, dU, g2, g3, dV, dW, dX, dY, dZ, aG, g4, bI, bJ, g5, d0 int32
	var d1, g6, d2, d3, g7, d4, d5, g8, d6, d7, d8, bK, aH, d9, ea, g9 int32
	var eb, aI, bL, ha, ec, bM, ed, ee, W, ef, eg, q, eh, B, aJ, hb int32
	var bN, X, ei, ej, ek, el, aK, em, hc, hd, en, eo, Y, bO, he, ep int32
	var hf, eq, er, hg, es, aL, hh, bP, bQ, aM, et, eu, hi, aN, bR, aO int32
	var hj, ev, Z, ew, ex, hk, ey, ez, hl, eA, bS, hm, hn, eB, bT, eC int32
	var eD, aa, eE, ho, hp, bU, bV, bW, hq, eF, hr, C, hs, eG, ht, hu int32
	var aP, eH, hv, hw, eI, eJ, eK, eL, eM, aQ, hx, bX, bY, hy, eN, eO int32
	var hz, eP, eQ, hA, eR, eS, hB, eT, eU, d, bZ, hC, hD, hE, b0, aR int32
	var eV, eW, hF, eX, aS, b1, hG, eY, b2, eZ, e0, ab, e1, e2, r, i int32
	var D, aT, hH, b3, ac, e3, e4, e5, e6, aU, e7, hI, hJ, e8, e9, ad int32
	var b4, hK, fa, hL, fb, fc, hM, fd, aV, hN, b5, b6, aW, fe, ff, hO int32
	var aX, b7, aY, hP, fg, ae, fh, fi, hQ, fj, fk, hR, fl, b8, hS, hT int32
	var fm, b9, fn, fo, af, fp, hU, hV, ca, cb, cc, hW, fq, hX, E, hY int32
	var fr, fs, ft, hZ, h0, aZ, fu, h1, h2, fv, fw, fx, fy, fz, fA, a0 int32
	var h3, cd, ce, h4, fB, fC, h5, fD, fE, h6, fF, fG, h7, f int32
	var a1, h8, a2, fH, fI, h9, fJ, fK, k, a3, ia, s, fL, a4, F, j float64
	var fM, fN, l, fO, fP, ib, fQ, n, ic, ag, G, fR, id, ah, H, fS float64
	var fT, fU, ie, ai, I, fV, e float64
	var aj, fW, fX, ig, ih, ak, ii, ij, ik, il, im, in, a5, io, ip, iq int64
	var ir, t, is, it, iu, cf, iv, iw, cg, ix, fY, iy, iz, iA, iB, fZ int64
	var u, f0, iC, iD, f1, f2, f3, f4, iE, iF, f5, f6, iG, iH, iI, iJ int64
	var f7, v, f8, iK, iL, iM, iN, f9, ga, iO, iP, gb, iQ, iR, gc, iS int64
	var iT, iU, iV, gd, ge, iW, iX, gf, iY, iZ, i0, gg, i1, i2, i3, i4 int64
	var gh, gi, i5, i6, gj, i7, i8 int64
	gk = m.G0
	b = gk - 704
	m.G0 = b
	a1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(aj) != 7 {
		a2 = a1
		ak = aj
		goto u
	}
	if base.I32_trunc_sat_f64_u(a1) == 0 {
		a2 = a1
		ak = aj
		goto u
	}
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aj
	fW = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fW
	fX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fX
	ig = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ig
	Fn1127(m, b+656, b+592, b+576)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto e
	}
	h8 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	ih = *(*int64)(unsafe.Add(a, uint32(b)+664))
	a2 = h8
	ak = ih
u:
	ch = base.I32_wrap_i64(ak)
	if ch != 5 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a2
v:
	im = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = in
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a5 == 0 {
		goto w
	}
	fH = *(*float64)(unsafe.Add(a, uint32(l1)))
	o = base.I32_trunc_sat_f64_u(fH)
	if a5 != 7 {
		goto T
	}
	if o == 0 {
		goto w
	}
T:
	g = base.I32_wrap_i64(a5)
	if g == 7 {
		goto U
	}
	if g != 33 {
		goto V
	}
	io = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ir
	Fn1281(m, b+624, b+432, b+416)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto e
	}
	fI = float64(1)
	h9 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.I32_trunc_sat_f64_u(h9) != 0 {
		goto W
	}
	fJ = float64(0)
X:
	gp = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if gp != 0 {
		goto Y
	}
	fK = fJ
Z:
	e = fK
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 704
	return
e:
	return
S:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = a2
	if ch&-129 == 67 {
		ii = *(*int64)(unsafe.Add(a, uint32(b)+696))
		*(*int64)(unsafe.Add(a, uint32(b)+680)) = ii
		ij = *(*int64)(unsafe.Add(a, uint32(b)+688))
		*(*int64)(unsafe.Add(a, uint32(b)+672)) = ij
		goto v
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = il
	Fn982(m, b+672, b+560)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto e
	}
	goto v
p:
	if o == 0 {
		f = ci
		goto d
	}
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	D = i + o
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(D)+6)))
	if aT != 0 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a5
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = fH
	hH = *(*int32)(unsafe.Add(a, uint32(D)))
	b3 = hH * 20
	ac = *(*int32)(unsafe.Add(a, uint32(D)+12))
	e3 = b3 + ac
	if al != 5 {
		goto ab
	}
	if b3 < 1 {
		goto k
	}
	e4 = base.I32_trunc_sat_f64_u(k)
	e5 = 2147483647
	if uint32(e4) < uint32(e5) {
		goto ac
	}
	e6 = e5
ad:
	aU = ac
ae:
	e7 = i + aU
	hI = *(*int32)(unsafe.Add(a, uint32(e7+4)))
	if hI != e6 {
		goto af
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(e7+18))))
	if hJ&255 == 5 {
		E = aU
		goto g
	}
af:
	e8 = aU + 20
	if e8 < e3 {
		aU = e8
		goto ae
	}
k:
	f = 0
d:
	if f != 0 {
		goto ag
	}
	fV = float64(0)
ah:
	e = fV
	goto c
l:
	e1 = (int32(uint32(ab)>>15) ^ ab) * -2048144777
	e2 = (int32(uint32(e1)>>13) ^ e1) * -1028477379
	r = int32(uint32(e2)>>16) ^ e2
	goto p
ai:
	b0 = a7 + w
	if a7 < 4 {
		aS = w
		b1 = 374761393
		goto aj
	}
	aR = w
	eV = 374761393
ak:
	eW = aR + 4
	hF = *(*int32)(unsafe.Add(a, uint32(am+4+aR)))
	eX = base.I32_rotl(hF*-1028477379+eV, int32(17)) * 668265263
	if aR+8 <= b0 {
		aR = eW
		eV = eX
		goto ak
	}
	aS = eW
	b1 = eX
aj:
	if b0 == aS {
		b2 = b1
		goto al
	}
	hG = *(*int32)(unsafe.Add(a, uint32(am+aS)+4))
	eY = -1
	b2 = base.I32_rotl(hG&int32(int64(eY<<(uint((b0-aS)<<3)%32))^int64(eY))*-1028477379+b1, int32(17)) * 668265263
al:
	eZ = (int32(uint32(b2)>>15) ^ b2) * -2048144777
	e0 = (int32(uint32(eZ)>>13) ^ eZ) * -1028477379
	r = int32(uint32(e0)>>16) ^ e0
	goto p
V:
	if 11 < uint32(g+-80) {
		goto am
	}
	is = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if is&4294967167 != 67 {
		goto f
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iu
	Fn1605(m, b+688, b+144)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto e
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if base.I32_wrap_i64(cf) != 1 {
		goto f
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cf
	if cf == 1 {
		s = a3
		goto an
	}
	iv = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = iw
	Fn1001(m, b+688, b)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto e
	}
	ia = *(*float64)(unsafe.Add(a, uint32(b)+688))
	s = ia
an:
	fL = float64(0)
	if base.F64_gt(s, fL) == 0 {
		goto x
	}
	if base.F64_le(s, float64(2.147483647e+09)) == 0 {
		goto x
	}
	if base.F64_eq(s, base.F64_trunc(s)) != 0 {
		goto ao
	}
x:
	if base.F64_ne(base.F64_sub(s, base.F64_trunc(s)), float64(0)) != 0 {
		e = fL
		goto c
	}
ao:
	a4 = float64(0)
	gt = 0
	cB = *(*int32)(unsafe.Add(a, _consts[5]))
	ao = cB + o
	gu = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(cB+(gu-ap)+-4)))
	if aq < gt {
		j = a4
		goto m
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ao)))
	if -1 < cC {
		bf = cC
		goto y
	}
	if 83 <= uint32(g) {
		goto ap
	}
	L = 1
q:
	bd = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if -1 < bd {
		goto aq
	}
	if aq < ap {
		j = a4
		goto m
	}
	F = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aq-ap), base.F64_convert_i32_u(L)))
	if base.F64_gt(F, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(F, float64(2.147483648e+09)) == 0 {
		goto z
	}
	be = base.I32_trunc_sat_f64_s(F)
ar:
	if be < 0 {
		j = a4
		goto m
	}
	bf = be
y:
	j = base.F64_convert_i32_u(bf)
m:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto A
	}
	cJ = base.I32_trunc_sat_f64_s(j)
as:
	e = base.F64_convert_i32_u(base.F64_ge(a3, float64(0)) & base.F64_lt(a3, base.F64_convert_i32_s(cJ)))
	goto c
w:
	Fn2501(m, 42, 5480)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	ci = 0
	k = *(*float64)(unsafe.Add(a, uint32(b)+640))
	t = *(*int64)(unsafe.Add(a, uint32(b)+648))
	al = base.I32_wrap_i64(t)
	if al == 5 {
		r = ci
		goto p
	}
	a6 = base.I32_trunc_sat_f64_u(k)
	cj = 2147483647
	if uint32(a6) < uint32(cj) {
		goto at
	}
	w = cj
au:
	am = *(*int32)(unsafe.Add(a, _consts[5]))
	a7 = *(*int32)(unsafe.Add(a, uint32(am+a6)))
	if al != 67 {
		goto ai
	}
	ck = 1
	cl = a7 << (uint(ck) % 32)
	if ck <= cl {
		goto av
	}
	ab = 374761393
	goto l
W:
	fJ = fI
	goto X
Y:
	fK = fI
	goto Z
at:
	w = a6
	goto au
av:
	cm = cl + w
	cn = 0
	a8 = cn
	co = cn
	a9 = 374761393
	J = w + 2
aw:
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(am+J+2))))
	cq = int32(int64(cp&255<<(uint(a8)%32)) | int64(co))
	cr = a8 + 8
	if cr != 32 {
		an = cr
		ba = cq
		K = a9
		goto ax
	}
	cs = 0
	an = cs
	ba = cs
	K = base.I32_rotl(cq*-1028477379+a9, int32(17)) * 668265263
ax:
	ct = int32(uint32(cp) >> 8)
	if ct == 0 {
		bb = an
		bc = ba
		goto ay
	}
	cu = int32(int64(ct<<(uint(an)%32)) | int64(ba))
	cv = an + 8
	if cv == 32 {
		goto az
	}
	bb = cv
	bc = cu
ay:
	if cm <= J {
		goto aA
	}
	cy = bb
	cz = bc
	cA = K
aB:
	a8 = cy
	co = cz
	a9 = cA
	J = J + 2
	goto aw
aA:
	if bb == 0 {
		ab = K
		goto l
	}
	ab = base.I32_rotl(bc*-1028477379+K, int32(17)) * 668265263
	goto l
az:
	cw = base.I32_rotl(cu*-1028477379+K, int32(17)) * 668265263
	cx = 0
	if J < cm {
		cy = cx
		cz = cx
		cA = cw
		goto aB
	}
	ab = cw
	goto l
a:
	fT = float64(0)
	bZ = d + o
	hC = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if uint32(hC) <= uint32(ar) {
		e = fT
		goto c
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	if uint32(hD) <= uint32(ar) {
		e = fT
		goto c
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	i0 = *(*int64)(unsafe.Add(a, uint32(d+hE+ar<<3)))
	if i0 != 0 {
		goto aC
	}
	fU = float64(0)
aD:
	e = fU
	goto c
h:
	e = float64(1)
	goto c
r:
	eh = base.I32_trunc_sat_f64_u(fN)
	if eh == 0 {
		d = c
		goto a
	}
	B = c + eh
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(B)+6)))
	if aJ != 0 {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fZ
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = fN
	hb = *(*int32)(unsafe.Add(a, uint32(B)))
	bN = hb * 20
	X = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ei = bN + X
	if as != 5 {
		goto aF
	}
	if bN < 1 {
		d = c
		goto a
	}
	ej = base.I32_trunc_sat_f64_u(l)
	ek = 2147483647
	if uint32(ej) < uint32(ek) {
		goto aG
	}
	el = ek
aH:
	aK = X
aI:
	em = c + aK
	hc = *(*int32)(unsafe.Add(a, uint32(em+4)))
	if hc != el {
		goto aJ
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(em+18))))
	if hd&255 == 5 {
		C = aK
		goto i
	}
aJ:
	en = aK + 20
	if ei <= en {
		d = c
		goto a
	}
	aK = en
	goto aI
n:
	ef = (int32(uint32(W)>>15) ^ W) * -2048144777
	eg = (int32(uint32(ef)>>13) ^ ef) * -1028477379
	q = int32(uint32(eg)>>16) ^ eg
	goto r
aK:
	bK = bi + x
	if bi < 4 {
		aI = x
		bL = 374761393
		goto aL
	}
	aH = x
	d9 = 374761393
aM:
	ea = aH + 4
	g9 = *(*int32)(unsafe.Add(a, uint32(c+4+aH)))
	eb = base.I32_rotl(g9*-1028477379+d9, int32(17)) * 668265263
	if aH+8 <= bK {
		aH = ea
		d9 = eb
		goto aM
	}
	aI = ea
	bL = eb
aL:
	if bK == aI {
		bM = bL
		goto aN
	}
	ha = *(*int32)(unsafe.Add(a, uint32(c+aI)+4))
	ec = -1
	bM = base.I32_rotl(ha&int32(int64(ec<<(uint((bK-aI)<<3)%32))^int64(ec))*-1028477379+bL, int32(17)) * 668265263
aN:
	ed = (int32(uint32(bM)>>15) ^ bM) * -2048144777
	ee = (int32(uint32(ed)>>13) ^ ed) * -1028477379
	q = int32(uint32(ee)>>16) ^ ee
	goto r
f:
	iI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iJ
	Fn1129(m, b+688, b+128)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto e
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if base.I32_wrap_i64(f7) != 7 {
		goto b
	}
	fQ = *(*float64)(unsafe.Add(a, uint32(b)+688))
	n = *(*float64)(unsafe.Add(a, uint32(b)+640))
	v = *(*int64)(unsafe.Add(a, uint32(b)+648))
	au = base.I32_wrap_i64(v)
	if au == 5 {
		p = 0
		goto B
	}
	bo = base.I32_trunc_sat_f64_u(n)
	c4 = 2147483647
	if uint32(bo) < uint32(c4) {
		goto aO
	}
	y = c4
aP:
	av = *(*int32)(unsafe.Add(a, _consts[5]))
	bp = *(*int32)(unsafe.Add(a, uint32(av+bo)))
	if au != 67 {
		goto aQ
	}
	c5 = 1
	c6 = bp << (uint(c5) % 32)
	if c5 <= c6 {
		goto aR
	}
	R = 374761393
s:
	ds = (int32(uint32(R)>>15) ^ R) * -2048144777
	dt = (int32(uint32(ds)>>13) ^ ds) * -1028477379
	p = int32(uint32(dt)>>16) ^ dt
B:
	du = base.I32_trunc_sat_f64_u(fQ)
	if du == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[5]))
	z = h + du
	az = int32(*(*uint16)(unsafe.Add(a, uint32(z)+6)))
	if az != 0 {
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f7
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = fQ
	gI = *(*int32)(unsafe.Add(a, uint32(z)))
	by = gI * 20
	S = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dv = by + S
	if au != 5 {
		goto aT
	}
	if by < 1 {
		goto b
	}
	dw = base.I32_trunc_sat_f64_u(n)
	dx = 2147483647
	if uint32(dw) < uint32(dx) {
		goto aU
	}
	dy = dx
aV:
	aA = S
aW:
	dz = h + aA
	gJ = *(*int32)(unsafe.Add(a, uint32(dz+4)))
	if gJ != dy {
		goto aX
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(dz+18))))
	if gK&255 == 5 {
		A = aA
		goto j
	}
aX:
	dA = aA + 20
	if dA < dv {
		aA = dA
		goto aW
	}
b:
	e = float64(0)
	goto c
am:
	switch g + -67 {
	case 0:
		goto C
	case 1, 2, 3, 4:
		goto f
	case 5:
		goto aY
	default:
	}
	if g == 36 {
		goto C
	}
	if g != 195 {
		goto f
	}
C:
	fM = *(*float64)(unsafe.Add(a, uint32(b)+640))
	cg = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 0
	cK = *(*int32)(unsafe.Add(a, _consts[5]))
	cL = *(*int32)(unsafe.Add(a, uint32(cK+o)))
	ix = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ix
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cg
	bg = Fn1083(m, b+400)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto e
	}
	if bg == -1 {
		goto aZ
	}
	if bg < cL {
		goto a0
	}
	fY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fY
o:
	fP = float64(1)
	gE = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if gE != 0 {
		e = fP
		goto c
	}
	ib = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.I32_trunc_sat_f64_u(ib) != 0 {
		e = fP
		goto c
	}
	goto f
ap:
	if !(85 <= uint32(g)) {
		L = 2
		goto q
	}
	if !(87 <= uint32(g)) {
		L = 4
		goto q
	}
	if g == 90 {
		goto a1
	}
	cD = 8
a2:
	if g == 89 {
		goto a3
	}
	cE = cD
a4:
	L = cE
	goto q
a1:
	cD = 4
	goto a2
a3:
	cE = 2
	goto a4
z:
	if base.F64_lt(F, float64(0)) != 0 {
		goto a5
	}
	cF = 2147483647
a6:
	if base.F64_ne(F, F) != 0 {
		goto a7
	}
	cG = cF
a8:
	be = cG
	goto ar
aq:
	if bd*L+ap <= aq {
		bf = bd
		goto y
	}
	j = a4
	goto m
a5:
	cF = -2147483648
	goto a6
a7:
	cG = 0
	goto a8
A:
	if base.F64_lt(j, float64(0)) != 0 {
		goto a9
	}
	cH = 2147483647
ba:
	if base.F64_ne(j, j) != 0 {
		goto bb
	}
	cI = cH
bc:
	cJ = cI
	goto as
a9:
	cH = -2147483648
	goto ba
bb:
	cI = 0
	goto bc
a0:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(o)
	fO = base.F64_convert_i32_s(bg)
	if g != 195 {
		goto bd
	}
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = fO
	f3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f3
	f4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f4
	iE = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f4
	iF = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iF
	Fn1086(m, b+608, b+352, b+336)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto e
	}
	goto o
aZ:
	if base.I32_wrap_i64(cg) != 195 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cg
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = fM
	gA = *(*int32)(unsafe.Add(a, uint32(cK+base.I32_trunc_sat_f64_u(fM))))
	if gA != 6 {
		goto t
	}
	f0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f0
	iC = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = iD
	f1 = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f0
	gB = Fn2594(m, b+320, b+304)
	a = m.M
	if gB == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_s(cL)
	goto o
aY:
	iy = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = iz
	ar = Fn1083(m, b+288)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto e
	}
	if ar == -1 {
		goto f
	}
	iA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = iB
	Fn1129(m, b+688, b+272)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto e
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if base.I32_wrap_i64(fZ) != 7 {
		gy = *(*int32)(unsafe.Add(a, _consts[5]))
		d = gy
		goto a
	}
	fN = *(*float64)(unsafe.Add(a, uint32(b)+688))
	gz = 0
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	l = *(*float64)(unsafe.Add(a, uint32(b)+640))
	u = *(*int64)(unsafe.Add(a, uint32(b)+648))
	as = base.I32_wrap_i64(u)
	if as == 5 {
		q = gz
		goto r
	}
	bh = base.I32_trunc_sat_f64_u(l)
	cM = 2147483647
	if uint32(bh) < uint32(cM) {
		goto be
	}
	x = cM
bf:
	bi = *(*int32)(unsafe.Add(a, uint32(c+bh)))
	if as != 67 {
		goto aK
	}
	cN = 1
	cO = bi << (uint(cN) % 32)
	if cN <= cO {
		goto bg
	}
	W = 374761393
	goto n
be:
	x = bh
	goto bf
bg:
	cP = cO + x
	cQ = 0
	bj = cQ
	cR = cQ
	bk = 374761393
	N = x + 2
bh:
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(c+N+2))))
	cT = int32(int64(cS&255<<(uint(bj)%32)) | int64(cR))
	cU = bj + 8
	if cU != 32 {
		at = cU
		bl = cT
		O = bk
		goto bi
	}
	cV = 0
	at = cV
	bl = cV
	O = base.I32_rotl(cT*-1028477379+bk, int32(17)) * 668265263
bi:
	cW = int32(uint32(cS) >> 8)
	if cW == 0 {
		bm = at
		bn = bl
		goto bj
	}
	cX = int32(int64(cW<<(uint(at)%32)) | int64(bl))
	cY = at + 8
	if cY == 32 {
		goto bk
	}
	bm = cY
	bn = cX
bj:
	if cP <= N {
		goto bl
	}
	c1 = bm
	c2 = bn
	c3 = O
bm:
	bj = c1
	cR = c2
	bk = c3
	N = N + 2
	goto bh
bl:
	if bm == 0 {
		W = O
		goto n
	}
	W = base.I32_rotl(bn*-1028477379+O, int32(17)) * 668265263
	goto n
bk:
	cZ = base.I32_rotl(cX*-1028477379+O, int32(17)) * 668265263
	c0 = 0
	if N < cP {
		c1 = c0
		c2 = c0
		c3 = cZ
		goto bm
	}
	W = cZ
	goto n
t:
	f2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f2
	goto o
bd:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = fO
	f5 = 67
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f5
	f6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f6
	iG = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f6
	iH = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = iH
	Fn1086(m, b+608, b+384, b+368)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto e
	}
	goto o
aO:
	y = bo
	goto aP
aQ:
	bv = bp + y
	if bp < 4 {
		ay = y
		bw = 374761393
		goto bn
	}
	ax = y
	dm = 374761393
bo:
	dn = ax + 4
	gG = *(*int32)(unsafe.Add(a, uint32(av+4+ax)))
	do = base.I32_rotl(gG*-1028477379+dm, int32(17)) * 668265263
	if ax+8 <= bv {
		ax = dn
		dm = do
		goto bo
	}
	ay = dn
	bw = do
bn:
	if bv == ay {
		bx = bw
		goto bp
	}
	gH = *(*int32)(unsafe.Add(a, uint32(av+ay)+4))
	dp = -1
	bx = base.I32_rotl(gH&int32(int64(dp<<(uint((bv-ay)<<3)%32))^int64(dp))*-1028477379+bw, int32(17)) * 668265263
bp:
	dq = (int32(uint32(bx)>>15) ^ bx) * -2048144777
	dr = (int32(uint32(dq)>>13) ^ dq) * -1028477379
	p = int32(uint32(dr)>>16) ^ dr
	goto B
aR:
	c7 = c6 + y
	c8 = 0
	bq = c8
	c9 = c8
	br = 374761393
	P = y + 2
bq:
	da = int32(*(*uint16)(unsafe.Add(a, uint32(av+P+2))))
	db = int32(int64(da&255<<(uint(bq)%32)) | int64(c9))
	dc = bq + 8
	if dc != 32 {
		aw = dc
		bs = db
		Q = br
		goto br
	}
	dd = 0
	aw = dd
	bs = dd
	Q = base.I32_rotl(db*-1028477379+br, int32(17)) * 668265263
br:
	de = int32(uint32(da) >> 8)
	if de == 0 {
		bt = aw
		bu = bs
		goto bs
	}
	df = int32(int64(de<<(uint(aw)%32)) | int64(bs))
	dg = aw + 8
	if dg == 32 {
		goto bt
	}
	bt = dg
	bu = df
bs:
	if c7 <= P {
		goto bu
	}
	dj = bt
	dk = bu
	dl = Q
bv:
	bq = dj
	c9 = dk
	br = dl
	P = P + 2
	goto bq
bu:
	if bt == 0 {
		R = Q
		goto s
	}
	R = base.I32_rotl(bu*-1028477379+Q, int32(17)) * 668265263
	goto s
bt:
	dh = base.I32_rotl(df*-1028477379+Q, int32(17)) * 668265263
	di = 0
	if P < c7 {
		dj = di
		dk = di
		dl = dh
		goto bv
	}
	R = dh
	goto s
D:
	if d8 != 0 {
		goto h
	}
	goto b
E:
	if base.F64_lt(G, float64(0)) != 0 {
		goto bw
	}
	d6 = 2147483647
bx:
	if base.F64_ne(G, G) != 0 {
		goto by
	}
	d7 = d6
bz:
	d8 = d7
	goto D
aS:
	if au != 5 {
		goto bA
	}
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if dT == 0 {
		goto b
	}
	g0 = *(*int32)(unsafe.Add(a, _consts[78]))
	g1 = *(*int32)(unsafe.Add(a, uint32(h+g0+az*24)+8))
	aF = g1 + h + 17
	dU = dT
bB:
	g2 = *(*int32)(unsafe.Add(a, uint32(aF+-5)))
	if g2 != base.I32_trunc_sat_f64_u(n) {
		goto bC
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if g3&255 == 5 {
		goto h
	}
bC:
	dV = dU + -1
	if dV == 0 {
		goto b
	}
	aF = aF + 12
	dU = dV
	goto bB
j:
	if A == 0 {
		goto b
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	G = base.F64_add(base.F64_div(base.F64_convert_i32_s(A-gZ), float64(20)), float64(1))
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto E
	}
	d8 = base.I32_trunc_sat_f64_s(G)
	goto D
aT:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if dB&8 != 0 {
		goto bD
	}
	if by < 1 {
		goto b
	}
	T = S
bE:
	bz = h + T
	gL = *(*int32)(unsafe.Add(a, uint32(bz)))
	if gL != p {
		goto bF
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bz+4)))
	if dC == base.I32_trunc_sat_f64_u(n) {
		A = T
		goto j
	}
	f8 = int64(*(*uint8)(unsafe.Add(a, uint32(bz+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(dC)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f8
	iK = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iL
	gM = Fn2594(m, b+32, b+16)
	a = m.M
	if gM != 0 {
		A = T
		goto j
	}
bF:
	dD = T + 20
	if dD < dv {
		T = dD
		goto bE
	}
	goto b
aU:
	dy = dw
	goto aV
bD:
	if dB&32 == 0 {
		goto bG
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iN
	dE = b + 688
	gN = 0
	dF = *(*int32)(unsafe.Add(a, _consts[5]))
	ic = *(*float64)(unsafe.Add(a, uint32(b+80)))
	aB = dF + base.I32_trunc_sat_f64_u(ic)
	gO = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	bA = dF + gO
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+19)))
	aC = bB & 31
	dG = *(*int32)(unsafe.Add(a, uint32(aB)))
	dH = int32(1) << (uint(bB) % 32)
	if dH < 16 {
		aD = gN
		goto F
	}
	if 15 < uint32(aC) {
		goto bH
	}
	ag = base.F64_convert_i32_u(int32(5) << (uint(aC) % 32))
bI:
	if base.F64_gt(ag, float64(-2.147483649e+09)) == 0 {
		goto G
	}
	if base.F64_lt(ag, float64(2.147483648e+09)) == 0 {
		goto G
	}
	aD = base.I32_trunc_sat_f64_s(ag)
F:
	bC = int32(int64(bA) + int64(int32(20)<<(uint(bB)%32)))
	if aD == 0 {
		goto bJ
	}
	base.MemoryFill(m, bC, int32(0), aD)
bJ:
	if dG < 1 {
		goto bK
	}
	aE = 0
bL:
	gQ = *(*int32)(unsafe.Add(a, uint32(bA+aE*20)))
	dI = gQ
bM:
	U = dI & int32(int64(int32(2)<<(uint(aC)%32))+int64(int32(-1)))
	if dH < 32769 {
		goto bN
	}
	dJ = 2
	dK = bC + int32(uint32(U)>>(uint(dJ)%32))*20 + U<<(uint(dJ)%32)&12
	gR = *(*int32)(unsafe.Add(a, uint32(dK)))
	if gR != 0 {
		goto H
	}
	dL = aE + 1
	*(*int32)(unsafe.Add(a, uint32(dK))) = dL
	bD = dL
bO:
	if bD != dG {
		aE = bD
		goto bL
	}
bK:
	f9 = 0
	*(*int64)(unsafe.Add(a, uint32(dE))) = f9
	*(*int64)(unsafe.Add(a, uint32(dE)+8)) = f9
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+4)))
	gU = gT & 223
	*(*uint8)(unsafe.Add(a, uint32(aB)+4)) = uint8(gU)
bG:
	dO = h + S
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+19)))
	dP = int32(int64(dO) + int64(int32(20)<<(uint(bE)%32)))
	dQ = p
bP:
	V = dQ & int32(int64(int32(2)<<(uint(bE)%32))+int64(int32(-1)))
	if int32(1)<<(uint(bE)%32) < 32769 {
		goto bQ
	}
	dR = 2
	gV = *(*int32)(unsafe.Add(a, uint32(dP+int32(uint32(V)>>(uint(dR)%32))*20+V<<(uint(dR)%32)&12)))
	bF = gV
bR:
	if bF == 0 {
		goto b
	}
	bG = S + -20 + bF*20
	bH = h + bG
	gX = *(*int32)(unsafe.Add(a, uint32(bH)))
	if gX != p {
		goto bS
	}
	dS = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	if dS == base.I32_trunc_sat_f64_u(n) {
		A = bG
		goto j
	}
	ga = int64(*(*uint8)(unsafe.Add(a, uint32(bH)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(dS)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ga
	iO = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iP
	gY = Fn2594(m, b+64, b+48)
	a = m.M
	if gY != 0 {
		A = bG
		goto j
	}
bS:
	dQ = V + 1
	goto bP
G:
	gP = Fn2490(m, ag)
	a = m.M
	aD = gP
	goto F
bH:
	ag = base.F64_convert_i32_s(int32(10) << (uint(aC) % 32))
	goto bI
bT:
	dN = aE + 1
	*(*uint16)(unsafe.Add(a, uint32(dM))) = uint16(dN)
	bD = dN
	goto bO
H:
	dI = U + 1
	goto bM
bN:
	dM = bC + U>>3*20 + U<<1&14
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(dM))))
	if gS == 0 {
		goto bT
	}
	goto H
bQ:
	gW = int32(*(*uint16)(unsafe.Add(a, uint32(dP+V>>3*20+V<<1&14))))
	bF = gW
	goto bR
bA:
	if az == 1 {
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, _consts[78]))
	dX = az * 24
	dY = dW + dX
	dZ = h + dY
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(dZ)+6)))
	if 11 < uint32(aG) {
		goto bU
	}
	if aG == 0 {
		goto b
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(dZ)+8))
	bI = h + g4 + 8
	bJ = 0
bV:
	g5 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if g5 == p {
		goto bW
	}
	d0 = bJ + 1
	if aG != d0 {
		bI = bI + 12
		bJ = d0
		goto bV
	}
	goto b
I:
	fR = float64(1)
	g7 = *(*int32)(unsafe.Add(a, uint32(h+d3+dX)+8))
	d4 = h + g7 + d2*12
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if d5 == base.I32_trunc_sat_f64_u(n) {
		e = fR
		goto c
	}
	gb = int64(*(*uint8)(unsafe.Add(a, uint32(d4+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(d5)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gb
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iR
	g8 = Fn2594(m, b+112, b+96)
	a = m.M
	if g8 == 0 {
		goto b
	}
	e = fR
	goto c
bW:
	d2 = bJ + 1
	d3 = dW
	goto I
bU:
	d1 = Fn1585(m, dY, aG, p)
	a = m.M
	if d1 == 0 {
		goto b
	}
	g6 = *(*int32)(unsafe.Add(a, _consts[78]))
	d2 = d1
	d3 = g6
	goto I
bw:
	d6 = -2147483648
	goto bx
by:
	d7 = 0
	goto bz
J:
	if base.F64_lt(H, float64(0)) != 0 {
		goto bX
	}
	eT = 2147483647
bY:
	if base.F64_ne(H, H) != 0 {
		goto bZ
	}
	eU = eT
b0:
	if eU == 0 {
		d = c
		goto a
	}
	goto h
aE:
	if as != 5 {
		goto b1
	}
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if eG == 0 {
		d = c
		goto a
	}
	ht = *(*int32)(unsafe.Add(a, _consts[78]))
	hu = *(*int32)(unsafe.Add(a, uint32(c+ht+aJ*24)+8))
	aP = hu + c + 17
	eH = eG
b2:
	hv = *(*int32)(unsafe.Add(a, uint32(aP+-5)))
	if hv != base.I32_trunc_sat_f64_u(l) {
		goto b3
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if hw&255 == 5 {
		goto h
	}
b3:
	eI = eH + -1
	if eI == 0 {
		d = c
		goto a
	}
	aP = aP + 12
	eH = eI
	goto b2
i:
	if C == 0 {
		d = c
		goto a
	}
	hs = *(*int32)(unsafe.Add(a, uint32(B)+12))
	H = base.F64_add(base.F64_div(base.F64_convert_i32_s(C-hs), float64(20)), float64(1))
	if base.F64_gt(H, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(H, float64(2.147483648e+09)) == 0 {
		goto J
	}
	if base.I32_trunc_sat_f64_s(H) == 0 {
		d = c
		goto a
	}
	goto h
aF:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if eo&8 != 0 {
		goto b4
	}
	if bN < 1 {
		d = c
		goto a
	}
	Y = X
b5:
	bO = c + Y
	he = *(*int32)(unsafe.Add(a, uint32(bO)))
	if he != q {
		goto b6
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bO+4)))
	if ep == base.I32_trunc_sat_f64_u(l) {
		C = Y
		goto i
	}
	gc = int64(*(*uint8)(unsafe.Add(a, uint32(bO+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(ep)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gc
	iS = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iT
	hf = Fn2594(m, b+176, b+160)
	a = m.M
	if hf != 0 {
		C = Y
		goto i
	}
b6:
	eq = Y + 20
	if ei <= eq {
		d = c
		goto a
	}
	Y = eq
	goto b5
aG:
	el = ej
	goto aH
b4:
	if eo&32 == 0 {
		goto b7
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = iV
	er = b + 688
	hg = 0
	es = *(*int32)(unsafe.Add(a, _consts[5]))
	id = *(*float64)(unsafe.Add(a, uint32(b+224)))
	aL = es + base.I32_trunc_sat_f64_u(id)
	hh = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	bP = es + hh
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+19)))
	aM = bQ & 31
	et = *(*int32)(unsafe.Add(a, uint32(aL)))
	eu = int32(1) << (uint(bQ) % 32)
	if eu < 16 {
		aN = hg
		goto K
	}
	if 15 < uint32(aM) {
		goto b8
	}
	ah = base.F64_convert_i32_u(int32(5) << (uint(aM) % 32))
b9:
	if base.F64_gt(ah, float64(-2.147483649e+09)) == 0 {
		goto L
	}
	if base.F64_lt(ah, float64(2.147483648e+09)) == 0 {
		goto L
	}
	aN = base.I32_trunc_sat_f64_s(ah)
K:
	bR = int32(int64(bP) + int64(int32(20)<<(uint(bQ)%32)))
	if aN == 0 {
		goto ca
	}
	base.MemoryFill(m, bR, int32(0), aN)
ca:
	if et < 1 {
		goto cb
	}
	aO = 0
cc:
	hj = *(*int32)(unsafe.Add(a, uint32(bP+aO*20)))
	ev = hj
cd:
	Z = ev & int32(int64(int32(2)<<(uint(aM)%32))+int64(int32(-1)))
	if eu < 32769 {
		goto ce
	}
	ew = 2
	ex = bR + int32(uint32(Z)>>(uint(ew)%32))*20 + Z<<(uint(ew)%32)&12
	hk = *(*int32)(unsafe.Add(a, uint32(ex)))
	if hk != 0 {
		goto M
	}
	ey = aO + 1
	*(*int32)(unsafe.Add(a, uint32(ex))) = ey
	bS = ey
cf:
	if bS != et {
		aO = bS
		goto cc
	}
cb:
	gd = 0
	*(*int64)(unsafe.Add(a, uint32(er))) = gd
	*(*int64)(unsafe.Add(a, uint32(er)+8)) = gd
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+4)))
	hn = hm & 223
	*(*uint8)(unsafe.Add(a, uint32(aL)+4)) = uint8(hn)
b7:
	eB = c + X
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+19)))
	eC = int32(int64(eB) + int64(int32(20)<<(uint(bT)%32)))
	eD = q
cg:
	aa = eD & int32(int64(int32(2)<<(uint(bT)%32))+int64(int32(-1)))
	if int32(1)<<(uint(bT)%32) < 32769 {
		goto ch
	}
	eE = 2
	ho = *(*int32)(unsafe.Add(a, uint32(eC+int32(uint32(aa)>>(uint(eE)%32))*20+aa<<(uint(eE)%32)&12)))
	bU = ho
ci:
	if bU == 0 {
		d = c
		goto a
	}
	bV = X + -20 + bU*20
	bW = c + bV
	hq = *(*int32)(unsafe.Add(a, uint32(bW)))
	if hq != q {
		goto cj
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	if eF == base.I32_trunc_sat_f64_u(l) {
		C = bV
		goto i
	}
	ge = int64(*(*uint8)(unsafe.Add(a, uint32(bW)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(eF)
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ge
	iW = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iX
	hr = Fn2594(m, b+208, b+192)
	a = m.M
	if hr != 0 {
		C = bV
		goto i
	}
cj:
	eD = aa + 1
	goto cg
L:
	hi = Fn2490(m, ah)
	a = m.M
	aN = hi
	goto K
b8:
	ah = base.F64_convert_i32_s(int32(10) << (uint(aM) % 32))
	goto b9
ck:
	eA = aO + 1
	*(*uint16)(unsafe.Add(a, uint32(ez))) = uint16(eA)
	bS = eA
	goto cf
M:
	ev = Z + 1
	goto cd
ce:
	ez = bR + Z>>3*20 + Z<<1&14
	hl = int32(*(*uint16)(unsafe.Add(a, uint32(ez))))
	if hl == 0 {
		goto ck
	}
	goto M
ch:
	hp = int32(*(*uint16)(unsafe.Add(a, uint32(eC+aa>>3*20+aa<<1&14))))
	bU = hp
	goto ci
b1:
	if aJ == 1 {
		d = c
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, _consts[78]))
	eK = aJ * 24
	eL = eJ + eK
	eM = c + eL
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(eM)+6)))
	if 11 < uint32(aQ) {
		goto cl
	}
	if aQ == 0 {
		d = c
		goto a
	}
	hx = *(*int32)(unsafe.Add(a, uint32(eM)+8))
	bX = c + hx + 8
	bY = 0
cm:
	hy = *(*int32)(unsafe.Add(a, uint32(bX)))
	if hy == q {
		goto cn
	}
	eN = bY + 1
	if aQ == eN {
		d = c
		goto a
	}
	bX = bX + 12
	bY = eN
	goto cm
N:
	fS = float64(1)
	hA = *(*int32)(unsafe.Add(a, uint32(c+eQ+eK)+8))
	eR = c + hA + eP*12
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	if eS == base.I32_trunc_sat_f64_u(l) {
		e = fS
		goto c
	}
	gf = int64(*(*uint8)(unsafe.Add(a, uint32(eR+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(eS)
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gf
	iY = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = iZ
	hB = Fn2594(m, b+256, b+240)
	a = m.M
	if hB == 0 {
		d = c
		goto a
	}
	e = fS
	goto c
cn:
	eP = bY + 1
	eQ = eJ
	goto N
cl:
	eO = Fn1585(m, eL, aQ, q)
	a = m.M
	if eO == 0 {
		d = c
		goto a
	}
	hz = *(*int32)(unsafe.Add(a, _consts[78]))
	eP = eO
	eQ = hz
	goto N
bX:
	eT = -2147483648
	goto bY
bZ:
	eU = 0
	goto b0
aC:
	fU = float64(1)
	goto aD
aa:
	if al != 5 {
		goto co
	}
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if ft != 0 {
		goto cp
	}
	f = 0
	goto d
g:
	if E != 0 {
		goto cq
	}
	f = 0
	goto d
ab:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if e9&8 != 0 {
		goto cr
	}
	if b3 < 1 {
		goto k
	}
	ad = ac
cs:
	b4 = i + ad
	hK = *(*int32)(unsafe.Add(a, uint32(b4)))
	if hK != r {
		goto ct
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b4+4)))
	if fa == base.I32_trunc_sat_f64_u(k) {
		E = ad
		goto g
	}
	gg = int64(*(*uint8)(unsafe.Add(a, uint32(b4+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(fa)
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gg
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i2
	hL = Fn2594(m, b+464, b+448)
	a = m.M
	if hL != 0 {
		E = ad
		goto g
	}
ct:
	fb = ad + 20
	if fb < e3 {
		ad = fb
		goto cs
	}
	goto k
ac:
	e6 = e4
	goto ad
cr:
	if e9&32 == 0 {
		goto cu
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = i4
	fc = b + 688
	hM = 0
	fd = *(*int32)(unsafe.Add(a, _consts[5]))
	ie = *(*float64)(unsafe.Add(a, uint32(b+512)))
	aV = fd + base.I32_trunc_sat_f64_u(ie)
	hN = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	b5 = fd + hN
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+19)))
	aW = b6 & 31
	fe = *(*int32)(unsafe.Add(a, uint32(aV)))
	ff = int32(1) << (uint(b6) % 32)
	if ff < 16 {
		aX = hM
		goto O
	}
	if 15 < uint32(aW) {
		goto cv
	}
	ai = base.F64_convert_i32_u(int32(5) << (uint(aW) % 32))
cw:
	if base.F64_gt(ai, float64(-2.147483649e+09)) == 0 {
		goto P
	}
	if base.F64_lt(ai, float64(2.147483648e+09)) == 0 {
		goto P
	}
	aX = base.I32_trunc_sat_f64_s(ai)
O:
	b7 = int32(int64(b5) + int64(int32(20)<<(uint(b6)%32)))
	if aX == 0 {
		goto cx
	}
	base.MemoryFill(m, b7, int32(0), aX)
cx:
	if fe < 1 {
		goto cy
	}
	aY = 0
cz:
	hP = *(*int32)(unsafe.Add(a, uint32(b5+aY*20)))
	fg = hP
cA:
	ae = fg & int32(int64(int32(2)<<(uint(aW)%32))+int64(int32(-1)))
	if ff < 32769 {
		goto cB
	}
	fh = 2
	fi = b7 + int32(uint32(ae)>>(uint(fh)%32))*20 + ae<<(uint(fh)%32)&12
	hQ = *(*int32)(unsafe.Add(a, uint32(fi)))
	if hQ != 0 {
		goto Q
	}
	fj = aY + 1
	*(*int32)(unsafe.Add(a, uint32(fi))) = fj
	b8 = fj
cC:
	if b8 != fe {
		aY = b8
		goto cz
	}
cy:
	gh = 0
	*(*int64)(unsafe.Add(a, uint32(fc))) = gh
	*(*int64)(unsafe.Add(a, uint32(fc)+8)) = gh
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+4)))
	hT = hS & 223
	*(*uint8)(unsafe.Add(a, uint32(aV)+4)) = uint8(hT)
cu:
	fm = i + ac
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(fm)+19)))
	fn = int32(int64(fm) + int64(int32(20)<<(uint(b9)%32)))
	fo = r
cD:
	af = fo & int32(int64(int32(2)<<(uint(b9)%32))+int64(int32(-1)))
	if int32(1)<<(uint(b9)%32) < 32769 {
		goto cE
	}
	fp = 2
	hU = *(*int32)(unsafe.Add(a, uint32(fn+int32(uint32(af)>>(uint(fp)%32))*20+af<<(uint(fp)%32)&12)))
	ca = hU
cF:
	if ca == 0 {
		goto k
	}
	cb = ac + -20 + ca*20
	cc = i + cb
	hW = *(*int32)(unsafe.Add(a, uint32(cc)))
	if hW != r {
		goto cG
	}
	fq = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	if fq == base.I32_trunc_sat_f64_u(k) {
		E = cb
		goto g
	}
	gi = int64(*(*uint8)(unsafe.Add(a, uint32(cc)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(fq)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gi
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = i6
	hX = Fn2594(m, b+496, b+480)
	a = m.M
	if hX != 0 {
		E = cb
		goto g
	}
cG:
	fo = af + 1
	goto cD
P:
	hO = Fn2490(m, ai)
	a = m.M
	aX = hO
	goto O
cv:
	ai = base.F64_convert_i32_s(int32(10) << (uint(aW) % 32))
	goto cw
cH:
	fl = aY + 1
	*(*uint16)(unsafe.Add(a, uint32(fk))) = uint16(fl)
	b8 = fl
	goto cC
Q:
	fg = ae + 1
	goto cA
cB:
	fk = b7 + ae>>3*20 + ae<<1&14
	hR = int32(*(*uint16)(unsafe.Add(a, uint32(fk))))
	if hR == 0 {
		goto cH
	}
	goto Q
cE:
	hV = int32(*(*uint16)(unsafe.Add(a, uint32(fn+af>>3*20+af<<1&14))))
	ca = hV
	goto cF
cq:
	hY = *(*int32)(unsafe.Add(a, uint32(D)+12))
	I = base.F64_add(base.F64_div(base.F64_convert_i32_s(E-hY), float64(20)), float64(1))
	if base.F64_gt(I, float64(-2.147483649e+09)) == 0 {
		goto cI
	}
	if base.F64_lt(I, float64(2.147483648e+09)) != 0 {
		f = base.I32_trunc_sat_f64_s(I)
		goto d
	}
cI:
	if base.F64_lt(I, float64(0)) != 0 {
		goto cJ
	}
	fr = 2147483647
cK:
	if base.F64_ne(I, I) != 0 {
		goto cL
	}
	fs = fr
cM:
	f = fs
	goto d
cJ:
	fr = -2147483648
	goto cK
cL:
	fs = 0
	goto cM
co:
	if aT != 1 {
		goto cN
	}
	f = 0
	goto d
cp:
	hZ = *(*int32)(unsafe.Add(a, _consts[78]))
	h0 = *(*int32)(unsafe.Add(a, uint32(i+hZ+aT*24)+8))
	aZ = h0 + i + 17
	fu = ft
cO:
	h1 = *(*int32)(unsafe.Add(a, uint32(aZ+-5)))
	if h1 != base.I32_trunc_sat_f64_u(k) {
		goto cP
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if h2&255 == 5 {
		goto cQ
	}
cP:
	fv = fu + -1
	if fv != 0 {
		aZ = aZ + 12
		fu = fv
		goto cO
	}
	f = 0
	goto d
cQ:
	f = 1
	goto d
cN:
	fw = 0
	fx = *(*int32)(unsafe.Add(a, _consts[78]))
	fy = aT * 24
	fz = fx + fy
	fA = i + fz
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(fA)+6)))
	if 11 < uint32(a0) {
		goto cR
	}
	if a0 == 0 {
		f = fw
		goto d
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(fA)+8))
	cd = i + h3 + 8
	ce = 0
cS:
	h4 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if h4 == r {
		goto cT
	}
	fB = ce + 1
	if a0 != fB {
		cd = cd + 12
		ce = fB
		goto cS
	}
	f = 0
	goto d
R:
	h6 = *(*int32)(unsafe.Add(a, uint32(i+fE+fy)+8))
	fF = i + h6 + fD*12
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	if fG != base.I32_trunc_sat_f64_u(k) {
		goto cU
	}
	f = 1
	goto d
cT:
	fD = ce + 1
	fE = fx
	goto R
cR:
	fC = Fn1585(m, fz, a0, r)
	a = m.M
	if fC == 0 {
		f = fw
		goto d
	}
	h5 = *(*int32)(unsafe.Add(a, _consts[78]))
	fD = fC
	fE = h5
	goto R
cU:
	gj = int64(*(*uint8)(unsafe.Add(a, uint32(fF+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(fG)
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gj
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = i8
	h7 = Fn2594(m, b+544, b+528)
	a = m.M
	f = base.B2i32(h7 != 0)
	goto d
ag:
	fV = float64(1)
	goto ah
}
func Fn1154(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ag, a1, cm, cn, gj, gk, gl, E, gm, gn, gp, gq, gr, gs, ah, gt int64
	var gu, gv, gw, co, cp, gx, gy, gz, cq, gA, cr, gB, gC, cs, gD, gE int64
	var gF, gG, gH, o, gI, gJ, gK, gL, ct, p, cu, gM, gN, gO, gP, cv int64
	var cw, gQ, gR, cx, gS, gT, gU, cy, gV, gW, gX, gY, cz, cA, gZ, g0 int64
	var cB, g1, g2, a2, g3, cC, cD, cE, g4, g5, cF, cG, g6, g7, cH, g8 int64
	var g9, cI, cJ, cK, ha, hb, cL, a3, hc, hd, cM, q, cN, he, hf, hg int64
	var hh, cO, cP, hi, hj, cQ, hk, hl int64
	var hm, b, hn, cR, ho, u, j, hp, hq, cS, hr, hs, ht, ai, a4, cT int32
	var v, aj, a5, cU, cV, cW, cX, a6, cY, F, a7, cZ, c0, c1, c2, ak int32
	var a8, G, c3, c4, c5, a9, ba, c6, c7, c8, c9, da, hu, al, hv, hw int32
	var hx, hy, c, am, bb, db, w, bc, dc, dd, de, df, bd, dg, H, be int32
	var dh, di, dj, dk, an, bf, I, dl, dm, dn, bg, bh, do, dp, dq, dr int32
	var ds, bi, ao, dt, du, hz, dv, ap, bj, hA, dw, bk, dx, dy, J, dz int32
	var dA, r, dB, k, aq, hB, bl, K, dC, dD, dE, dF, ar, dG, hC, hD int32
	var dH, dI, L, bm, hE, dJ, hF, dK, dL, hG, dM, as, hH, bn, bo, at int32
	var dN, dO, hI, au, bp, av, hJ, dP, N, dQ, dR, hK, dS, dT, hL, dU int32
	var bq, hM, hN, dV, br, dW, dX, O, dY, hO, hP, bs, bt, bu, hQ, dZ int32
	var hR, x, hS, d0, d1, bv, d2, hT, hU, hV, aw, bw, hW, hX, d3, d4 int32
	var d5, d6, d7, ax, hY, bx, by, hZ, d8, d9, h0, ay, ea, h1, eb, ec int32
	var h2, P, h3, bz, ed, h4, ee, h5, d, bA, h6, h7, h8, bB, az, ef int32
	var eg, h9, eh, aA, bC, ia, ei, bD, ej, ek, Q, el, em, s, e, l int32
	var aB, ib, bE, R, en, eo, ep, eq, aC, er, ic, id, es, et, S, bF int32
	var ie, eu, ig, ev, ew, ih, ex, aD, ii, bG, bH, aE, ey, ez, ij, aF int32
	var bI, aG, ik, eA, T, eB, eC, il, eD, eE, im, eF, bJ, in, io, eG int32
	var bK, eH, eI, U, eJ, ip, iq, bL, bM, bN, ir, eK, is, y, it, eL int32
	var iu, iv, iw, aH, bO, ix, iy, eM, eN, eO, eP, eQ, aI, iz, bP, bQ int32
	var iA, eR, eS, iB, aJ, eT, iC, eU, eV, iD, eW, eX, bR, aK, iE, bS int32
	var eY, iF, eZ, iG, bT, e0, bU, iH, iI, iJ, iK, iL, iM, e1, e2, iN int32
	var aL, iO, aM, bV, e3, z, aN, bW, e4, e5, e6, e7, bX, e8, V, bY int32
	var e9, fa, fb, fc, aO, bZ, W, fd, fe, ff, b0, b1, fg, fh, fi, fj int32
	var fk, b2, aP, fl, fm, iP, fn, aQ, b3, iQ, fo, b4, fp, fq, X, fr int32
	var fs, t, ft, f, n, aR, iR, b5, Y, fu, fv, fw, fx, aS, fy, iS int32
	var iT, fz, fA, Z, b6, iU, fB, iV, fC, fD, iW, fE, aT, iX, b7, b8 int32
	var aU, fF, fG, iY, aV, b9, aW, iZ, fH, aa, fI, fJ, i0, fK, fL, i1 int32
	var fM, ca, i2, i3, fN, cb, fO, fP, ab, fQ, i4, i5, cc, cd, ce, i6 int32
	var fR, i7, A, i8, fS, fT, i9, ja, jb, aX, cf, jc, jd, fU, fV, fW int32
	var fX, fY, aY, je, cg, ch, jf, fZ, f0, jg, aZ, f1, jh, f2, f3, ji int32
	var f4, ci, ac, jj, cj, f5, jk, f6, jl int32
	var ck, jm, a0, f7, jn, f8, jo, f9, g, ga, h, jp, ad, B, gb, gc float64
	var cl, jq, ae, C, gd, ge, jr, gf, gg, gh, gi, i, js, af, D float64
	ag = 0
	hm = m.G0
	b = hm - 816
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ag
	ck = *(*float64)(unsafe.Add(a, uint32(l2)))
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(a1) != 7 {
		a0 = ck
		E = a1
		goto u
	}
	if base.I32_trunc_sat_f64_u(ck) == 0 {
		a0 = ck
		E = a1
		goto u
	}
	cm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cm
	cn = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cn
	gj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cm
	Fn1127(m, b+784, b+672, b+656)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto d
	}
	jm = *(*float64)(unsafe.Add(a, uint32(b)+784))
	gl = *(*int64)(unsafe.Add(a, uint32(b)+792))
	a0 = jm
	E = gl
u:
	cR = base.I32_wrap_i64(E)
	if cR != 5 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = a0
v:
	gr = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gs
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ah == 0 {
		goto w
	}
	f7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	u = base.I32_trunc_sat_f64_u(f7)
	if ah != 7 {
		goto S
	}
	if u == 0 {
		goto w
	}
S:
	j = base.I32_wrap_i64(ah)
	if j != 33 {
		goto T
	}
	gt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gw
	Fn1281(m, b+736, b+48, b+32)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto d
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if hq != 0 {
		goto x
	}
	jn = *(*float64)(unsafe.Add(a, uint32(b)+736))
	cS = base.I32_trunc_sat_f64_u(jn)
	if cS != 0 {
		goto x
	}
	if cS != 0 {
		goto U
	}
	f8 = float64(0)
V:
	f9 = f8
	cq = 2
W:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cq
	*(*float64)(unsafe.Add(a, uint32(l0))) = f9
e:
	m.G0 = b + 816
	return
d:
	return
R:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = a0
	if cR&-129 == 67 {
		gm = *(*int64)(unsafe.Add(a, uint32(b)+808))
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = gm
		gn = *(*int64)(unsafe.Add(a, uint32(b)+800))
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = gn
		goto v
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gq
	Fn982(m, b+784, b+640)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto d
	}
	goto v
f:
	hc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hd
	Fn1129(m, b+800, b+208)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto d
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if base.I32_wrap_i64(cM) != 7 {
		goto a
	}
	gi = *(*float64)(unsafe.Add(a, uint32(b)+800))
	i = *(*float64)(unsafe.Add(a, uint32(b)+752))
	q = *(*int64)(unsafe.Add(a, uint32(b)+760))
	aM = base.I32_wrap_i64(q)
	if aM == 5 {
		t = 0
		goto y
	}
	bV = base.I32_trunc_sat_f64_u(i)
	e3 = 2147483647
	if uint32(bV) < uint32(e3) {
		goto X
	}
	z = e3
Y:
	aN = *(*int32)(unsafe.Add(a, _consts[5]))
	bW = *(*int32)(unsafe.Add(a, uint32(aN+bV)))
	if aM != 67 {
		goto Z
	}
	e4 = 1
	e5 = bW << (uint(e4) % 32)
	if e4 <= e5 {
		goto aa
	}
	X = 374761393
o:
	fr = (int32(uint32(X)>>15) ^ X) * -2048144777
	fs = (int32(uint32(fr)>>13) ^ fr) * -1028477379
	t = int32(uint32(fs)>>16) ^ fs
y:
	ft = base.I32_trunc_sat_f64_u(gi)
	if ft == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[5]))
	n = f + ft
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(n)+6)))
	if aR != 0 {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cM
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = gi
	iR = *(*int32)(unsafe.Add(a, uint32(n)))
	b5 = iR * 20
	Y = *(*int32)(unsafe.Add(a, uint32(n)+12))
	fu = b5 + Y
	if aM != 5 {
		goto ac
	}
	if b5 < 1 {
		goto a
	}
	fv = base.I32_trunc_sat_f64_u(i)
	fw = 2147483647
	if uint32(fv) < uint32(fw) {
		goto ad
	}
	fx = fw
ae:
	aS = Y
af:
	fy = f + aS
	iS = *(*int32)(unsafe.Add(a, uint32(fy+4)))
	if iS != fx {
		goto ag
	}
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(fy+18))))
	if iT&255 == 5 {
		A = aS
		goto g
	}
ag:
	fz = aS + 20
	if fz < fu {
		aS = fz
		goto af
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto e
p:
	gd = *(*float64)(unsafe.Add(a, uint32(b)+752))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 0
	bT = *(*int32)(unsafe.Add(a, _consts[5]))
	e0 = *(*int32)(unsafe.Add(a, uint32(bT+u)))
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g3
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a2
	bU = Fn1083(m, b+624)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto d
	}
	if bU == -1 {
		goto ah
	}
	if bU < e0 {
		goto ai
	}
	cC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cC
l:
	iM = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if iM != 0 {
		goto aj
	}
	jr = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(jr) == 0 {
		goto f
	}
aj:
	cK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cK
	ha = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hb
	cL = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cK
	gf = *(*float64)(unsafe.Add(a, uint32(b)+752))
	a3 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+760)))
	e1 = Fn2607(m, b+512, b+496)
	a = m.M
	if e1 != 2 {
		aL = e1
		goto q
	}
	e2 = 0
	if base.B2i32(a3 != 2)&base.B2i32(a3 != 1) != 0 {
		aL = e2
		goto q
	}
	if a3 == 2 {
		goto ak
	}
	gg = gf
al:
	if base.F64_ne(gg, float64(0)) != 0 {
		aL = e2
		goto q
	}
	iN = *(*int32)(unsafe.Add(a, uint32(bT)+304))
	aL = base.B2i32(iN == 0)
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if aL != 0 {
		goto am
	}
	gh = float64(1)
an:
	*(*float64)(unsafe.Add(a, uint32(l0))) = gh
	goto e
r:
	if u == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[5]))
	l = e + u
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if aB != 0 {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = f7
	ib = *(*int32)(unsafe.Add(a, uint32(l)))
	bE = ib * 20
	R = *(*int32)(unsafe.Add(a, uint32(l)+12))
	en = bE + R
	if ai != 5 {
		goto ap
	}
	if bE < 1 {
		goto c
	}
	eo = base.I32_trunc_sat_f64_u(g)
	ep = 2147483647
	if uint32(eo) < uint32(ep) {
		goto aq
	}
	eq = ep
ar:
	aC = R
as:
	er = e + aC
	ic = *(*int32)(unsafe.Add(a, uint32(er+4)))
	if ic != eq {
		goto at
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(er+18))))
	if id&255 == 5 {
		y = aC
		goto h
	}
at:
	es = aC + 20
	if es < en {
		aC = es
		goto as
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto e
m:
	el = (int32(uint32(Q)>>15) ^ Q) * -2048144777
	em = (int32(uint32(el)>>13) ^ el) * -1028477379
	s = int32(uint32(em)>>16) ^ em
	goto r
au:
	bB = a5 + v
	if a5 < 4 {
		aA = v
		bC = 374761393
		goto av
	}
	az = v
	ef = 374761393
aw:
	eg = az + 4
	h9 = *(*int32)(unsafe.Add(a, uint32(aj+4+az)))
	eh = base.I32_rotl(h9*-1028477379+ef, int32(17)) * 668265263
	if az+8 <= bB {
		az = eg
		ef = eh
		goto aw
	}
	aA = eg
	bC = eh
av:
	if bB == aA {
		bD = bC
		goto ax
	}
	ia = *(*int32)(unsafe.Add(a, uint32(aj+aA)+4))
	ei = -1
	bD = base.I32_rotl(ia&int32(int64(ei<<(uint((bB-aA)<<3)%32))^int64(ei))*-1028477379+bC, int32(17)) * 668265263
ax:
	ej = (int32(uint32(bD)>>15) ^ bD) * -2048144777
	ek = (int32(uint32(ej)>>13) ^ ej) * -1028477379
	s = int32(uint32(ek)>>16) ^ ek
	goto r
ay:
	gI = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gJ
	al = Fn1083(m, b+480)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto d
	}
	if al == -1 {
		goto f
	}
	gK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gL
	Fn1129(m, b+800, b+464)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto d
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if base.I32_wrap_i64(ct) == 7 {
		goto az
	}
	hx = *(*int32)(unsafe.Add(a, _consts[5]))
	d = hx
b:
	gb = float64(0)
	bA = d + u
	h6 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if uint32(h6) <= uint32(al) {
		cl = gb
		goto z
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if uint32(h7) <= uint32(al) {
		cl = gb
		goto z
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	gU = *(*int64)(unsafe.Add(a, uint32(d+h8+al<<3)))
	if gU != 0 {
		goto aA
	}
	gc = float64(0)
aB:
	cl = gc
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = cl
	goto e
aC:
	if j == 195 {
		goto p
	}
	goto f
w:
	Fn2501(m, 42, 41240)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	if 11 < uint32(j+-80) {
		goto aD
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if gA&4294967167 == 67 {
		goto aE
	}
	cr = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cr
aF:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cs
	gD = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gD
	if base.I32_wrap_i64(cs) != 1 {
		goto f
	}
	gE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gH
	Fn1091(m, l0, b+80, b+64)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto d
	}
	goto e
x:
	co = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = co
	cp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cp
	gx = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gy
	*(*int64)(unsafe.Add(a, uint32(b))) = co
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cp
	Fn1139(m, b+800, b+16, b, -2091850227)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto d
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+808))
	jo = *(*float64)(unsafe.Add(a, uint32(b)+800))
	f9 = jo
	cq = gz
	goto W
U:
	f8 = float64(1)
	goto V
aD:
	if 66 < j {
		goto aG
	}
	if j == 7 {
		goto aH
	}
	if j != 36 {
		goto f
	}
	goto p
aE:
	gB = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gC
	Fn1605(m, b+800, b+224)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto d
	}
	goto aF
aH:
	g = *(*float64)(unsafe.Add(a, uint32(b)+752))
	o = *(*int64)(unsafe.Add(a, uint32(b)+760))
	ai = base.I32_wrap_i64(o)
	if ai == 5 {
		s = 0
		goto r
	}
	a4 = base.I32_trunc_sat_f64_u(g)
	cT = 2147483647
	if uint32(a4) < uint32(cT) {
		goto aI
	}
	v = cT
aJ:
	aj = *(*int32)(unsafe.Add(a, _consts[5]))
	a5 = *(*int32)(unsafe.Add(a, uint32(aj+a4)))
	if ai != 67 {
		goto au
	}
	cU = 1
	cV = a5 << (uint(cU) % 32)
	if cU <= cV {
		goto aK
	}
	Q = 374761393
	goto m
aG:
	switch j + -67 {
	case 0:
		goto p
	case 1, 2, 3, 4:
		goto f
	case 5:
		goto ay
	default:
		goto aC
	}
aI:
	v = a4
	goto aJ
aK:
	cW = cV + v
	cX = 0
	a6 = cX
	cY = cX
	F = v + 2
	a7 = 374761393
aL:
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(aj+F+2))))
	c0 = int32(int64(cZ&255<<(uint(a6)%32)) | int64(cY))
	c1 = a6 + 8
	if c1 != 32 {
		ak = c1
		a8 = c0
		G = a7
		goto aM
	}
	c2 = 0
	ak = c2
	a8 = c2
	G = base.I32_rotl(c0*-1028477379+a7, int32(17)) * 668265263
aM:
	c3 = int32(uint32(cZ) >> 8)
	if c3 == 0 {
		a9 = ak
		ba = a8
		goto aN
	}
	c4 = int32(int64(c3<<(uint(ak)%32)) | int64(a8))
	c5 = ak + 8
	if c5 == 32 {
		goto aO
	}
	a9 = c5
	ba = c4
aN:
	if cW <= F {
		goto aP
	}
	c8 = a9
	c9 = ba
	da = G
aQ:
	a6 = c8
	cY = c9
	F = F + 2
	a7 = da
	goto aL
aP:
	if a9 == 0 {
		Q = G
		goto m
	}
	Q = base.I32_rotl(ba*-1028477379+G, int32(17)) * 668265263
	goto m
aO:
	c6 = base.I32_rotl(c4*-1028477379+G, int32(17)) * 668265263
	c7 = 0
	if F < cW {
		c8 = c7
		c9 = c7
		da = c6
		goto aQ
	}
	Q = c6
	goto m
az:
	ga = *(*float64)(unsafe.Add(a, uint32(b)+800))
	hy = 0
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	h = *(*float64)(unsafe.Add(a, uint32(b)+752))
	p = *(*int64)(unsafe.Add(a, uint32(b)+760))
	am = base.I32_wrap_i64(p)
	if am == 5 {
		r = hy
		goto A
	}
	bb = base.I32_trunc_sat_f64_u(h)
	db = 2147483647
	if uint32(bb) < uint32(db) {
		goto aR
	}
	w = db
aS:
	bc = *(*int32)(unsafe.Add(a, uint32(c+bb)))
	if am != 67 {
		goto aT
	}
	dc = 1
	dd = bc << (uint(dc) % 32)
	if dc <= dd {
		goto aU
	}
	J = 374761393
s:
	dz = (int32(uint32(J)>>15) ^ J) * -2048144777
	dA = (int32(uint32(dz)>>13) ^ dz) * -1028477379
	r = int32(uint32(dA)>>16) ^ dA
A:
	dB = base.I32_trunc_sat_f64_u(ga)
	if dB == 0 {
		d = c
		goto b
	}
	k = c + dB
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(k)+6)))
	if aq != 0 {
		goto aV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ct
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = ga
	hB = *(*int32)(unsafe.Add(a, uint32(k)))
	bl = hB * 20
	K = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dC = bl + K
	if am != 5 {
		goto aW
	}
	if bl < 1 {
		d = c
		goto b
	}
	dD = base.I32_trunc_sat_f64_u(h)
	dE = 2147483647
	if uint32(dD) < uint32(dE) {
		goto aX
	}
	dF = dE
aY:
	ar = K
aZ:
	dG = c + ar
	hC = *(*int32)(unsafe.Add(a, uint32(dG+4)))
	if hC != dF {
		goto a0
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(dG+18))))
	if hD&255 == 5 {
		x = ar
		goto i
	}
a0:
	dH = ar + 20
	if dC <= dH {
		d = c
		goto b
	}
	ar = dH
	goto aZ
aR:
	w = bb
	goto aS
aT:
	bi = bc + w
	if bc < 4 {
		ap = w
		bj = 374761393
		goto a1
	}
	ao = w
	dt = 374761393
a2:
	du = ao + 4
	hz = *(*int32)(unsafe.Add(a, uint32(c+4+ao)))
	dv = base.I32_rotl(hz*-1028477379+dt, int32(17)) * 668265263
	if ao+8 <= bi {
		ao = du
		dt = dv
		goto a2
	}
	ap = du
	bj = dv
a1:
	if bi == ap {
		bk = bj
		goto a3
	}
	hA = *(*int32)(unsafe.Add(a, uint32(c+ap)+4))
	dw = -1
	bk = base.I32_rotl(hA&int32(int64(dw<<(uint((bi-ap)<<3)%32))^int64(dw))*-1028477379+bj, int32(17)) * 668265263
a3:
	dx = (int32(uint32(bk)>>15) ^ bk) * -2048144777
	dy = (int32(uint32(dx)>>13) ^ dx) * -1028477379
	r = int32(uint32(dy)>>16) ^ dy
	goto A
aU:
	de = dd + w
	df = 0
	bd = df
	dg = df
	H = w + 2
	be = 374761393
a4:
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(c+H+2))))
	di = int32(int64(dh&255<<(uint(bd)%32)) | int64(dg))
	dj = bd + 8
	if dj != 32 {
		an = dj
		bf = di
		I = be
		goto a5
	}
	dk = 0
	an = dk
	bf = dk
	I = base.I32_rotl(di*-1028477379+be, int32(17)) * 668265263
a5:
	dl = int32(uint32(dh) >> 8)
	if dl == 0 {
		bg = an
		bh = bf
		goto a6
	}
	dm = int32(int64(dl<<(uint(an)%32)) | int64(bf))
	dn = an + 8
	if dn == 32 {
		goto a7
	}
	bg = dn
	bh = dm
a6:
	if de <= H {
		goto a8
	}
	dq = bg
	dr = bh
	ds = I
a9:
	bd = dq
	dg = dr
	H = H + 2
	be = ds
	goto a4
a8:
	if bg == 0 {
		J = I
		goto s
	}
	J = base.I32_rotl(bh*-1028477379+I, int32(17)) * 668265263
	goto s
a7:
	do = base.I32_rotl(dm*-1028477379+I, int32(17)) * 668265263
	dp = 0
	if H < de {
		dq = dp
		dr = dp
		ds = do
		goto a9
	}
	J = do
	goto s
j:
	h3 = *(*int32)(unsafe.Add(a, _consts[78]))
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(k)+6)))
	if bz != 0 {
		goto ba
	}
	ed = k + 12
bb:
	h4 = *(*int32)(unsafe.Add(a, uint32(ed)))
	if bz != 0 {
		goto bc
	}
	ee = 20
bd:
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+h4+(P+-1)*ee+16))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(int32(uint32(h5)>>2) & 1)
	goto e
aV:
	if am != 5 {
		goto be
	}
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if d2 == 0 {
		d = c
		goto b
	}
	hT = 0
	hU = *(*int32)(unsafe.Add(a, _consts[78]))
	hV = *(*int32)(unsafe.Add(a, uint32(c+hU+aq*24)+8))
	aw = hV + c + 17
	bw = hT
bf:
	hW = *(*int32)(unsafe.Add(a, uint32(aw+-5)))
	if hW != base.I32_trunc_sat_f64_u(h) {
		goto bg
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if hX&255 == 5 {
		goto bh
	}
bg:
	d3 = bw + 1
	if d2 == d3 {
		d = c
		goto b
	}
	aw = aw + 12
	bw = d3
	goto bf
i:
	if x == 0 {
		d = c
		goto b
	}
	hS = *(*int32)(unsafe.Add(a, uint32(k)+12))
	B = base.F64_add(base.F64_div(base.F64_convert_i32_s(x-hS), float64(20)), float64(1))
	if base.F64_gt(B, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(B, float64(2.147483648e+09)) == 0 {
		goto B
	}
	d0 = base.I32_trunc_sat_f64_s(B)
	if d0 == 0 {
		d = c
		goto b
	}
	P = d0
	goto j
aW:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if dI&8 != 0 {
		goto bi
	}
	if bl < 1 {
		d = c
		goto b
	}
	L = K
bj:
	bm = c + L
	hE = *(*int32)(unsafe.Add(a, uint32(bm)))
	if hE != r {
		goto bk
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bm+4)))
	if dJ == base.I32_trunc_sat_f64_u(h) {
		x = L
		goto i
	}
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(bm+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(dJ)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cu
	gM = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gN
	hF = Fn2594(m, b+368, b+352)
	a = m.M
	if hF != 0 {
		x = L
		goto i
	}
bk:
	dK = L + 20
	if dC <= dK {
		d = c
		goto b
	}
	L = dK
	goto bj
aX:
	dF = dD
	goto aY
bi:
	if dI&32 == 0 {
		goto bl
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gP
	dL = b + 800
	hG = 0
	dM = *(*int32)(unsafe.Add(a, _consts[5]))
	jp = *(*float64)(unsafe.Add(a, uint32(b+416)))
	as = dM + base.I32_trunc_sat_f64_u(jp)
	hH = *(*int32)(unsafe.Add(a, uint32(as)+12))
	bn = dM + hH
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+19)))
	at = bo & 31
	dN = *(*int32)(unsafe.Add(a, uint32(as)))
	dO = int32(1) << (uint(bo) % 32)
	if dO < 16 {
		au = hG
		goto C
	}
	if 15 < uint32(at) {
		goto bm
	}
	ad = base.F64_convert_i32_u(int32(5) << (uint(at) % 32))
bn:
	if base.F64_gt(ad, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(ad, float64(2.147483648e+09)) == 0 {
		goto D
	}
	au = base.I32_trunc_sat_f64_s(ad)
C:
	bp = int32(int64(bn) + int64(int32(20)<<(uint(bo)%32)))
	if au == 0 {
		goto bo
	}
	base.MemoryFill(m, bp, int32(0), au)
bo:
	if dN < 1 {
		goto bp
	}
	av = 0
bq:
	hJ = *(*int32)(unsafe.Add(a, uint32(bn+av*20)))
	dP = hJ
br:
	N = dP & int32(int64(int32(2)<<(uint(at)%32))+int64(int32(-1)))
	if dO < 32769 {
		goto bs
	}
	dQ = 2
	dR = bp + int32(uint32(N)>>(uint(dQ)%32))*20 + N<<(uint(dQ)%32)&12
	hK = *(*int32)(unsafe.Add(a, uint32(dR)))
	if hK != 0 {
		goto E
	}
	dS = av + 1
	*(*int32)(unsafe.Add(a, uint32(dR))) = dS
	bq = dS
bt:
	if bq != dN {
		av = bq
		goto bq
	}
bp:
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(dL))) = cv
	*(*int64)(unsafe.Add(a, uint32(dL)+8)) = cv
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	hN = hM & 223
	*(*uint8)(unsafe.Add(a, uint32(as)+4)) = uint8(hN)
bl:
	dV = c + K
	br = int32(*(*uint8)(unsafe.Add(a, uint32(dV)+19)))
	dW = int32(int64(dV) + int64(int32(20)<<(uint(br)%32)))
	dX = r
bu:
	O = dX & int32(int64(int32(2)<<(uint(br)%32))+int64(int32(-1)))
	if int32(1)<<(uint(br)%32) < 32769 {
		goto bv
	}
	dY = 2
	hO = *(*int32)(unsafe.Add(a, uint32(dW+int32(uint32(O)>>(uint(dY)%32))*20+O<<(uint(dY)%32)&12)))
	bs = hO
bw:
	if bs == 0 {
		d = c
		goto b
	}
	bt = K + -20 + bs*20
	bu = c + bt
	hQ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if hQ != r {
		goto bx
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if dZ == base.I32_trunc_sat_f64_u(h) {
		x = bt
		goto i
	}
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(bu)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(dZ)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cw
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gR
	hR = Fn2594(m, b+400, b+384)
	a = m.M
	if hR != 0 {
		x = bt
		goto i
	}
bx:
	dX = O + 1
	goto bu
D:
	hI = Fn2490(m, ad)
	a = m.M
	au = hI
	goto C
bm:
	ad = base.F64_convert_i32_s(int32(10) << (uint(at) % 32))
	goto bn
by:
	dU = av + 1
	*(*uint16)(unsafe.Add(a, uint32(dT))) = uint16(dU)
	bq = dU
	goto bt
E:
	dP = N + 1
	goto br
bs:
	dT = bp + N>>3*20 + N<<1&14
	hL = int32(*(*uint16)(unsafe.Add(a, uint32(dT))))
	if hL == 0 {
		goto by
	}
	goto E
bv:
	hP = int32(*(*uint16)(unsafe.Add(a, uint32(dW+O>>3*20+O<<1&14))))
	bs = hP
	goto bw
B:
	if base.F64_lt(B, float64(0)) != 0 {
		goto bz
	}
	d1 = 2147483647
bA:
	if base.F64_ne(B, B) != 0 {
		goto bB
	}
	bv = d1
bC:
	if bv == 0 {
		d = c
		goto b
	}
	P = bv
	goto j
bz:
	d1 = -2147483648
	goto bA
bB:
	bv = 0
	goto bC
bh:
	P = bw + 1
	goto j
be:
	if aq == 1 {
		d = c
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, _consts[78]))
	d5 = aq * 24
	d6 = d4 + d5
	d7 = c + d6
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(d7)+6)))
	if 11 < uint32(ax) {
		goto bD
	}
	if ax == 0 {
		d = c
		goto b
	}
	hY = *(*int32)(unsafe.Add(a, uint32(d7)+8))
	bx = c + hY + 8
	by = 0
bE:
	hZ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if hZ == r {
		goto bF
	}
	d8 = by + 1
	if ax == d8 {
		d = c
		goto b
	}
	bx = bx + 12
	by = d8
	goto bE
F:
	h1 = *(*int32)(unsafe.Add(a, uint32(c+ea+d5)+8))
	eb = c + h1 + ay*12
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	if ec == base.I32_trunc_sat_f64_u(h) {
		P = ay
		goto j
	}
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(eb+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(ec)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cx
	gS = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gT
	h2 = Fn2594(m, b+448, b+432)
	a = m.M
	if h2 == 0 {
		d = c
		goto b
	}
	P = ay
	goto j
bF:
	ay = by + 1
	ea = d4
	goto F
bD:
	d9 = Fn1585(m, d6, ax, r)
	a = m.M
	if d9 == 0 {
		d = c
		goto b
	}
	h0 = *(*int32)(unsafe.Add(a, _consts[78]))
	ay = d9
	ea = h0
	goto F
ba:
	ed = c + h3 + bz*24 + 8
	goto bb
bc:
	ee = 12
	goto bd
aA:
	gc = float64(1)
	goto aB
n:
	iE = *(*int32)(unsafe.Add(a, _consts[78]))
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if bS != 0 {
		goto bG
	}
	eY = l + 12
bH:
	iF = *(*int32)(unsafe.Add(a, uint32(eY)))
	if bS != 0 {
		goto bI
	}
	eZ = 20
bJ:
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(e+iF+(aK+-1)*eZ+16))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(int32(uint32(iG)>>2) & 1)
	goto e
bK:
	aK = bO + 1
	goto n
G:
	if bR != 0 {
		aK = bR
		goto n
	}
	goto c
H:
	if base.F64_lt(C, float64(0)) != 0 {
		goto bL
	}
	eW = 2147483647
bM:
	if base.F64_ne(C, C) != 0 {
		goto bN
	}
	eX = eW
bO:
	bR = eX
	goto G
ao:
	if ai != 5 {
		goto bP
	}
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if eL == 0 {
		goto c
	}
	iu = 0
	iv = *(*int32)(unsafe.Add(a, _consts[78]))
	iw = *(*int32)(unsafe.Add(a, uint32(e+iv+aB*24)+8))
	aH = iw + e + 17
	bO = iu
bQ:
	ix = *(*int32)(unsafe.Add(a, uint32(aH+-5)))
	if ix != base.I32_trunc_sat_f64_u(g) {
		goto bR
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if iy&255 == 5 {
		goto bK
	}
bR:
	eM = bO + 1
	if eL != eM {
		aH = aH + 12
		bO = eM
		goto bQ
	}
	goto c
h:
	if y == 0 {
		goto c
	}
	it = *(*int32)(unsafe.Add(a, uint32(l)+12))
	C = base.F64_add(base.F64_div(base.F64_convert_i32_s(y-it), float64(20)), float64(1))
	if base.F64_gt(C, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(C, float64(2.147483648e+09)) == 0 {
		goto H
	}
	bR = base.I32_trunc_sat_f64_s(C)
	goto G
ap:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if et&8 != 0 {
		goto bS
	}
	if bE < 1 {
		goto c
	}
	S = R
bT:
	bF = e + S
	ie = *(*int32)(unsafe.Add(a, uint32(bF)))
	if ie != s {
		goto bU
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bF+4)))
	if eu == base.I32_trunc_sat_f64_u(g) {
		y = S
		goto h
	}
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(bF+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(eu)
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cy
	gV = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gW
	ig = Fn2594(m, b+256, b+240)
	a = m.M
	if ig != 0 {
		y = S
		goto h
	}
bU:
	ev = S + 20
	if ev < en {
		S = ev
		goto bT
	}
	goto c
aq:
	eq = eo
	goto ar
bS:
	if et&32 == 0 {
		goto bV
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gY
	ew = b + 800
	ih = 0
	ex = *(*int32)(unsafe.Add(a, _consts[5]))
	jq = *(*float64)(unsafe.Add(a, uint32(b+304)))
	aD = ex + base.I32_trunc_sat_f64_u(jq)
	ii = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	bG = ex + ii
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+19)))
	aE = bH & 31
	ey = *(*int32)(unsafe.Add(a, uint32(aD)))
	ez = int32(1) << (uint(bH) % 32)
	if ez < 16 {
		aF = ih
		goto I
	}
	if 15 < uint32(aE) {
		goto bW
	}
	ae = base.F64_convert_i32_u(int32(5) << (uint(aE) % 32))
bX:
	if base.F64_gt(ae, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(ae, float64(2.147483648e+09)) == 0 {
		goto J
	}
	aF = base.I32_trunc_sat_f64_s(ae)
I:
	bI = int32(int64(bG) + int64(int32(20)<<(uint(bH)%32)))
	if aF == 0 {
		goto bY
	}
	base.MemoryFill(m, bI, int32(0), aF)
bY:
	if ey < 1 {
		goto bZ
	}
	aG = 0
b0:
	ik = *(*int32)(unsafe.Add(a, uint32(bG+aG*20)))
	eA = ik
b1:
	T = eA & int32(int64(int32(2)<<(uint(aE)%32))+int64(int32(-1)))
	if ez < 32769 {
		goto b2
	}
	eB = 2
	eC = bI + int32(uint32(T)>>(uint(eB)%32))*20 + T<<(uint(eB)%32)&12
	il = *(*int32)(unsafe.Add(a, uint32(eC)))
	if il != 0 {
		goto K
	}
	eD = aG + 1
	*(*int32)(unsafe.Add(a, uint32(eC))) = eD
	bJ = eD
b3:
	if bJ != ey {
		aG = bJ
		goto b0
	}
bZ:
	cz = 0
	*(*int64)(unsafe.Add(a, uint32(ew))) = cz
	*(*int64)(unsafe.Add(a, uint32(ew)+8)) = cz
	in = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+4)))
	io = in & 223
	*(*uint8)(unsafe.Add(a, uint32(aD)+4)) = uint8(io)
bV:
	eG = e + R
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+19)))
	eH = int32(int64(eG) + int64(int32(20)<<(uint(bK)%32)))
	eI = s
b4:
	U = eI & int32(int64(int32(2)<<(uint(bK)%32))+int64(int32(-1)))
	if int32(1)<<(uint(bK)%32) < 32769 {
		goto b5
	}
	eJ = 2
	ip = *(*int32)(unsafe.Add(a, uint32(eH+int32(uint32(U)>>(uint(eJ)%32))*20+U<<(uint(eJ)%32)&12)))
	bL = ip
b6:
	if bL == 0 {
		goto c
	}
	bM = R + -20 + bL*20
	bN = e + bM
	ir = *(*int32)(unsafe.Add(a, uint32(bN)))
	if ir != s {
		goto b7
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if eK == base.I32_trunc_sat_f64_u(g) {
		y = bM
		goto h
	}
	cA = int64(*(*uint8)(unsafe.Add(a, uint32(bN)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(eK)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cA
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g0
	is = Fn2594(m, b+288, b+272)
	a = m.M
	if is != 0 {
		y = bM
		goto h
	}
b7:
	eI = U + 1
	goto b4
J:
	ij = Fn2490(m, ae)
	a = m.M
	aF = ij
	goto I
bW:
	ae = base.F64_convert_i32_s(int32(10) << (uint(aE) % 32))
	goto bX
b8:
	eF = aG + 1
	*(*uint16)(unsafe.Add(a, uint32(eE))) = uint16(eF)
	bJ = eF
	goto b3
K:
	eA = T + 1
	goto b1
b2:
	eE = bI + T>>3*20 + T<<1&14
	im = int32(*(*uint16)(unsafe.Add(a, uint32(eE))))
	if im == 0 {
		goto b8
	}
	goto K
b5:
	iq = int32(*(*uint16)(unsafe.Add(a, uint32(eH+U>>3*20+U<<1&14))))
	bL = iq
	goto b6
bP:
	if aB == 1 {
		goto c
	}
	eN = *(*int32)(unsafe.Add(a, _consts[78]))
	eO = aB * 24
	eP = eN + eO
	eQ = e + eP
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(eQ)+6)))
	if 11 < uint32(aI) {
		goto b9
	}
	if aI == 0 {
		goto c
	}
	iz = *(*int32)(unsafe.Add(a, uint32(eQ)+8))
	bP = e + iz + 8
	bQ = 0
ca:
	iA = *(*int32)(unsafe.Add(a, uint32(bP)))
	if iA == s {
		goto cb
	}
	eR = bQ + 1
	if aI != eR {
		bP = bP + 12
		bQ = eR
		goto ca
	}
	goto c
L:
	iC = *(*int32)(unsafe.Add(a, uint32(e+eT+eO)+8))
	eU = e + iC + aJ*12
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	if eV == base.I32_trunc_sat_f64_u(g) {
		aK = aJ
		goto n
	}
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(eU+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(eV)
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cB
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g2
	iD = Fn2594(m, b+336, b+320)
	a = m.M
	if iD == 0 {
		goto c
	}
	aK = aJ
	goto n
cb:
	aJ = bQ + 1
	eT = eN
	goto L
b9:
	eS = Fn1585(m, eP, aI, s)
	a = m.M
	if eS == 0 {
		goto c
	}
	iB = *(*int32)(unsafe.Add(a, _consts[78]))
	aJ = eS
	eT = iB
	goto L
bL:
	eW = -2147483648
	goto bM
bN:
	eX = 0
	goto bO
bG:
	eY = e + iE + bS*24 + 8
	goto bH
bI:
	eZ = 12
	goto bJ
ah:
	if base.I32_wrap_i64(a2) != 195 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = gd
	iK = *(*int32)(unsafe.Add(a, uint32(bT+base.I32_trunc_sat_f64_u(gd))))
	if iK != 6 {
		goto t
	}
	cH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cH
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g9
	cI = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cH
	iL = Fn2594(m, b+544, b+528)
	a = m.M
	if iL == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(e0)
	goto l
ai:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(u)
	ge = base.F64_convert_i32_s(bU)
	if j != 195 {
		goto cc
	}
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = ge
	cD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cD
	cE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cE
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cE
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = g5
	Fn1086(m, b+688, b+576, b+560)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto d
	}
	goto l
cc:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = ge
	cF = 67
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cF
	cG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cG
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cG
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = g7
	Fn1086(m, b+688, b+608, b+592)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto d
	}
	goto l
t:
	cJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cJ
	goto l
ak:
	gg = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gf))
	goto al
am:
	gh = float64(0)
	goto an
k:
	jj = *(*int32)(unsafe.Add(a, _consts[78]))
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(n)+6)))
	if cj != 0 {
		goto cd
	}
	f5 = n + 12
ce:
	jk = *(*int32)(unsafe.Add(a, uint32(f5)))
	if cj != 0 {
		goto cf
	}
	f6 = 20
cg:
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(f+jk+(ac+-1)*f6+16))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(int32(uint32(jl)>>2) & 1)
	goto e
X:
	z = bV
	goto Y
Z:
	b2 = bW + z
	if bW < 4 {
		aQ = z
		b3 = 374761393
		goto ch
	}
	aP = z
	fl = 374761393
ci:
	fm = aP + 4
	iP = *(*int32)(unsafe.Add(a, uint32(aN+4+aP)))
	fn = base.I32_rotl(iP*-1028477379+fl, int32(17)) * 668265263
	if aP+8 <= b2 {
		aP = fm
		fl = fn
		goto ci
	}
	aQ = fm
	b3 = fn
ch:
	if b2 == aQ {
		b4 = b3
		goto cj
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(aN+aQ)+4))
	fo = -1
	b4 = base.I32_rotl(iQ&int32(int64(fo<<(uint((b2-aQ)<<3)%32))^int64(fo))*-1028477379+b3, int32(17)) * 668265263
cj:
	fp = (int32(uint32(b4)>>15) ^ b4) * -2048144777
	fq = (int32(uint32(fp)>>13) ^ fp) * -1028477379
	t = int32(uint32(fq)>>16) ^ fq
	goto y
aa:
	e6 = e5 + z
	e7 = 0
	bX = e7
	e8 = e7
	V = z + 2
	bY = 374761393
ck:
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(aN+V+2))))
	fa = int32(int64(e9&255<<(uint(bX)%32)) | int64(e8))
	fb = bX + 8
	if fb != 32 {
		aO = fb
		bZ = fa
		W = bY
		goto cl
	}
	fc = 0
	aO = fc
	bZ = fc
	W = base.I32_rotl(fa*-1028477379+bY, int32(17)) * 668265263
cl:
	fd = int32(uint32(e9) >> 8)
	if fd == 0 {
		b0 = aO
		b1 = bZ
		goto cm
	}
	fe = int32(int64(fd<<(uint(aO)%32)) | int64(bZ))
	ff = aO + 8
	if ff == 32 {
		goto cn
	}
	b0 = ff
	b1 = fe
cm:
	if e6 <= V {
		goto co
	}
	fi = b0
	fj = b1
	fk = W
cp:
	bX = fi
	e8 = fj
	V = V + 2
	bY = fk
	goto ck
co:
	if b0 == 0 {
		X = W
		goto o
	}
	X = base.I32_rotl(b1*-1028477379+W, int32(17)) * 668265263
	goto o
cn:
	fg = base.I32_rotl(fe*-1028477379+W, int32(17)) * 668265263
	fh = 0
	if V < e6 {
		fi = fh
		fj = fh
		fk = fg
		goto cp
	}
	X = fg
	goto o
M:
	if base.F64_lt(D, float64(0)) != 0 {
		goto cq
	}
	f4 = 2147483647
cr:
	if base.F64_ne(D, D) != 0 {
		goto cs
	}
	ci = f4
ct:
	if ci != 0 {
		ac = ci
		goto k
	}
	goto a
ab:
	if aM != 5 {
		goto cu
	}
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if fT == 0 {
		goto a
	}
	i9 = 0
	ja = *(*int32)(unsafe.Add(a, _consts[78]))
	jb = *(*int32)(unsafe.Add(a, uint32(f+ja+aR*24)+8))
	aX = jb + f + 17
	cf = i9
cv:
	jc = *(*int32)(unsafe.Add(a, uint32(aX+-5)))
	if jc != base.I32_trunc_sat_f64_u(i) {
		goto cw
	}
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if jd&255 == 5 {
		goto cx
	}
cw:
	fU = cf + 1
	if fT != fU {
		aX = aX + 12
		cf = fU
		goto cv
	}
	goto a
g:
	if A == 0 {
		goto a
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	D = base.F64_add(base.F64_div(base.F64_convert_i32_s(A-i8), float64(20)), float64(1))
	if base.F64_gt(D, float64(-2.147483649e+09)) == 0 {
		goto M
	}
	if base.F64_lt(D, float64(2.147483648e+09)) == 0 {
		goto M
	}
	fS = base.I32_trunc_sat_f64_s(D)
	if fS != 0 {
		ac = fS
		goto k
	}
	goto a
ac:
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if fA&8 != 0 {
		goto cy
	}
	if b5 < 1 {
		goto a
	}
	Z = Y
cz:
	b6 = f + Z
	iU = *(*int32)(unsafe.Add(a, uint32(b6)))
	if iU != t {
		goto cA
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b6+4)))
	if fB == base.I32_trunc_sat_f64_u(i) {
		A = Z
		goto g
	}
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(b6+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(fB)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cN
	he = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hf
	iV = Fn2594(m, b+112, b+96)
	a = m.M
	if iV != 0 {
		A = Z
		goto g
	}
cA:
	fC = Z + 20
	if fC < fu {
		Z = fC
		goto cz
	}
	goto a
ad:
	fx = fv
	goto ae
cy:
	if fA&32 == 0 {
		goto cB
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hh
	fD = b + 800
	iW = 0
	fE = *(*int32)(unsafe.Add(a, _consts[5]))
	js = *(*float64)(unsafe.Add(a, uint32(b+160)))
	aT = fE + base.I32_trunc_sat_f64_u(js)
	iX = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	b7 = fE + iX
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+19)))
	aU = b8 & 31
	fF = *(*int32)(unsafe.Add(a, uint32(aT)))
	fG = int32(1) << (uint(b8) % 32)
	if fG < 16 {
		aV = iW
		goto N
	}
	if 15 < uint32(aU) {
		goto cC
	}
	af = base.F64_convert_i32_u(int32(5) << (uint(aU) % 32))
cD:
	if base.F64_gt(af, float64(-2.147483649e+09)) == 0 {
		goto O
	}
	if base.F64_lt(af, float64(2.147483648e+09)) == 0 {
		goto O
	}
	aV = base.I32_trunc_sat_f64_s(af)
N:
	b9 = int32(int64(b7) + int64(int32(20)<<(uint(b8)%32)))
	if aV == 0 {
		goto cE
	}
	base.MemoryFill(m, b9, int32(0), aV)
cE:
	if fF < 1 {
		goto cF
	}
	aW = 0
cG:
	iZ = *(*int32)(unsafe.Add(a, uint32(b7+aW*20)))
	fH = iZ
cH:
	aa = fH & int32(int64(int32(2)<<(uint(aU)%32))+int64(int32(-1)))
	if fG < 32769 {
		goto cI
	}
	fI = 2
	fJ = b9 + int32(uint32(aa)>>(uint(fI)%32))*20 + aa<<(uint(fI)%32)&12
	i0 = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if i0 != 0 {
		goto P
	}
	fK = aW + 1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fK
	ca = fK
cJ:
	if ca != fF {
		aW = ca
		goto cG
	}
cF:
	cO = 0
	*(*int64)(unsafe.Add(a, uint32(fD))) = cO
	*(*int64)(unsafe.Add(a, uint32(fD)+8)) = cO
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+4)))
	i3 = i2 & 223
	*(*uint8)(unsafe.Add(a, uint32(aT)+4)) = uint8(i3)
cB:
	fN = f + Y
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(fN)+19)))
	fO = int32(int64(fN) + int64(int32(20)<<(uint(cb)%32)))
	fP = t
cK:
	ab = fP & int32(int64(int32(2)<<(uint(cb)%32))+int64(int32(-1)))
	if int32(1)<<(uint(cb)%32) < 32769 {
		goto cL
	}
	fQ = 2
	i4 = *(*int32)(unsafe.Add(a, uint32(fO+int32(uint32(ab)>>(uint(fQ)%32))*20+ab<<(uint(fQ)%32)&12)))
	cc = i4
cM:
	if cc == 0 {
		goto a
	}
	cd = Y + -20 + cc*20
	ce = f + cd
	i6 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if i6 != t {
		goto cN
	}
	fR = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	if fR == base.I32_trunc_sat_f64_u(i) {
		A = cd
		goto g
	}
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(ce)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(fR)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cP
	hi = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hj
	i7 = Fn2594(m, b+144, b+128)
	a = m.M
	if i7 != 0 {
		A = cd
		goto g
	}
cN:
	fP = ab + 1
	goto cK
O:
	iY = Fn2490(m, af)
	a = m.M
	aV = iY
	goto N
cC:
	af = base.F64_convert_i32_s(int32(10) << (uint(aU) % 32))
	goto cD
cO:
	fM = aW + 1
	*(*uint16)(unsafe.Add(a, uint32(fL))) = uint16(fM)
	ca = fM
	goto cJ
P:
	fH = aa + 1
	goto cH
cI:
	fL = b9 + aa>>3*20 + aa<<1&14
	i1 = int32(*(*uint16)(unsafe.Add(a, uint32(fL))))
	if i1 == 0 {
		goto cO
	}
	goto P
cL:
	i5 = int32(*(*uint16)(unsafe.Add(a, uint32(fO+ab>>3*20+ab<<1&14))))
	cc = i5
	goto cM
cx:
	ac = cf + 1
	goto k
cu:
	if aR == 1 {
		goto a
	}
	fV = *(*int32)(unsafe.Add(a, _consts[78]))
	fW = aR * 24
	fX = fV + fW
	fY = f + fX
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(fY)+6)))
	if 11 < uint32(aY) {
		goto cP
	}
	if aY == 0 {
		goto a
	}
	je = *(*int32)(unsafe.Add(a, uint32(fY)+8))
	cg = f + je + 8
	ch = 0
cQ:
	jf = *(*int32)(unsafe.Add(a, uint32(cg)))
	if jf == t {
		goto cR
	}
	fZ = ch + 1
	if aY != fZ {
		cg = cg + 12
		ch = fZ
		goto cQ
	}
	goto a
Q:
	jh = *(*int32)(unsafe.Add(a, uint32(f+f1+fW)+8))
	f2 = f + jh + aZ*12
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	if f3 == base.I32_trunc_sat_f64_u(i) {
		ac = aZ
		goto k
	}
	cQ = int64(*(*uint8)(unsafe.Add(a, uint32(f2+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(f3)
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cQ
	hk = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hl
	ji = Fn2594(m, b+192, b+176)
	a = m.M
	if ji != 0 {
		ac = aZ
		goto k
	}
	goto a
cR:
	aZ = ch + 1
	f1 = fV
	goto Q
cP:
	f0 = Fn1585(m, fX, aY, t)
	a = m.M
	if f0 == 0 {
		goto a
	}
	jg = *(*int32)(unsafe.Add(a, _consts[78]))
	aZ = f0
	f1 = jg
	goto Q
cq:
	f4 = -2147483648
	goto cr
cs:
	ci = 0
	goto ct
cd:
	f5 = f + jj + cj*24 + 8
	goto ce
cf:
	f6 = 12
	goto cg
}
func Fn1324(m *base.Module) int32 {
	b := m.M
	var cs, a, e, ct, cu, c, cv, d, f, g, h, cw, cx, cy, cz, cA int32
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, i int32
	var j, k, l, n, o, di, p, q, r, s, dj, dk, t, u, v, w int64
	var dl, dm, x, y, z, A, dn, do, B, C, D, E, dp, dq, F, G int64
	var H, I, dr, ds, J, K, L, N, dt, du, O, P, Q, R, dv, dw int64
	var S, T, U, V, dx, dy, W, X, Y, Z, dz, dA, aa, ab, ac, ad int64
	var dB, dC, ae, af, ag, ah, dD, dE, ai, aj, ak, al, dF, dG, am, an int64
	var ao, ap, dH, dI, aq, ar, as, at, dJ, dK, au, av, aw, ax, dL, dM int64
	var ay, az, aA, aB, dN, dO, aC, aD, aE, aF, dP, dQ, aG, aH, aI, aJ int64
	var dR, dS, aK, aL, aM, aN, dT, dU, aO, aP, aQ, aR, dV, dW, aS, aT int64
	var aU, aV, dX, dY, aW, aX, aY, aZ, dZ, d0, a0, a1, a2, a3, d1, d2 int64
	var a4, a5, a6, a7, d3, d4, a8, a9, ba, bb, d5, d6, bc, bd, be, bf int64
	var d7, d8, bg, bh, bi, bj, d9, ea, bk, bl, bm, bn, eb, ec, bo, bp int64
	var bq, br, ed, ee, bs, bt, bu, bv, ef, eg, bw, bx, by, bz, eh, ei int64
	var bA, bB, bC, bD, ej, ek, bE, bF, bG, bH, el, em, bI, bJ, bK, bL int64
	var en, eo, bM, bN, bO, bP, ep, eq, bQ, bR, bS, bT, er, es, bU, bV int64
	var bW, bX, et, eu, bY, bZ, b0, b1, ev, ew, b2, b3, b4, b5, ex, ey int64
	var b6, b7, b8, b9, ez, eA, ca, cb, cc, cd, eB, eC, ce, cf, cg, ch int64
	var eD, eE, ci, cj, ck, cl, eF, eG, cm, cn, co, cp, eH, eI, cq, cr int64
	var eJ, eK, eL, eM int64
	cs = m.G0
	a = cs - 3696
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, _consts[79]))
	if e != 0 {
		i = e
		goto b
	}
	ct = *(*int32)(unsafe.Add(b, _consts[5]))
	cu = int32(*(*uint8)(unsafe.Add(b, _consts[80])))
	c = Fn2481(m, cu, 7)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	d = ct + c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 281474979856384
	f = c + 16
	g = 2147483647
	if uint32(f) < uint32(g) {
		goto c
	}
	h = g
d:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = h
	cw = 0
	*(*int32)(unsafe.Add(b, _consts[79])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+3680)) = base.F64_convert_i32_u(c)
	j = 4673902983396720640
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = j
	k = 4613303445314885481
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = k
	l = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = l
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = n
	o = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = o
	di = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = di
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = k
	Fn1312(m, a+3632, a+2192, a+2176, a+2160, cw)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	p = 4673905182419976192
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = p
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = q
	r = 4612367379483415830
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = r
	s = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = s
	dj = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = dk
	Fn1312(m, a+3632, a+2144, a+2128, a+2112, 0)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	t = 4673907381443231744
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = t
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = u
	v = 4604418534313441775
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = v
	w = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = w
	dl = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = dm
	Fn1312(m, a+3632, a+2096, a+2080, a+2064, 0)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	x = 4673909580466487296
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = x
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = y
	z = 4601495173785380110
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = z
	A = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = A
	dn = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = do
	Fn1312(m, a+3632, a+2048, a+2032, a+2016, 0)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	B = 4673913978512998400
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = B
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = C
	D = 4609176140021203710
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = D
	E = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = E
	dp = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = dq
	Fn1312(m, a+3632, a+2000, a+1984, a+1968, 0)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	F = 4673918376559509504
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = F
	G = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = G
	H = 4614256656552045848
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = H
	I = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = I
	dr = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = ds
	Fn1312(m, a+3632, a+1952, a+1936, a+1920, 0)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	J = 4673920575582765056
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = J
	K = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = K
	L = 4604544271217802189
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = L
	N = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = N
	dt = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = du
	Fn1312(m, a+3632, a+1904, a+1888, a+1872, 0)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	O = 4673924973629276160
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = O
	P = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = P
	Q = 4609047870845172685
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = Q
	R = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = R
	dv = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = dw
	Fn1312(m, a+3632, a+1856, a+1840, a+1824, 0)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	S = 4673929371675787264
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = S
	T = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = T
	U = 4678263646512480256
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = U
	V = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = V
	dx = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = dy
	Fn1312(m, a+3632, a+1808, a+1792, a+1776, 10)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	W = 4673931570699042816
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = W
	X = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = X
	Y = 4678274641628758016
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = Y
	Z = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = Z
	dz = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = dA
	Fn1312(m, a+3632, a+1760, a+1744, a+1728, 10)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	aa = 4673933769722298368
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = aa
	ab = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = ab
	ac = 4678271343093874688
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = ac
	ad = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = ad
	dB = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = dC
	Fn1312(m, a+3632, a+1712, a+1696, a+1680, 10)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	ae = 4673935968745553920
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = ae
	af = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = af
	ag = 4678272442605502464
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = ag
	ah = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = ah
	dD = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = dE
	Fn1312(m, a+3632, a+1664, a+1648, a+1632, 10)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	ai = 4673940366792065024
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = ai
	aj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = aj
	ak = 4678264746024108032
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = ak
	al = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = al
	dF = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = dG
	Fn1312(m, a+3632, a+1616, a+1600, a+1584, 10)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	am = 4673944764838576128
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = am
	an = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = an
	ao = 4678273542117130240
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = ao
	ap = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = ap
	dH = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = dI
	Fn1312(m, a+3632, a+1568, a+1552, a+1536, 10)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aq = 4673949162885087232
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = aq
	ar = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = ar
	as = 4678284537233408000
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = as
	at = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = at
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = dK
	Fn1312(m, a+3632, a+1520, a+1504, a+1488, 10)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	au = 4673951361908342784
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = au
	av = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = av
	aw = 4678258148954341376
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = aw
	ax = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = ax
	dL = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = dM
	Fn1312(m, a+3632, a+1472, a+1456, a+1440, 10)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	ay = 4673953560931598336
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = ay
	az = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = az
	aA = 4678282338210152448
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = aA
	aB = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aB
	dN = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = dO
	Fn1312(m, a+3632, a+1424, a+1408, a+1392, 10)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aC = 4673955759954853888
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = aC
	aD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = aD
	aE = 4678261447489224704
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = aE
	aF = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = aF
	dP = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = dQ
	Fn1312(m, a+3632, a+1376, a+1360, a+1344, 10)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	aG = 4673957958978109440
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = aG
	aH = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = aH
	aI = 4678286736256663552
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = aI
	aJ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = aJ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = dS
	Fn1312(m, a+3632, a+1328, a+1312, a+1296, 10)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aK = 4673960158001364992
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = aK
	aL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = aL
	aM = 4678283437721780224
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = aM
	aN = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = aN
	dT = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = dU
	Fn1312(m, a+3632, a+1280, a+1264, a+1248, 10)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	aO = 4673962357024620544
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = aO
	aP = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = aP
	aQ = 4678262547000852480
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = aQ
	aR = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = aR
	dV = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = dW
	Fn1312(m, a+3632, a+1232, a+1216, a+1200, 10)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	aS = 4673964556047876096
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = aS
	aT = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = aT
	aU = 4678287835768291328
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = aU
	aV = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = aV
	dX = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = dY
	Fn1312(m, a+3632, a+1184, a+1168, a+1152, 10)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	aW = 4673966755071131648
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = aW
	aX = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = aX
	aY = 4678253750907830272
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = aY
	aZ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = aZ
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = d0
	Fn1312(m, a+3632, a+1136, a+1120, a+1104, 10)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	a0 = 4673971153117642752
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = a0
	a1 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = a1
	a2 = 4678251551884574720
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = a2
	a3 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = a3
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = d2
	Fn1312(m, a+3632, a+1088, a+1072, a+1056, 10)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	a4 = 4673975551164153856
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = a4
	a5 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = a5
	a6 = 4678257049442713600
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = a6
	a7 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = a7
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = d4
	Fn1312(m, a+3632, a+1040, a+1024, a+1008, 10)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	a8 = 4673979949210664960
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = a8
	a9 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = a9
	ba = 4678252651396202496
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = ba
	bb = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bb
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = d6
	Fn1312(m, a+3632, a+992, a+976, a+960, 10)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	bc = 4673982148233920512
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = bc
	bd = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = bd
	be = 4678250452372946944
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = be
	bf = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bf
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = d8
	Fn1312(m, a+3632, a+944, a+928, a+912, 10)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bg = 4673984347257176064
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = bg
	bh = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = bh
	bi = 4678254850419458048
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = bi
	bj = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bj
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ea
	Fn1312(m, a+3632, a+896, a+880, a+864, 10)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bk = 4673986546280431616
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = bk
	bl = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = bl
	bm = 4678255949931085824
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = bm
	bn = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bn
	eb = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ec
	Fn1312(m, a+3632, a+848, a+832, a+816, 10)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bo = 4673990944326942720
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = bo
	bp = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = bp
	bq = 4678277940163641344
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = bq
	br = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = br
	ed = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ee
	Fn1312(m, a+3632, a+800, a+784, a+768, 10)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	bs = 4673993143350198272
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = bs
	bt = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = bt
	bu = 4678249352861319168
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = bu
	bv = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bv
	ef = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = eg
	Fn1312(m, a+3632, a+752, a+736, a+720, 10)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bw = 4673995342373453824
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = bw
	bx = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = bx
	by = 4678266945047363584
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = by
	bz = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bz
	eh = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ei
	Fn1312(m, a+3632, a+704, a+688, a+672, 10)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	bA = 4673999740419964928
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = bA
	bB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = bB
	bC = 4678259248465969152
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = bC
	bD = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bD
	ej = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = ek
	Fn1312(m, a+3632, a+656, a+640, a+624, 10)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bE = 4674001939443220480
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = bE
	bF = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = bF
	bG = 4678280139186896896
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = bG
	bH = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bH
	el = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = em
	Fn1312(m, a+3632, a+608, a+592, a+576, 10)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	bI = 4674006337489731584
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = bI
	bJ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = bJ
	bK = 4678288935279919104
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = bK
	bL = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bL
	en = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = eo
	Fn1312(m, a+3632, a+560, a+544, a+528, 10)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bM = 4674010735536242688
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = bM
	bN = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = bN
	bO = 4678281238698524672
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = bO
	bP = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bP
	ep = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = eq
	Fn1312(m, a+3632, a+512, a+496, a+480, 10)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	bQ = 4674012934559498240
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = bQ
	bR = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = bR
	bS = 4678260347977596928
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = bS
	bT = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bT
	er = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = es
	Fn1312(m, a+3632, a+464, a+448, a+432, 10)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bU = 4674017332606009344
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = bU
	bV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = bV
	bW = 4678268044558991360
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = bW
	bX = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bX
	et = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = eu
	Fn1312(m, a+3632, a+416, a+400, a+384, 10)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bY = 4674021730652520448
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = bY
	bZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = bZ
	b0 = 4678265845535735808
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = b0
	b1 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = b1
	ev = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ew
	Fn1312(m, a+3632, a+368, a+352, a+336, 10)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	b2 = 4674026128699031552
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = b2
	b3 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = b3
	b4 = 4678270243582246912
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = b4
	b5 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = b5
	ex = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ey
	Fn1312(m, a+3632, a+320, a+304, a+288, 10)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	b6 = 4674028327722287104
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = b6
	b7 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = b7
	b8 = 4678279039675269120
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = b8
	b9 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = b9
	ez = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = eA
	Fn1312(m, a+3632, a+272, a+256, a+240, 10)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	ca = 4674032725768798208
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = ca
	cb = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = cb
	cc = 4678269144070619136
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = cc
	cd = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = cd
	eB = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = eC
	Fn1312(m, a+3632, a+224, a+208, a+192, 10)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	ce = 4674052516978098176
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = ce
	cf = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = cf
	cg = 4678285636745035776
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = cg
	ch = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ch
	eD = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = eE
	Fn1312(m, a+3632, a+176, a+160, a+144, 10)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	ci = 4674056915024609280
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = ci
	cj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = cj
	ck = 4678275741140385792
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = ck
	cl = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cl
	eF = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = eG
	Fn1312(m, a+3632, a+128, a+112, a+96, 10)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	cm = 4674059114047864832
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = cm
	cn = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = cn
	co = 4678276840652013568
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = co
	cp = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = co
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cp
	eH = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = eI
	Fn1312(m, a+3632, a+80, a+64, a+48, 10)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	cq = 4674061313071120384
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = cq
	cr = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = cr
	*(*int64)(unsafe.Add(b, uint32(a))) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cr
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = eK
	eL = *(*int64)(unsafe.Add(b, _consts[81]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = eL
	eM = *(*int64)(unsafe.Add(b, _consts[82]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = eM
	Fn1312(m, a+3632, a+32, a+16, a, 2)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(b, _consts[79]))
	i = dh
b:
	m.G0 = a + 3696
	return i
a:
	return 0
c:
	h = f
	goto d
}
func Fn1665(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	if l0 != 0 {
		a = *(*int32)(unsafe.Add(b, uint32(l0)))
		return base.B2i32(a == 0)
	}
	return 1
}
