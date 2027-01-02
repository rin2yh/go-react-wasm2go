package p141

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p140"
	"unsafe"
)

func Fn1753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bi, b, bj, bk, d, A, f, n, bl, B, bm, bn, bo, bp, i, bq int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, c, C, D, bD int32
	var E, F, bE, G, H, bF, I, J, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, K, g int32
	var ci, cj, ck, cl, cm, o, cn, co, L, cp, cq, cr, cs, ct, cu, p int32
	var cv, cw, N, cx, cy, cz, cA, j, cB, cC, cD, cE, cF, cG, O, h int32
	var cH, P, cI, cJ, cK, Q, cL, cM, R, l, cN, S, cO, cP, cQ, cR int32
	var cS int32
	var e, cT, cU, T, cV, cW, cX, U, V, cY, cZ, c0, c1, c2, c3, c4 int64
	var c5, W, c6, c7, c8, c9, da, X, db, dc, dd, de, df, Y, dg, dh int64
	var di, dj, dk, Z, dl, dm, dn, do, dp, aa, dq, dr, ds, dt, du, ab int64
	var q, dv, ac, r, dw, ad, ae, s, dx, af, t, dy, ag, x, dz, dA int64
	var dB, y, dC, dD, dE, z, dF, dG, dH, ah, dI, dJ, ai, dK, dL, aj int64
	var dM, dN, ak, dO, dP, al, dQ, dR, am, dS, dT, an, dU, dV, ao, dW int64
	var dX, ap, dY, dZ, aq, d0, d1, ar, d2, d3, as, d4, d5, at, d6, d7 int64
	var au, d8, d9, av, ea, eb, aw, ec, ed, ax, ee, ef, ay, eg, eh, az int64
	var ei, ej, aA, ek, el, aB, em, en, aC, eo, ep, aD, eq, er, aE, es int64
	var et, aF, eu, ev, aG, ew, ex, aH, ey, ez, aI, eA, eB, aJ, eC, eD int64
	var aK, eE, eF, aL, eG, eH, aM, eI, eJ, aN, eK, eL, aO, eM, eN, aP int64
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, aQ, aR, eY, eZ, aS, e0 int64
	var e1, e2, u, e3, e4, e5, e6, aT, aU, aV, k, aW, aX, e7, e8, aY int64
	var aZ, e9, fa, a0, fb, fc, fd, v, fe, ff, fg, fh, a1, fi, fj, a2 int64
	var a3, a4, fk, fl, a5, fm, fn, fo, w, fp, fq, fr, fs, a6, a7, ft int64
	var fu, a8, fv, fw, fx, a9, ba int64
	var fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN float64
	var fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3 float64
	var f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, bb, gh, gi float64
	var gj, bc, gk, gl, bd, be, gm, gn, bf, bg, bh float64
	bi = m.G0
	b = bi - 3936
	m.G0 = b
	if 33030144 <= uint32(b+1888) {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(bj-(b+1888)) < 131073 {
		goto b
	}
	Fn8678(m, b+1888)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = e
	d = Fn10114(m, l1, 44)
	a = m.M
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = cU
	A = 2
	Fn9120(m, b+1856, A)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	fy = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	n = f + base.I32_trunc_sat_f64_u(fy)
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 4607182418800017408
	bl = 1
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(bl)
	B = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[1])))
	if B != 0 {
		goto d
	}
	bm = Fn10115(m, 458216)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(bm)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = T
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cX
	Fn9394(m, b+1632, b+1376, 2271840, b+1360)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
e:
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = U
	V = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = V
	cY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = U
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c1
	Fn9304(m, b+1632, b+1344, b+1328, b+1312)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = 0
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	bq = Fn10113(m, i+3560, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(bq)
	br = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if br == bp {
		goto f
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c5
	Fn9166(m, b+1872, b+1296, 456824, b+1280, 4124040, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = Fn10113(m, i+3556, d)
	a = m.M
	W = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(bt)
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = W
	Fn9166(m, b+1632, b+1264, 217112, b+1248, 4125624, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = da
	bv = Fn10113(m, i+3602, d)
	a = m.M
	X = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(bv)
	db = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = X
	Fn9166(m, b+1632, b+1232, 458400, b+1216, 4129152, 1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = df
	bx = Fn10113(m, i+3597, d)
	a = m.M
	Y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(bx)
	dg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = Y
	Fn9166(m, b+1632, b+1200, 430440, b+1184, 4131456, 1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dk
	bz = Fn10113(m, i+3555, d)
	a = m.M
	Z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(bz)
	dl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = Z
	Fn9166(m, b+1632, b+1168, 217176, b+1152, 4132248, 1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dp
	bB = Fn10113(m, i+3558, d)
	a = m.M
	aa = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(bB)
	dq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aa
	Fn9166(m, b+1632, b+1136, 460976, b+1120, 4132608, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 37
	c = f + d
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(C)
	D = f + C
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(D)+576)))
	fz = *(*float64)(unsafe.Add(a, uint32(D)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = fz
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ab
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = q
	Fn9881(m, b+1744, b+1104, b+1088)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 37
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(E)
	F = f + E
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(F)+1712)))
	fA = *(*float64)(unsafe.Add(a, uint32(F)+1704))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ac
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = r
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dw
	Fn9881(m, b+1632, b+1072, b+1056)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	fB = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(c)+672)) = uint8(ad)
	*(*float64)(unsafe.Add(a, uint32(c)+664)) = fB
	if uint32(base.I32_wrap_i64(ad)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 37
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(G)
	H = f + G
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(H)+1808)))
	fC = *(*float64)(unsafe.Add(a, uint32(H)+1800))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = fC
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = s
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dx
	Fn9881(m, b+1728, b+1040, b+1024)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 37
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(I)
	J = f + I
	af = int64(*(*uint8)(unsafe.Add(a, uint32(J)+1776)))
	fD = *(*float64)(unsafe.Add(a, uint32(J)+1768))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = af
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = t
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dy
	Fn9881(m, b+1632, b+1008, b+992)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	fE = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(ag)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = fE
	if uint32(base.I32_wrap_i64(ag)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	x = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = x
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dz
	if x == 0 {
		goto c
	}
	if x != 7 {
		goto i
	}
	fF = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	if base.I32_trunc_sat_f64_u(fF) == 0 {
		goto c
	}
i:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dB
	Fn10157(m, b+1632, b+976, 178760, 4132680)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = y
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dC
	fG = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	*(*uint8)(unsafe.Add(a, uint32(c)+192)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(c)+184)) = fG
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto j
	}
	Fn10056(m, d)
	a = m.M
j:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dE
	Fn10157(m, b+1632, b+960, 178848, 4132752)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = z
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = dF
	fH = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	*(*uint8)(unsafe.Add(a, uint32(c)+368)) = uint8(z)
	*(*float64)(unsafe.Add(a, uint32(c)+360)) = fH
	if uint32(base.I32_wrap_i64(z)) < 3 {
		goto k
	}
	Fn10056(m, d)
	a = m.M
k:
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dH
	Fn10157(m, b+1696, b+944, 179096, 4132824)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	fI = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*uint8)(unsafe.Add(a, uint32(c)+288)) = uint8(ah)
	*(*float64)(unsafe.Add(a, uint32(c)+280)) = fI
	if uint32(base.I32_wrap_i64(ah)) < 3 {
		goto l
	}
	Fn10056(m, d)
	a = m.M
l:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dJ
	Fn10157(m, b+1680, b+928, 179232, 4132896)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	fJ = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(ai)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = fJ
	if uint32(base.I32_wrap_i64(ai)) < 3 {
		goto m
	}
	Fn10056(m, d)
	a = m.M
m:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dL
	Fn10157(m, b+1632, b+912, 179528, 4132968)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	fK = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(aj)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = fK
	if uint32(base.I32_wrap_i64(aj)) < 3 {
		goto n
	}
	Fn10056(m, d)
	a = m.M
n:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dN
	Fn10157(m, b+1632, b+896, 180392, 4133040)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	fL = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(ak)
	*(*float64)(unsafe.Add(a, uint32(c)+264)) = fL
	if uint32(base.I32_wrap_i64(ak)) < 3 {
		goto o
	}
	Fn10056(m, d)
	a = m.M
o:
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dP
	Fn10157(m, b+1632, b+880, 182800, 4133112)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	fM = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	al = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(al)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = fM
	if uint32(base.I32_wrap_i64(al)) < 3 {
		goto p
	}
	Fn10056(m, d)
	a = m.M
p:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dR
	Fn10157(m, b+1632, b+864, 183224, 4133184)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	fN = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	am = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(c)+224)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(c)+216)) = fN
	if uint32(base.I32_wrap_i64(am)) < 3 {
		goto q
	}
	Fn10056(m, d)
	a = m.M
q:
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dT
	Fn10157(m, b+1664, b+848, 183536, 4133256)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	fO = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	an = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(an)
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = fO
	if uint32(base.I32_wrap_i64(an)) < 3 {
		goto r
	}
	Fn10056(m, d)
	a = m.M
r:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dV
	Fn10157(m, b+1632, b+832, 104176, 4133328)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	fP = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ao)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = fP
	if uint32(base.I32_wrap_i64(ao)) < 3 {
		goto s
	}
	Fn10056(m, d)
	a = m.M
s:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dX
	Fn10157(m, b+1632, b+816, 185096, 4133400)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	fQ = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(c)+336)) = uint8(ap)
	*(*float64)(unsafe.Add(a, uint32(c)+328)) = fQ
	if uint32(base.I32_wrap_i64(ap)) < 3 {
		goto t
	}
	Fn10056(m, d)
	a = m.M
t:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dZ
	Fn10157(m, b+1632, b+800, 185784, 4133472)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	fR = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(c)+384)) = uint8(aq)
	*(*float64)(unsafe.Add(a, uint32(c)+376)) = fR
	if uint32(base.I32_wrap_i64(aq)) < 3 {
		goto u
	}
	Fn10056(m, d)
	a = m.M
u:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d1
	Fn10157(m, b+1632, b+784, 126712, 4133544)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	fS = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(c)+352)) = uint8(ar)
	*(*float64)(unsafe.Add(a, uint32(c)+344)) = fS
	if uint32(base.I32_wrap_i64(ar)) < 3 {
		goto v
	}
	Fn10056(m, d)
	a = m.M
v:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d3
	Fn10157(m, b+1632, b+768, 185856, 4133616)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	fT = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	as = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(c)+176)) = uint8(as)
	*(*float64)(unsafe.Add(a, uint32(c)+168)) = fT
	if uint32(base.I32_wrap_i64(as)) < 3 {
		goto w
	}
	Fn10056(m, d)
	a = m.M
w:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d5
	Fn10157(m, b+1632, b+752, 185936, 4133688)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	fU = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	at = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(c)+320)) = uint8(at)
	*(*float64)(unsafe.Add(a, uint32(c)+312)) = fU
	if uint32(base.I32_wrap_i64(at)) < 3 {
		goto x
	}
	Fn10056(m, d)
	a = m.M
x:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d7
	Fn10157(m, b+1632, b+736, 186552, 4133760)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	fV = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	au = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(c)+400)) = uint8(au)
	*(*float64)(unsafe.Add(a, uint32(c)+392)) = fV
	if uint32(base.I32_wrap_i64(au)) < 3 {
		goto y
	}
	Fn10056(m, d)
	a = m.M
y:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d9
	Fn10157(m, b+1632, b+720, 186576, 4133832)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	fW = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	av = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(av)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = fW
	if uint32(base.I32_wrap_i64(av)) < 3 {
		goto z
	}
	Fn10056(m, d)
	a = m.M
z:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eb
	Fn10157(m, b+1632, b+704, 188328, 4133904)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	fX = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(c)+448)) = uint8(aw)
	*(*float64)(unsafe.Add(a, uint32(c)+440)) = fX
	if uint32(base.I32_wrap_i64(aw)) < 3 {
		goto A
	}
	Fn10056(m, d)
	a = m.M
A:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ed
	Fn10157(m, b+1632, b+688, 188392, 4133976)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	fY = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(ax)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = fY
	if uint32(base.I32_wrap_i64(ax)) < 3 {
		goto B
	}
	Fn10056(m, d)
	a = m.M
B:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ef
	Fn10157(m, b+1632, b+672, 188448, 4134048)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	fZ = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(ay)
	*(*float64)(unsafe.Add(a, uint32(c)+408)) = fZ
	if uint32(base.I32_wrap_i64(ay)) < 3 {
		goto C
	}
	Fn10056(m, d)
	a = m.M
C:
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eh
	Fn10157(m, b+1632, b+656, 188504, 4134120)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	f0 = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	az = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(c)+480)) = uint8(az)
	*(*float64)(unsafe.Add(a, uint32(c)+472)) = f0
	if uint32(base.I32_wrap_i64(az)) < 3 {
		goto D
	}
	Fn10056(m, d)
	a = m.M
D:
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ej
	Fn10157(m, b+1632, b+640, 188632, 4134192)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	f1 = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(aA)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = f1
	if uint32(base.I32_wrap_i64(aA)) < 3 {
		goto E
	}
	Fn10056(m, d)
	a = m.M
E:
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = el
	Fn10157(m, b+1632, b+624, 111712, 4134264)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	f2 = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(c)+464)) = uint8(aB)
	*(*float64)(unsafe.Add(a, uint32(c)+456)) = f2
	if uint32(base.I32_wrap_i64(aB)) < 3 {
		goto F
	}
	Fn10056(m, d)
	a = m.M
F:
	em = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = en
	Fn10157(m, b+1632, b+608, 189192, 4134336)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	f3 = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(aC)
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = f3
	if uint32(base.I32_wrap_i64(aC)) < 3 {
		goto G
	}
	Fn10056(m, d)
	a = m.M
G:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ep
	Fn10157(m, b+1632, b+592, 217200, 4134408)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	f4 = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(c)+208)) = uint8(aD)
	*(*float64)(unsafe.Add(a, uint32(c)+200)) = f4
	if uint32(base.I32_wrap_i64(aD)) < 3 {
		goto H
	}
	Fn10056(m, d)
	a = m.M
H:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = er
	Fn10157(m, b+1632, b+576, 195712, 4134480)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	f5 = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(c)+304)) = uint8(aE)
	*(*float64)(unsafe.Add(a, uint32(c)+296)) = f5
	if uint32(base.I32_wrap_i64(aE)) < 3 {
		goto I
	}
	Fn10056(m, d)
	a = m.M
I:
	es = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = et
	Fn10157(m, b+1632, b+560, 217128, 4134552)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	f6 = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(c)+608)) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(c)+600)) = f6
	if uint32(base.I32_wrap_i64(aF)) < 3 {
		goto J
	}
	Fn10056(m, d)
	a = m.M
J:
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ev
	Fn10157(m, b+1632, b+544, 103912, 4134624)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	f7 = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(c)+656)) = uint8(aG)
	*(*float64)(unsafe.Add(a, uint32(c)+648)) = f7
	if uint32(base.I32_wrap_i64(aG)) < 3 {
		goto K
	}
	Fn10056(m, d)
	a = m.M
K:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ex
	Fn10157(m, b+1632, b+528, 97936, 4134696)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	f8 = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(c)+688)) = uint8(aH)
	*(*float64)(unsafe.Add(a, uint32(c)+680)) = f8
	if uint32(base.I32_wrap_i64(aH)) < 3 {
		goto L
	}
	Fn10056(m, d)
	a = m.M
L:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ez
	Fn10157(m, b+1632, b+512, 106976, 4134768)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	f9 = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(c)+704)) = uint8(aI)
	*(*float64)(unsafe.Add(a, uint32(c)+696)) = f9
	if uint32(base.I32_wrap_i64(aI)) < 3 {
		goto M
	}
	Fn10056(m, d)
	a = m.M
M:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eB
	Fn10157(m, b+1632, b+496, 217512, 4134840)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	ga = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(c)+592)) = uint8(aJ)
	*(*float64)(unsafe.Add(a, uint32(c)+584)) = ga
	if uint32(base.I32_wrap_i64(aJ)) < 3 {
		goto N
	}
	Fn10056(m, d)
	a = m.M
N:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eD
	Fn10157(m, b+1632, b+480, 216848, 4134912)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	gb = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(c)+512)) = uint8(aK)
	*(*float64)(unsafe.Add(a, uint32(c)+504)) = gb
	if uint32(base.I32_wrap_i64(aK)) < 3 {
		goto O
	}
	Fn10056(m, d)
	a = m.M
O:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eF
	Fn10157(m, b+1632, b+464, 195976, 4134984)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	gc = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(c)+528)) = uint8(aL)
	*(*float64)(unsafe.Add(a, uint32(c)+520)) = gc
	if uint32(base.I32_wrap_i64(aL)) < 3 {
		goto P
	}
	Fn10056(m, d)
	a = m.M
P:
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eH
	Fn10157(m, b+1632, b+448, 196040, 4135056)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	gd = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(c)+544)) = uint8(aM)
	*(*float64)(unsafe.Add(a, uint32(c)+536)) = gd
	if uint32(base.I32_wrap_i64(aM)) < 3 {
		goto Q
	}
	Fn10056(m, d)
	a = m.M
Q:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eJ
	Fn10157(m, b+1632, b+432, 182584, 4135128)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	ge = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(c)+560)) = uint8(aN)
	*(*float64)(unsafe.Add(a, uint32(c)+552)) = ge
	if uint32(base.I32_wrap_i64(aN)) < 3 {
		goto R
	}
	Fn10056(m, d)
	a = m.M
R:
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eL
	Fn10157(m, b+1632, b+416, 182736, 4135200)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	gf = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(c)+576)) = uint8(aO)
	*(*float64)(unsafe.Add(a, uint32(c)+568)) = gf
	if uint32(base.I32_wrap_i64(aO)) < 3 {
		goto S
	}
	Fn10056(m, d)
	a = m.M
S:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eN
	Fn10157(m, b+1632, b+400, 129480, 4135272)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	gg = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(c)+624)) = uint8(aP)
	*(*float64)(unsafe.Add(a, uint32(c)+616)) = gg
	if uint32(base.I32_wrap_i64(aP)) < 3 {
		goto T
	}
	Fn10056(m, d)
	a = m.M
T:
	eO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = eP
	K = 0
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	ci = Fn10113(m, g+3557, K)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(ci)
	cj = *(*int32)(unsafe.Add(a, uint32(b)+1880))
	if cj == K {
		goto U
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eT
	Fn9166(m, b+1632, b+384, 461064, b+368, 4135488, 1)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eX
	Fn10157(m, b+1632, b+352, 429184, 4135560)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aQ
	cm = Fn10113(m, g+3562, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 6
	bb = base.F64_convert_i32_u(cm)
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = bb
	Fn9120(m, b+1632, 2)
	a = m.M
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eZ
	gh = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	o = f + base.I32_trunc_sat_f64_u(gh)
	cn = 6
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(cn)
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = bb
	co = 1
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(co)
	L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[4])))
	if L != 0 {
		goto V
	}
	cp = Fn10115(m, 461096)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(cp)
	aS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aS
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e2
	Fn9394(m, b+1632, b+336, 2272920, b+320)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
W:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = u
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = u
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e6
	Fn9870(m, b+1632, b+304, b+288, b+272)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	gi = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(c)+256)) = uint8(aT)
	*(*float64)(unsafe.Add(a, uint32(c)+248)) = gi
	if uint32(base.I32_wrap_i64(aT)) < 3 {
		goto X
	}
	Fn10056(m, d)
	a = m.M
X:
	aU = 4680779878872645632
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aU
	aV = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aV
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = k
	aW = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	Fn8872(m, b+1632, b+256, b+240, b+224)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	gj = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(c)+240)) = uint8(aX)
	*(*float64)(unsafe.Add(a, uint32(c)+232)) = gj
	if uint32(base.I32_wrap_i64(aX)) < 3 {
		goto Y
	}
	Fn10056(m, d)
	a = m.M
Y:
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e8
	Fn10157(m, b+1632, b+208, 429184, 4135848)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aY
	cu = Fn10113(m, g+3581, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 6
	bc = base.F64_convert_i32_u(cu)
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = bc
	Fn9120(m, b+1632, 2)
	a = m.M
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fa
	gk = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	p = f + base.I32_trunc_sat_f64_u(gk)
	cv = 6
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(cv)
	*(*float64)(unsafe.Add(a, uint32(p)+24)) = bc
	cw = 1
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(cw)
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[5])))
	if N != 0 {
		goto Z
	}
	cx = Fn10115(m, 461120)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(cx)
	a0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a0
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fd
	Fn9394(m, b+1632, b+192, 2272992, b+176)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
aa:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = v
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fh
	Fn9870(m, b+1632, b+160, b+144, b+128)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	gl = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(a1)
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = gl
	if uint32(base.I32_wrap_i64(a1)) < 3 {
		goto ab
	}
	Fn10056(m, d)
	a = m.M
ab:
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fj
	Fn10157(m, b+1632, b+112, 429184, 4136424)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = a2
	j = 0
	cB = Fn10113(m, g+3589, j)
	a = m.M
	a4 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = a4
	bd = base.F64_convert_i32_u(cB)
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = bd
	cC = Fn10113(m, g+3590, j)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = a4
	be = base.F64_convert_i32_u(cC)
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = be
	cD = Fn10113(m, g+3591, j)
	a = m.M
	cE = Fn10113(m, g+3592, j)
	a = m.M
	cF = Fn10113(m, g+3593, j)
	a = m.M
	cG = Fn10113(m, g+3594, j)
	a = m.M
	O = 6
	Fn9120(m, b+1632, O)
	a = m.M
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fl
	gm = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	h = f + base.I32_trunc_sat_f64_u(gm)
	cH = 1542
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(cH)
	*(*int32)(unsafe.Add(a, uint32(h)+18)) = 101058054
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = be
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = bd
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = base.F64_convert_i32_u(cD)
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = base.F64_convert_i32_u(cE)
	*(*float64)(unsafe.Add(a, uint32(h)+56)) = base.F64_convert_i32_u(cF)
	*(*float64)(unsafe.Add(a, uint32(h)+64)) = base.F64_convert_i32_u(cG)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(O)
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[6])))
	if P != 0 {
		goto ac
	}
	cI = Fn10115(m, 461264)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(cI)
	a5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a5
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fo
	Fn9394(m, b+1632, b+96, 2273424, b+80)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
ad:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = w
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fs
	Fn9870(m, b+1632, b+64, b+48, b+32)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	gn = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(c)+496)) = uint8(a6)
	*(*float64)(unsafe.Add(a, uint32(c)+488)) = gn
	if uint32(base.I32_wrap_i64(a6)) < 3 {
		goto ae
	}
	Fn10056(m, d)
	a = m.M
ae:
	Q = 0
	cL = Fn10113(m, g+3599, Q)
	a = m.M
	a7 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = a7
	bf = base.F64_convert_i32_u(cL)
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = bf
	cM = Fn10113(m, g+3600, Q)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = a7
	bg = base.F64_convert_i32_u(cM)
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = bg
	R = 2
	Fn9120(m, b+1632, R)
	a = m.M
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fu
	bh = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	l = f + base.I32_trunc_sat_f64_u(bh)
	cN = 1542
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(cN)
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = bg
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = bf
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(R)
	S = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[7])))
	if S != 0 {
		goto af
	}
	cO = Fn10115(m, 461376)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(cO)
	a8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a8
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b))) = fx
	Fn9394(m, b+1632, b+16, 2273496, b)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
ag:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*uint8)(unsafe.Add(a, uint32(c)+640)) = uint8(a9)
	*(*float64)(unsafe.Add(a, uint32(c)+632)) = bh
	if uint32(base.I32_wrap_i64(a9)) < 3 {
		goto ah
	}
	Fn10056(m, d)
	a = m.M
ah:
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
	*(*int64)(unsafe.Add(a, uint32(l0))) = ba
	m.G0 = b + 3936
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(B)
	goto e
U:
	Fn10017(m, 42, 96824)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10017(m, 42, 96968)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(L)
	goto W
Z:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(N)
	goto aa
ac:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(P)
	goto ad
af:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(S)
	goto ag
}
func Fn1836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bU, b, bV, bW, bX, bY, ah, c, n, bZ, o, J, b0, ai, aj, ak int32
	var b1, b2, b3, b4, al, p, b5, q, K, b6, am, an, ao, b7, ap, r int32
	var b8, s, L, b9, aq, ar, as, ca, cb, cc, cd, ce, cf, at, t, cg int32
	var u, N, ch, au, av, aw, ci, cj, ck, cl, ax, v, cm, w, O, cn int32
	var ay, az, aA, co, aB, x, cp, y, P, cq, aC, aD, aE, cr, cs, ct int32
	var cu, cv, cw, aF, cx, cy, cz, cA, cB, cC, cD, aG, Q, aH, f, cE int32
	var cF, aI, cG, cH, aJ, g, aK, cI, cJ, cK, cL, cM, aL, R, e, aM int32
	var cN, cO, aN, cP, S, cQ, cR, cS, aO, aP, cT, cU, l, h, cV, cW int32
	var cX, cY, cZ, c0, c1, aQ, z, c2, A, T, c3, aR, aS, aT, c4, c5 int32
	var aU, B, c6, C, U, c7, aV, aW, aX, c8, c9, da, aY, D, db, E int32
	var V, dc, aZ, a0, a1, dd, de, df, a2, F, dg, G, W, dh, a3, a4 int32
	var a5, di, dj, dk, dl, dm, a6, H, dn, I, X, do, a7, a8, a9, dp int32
	var dq, dr int32
	var d, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG int64
	var dH, ba, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int64
	var dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb int64
	var ec, ed, bb, bc, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep int64
	var bd, eq, er, es, et, eu, ev, ew, ex, be, bf, ey, ez, eA, eB, eC int64
	var eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS int64
	var eT, bg, bh, bi, eU, eV, eW, eX, eY, eZ, e0, bj, e1, e2, e3, e4 int64
	var e5, bk, bl, e6, e7, e8, e9, fa, bm, bn, fb, fc, fd, fe, ff, fg int64
	var fh, fi, fj, fk, fl, fm, fn, Y, bo, bp, bq, fo, fp, br, bs, i int64
	var fq, fr, j, bt, bu, fs, ft, bv, bw, fu, bx, fv, fw, fx, Z, aa int64
	var fy, fz, fA, fB, fC, fD, fE, fF, by, fG, fH, fI, fJ, fK, fL, bz int64
	var fM, fN, fO, fP, fQ, fR, fS, fT, fU, ab, ac, fV, fW, fX, fY, fZ int64
	var f0, f1, f2, f3, f4, f5, f6, ad, ae, f7, f8, f9, ga, gb, gc, bA int64
	var gd, ge, gf, gg, gh, gi, gj, gk, af, ag, gl, gm, gn, gp, gq, gr int64
	var gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, bB, k int64
	var bC, bD, bE, bF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, bG, bH int64
	var gQ, gR, gS, gT, bI int64
	var gU, gV, bJ, bK, gW, gX, gY, gZ, g0, g1, bL, bM, g2, g3, g4, g5 float64
	var g6, g7, g8, g9, ha, hb, hc, bN, bO, hd, bP, bQ, bR, he, hf, hg float64
	var hh, hi, hj, bS, bT, hk, hl, hm, hn, ho, hp, hq float64
	bU = m.G0
	b = bU - 3952
	m.G0 = b
	if 33030144 <= uint32(b+1888) {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(bV-(b+1888)) < 131073 {
		goto k
	}
	Fn8678(m, b+1888)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
k:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = d
	ds = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dt
	Fn10157(m, b+1872, b+1472, 139696, 6155736)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dv
	bY = Fn10129(m, b+1456, 845552, 4)
	a = m.M
	if bY != 0 {
		goto b
	}
	ah = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	gU = *(*float64)(unsafe.Add(a, uint32(l2)))
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dw == 7 {
		goto G
	}
	n = ah
H:
	if n == 0 {
		o = ah
		goto I
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bZ
I:
	if o == 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[8])))
	if int32(uint32(J)>>16) != o {
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ai = c + b0
	aj = J & 65535
	ak = aj << 3
	dx = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = dx
	gV = *(*float64)(unsafe.Add(a, uint32(ai+ak+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = gV
J:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dD
	Fn10157(m, b+1856, b+1424, 111736, 6155880)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dH
	Fn9886(m, b+1664, b+1408, b+1392)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if 1 < uint64(ba+-1) {
		goto K
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	bK = float64(0)
	if base.F64_gt(bJ, bK)|base.F64_lt(bJ, bK) == 1 {
		goto m
	}
n:
	ec = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ed
	Fn10157(m, b+3936, b+1216, 139696, 6156168)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bb
	cf = Fn10129(m, b+1200, 608024, 4)
	a = m.M
	if cf == 0 {
		goto e
	}
	at = 0
	g0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ee == 7 {
		goto L
	}
	t = at
M:
	if t == 0 {
		u = at
		goto N
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = cg
N:
	if u == 0 {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[9])))
	if int32(uint32(N)>>16) != u {
		goto o
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	au = c + ch
	av = N & 65535
	aw = av << 3
	ef = int64(*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = ef
	g1 = *(*float64)(unsafe.Add(a, uint32(au+aw+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = g1
O:
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = el
	Fn10157(m, b+1840, b+1168, 111736, 6156312)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ep
	Fn9886(m, b+1648, b+1152, b+1136)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if 1 < uint64(bd+-1) {
		goto P
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	bM = float64(0)
	if base.F64_gt(bL, bM)|base.F64_lt(bL, bM) == 1 {
		goto p
	}
e:
	eS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eT
	Fn10157(m, b+3936, b+960, 139696, 6156600)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bg
	cw = Fn10129(m, b+944, 285544, 3)
	a = m.M
	if cw == 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(l1)
	aF = c + l1
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(aF)+1120)))
	g6 = *(*float64)(unsafe.Add(a, uint32(aF)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bi
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eU
	Fn10157(m, b+1824, b+928, 487464, 6156672)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eY
	Fn10157(m, b+1792, b+912, 623672, 6156744)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+1800))
	if cz != 72 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 1
	g7 = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	cA = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(g7))))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(cA)
R:
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = 0
	bj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = bj
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	if e1 != bj {
		goto S
	}
	g8 = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	aG = base.F64_gt(g8, float64(0))
T:
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(aG)
	Q = Fn10106(m, 0, 2)
	a = m.M
	aH = 3
	Fn9120(m, b+1744, aH)
	a = m.M
	g9 = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	f = c + base.I32_trunc_sat_f64_u(g9)
	cE = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(cE)
	cF = 1799
	*(*uint16)(unsafe.Add(a, uint32(f)+17)) = uint16(cF)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4688354277037441024
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bk
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = bk
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	if aI != 0 {
		goto U
	}
	cG = Fn10115(m, 897888)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(cG)
	bl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bl
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = e8
	Fn9394(m, b+3936, b+848, 2616000, b+832)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
V:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fa
	Fn10112(m, Q, 0, b+816)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+Q))) = 1
	aJ = 4
	Fn9120(m, b+1728, aJ)
	a = m.M
	ha = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	g = c + base.I32_trunc_sat_f64_u(ha)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 122161091
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bm
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4695959667686244352
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = base.F64_convert_i32_u(Q)
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = bm
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aJ)
	aK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	if aK != 0 {
		goto W
	}
	cI = Fn10115(m, 897928)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(cI)
	bn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bn
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fd
	Fn9394(m, b+3936, b+800, 2616072, b+784)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
X:
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fl
	Fn9876(m, b+3936, b+768, b+752, b+736, b+720)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = 0
	fm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fn
	Fn10157(m, b+3936, b+704, 623672, 6156816)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = Y
	bo = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bo
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bo
	bq = Y & 4294967295
	if bq == 72 {
		goto Y
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fp
	Fn9115(m, b+3936, b+688)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = br
	Fn10116(m, b+672)
	a = m.M
Y:
	hb = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	aL = base.I32_trunc_sat_f64_u(hb)
	R = c + aL
	e = 0
c:
	if bq != 72 {
		goto Z
	}
	aM = *(*int32)(unsafe.Add(a, uint32(R)))
	if aM <= e {
		goto d
	}
	if uint32(aM) <= uint32(e) {
		goto f
	}
	cN = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(cN) <= uint32(e) {
		goto f
	}
	cO = *(*int32)(unsafe.Add(a, uint32(R)+4))
	i = *(*int64)(unsafe.Add(a, uint32(c+cO+e<<3)))
	if i == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(i) {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = i
g:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bw
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fu
	if base.I32_wrap_i64(bw) != 0 {
		goto ab
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(aL)
	bx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bx
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fv
	Fn9424(m, b+3936, b+624, e)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fx
ab:
	l = b + 1776
	h = e + 1
h:
	Z = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aa
	fy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fy
	Fn9900(m, b+1696, b+608, b+592)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+1720))
	if cW != 7 {
		goto r
	}
	hd = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	if base.I32_trunc_sat_f64_u(hd) != 0 {
		goto r
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fB
	e = h
	goto c
a:
	return
b:
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bI
	*(*int64)(unsafe.Add(a, uint32(l0))) = bI
	m.G0 = b + 3952
	return
G:
	n = base.I32_trunc_sat_f64_u(gU)
	goto H
l:
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dz
	Fn9162(m, b+3936, b+1440, 897736, 6155808)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto J
m:
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dL
	al = 0
	gW = *(*float64)(unsafe.Add(a, uint32(l2)))
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dM == 7 {
		goto ac
	}
	p = al
ad:
	if p == 0 {
		q = al
		goto ae
	}
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = b5
ae:
	if q == 0 {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[12])))
	if int32(uint32(K)>>16) != q {
		goto s
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	am = c + b6
	an = K & 65535
	ao = an << 3
	dN = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = dN
	gX = *(*float64)(unsafe.Add(a, uint32(am+ao+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = gX
af:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dR
	ap = 0
	gY = *(*float64)(unsafe.Add(a, uint32(l2)))
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dS == 7 {
		goto ag
	}
	r = ap
ah:
	if r == 0 {
		s = ap
		goto ai
	}
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = b8
ai:
	if s == 0 {
		goto t
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[13])))
	if int32(uint32(L)>>16) != s {
		goto t
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aq = c + b9
	ar = L & 65535
	as = ar << 3
	dT = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = dT
	gZ = *(*float64)(unsafe.Add(a, uint32(aq+as+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = gZ
aj:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dZ
	Fn10157(m, b+1776, b+1328, 111736, 6156096)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = d3
	Fn9900(m, b+1760, b+1312, b+1296)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d6
	ea = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eb
	Fn9876(m, b+3936, b+1280, b+1264, b+1248, b+1232)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto b
K:
	if ba == 0 {
		goto n
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dJ
	b4 = Fn10003(m, b+1376)
	a = m.M
	if b4 == 0 {
		goto n
	}
	goto m
ac:
	p = base.I32_trunc_sat_f64_u(gW)
	goto ad
s:
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dP
	Fn9162(m, b+3936, b+1360, 638904, 6155952)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto af
ag:
	r = base.I32_trunc_sat_f64_u(gY)
	goto ah
t:
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dV
	Fn9162(m, b+3936, b+1344, 897736, 6156024)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto aj
L:
	t = base.I32_trunc_sat_f64_u(g0)
	goto M
o:
	eg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eh
	Fn9162(m, b+3936, b+1184, 897736, 6156240)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto O
p:
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = et
	ax = 0
	g2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	eu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eu == 7 {
		goto ak
	}
	v = ax
al:
	if v == 0 {
		w = ax
		goto am
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = cm
am:
	if w == 0 {
		goto u
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[14])))
	if int32(uint32(O)>>16) != w {
		goto u
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	ay = c + cn
	az = O & 65535
	aA = az << 3
	ev = int64(*(*uint8)(unsafe.Add(a, uint32(ay+az+aA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = ev
	g3 = *(*float64)(unsafe.Add(a, uint32(ay+aA+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = g3
an:
	be = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = be
	aB = 0
	g4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ey = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ey == 7 {
		goto ao
	}
	x = aB
ap:
	if x == 0 {
		y = aB
		goto aq
	}
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = cp
aq:
	if y == 0 {
		goto v
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[15])))
	if int32(uint32(P)>>16) != y {
		goto v
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aC = c + cq
	aD = P & 65535
	aE = aD << 3
	ez = int64(*(*uint8)(unsafe.Add(a, uint32(aC+aD+aE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = ez
	g5 = *(*float64)(unsafe.Add(a, uint32(aC+aE+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = g5
ar:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eF
	Fn10157(m, b+1776, b+1072, 111736, 6156528)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eJ
	Fn9900(m, b+1760, b+1056, b+1040)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eP
	Fn9876(m, b+3936, b+1024, b+1008, b+992, b+976)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto b
P:
	if bd == 0 {
		goto e
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = er
	cl = Fn10003(m, b+1120)
	a = m.M
	if cl == 0 {
		goto e
	}
	goto p
ak:
	v = base.I32_trunc_sat_f64_u(g2)
	goto al
u:
	ew = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ex
	Fn9162(m, b+3936, b+1104, 638904, 6156384)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto an
ao:
	x = base.I32_trunc_sat_f64_u(g4)
	goto ap
v:
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eB
	Fn9162(m, b+3936, b+1088, 897736, 6156456)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto ar
q:
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = f2
	aU = 0
	hi = *(*float64)(unsafe.Add(a, uint32(l2)))
	f3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f3 == 7 {
		goto as
	}
	B = aU
at:
	if B == 0 {
		C = aU
		goto au
	}
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = c6
au:
	if C == 0 {
		goto w
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[16])))
	if int32(uint32(U)>>16) != C {
		goto w
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	aV = c + c7
	aW = U & 65535
	aX = aW << 3
	f4 = int64(*(*uint8)(unsafe.Add(a, uint32(aV+aW+aX&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = f4
	hj = *(*float64)(unsafe.Add(a, uint32(aV+aX+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = hj
av:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ae
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gc
	Fn9876(m, b+1568, b+384, b+368, b+352, b+336)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	if 1 < uint64(bA+-1) {
		goto aw
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	bT = float64(0)
	if base.F64_gt(bS, bT)|base.F64_lt(bS, bT) == 1 {
		goto x
	}
y:
	a6 = 0
	hp = *(*float64)(unsafe.Add(a, uint32(l2)))
	gI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gI == 7 {
		goto ax
	}
	H = a6
ay:
	if H == 0 {
		I = a6
		goto az
	}
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = dn
az:
	if I == 0 {
		goto z
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[17])))
	if int32(uint32(X)>>16) != I {
		goto z
	}
	do = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	a7 = c + do
	a8 = X & 65535
	a9 = a8 << 3
	gJ = int64(*(*uint8)(unsafe.Add(a, uint32(a7+a8+a9&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = gJ
	hq = *(*float64)(unsafe.Add(a, uint32(a7+a9+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = hq
A:
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gP
	Fn10157(m, b+3936, b+48, 111736, 6157824)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bH
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bG
	gS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gT
	Fn9901(m, b+3936, b+32, b+16, b)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto b
Q:
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = e0
	Fn9872(m, b+1776, b+896)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto R
S:
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = e5
	cC = Fn10149(m, b+880, b+864)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aG = base.B2i32(cC == 1)
	goto T
U:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(aI)
	goto V
W:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(aK)
	goto X
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bz
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = bR
	e = h
	goto c
d:
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	if fM != 0 {
		goto aA
	}
	he = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	if base.I32_trunc_sat_f64_u(he) == 0 {
		goto aB
	}
aA:
	Fn10117(m)
	a = m.M
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fO
	Fn9116(m, b+3936, b+496)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
aB:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+1720))
	if c1 != 7 {
		goto aC
	}
	hf = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	if base.I32_trunc_sat_f64_u(hf) == 0 {
		goto q
	}
aC:
	fP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fQ
	aQ = 0
	hg = *(*float64)(unsafe.Add(a, uint32(l2)))
	fR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fR == 7 {
		goto aD
	}
	z = aQ
aE:
	if z == 0 {
		A = aQ
		goto aF
	}
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = c2
aF:
	if A == 0 {
		goto C
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[18])))
	if int32(uint32(T)>>16) != A {
		goto C
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aR = c + c3
	aS = T & 65535
	aT = aS << 3
	fS = int64(*(*uint8)(unsafe.Add(a, uint32(aR+aS+aT&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = fS
	hh = *(*float64)(unsafe.Add(a, uint32(aR+aT+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = hh
aG:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ac
	fV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f0
	Fn9876(m, b+3936, b+464, b+448, b+432, b+416)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto b
f:
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = bv
	goto g
Z:
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fr
	Fn9207(m, b+1760, b+656)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	hc = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	S = c + base.I32_trunc_sat_f64_u(hc)
	cQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(cQ) < 3 {
		goto i
	}
	cR = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if uint32(cR) <= 2 {
		goto i
	}
	cS = *(*int32)(unsafe.Add(a, uint32(S)+4))
	j = *(*int64)(unsafe.Add(a, uint32(c+cS)+16))
	if j == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(j) {
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = j
j:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	if 1 < uint64(bu+-1) {
		goto aI
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	bO = float64(0)
	if base.F64_gt(bN, bO)|base.F64_lt(bN, bO) != 1 {
		l = b + 1760
		h = e
		goto h
	}
	goto d
aa:
	if i&4398046511104 != 0 {
		aN = b + 3936
		*(*int64)(unsafe.Add(a, uint32(aN)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aN))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto g
i:
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bt
	goto j
aH:
	if j&4398046511104 != 0 {
		aO = b + 1584
		*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aO))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto j
aI:
	aP = b + 1760
	if bu == 0 {
		l = aP
		h = e
		goto h
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ft
	cT = Fn10003(m, b+640)
	a = m.M
	if cT != 0 {
		goto d
	}
	l = aP
	h = e
	goto h
r:
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fF
	Fn1814(m, b+3936, l1, b+576, b+560)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	if 1 < uint64(by+-1) {
		goto aJ
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+3936))
	bQ = float64(0)
	if base.F64_gt(bP, bQ)|base.F64_lt(bP, bQ) == 1 {
		e = h
		goto c
	}
D:
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fL
	Fn1837(m, b+3936, l1, b+528, b+512)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+3936))
	bz = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	if base.I32_wrap_i64(bz) != 7 {
		goto B
	}
	if base.I32_trunc_sat_f64_u(bR) != 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = 0
	goto d
aJ:
	if by == 0 {
		goto D
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fH
	cY = Fn10003(m, b+544)
	a = m.M
	if cY != 0 {
		e = h
		goto c
	}
	goto D
aD:
	z = base.I32_trunc_sat_f64_u(hg)
	goto aE
C:
	fT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fU
	Fn9162(m, b+3936, b+480, 638904, 6157392)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto aG
as:
	B = base.I32_trunc_sat_f64_u(hi)
	goto at
w:
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f6
	Fn9162(m, b+3936, b+400, 897976, 6157464)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto av
x:
	gf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gg
	aY = 0
	hk = *(*float64)(unsafe.Add(a, uint32(l2)))
	gh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gh == 7 {
		goto aK
	}
	D = aY
aL:
	if D == 0 {
		E = aY
		goto aM
	}
	db = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = db
aM:
	if E == 0 {
		goto E
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[19])))
	if int32(uint32(V)>>16) != E {
		goto E
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	aZ = c + dc
	a0 = V & 65535
	a1 = a0 << 3
	gi = int64(*(*uint8)(unsafe.Add(a, uint32(aZ+a0+a1&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = gi
	hl = *(*float64)(unsafe.Add(a, uint32(aZ+a1+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = hl
aN:
	af = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ag
	gl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gr
	Fn9876(m, b+1680, b+288, b+272, b+256, b+240)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+1688))
	if df != 7 {
		goto aO
	}
	hm = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	if base.I32_trunc_sat_f64_u(hm) == 0 {
		goto aP
	}
aO:
	a2 = 0
	hn = *(*float64)(unsafe.Add(a, uint32(l2)))
	gs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gs == 7 {
		goto aQ
	}
	F = a2
aR:
	if F == 0 {
		G = a2
		goto aS
	}
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = dg
aS:
	if G == 0 {
		goto F
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[20])))
	if int32(uint32(W)>>16) != G {
		goto F
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	a3 = c + dh
	a4 = W & 65535
	a5 = a4 << 3
	gt = int64(*(*uint8)(unsafe.Add(a, uint32(a3+a4+a5&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = gt
	ho = *(*float64)(unsafe.Add(a, uint32(a3+a5+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = ho
aT:
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gz
	Fn10157(m, b+1808, b+208, 111736, 6157680)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gF
	Fn9901(m, b+3936, b+192, b+176, b+160)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto b
aw:
	if bA == 0 {
		goto y
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ge
	da = Fn10003(m, b+320)
	a = m.M
	if da == 0 {
		goto y
	}
	goto x
aK:
	D = base.I32_trunc_sat_f64_u(hk)
	goto aL
E:
	gj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gk
	Fn9162(m, b+3936, b+304, 897992, 6157536)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto aN
aP:
	bB = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bB
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = k
	bC = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bC
	bD = 4695961110795255808
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bD
	bE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = k
	bF = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	Fn9118(m, b+1552, b+144, b+128, b+112, b+96)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gH
	Fn10015(m, b+80)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	F = base.I32_trunc_sat_f64_u(hn)
	goto aR
F:
	gu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gv
	Fn9162(m, b+3936, b+224, 897736, 6157608)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto aT
ax:
	H = base.I32_trunc_sat_f64_u(hp)
	goto ay
z:
	gK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gL
	Fn9162(m, b+3936, b+64, 897736, 6157752)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto A
	goto A
}
func Fn3384(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var bC, a, bD, bE, d, q, j, bF, bG, O, bH, r, v, bI, e, P int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, Q, bR, bS, bT, bU, bV, bW, R int32
	var z, S, f, T, bX, bY, U, bZ, A, b0, b1, b2, V, W, b3, b4 int32
	var b5, b6, b7, b8, X, B, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, g, aj, b9, ca, ak, cb, C, cc, cd, ce, al, am, cf, cg, ch int32
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, w, s, cv int32
	var cw, an, ao, ap, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, cO, t, u, cP, cQ, cR int32
	var c, aq, cS, cT, cU, cV, cW, cX, cY, ar, cZ, c0, c1, c2, c3, c4 int64
	var c5, c6, as, at, c7, c8, au, c9, da, db, av, aw, ax, ay, az, aA int64
	var dc, dd, p, aB, de, df, aC, aD, dg, aE, dh, di, aF, aG, k, dj int64
	var dk, l, aH, aI, dl, dm, dn, do, dp, aJ, aK, D, E, aL, aM, dq int64
	var dr, ds, dt, F, aN, aO, aP, du, dv, aQ, aR, n, dw, dx, o, aS int64
	var aT, dy, dz, dA, dB, dC, aU, aV, G, H, aW, aX, dD, dE, aY, aZ int64
	var I, J, a0, a1, dF, dG, dH, dI, a2, dJ, dK, dL, dM, a3, a4, dN int64
	var dO, dP, dQ, dR, dS, a5, a6, dT, dU, dV, dW, i, dX, dY, dZ, d0 int64
	var d1, d2, a7, a8, a9, d3, ba, d4, d5, d6, d7, K, d8, d9, ea, eb int64
	var ec, ed, ee, ef, eg, eh, ei, ej, ek, el, bb, x, bc, em, en, eo int64
	var bd, be, bf, bg, ep, eq, er, es, et, eu, ev, ew, ex, bh, ey, ez int64
	var eA, eB, eC, bi, bj, eD, eE, L, eF, eG, eH, eI, eJ, eK, bk, bl int64
	var bm, bn, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY int64
	var eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe int64
	var ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu int64
	var fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK int64
	var fL, fM, fN, fO, fP, h, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ int64
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, bo, bp, ga, bq, gb, gc int64
	var gd, br, ge, gf, bs, N, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq int64
	var gr, gs, gt, gu, gv, gw int64
	var gx, gy, gz, bt, bu, gA, gB, y, gC, bv, bw, gD, gE, gF, bx, by float64
	var gG, bz, bA, gH, gI, gJ, gK, bB float64
	bC = m.G0
	a = bC - 4480
	m.G0 = a
	if 33030144 <= uint32(a+2432) {
		goto n
	}
	bD = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(bD-(a+2432)) < 131073 {
		goto n
	}
	Fn8678(m, a+2432)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
n:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = c
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	q = Fn10114(m, l1, 2)
	b = m.M
	j = d + q
	gx = *(*float64)(unsafe.Add(b, uint32(l2)))
	*(*float64)(unsafe.Add(b, uint32(j)+24)) = gx
	aq = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*uint8)(unsafe.Add(b, uint32(j)+32)) = uint8(aq)
	if uint32(base.I32_wrap_i64(aq)) < 3 {
		goto u
	}
	Fn10056(m, q)
	b = m.M
u:
	bF = *(*int32)(unsafe.Add(b, uint32(j)))
	bG = *(*int32)(unsafe.Add(b, uint32(d+bF)))
	O = d + bG
	cS = int64(*(*uint8)(unsafe.Add(b, uint32(O)+uint32(_consts[21]))))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = cS
	gy = *(*float64)(unsafe.Add(b, uint32(O)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(b, uint32(a)+2368)) = gy
	bH = Fn10115(m, 754288)
	b = m.M
	cT = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = cU
	r = a + 2048
	v = a + 1352
	bI = m.G0
	e = bI - 48
	m.G0 = e
	P = *(*int32)(unsafe.Add(b, uint32(v)+8))
	if P == 6 {
		goto v
	}
	if P != 33 {
		goto w
	}
	cV = *(*int64)(unsafe.Add(b, uint32(v)+8))
	*(*int64)(unsafe.Add(b, uint32(e)+24)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(v)))
	*(*int64)(unsafe.Add(b, uint32(e)+16)) = cW
	Fn8721(m, e+32, e+16)
	b = m.M
	cX = *(*int64)(unsafe.Add(b, uint32(e)+40))
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(e)+32))
	*(*int64)(unsafe.Add(b, uint32(e))) = cY
	Fn8779(m, r, e)
	b = m.M
o:
	m.G0 = e + 48
	ar = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	if 1 < uint64(ar+-1) {
		goto x
	}
	bt = *(*float64)(unsafe.Add(b, uint32(a)+2048))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) == 1 {
		goto p
	}
q:
	Fn10017(m, 42, 243456)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
v:
	*(*int64)(unsafe.Add(b, uint32(r)+8)) = 2
	bJ = *(*int32)(unsafe.Add(b, _consts[0]))
	gz = *(*float64)(unsafe.Add(b, uint32(v)))
	bK = *(*int32)(unsafe.Add(b, uint32(bJ+base.I32_trunc_sat_f64_u(gz))))
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(bK)+uint32(_consts[23]))))
	*(*float64)(unsafe.Add(b, uint32(r))) = base.F64_convert_i32_u(int32(uint32(bL)>>4) & 1)
	goto o
w:
	*(*int64)(unsafe.Add(b, uint32(r)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(r))) = 0
	goto o
p:
	Fn9120(m, a+2352, 3)
	b = m.M
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = c2
	Fn10157(m, a+2336, a+1320, 376, 5593992)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = c6
	Fn9306(m, a+2032, a+1304, a+1288)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = base.I64_extend_i32_u(bH) | -1618481116086272
	as = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = at
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = c8
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = at
	Fn9895(m, a+2416, a+1272, a+1256, a+1240, 1, a+2024)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(b, uint32(j)))
	Q = d + bQ
	au = int64(*(*uint8)(unsafe.Add(b, uint32(Q)+32)))
	gA = *(*float64)(unsafe.Add(b, uint32(Q)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+2384)) = gA
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = au
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = c9
	Fn10157(m, a+2368, a+1224, 3152, 5594064)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = db
	av = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = aw
	Fn10157(m, a+2384, a+1208, 435984, 5594136)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	ax = 4694726840273600512
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = ax
	ay = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = az
	dc = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = dd
	Fn9870(m, a+2032, a+1192, a+1176, a+1160)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = p
	aB = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = p
	Fn9311(m, a+2304, a+1144, a+1128)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = df
	Fn10157(m, a+2400, a+1112, 212688, 5594208)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aC = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = aD
	dg = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = dg
	aE = aD & 4294967295
	if aE == 72 {
		goto y
	}
	dh = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = di
	Fn9115(m, a+2032, a+1096)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = aF
	Fn10116(m, a+1080)
	b = m.M
y:
	gB = *(*float64)(unsafe.Add(b, uint32(a)+2384))
	R = base.I32_trunc_sat_f64_u(gB)
	z = d + R
	S = a + 1912
	f = 0
	y = float64(0)
r:
	if aE != 72 {
		goto z
	}
	T = *(*int32)(unsafe.Add(b, uint32(z)))
	if T <= f {
		goto b
	}
	if uint32(T) <= uint32(f) {
		goto c
	}
	bX = *(*int32)(unsafe.Add(b, uint32(z)+8))
	if uint32(bX) <= uint32(f) {
		goto c
	}
	bY = *(*int32)(unsafe.Add(b, uint32(z)+4))
	k = *(*int64)(unsafe.Add(b, uint32(d+bY+f<<3)))
	if k == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(k) {
		goto A
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = k
d:
	bp = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = bp
	ga = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = ga
	if base.I32_wrap_i64(bp) != 0 {
		goto B
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1960)) = base.F64_convert_i32_u(R)
	bq = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bq
	gb = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = gb
	Fn9424(m, a+2032, a+104, f)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = gd
B:
	t = f + 1
	u = a + 2336
e:
	br = 1
	*(*int64)(unsafe.Add(b, uint32(S)+8)) = br
	*(*float64)(unsafe.Add(b, uint32(a)+2272)) = y
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(S))) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(u)))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = gf
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = br
	bs = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = 4694727115151507456
	N = *(*int64)(unsafe.Add(b, uint32(u)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = N
	gg = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = gh
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = N
	gK = *(*float64)(unsafe.Add(b, uint32(a)+2352))
	*(*float64)(unsafe.Add(b, uint32(a)+2288)) = gK
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = 0
	Fn10143(m, a+2256, 3, a+1896)
	b = m.M
	bB = base.F64_add(y, float64(1))
	if base.I32_wrap_i64(N) != 1 {
		goto C
	}
	gi = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = gn
	Fn9292(m, a+2240, a+40, a+24, a+8)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	f = t
	y = bB
	goto r
x:
	if ar == 0 {
		goto q
	}
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = c0
	bM = Fn10003(m, a+1336)
	b = m.M
	if bM == 0 {
		goto q
	}
	goto p
c:
	bo = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = bo
	goto d
b:
	dn = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	if dn != 0 {
		goto D
	}
	gD = *(*float64)(unsafe.Add(b, uint32(a)+2368))
	if base.I32_trunc_sat_f64_u(gD) == 0 {
		goto E
	}
D:
	Fn10117(m)
	b = m.M
	do = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = dp
	Fn9116(m, a+2032, a+1032)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
E:
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = aJ
	Fn10157(m, a+2032, a+1016, 435984, 5594280)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = E
	aL = 4694727183870984192
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = aL
	aM = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = D
	dq = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = dr
	Fn9870(m, a+2032, a+1000, a+984, a+968)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = dt
	Fn10157(m, a+2032, a+952, 212688, 5594352)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = F
	aN = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = aN
	aO = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = aN
	aP = F & 4294967295
	if aP == 72 {
		goto F
	}
	du = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = dv
	Fn9115(m, a+2032, a+936)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = aQ
	Fn10116(m, a+920)
	b = m.M
F:
	gE = *(*float64)(unsafe.Add(b, uint32(a)+2384))
	X = base.I32_trunc_sat_f64_u(gE)
	B = d + X
	Y = a + 1720
	Z = a + 1688
	aa = a + 1656
	ab = a + 1624
	ac = a + 1592
	ad = a + 1560
	ae = a + 1528
	af = a + 1496
	ag = a + 1464
	ah = a + 1800
	ai = a + 1768
	g = 0
G:
	if aP != 72 {
		goto H
	}
	aj = *(*int32)(unsafe.Add(b, uint32(B)))
	if aj <= g {
		goto f
	}
	if uint32(aj) <= uint32(g) {
		goto g
	}
	b9 = *(*int32)(unsafe.Add(b, uint32(B)+8))
	if uint32(b9) <= uint32(g) {
		goto g
	}
	ca = *(*int32)(unsafe.Add(b, uint32(B)+4))
	n = *(*int64)(unsafe.Add(b, uint32(d+ca+g<<3)))
	if n == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(n) {
		goto I
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = n
h:
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = a9
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = d3
	if base.I32_wrap_i64(a9) != 0 {
		goto J
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1864)) = base.F64_convert_i32_u(X)
	ba = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = ba
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = d4
	Fn9424(m, a+2032, a+552, g)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = d6
J:
	w = g + 1
	s = a + 2336
i:
	d7 = *(*int64)(unsafe.Add(b, uint32(s)))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = d7
	K = *(*int64)(unsafe.Add(b, uint32(s)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = K
	gI = *(*float64)(unsafe.Add(b, uint32(a)+2352))
	*(*float64)(unsafe.Add(b, uint32(a)+2224)) = gI
	if base.I32_wrap_i64(K) != 1 {
		goto K
	}
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = eb
	Fn9290(m, a+2032, a+504, a+488)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = ed
L:
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	an = *(*int32)(unsafe.Add(b, uint32(j)))
	*(*float64)(unsafe.Add(b, uint32(a)+2336)) = base.F64_convert_i32_u(an)
	ao = *(*int32)(unsafe.Add(b, uint32(d+an)))
	*(*float64)(unsafe.Add(b, uint32(a)+2288)) = base.F64_convert_i32_u(ao)
	el = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	bb = 37
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = bb
	ap = d + ao
	gJ = *(*float64)(unsafe.Add(b, uint32(ap)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(b, uint32(a)+2272)) = gJ
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = el
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = ek
	x = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = x
	bc = int64(*(*uint8)(unsafe.Add(b, uint32(ap)+uint32(_consts[25]))))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = bc
	em = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = em
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = x
	en = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = eo
	Fn9870(m, a+2192, a+472, a+456, a+440)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bd
	Fn10157(m, a+2032, a+424, 435984, 5594424)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = bf
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	if ep&4294967167 != 67 {
		goto M
	}
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = er
N:
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ex
	Fn3385(m, a+2032, q, a+392)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = bh
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = ey
	if bh&4294967167 != 67 {
		goto O
	}
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = eA
P:
	bi = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = bj
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(ai))) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(ai)+8)) = eE
	*(*int64)(unsafe.Add(b, uint32(ah))) = bj
	*(*int64)(unsafe.Add(b, uint32(ah)+8)) = bi
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = 4694727458748891136
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = 4691968096880033792
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = 4687712299685773312
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = L
	Fn10143(m, a+2160, 5, a+1752)
	b = m.M
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = eK
	Fn9870(m, a+2032, a+360, a+344, a+328)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bl
	Fn10157(m, a+2032, a+312, 435984, 5594496)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = bm
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	if eL&4294967167 != 67 {
		goto Q
	}
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = eN
R:
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	if eS&4294967167 != 67 {
		goto S
	}
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = eU
T:
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	if eZ&4294967167 != 67 {
		goto U
	}
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = e1
V:
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	if e6&4294967167 != 67 {
		goto W
	}
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = e8
X:
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	if fd&4294967167 != 67 {
		goto Y
	}
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = ff
Z:
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	if fk&4294967167 != 67 {
		goto aa
	}
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = fm
ab:
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	if fr&4294967167 != 67 {
		goto ac
	}
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = ft
ad:
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	if fy&4294967167 != 67 {
		goto ae
	}
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = fA
af:
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	if fF&4294967167 != 67 {
		goto ag
	}
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = fH
ah:
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(ag))) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(ag)+8)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(af))) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(af)+8)) = fP
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = 4694728283382611968
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = 4694728489541042176
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = 4694729108016332800
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(ae))) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(ae)+8)) = fR
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = 4694729795211100160
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(ad)+8)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(ad))) = fT
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = 4694730001369530368
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(ac)+8)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(ac))) = fV
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = 4694730551125344256
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(ab)+8)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(ab))) = fX
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = 4694730963442204672
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(aa)+8)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(aa))) = fZ
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = 4694731307039588352
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(Z)+8)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(Z))) = f1
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = 4693603208109490176
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(Y)+8)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(Y))) = f3
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = 4694731925514878976
	Fn10143(m, a+2064, 19, a+1448)
	b = m.M
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = f9
	Fn9870(m, a+2032, a+152, a+136, a+120)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	g = w
	goto G
z:
	dj = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = dk
	Fn9207(m, a+2288, a+1064)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	gC = *(*float64)(unsafe.Add(b, uint32(a)+2368))
	A = d + base.I32_trunc_sat_f64_u(gC)
	b0 = *(*int32)(unsafe.Add(b, uint32(A)))
	if uint32(b0) < 3 {
		goto j
	}
	b1 = *(*int32)(unsafe.Add(b, uint32(A)+8))
	if uint32(b1) <= 2 {
		goto j
	}
	b2 = *(*int32)(unsafe.Add(b, uint32(A)+4))
	l = *(*int64)(unsafe.Add(b, uint32(d+b2)+16))
	if l == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(l) {
		goto ai
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = l
k:
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	if 1 < uint64(aI+-1) {
		goto aj
	}
	bv = *(*float64)(unsafe.Add(b, uint32(a)+1944))
	bw = float64(0)
	if base.F64_gt(bv, bw)|base.F64_lt(bv, bw) != 1 {
		t = f
		u = a + 2288
		goto e
	}
	goto b
A:
	if k&4398046511104 != 0 {
		U = a + 2032
		*(*int64)(unsafe.Add(b, uint32(U)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2032)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto d
j:
	aH = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = aH
	goto k
ai:
	if l&4398046511104 != 0 {
		V = a + 1944
		*(*int64)(unsafe.Add(b, uint32(V)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1944)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto k
aj:
	W = a + 2288
	if aI == 0 {
		t = f
		u = W
		goto e
	}
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = dm
	b3 = Fn10003(m, a+1048)
	b = m.M
	if b3 == 0 {
		t = f
		u = W
		goto e
	}
	goto b
g:
	a8 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = a8
	goto h
f:
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	if dA != 0 {
		goto ak
	}
	gG = *(*float64)(unsafe.Add(b, uint32(a)+2368))
	if base.I32_trunc_sat_f64_u(gG) == 0 {
		goto al
	}
ak:
	Fn10117(m)
	b = m.M
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = dC
	Fn9116(m, a+2032, a+872)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
al:
	aU = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = aU
	Fn10157(m, a+2032, a+856, 435984, 5594568)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = H
	aW = 4694732269112262656
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aW
	aX = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = G
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = dE
	Fn9870(m, a+2032, a+840, a+824, a+808)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = aZ
	Fn10157(m, a+2032, a+792, 435984, 5594640)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = J
	a0 = 4694732543990169600
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = a0
	a1 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = I
	dF = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = dG
	Fn9870(m, a+2032, a+776, a+760, a+744)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(b, uint32(a)+2424))
	if cl != 9 {
		goto am
	}
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = dI
	Fn8778(m, a+1400, a+680)
	b = m.M
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	if 1 < uint64(a2+-1) {
		goto an
	}
	bz = *(*float64)(unsafe.Add(b, uint32(a)+1400))
	bA = float64(0)
	if base.F64_gt(bz, bA)|base.F64_lt(bz, bA) == 1 {
		goto s
	}
t:
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = i
	dX = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = dY
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = i
	Fn9602(m, a+2032, a+600, a+584, a+568)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = d0
ao:
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = d2
ap:
	gH = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*uint8)(unsafe.Add(b, uint32(j)+16)) = uint8(a7)
	*(*float64)(unsafe.Add(b, uint32(j)+8)) = gH
	if uint32(base.I32_wrap_i64(a7)) < 3 {
		goto aq
	}
	Fn10056(m, q)
	b = m.M
aq:
	cs = *(*int32)(unsafe.Add(b, _consts[2]))
	ct = Fn10113(m, cs+6258, q)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_u(ct)
	m.G0 = a + 4480
	return
H:
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = dx
	Fn9207(m, a+2176, a+904)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	gF = *(*float64)(unsafe.Add(b, uint32(a)+2368))
	C = d + base.I32_trunc_sat_f64_u(gF)
	cc = *(*int32)(unsafe.Add(b, uint32(C)))
	if uint32(cc) < 3 {
		goto l
	}
	cd = *(*int32)(unsafe.Add(b, uint32(C)+8))
	if uint32(cd) <= 2 {
		goto l
	}
	ce = *(*int32)(unsafe.Add(b, uint32(C)+4))
	o = *(*int64)(unsafe.Add(b, uint32(d+ce)+16))
	if o == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(o) {
		goto ar
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = o
m:
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	if 1 < uint64(aT+-1) {
		goto as
	}
	bx = *(*float64)(unsafe.Add(b, uint32(a)+1848))
	by = float64(0)
	if base.F64_gt(bx, by)|base.F64_lt(bx, by) != 1 {
		w = g
		s = a + 2176
		goto i
	}
	goto f
I:
	if n&4398046511104 != 0 {
		ak = a + 2032
		*(*int64)(unsafe.Add(b, uint32(ak)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ak))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2032)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto h
l:
	aS = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = aS
	goto m
ar:
	if o&4398046511104 != 0 {
		al = a + 1848
		*(*int64)(unsafe.Add(b, uint32(al)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(al))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1848)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto m
as:
	am = a + 2176
	if aT == 0 {
		w = g
		s = am
		goto i
	}
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = dz
	cf = Fn10003(m, a+888)
	b = m.M
	if cf == 0 {
		w = g
		s = am
		goto i
	}
	goto f
am:
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = dS
	Fn10157(m, a+2032, a+728, 707384, 6305136)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = a5
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = dU
	Fn9881(m, a+2032, a+712, a+696)
	b = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = dW
	goto ap
s:
	dL = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = dM
	Fn10157(m, a+2032, a+648, 707384, 5594712)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = a3
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = dO
	Fn9881(m, a+2032, a+632, a+616)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = dQ
	goto ao
an:
	if a2 == 0 {
		goto t
	}
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = dK
	cm = Fn10003(m, a+664)
	b = m.M
	if cm == 0 {
		goto t
	}
	goto s
K:
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = eh
	Fn9290(m, a+2032, a+536, a+520)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = ej
	goto L
M:
	es = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = et
	Fn9072(m, a+2032, a+408)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto N
O:
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = eC
	Fn9072(m, a+2032, a+376)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto P
Q:
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = eP
	Fn9072(m, a+2032, a+296)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto R
S:
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = eW
	Fn9072(m, a+2032, a+280)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto T
U:
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = e3
	Fn9072(m, a+2032, a+264)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto V
W:
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = fa
	Fn9072(m, a+2032, a+248)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto X
Y:
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = fh
	Fn9072(m, a+2032, a+232)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto Z
aa:
	fn = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = fo
	Fn9072(m, a+2032, a+216)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto ab
ac:
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = fv
	Fn9072(m, a+2032, a+200)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto ad
ae:
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = fC
	Fn9072(m, a+2032, a+184)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto af
ag:
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = fJ
	Fn9072(m, a+2032, a+168)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto ah
C:
	gp = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = gu
	Fn9292(m, a+2032, a+88, a+72, a+56)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = gw
	f = t
	y = bB
	goto r
}
func Fn4729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cm, b, cn, co, c, H, e, cp, cq, cr, cs, ac, f, ct, g, I int32
	var cu, ad, ae, af, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, ag, h int32
	var cF, i, J, cG, ah, ai, aj, cH, cI, cJ, ak, j, cK, k, K, cL int32
	var al, am, an, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, ao, l, cW int32
	var n, L, cX, ap, aq, ar, cY, as, at, cZ, c0, c1, o, c2, c3, au int32
	var c4, c5, c6, c7, c8, av, p, c9, q, N, da, aw, ax, ay, db, az int32
	var aA, dc, r, dd, de, aB, df, dg, s, dh, aC, di, dj, dk, dl, dm int32
	var dn, aD, t, do, u, O, dp, aE, aF, aG, dq, dr, ds, aH, v, dt int32
	var w, P, du, aI, aJ, aK, dv, dw, dx, dy, aL, x, dz, y, Q, dA int32
	var aM, aN, aO, dB, dC, aP, z, dD, A, R, dE, aQ, aR, aS, dF, dG int32
	var dH, dI, dJ, dK, dL, B, dM, C, S, dN, aT, aU, aV, dO, dP, dQ int32
	var aW, D, dR, E, T, dS, aX, aY, aZ, dT, dU, dV, dW, dX, dY, dZ int32
	var d0, a0, F, d1, G, U, d2, a1, a2, a3, d3, d4, d5, d6, d7 int32
	var d, a4, a5, a6, d8, d9, ea, eb, a7, ec, ed, ee, ef, eg, eh, ei int64
	var ej, V, W, ek, el, em, en, a8, eo, ep, eq, er, es, et, eu, ev int64
	var ew, ex, ey, a9, ba, ez, eA, bb, bc, bd, be, eB, eC, eD, eE, eF int64
	var eG, bf, bg, X, eH, eI, eJ, eK, eL, eM, eN, bh, bi, Y, eO, eP int64
	var eQ, eR, eS, bj, bk, eT, eU, bl, bm, bn, bo, bp, bq, br, bs, eV int64
	var eW, eX, eY, eZ, e0, e1, e2, bt, bu, bv, e3, e4, e5, bw, e6, e7 int64
	var bx, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm int64
	var by, bz, fn, fo, fp, fq, fr, fs, bA, bB, bC, ft, bD, bE, bF, fu int64
	var fv, fw, fx, fy, fz, bG, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ int64
	var fK, fL, fM, fN, fO, fP, fQ, fR, fS, bH, fT, fU, fV, fW, fX, fY int64
	var bI, bJ, fZ, f0, f1, f2, f3, f4, f5, f6, bK, bL, f7, f8, f9, ga int64
	var gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, Z, aa, bM, bN int64
	var gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, bO, bP, bQ, gy, gz, gA int64
	var gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, bR, bS, bT, bU int64
	var gN, gO, gP, gQ, gR, gS, bV, bW, bX, gT, gU, gV, bY, bZ, gW, gX int64
	var gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd int64
	var he, hf, hg, hh, hi, hj, b0, b1, hk, hl, b2, hm, hn, ho, hp, b3 int64
	var hq, hr, hs, ht, hu int64
	var hv, b4, b5, hw, hx, hy, hz, b6, b7, hA, b8, b9, hB, hC, ca, cb float64
	var hD, hE, cc, cd, hF, hG, hH, ce, cf, ab, hI, hJ, hK, hL, cg, hM float64
	var ch, ci, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0 float64
	var h1, cj, ck, cl float64
	cm = m.G0
	b = cm - 3856
	m.G0 = b
	if 33030144 <= uint32(b+1808) {
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(cn-(b+1808)) < 131073 {
		goto g
	}
	Fn8678(m, b+1808)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
g:
	d = 0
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
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	H = Fn10114(m, l1, 1)
	a = m.M
	e = c + H
	hv = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = hv
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(a4)
	if uint32(base.I32_wrap_i64(a4)) < 3 {
		goto A
	}
	Fn10056(m, H)
	a = m.M
A:
	a5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = a5
	a6 = 4633359591634108416
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = a6
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = a5
	Fn9906(m, b+1792, b+1488, b+1472)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eb
	Fn9907(m, b+1600, b+1456)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	if 1 < uint64(a7+-1) {
		goto B
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	b5 = float64(0)
	if base.F64_gt(b4, b5)|base.F64_lt(b4, b5) == 1 {
		goto h
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 2
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = a8
	eo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = eo
	hz = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(hz) != 0 {
		goto C
	}
	b6 = float64(0)
D:
	cx = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if cx == 7 {
		goto E
	}
	b7 = float64(1)
F:
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = b7
	if base.I32_wrap_i64(a8) == 0 {
		goto G
	}
	ep = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = es
	Fn9166(m, b+1744, b+1360, 123504, b+1344, 3418368, 1)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
j:
	et = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = eu
	Fn10157(m, b+1776, b+1328, 97528, 3418440)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ew
	cA = Fn10129(m, b+1312, 99680, 19)
	a = m.M
	if cA == 0 {
		goto c
	}
	ex = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ey
	Fn10157(m, b+1760, b+1296, 143416, 3418512)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = a9
	ba = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ba
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eA
	Fn9878(m, b+1600, b+1280, b+1264)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bb
	Fn10157(m, b+1728, b+1248, 127168, 3418584)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	if bd == 0 {
		goto c
	}
	if bd != 7 {
		goto H
	}
	hA = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	if base.I32_trunc_sat_f64_u(hA) == 0 {
		goto c
	}
H:
	be = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	if 1 < uint64(be+-1) {
		goto I
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	b9 = float64(0)
	if base.F64_gt(b8, b9)|base.F64_lt(b8, b9) == 1 {
		goto k
	}
b:
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = eY
	ao = 0
	hF = *(*float64)(unsafe.Add(a, uint32(l2)))
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eZ == 7 {
		goto J
	}
	l = ao
K:
	if l == 0 {
		n = ao
		goto L
	}
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = cW
L:
	if n == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[26])))
	if int32(uint32(L)>>16) != n {
		goto l
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	ap = c + cX
	aq = L & 65535
	ar = aq << 3
	e0 = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = e0
	hG = *(*float64)(unsafe.Add(a, uint32(ap+ar+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = hG
M:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 37
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(as)
	at = c + as
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(at)+144)))
	hH = *(*float64)(unsafe.Add(a, uint32(at)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = hH
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bv
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = e3
	Fn10157(m, b+1680, b+976, 234952, 3419304)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = e5
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	if 1 < uint64(bw+-1) {
		goto N
	}
	ce = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	cf = float64(0)
	if base.F64_gt(ce, cf)|base.F64_lt(ce, cf) != 1 {
		goto e
	}
O:
	ab = float64(98352)
P:
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = ab
	Fn9120(m, b+1632, 2)
	a = m.M
	hI = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	o = c + base.I32_trunc_sat_f64_u(hI)
	c2 = 195
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(c2)
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = ab
	c3 = 1
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(c3)
	au = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	if au != 0 {
		goto Q
	}
	c4 = Fn10115(m, 294872)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(c4)
	bx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bx
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fa
	Fn9394(m, b+1600, b+944, 2221512, b+928)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
R:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fe = *(*int64)(unsafe.Add(a, uint32(l2)))
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fd
	fh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fk
	Fn9933(m, b+1600, b+912, b+896, b+880, b+864, b+848)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
c:
	fl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fm
	Fn10157(m, b+1600, b+832, 97528, 3419376)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = by
	c8 = Fn10129(m, b+816, 97960, 17)
	a = m.M
	if c8 == 0 {
		goto S
	}
	fn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fo
	av = 0
	hJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	fp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fp == 7 {
		goto T
	}
	p = av
U:
	if p == 0 {
		q = av
		goto V
	}
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = c9
V:
	if q == 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[28])))
	if int32(uint32(N)>>16) != q {
		goto m
	}
	da = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	aw = c + da
	ax = N & 65535
	ay = ax << 3
	fq = int64(*(*uint8)(unsafe.Add(a, uint32(aw+ax+ay&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fq
	hK = *(*float64)(unsafe.Add(a, uint32(aw+ay+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = hK
W:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 37
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(az)
	aA = c + az
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(aA)+144)))
	hL = *(*float64)(unsafe.Add(a, uint32(aA)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = hL
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bC
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ft
	Fn10157(m, b+1600, b+784, 235712, 3419520)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bD
	Fn9120(m, b+1648, 2)
	a = m.M
	cg = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	r = c + base.I32_trunc_sat_f64_u(cg)
	dd = 195
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(dd)
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = 4681505006791163904
	de = 1
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(de)
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	if aB != 0 {
		goto X
	}
	df = Fn10115(m, 294896)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(df)
	bF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bF
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fw
	Fn9394(m, b+1600, b+768, 2221584, b+752)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
Y:
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	Fn9120(m, b+1600, 2)
	a = m.M
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fz
	hM = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	s = c + base.I32_trunc_sat_f64_u(hM)
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(fx)
	*(*float64)(unsafe.Add(a, uint32(s)+24)) = cg
	dh = 1
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(dh)
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	if aC != 0 {
		goto Z
	}
	di = Fn10115(m, 294920)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(di)
	bG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bG
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fC
	Fn9394(m, b+1600, b+736, 2221656, b+720)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
aa:
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fG = *(*int64)(unsafe.Add(a, uint32(l2)))
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fF
	fJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fM
	Fn9933(m, b+1600, b+704, b+688, b+672, b+656, b+640)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
S:
	dl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dl == 0 {
		goto ab
	}
	fN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fQ
	Fn9166(m, b+1600, b+624, 127160, b+608, 3419592, 1)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fS
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	if 1 < uint64(bH+-1) {
		goto ac
	}
	ch = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	ci = float64(0)
	if base.F64_gt(ch, ci)|base.F64_lt(ch, ci) == 1 {
		goto n
	}
o:
	aH = 0
	hP = *(*float64)(unsafe.Add(a, uint32(l2)))
	f3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f3 == 7 {
		goto ad
	}
	v = aH
ae:
	if v == 0 {
		w = aH
		goto af
	}
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = dt
af:
	if w == 0 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[31])))
	if int32(uint32(P)>>16) != w {
		goto p
	}
	du = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aI = c + du
	aJ = P & 65535
	aK = aJ << 3
	f4 = int64(*(*uint8)(unsafe.Add(a, uint32(aI+aJ+aK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = f4
	hQ = *(*float64)(unsafe.Add(a, uint32(aI+aK+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = hQ
ag:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bK
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f8
	Fn9881(m, b+1600, b+512, b+496)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ga
ah:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+1784))
	if dx == 0 {
		goto ai
	}
	gb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ge
	Fn9166(m, b+1600, b+480, 131176, b+464, 3419808, 1)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gi
	aL = 0
	hR = *(*float64)(unsafe.Add(a, uint32(l2)))
	gj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gj == 7 {
		goto aj
	}
	x = aL
ak:
	if x == 0 {
		y = aL
		goto al
	}
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = dz
al:
	if y == 0 {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[32])))
	if int32(uint32(Q)>>16) != y {
		goto q
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aM = c + dA
	aN = Q & 65535
	aO = aN << 3
	gk = int64(*(*uint8)(unsafe.Add(a, uint32(aM+aN+aO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gk
	hS = *(*float64)(unsafe.Add(a, uint32(aM+aO+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = hS
am:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = Z
	bM = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bM
	bN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aa
	gn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bM
	Fn9870(m, b+1600, b+432, b+416, b+400)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gt
	aP = 0
	hT = *(*float64)(unsafe.Add(a, uint32(l2)))
	gu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gu == 7 {
		goto an
	}
	z = aP
ao:
	if z == 0 {
		A = aP
		goto ap
	}
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = dD
ap:
	if A == 0 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[33])))
	if int32(uint32(R)>>16) != A {
		goto r
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aQ = c + dE
	aR = R & 65535
	aS = aR << 3
	gv = int64(*(*uint8)(unsafe.Add(a, uint32(aQ+aR+aS&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gv
	hU = *(*float64)(unsafe.Add(a, uint32(aQ+aS+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = hU
aq:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bO
	dG = 0
	dH = *(*int32)(unsafe.Add(a, _consts[2]))
	dI = Fn10113(m, dH+2113, H)
	a = m.M
	bQ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bQ
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gy
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(dI)
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bQ
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gA
	Fn9870(m, b+1696, b+368, b+352, b+336)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b)+1784))
	if dK == 0 {
		goto ar
	}
	gD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gG
	Fn9166(m, b+1600, b+320, 127048, b+304, 3420096, 1)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gI
	hV = *(*float64)(unsafe.Add(a, uint32(l2)))
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gJ == 7 {
		goto as
	}
	B = 0
at:
	if B == 0 {
		C = dG
		goto au
	}
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = dM
au:
	if C == 0 {
		goto s
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[34])))
	if int32(uint32(S)>>16) != C {
		goto s
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	aT = c + dN
	aU = S & 65535
	aV = aU << 3
	gK = int64(*(*uint8)(unsafe.Add(a, uint32(aT+aU+aV&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gK
	hW = *(*float64)(unsafe.Add(a, uint32(aT+aV+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = hW
av:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bR
	Fn10157(m, b+1600, b+272, 214584, 3420240)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bT
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gO
	Fn9881(m, b+1600, b+256, b+240)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	aW = 0
	hX = *(*float64)(unsafe.Add(a, uint32(l2)))
	gP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gP == 7 {
		goto aw
	}
	D = aW
ax:
	if D == 0 {
		E = aW
		goto ay
	}
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = dR
ay:
	if E == 0 {
		goto t
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[35])))
	if int32(uint32(T)>>16) != E {
		goto t
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	aX = c + dS
	aY = T & 65535
	aZ = aY << 3
	gQ = int64(*(*uint8)(unsafe.Add(a, uint32(aX+aY+aZ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gQ
	hY = *(*float64)(unsafe.Add(a, uint32(aX+aZ+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = hY
az:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bV
	Fn10157(m, b+1600, b+208, 263216, 3420384)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bX
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gT
	if base.I32_wrap_i64(bX) != 72 {
		goto aA
	}
	hZ = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	dV = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(hZ))+12))
	if dV == 0 {
		goto aB
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gV
	Fn10157(m, b+1600, b+144, 212544, 3420456)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bY
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gX
	Fn9881(m, b+1600, b+128, b+112)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gZ
aC:
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = g5
aD:
	he = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = hf
	a0 = 0
	h0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	hg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hg == 7 {
		goto aE
	}
	F = a0
aF:
	if F == 0 {
		G = a0
		goto aG
	}
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = d1
aG:
	if G == 0 {
		goto u
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[36])))
	if int32(uint32(U)>>16) != G {
		goto u
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	a1 = c + d2
	a2 = U & 65535
	a3 = a2 << 3
	hh = int64(*(*uint8)(unsafe.Add(a, uint32(a1+a2+a3&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = hh
	h1 = *(*float64)(unsafe.Add(a, uint32(a1+a3+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = h1
aH:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = b0
	hk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = hl
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	if 1 < uint64(b2+-1) {
		goto aI
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	ck = float64(0)
	if base.F64_gt(cj, ck)|base.F64_lt(cj, ck) != 1 {
		goto d
	}
aJ:
	cl = float64(98352)
aK:
	ho = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hp
	b3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = b3
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = cl
	hq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b))) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b3
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	d7 = m.ExcPending
	if d7 == 0 {
		m.G0 = b + 3856
		return
	}
a:
	return
G:
	Fn10017(m, 42, 96824)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cs = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if cs != 7 {
		goto aL
	}
	hw = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(hw) == 0 {
		goto j
	}
aL:
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ef
	ac = 0
	hx = *(*float64)(unsafe.Add(a, uint32(l2)))
	eg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eg == 7 {
		goto aM
	}
	f = ac
aN:
	if f == 0 {
		g = ac
		goto aO
	}
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = ct
aO:
	if g == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[37])))
	if int32(uint32(I)>>16) != g {
		goto v
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	ad = c + cu
	ae = I & 65535
	af = ae << 3
	eh = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eh
	hy = *(*float64)(unsafe.Add(a, uint32(ad+af+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = hy
aP:
	V = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = W
	ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = en
	Fn9870(m, b+1600, b+1408, b+1392, b+1376)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto j
B:
	if a7 == 0 {
		goto i
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ed
	cr = Fn10003(m, b+1440)
	a = m.M
	if cr == 0 {
		goto i
	}
	goto h
aM:
	f = base.I32_trunc_sat_f64_u(hx)
	goto aN
v:
	ei = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ej
	Fn9162(m, b+1600, b+1424, 227976, 3418296)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto aP
C:
	b6 = float64(1)
	goto D
E:
	b7 = b6
	goto F
k:
	ag = 0
	hB = *(*float64)(unsafe.Add(a, uint32(l2)))
	eD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eD == 7 {
		goto aQ
	}
	h = ag
aR:
	if h == 0 {
		i = ag
		goto aS
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = cF
aS:
	if i == 0 {
		goto w
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[38])))
	if int32(uint32(J)>>16) != i {
		goto w
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	ah = c + cG
	ai = J & 65535
	aj = ai << 3
	eE = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eE
	hC = *(*float64)(unsafe.Add(a, uint32(ah+aj+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = hC
aT:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bf
	Fn10157(m, b+1600, b+1200, 292424, 3418728)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = X
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eH
	if 1 < uint64(X+-1) {
		goto aU
	}
	ca = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	cb = float64(0)
	if base.F64_gt(ca, cb)|base.F64_lt(ca, cb) == 1 {
		goto x
	}
	goto b
I:
	if be == 0 {
		goto b
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eC
	cE = Fn10003(m, b+1232)
	a = m.M
	if cE == 0 {
		goto b
	}
	goto k
aQ:
	h = base.I32_trunc_sat_f64_u(hB)
	goto aR
w:
	eF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eG
	Fn9162(m, b+1600, b+1216, 149184, 3418656)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto aT
x:
	ak = 0
	hD = *(*float64)(unsafe.Add(a, uint32(l2)))
	eK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eK == 7 {
		goto aV
	}
	j = ak
aW:
	if j == 0 {
		k = ak
		goto aX
	}
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = cK
aX:
	if k == 0 {
		goto y
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[39])))
	if int32(uint32(K)>>16) != k {
		goto y
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	al = c + cL
	am = K & 65535
	an = am << 3
	eL = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eL
	hE = *(*float64)(unsafe.Add(a, uint32(al+an+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = hE
aY:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bh
	Fn10157(m, b+1600, b+1152, 124552, 3418872)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = Y
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eO
	if 1 < uint64(Y+-1) {
		goto aZ
	}
	cc = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	cd = float64(0)
	if base.F64_gt(cc, cd)|base.F64_lt(cc, cd) != 1 {
		goto f
	}
	goto b
aU:
	if X == 0 {
		goto b
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eJ
	cJ = Fn10003(m, b+1184)
	a = m.M
	if cJ == 0 {
		goto b
	}
	goto x
aV:
	j = base.I32_trunc_sat_f64_u(hD)
	goto aW
y:
	eM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eN
	Fn9162(m, b+1600, b+1168, 245536, 3418800)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto aY
f:
	eR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eS
	Fn10157(m, b+1600, b+1120, 139696, 3418944)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bj
	cQ = Fn10129(m, b+1104, 123776, 3)
	a = m.M
	if cQ == 0 {
		goto b
	}
	eT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eU
	Fn10157(m, b+1600, b+1088, 143416, 3419016)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bm
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bn
	bo = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bl
	Fn9878(m, b+1600, b+1072, b+1056)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bp
	Fn10157(m, b+1600, b+1040, 111736, 3419088)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = br
	Fn10157(m, b+1712, b+1024, 97528, 3419160)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eW
	cV = Fn10129(m, b+1008, 102208, 10)
	a = m.M
	if cV != 0 {
		goto c
	}
	goto b
aZ:
	if Y == 0 {
		goto f
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eQ
	cO = Fn10003(m, b+1136)
	a = m.M
	if cO != 0 {
		goto b
	}
	goto f
J:
	l = base.I32_trunc_sat_f64_u(hF)
	goto K
l:
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = e2
	Fn9162(m, b+1600, b+992, 245448, 3419232)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto M
e:
	ab = float64(98400)
	goto P
N:
	if bw == 0 {
		goto e
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = e7
	c0 = Fn10003(m, b+960)
	a = m.M
	if c0 != 0 {
		goto O
	}
	goto e
Q:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(au)
	goto R
T:
	p = base.I32_trunc_sat_f64_u(hJ)
	goto U
m:
	fr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fs
	Fn9162(m, b+1600, b+800, 245448, 3419448)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto W
X:
	*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(aB)
	goto Y
Z:
	*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(aC)
	goto aa
ab:
	Fn10017(m, 42, 96824)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aD = 0
	hN = *(*float64)(unsafe.Add(a, uint32(l2)))
	fV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fV == 7 {
		goto a0
	}
	t = aD
a1:
	if t == 0 {
		u = aD
		goto a2
	}
	do = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = do
a2:
	if u == 0 {
		goto z
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[40])))
	if int32(uint32(O)>>16) != u {
		goto z
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aE = c + dp
	aF = O & 65535
	aG = aF << 3
	fW = int64(*(*uint8)(unsafe.Add(a, uint32(aE+aF+aG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fW
	hO = *(*float64)(unsafe.Add(a, uint32(aE+aG+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = hO
a3:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bI
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f0
	Fn9881(m, b+1600, b+560, b+544)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = f2
	goto ah
ac:
	if bH == 0 {
		goto o
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fU
	dn = Fn10003(m, b+592)
	a = m.M
	if dn == 0 {
		goto o
	}
	goto n
a0:
	t = base.I32_trunc_sat_f64_u(hN)
	goto a1
z:
	fX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fY
	Fn9162(m, b+1600, b+576, 277096, 3419664)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto a3
ad:
	v = base.I32_trunc_sat_f64_u(hP)
	goto ae
p:
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f6
	Fn9162(m, b+1600, b+528, 269568, 3419736)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto ag
ar:
	Fn10017(m, 42, 96824)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn10017(m, 42, 96824)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	x = base.I32_trunc_sat_f64_u(hR)
	goto ak
q:
	gl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gm
	Fn9162(m, b+1600, b+448, 268080, 3419880)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto am
an:
	z = base.I32_trunc_sat_f64_u(hT)
	goto ao
r:
	gw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gx
	Fn9162(m, b+1600, b+384, 292560, 3419952)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto aq
as:
	B = base.I32_trunc_sat_f64_u(hV)
	goto at
s:
	gL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gM
	Fn9162(m, b+1600, b+288, 268120, 3420168)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto av
aw:
	D = base.I32_trunc_sat_f64_u(hX)
	goto ax
t:
	gR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gS
	Fn9162(m, b+1600, b+224, 245536, 3420312)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto az
aA:
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g7
	Fn10157(m, b+1664, b+192, 212544, 6205560)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hb
	Fn9881(m, b+1600, b+176, b+160)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = hd
	goto aD
aB:
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g1
	Fn8734(m, b+1600, b+96)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = g3
	goto aC
aE:
	F = base.I32_trunc_sat_f64_u(h0)
	goto aF
u:
	hi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hj
	Fn9162(m, b+1600, b+80, 245008, 3420528)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto aH
d:
	cl = float64(98400)
	goto aK
aI:
	if b2 == 0 {
		goto d
	}
	hm = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hn
	d4 = Fn10003(m, b+64)
	a = m.M
	if d4 != 0 {
		goto aJ
	}
	goto d
	goto d
}
func Fn5567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b2, b, b3, b4, b5, o, b6, c, g, b7, b8, b9, af, ca, cb, ag int32
	var cc, L, N, ah, O, P, ai, f, aj, cd, ce, ak, cf, cg, ch, ci int32
	var al, cj, ck, am, p, cl, q, Q, cm, an, ao, ap, cn, co, cp, cq int32
	var r, cr, s, R, cs, aq, ar, as, ct, at, cu, cv, cw, au, cx, av int32
	var t, cy, u, S, cz, aw, ax, ay, cA, cB, cC, az, v, cD, w, T int32
	var cE, aA, aB, aC, cF, cG, cH, cI, cJ, aD, cK, aE, x, cL, y, U int32
	var cM, aF, aG, aH, cN, cO, cP, aI, z, cQ, A, V, cR, aJ, aK, aL int32
	var cS, cT, cU, aM, B, cV, C, W, cW, aN, aO, aP, cX, cY, cZ, c0 int32
	var aQ, D, c1, E, X, c2, aR, aS, aT, c3, c4, c5, e, aU, F, c6 int32
	var G, Y, c7, aV, aW, aX, c8, c9, da, db, dc, dd, de, df, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var aY, H, dy, I, Z, dz, aZ, a0, a1, dA, dB, dC, a2, j, dD, a3 int32
	var dE, dF, a4, aa, a5, k, dG, a6, dH, dI, dJ, dK, dL, dM int32
	var d, dN, dO, a7, dP, dQ, a8, dR, dS, a9, ba, dT, bb, dU, dV, dW int64
	var dX, dY, h, dZ, d0, d1, d2, i, bc, bd, d3, d4, d5, d6, d7, d8 int64
	var d9, ea, eb, ec, ed, be, bf, ee, ef, eg, eh, ei, ej, ek, el, em int64
	var en, bg, bh, eo, bi, ep, bj, bk, eq, er, es, et, eu, ev, ab, ew int64
	var ex, ey, ez, eA, eB, eC, bl, eD, eE, bm, eF, eG, eH, eI, eJ, eK int64
	var eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0 int64
	var e1, e2, bn, bo, e3, e4, e5, e6, e7, e8, bp, e9, fa, bq, fb, fc int64
	var fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs int64
	var ft, fu, fv, fw, fx, fy, br, bs, fz, fA, fB, fC, fD, fE, fF, fG int64
	var fH, fI, fJ, fK, fL, fM, bt, bu, fN, fO, fP, fQ, fR, fS, bv, fT int64
	var fU, bw, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8 int64
	var f9, ga, gb, gc, gd, ge, bx, by, bz, bA, gf, gg, gh, gi, bB, bC int64
	var gj, gk, gl, gm, gn, gp, bD, bE, l, bF, bG, bH, bI, gq, ac, gr int64
	var gs, gt, gu, gv, gw, bJ, bK, bL, bM, J, gx, gy, gz, gA, gB, gC int64
	var gD, gE, gF, gG, bN, gH, gI, gJ, ad, gK, gL, gM, gN, gO, gP, gQ int64
	var gR, gS, gT, gU, gV, gW, bO, bP, ae, bQ, gX, gY, bR, bS, gZ, g0 int64
	var g1, g2, g3, g4, g5, g6, g7, g8, bT, bU, bV, g9, ha, hb, hc, bW int64
	var hd, he, hf, hg, hh, hi, hj, hk, hl, K, hm, hn, ho, hp, hq, bX int64
	var hr, hs, ht, hu, bY, bZ, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE float64
	var hF, hG, hH, hI, hJ, hK, hL, n, hM, hN, b0, hO, hP, b1, hQ, hR float64
	b2 = m.G0
	b = b2 - 4208
	m.G0 = b
	if 33030144 <= uint32(b+2160) {
		goto k
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(b3-(b+2160)) < 131073 {
		goto k
	}
	Fn8678(m, b+2160)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
k:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = d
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
	dN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dO
	Fn10157(m, b+2128, b+1688, 139696, 6167040)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+2136))
	if o|128 == 195 {
		goto z
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[0]))
	e = b6
b:
	aU = 0
	hK = *(*float64)(unsafe.Add(a, uint32(l2)))
	gb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gb == 7 {
		goto A
	}
	F = aU
B:
	if F == 0 {
		G = aU
		goto C
	}
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(e+F)+6)))
	G = c6
C:
	if G == 0 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e+G<<2&28)+uint32(_consts[41])))
	if int32(uint32(Y)>>16) != G {
		goto l
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(e+F)+12))
	aV = e + c7
	aW = Y & 65535
	aX = aW << 3
	gc = int64(*(*uint8)(unsafe.Add(a, uint32(aV+aW+aX&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gc
	hL = *(*float64)(unsafe.Add(a, uint32(aV+aX+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = hL
D:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = by
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = bz
	bA = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bA
	gf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bA
	Fn5857(m, b+1856, l1, b+664, b+648, b+632)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	gh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gi
	Fn10157(m, b+1856, b+616, 139696, 6168336)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bB
	db = Fn10129(m, b+600, 595240, 10)
	a = m.M
	if db != 0 {
		goto m
	}
	gj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gk
	Fn10157(m, b+2096, b+584, 139696, 6168408)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gm
	dd = Fn10129(m, b+568, 595144, 12)
	a = m.M
	if dd != 0 {
		goto m
	}
	gn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gp
	Fn10157(m, b+1856, b+552, 139696, 6168480)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bD
	df = Fn10129(m, b+536, 602312, 11)
	a = m.M
	if df == 0 {
		goto c
	}
m:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = l
	dg = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*float64)(unsafe.Add(a, uint32(l3)))
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bG = bF + -1
	if 3 < uint64(bG) {
		goto d
	}
	switch base.I32_wrap_i64(bG) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto E
	}
	bH = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(bH) {
		goto F
	}
	bI = bH
G:
	ac = bI
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ac
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gw
	Fn9927(m, b+1856, 2, dg+7350, b+520, l1, b+504, b+488, 1, b+1752)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bJ
	Fn9115(m, b+1856, b+472)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bL
	Fn10116(m, b+456)
	a = m.M
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = J
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gy
	dj = Fn9956(m, b+440, b+424, 0)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if dj != 0 {
		goto H
	}
I:
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gA
	Fn9957(m, b+2048, b+408)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gC
	dm = Fn9958(m, b+392)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if dm == 0 {
		goto J
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gE
	Fn9477(m, b+1856, b+376)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gG
J:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bN
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gH
	hM = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	gI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gJ
	Fn10157(m, b+1856, b+360, 694592, 6168552)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ad
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gK
	if ad == 0 {
		goto o
	}
	if ad != 7 {
		goto K
	}
	hN = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	if base.I32_trunc_sat_f64_u(hN) == 0 {
		goto o
	}
K:
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gM
	Fn10157(m, b+2016, b+344, 899360, 6168624)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gO
	Fn10157(m, b+2000, b+328, 183536, 6168696)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gQ
	Fn10157(m, b+1984, b+312, 593888, 6168768)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gU
	Fn9887(m, b+1856, b+296, b+280)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
o:
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gW
	Fn10157(m, b+1856, b+264, 183536, 6168840)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bO
	Fn10157(m, b+1856, b+248, 368, 6168912)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ae
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = b0
	if ae == 0 {
		goto L
	}
	if ae != 7 {
		goto p
	}
	if base.I32_trunc_sat_f64_u(b0) != 0 {
		goto p
	}
L:
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bQ
M:
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g0
	dx = Fn10129(m, b+216, 469880, 5)
	a = m.M
	if dx == 0 {
		goto N
	}
	aY = 0
	hO = *(*float64)(unsafe.Add(a, uint32(l2)))
	g1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if g1 == 7 {
		goto O
	}
	H = aY
P:
	if H == 0 {
		I = aY
		goto Q
	}
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(e+H)+6)))
	I = dy
Q:
	if I == 0 {
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e+6169056+I<<2&28)))
	if int32(uint32(Z)>>16) != I {
		goto q
	}
	dz = *(*int32)(unsafe.Add(a, uint32(e+H)+12))
	aZ = e + dz
	a0 = Z & 65535
	a1 = a0 << 3
	g2 = int64(*(*uint8)(unsafe.Add(a, uint32(aZ+a0+a1&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = g2
	hP = *(*float64)(unsafe.Add(a, uint32(aZ+a1+Z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = hP
R:
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g8
	Fn10157(m, b+1856, b+184, 183536, 6169128)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bT
	Fn10157(m, b+1968, b+168, 111736, 6169200)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	a2 = 2
	Fn9120(m, b+1952, a2)
	a = m.M
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	j = e + base.I32_trunc_sat_f64_u(b1)
	dD = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(dD)
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(bN)
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = hM
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4693644371076055040
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(a2)
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	if a3 != 0 {
		goto S
	}
	dE = Fn10115(m, 899376)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1720)) = base.F64_convert_i32_u(dE)
	bV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bV
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hb
	Fn9394(m, b+1856, b+152, 2617152, b+136)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
T:
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	a4 = 0
	aa = 2
	a5 = Fn10106(m, a4, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+a5))) = a4
	Fn9120(m, b+1936, aa)
	a = m.M
	hQ = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	k = e + base.I32_trunc_sat_f64_u(hQ)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(hc)
	dG = 72
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(dG)
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = base.F64_convert_i32_u(a5)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = b1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aa)
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	if a6 != 0 {
		goto U
	}
	dH = Fn10115(m, 899408)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1704)) = base.F64_convert_i32_u(dH)
	bW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bW
	hd = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hf
	Fn9394(m, b+1856, b+120, 2617224, b+104)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
V:
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hl
	Fn9901(m, b+1856, b+88, b+72, b+56)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
N:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = K
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hn
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	dK = Fn9956(m, b+40, b+24, 0)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	if dK == 0 {
		goto I
	}
H:
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	if ho != 0 {
		goto W
	}
	hR = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	if base.I32_trunc_sat_f64_u(hR) == 0 {
		goto c
	}
W:
	Fn10117(m)
	a = m.M
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hq
	Fn9116(m, b+1856, b+8)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
c:
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bX
	*(*int64)(unsafe.Add(a, uint32(l0))) = bX
	m.G0 = b + 4208
	return
a:
	return
z:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	hr = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	g = c + base.I32_trunc_sat_f64_u(hr)
	b7 = *(*int32)(unsafe.Add(a, uint32(g)))
	switch b7 + -17 {
	case 0:
		goto X
	case 1:
		goto Y
	default:
		e = c
		goto b
	case 4:
		goto Z
	}
aa:
	bv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bv
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fU
	bw = 4693597023356583936
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bv
	c0 = Fn10130(m, b+1128, b+1112)
	a = m.M
	if c0 == 0 {
		e = c
		goto b
	}
	aQ = 0
	hI = *(*float64)(unsafe.Add(a, uint32(l2)))
	fV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fV == 7 {
		goto ab
	}
	D = aQ
ac:
	if D == 0 {
		E = aQ
		goto ad
	}
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = c1
ad:
	if E == 0 {
		goto r
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[44])))
	if int32(uint32(X)>>16) != E {
		goto r
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	aR = c + c2
	aS = X & 65535
	aT = aS << 3
	fW = int64(*(*uint8)(unsafe.Add(a, uint32(aR+aS+aT&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fW
	hJ = *(*float64)(unsafe.Add(a, uint32(aR+aT+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = hJ
ae:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = f2
	Fn10157(m, b+2064, b+1080, 3152, 6167472)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = f5
	f9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ga
	Fn9876(m, b+1856, b+1064, b+1048, b+1032, b+1016)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto c
Z:
	if o != 195 {
		goto af
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	aD = cI
ag:
	if aD != 67 {
		e = c
		goto b
	}
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bp
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fa
	bq = 4681570977488830464
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bp
	cK = Fn10130(m, b+1448, b+1432)
	a = m.M
	if cK == 0 {
		e = c
		goto b
	}
	aE = 0
	hC = *(*float64)(unsafe.Add(a, uint32(l2)))
	fb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fb == 7 {
		goto ah
	}
	x = aE
ai:
	if x == 0 {
		y = aE
		goto aj
	}
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = cL
aj:
	if y == 0 {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[45])))
	if int32(uint32(U)>>16) != y {
		goto s
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aF = c + cM
	aG = U & 65535
	aH = aG << 3
	fc = int64(*(*uint8)(unsafe.Add(a, uint32(aF+aG+aH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fc
	hD = *(*float64)(unsafe.Add(a, uint32(aF+aH+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = hD
ak:
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fi
	Fn10157(m, b+2064, b+1400, 97168, 6167616)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fm = *(*int64)(unsafe.Add(a, uint32(l2)))
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fl
	fp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fq
	Fn9876(m, b+1856, b+1384, b+1368, b+1352, b+1336)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aI = 0
	hE = *(*float64)(unsafe.Add(a, uint32(l2)))
	fr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fr == 7 {
		goto al
	}
	z = aI
am:
	if z == 0 {
		A = aI
		goto an
	}
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = cQ
an:
	if A == 0 {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[46])))
	if int32(uint32(V)>>16) != A {
		goto t
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aJ = c + cR
	aK = V & 65535
	aL = aK << 3
	fs = int64(*(*uint8)(unsafe.Add(a, uint32(aJ+aK+aL&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fs
	hF = *(*float64)(unsafe.Add(a, uint32(aJ+aL+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = hF
ao:
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fy
	Fn10157(m, b+1856, b+1304, 127032, 6167760)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bs
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fB
	fD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fE
	Fn9876(m, b+1856, b+1288, b+1272, b+1256, b+1240)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	aM = 0
	hG = *(*float64)(unsafe.Add(a, uint32(l2)))
	fF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fF == 7 {
		goto ap
	}
	B = aM
aq:
	if B == 0 {
		C = aM
		goto ar
	}
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = cV
ar:
	if C == 0 {
		goto u
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[47])))
	if int32(uint32(W)>>16) != C {
		goto u
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	aN = c + cW
	aO = W & 65535
	aP = aO << 3
	fG = int64(*(*uint8)(unsafe.Add(a, uint32(aN+aO+aP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fG
	hH = *(*float64)(unsafe.Add(a, uint32(aN+aP+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = hH
as:
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fM
	Fn10157(m, b+1856, b+1208, 127056, 6167904)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bu
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fP
	fR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fS
	Fn9876(m, b+1856, b+1192, b+1176, b+1160, b+1144)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto c
X:
	if o != 195 {
		goto at
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	au = cv
au:
	if au != 76 {
		e = c
		goto b
	}
	bl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bl
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = eE
	bm = 4681479168267911168
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bl
	cx = Fn10130(m, b+1672, b+1656)
	a = m.M
	if cx == 0 {
		e = c
		goto b
	}
	av = 0
	hy = *(*float64)(unsafe.Add(a, uint32(l2)))
	eF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eF == 7 {
		goto av
	}
	t = av
aw:
	if t == 0 {
		u = av
		goto ax
	}
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = cy
ax:
	if u == 0 {
		goto v
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[48])))
	if int32(uint32(S)>>16) != u {
		goto v
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aw = c + cz
	ax = S & 65535
	ay = ax << 3
	eG = int64(*(*uint8)(unsafe.Add(a, uint32(aw+ax+ay&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = eG
	hz = *(*float64)(unsafe.Add(a, uint32(aw+ay+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = hz
ay:
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eM
	Fn10157(m, b+2064, b+1624, 127160, 6168048)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eP
	eT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eU
	Fn9876(m, b+1856, b+1608, b+1592, b+1576, b+1560)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	az = 0
	hA = *(*float64)(unsafe.Add(a, uint32(l2)))
	eV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eV == 7 {
		goto az
	}
	v = az
aA:
	if v == 0 {
		w = az
		goto aB
	}
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = cD
aB:
	if w == 0 {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[49])))
	if int32(uint32(T)>>16) != w {
		goto w
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aA = c + cE
	aB = T & 65535
	aC = aB << 3
	eW = int64(*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = eW
	hB = *(*float64)(unsafe.Add(a, uint32(aA+aC+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = hB
aC:
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = e2
	Fn10157(m, b+1856, b+1528, 131176, 6168192)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bo
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = e5
	e7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = e8
	Fn9876(m, b+1856, b+1512, b+1496, b+1480, b+1464)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto c
Y:
	if o != 195 {
		goto aD
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	af = b8
aE:
	switch af&65535 + -79 {
	case 0:
		goto aa
	default:
		e = c
		goto b
	case 4:
		goto aF
	}
aD:
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	af = b9
	goto aE
aF:
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = a7
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dQ
	a8 = 4681756794953924608
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = a7
	ca = Fn10130(m, b+1000, b+984)
	a = m.M
	if ca == 0 {
		e = c
		goto b
	}
	dR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dS
	Fn10157(m, b+2112, b+968, 622176, 6167112)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ba
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = dT
	ag = 0
	bb = ba & 4294967295
	if bb == 72 {
		L = ag
		goto aG
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dV
	Fn9115(m, b+2080, b+952)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dX
	Fn10116(m, b+936)
	a = m.M
	hs = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	L = base.I32_trunc_sat_f64_u(hs)
aG:
	N = c + L
	ht = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	ah = base.I32_trunc_sat_f64_u(ht)
	O = c + ah
	hu = *(*float64)(unsafe.Add(a, uint32(l2)))
	dY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dY == 7 {
		goto aH
	}
	P = 0
aI:
	ai = c + P
	f = ag
aJ:
	if bb != 72 {
		goto aK
	}
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if aj <= f {
		goto e
	}
	if uint32(aj) <= uint32(f) {
		goto f
	}
	cd = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(cd) <= uint32(f) {
		goto f
	}
	ce = *(*int32)(unsafe.Add(a, uint32(O)+4))
	h = *(*int64)(unsafe.Add(a, uint32(c+ce+f<<3)))
	if h == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(h) {
		goto aL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = h
g:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bh
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = eo
	if base.I32_wrap_i64(bh) != 0 {
		goto aM
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(ah)
	bi = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bi
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ep
	Fn9424(m, b+2032, b+776, f)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
aM:
	r = f + 1
h:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bj
	eq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = er
	if P != 0 {
		goto aN
	}
	s = 0
aO:
	if s == 0 {
		goto x
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+6167184+s<<2&28)))
	if int32(uint32(R)>>16) != s {
		goto x
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aq = c + cs
	ar = R & 65535
	as = ar << 3
	es = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	at = aq + as + R&65528 + 8
	ab = es
aP:
	hx = *(*float64)(unsafe.Add(a, uint32(at)))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ab
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ey = *(*int64)(unsafe.Add(a, uint32(l2)))
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ex
	eB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eC
	Fn9876(m, b+1856, b+744, b+728, b+712, b+696)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	f = r
	goto aJ
aH:
	P = base.I32_trunc_sat_f64_u(hu)
	goto aI
f:
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bg
	goto g
e:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	if d5 != 0 {
		goto aQ
	}
	if L == 0 {
		goto aR
	}
aQ:
	Fn10117(m)
	a = m.M
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d7
	Fn9116(m, b+1856, b+888)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
aR:
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = d9
	am = 0
	hv = *(*float64)(unsafe.Add(a, uint32(l2)))
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ea == 7 {
		goto aS
	}
	p = am
aT:
	if p == 0 {
		q = am
		goto aU
	}
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = cl
aU:
	if q == 0 {
		goto y
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[50])))
	if int32(uint32(Q)>>16) != q {
		goto y
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	an = c + cm
	ao = Q & 65535
	ap = ao << 3
	eb = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = eb
	hw = *(*float64)(unsafe.Add(a, uint32(an+ap+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = hw
aV:
	be = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = be
	ee = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ef
	Fn10157(m, b+2064, b+856, 3152, 6167328)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ej = *(*int64)(unsafe.Add(a, uint32(l2)))
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ei
	em = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = en
	Fn9876(m, b+1856, b+840, b+824, b+808, b+792)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto c
aK:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d0
	Fn9207(m, b+1856, b+920)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = d2
	cg = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(cg) < 3 {
		goto i
	}
	ch = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(ch) <= 2 {
		goto i
	}
	ci = *(*int32)(unsafe.Add(a, uint32(N)+4))
	i = *(*int64)(unsafe.Add(a, uint32(c+ci)+16))
	if i == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(i) {
		goto aW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = i
j:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	if 1 < uint64(bd+-1) {
		goto aX
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	bZ = float64(0)
	if base.F64_gt(bY, bZ)|base.F64_lt(bY, bZ) != 1 {
		r = f
		goto h
	}
	goto e
aL:
	if h&4398046511104 != 0 {
		ak = b + 1856
		*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto g
i:
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bc
	goto j
aW:
	if i&4398046511104 != 0 {
		al = b + 1824
		*(*int64)(unsafe.Add(a, uint32(al)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(al))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto j
aX:
	if bd == 0 {
		r = f
		goto h
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d4
	cj = Fn10003(m, b+904)
	a = m.M
	if cj == 0 {
		r = f
		goto h
	}
	goto e
aS:
	p = base.I32_trunc_sat_f64_u(hv)
	goto aT
y:
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ed
	Fn9162(m, b+1856, b+872, 899336, 6167256)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto aV
aN:
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(ai)+6)))
	s = cr
	goto aO
x:
	et = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eu
	Fn9162(m, b+1856, b+760, 872064, 6167184)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	at = b + 1856
	ab = ev
	goto aP
at:
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	au = cw
	goto au
av:
	t = base.I32_trunc_sat_f64_u(hy)
	goto aw
v:
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = eI
	Fn9162(m, b+1856, b+1640, 899336, 6167976)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto ay
az:
	v = base.I32_trunc_sat_f64_u(hA)
	goto aA
w:
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eY
	Fn9162(m, b+1856, b+1544, 899336, 6168120)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto aC
af:
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	aD = cJ
	goto ag
ah:
	x = base.I32_trunc_sat_f64_u(hC)
	goto ai
s:
	fd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fe
	Fn9162(m, b+1856, b+1416, 899336, 6167544)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto ak
al:
	z = base.I32_trunc_sat_f64_u(hE)
	goto am
t:
	ft = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fu
	Fn9162(m, b+1856, b+1320, 899336, 6167688)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto ao
ap:
	B = base.I32_trunc_sat_f64_u(hG)
	goto aq
u:
	fH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fI
	Fn9162(m, b+1856, b+1224, 899336, 6167832)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto as
ab:
	D = base.I32_trunc_sat_f64_u(hI)
	goto ac
r:
	fX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fY
	Fn9162(m, b+1856, b+1096, 899336, 6167400)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto ae
A:
	F = base.I32_trunc_sat_f64_u(hK)
	goto B
l:
	gd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ge
	Fn9162(m, b+1856, b+680, 624552, 6168264)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto D
d:
	ac = bF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto n
E:
	if base.F64_ge(n, float64(0)) == 0 {
		goto aY
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto d
	}
aY:
	gq = Fn9997(m, n)
	a = m.M
	ac = gq
	goto n
F:
	bI = 9221120237041090560
	goto G
p:
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gY
	Fn10157(m, b+1856, b+232, 139696, 6168984)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bR
	goto M
O:
	H = base.I32_trunc_sat_f64_u(hO)
	goto P
q:
	g3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g4
	Fn9162(m, b+1856, b+200, 624552, 6169056)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto R
S:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(a3)
	goto T
U:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(a6)
	goto V
}
func Fn7320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var co, b, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC int32
	var au, c, k, cD, u, P, cE, av, aw, ax, ay, cF, az, l, cG, v int32
	var Q, cH, aA, aB, aC, aD, cI, cJ, aE, aF, aG, d, cK, w, R, cL int32
	var aH, aI, aJ, aK, cM, aL, n, cN, x, S, cO, aM, aN, aO, aP, cP int32
	var aQ, o, cQ, y, T, cR, aR, aS, aT, aU, cS, aV, p, cT, z, U int32
	var cU, aW, aX, aY, aZ, cV, cW, cX, cY, cZ, c0, A, V, c1, a0, a1 int32
	var a2, a3, c2, c3, a4, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de int32
	var df, B, W, dg, a5, a6, a7, a8, dh, di, a9, q, dj, C, X, dk int32
	var ba, bb, bc, bd, dl, dm, D, Y, dn, be, bf, bg, do, dp, dq, E int32
	var Z, dr, bh, bi, bj, ds, dt, du, dv, F, aa, dw, bk, bl, bm, bn int32
	var dx, dy, dz, dA, dB, dC, dD, dE, bo, dF, dG, G, ab, dH, bp, bq int32
	var br, bs, dI, dJ, H, ac, dK, bt, bu, bv, dL, dM, dN, I, ad, dO int32
	var bw, bx, by, dP, dQ, dR, dS, dT, dU int32
	var e, bz, dV, dW, ae, dX, dY, af, dZ, d0, d1, d2, d3, d4, d5, d6 int64
	var bA, d7, d8, d9, ea, ag, eb, ec, ah, ed, ee, r, ef, eg, eh, ei int64
	var ej, ek, el, em, en, eo, f, ep, eq, er, es, et, eu, ev, ew, ex int64
	var ey, ez, eA, s, eB, eC, eD, eE, eF, eG, eH, bB, eI, eJ, eK, eL int64
	var eM, bC, eN, eO, eP, eQ, eR, bD, eS, eT, eU, eV, eW, eX, ai, eY int64
	var eZ, e0, e1, bE, bF, aj, e2, e3, e4, bG, bH, e5, e6, e7, e8, e9 int64
	var fa, fb, fc, fd, fe, bI, bJ, ak, al, ff, fg, fh, fi, fj, fk, J int64
	var fl, fm, fn, fo, fp, fq, fr, fs, bK, ft, fu, bL, bM, am, an, fv int64
	var fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, K, fK int64
	var fL, fM, fN, fO, fP, fQ, L, fR, fS, fT, fU, fV, fW, bN, fX, fY int64
	var bO, fZ, bP, f0, f1, f2, f3, bQ, f4, f5, bR, f6, f7, f8, f9, ga int64
	var gb, gc, gd, ao, ge, gf, gg, gh, gi, gj, gk, gl, ap, gm, gn, h int64
	var gp, gq, bS, gr, gs, gt, gu, bT, bU, bV, i, bW, bX, bY, bZ, b0 int64
	var gv, gw, gx, gy, gz, gA, b1, N, gB, aq, gC, gD, gE, gF, gG, gH int64
	var gI, b2, gJ, gK, gL, gM, b3, gN, gO, gP, gQ, gR, gS, b4, j, b5 int64
	var b6, b7, b8, gT, gU int64
	var b9, ca, cb, ar, cc, gV, cd, ce, t, gW, gX, g, cf, O, gY, gZ float64
	var g0, g1, g2, g3, g4, cg, ch, ci, cj, g5, g6, ck, cl, g7, g8, as float64
	var g9, ha, hb, hc, hd, cm, at, cn, he, hf, hg float64
	_ = cs
	co = m.G0
	b = co - 4048
	m.G0 = b
	if 33030144 <= uint32(b+1936) {
		goto i
	}
	cp = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(cp-(b+1936)) < 131073 {
		goto i
	}
	Fn8678(m, b+1936)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
i:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = e
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(bz+-1) {
		goto W
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ca = float64(0)
	if base.F64_gt(b9, ca)|base.F64_lt(b9, ca) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 439264)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 2
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cs = base.B2i32(ae&4294967167 == 67)
	if ae&4294967167 == 67 {
		goto X
	}
	cb = float64(0)
Y:
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = cb
	if ae&4294967167 == 67 {
		goto b
	}
	dX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dY
	Fn10157(m, b+4032, b+1424, 438336, 3761448)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	af = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = ar
	if 1 < uint64(af+-1) {
		goto Z
	}
	cc = float64(0)
	if base.F64_gt(ar, cc)|base.F64_lt(ar, cc) == 1 {
		goto l
	}
b:
	d5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = d6
	Fn7314(m, b+1904, b+1360)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	if bA == 0 {
		goto aa
	}
	if bA != 7 {
		goto m
	}
	gV = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	if base.I32_trunc_sat_f64_u(gV) != 0 {
		goto m
	}
aa:
	Fn10017(m, 42, 96968)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if bz == 0 {
		goto k
	}
	dV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dW
	cr = Fn10003(m, b+1440)
	a = m.M
	if cr == 0 {
		goto k
	}
	goto j
X:
	cb = float64(1)
	goto Y
n:
	b4 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = b4
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = j
	b5 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = b5
	b6 = 4691288323816161280
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = b6
	b7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = j
	b8 = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = j
	Fn9118(m, b+1680, b+496, b+480, b+464, b+448)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gU
	Fn10015(m, b+432)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn10017(m, 42, 96968)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = b + 4048
	return
l:
	d1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = d4
	Fn10004(m, l0, b+1392, b+1376)
	a = m.M
	goto p
Z:
	if af == 0 {
		goto b
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = d0
	cu = Fn10003(m, b+1408)
	a = m.M
	if cu == 0 {
		goto b
	}
	goto l
m:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d8
	Fn10157(m, b+4032, b+1344, 312776, 3761520)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ea
	ag = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	cd = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	Fn10157(m, b+4032, b+1328, 182856, 3761592)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ec
	ah = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	ce = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	Fn10157(m, b+1888, b+1312, 261248, 3761664)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ee
	r = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	t = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	Fn10157(m, b+1856, b+1296, 437960, 3761736)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ei
	Fn10157(m, b+1824, b+1280, 437744, 3761808)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = em
	Fn10157(m, b+1792, b+1264, 437976, 3761880)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = eo
	f = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(f) == 0 {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = cd
	au = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	gW = *(*float64)(unsafe.Add(a, uint32(l3)))
	ep = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ep == 7 {
		goto ac
	}
	k = au
ad:
	if k == 0 {
		u = au
		goto ae
	}
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	u = cD
ae:
	if u == 0 {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[51])))
	if int32(uint32(P)>>16) != u {
		goto q
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	av = c + cE
	aw = P & 65535
	ax = 3
	ay = aw << (uint(ax) % 32)
	*(*float64)(unsafe.Add(a, uint32(av+ay+P&65528)+8)) = cd
	*(*uint8)(unsafe.Add(a, uint32(av+aw+ay&524224))) = uint8(ag)
	if uint32(base.I32_wrap_i64(ag)) < uint32(ax) {
		goto r
	}
	Fn10056(m, k)
	a = m.M
r:
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = ce
	az = 0
	gX = *(*float64)(unsafe.Add(a, uint32(l3)))
	eu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eu == 7 {
		goto af
	}
	l = az
ag:
	if l == 0 {
		v = az
		goto ah
	}
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	v = cG
ah:
	if v == 0 {
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[52])))
	if int32(uint32(Q)>>16) != v {
		goto s
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	aA = c + cH
	aB = Q & 65535
	aC = 3
	aD = aB << (uint(aC) % 32)
	*(*float64)(unsafe.Add(a, uint32(aA+aD+Q&65528)+8)) = ce
	*(*uint8)(unsafe.Add(a, uint32(aA+aB+aD&524224))) = uint8(ah)
	if uint32(base.I32_wrap_i64(ah)) < uint32(aC) {
		goto t
	}
	Fn10056(m, l)
	a = m.M
t:
	g = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = r
	if 1 < uint64(r+-1) {
		goto ai
	}
	cf = float64(0)
	if base.F64_gt(t, cf)|base.F64_lt(t, cf) != 1 {
		goto c
	}
	s = r
	O = t
u:
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = g
	aG = 0
	if f == 7 {
		goto aj
	}
	d = aG
ak:
	if d == 0 {
		w = aG
		goto al
	}
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	w = cK
al:
	if w == 0 {
		goto v
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[53])))
	if int32(uint32(R)>>16) != w {
		goto v
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aH = c + cL
	aI = R & 65535
	aJ = 3
	aK = aI << (uint(aJ) % 32)
	*(*float64)(unsafe.Add(a, uint32(aH+aK+R&65528)+8)) = O
	*(*uint8)(unsafe.Add(a, uint32(aH+aI+aK&524224))) = uint8(s)
	if uint32(base.I32_wrap_i64(s)) < uint32(aJ) {
		goto w
	}
	Fn10056(m, d)
	a = m.M
w:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = eG
	aL = 0
	gY = *(*float64)(unsafe.Add(a, uint32(l3)))
	eH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eH == 7 {
		goto am
	}
	n = aL
an:
	if n == 0 {
		x = aL
		goto ao
	}
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	x = cN
ao:
	if x == 0 {
		goto x
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[54])))
	if int32(uint32(S)>>16) != x {
		goto x
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	cO = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	aM = c + cO
	aN = S & 65535
	aO = 3
	aP = aN << (uint(aO) % 32)
	gZ = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	*(*float64)(unsafe.Add(a, uint32(aM+aP+S&65528)+8)) = gZ
	*(*uint8)(unsafe.Add(a, uint32(aM+aN+aP&524224))) = uint8(bB)
	if uint32(base.I32_wrap_i64(bB)) < uint32(aO) {
		goto y
	}
	Fn10056(m, n)
	a = m.M
y:
	aQ = 0
	g0 = *(*float64)(unsafe.Add(a, uint32(l3)))
	eM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eM == 7 {
		goto ap
	}
	o = aQ
aq:
	if o == 0 {
		y = aQ
		goto ar
	}
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	y = cQ
ar:
	if y == 0 {
		goto z
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[55])))
	if int32(uint32(T)>>16) != y {
		goto z
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	cR = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	aR = c + cR
	aS = T & 65535
	aT = 3
	aU = aS << (uint(aT) % 32)
	g1 = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	*(*float64)(unsafe.Add(a, uint32(aR+aU+T&65528)+8)) = g1
	*(*uint8)(unsafe.Add(a, uint32(aR+aS+aU&524224))) = uint8(bC)
	if uint32(base.I32_wrap_i64(bC)) < uint32(aT) {
		goto A
	}
	Fn10056(m, o)
	a = m.M
A:
	aV = 0
	g2 = *(*float64)(unsafe.Add(a, uint32(l3)))
	eR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eR == 7 {
		goto as
	}
	p = aV
at:
	if p == 0 {
		z = aV
		goto au
	}
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	z = cT
au:
	if z == 0 {
		goto B
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[56])))
	if int32(uint32(U)>>16) != z {
		goto B
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	cU = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	aW = c + cU
	aX = U & 65535
	aY = 3
	aZ = aX << (uint(aY) % 32)
	g3 = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	*(*float64)(unsafe.Add(a, uint32(aW+aZ+U&65528)+8)) = g3
	*(*uint8)(unsafe.Add(a, uint32(aW+aX+aZ&524224))) = uint8(bD)
	if uint32(base.I32_wrap_i64(bD)) < uint32(aY) {
		goto C
	}
	Fn10056(m, p)
	a = m.M
C:
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eX
	Fn10157(m, b+4032, b+1040, 438000, 3762384)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ai
	g4 = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = g4
	if 1 < uint64(ai+-1) {
		goto av
	}
	cg = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	ch = float64(0)
	if base.F64_gt(cg, ch)|base.F64_lt(cg, ch) != 1 {
		goto d
	}
D:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aj
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = e2
	if 1 < uint64(aj+-1) {
		goto aw
	}
	ci = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	cj = float64(0)
	if base.F64_gt(ci, cj)|base.F64_lt(ci, cj) != 1 {
		goto e
	}
E:
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = g
	if d != 0 {
		goto ax
	}
	A = 0
ay:
	if A == 0 {
		goto F
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[57])))
	if int32(uint32(V)>>16) != A {
		goto F
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	c1 = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	a0 = c + c1
	a1 = V & 65535
	a2 = 3
	a3 = a1 << (uint(a2) % 32)
	g5 = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	*(*float64)(unsafe.Add(a, uint32(a0+a3+V&65528)+8)) = g5
	*(*uint8)(unsafe.Add(a, uint32(a0+a1+a3&524224))) = uint8(bH)
	if uint32(base.I32_wrap_i64(bH)) < uint32(a2) {
		goto G
	}
	Fn10056(m, d)
	a = m.M
G:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fe
	Fn7309(m, b+1776, l1, b+944, b+928)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+1848))
	if a4 == 81 {
		goto az
	}
	if a4 != 72 {
		goto aA
	}
	g6 = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	c4 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(g6))+12))
	if c4 == 0 {
		goto aB
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bI
	Fn10157(m, b+4032, b+768, 97256, 3762672)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ak
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fi
	Fn9870(m, b+4032, b+752, b+736, b+720)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fk
f:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	g8 = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	L = fQ
	as = g8
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = as
	if d != 0 {
		goto aD
	}
	B = 0
aE:
	if B == 0 {
		goto H
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[58])))
	if int32(uint32(W)>>16) != B {
		goto H
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	a5 = c + dg
	a6 = W & 65535
	a7 = 3
	a8 = a6 << (uint(a7) % 32)
	*(*float64)(unsafe.Add(a, uint32(a5+a8+W&65528)+8)) = as
	*(*uint8)(unsafe.Add(a, uint32(a5+a6+a8&524224))) = uint8(L)
	if uint32(base.I32_wrap_i64(L)) < uint32(a7) {
		goto I
	}
	Fn10056(m, d)
	a = m.M
I:
	fV = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fW
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	if bN == 0 {
		goto o
	}
	if bN != 7 {
		goto aF
	}
	g9 = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	if base.I32_trunc_sat_f64_u(g9) == 0 {
		goto o
	}
aF:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fY
	Fn10157(m, b+4032, b+560, 438040, 3762888)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bO
	ha = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = ha
	if bO&4294967167 != 67 {
		goto aG
	}
	a9 = 0
	hb = *(*float64)(unsafe.Add(a, uint32(l3)))
	fZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fZ == 7 {
		goto aH
	}
	q = a9
aI:
	if q == 0 {
		C = a9
		goto aJ
	}
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	C = dj
aJ:
	if C == 0 {
		goto J
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[59])))
	if int32(uint32(X)>>16) != C {
		goto J
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	dk = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ba = c + dk
	bb = X & 65535
	bc = 3
	bd = bb << (uint(bc) % 32)
	hc = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	*(*float64)(unsafe.Add(a, uint32(ba+bd+X&65528)+8)) = hc
	*(*uint8)(unsafe.Add(a, uint32(ba+bb+bd&524224))) = uint8(bP)
	if uint32(base.I32_wrap_i64(bP)) < uint32(bc) {
		goto K
	}
	Fn10056(m, q)
	a = m.M
K:
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = g
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = bQ
	if d != 0 {
		goto aK
	}
	D = 0
aL:
	if D == 0 {
		goto L
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[60])))
	if int32(uint32(Y)>>16) != D {
		goto L
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	be = c + dn
	bf = Y & 65535
	bg = bf << 3
	*(*int64)(unsafe.Add(a, uint32(be+bg+Y&65528)+8)) = 0
	do = 0
	*(*uint8)(unsafe.Add(a, uint32(be+bf+bg&524224))) = uint8(do)
M:
	bo = c + l1
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(bo)+576)))
	hf = *(*float64)(unsafe.Add(a, uint32(bo)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = hf
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = b1
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gB
	Fn9881(m, b+4032, b+112, b+96)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aq
	gC = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = g
	if d != 0 {
		goto aM
	}
	G = 0
aN:
	if G == 0 {
		goto N
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[61])))
	if int32(uint32(ab)>>16) != G {
		goto N
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bp = c + dH
	bq = ab & 65535
	br = 3
	bs = bq << (uint(br) % 32)
	hg = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	*(*float64)(unsafe.Add(a, uint32(bp+bs+ab&65528)+8)) = hg
	*(*uint8)(unsafe.Add(a, uint32(bp+bq+bs&524224))) = uint8(aq)
	if uint32(base.I32_wrap_i64(aq)) < uint32(br) {
		goto O
	}
	Fn10056(m, d)
	a = m.M
O:
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = g
	b2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = b2
	if d != 0 {
		goto aO
	}
	H = 0
aP:
	if H == 0 {
		goto P
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[62])))
	if int32(uint32(ac)>>16) != H {
		goto P
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bt = c + dK
	bu = ac & 65535
	bv = bu << 3
	*(*int64)(unsafe.Add(a, uint32(bt+bv+ac&65528)+8)) = 0
	dL = 0
	*(*uint8)(unsafe.Add(a, uint32(bt+bu+bv&524224))) = uint8(dL)
aQ:
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = g
	b3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = b3
	if d != 0 {
		goto aR
	}
	I = 0
aS:
	if I == 0 {
		goto Q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[63])))
	if int32(uint32(ad)>>16) != I {
		goto Q
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bw = c + dO
	bx = ad & 65535
	by = bx << 3
	*(*int64)(unsafe.Add(a, uint32(bw+by+ad&65528)+8)) = 0
	dP = 0
	*(*uint8)(unsafe.Add(a, uint32(bw+bx+by&524224))) = uint8(dP)
R:
	gR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gS
	goto p
g:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = K
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = K
	Fn9106(m, b+4032, b+816, b+800, b+784)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fP
	goto f
ab:
	Fn10017(m, 42, 96824)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	k = base.I32_trunc_sat_f64_u(gW)
	goto ad
q:
	eq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = et
	Fn9166(m, b+4032, b+1248, 312776, b+1232, 3761952, 1)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto r
af:
	l = base.I32_trunc_sat_f64_u(gX)
	goto ag
s:
	ev = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ey
	Fn9166(m, b+4032, b+1216, 182856, b+1200, 3762024, 1)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto t
c:
	aE = 0
	aF = Fn10106(m, aE, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+aF))) = aE
	s = 72
	O = base.F64_convert_i32_u(aF)
	goto u
ai:
	if r == 0 {
		goto c
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eA
	cJ = Fn10003(m, b+1184)
	a = m.M
	if cJ != 0 {
		s = r
		O = t
		goto u
	}
	goto c
aj:
	d = base.I32_trunc_sat_f64_u(g)
	goto ak
v:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eE
	Fn9166(m, b+4032, b+1168, 261248, b+1152, 3762096, 1)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto w
am:
	n = base.I32_trunc_sat_f64_u(gY)
	goto an
x:
	eI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eL
	Fn9166(m, b+4032, b+1136, 437960, b+1120, 3762168, 1)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto y
ap:
	o = base.I32_trunc_sat_f64_u(g0)
	goto aq
z:
	eN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eQ
	Fn9166(m, b+4032, b+1104, 437744, b+1088, 3762240, 1)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto A
as:
	p = base.I32_trunc_sat_f64_u(g2)
	goto at
B:
	eS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eV
	Fn9166(m, b+4032, b+1072, 437976, b+1056, 3762312, 1)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto C
d:
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = e1
	Fn10157(m, b+4032, b+1008, 438016, 3762456)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bE
	goto D
av:
	if ai == 0 {
		goto d
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eZ
	cX = Fn10003(m, b+1024)
	a = m.M
	if cX != 0 {
		goto D
	}
	goto d
e:
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bG
	goto E
aw:
	if aj == 0 {
		goto e
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = e4
	cZ = Fn10003(m, b+992)
	a = m.M
	if cZ != 0 {
		goto E
	}
	goto e
ax:
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	A = c0
	goto ay
F:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = e8
	Fn9166(m, b+4032, b+976, 438000, b+960, 3762528, 1)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto G
aA:
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fC
	Fn10157(m, b+1744, b+656, 97256, 6216648)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fI
	Fn9870(m, b+4032, b+640, b+624, b+608)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	g7 = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	L = fJ
	as = g7
	goto aC
az:
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fs
	Fn8778(m, b+1712, b+912)
	a = m.M
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	if 1 < uint64(bK+-1) {
		goto aT
	}
	ck = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	cl = float64(0)
	if base.F64_gt(ck, cl)|base.F64_lt(ck, cl) == 1 {
		goto S
	}
	goto g
aB:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = J
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = J
	Fn8733(m, b+4032, b+704, b+688, b+672)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fq
	goto f
S:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bL
	Fn10157(m, b+4032, b+880, 97256, 3762744)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = am
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fy
	Fn9870(m, b+4032, b+864, b+848, b+832)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fA
	goto f
aT:
	if bK == 0 {
		goto g
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fu
	c8 = Fn10003(m, b+896)
	a = m.M
	if c8 == 0 {
		goto g
	}
	goto S
aD:
	df = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	B = df
	goto aE
H:
	fR = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fU
	Fn9166(m, b+4032, b+592, 437760, b+576, 3762816, 1)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto I
L:
	gx = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gA
	Fn9166(m, b+4032, b+144, 437928, b+128, 3763032, 1)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto M
aG:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f5
	Fn8719(m, b+4032, b+544)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	hd = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	if base.F64_eq(hd, float64(0)) != 0 {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = g
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = bR
	if d != 0 {
		goto aV
	}
	E = 0
aW:
	if E == 0 {
		goto T
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[64])))
	if int32(uint32(Z)>>16) != E {
		goto T
	}
	dr = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bh = c + dr
	bi = Z & 65535
	bj = bi << 3
	*(*int64)(unsafe.Add(a, uint32(bh+bj+Z&65528)+8)) = 0
	ds = 0
	*(*uint8)(unsafe.Add(a, uint32(bh+bi+bj&524224))) = uint8(ds)
aX:
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gd
	Fn7310(m, b+4032, l1, b+240, b+224)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = ao
	cm = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = g
	if d != 0 {
		goto aY
	}
	F = 0
aZ:
	if F == 0 {
		goto U
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[65])))
	if int32(uint32(aa)>>16) != F {
		goto U
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bk = c + dw
	bl = aa & 65535
	bm = 3
	bn = bl << (uint(bm) % 32)
	*(*float64)(unsafe.Add(a, uint32(bk+bn+aa&65528)+8)) = cm
	*(*uint8)(unsafe.Add(a, uint32(bk+bl+bn&524224))) = uint8(ao)
	if uint32(base.I32_wrap_i64(ao)) < uint32(bm) {
		goto V
	}
	Fn10056(m, d)
	a = m.M
V:
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = gj
	goto M
aH:
	q = base.I32_trunc_sat_f64_u(hb)
	goto aI
J:
	f0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f3
	Fn9166(m, b+4032, b+176, 437944, b+160, 3762960, 1)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto K
aK:
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	D = dm
	goto aL
aU:
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gl
	Fn10157(m, b+4032, b+528, 438912, 3763392)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = at
	if 1 < uint64(ap+-1) {
		goto a0
	}
	cn = float64(0)
	if base.F64_gt(at, cn)|base.F64_lt(at, cn) != 1 {
		goto h
	}
	goto n
aV:
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	E = dq
	goto aW
T:
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f9
	Fn9166(m, b+4032, b+272, 437944, b+256, 3763104, 1)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto aX
aY:
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	F = dv
	goto aZ
U:
	ge = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gh
	Fn9166(m, b+4032, b+208, 437928, b+192, 3763320, 1)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto V
h:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = h
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	Fn8818(m, b+4032, b+416, b+400, b+384)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	he = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	bS = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = bS
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = he
	if bS&4294967167 != 67 {
		goto a1
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = gs
a2:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bU
	bV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = 4691289698205696000
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bV
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = i
	Fn10143(m, b+4032, 3, b+1536)
	a = m.M
	bW = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bX
	bY = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bY
	bZ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = i
	b0 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	Fn9118(m, b+1520, b+352, b+336, b+320, b+304)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gw
	Fn10015(m, b+288)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	if ap == 0 {
		goto h
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gn
	dz = Fn10003(m, b+512)
	a = m.M
	if dz != 0 {
		goto n
	}
	goto h
a1:
	gt = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gu
	Fn9072(m, b+4016, b+368)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto a2
aM:
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	G = dG
	goto aN
N:
	gD = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gG
	Fn9166(m, b+4032, b+80, 438336, b+64, 3763464, 1)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto O
aO:
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	H = dJ
	goto aP
P:
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gM
	Fn9166(m, b+4032, b+48, 437912, b+32, 3763536, 1)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto aQ
aR:
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	I = dN
	goto aS
Q:
	gN = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b))) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gQ
	Fn9166(m, b+4032, b+16, 437816, b, 3763608, 1)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto R
	goto R
}
func Fn7841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var cX, b, cY, cZ, c0, c1, c2, c3, c4, c, g, c5, c6, c7, c8, av int32
	var aw, ax, c9, ay, az, aA, aB, l, da, o, T, db, aC, aD, aE, aF int32
	var dc, aG, p, dd, q, U, de, aH, aI, aJ, df, dg, aK, r, dh, s int32
	var V, di, aL, aM, aN, dj, dk, dl, aO, aP, aQ, aR, t, dm, u, W int32
	var dn, aS, aT, aU, do, dp, dq, dr, aV, aW, aX, aY, v, ds, w, X int32
	var dt, aZ, a0, a1, du, dv, dw, dx, a2, dy, dz, dA, dB, a3, dC, dD int32
	var dE, a4, x, dF, y, Y, dG, a5, a6, a7, dH, dI, a8, z, dJ, A int32
	var Z, dK, a9, ba, bb, dL, dM, bc, B, dN, C, aa, dO, bd, be, bf int32
	var dP, dQ, bg, D, dR, E, ab, dS, bh, bi, bj, dT, dU, bk, F, dV int32
	var G, ac, dW, bl, bm, bn, dX, dY, bo, H, dZ, I, ad, d0, bp, bq int32
	var br, d1, d2, d3, bs, J, d4, K, ae, d5, bt, bu, bv, d6, d7, d8 int32
	var d9, bw, af, ea, eb, ec, ed, ee, ef, eg, eh, bx, L, ei, N, ag int32
	var ej, by, bz, bA, ek, el, bB, O, em, P, ah, en, bC, bD, bE, eo int32
	var ep, eq, bF, Q, er, R, ai, es, bG, bH, bI, et, eu, ev int32
	var f, bJ, bK, ew, ex, bL, ey, ez, eA, bM, bN, eB, eC, eD, eE, eF int64
	var eG, eH, eI, eJ, S, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU int64
	var aj, ak, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, n, bO, bP, bQ int64
	var bR, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, bS, bT, ff, fg, bU int64
	var fh, fi, bV, fj, fk, fl, fm, fn, fo, fp, fq, al, am, fr, fs, ft int64
	var fu, fv, fw, bW, fx, fy, fz, fA, fB, fC, fD, fE, fF, d, fG, fH int64
	var fI, fJ, fK, fL, fM, fN, bX, bY, fO, fP, bZ, fQ, fR, fS, fT, b0 int64
	var b1, fU, fV, b2, fW, fX, fY, fZ, b3, b4, f0, f1, b5, f2, f3, f4 int64
	var f5, b6, b7, f6, f7, b8, f8, f9, ga, gb, b9, ca, gc, gd, cb, ge int64
	var gf, gg, gh, cc, cd, gi, gj, ce, cf, gk, gl, cg, gm, gn, gp, gq int64
	var ch, ci, gr, gs, gt, gu, cj, gv, ck, cl, an, gw, cm, gx, gy, gz int64
	var gA, gB, gC, gD, gE, cn, gF, gG, co, gH, gI, cp, cq, gJ, gK, gL int64
	var gM, cr, gN, cs, ct, cu, cv, gO, gP, gQ, gR, gS, gT, cw, cx, gU int64
	var gV, gW, gX, gY, gZ, g0, g1, cy, cz, g2, g3, g4, g5, g6, g7, g8 int64
	var g9, ha, hb, hc, cA int64
	var hd, he, h, cB, ao, cC, i, cD, ap, cE, aq, hf, hg, hh, hi, hj float64
	var hk, j, cF, ar, cG, cH, as, cI, hl, hm, hn, k, cJ, at, cK, cL float64
	var au, cM, ho, hp, cN, cO, hq, e, hr, hs, cP, ht, hu, cQ, hv, hw float64
	var cR, hx, hy, cS, hz, hA, cT, hB, hC, cU, hD, hE, hF, cV, cW, hG float64
	var hH, hI, hJ, hK, hL float64
	_ = dC
	cX = m.G0
	b = cX - 3728
	m.G0 = b
	if 33030144 <= uint32(b+1632) {
		goto t
	}
	cY = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(cY-(b+1632)) < 131073 {
		goto t
	}
	Fn8678(m, b+1632)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
t:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = f
	c0 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if c0 != 0 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
Y:
	c1 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if c1 != 0 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
Z:
	c2 = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if c2 != 0 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l6))) = 0
aa:
	c3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c3 == 0 {
		goto ab
	}
	bJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bJ
	bK = 4691375460112662528
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bK
	ew = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bJ
	Fn9303(m, b+1600, b+1312, b+1296, 1230706525)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	g = c + l1
	hd = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = hd
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(l1)
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bL
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ey
	Fn10157(m, b+1520, b+1280, 442360, 6226224)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eA
	Fn10157(m, b+1504, b+1264, 449784, 6226296)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if base.I32_wrap_i64(bM) == 4 {
		goto ac
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	if bN&4294967295 != 4 {
		goto ad
	}
ac:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eE
	Fn9070(m, b+3712, 6, b+1216, b+1200)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	he = *(*float64)(unsafe.Add(a, uint32(b)+3712))
	S = eF
	aq = he
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = aq
	aB = 0
	hf = *(*float64)(unsafe.Add(a, uint32(l2)))
	eK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eK == 7 {
		goto af
	}
	l = aB
ag:
	if l == 0 {
		o = aB
		goto ah
	}
	da = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	o = da
ah:
	if o == 0 {
		goto u
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[66])))
	if int32(uint32(T)>>16) != o {
		goto u
	}
	db = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	aC = c + db
	aD = T & 65535
	aE = 3
	aF = aD << (uint(aE) % 32)
	*(*float64)(unsafe.Add(a, uint32(aC+aF+T&65528)+8)) = aq
	*(*uint8)(unsafe.Add(a, uint32(aC+aD+aF&524224))) = uint8(S)
	if uint32(base.I32_wrap_i64(S)) < uint32(aE) {
		goto v
	}
	Fn10056(m, l)
	a = m.M
v:
	eP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = eQ
	aG = 0
	hg = *(*float64)(unsafe.Add(a, uint32(l2)))
	eR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eR == 7 {
		goto ai
	}
	p = aG
aj:
	if p == 0 {
		q = aG
		goto ak
	}
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = dd
ak:
	if q == 0 {
		goto w
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[67])))
	if int32(uint32(U)>>16) != q {
		goto w
	}
	de = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	aH = c + de
	aI = U & 65535
	aJ = aI << 3
	eS = int64(*(*uint8)(unsafe.Add(a, uint32(aH+aI+aJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = eS
	hh = *(*float64)(unsafe.Add(a, uint32(aH+aJ+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = hh
al:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ak
	eV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e0
	Fn9876(m, b+3712, b+1136, b+1120, b+1104, b+1088)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	aK = 0
	hi = *(*float64)(unsafe.Add(a, uint32(l2)))
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e1 == 7 {
		goto am
	}
	r = aK
an:
	if r == 0 {
		s = aK
		goto ao
	}
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = dh
ao:
	if s == 0 {
		goto x
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[68])))
	if int32(uint32(V)>>16) != s {
		goto x
	}
	di = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aL = c + di
	aM = V & 65535
	aN = aM << 3
	e2 = int64(*(*uint8)(unsafe.Add(a, uint32(aL+aM+aN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = e2
	hj = *(*float64)(unsafe.Add(a, uint32(aL+aN+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = hj
ap:
	n = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = n
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = n
	bP = n & 4294967295
	if bP != 4 {
		goto aq
	}
	bQ = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bQ
	bR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bR
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bR
	Fn9070(m, b+3712, 6, b+1040, b+1024)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = e8
	hk = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	as = hk
ar:
	cI = float64(0)
	if base.F64_gt(as, cI)|base.F64_lt(as, cI) != 1 {
		goto as
	}
	aR = 0
	hl = *(*float64)(unsafe.Add(a, uint32(l2)))
	fb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fb == 7 {
		goto at
	}
	t = aR
au:
	if t == 0 {
		u = aR
		goto av
	}
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = dm
av:
	if u == 0 {
		goto y
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[69])))
	if int32(uint32(W)>>16) != u {
		goto y
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aS = c + dn
	aT = W & 65535
	aU = aT << 3
	fc = int64(*(*uint8)(unsafe.Add(a, uint32(aS+aT+aU&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = fc
	hm = *(*float64)(unsafe.Add(a, uint32(aS+aU+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = hm
aw:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bS
	ff = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fg
	Fn9881(m, b+3712, b+992, b+976)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
as:
	if bP != 4 {
		goto ax
	}
	bU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bU
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fi
	bV = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bU
	Fn9070(m, b+1616, 6, b+944, b+928)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	hn = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	au = hn
ay:
	cM = float64(0)
	if base.F64_gt(au, cM)|base.F64_lt(au, cM) != 1 {
		goto az
	}
	fl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fm
	aY = 0
	ho = *(*float64)(unsafe.Add(a, uint32(l2)))
	fn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fn == 7 {
		goto aA
	}
	v = aY
aB:
	if v == 0 {
		w = aY
		goto aC
	}
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = ds
aC:
	if w == 0 {
		goto z
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[70])))
	if int32(uint32(X)>>16) != w {
		goto z
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aZ = c + dt
	a0 = X & 65535
	a1 = a0 << 3
	fo = int64(*(*uint8)(unsafe.Add(a, uint32(aZ+a0+a1&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = fo
	hp = *(*float64)(unsafe.Add(a, uint32(aZ+a1+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = hp
aD:
	al = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = am
	fr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fw
	Fn9876(m, b+3712, b+896, b+880, b+864, b+848)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
az:
	bW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(bW+-1) {
		goto aE
	}
	cN = *(*float64)(unsafe.Add(a, uint32(l6)))
	cO = float64(0)
	if base.F64_gt(cN, cO)|base.F64_lt(cN, cO) == 1 {
		goto A
	}
d:
	gW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gX
	bB = 0
	hJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	gY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gY == 7 {
		goto aF
	}
	O = bB
aG:
	if O == 0 {
		P = bB
		goto aH
	}
	em = int32(*(*uint16)(unsafe.Add(a, uint32(c+O)+6)))
	P = em
aH:
	if P == 0 {
		goto B
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+P<<2&28)+uint32(_consts[71])))
	if int32(uint32(ah)>>16) != P {
		goto B
	}
	en = *(*int32)(unsafe.Add(a, uint32(c+O)+12))
	bC = c + en
	bD = ah & 65535
	bE = bD << 3
	gZ = int64(*(*uint8)(unsafe.Add(a, uint32(bC+bD+bE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = gZ
	hK = *(*float64)(unsafe.Add(a, uint32(bC+bE+ah&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = hK
aI:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cz
	g2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g7
	Fn9876(m, b+3712, b+80, b+64, b+48, b+32)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eq == 0 {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = 0
	bF = 0
	hL = *(*float64)(unsafe.Add(a, uint32(l2)))
	g8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if g8 == 7 {
		goto aK
	}
	Q = bF
aL:
	if Q == 0 {
		R = bF
		goto aM
	}
	er = int32(*(*uint16)(unsafe.Add(a, uint32(c+Q)+6)))
	R = er
aM:
	if R == 0 {
		goto C
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+R<<2&28)+uint32(_consts[72])))
	if int32(uint32(ai)>>16) != R {
		goto C
	}
	es = *(*int32)(unsafe.Add(a, uint32(c+Q)+12))
	bG = c + es
	bH = ai & 65535
	bI = bH << 3
	*(*int64)(unsafe.Add(a, uint32(bG+bI+ai&65528)+8)) = 0
	et = 2
	*(*uint8)(unsafe.Add(a, uint32(bG+bH+bI&524224))) = uint8(et)
D:
	cA = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cA
	*(*int64)(unsafe.Add(a, uint32(l0))) = cA
	m.G0 = b + 3728
	return
a:
	return
b:
	bx = 0
	hH = *(*float64)(unsafe.Add(a, uint32(l2)))
	gQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gQ == 7 {
		goto aN
	}
	L = bx
aO:
	if L == 0 {
		N = bx
		goto aP
	}
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(c+L)+6)))
	N = ei
aP:
	if N == 0 {
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+N<<2&28)+uint32(_consts[73])))
	if int32(uint32(ag)>>16) != N {
		goto E
	}
	ej = *(*int32)(unsafe.Add(a, uint32(c+L)+12))
	by = c + ej
	bz = ag & 65535
	bA = bz << 3
	gR = int64(*(*uint8)(unsafe.Add(a, uint32(by+bz+bA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = gR
	hI = *(*float64)(unsafe.Add(a, uint32(by+bA+ag&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = hI
aQ:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cw
	gU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gV
	Fn9881(m, b+3712, b+128, b+112)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto d
c:
	cn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cn
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gG
	co = 4631670741773844480
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cn
	ec = Fn10154(m, b+288, b+272)
	a = m.M
	if ec == 0 {
		goto d
	}
	gH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gI
	Fn10155(m, b+3712, b+256, 442024, 4002288, 1)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cp
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gK
	Fn9881(m, b+3712, b+240, b+224)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gM
	hG = *(*float64)(unsafe.Add(a, uint32(g)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = hG
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(g)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cr
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gN
	Fn10157(m, b+3712, b+208, 441296, 4002360)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cs
	Fn10157(m, b+3712, b+192, 441352, 4002432)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cv
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cu
	eh = Fn10154(m, b+176, b+160)
	a = m.M
	if eh == 0 {
		goto d
	}
	goto b
g:
	bs = 0
	hD = *(*float64)(unsafe.Add(a, uint32(l2)))
	gm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gm == 7 {
		goto aR
	}
	J = bs
aS:
	if J == 0 {
		K = bs
		goto aT
	}
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = d4
aT:
	if K == 0 {
		goto F
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[74])))
	if int32(uint32(ae)>>16) != K {
		goto F
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	bt = c + d5
	bu = ae & 65535
	bv = bu << 3
	gn = int64(*(*uint8)(unsafe.Add(a, uint32(bt+bu+bv&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = gn
	hE = *(*float64)(unsafe.Add(a, uint32(bt+bv+ae&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = hE
aU:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ch
	gr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gs
	Fn9881(m, b+3712, b+416, b+400)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gu
	hF = *(*float64)(unsafe.Add(a, uint32(g)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = hF
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(g)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cj
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gv
	Fn10157(m, b+3712, b+384, 441296, 4002144)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ck
	Fn10157(m, b+3712, b+368, 441376, 4002216)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = an
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = gw
	cV = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	cW = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if cm != 1 {
		goto aV
	}
	if an != 1 {
		goto c
	}
	if base.F64_ne(cV, cW) != 0 {
		goto c
	}
	goto b
h:
	cf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cf
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gl
	cg = 4633922541587529728
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cf
	d3 = Fn10154(m, b+464, b+448)
	a = m.M
	if d3 == 0 {
		goto c
	}
	goto g
i:
	if base.I32_wrap_i64(d) != 1 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(e) == 61 {
		goto g
	}
	goto h
G:
	if base.F64_ne(e, float64(61)) != 0 {
		goto h
	}
	goto g
H:
	bo = 0
	hB = *(*float64)(unsafe.Add(a, uint32(l2)))
	ge = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ge == 7 {
		goto aW
	}
	H = bo
aX:
	if H == 0 {
		I = bo
		goto aY
	}
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = dZ
aY:
	if I == 0 {
		goto I
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[75])))
	if int32(uint32(ad)>>16) != I {
		goto I
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	bp = c + d0
	bq = ad & 65535
	br = bq << 3
	gf = int64(*(*uint8)(unsafe.Add(a, uint32(bp+bq+br&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = gf
	hC = *(*float64)(unsafe.Add(a, uint32(bp+br+ad&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = hC
aZ:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cc
	gi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gj
	Fn9881(m, b+1360, b+496, b+480)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if ce != 1 {
		goto a0
	}
	if base.F64_ne(cU, float64(60)) != 0 {
		goto j
	}
	goto b
k:
	if base.I32_wrap_i64(d) != 1 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(e) != 60 {
		goto i
	}
	goto H
J:
	if base.F64_eq(e, float64(60)) != 0 {
		goto H
	}
	goto G
K:
	bk = 0
	hz = *(*float64)(unsafe.Add(a, uint32(l2)))
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f8 == 7 {
		goto a1
	}
	F = bk
a2:
	if F == 0 {
		G = bk
		goto a3
	}
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = dV
a3:
	if G == 0 {
		goto L
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[76])))
	if int32(uint32(ac)>>16) != G {
		goto L
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	bl = c + dW
	bm = ac & 65535
	bn = bm << 3
	f9 = int64(*(*uint8)(unsafe.Add(a, uint32(bl+bm+bn&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = f9
	hA = *(*float64)(unsafe.Add(a, uint32(bl+bn+ac&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = hA
a4:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b9
	gc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gd
	Fn9881(m, b+1376, b+544, b+528)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	if cb != 1 {
		goto a5
	}
	if base.F64_ne(cT, float64(37)) != 0 {
		goto l
	}
	goto b
m:
	if base.I32_wrap_i64(d) != 1 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(e) != 37 {
		goto k
	}
	goto K
M:
	if base.F64_eq(e, float64(37)) != 0 {
		goto K
	}
	goto J
N:
	bg = 0
	hx = *(*float64)(unsafe.Add(a, uint32(l2)))
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f2 == 7 {
		goto a6
	}
	D = bg
a7:
	if D == 0 {
		E = bg
		goto a8
	}
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = dR
a8:
	if E == 0 {
		goto O
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[77])))
	if int32(uint32(ab)>>16) != E {
		goto O
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	bh = c + dS
	bi = ab & 65535
	bj = bi << 3
	f3 = int64(*(*uint8)(unsafe.Add(a, uint32(bh+bi+bj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = f3
	hy = *(*float64)(unsafe.Add(a, uint32(bh+bj+ab&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = hy
a9:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b6
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f7
	Fn9881(m, b+1392, b+592, b+576)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if b8 != 1 {
		goto ba
	}
	if base.F64_ne(cS, float64(94)) != 0 {
		goto n
	}
	goto b
o:
	if base.I32_wrap_i64(d) != 1 {
		goto m
	}
	if base.I32_trunc_sat_f64_u(e) != 94 {
		goto m
	}
	goto N
P:
	if base.F64_eq(e, float64(94)) != 0 {
		goto N
	}
	goto M
Q:
	bc = 0
	hv = *(*float64)(unsafe.Add(a, uint32(l2)))
	fW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fW == 7 {
		goto bb
	}
	B = bc
bc:
	if B == 0 {
		C = bc
		goto bd
	}
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = dN
bd:
	if C == 0 {
		goto R
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[78])))
	if int32(uint32(aa)>>16) != C {
		goto R
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	bd = c + dO
	be = aa & 65535
	bf = be << 3
	fX = int64(*(*uint8)(unsafe.Add(a, uint32(bd+be+bf&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = fX
	hw = *(*float64)(unsafe.Add(a, uint32(bd+bf+aa&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = hw
be:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b3
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f1
	Fn9881(m, b+1408, b+640, b+624)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	cR = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if b5 != 1 {
		goto bf
	}
	if base.F64_ne(cR, float64(45)) != 0 {
		goto p
	}
	goto b
q:
	if base.I32_wrap_i64(d) != 1 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(e) != 45 {
		goto o
	}
	goto Q
S:
	if base.F64_eq(e, float64(45)) != 0 {
		goto Q
	}
	goto P
T:
	a8 = 0
	ht = *(*float64)(unsafe.Add(a, uint32(l2)))
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fQ == 7 {
		goto bg
	}
	z = a8
bh:
	if z == 0 {
		A = a8
		goto bi
	}
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = dJ
bi:
	if A == 0 {
		goto U
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[79])))
	if int32(uint32(Z)>>16) != A {
		goto U
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	a9 = c + dK
	ba = Z & 65535
	bb = ba << 3
	fR = int64(*(*uint8)(unsafe.Add(a, uint32(a9+ba+bb&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = fR
	hu = *(*float64)(unsafe.Add(a, uint32(a9+bb+Z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = hu
bj:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b0
	fU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fV
	Fn9881(m, b+1424, b+688, b+672)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	if b2 != 1 {
		goto bk
	}
	if base.F64_ne(cQ, float64(43)) != 0 {
		goto r
	}
	goto b
s:
	if base.I32_wrap_i64(d) != 1 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(e) != 43 {
		goto q
	}
	goto T
e:
	if d != 1 {
		goto s
	}
	if base.F64_eq(e, float64(43)) != 0 {
		goto T
	}
	goto S
f:
	a4 = 0
	hr = *(*float64)(unsafe.Add(a, uint32(l2)))
	fK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fK == 7 {
		goto bl
	}
	x = a4
bm:
	if x == 0 {
		y = a4
		goto bn
	}
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = dF
bn:
	if y == 0 {
		goto V
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[80])))
	if int32(uint32(Y)>>16) != y {
		goto V
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	a5 = c + dG
	a6 = Y & 65535
	a7 = a6 << 3
	fL = int64(*(*uint8)(unsafe.Add(a, uint32(a5+a6+a7&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = fL
	hs = *(*float64)(unsafe.Add(a, uint32(a5+a7+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = hs
bo:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bX
	fO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fP
	Fn9881(m, b+1440, b+736, b+720)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	if bZ != 1 {
		goto bp
	}
	if base.F64_ne(cP, float64(33)) != 0 {
		goto e
	}
	goto b
bq:
	if base.F64_ne(e, float64(61)) != 0 {
		goto e
	}
	goto f
ab:
	Fn10017(m, 42, 96824)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	if bM == 1 {
		av = b + 1600
		goto br
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eH
	Fn9067(m, b+3712, b+1248)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	av = b + 3712
br:
	h = *(*float64)(unsafe.Add(a, uint32(av)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto bs
	}
	ax = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
bt:
	if bN == 1 {
		ay = b + 1504
		goto bu
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eJ
	Fn9067(m, b+3680, b+1232)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	ay = b + 3680
bu:
	i = *(*float64)(unsafe.Add(a, uint32(ay)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto bv
	}
	aA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
bw:
	S = 1
	aq = base.F64_convert_i32_s(aA & ax)
	goto ae
bs:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		aw = 0
		goto bx
	}
	cB = float64(4.294967296e+09)
	ao = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), cB)), h)
	if base.F64_lt(ao, float64(0)) != 0 {
		goto by
	}
	cC = ao
bz:
	aw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cC))
bx:
	ax = aw
	goto bt
by:
	cC = base.F64_add(ao, cB)
	goto bz
bv:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		az = 0
		goto bA
	}
	cD = float64(4.294967296e+09)
	ap = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), cD)), i)
	if base.F64_lt(ap, float64(0)) != 0 {
		goto bB
	}
	cE = ap
bC:
	az = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cE))
bA:
	aA = az
	goto bw
bB:
	cE = base.F64_add(ap, cD)
	goto bC
af:
	l = base.I32_trunc_sat_f64_u(hf)
	goto ag
u:
	eL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eO
	Fn9166(m, b+3712, b+1184, 444232, b+1168, 4001280, 1)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto v
ai:
	p = base.I32_trunc_sat_f64_u(hg)
	goto aj
w:
	eT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eU
	Fn9162(m, b+3712, b+1152, 451144, 4001352)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto al
am:
	r = base.I32_trunc_sat_f64_u(hi)
	goto an
x:
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = e4
	Fn9162(m, b+3712, b+1072, 450824, 4001424)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto ap
aq:
	if n == 1 {
		aO = b + 1568
		goto bD
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fa
	Fn9067(m, b+3712, b+1056)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	aO = b + 3712
bD:
	j = *(*float64)(unsafe.Add(a, uint32(aO)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto bE
	}
	aQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
bF:
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 1
	cH = base.F64_convert_i32_u(aQ & 32)
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = cH
	as = cH
	goto ar
bE:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		aP = 0
		goto bG
	}
	cF = float64(4.294967296e+09)
	ar = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), cF)), j)
	if base.F64_lt(ar, float64(0)) != 0 {
		goto bH
	}
	cG = ar
bI:
	aP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cG))
bG:
	aQ = aP
	goto bF
bH:
	cG = base.F64_add(ar, cF)
	goto bI
at:
	t = base.I32_trunc_sat_f64_u(hl)
	goto au
y:
	fd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fe
	Fn9162(m, b+3712, b+1008, 451088, 4001496)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto aw
ax:
	if n == 1 {
		aV = b + 1568
		goto bJ
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fk
	Fn9067(m, b+3712, b+960)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	aV = b + 3712
bJ:
	k = *(*float64)(unsafe.Add(a, uint32(aV)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto bK
	}
	aX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
bL:
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 1
	cL = base.F64_convert_i32_u(aX & 1)
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = cL
	au = cL
	goto ay
bK:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		aW = 0
		goto bM
	}
	cJ = float64(4.294967296e+09)
	at = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), cJ)), k)
	if base.F64_lt(at, float64(0)) != 0 {
		goto bN
	}
	cK = at
bO:
	aW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cK))
bM:
	aX = aW
	goto bL
bN:
	cK = base.F64_add(at, cJ)
	goto bO
aA:
	v = base.I32_trunc_sat_f64_u(ho)
	goto aB
z:
	fp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fq
	Fn9162(m, b+3712, b+912, 451176, 4001568)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto aD
A:
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = 0
	dx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dx != 195 {
		goto W
	}
	hq = *(*float64)(unsafe.Add(a, uint32(l3)))
	a2 = c + base.I32_trunc_sat_f64_u(hq)
	dy = *(*int32)(unsafe.Add(a, uint32(a2)))
	if dy < 1 {
		goto W
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(dz)
bP:
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fF
	d = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = d
	e = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	if d != 1 {
		goto bQ
	}
	if base.F64_ne(e, float64(45)) != 0 {
		goto bq
	}
	fG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fH
	dB = Fn10129(m, b+768, 127392, 2)
	a = m.M
	if dB != 0 {
		goto f
	}
	if base.F64_eq(e, float64(61)) != 0 {
		goto f
	}
	goto e
aE:
	if bW == 0 {
		goto d
	}
	fx = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fy
	dw = Fn10003(m, b+832)
	a = m.M
	if dw == 0 {
		goto d
	}
	goto A
W:
	fz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fC
	Fn9869(m, b+3712, b+816, b+800)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fE
	goto bP
bQ:
	a3 = base.I32_trunc_sat_f64_u(e)
	dC = base.B2i32(base.I32_wrap_i64(d) != 1)
	if base.I32_wrap_i64(d) != 1 {
		goto X
	}
	if a3 != 45 {
		goto X
	}
	fI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fJ
	dD = Fn10129(m, b+784, 127392, 2)
	a = m.M
	if dD != 0 {
		goto f
	}
X:
	if base.I32_wrap_i64(d) != 1 {
		goto s
	}
	if a3 != 61 {
		goto s
	}
	goto f
bl:
	x = base.I32_trunc_sat_f64_u(hr)
	goto bm
V:
	fM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fN
	Fn9162(m, b+3712, b+752, 442024, 4001640)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto bo
bp:
	if base.I32_wrap_i64(bZ) != 1 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(cP) == 33 {
		goto b
	}
	goto e
bg:
	z = base.I32_trunc_sat_f64_u(ht)
	goto bh
U:
	fS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fT
	Fn9162(m, b+3712, b+704, 442024, 4001712)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto bj
r:
	if d != 1 {
		goto q
	}
	goto S
bk:
	if base.I32_wrap_i64(b2) != 1 {
		goto r
	}
	if base.I32_trunc_sat_f64_u(cQ) == 43 {
		goto b
	}
	goto r
bb:
	B = base.I32_trunc_sat_f64_u(hv)
	goto bc
R:
	fY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fZ
	Fn9162(m, b+3712, b+656, 442024, 4001784)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto be
p:
	if d != 1 {
		goto o
	}
	goto P
bf:
	if base.I32_wrap_i64(b5) != 1 {
		goto p
	}
	if base.I32_trunc_sat_f64_u(cR) == 45 {
		goto b
	}
	goto p
a6:
	D = base.I32_trunc_sat_f64_u(hx)
	goto a7
O:
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f5
	Fn9162(m, b+3712, b+608, 442024, 4001856)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto a9
n:
	if d != 1 {
		goto m
	}
	goto M
ba:
	if base.I32_wrap_i64(b8) != 1 {
		goto n
	}
	if base.I32_trunc_sat_f64_u(cS) == 94 {
		goto b
	}
	goto n
a1:
	F = base.I32_trunc_sat_f64_u(hz)
	goto a2
L:
	ga = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gb
	Fn9162(m, b+3712, b+560, 442024, 4001928)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto a4
l:
	if d != 1 {
		goto k
	}
	goto J
a5:
	if base.I32_wrap_i64(cb) != 1 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(cT) == 37 {
		goto b
	}
	goto l
aW:
	H = base.I32_trunc_sat_f64_u(hB)
	goto aX
I:
	gg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gh
	Fn9162(m, b+3712, b+512, 442024, 4002000)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto aZ
j:
	if d != 1 {
		goto i
	}
	goto G
a0:
	if base.I32_wrap_i64(ce) != 1 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(cU) == 60 {
		goto b
	}
	goto j
aR:
	J = base.I32_trunc_sat_f64_u(hD)
	goto aS
F:
	gp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gq
	Fn9162(m, b+3712, b+432, 442024, 4002072)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto aU
aV:
	bw = base.I32_wrap_i64(an)
	af = base.I32_wrap_i64(cm)
	if af&-129 != 67 {
		goto bR
	}
	if bw&-129 == 67 {
		goto bS
	}
bR:
	if af != bw {
		goto c
	}
	if af != 4 {
		goto bT
	}
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gA
	ea = Fn10146(m, b+352, b+336)
	a = m.M
	if ea != 0 {
		goto c
	}
	goto b
bS:
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gE
	eb = Fn10130(m, b+320, b+304)
	a = m.M
	if eb != 0 {
		goto b
	}
	goto c
bT:
	if base.I32_trunc_sat_f64_u(cV) != base.I32_trunc_sat_f64_u(cW) {
		goto c
	}
	goto b
aN:
	L = base.I32_trunc_sat_f64_u(hH)
	goto aO
E:
	gS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gT
	Fn9162(m, b+3712, b+144, 451128, 4002504)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto aQ
aF:
	O = base.I32_trunc_sat_f64_u(hJ)
	goto aG
B:
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g1
	Fn9162(m, b+3712, b+96, 441936, 4002576)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto aI
aJ:
	Fn10017(m, 42, 96824)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	Q = base.I32_trunc_sat_f64_u(hL)
	goto aL
C:
	g9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b))) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hc
	Fn9166(m, b+3712, b+16, 444976, b, 4002648, 1)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto D
	goto D
}
func Fn8455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var bM, a, bN, bO, p, V, d, W, X, bP, bQ, F, Y, G, Z, H int32
	var bR, aa, ab, ac, ad, I, e, ae, bS, bT, bU, J, bV, bW, bX, af int32
	var bY, bZ, b0, b1, q, h, b2, ag, b3, ah, K, b4, b5, b6, b7, ai int32
	var b8, aj, b9, ak, r, s, n, ca, al, L, cb, cc, cd, ce, cf, cg int32
	var am, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, an int32
	var t, u, ao, cv, cw, cx, cy, cz, cA, ap, aq, ar, N, as, cB, at int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, au, av, aw, O, ax, cL, ay int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int32
	var c2 int32
	var c, c3, c4, az, aA, c5, c6, c7, c8, i, c9, da, db, dc, j, aB int64
	var aC, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, aD, aE, do, aF int64
	var dp, dq, P, aG, aH, dr, ds, aI, aJ, Q, aK, dt, du, dv, v, k int64
	var R, aL, aM, dw, dx, dy, aN, aO, dz, dA, dB, aP, S, dC, aQ, dD int64
	var dE, aR, o, w, dF, dG, dH, l, aS, aT, dI, dJ, dK, dL, aU, aV int64
	var dM, dN, dO, dP, aW, aX, dQ, aY, dR, dS, dT, dU, aZ, dV, dW, a0 int64
	var dX, dY, dZ, d0, a1, a2, a3, d1, d2, a4, a5, a6, a7, d3, d4, d5 int64
	var d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, a8, a9, eg, eh, T, ei int64
	var ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ba int64
	var ey, ez, eA, eB, eC, bb, bc, eD, eE, U, eF, eG, eH, eI, bd, eJ int64
	var eK, eL, eM, eN, f, eO, eP, eQ, eR, eS, eT, eU, eV, be, bf, eW int64
	var eX, x, eY, eZ, e0, e1, e2, e3, e4, e5, e6, y, e7, e8, e9, fa int64
	var fb, fc, fd, fe, ff, fg, bg, fh, fi, fj, fk, bh, bi, fl, fm, fn int64
	var fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, z, fz, bj, bk, bl int64
	var bm, fA, fB, fC, fD, A, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN int64
	var bn, fO, fP, bo, bp, bq, br, fQ, fR, fS, fT, fU, fV, fW, fX, bs int64
	var bt, fY, fZ, f0, f1, f2, f3, B, f4, f5, f6, f7, f8, f9, ga, gb int64
	var bu, gc, gd, ge, C, bv, gf, gg, gh, gi, gj, gk, gl, D, gm, gn int64
	var gp, gq, gr, gs, gt, gu, bw, gv, gw, gx, E, bx, gy, gz, gA, gB int64
	var gC, gD, gE int64
	var gF, gG, by, bz, gH, bA, gI, gJ, gK, gL, gM, g, gN, gO, bB, bC float64
	var bD, bE, bF, gP, gQ, bG, bH, gR, bI, bJ, bK, bL float64
	bM = m.G0
	a = bM - 4544
	m.G0 = a
	if 33030144 <= uint32(a+2480) {
		goto u
	}
	bN = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(bN-(a+2480)) < 131073 {
		goto u
	}
	Fn8678(m, a+2480)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
u:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = c
	p = Fn10114(m, l2, 1)
	b = m.M
	V = 0
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	W = Fn10106(m, V, 2)
	b = m.M
	X = d + W
	*(*int32)(unsafe.Add(b, uint32(X))) = V
	*(*float64)(unsafe.Add(b, uint32(a)+2464)) = base.F64_convert_i32_u(W)
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = 72
	c3 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = c4
	Fn10157(m, a+2448, a+1584, 130624, 6126576)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	az = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = az
	gF = *(*float64)(unsafe.Add(b, uint32(a)+2448))
	aA = int64(*(*uint32)(unsafe.Add(b, uint32(a)+2456)))
	if aA == 72 {
		goto E
	}
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = c6
	Fn9115(m, a+2432, a+1568)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = c8
	Fn10116(m, a+1552)
	b = m.M
E:
	F = d + p
	Y = 0
	G = *(*int32)(unsafe.Add(b, _consts[2]))
	Z = base.I32_trunc_sat_f64_u(gF)
	H = d + Z
	bR = int32(*(*uint8)(unsafe.Add(b, _consts[81])))
	aa = a + 1888
	ab = a + 1856
	ac = a + 1968
	ad = a + 1936
	I = Y
	e = Y
v:
	if aA != 72 {
		goto F
	}
	ae = *(*int32)(unsafe.Add(b, uint32(H)))
	if ae <= e {
		goto d
	}
	if uint32(ae) <= uint32(e) {
		goto e
	}
	bS = *(*int32)(unsafe.Add(b, uint32(H)+8))
	if uint32(bS) <= uint32(e) {
		goto e
	}
	bT = *(*int32)(unsafe.Add(b, uint32(H)+4))
	i = *(*int64)(unsafe.Add(b, uint32(d+bT+e<<3)))
	if i == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(i) {
		goto G
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = i
f:
	aE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = aE
	do = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = do
	if base.I32_wrap_i64(aE) != 0 {
		goto H
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2144)) = base.F64_convert_i32_u(Z)
	aF = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aF
	dp = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = dp
	Fn9424(m, a+2400, a+1456, e)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
H:
	q = e + 1
g:
	dq = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = dq
	P = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = P
	aG = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = aG
	bA = *(*float64)(unsafe.Add(b, uint32(a)+2416))
	h = base.I32_wrap_i64(aG)
	if uint32(h+-80) < 12 {
		R = P
		goto w
	}
	aH = 0
	if h == 72 {
		v = aH
		goto h
	}
	if h == 195 {
		v = aH
		goto h
	}
	dr = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = ds
	Fn9115(m, a+4528, a+1440)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aI
	Fn10116(m, a+1424)
	b = m.M
	gI = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	ag = base.I32_trunc_sat_f64_u(gI)
	Q = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	aK = Q & 4294967295
	if aK != 0 {
		goto I
	}
	if ag == 0 {
		v = Q
		goto h
	}
I:
	dt = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = du
	Fn9207(m, a+4528, a+1392)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	gJ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	g = gJ
	o = dv
	w = Q
	r = base.B2i32(aK == 0) | base.B2i32(ag != 0)
	s = 1
i:
	*(*float64)(unsafe.Add(b, uint32(F)+8)) = g
	n = base.I32_wrap_i64(o)
	*(*uint8)(unsafe.Add(b, uint32(F)+16)) = uint8(n)
	if uint32(n) < 3 {
		goto J
	}
	Fn10056(m, p)
	b = m.M
J:
	if s == 0 {
		goto K
	}
	dF = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = dG
	Fn9207(m, a+4528, a+1232)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	gN = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	bB = gN
	am = r
	aZ = dH
L:
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = aZ
	*(*float64)(unsafe.Add(b, uint32(a)+2368)) = bB
	if w != 0 {
		goto M
	}
	if am == 0 {
		goto N
	}
M:
	Fn10117(m)
	b = m.M
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = dW
	Fn9116(m, a+4528, a+1216)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
N:
	a0 = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	if 1 < uint64(a0+-1) {
		goto O
	}
	bC = *(*float64)(unsafe.Add(b, uint32(l6)))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) != 1 {
		goto j
	}
k:
	cm = *(*int32)(unsafe.Add(b, uint32(X)+12))
	if cm == 0 {
		goto P
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = a5
	a6 = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = a6
	a7 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = a7
	Fn9303(m, a+2336, a+1136, a+1120, -378767545)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = o
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = g
	if n&-129 != 67 {
		goto Q
	}
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = d4
R:
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = ea
	Fn10157(m, a+2304, a+1088, 896072, 6126720)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	if eb&4294967167 != 67 {
		goto S
	}
	ec = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = ed
T:
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = a9
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(ad))) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(ad)+8)) = eh
	*(*int64)(unsafe.Add(b, uint32(ac))) = a9
	*(*int64)(unsafe.Add(b, uint32(ac)+8)) = a8
	T = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = 4687606746569506816
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = 4662254757212061696
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = T
	Fn10143(m, a+2272, 5, a+1920)
	b = m.M
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = en
	Fn9870(m, a+4528, a+1056, a+1040, a+1024)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = ep
b:
	if I&1 != 0 {
		goto U
	}
	cw = Fn10113(m, G+8203, p)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+2240)) = base.F64_convert_i32_u(cw)
U:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = f
	cx = *(*int32)(unsafe.Add(b, uint32(F)))
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = eR
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = f
	eS = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = eT
	Fn8455(m, a+2256, a+912, cx, a+896, a+880, a+864, a+848)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = eV
	gP = *(*float64)(unsafe.Add(b, uint32(a)+2384))
	cz = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(gP))+12))
	if cz == 0 {
		goto V
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = be
	Fn10157(m, a+2320, a+832, 111680, 6126864)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = eX
	ap = 0
	aq = Fn10106(m, ap, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+aq))) = ap
	x = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = x
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = eY
	if x == 0 {
		goto x
	}
	gQ = *(*float64)(unsafe.Add(b, uint32(a)+2288))
	ar = base.I32_trunc_sat_f64_u(gQ)
	if x != 7 {
		goto W
	}
	if ar == 0 {
		goto x
	}
W:
	N = Fn10114(m, p, 1)
	b = m.M
	as = d + N
	*(*uint8)(unsafe.Add(b, uint32(as)+16)) = uint8(n)
	*(*float64)(unsafe.Add(b, uint32(as)+8)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2272)) = base.F64_convert_i32_u(N)
	cB = Fn10113(m, G+8204, N)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+2224)) = base.F64_convert_i32_u(cB)
	at = base.I32_wrap_i64(x)
	if at == 81 {
		goto X
	}
	if at != 72 {
		goto Y
	}
	cC = *(*int32)(unsafe.Add(b, uint32(d+ar)+12))
	if cC == 0 {
		goto Z
	}
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = e0
	Fn10157(m, a+2176, a+672, 97256, 6126936)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = e6
	Fn9870(m, a+2192, a+656, a+640, a+624)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
aa:
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = fe
y:
	bL = base.F64_convert_i32_u(aq)
	*(*float64)(unsafe.Add(b, uint32(a)+1728)) = bL
	bw = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bw
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = gx
	Fn9212(m, a+4528, a+496, a+480)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1696)) = bL
	E = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = E
	bx = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = gC
	Fn9894(m, a+4528, a+464, a+448, a+432, a+416)
	b = m.M
	c2 = m.ExcPending
	if c2 == 0 {
		gD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
		*(*int64)(unsafe.Add(b, uint32(a)+2360)) = gD
		gE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
		*(*int64)(unsafe.Add(b, uint32(a)+2352)) = gE
		I = 1
		e = q
		goto v
	}
a:
	return
e:
	aD = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = aD
	goto f
d:
	df = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	if df != 0 {
		goto ab
	}
	gH = *(*float64)(unsafe.Add(b, uint32(a)+2432))
	if base.I32_trunc_sat_f64_u(gH) == 0 {
		goto ac
	}
ab:
	Fn10117(m)
	b = m.M
	dg = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = dh
	Fn9116(m, a+4528, a+1504)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
ac:
	b0 = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if b0 == 0 {
		goto ad
	}
	di = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = dl
	Fn10004(m, l0, a+1488, a+1472)
	b = m.M
ae:
	m.G0 = a + 4544
	return
F:
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = da
	Fn9207(m, a+4528, a+1536)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = dc
	gG = *(*float64)(unsafe.Add(b, uint32(a)+2432))
	J = d + base.I32_trunc_sat_f64_u(gG)
	bV = *(*int32)(unsafe.Add(b, uint32(J)))
	if uint32(bV) < 3 {
		goto l
	}
	bW = *(*int32)(unsafe.Add(b, uint32(J)+8))
	if uint32(bW) <= 2 {
		goto l
	}
	bX = *(*int32)(unsafe.Add(b, uint32(J)+4))
	j = *(*int64)(unsafe.Add(b, uint32(d+bX)+16))
	if j == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(j) {
		goto af
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = j
m:
	aC = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	if 1 < uint64(aC+-1) {
		goto ag
	}
	by = *(*float64)(unsafe.Add(b, uint32(a)+2128))
	bz = float64(0)
	if base.F64_gt(by, bz)|base.F64_lt(by, bz) != 1 {
		q = e
		goto g
	}
	goto d
G:
	if i&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto f
l:
	aB = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = aB
	goto m
af:
	if j&4398046511104 != 0 {
		af = a + 2128
		*(*int64)(unsafe.Add(b, uint32(af)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2128)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto m
ag:
	if aC == 0 {
		q = e
		goto g
	}
	dd = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = de
	bY = Fn10003(m, a+1520)
	b = m.M
	if bY == 0 {
		q = e
		goto g
	}
	goto d
ad:
	dm = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(l0))) = dn
	goto ae
c:
	S = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = S
	dC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = dC
	if base.I32_wrap_i64(S) != 0 {
		aR = S
		goto ah
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2112)) = base.F64_convert_i32_u(ah)
	aQ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aQ
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = dD
	Fn9424(m, a+2384, a+1408, 0)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	aR = dE
ah:
	ak = 0
	gM = *(*float64)(unsafe.Add(b, uint32(a)+2384))
	g = gM
	o = aR
	w = v
	r = ak
	s = ak
	goto i
n:
	aP = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = aP
	goto c
w:
	if h&-129 != 67 {
		goto ai
	}
	aL = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = aL
	aM = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = aM
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = dx
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = aM
	Fn9060(m, a+4528, a+1344, a+1328)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	gK = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	ai = 0
	g = gK
	o = dy
	w = R
	r = ai
	s = ai
	goto i
h:
	if h != 72 {
		R = v
		goto w
	}
	ah = base.I32_trunc_sat_f64_u(bA)
	K = d + ah
	b4 = *(*int32)(unsafe.Add(b, uint32(K)))
	if b4 == 0 {
		goto n
	}
	b5 = *(*int32)(unsafe.Add(b, uint32(K)+8))
	if b5 == 0 {
		goto n
	}
	b6 = *(*int32)(unsafe.Add(b, uint32(K)+4))
	k = *(*int64)(unsafe.Add(b, uint32(d+b6)))
	if k == 0 {
		goto n
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = k
		goto c
	}
	if k&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto c
ai:
	aN = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = aN
	aO = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = aO
	dz = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = dA
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aO
	Fn9878(m, a+4528, a+1376, a+1360)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	gL = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	aj = 0
	g = gL
	o = dB
	w = R
	r = aj
	s = aj
	goto i
K:
	if h != 72 {
		goto aj
	}
	al = base.I32_trunc_sat_f64_u(bA)
	L = d + al
	cb = *(*int32)(unsafe.Add(b, uint32(L)))
	if uint32(cb) < 2 {
		goto o
	}
	cc = *(*int32)(unsafe.Add(b, uint32(L)+8))
	if uint32(cc) <= 1 {
		goto o
	}
	cd = *(*int32)(unsafe.Add(b, uint32(L)+4))
	l = *(*int64)(unsafe.Add(b, uint32(d+cd)+8))
	if l == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(l) {
		goto ak
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = l
p:
	aX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = aX
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = dQ
	if base.I32_wrap_i64(aX) != 0 {
		goto al
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2064)) = base.F64_convert_i32_u(al)
	aY = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = aY
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = dR
	Fn9424(m, a+2352, a+1248, 1)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
al:
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = dT
z:
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	gO = *(*float64)(unsafe.Add(b, uint32(a)+2384))
	bB = gO
	am = 0
	aZ = dU
	goto L
o:
	aW = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = aW
	goto p
aj:
	if h&-129 != 67 {
		goto am
	}
	aS = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = aS
	aT = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = aT
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = dJ
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = aT
	Fn9060(m, a+4528, a+1280, a+1264)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = dL
	goto z
ak:
	if l&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto p
am:
	aU = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = aU
	aV = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = aV
	dM = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = dN
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = aV
	Fn9878(m, a+4528, a+1312, a+1296)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = dP
	goto z
j:
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = d0
	Fn10157(m, a+4528, a+1184, 896072, 6126648)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = a1
	Fn8451(m, a+4528, a+1168)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	if 1 < uint64(a3+-1) {
		goto an
	}
	bE = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	bF = float64(0)
	if base.F64_gt(bE, bF)|base.F64_lt(bE, bF) == 1 {
		goto k
	}
	goto b
O:
	if a0 == 0 {
		goto j
	}
	dX = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = dY
	ci = Fn10003(m, a+1200)
	b = m.M
	if ci != 0 {
		goto k
	}
	goto j
an:
	if a3 == 0 {
		goto b
	}
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = d2
	cl = Fn10003(m, a+1152)
	b = m.M
	if cl == 0 {
		goto b
	}
	goto k
P:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = o
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = g
	if n&-129 != 67 {
		goto ao
	}
	eq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = er
ap:
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ex
	Fn10157(m, a+4528, a+992, 896072, 6126792)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = ba
	ey = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = ey
	if ba&4294967167 != 67 {
		goto aq
	}
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = eA
ar:
	bb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = bc
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(ab))) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(ab)+8)) = eE
	*(*int64)(unsafe.Add(b, uint32(aa))) = bc
	*(*int64)(unsafe.Add(b, uint32(aa)+8)) = bb
	U = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = 4687606746569506816
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = 4662254757212061696
	an = a + 4528
	Fn10143(m, an, 5, a+1840)
	b = m.M
	eF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = eG
	t = Fn10049(m, bR, 72)
	b = m.M
	u = d + t
	*(*int64)(unsafe.Add(b, uint32(u)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(u)+4)) = t + 16
	ao = 0
	*(*int32)(unsafe.Add(b, uint32(u))) = ao
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = eI
	Fn10109(m, t, ao, a+960)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(u))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1824)) = base.F64_convert_i32_u(t)
	bd = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bd
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = eL
	Fn9301(m, an, a+944, a+928)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = eN
	goto b
Q:
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = d6
	Fn9072(m, a+2000, a+1104)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto R
S:
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = ef
	Fn9072(m, a+4528, a+1072)
	b = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto T
ao:
	es = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = et
	Fn9072(m, a+2000, a+1008)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto ap
aq:
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = eC
	Fn9072(m, a+4528, a+976)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto ar
A:
	gt = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = gu
	goto y
q:
	D = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = D
	gm = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = gq
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = D
	Fn9106(m, a+4528, a+720, a+704, a+688)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	gr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = gs
	goto A
r:
	bK = base.F64_convert_i32_u(av)
	*(*float64)(unsafe.Add(b, uint32(a)+1632)) = bK
	bu = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bu
	gc = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ge
	Fn9212(m, a+4528, a+80, a+64)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1600)) = bK
	C = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = C
	bv = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bv
	gf = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a))) = gj
	Fn9894(m, a+4528, a+48, a+32, a+16, a)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	gk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = gl
	I = 1
	e = q
	goto v
B:
	ga = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = gb
	goto r
s:
	B = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = B
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = f7
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = B
	Fn9106(m, a+4528, a+304, a+288, a+272)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = f9
	goto B
C:
	Fn10017(m, 42, 97192)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn10017(m, 42, 97192)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = 4680794722279620608
	au = 0
	av = Fn10106(m, au, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+av))) = au
	z = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = z
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = fz
	if z == 0 {
		goto C
	}
	gR = *(*float64)(unsafe.Add(b, uint32(a)+2320))
	aw = base.I32_trunc_sat_f64_u(gR)
	if z != 7 {
		goto as
	}
	if aw == 0 {
		goto C
	}
as:
	O = Fn10114(m, p, 1)
	b = m.M
	ax = d + O
	*(*uint8)(unsafe.Add(b, uint32(ax)+16)) = uint8(n)
	*(*float64)(unsafe.Add(b, uint32(ax)+8)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2304)) = base.F64_convert_i32_u(O)
	cL = Fn10113(m, G+8205, O)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+2288)) = base.F64_convert_i32_u(cL)
	ay = base.I32_wrap_i64(z)
	if ay == 81 {
		goto at
	}
	if ay != 72 {
		goto au
	}
	cM = *(*int32)(unsafe.Add(b, uint32(d+aw)+12))
	if cM == 0 {
		goto av
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bj
	Fn10157(m, a+4528, a+256, 97256, 6127080)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bl
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = fD
	Fn9870(m, a+2224, a+240, a+224, a+208)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
aw:
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = fL
	goto r
Y:
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = fs
	Fn10157(m, a+2160, a+560, 97256, 6324360)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = fy
	Fn9870(m, a+2208, a+544, a+528, a+512)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto y
X:
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = fg
	Fn8778(m, a+1760, a+816)
	b = m.M
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	if 1 < uint64(bg+-1) {
		goto ax
	}
	bG = *(*float64)(unsafe.Add(b, uint32(a)+1760))
	bH = float64(0)
	if base.F64_gt(bG, bH)|base.F64_lt(bG, bH) == 1 {
		goto D
	}
	goto q
Z:
	y = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = y
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = fa
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = y
	Fn8733(m, a+4528, a+608, a+592, a+576)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = fc
	goto aa
D:
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = fk
	Fn10157(m, a+4528, a+784, 97256, 6127008)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bh
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = fo
	Fn9870(m, a+4528, a+768, a+752, a+736)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = fq
	goto A
ax:
	if bg == 0 {
		goto q
	}
	fh = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = fi
	cG = Fn10003(m, a+800)
	b = m.M
	if cG == 0 {
		goto q
	}
	goto D
au:
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = fX
	Fn10157(m, a+4528, a+144, 97256, 6324432)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bs
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f1
	Fn9870(m, a+4528, a+128, a+112, a+96)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = f3
	goto r
at:
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = fN
	Fn8778(m, a+1664, a+400)
	b = m.M
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	if 1 < uint64(bn+-1) {
		goto ay
	}
	bI = *(*float64)(unsafe.Add(b, uint32(a)+1664))
	bJ = float64(0)
	if base.F64_gt(bI, bJ)|base.F64_lt(bI, bJ) == 1 {
		goto t
	}
	goto s
av:
	A = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = A
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = fH
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = A
	Fn8733(m, a+4528, a+192, a+176, a+160)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = fJ
	goto aw
t:
	bo = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bo
	Fn10157(m, a+4528, a+368, 97256, 6127152)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bq
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = fT
	Fn9870(m, a+4528, a+352, a+336, a+320)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = fV
	goto B
ay:
	if bn == 0 {
		goto s
	}
	fO = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = fP
	cQ = Fn10003(m, a+384)
	b = m.M
	if cQ == 0 {
		goto s
	}
	goto t
	goto t
}
func Fn10344(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var b int64
	b = Fn9418(m)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(base.F64_convert_i64_u(int64(uint64(b)>>11)), float64(1.1102230246251565e-16))
	return
}
