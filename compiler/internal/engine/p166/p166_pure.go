package p166

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p165"
	"math"
	"unsafe"
)

func Fn256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var aR, a, aS, aT, G, d, j, H, k, aU, l, x, aV, I, J, K int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var n, bc, bd, L, be, bf, bg, bh, bi, bj, bk, bl, bm, N, O, bn int32
	var P, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, Q, bG, bH, R, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, o, bT, bU, S, bV, bW, T, p, bX, q, y, bY, U, V int32
	var W, bZ, b0, b1, b2, b3, X, h, b4, Y, b5, b6, g int32
	var c, Z, b7, b8, b9, ca, cb, cc, z, A, cd, ce, cf, cg, ch, ci int64
	var cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, aa, cx int64
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, ab, cH, cI, ac, ad, ae, cJ int64
	var cK, cL, af, cM, cN, cO, cP, cQ, ag, ah, ai, aj, cR, cS, ak, e int64
	var cT, cU, cV, r, cW, al, am, an, ao, cX, cY, cZ, c0, s, c1, c2 int64
	var c3, c4, c5, c6, ap, c7, c8, aq, ar, B, C, c9, da, db, dc, as int64
	var at, au, av, dd, de, df, dg, t, dh, di, dj, dk, u, dl, dm, dn int64
	var do, dp, dq, dr, ds, aw, f, dt, du, dv, D, dw, dx, dy, dz, dA int64
	var dB, dC, dD, v, dE, dF, dG, dH, dI, dJ, dK, dL, ax, dM, dN, dO int64
	var dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, w int64
	var d4, d5, d6, d7, d8, d9, E, ea, eb, ec, ed, ay, ee, ef, eg, eh int64
	var ei, ej, ek, el, em, en, eo, az, aA, aB, aC, ep, eq, er, es, aD int64
	var aE, et, eu, ev, aF, ew, ex, ey, ez, eA int64
	var eB, eC, eD, aG, aH, eE, eF, aI, eG, aJ, aK, i, aL, aM, eH, aN float64
	var aO, aP, F, aQ, eI, eJ, eK, eL, eM float64
	aR = m.G0
	a = aR - 3856
	m.G0 = a
	if 33030144 <= uint32(a+1792) {
		goto i
	}
	aS = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(aS-(a+1792)) < 131073 {
		goto i
	}
	Fn8678(m, a+1792)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
i:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = c
	G = 0
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	j = Fn10114(m, G, 1)
	b = m.M
	H = d + j
	eB = *(*float64)(unsafe.Add(b, uint32(l3)))
	*(*float64)(unsafe.Add(b, uint32(H)+8)) = eB
	Z = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*uint8)(unsafe.Add(b, uint32(H)+16)) = uint8(Z)
	if uint32(base.I32_wrap_i64(Z)) < 3 {
		goto y
	}
	Fn10056(m, j)
	b = m.M
y:
	b7 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = b8
	eC = *(*float64)(unsafe.Add(b, uint32(l1)))
	b9 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if b9 == 7 {
		goto z
	}
	k = 0
A:
	if k == 0 {
		l = G
		goto B
	}
	aU = int32(*(*uint16)(unsafe.Add(b, uint32(d+k)+6)))
	l = aU
B:
	if l == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(b, uint32(d+l<<2&28)+uint32(_consts[2])))
	if int32(uint32(x)>>16) != l {
		goto j
	}
	aV = *(*int32)(unsafe.Add(b, uint32(d+k)+12))
	I = d + aV
	J = x & 65535
	K = J << 3
	ca = int64(*(*uint8)(unsafe.Add(b, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = ca
	eD = *(*float64)(unsafe.Add(b, uint32(I+K+x&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+3840)) = eD
C:
	z = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = A
	cd = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = ci
	Fn9876(m, a+3840, a+1312, a+1296, a+1280, a+1264)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = ck
	Fn10157(m, a+1776, a+1248, 268120, 6084672)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = cm
	Fn10157(m, a+1760, a+1232, 143416, 6084744)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(b, uint32(a)+1768))
	switch a0 + -11 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = cu
	Fn10157(m, a+3840, a+1184, 293344, 6084816)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = cw
k:
	aG = *(*float64)(unsafe.Add(b, uint32(a)+1744))
	aa = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	if aa != 1 {
		goto F
	}
	if base.F64_eq(aG, float64(0)) != 0 {
		goto l
	}
b:
	cH = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = cI
	Fn10157(m, a+3840, a+1088, 268120, 6085104)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = ac
	Fn10157(m, a+3840, a+1072, 625488, 6085176)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = ae
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = cJ
	if base.I32_wrap_i64(ae) != 7 {
		goto e
	}
	eE = *(*float64)(unsafe.Add(b, uint32(a)+1712))
	if base.I32_trunc_sat_f64_u(eE) == 0 {
		goto G
	}
e:
	Fn9120(m, a+3840, 2)
	b = m.M
	cK = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = cL
	eF = *(*float64)(unsafe.Add(b, uint32(a)+1728))
	n = d + base.I32_trunc_sat_f64_u(eF)
	bc = 195
	*(*uint8)(unsafe.Add(b, uint32(n)+16)) = uint8(bc)
	*(*int64)(unsafe.Add(b, uint32(n)+24)) = 4695741345908654080
	bd = 1
	*(*uint16)(unsafe.Add(b, uint32(n))) = uint16(bd)
	L = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[3])))
	if L != 0 {
		goto H
	}
	be = Fn10115(m, 893144)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = base.F64_convert_i32_u(be)
	af = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = af
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a))) = cO
	Fn9394(m, a+3840, a+16, 2610888, a)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	g = a + 1728
c:
	ez = *(*int64)(unsafe.Add(b, uint32(g)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(g)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = eA
	m.G0 = a + 3856
	return
a:
	return
z:
	k = base.I32_trunc_sat_f64_u(eC)
	goto A
j:
	cb = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = cc
	Fn9162(m, a+3840, a+1328, 872160, 6084600)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto C
D:
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = cq
	Fn8796(m, a+3840, a+1216)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = cs
	goto k
E:
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = co
	Fn8760(m, a+1744, a+1200)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto k
G:
	cP = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = cQ
	Fn10157(m, a+3840, a+1056, 268120, 6085248)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = ag
	Fn10157(m, a+3840, a+1040, 143416, 6085320)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = ai
	Fn9920(m, a+3840, a+1024)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = cS
	bj = *(*int32)(unsafe.Add(b, _consts[4]))
	if bj != 0 {
		aI = float64(87744)
		goto I
	}
	bk = Fn9340(m)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	aI = base.F64_convert_i32_u(bk)
I:
	*(*float64)(unsafe.Add(b, uint32(a)+1552)) = aI
	ak = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = ak
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = ak
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = e
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = cV
	Fn9128(m, a+3840, a+1008, a+992, a+976, a+960)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = r
	cW = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = cW
	if r == 0 {
		goto m
	}
	eG = *(*float64)(unsafe.Add(b, uint32(a)+1728))
	N = base.I32_trunc_sat_f64_u(eG)
	if r != 7 {
		goto J
	}
	if N == 0 {
		goto m
	}
J:
	O = *(*int32)(unsafe.Add(b, _consts[5]))
	bn = Fn10113(m, O+8077, j)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1712)) = base.F64_convert_i32_u(bn)
	P = base.I32_wrap_i64(r)
	if P == 81 {
		goto K
	}
	if P != 72 {
		goto L
	}
	bo = *(*int32)(unsafe.Add(b, uint32(d+N)+12))
	if bo == 0 {
		goto M
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = al
	Fn10157(m, a+1680, a+800, 266656, 6085536)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = an
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = c0
	Fn9870(m, a+3840, a+784, a+768, a+752)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
d:
	u = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	i = *(*float64)(unsafe.Add(b, uint32(a)+3840))
	*(*float64)(unsafe.Add(b, uint32(a)+3840)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = u
	if 1 < uint64(u+-1) {
		goto N
	}
	aL = float64(0)
	if base.F64_gt(i, aL)|base.F64_lt(i, aL) == 1 {
		F = i
		goto n
	}
o:
	dn = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = do
	Fn10157(m, a+1696, a+608, 268120, 6085680)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = dq
	Fn10157(m, a+3840, a+592, 625464, 6085752)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = ds
	bC = *(*int32)(unsafe.Add(b, _consts[4]))
	if bC != 0 {
		aM = float64(87744)
		goto O
	}
	bD = Fn9340(m)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aM = base.F64_convert_i32_u(bD)
O:
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = aM
	aw = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aw
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aw
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = du
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = f
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = dv
	Fn9128(m, a+1664, a+576, a+560, a+544, a+528)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	if D == 0 {
		goto P
	}
	eH = *(*float64)(unsafe.Add(b, uint32(a)+1664))
	Q = base.I32_trunc_sat_f64_u(eH)
	if D != 7 {
		goto p
	}
	if Q != 0 {
		goto p
	}
P:
	Fn10017(m, 42, 97192)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cx = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = cy
	Fn10157(m, a+1728, a+1168, 268120, 6084888)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = cA
	Fn10157(m, a+1712, a+1152, 625464, 6084960)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(b, uint32(a)+1720))
	switch a6 + -11 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	}
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = cG
	Fn10157(m, a+3840, a+1104, 293344, 6085032)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
q:
	aH = *(*float64)(unsafe.Add(b, uint32(a)+3840))
	ab = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	if ab != 1 {
		goto S
	}
	if base.F64_ne(aH, float64(0)) != 0 {
		goto b
	}
	goto e
F:
	if base.I32_wrap_i64(aa) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(aG) != 0 {
		goto b
	}
	goto l
Q:
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = cE
	Fn8796(m, a+3840, a+1136)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto q
R:
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = cC
	Fn8760(m, a+3840, a+1120)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto q
S:
	if base.I32_wrap_i64(ab) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(aH) == 0 {
		goto e
	}
	goto b
H:
	*(*uint16)(unsafe.Add(b, uint32(n)+6)) = uint16(L)
	g = a + 1728
	goto c
f:
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = t
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = dk
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = t
	Fn9629(m, a+3840, a+848, a+832, a+816)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto d
m:
	Fn10017(m, 42, 97192)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	as = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = as
	Fn10157(m, a+1648, a+688, 266656, 6322992)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = au
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = dg
	Fn9870(m, a+3840, a+672, a+656, a+640)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto d
K:
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = c6
	Fn8778(m, a+1488, a+944)
	b = m.M
	ap = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	if 1 < uint64(ap+-1) {
		goto T
	}
	aJ = *(*float64)(unsafe.Add(b, uint32(a)+1488))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) == 1 {
		goto r
	}
	goto f
M:
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = s
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = c4
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = s
	Fn9195(m, a+3840, a+736, a+720, a+704)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto d
r:
	aq = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = aq
	Fn10157(m, a+3840, a+912, 266656, 6085608)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = B
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = dc
	Fn9870(m, a+3840, a+896, a+880, a+864)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto d
T:
	if ap == 0 {
		goto f
	}
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = c8
	bs = Fn10003(m, a+928)
	b = m.M
	if bs == 0 {
		goto f
	}
	goto r
g:
	T = 0
	eJ = *(*float64)(unsafe.Add(b, uint32(l1)))
	eh = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if eh == 7 {
		goto U
	}
	p = T
V:
	if p == 0 {
		q = T
		goto W
	}
	bX = int32(*(*uint16)(unsafe.Add(b, uint32(d+p)+6)))
	q = bX
W:
	if q == 0 {
		goto s
	}
	y = *(*int32)(unsafe.Add(b, uint32(d+q<<2&28)+uint32(_consts[6])))
	if int32(uint32(y)>>16) != q {
		goto s
	}
	bY = *(*int32)(unsafe.Add(b, uint32(d+p)+12))
	U = d + bY
	V = y & 65535
	W = V << 3
	ei = int64(*(*uint8)(unsafe.Add(b, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = ei
	eK = *(*float64)(unsafe.Add(b, uint32(U+W+y&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+3840)) = eK
X:
	el = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = em
	en = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = eo
	Fn10157(m, a+3840, a+128, 268120, 6086112)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = az
	Fn10157(m, a+3840, a+112, 111736, 6086184)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = aC
	ep = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = eq
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aB
	Fn9887(m, a+3840, a+96, a+80)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = er
	es = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = es
	Fn10157(m, a+3840, a+64, 622176, 6086256)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = aD
	X = 2
	Fn9120(m, a+3840, X)
	b = m.M
	et = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = eu
	eL = *(*float64)(unsafe.Add(b, uint32(a)+1744))
	h = d + base.I32_trunc_sat_f64_u(eL)
	b4 = 195
	*(*uint8)(unsafe.Add(b, uint32(h)+16)) = uint8(b4)
	*(*int64)(unsafe.Add(b, uint32(h)+24)) = 4695741552067084288
	eM = *(*float64)(unsafe.Add(b, uint32(a)+1760))
	*(*float64)(unsafe.Add(b, uint32(h)+32)) = eM
	ev = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*uint8)(unsafe.Add(b, uint32(h)+17)) = uint8(ev)
	*(*uint16)(unsafe.Add(b, uint32(h))) = uint16(X)
	Y = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[7])))
	if Y != 0 {
		goto Y
	}
	b5 = Fn10115(m, 893192)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1344)) = base.F64_convert_i32_u(b5)
	aF = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aF
	ew = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ey
	Fn9394(m, a+3840, a+48, 2611032, a+32)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	g = a + 1744
	goto c
t:
	Fn9120(m, a+3840, 2)
	b = m.M
	ec = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = ed
	eI = *(*float64)(unsafe.Add(b, uint32(a)+1776))
	o = d + base.I32_trunc_sat_f64_u(eI)
	bT = 195
	*(*uint8)(unsafe.Add(b, uint32(o)+16)) = uint8(bT)
	*(*int64)(unsafe.Add(b, uint32(o)+24)) = 4695741345908654080
	bU = 1
	*(*uint16)(unsafe.Add(b, uint32(o))) = uint16(bU)
	S = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[8])))
	if S != 0 {
		goto Z
	}
	bV = Fn10115(m, 893168)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1360)) = base.F64_convert_i32_u(bV)
	ay = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ay
	ee = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = eg
	Fn9394(m, a+3840, a+176, 2610960, a+160)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	g = a + 1776
	goto c
u:
	ea = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = eb
	bS = Fn10003(m, a+192)
	b = m.M
	if bS == 0 {
		goto g
	}
	goto t
aa:
	if E == 0 {
		goto g
	}
	goto u
n:
	aQ = float64(0)
	if base.F64_gt(F, aQ)|base.F64_lt(F, aQ) == 1 {
		goto t
	}
	goto g
N:
	if u == 0 {
		goto o
	}
	dl = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = dm
	bz = Fn10003(m, a+624)
	b = m.M
	if bz == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = u
	*(*float64)(unsafe.Add(b, uint32(a)+3840)) = i
	goto u
p:
	bH = Fn10113(m, O+8078, j)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1648)) = base.F64_convert_i32_u(bH)
	R = base.I32_wrap_i64(D)
	if R == 81 {
		goto ab
	}
	if R != 72 {
		goto ac
	}
	bI = *(*int32)(unsafe.Add(b, uint32(d+Q)+12))
	if bI == 0 {
		goto ad
	}
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = dx
	Fn10157(m, a+1600, a+368, 266656, 6085896)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = dD
	Fn9870(m, a+1616, a+352, a+336, a+320)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
ae:
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = dJ
v:
	aP = *(*float64)(unsafe.Add(b, uint32(a)+1632))
	E = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = E
	*(*float64)(unsafe.Add(b, uint32(a)+3840)) = aP
	if 1 < uint64(E+-1) {
		goto aa
	}
	F = aP
	goto n
w:
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = d9
	goto v
h:
	w = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = w
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = d7
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = w
	Fn9629(m, a+1616, a+416, a+400, a+384)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto w
ac:
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = dX
	Fn10157(m, a+1584, a+256, 266656, 6323064)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = d3
	Fn9870(m, a+1632, a+240, a+224, a+208)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto v
ab:
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = dL
	Fn8778(m, a+1392, a+512)
	b = m.M
	ax = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	if 1 < uint64(ax+-1) {
		goto af
	}
	aN = *(*float64)(unsafe.Add(b, uint32(a)+1392))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) == 1 {
		goto x
	}
	goto h
ad:
	v = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = v
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = dH
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = v
	Fn9195(m, a+1616, a+304, a+288, a+272)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto ae
x:
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = dP
	Fn10157(m, a+1600, a+480, 266656, 6085968)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = dV
	Fn9870(m, a+1616, a+464, a+448, a+432)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto w
af:
	if ax == 0 {
		goto h
	}
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = dN
	bM = Fn10003(m, a+496)
	b = m.M
	if bM == 0 {
		goto h
	}
	goto x
Z:
	*(*uint16)(unsafe.Add(b, uint32(o)+6)) = uint16(S)
	g = a + 1776
	goto c
U:
	p = base.I32_trunc_sat_f64_u(eJ)
	goto V
s:
	ej = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ek
	Fn9162(m, a+3840, a+144, 893128, 6086040)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto X
Y:
	*(*uint16)(unsafe.Add(b, uint32(h)+6)) = uint16(Y)
	g = a + 1744
	goto c
}
func Fn1142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bp, b, bq, br, N, c, e, bs, f, z, bt, O, P, Q, bu, bv int32
	var R, g, bw, h, A, bx, S, T, U, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, V, i, bH, j, B, bI, W, X, Y, bJ, Z, aa, bK, ab int32
	var k, bL, l, C, bM, ac, ad, ae, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var af, n, bV, o, D, bW, ag, ah, ai, bX, bY, aj, bZ, ak, p, b0 int32
	var q, E, b1, al, am, an, b2, b3, b4, b5, b6, b7, b8, b9, ao, r int32
	var ca, s, F, cb, ap, aq, ar, cc, as, at, t, cd, u, G, ce, au int32
	var av, aw, cf, cg, ch, ax, v, ci, w, H, cj, ay, az, aA, ck, cl int32
	var cm, cn, co, x, cp, aB, cq, cr, cs, aC, ct, cu, cv, cw, cx int32
	var d, cy, cz, cA, cB, cC, cD, I, J, cE, cF, cG, cH, cI, cJ, cK int64
	var cL, aD, aE, aF, cM, cN, cO, cP, aG, cQ, cR, cS, cT, aH, cU, cV int64
	var aI, aJ, cW, cX, aK, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, aL int64
	var c8, c9, da, db, dc, dd, de, aM, aN, df, dg, dh, di, dj, dk, dl int64
	var dm, dn, do, aO, dp, dq, aP, aQ, dr, ds, aR, dt, du, aS, dv, dw int64
	var aT, aU, dx, dy, dz, dA, dB, dC, aV, aW, aX, dD, dE, dF, dG, dH int64
	var dI, dJ, aY, aZ, dK, dL, dM, dN, dO, dP, dQ, dR, K, dS, dT, dU int64
	var dV, dW, dX, dY, dZ, d0, y, d1, d2, d3, d4, d5, d6, d7, d8, d9 int64
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep int64
	var eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, a0, a1 int64
	var a2, eE, a3, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR int64
	var a4, eS, a5, a6, a7, a8, eT, eU, eV, eW, a9, ba, eX, eY, eZ, e0 int64
	var e1, e2, e3, e4, bb, bc, bd, be, bf, bg, bh, bi, e5, e6, e7, e8 float64
	var e9, bj, bk, bl, bm, fa, fb, fc, fd, fe, ff, L, bn, fg, bo, fh float64
	var fi, fj, fk, fl, fm, fn float64
	bp = m.G0
	b = bp - 3632
	m.G0 = b
	if 33030144 <= uint32(b+1568) {
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bq-(b+1568)) < 131073 {
		goto f
	}
	Fn8678(m, b+1568)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
f:
	d = 0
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
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cz
	N = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cA == 7 {
		goto x
	}
	e = N
y:
	if e == 0 {
		f = N
		goto z
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = bs
z:
	if f == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[9])))
	if int32(uint32(z)>>16) != f {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	O = c + bt
	P = z & 65535
	Q = P << 3
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = cB
	e2 = *(*float64)(unsafe.Add(a, uint32(O+Q+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = e2
A:
	I = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = J
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cH
	Fn9870(m, b+3616, b+1040, b+1024, b+1008)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	R = 0
	e3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cI == 7 {
		goto B
	}
	g = R
C:
	if g == 0 {
		h = R
		goto D
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bw
D:
	if h == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[10])))
	if int32(uint32(A)>>16) != h {
		goto h
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	S = c + bx
	T = A & 65535
	U = T << 3
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = cJ
	e4 = *(*float64)(unsafe.Add(a, uint32(S+U+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = e4
E:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aD
	Fn10157(m, b+1536, b+976, 263464, 3587496)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	if 1 < uint64(aF+-1) {
		goto F
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	bc = float64(0)
	if base.F64_gt(bb, bc)|base.F64_lt(bb, bc) == 1 {
		goto i
	}
b:
	dn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = do
	Fn10157(m, b+1552, b+704, 146256, 3588000)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if 1 < uint64(aO+-1) {
		goto G
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	bk = float64(0)
	if base.F64_gt(bj, bk)|base.F64_lt(bj, bk) == 1 {
		goto j
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(l1)
	aC = c + l1
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(aC)+16)))
	fn = *(*float64)(unsafe.Add(a, uint32(aC)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a4
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eS
	Fn10157(m, b+3616, b+112, 376, 3589008)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a5
	Fn8763(m, b+1088, b+96)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = a7
	a8 = 4687660622639267840
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eW
	Fn9218(m, b+3616, b+80, b+64, b+48)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a9
	eX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e0
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	cw = m.ExcPending
	if cw == 0 {
		m.G0 = b + 3632
		return
	}
a:
	return
x:
	e = base.I32_trunc_sat_f64_u(e1)
	goto y
g:
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cD
	Fn9162(m, b+3616, b+1056, 309440, 3587352)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto A
B:
	g = base.I32_trunc_sat_f64_u(e3)
	goto C
h:
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cL
	Fn9162(m, b+3616, b+992, 245536, 3587424)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto E
i:
	cO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cP
	Fn10157(m, b+1520, b+944, 153848, 3587568)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	if 1 < uint64(aG+-1) {
		goto H
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	be = float64(0)
	if base.F64_gt(bd, be)|base.F64_lt(bd, be) == 1 {
		goto k
	}
d:
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aI
	aJ = 4628855992006737920
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aJ
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aI
	Fn9906(m, b+1216, b+880, b+864)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if 1 < uint64(aK+-1) {
		goto I
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	bi = float64(0)
	if base.F64_gt(bh, bi)|base.F64_lt(bh, bi) == 1 {
		goto l
	}
	goto b
F:
	if aF == 0 {
		goto b
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cN
	bA = Fn10003(m, b+960)
	a = m.M
	if bA == 0 {
		goto b
	}
	goto i
k:
	cS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cT
	Fn10157(m, b+1504, b+912, 127912, 3587640)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	if 1 < uint64(aH+-1) {
		goto J
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) == 1 {
		goto d
	}
	goto b
H:
	if aG == 0 {
		goto d
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cR
	bC = Fn10003(m, b+928)
	a = m.M
	if bC == 0 {
		goto d
	}
	goto k
J:
	if aH == 0 {
		goto b
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cV
	bE = Fn10003(m, b+896)
	a = m.M
	if bE == 0 {
		goto b
	}
	goto d
l:
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = c1
	V = 0
	e5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c2 == 7 {
		goto K
	}
	i = V
L:
	if i == 0 {
		j = V
		goto M
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bH
M:
	if j == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[11])))
	if int32(uint32(B)>>16) != j {
		goto m
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	W = c + bI
	X = B & 65535
	Y = X << 3
	c3 = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = c3
	e6 = *(*float64)(unsafe.Add(a, uint32(W+Y+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = e6
N:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = c7
	Z = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	aa = c + Z
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(aa)+1232)))
	e7 = *(*float64)(unsafe.Add(a, uint32(aa)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(Z)
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aL
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c8
	Fn10157(m, b+1456, b+816, 301496, 3587784)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = da
	ab = 0
	e8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if db == 7 {
		goto O
	}
	k = ab
P:
	if k == 0 {
		l = ab
		goto Q
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bL
Q:
	if l == 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[12])))
	if int32(uint32(C)>>16) != l {
		goto n
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	ac = c + bM
	ad = C & 65535
	ae = ad << 3
	dc = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = dc
	e9 = *(*float64)(unsafe.Add(a, uint32(ac+ae+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = e9
R:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aM
	Fn10157(m, b+1408, b+784, 262944, 3587928)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	di = *(*int64)(unsafe.Add(a, uint32(l2)))
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dh
	Fn9876(m, b+3616, b+768, b+752, b+736, b+720)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto b
I:
	if aK == 0 {
		goto b
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cZ
	bG = Fn10003(m, b+848)
	a = m.M
	if bG == 0 {
		goto b
	}
	goto l
K:
	i = base.I32_trunc_sat_f64_u(e5)
	goto L
m:
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c5
	Fn9162(m, b+3616, b+832, 245448, 3587712)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto N
O:
	k = base.I32_trunc_sat_f64_u(e8)
	goto P
n:
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = de
	Fn9162(m, b+3616, b+800, 245536, 3587856)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto R
o:
	Fn10017(m, 42, 97192)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aP
	aQ = 4628855992006737920
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aQ
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aP
	Fn9906(m, b+1184, b+672, b+656)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if 1 < uint64(aR+-1) {
		goto S
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	bm = float64(0)
	if base.F64_gt(bl, bm)|base.F64_lt(bl, bm) == 1 {
		goto p
	}
	goto c
G:
	if aO == 0 {
		goto c
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dq
	bR = Fn10003(m, b+688)
	a = m.M
	if bR == 0 {
		goto c
	}
	goto j
p:
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aS == 0 {
		goto q
	}
	if aS != 7 {
		goto T
	}
	fa = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(fa) == 0 {
		goto q
	}
T:
	dv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dw
	Fn10157(m, b+3616, b+624, 130592, 3588072)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aT
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dy
	af = 0
	fb = *(*float64)(unsafe.Add(a, uint32(l2)))
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dz == 7 {
		goto U
	}
	n = af
V:
	if n == 0 {
		o = af
		goto W
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bV
W:
	if o == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[13])))
	if int32(uint32(D)>>16) != o {
		goto r
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ag = c + bW
	ah = D & 65535
	ai = ah << 3
	dA = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = dA
	fc = *(*float64)(unsafe.Add(a, uint32(ag+ai+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = fc
X:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aV
	bY = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	aj = c + bY
	fd = *(*float64)(unsafe.Add(a, uint32(aj)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = fd
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(aj)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aX
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dD
	Fn10157(m, b+1472, b+592, 301304, 3588216)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dF
	ak = 0
	fe = *(*float64)(unsafe.Add(a, uint32(l2)))
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dG == 7 {
		goto Y
	}
	p = ak
Z:
	if p == 0 {
		q = ak
		goto aa
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = b0
aa:
	if q == 0 {
		goto s
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[14])))
	if int32(uint32(E)>>16) != q {
		goto s
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	al = c + b1
	am = E & 65535
	an = am << 3
	dH = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = dH
	ff = *(*float64)(unsafe.Add(a, uint32(al+an+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = ff
ab:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aY
	Fn10157(m, b+1424, b+560, 262944, 3588360)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dN
	Fn10157(m, b+1376, b+544, 97528, 3588432)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dP
	b5 = Fn10129(m, b+528, 102208, 10)
	a = m.M
	if b5 == 0 {
		goto t
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dR
	Fn10157(m, b+3616, b+512, 130528, 3588504)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	K = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = L
	if 1 < uint64(K+-1) {
		goto ac
	}
	bn = float64(0)
	if base.F64_gt(L, bn)|base.F64_lt(L, bn) != 1 {
		goto e
	}
t:
	ao = 0
	fg = *(*float64)(unsafe.Add(a, uint32(l2)))
	dW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dW == 7 {
		goto ad
	}
	r = ao
ae:
	if r == 0 {
		s = ao
		goto af
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = ca
af:
	if s == 0 {
		goto u
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[15])))
	if int32(uint32(F)>>16) != s {
		goto u
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ap = c + cb
	aq = F & 65535
	ar = aq << 3
	dX = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	as = ap + ar + F&65528 + 8
	y = dX
ag:
	bo = *(*float64)(unsafe.Add(a, uint32(as)))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = y
	if y == 0 {
		goto o
	}
	if y != 7 {
		goto ah
	}
	if base.I32_trunc_sat_f64_u(bo) == 0 {
		goto o
	}
ah:
	at = 0
	fh = *(*float64)(unsafe.Add(a, uint32(l2)))
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d1 == 7 {
		goto ai
	}
	t = at
aj:
	if t == 0 {
		u = at
		goto ak
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = cd
ak:
	if u == 0 {
		goto v
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[16])))
	if int32(uint32(G)>>16) != u {
		goto v
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	au = c + ce
	av = G & 65535
	aw = av << 3
	d2 = int64(*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = d2
	fi = *(*float64)(unsafe.Add(a, uint32(au+aw+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = fi
al:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d8
	Fn10157(m, b+1328, b+432, 128016, 3588792)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eb
	Fn9870(m, b+1312, b+416, b+400, b+384)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ax = 0
	fj = *(*float64)(unsafe.Add(a, uint32(l2)))
	ef = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ef == 7 {
		goto am
	}
	v = ax
an:
	if v == 0 {
		w = ax
		goto ao
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = ci
ao:
	if w == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[17])))
	if int32(uint32(H)>>16) != w {
		goto w
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	ay = c + cj
	az = H & 65535
	aA = az << 3
	eg = int64(*(*uint8)(unsafe.Add(a, uint32(ay+az+aA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = eg
	fk = *(*float64)(unsafe.Add(a, uint32(ay+aA+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = fk
ap:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = em
	Fn10157(m, b+1280, b+352, 128040, 3588936)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eq = *(*int64)(unsafe.Add(a, uint32(l2)))
	er = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ep
	Fn9870(m, b+1264, b+336, b+320, b+304)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ey
	Fn9874(m, b+1248, b+288, b+272, b+256)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if ez&4294967167 != 67 {
		goto aq
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = eB
ar:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = a1
	a2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = 4672772685443366912
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = 4672774884466622464
	Fn10143(m, b+3616, 3, b+1120)
	a = m.M
as:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	fl = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	Fn9120(m, b+1360, 2)
	a = m.M
	fm = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	x = c + base.I32_trunc_sat_f64_u(fm)
	*(*uint8)(unsafe.Add(a, uint32(x)+16)) = uint8(eE)
	*(*float64)(unsafe.Add(a, uint32(x)+24)) = fl
	cp = 1
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(cp)
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	if aB != 0 {
		goto at
	}
	cq = Fn10115(m, 309472)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(cq)
	a3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a3
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eH
	Fn9394(m, b+3616, b+224, 2224824, b+208)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
au:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eR
	Fn9933(m, b+3616, b+192, b+176, b+160, b+144, b+128)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto c
S:
	if aR == 0 {
		goto c
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = du
	bT = Fn10003(m, b+640)
	a = m.M
	if bT == 0 {
		goto c
	}
	goto p
q:
	Fn10017(m, 42, 96968)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	n = base.I32_trunc_sat_f64_u(fb)
	goto V
r:
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dC
	Fn9162(m, b+3616, b+608, 245448, 3588144)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto X
Y:
	p = base.I32_trunc_sat_f64_u(fe)
	goto Z
s:
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dJ
	Fn9162(m, b+3616, b+576, 245536, 3588288)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto ab
e:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dV
	Fn10157(m, b+3616, b+480, 368, 3588576)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto as
ac:
	if K == 0 {
		goto e
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dT
	b7 = Fn10003(m, b+496)
	a = m.M
	if b7 != 0 {
		goto t
	}
	goto e
ad:
	r = base.I32_trunc_sat_f64_u(fg)
	goto ae
u:
	dY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dZ
	Fn9162(m, b+3616, b+464, 45304, 3588648)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	as = b + 3616
	y = d0
	goto ag
ai:
	t = base.I32_trunc_sat_f64_u(fh)
	goto aj
v:
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d4
	Fn9162(m, b+3616, b+448, 262328, 3588720)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto al
am:
	v = base.I32_trunc_sat_f64_u(fj)
	goto an
w:
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ei
	Fn9162(m, b+3616, b+368, 262328, 3588864)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto ap
aq:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eD
	Fn9072(m, b+3616, b+240)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto ar
at:
	*(*uint16)(unsafe.Add(a, uint32(x)+6)) = uint16(aB)
	goto au
}
func Fn1834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var be, b, bf, bg, bh, bi, P, c, g, bj, h, A, bk, Q, R, S int32
	var bl, bm, bn, bo, bp, bq, T, i, br, j, B, bs, U, V, W, bt int32
	var bu, k, X, Y, e, bv, Z, bw, bx, by, aa, l, bz, n, C, bA int32
	var ab, ac, ad, bB, bC, ae, f, bD, af, bE, bF, bG, bH, bI, bJ, bK int32
	var ag, o, p, bL, q, D, bM, ah, ai, aj, bN, bO, bP, bQ, ak, r int32
	var s, bR, t, E, bS, al, am, an, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, ao, u, cb, v, F, cc int32
	var ap, aq, ar, cd, ce, cf, cg, ch, as, w, ci, x, G, cj, at, au int32
	var av, ck, cl, cm, cn, co, aw, y, cp, z, H, cq, ax, ay, az, cr int32
	var cs int32
	var d, ct, cu, cv, cw, cx, cy, cz, cA, aA, aB, cB, cC, aC, cD, cE int64
	var cF, cG, aD, cH, cI, cJ, cK, cL, cM, aE, aF, cN, cO, aG, cP, cQ int64
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, aH, aI, c4 int64
	var c5, aJ, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj int64
	var dk, aK, dl, dm, dn, do, aL, aM, dp, dq, dr, ds, dt, du, I, J int64
	var dv, dw, dx, dy, dz, dA, dB, dC, aN, aO, dD, dE, dF, dG, dH, dI int64
	var K, L, dJ, dK, dL, dM, dN, dO, dP, dQ, aP, aQ, dR, dS, dT, dU int64
	var dV, dW, aR, aS, dX, dY, aT, aU, dZ, d0, d1, d2, d3, d4, aV, aW int64
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int64
	var el, em, en, eo, aX, aY, aZ, a0, ep, eq, er, es, a1, a2, et, eu int64
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int64
	var a3, a4, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY int64
	var a5, eZ, e0, e1, e2, e3, e4, e5, N, O, e6, e7, e8, e9, fa, fb int64
	var a6 int64
	var fc, fd, a7, a8, a9, ba, fe, ff, bb, fg, fh, fi, fj, fk, bc, bd float64
	var fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv float64
	be = m.G0
	b = be - 3616
	m.G0 = b
	if 33030144 <= uint32(b+1552) {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bf-(b+1552)) < 131073 {
		goto e
	}
	Fn8678(m, b+1552)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
e:
	d = 0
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
	ct = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cu
	Fn10157(m, b+1536, b+1296, 139696, 6150840)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cw
	bi = Fn10129(m, b+1280, 136568, 8)
	a = m.M
	if bi == 0 {
		goto p
	}
	P = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	fc = *(*float64)(unsafe.Add(a, uint32(l2)))
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cx == 7 {
		goto q
	}
	g = P
r:
	if g == 0 {
		h = P
		goto s
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bj
s:
	if h == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[19])))
	if int32(uint32(A)>>16) != h {
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	Q = c + bk
	R = A & 65535
	S = R << 3
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = cy
	fd = *(*float64)(unsafe.Add(a, uint32(Q+S+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = fd
t:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aA
	Fn10157(m, b+1504, b+1248, 482320, 6150984)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cC
	Fn10157(m, b+1488, b+1232, 638600, 6151056)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	if 1 < uint64(aC+-1) {
		goto u
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	a8 = float64(0)
	if base.F64_gt(a7, a8)|base.F64_lt(a7, a8) == 1 {
		goto g
	}
c:
	eh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ei
	Fn10157(m, b+1520, b+928, 163968, 6151848)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = em
	Fn9900(m, b+1360, b+912, b+896)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eo
	Fn10157(m, b+3600, b+880, 296896, 6151920)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aX
	Fn10157(m, b+3600, b+864, 139696, 6151992)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aZ
	ca = Fn10129(m, b+848, 174056, 7)
	a = m.M
	if ca == 0 {
		goto v
	}
	ao = 0
	fp = *(*float64)(unsafe.Add(a, uint32(l2)))
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ep == 7 {
		goto w
	}
	u = ao
x:
	if u == 0 {
		v = ao
		goto y
	}
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = cb
y:
	if v == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[20])))
	if int32(uint32(F)>>16) != v {
		goto h
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	ap = c + cc
	aq = F & 65535
	ar = aq << 3
	eq = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = eq
	fq = *(*float64)(unsafe.Add(a, uint32(ap+ar+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = fq
z:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a1
	Fn10157(m, b+1440, b+816, 868152, 6152136)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eu
	Fn10157(m, b+1408, b+800, 296896, 6152208)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ew
	Fn10157(m, b+1392, b+784, 3152, 6152280)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eE
	Fn9876(m, b+3600, b+768, b+752, b+736, b+720)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eG
A:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = a5
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eZ
	if base.I32_wrap_i64(a5) != 7 {
		goto B
	}
	ft = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	if base.I32_trunc_sat_f64_u(ft) == 0 {
		goto b
	}
B:
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = e1
	aw = 0
	fu = *(*float64)(unsafe.Add(a, uint32(l2)))
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e2 == 7 {
		goto C
	}
	y = aw
D:
	if y == 0 {
		z = aw
		goto E
	}
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = cp
E:
	if z == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[21])))
	if int32(uint32(H)>>16) != z {
		goto i
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	ax = c + cq
	ay = H & 65535
	az = ay << 3
	e3 = int64(*(*uint8)(unsafe.Add(a, uint32(ax+ay+az&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = e3
	fv = *(*float64)(unsafe.Add(a, uint32(ax+az+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = fv
j:
	N = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = O
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fb
	Fn9876(m, b+3600, b+560, b+544, b+528, b+512)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
b:
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a6
	*(*int64)(unsafe.Add(a, uint32(l0))) = a6
	m.G0 = b + 3616
	return
a:
	return
p:
	dh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dk
	Fn1814(m, b+3600, l1, b+496, b+480)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	if 1 < uint64(aK+-1) {
		goto F
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	bd = float64(0)
	if base.F64_gt(bc, bd)|base.F64_lt(bc, bd) != 1 {
		goto d
	}
	goto b
q:
	g = base.I32_trunc_sat_f64_u(fc)
	goto r
f:
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cA
	Fn9162(m, b+3600, b+1264, 316048, 6150912)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto t
g:
	cF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cG
	Fn1835(m, b+3600, l1, b+1200)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	if 1 < uint64(aD+-1) {
		goto G
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	ba = float64(0)
	if base.F64_gt(a9, ba)|base.F64_lt(a9, ba) != 1 {
		goto c
	}
H:
	T = 0
	fe = *(*float64)(unsafe.Add(a, uint32(l2)))
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cJ == 7 {
		goto I
	}
	i = T
J:
	if i == 0 {
		j = T
		goto K
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = br
K:
	if j == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[22])))
	if int32(uint32(B)>>16) != j {
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	U = c + bs
	V = B & 65535
	W = V << 3
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = cK
	ff = *(*float64)(unsafe.Add(a, uint32(U+W+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = ff
L:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aE
	cN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cO
	Fn10157(m, b+1424, b+1152, 163968, 6151704)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	k = c + l1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[23]))))
	bb = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = base.I64_extend_i32_u(X) & 255
	Y = 2
	Fn9120(m, b+1376, Y)
	a = m.M
	fg = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	e = c + base.I32_trunc_sat_f64_u(fg)
	bv = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bv)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = bb
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4676843077489393664
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	if Z != 0 {
		goto M
	}
	bw = Fn10115(m, 897760)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(bw)
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aG
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cR
	Fn9394(m, b+3600, b+1136, 2615856, b+1120)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
N:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cU
	Fn9876(m, b+3600, b+1104, b+1088, b+1072, b+1056)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aa = 0
	fh = *(*float64)(unsafe.Add(a, uint32(l2)))
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c0 == 7 {
		goto O
	}
	l = aa
P:
	if l == 0 {
		n = aa
		goto Q
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bz
Q:
	if n == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[26])))
	if int32(uint32(C)>>16) != n {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	ab = c + bA
	ac = C & 65535
	ad = ac << 3
	c1 = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = c1
	fi = *(*float64)(unsafe.Add(a, uint32(ab+ad+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = fi
R:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aH
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = c5
	fj = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[27])))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[28]))))
	ae = 2
	Fn9120(m, b+1392, ae)
	a = m.M
	fk = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	f = c + base.I32_trunc_sat_f64_u(fk)
	bD = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bD)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bC)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = fj
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4676843077489393664
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ae)
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	if af != 0 {
		goto S
	}
	bE = Fn10115(m, 897792)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_u(bE)
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aJ
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c8
	Fn9394(m, b+3600, b+1024, 2615928, b+1008)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
T:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dg
	Fn9876(m, b+3600, b+992, b+976, b+960, b+944)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto b
u:
	if aC == 0 {
		goto c
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cE
	bo = Fn10003(m, b+1216)
	a = m.M
	if bo == 0 {
		goto c
	}
	goto g
G:
	if aD == 0 {
		goto c
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cI
	bq = Fn10003(m, b+1184)
	a = m.M
	if bq == 0 {
		goto c
	}
	goto H
I:
	i = base.I32_trunc_sat_f64_u(fe)
	goto J
k:
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cM
	Fn9162(m, b+3600, b+1168, 638904, 6151632)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto L
M:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(Z)
	goto N
O:
	l = base.I32_trunc_sat_f64_u(fh)
	goto P
l:
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c3
	Fn9162(m, b+3600, b+1040, 638904, 6151776)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto R
S:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(af)
	goto T
d:
	dn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = do
	Fn10157(m, b+3600, b+448, 139696, 6154944)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aL
	bK = Fn10129(m, b+432, 608024, 4)
	a = m.M
	if bK == 0 {
		goto U
	}
	dp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dq
	ag = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	fl = *(*float64)(unsafe.Add(a, uint32(l2)))
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dr == 7 {
		goto V
	}
	p = ag
W:
	if p == 0 {
		q = ag
		goto X
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(o+p)+6)))
	q = bL
X:
	if q == 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(o+q<<2&28)+uint32(_consts[30])))
	if int32(uint32(D)>>16) != q {
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, uint32(o+p)+12))
	ah = o + bM
	ai = D & 65535
	aj = ai << 3
	ds = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = ds
	fm = *(*float64)(unsafe.Add(a, uint32(ah+aj+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = fm
Y:
	I = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = J
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dA
	Fn9876(m, b+3600, b+400, b+384, b+368, b+352)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto b
F:
	if aK == 0 {
		goto d
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dm
	bI = Fn10003(m, b+464)
	a = m.M
	if bI != 0 {
		goto b
	}
	goto d
U:
	dB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dC
	Fn10157(m, b+3600, b+336, 139696, 6155088)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aN
	bQ = Fn10129(m, b+320, 608024, 4)
	a = m.M
	if bQ == 0 {
		goto Z
	}
	dD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dE
	ak = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	fn = *(*float64)(unsafe.Add(a, uint32(l2)))
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dF == 7 {
		goto aa
	}
	s = ak
ab:
	if s == 0 {
		t = ak
		goto ac
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(r+s)+6)))
	t = bR
ac:
	if t == 0 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(r+t<<2&28)+uint32(_consts[31])))
	if int32(uint32(E)>>16) != t {
		goto n
	}
	bS = *(*int32)(unsafe.Add(a, uint32(r+s)+12))
	al = r + bS
	am = E & 65535
	an = am << 3
	dG = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = dG
	fo = *(*float64)(unsafe.Add(a, uint32(al+an+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = fo
ad:
	K = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = L
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dO
	Fn9876(m, b+3600, b+288, b+272, b+256, b+240)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto b
V:
	p = base.I32_trunc_sat_f64_u(fl)
	goto W
m:
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = du
	Fn9162(m, b+3600, b+416, 897824, 6155016)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto Y
Z:
	dP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dQ
	Fn10157(m, b+3600, b+224, 139696, 6155232)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aP
	bW = Fn10129(m, b+208, 135696, 8)
	a = m.M
	if bW == 0 {
		goto b
	}
	dR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dS
	Fn10157(m, b+1520, b+192, 139696, 6155304)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dU
	bY = Fn10129(m, b+176, 135696, 8)
	a = m.M
	if bY == 0 {
		goto b
	}
	dV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dW
	Fn10157(m, b+3600, b+160, 509808, 6155376)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aR
	dX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dY
	Fn10157(m, b+3600, b+144, 509808, 6155448)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aU
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aT
	b1 = Fn10154(m, b+128, b+112)
	a = m.M
	if b1 == 0 {
		goto b
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d4
	Fn10155(m, b+3600, b+96, 638904, 6155520, 1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aV
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d6
	Fn10157(m, b+1472, b+80, 5712, 6155592)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d8
	Fn10157(m, b+1440, b+64, 5712, 6155664)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b))) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eb
	Fn9876(m, b+3600, b+48, b+32, b+16, b)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto b
aa:
	s = base.I32_trunc_sat_f64_u(fn)
	goto ab
n:
	dH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dI
	Fn9162(m, b+3600, b+304, 897824, 6155160)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto ad
v:
	as = 0
	fr = *(*float64)(unsafe.Add(a, uint32(l2)))
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eH == 7 {
		goto ae
	}
	w = as
af:
	if w == 0 {
		x = as
		goto ag
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = ci
ag:
	if x == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[32])))
	if int32(uint32(G)>>16) != x {
		goto o
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	at = c + cj
	au = G & 65535
	av = au << 3
	eI = int64(*(*uint8)(unsafe.Add(a, uint32(at+au+av&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = eI
	fs = *(*float64)(unsafe.Add(a, uint32(at+av+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = fs
ah:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a3
	Fn10157(m, b+1440, b+688, 868456, 6152424)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eM
	Fn10157(m, b+1408, b+672, 296896, 6152496)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eO
	Fn10157(m, b+1392, b+656, 3152, 6152568)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eW
	Fn9876(m, b+3600, b+640, b+624, b+608, b+592)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eY
	goto A
w:
	u = base.I32_trunc_sat_f64_u(fp)
	goto x
h:
	er = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = es
	Fn9162(m, b+3600, b+832, 316048, 6152064)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto z
ae:
	w = base.I32_trunc_sat_f64_u(fr)
	goto af
o:
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eK
	Fn9162(m, b+3600, b+704, 316048, 6152352)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto ah
C:
	y = base.I32_trunc_sat_f64_u(fu)
	goto D
i:
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e5
	Fn9162(m, b+3600, b+576, 638904, 6152640)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn2395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aW, b, aX, aY, aZ, a0, K, a1, a2, a3, a4, a5, a6, a7, f, d int32
	var a8, y, L, h, a9, ba, N, bb, bc, O, i, P, bd, be, bf, Q int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, R, z, e int32
	var S, bt, bu, T, bv, A, bw, bx, by, U, bz, bA, bB, g, bC, bD int32
	var V, bE, bF, W, B, bG, bH, X, C, bI, bJ, bK, bL, bM, bN int32
	var c, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int64
	var b3, b4, b5, b6, b7, Y, b8, Z, aa, ab, ac, ad, b9, ca, cb, cc int64
	var cd, ae, af, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int64
	var cr, cs, D, E, ct, cu, cv, cw, cx, cy, q, cz, cA, cB, cC, cD int64
	var cE, cF, cG, cH, cI, ag, cJ, cK, cL, cM, cN, cO, F, G, cP, cQ int64
	var cR, cS, cT, cU, cV, cW, cX, cY, ah, ai, cZ, c0, c1, c2, c3, c4 int64
	var r, c5, c6, c7, c8, c9, da, db, dc, H, dd, aj, ak, de, df, al int64
	var dg, s, dh, di, dj, dk, dl, am, an, ao, ap, dm, aq, dn, do, ar int64
	var as, j, dp, dq, dr, ds, k, at, au, dt, du, dv, dw, dx, av, aw int64
	var ax, dy, ay, dz, dA, dB, I, J, az, aA, dC, t, dD, dE, dF, dG int64
	var dH, dI, dJ, l, aB, aC, u, dK, dL, dM, dN, aD, aE, dO, dP, dQ int64
	var dR, aF, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, aG, o, d2, d3 int64
	var d4, d5, d6, d7, d8, d9, aH, aI, v, ea, eb, ec, ed, aJ, aK, ee int64
	var ef, eg, eh, aL, aM, w, ei, ej, ek, el, aN, aO, em, en, eo int64
	var ep, n, eq, er, aP, es, et, eu, aQ, aR, ev, ew, ex, ey, ez, aS float64
	var aT, eA, eB, eC, x, eD, eE, aU, aV, p, eF, eG, eH, eI, eJ float64
	aW = m.G0
	b = aW - 3792
	m.G0 = b
	if 33030144 <= uint32(b+1728) {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aX-(b+1728)) < 131073 {
		goto m
	}
	Fn8678(m, b+1728)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
m:
	c = 0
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
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aZ != 72 {
		goto s
	}
	a0 = 0
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	ep = *(*float64)(unsafe.Add(a, uint32(l3)))
	a1 = *(*int32)(unsafe.Add(a, uint32(K+base.I32_trunc_sat_f64_u(ep))+12))
	if a1 == a0 {
		goto t
	}
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bP
	Fn10157(m, b+1664, b+1280, 212672, 5909064)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bT
	Fn9881(m, b+1680, b+1264, b+1248)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
u:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bZ
	f = K
v:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 37
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	n = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = n
	d = f + l1
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1120)))
	eq = *(*float64)(unsafe.Add(a, uint32(d)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = Y
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = b8
	Fn10157(m, b+3776, b+1216, 487464, 5909136)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = Z
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	if base.B2i32(ab == 0) == 0 {
		goto w
	}
	aP = float64(0)
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = aP
	y = Fn10106(m, 0, 2)
	a = m.M
	L = 3
	Fn9120(m, b+1616, L)
	a = m.M
	es = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	h = f + base.I32_trunc_sat_f64_u(es)
	a9 = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(a9)
	ba = 1799
	*(*uint16)(unsafe.Add(a, uint32(h)+17)) = uint16(ba)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4688354277037441024
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = ac
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = ac
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(L)
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33])))
	if N != 0 {
		goto y
	}
	bb = Fn10115(m, 870760)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(bb)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ad
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cb
	Fn9394(m, b+3776, b+1200, 2583240, b+1184)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
z:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cd
	Fn10112(m, y, 0, b+1168)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+y))) = 1
	O = 4
	Fn9120(m, b+1600, O)
	a = m.M
	et = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	i = f + base.I32_trunc_sat_f64_u(et)
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 122161091
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = ae
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4695726708660109312
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = base.F64_convert_i32_u(y)
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = ae
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(O)
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	if P != 0 {
		goto A
	}
	bd = Fn10115(m, 870800)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(bd)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = af
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cg
	Fn9394(m, b+3776, b+1152, 2583312, b+1136)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
B:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = co
	Fn9876(m, b+3776, b+1120, b+1104, b+1088, b+1072)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Q == 81 {
		goto C
	}
	if Q != 72 {
		goto D
	}
	eu = *(*float64)(unsafe.Add(a, uint32(l2)))
	bg = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(eu))+12))
	if bg == 0 {
		goto E
	}
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cs
	Fn10157(m, b+3776, b+912, 296120, 5909208)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = D
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cw
	Fn9870(m, b+3776, b+896, b+880, b+864)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cy
F:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cG
n:
	H = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = H
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dd
	if H == 0 {
		goto G
	}
	if H != 7 {
		goto o
	}
	ev = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	if base.I32_trunc_sat_f64_u(ev) != 0 {
		goto o
	}
G:
	aj = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = n
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aj
	ew = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = ew
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = n
	de = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = df
	al = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[35]))))
	ex = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ak
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dg
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = s
	dh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = al
	Fn9876(m, b+1632, b+736, b+720, b+704, b+688)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dl
	am = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = an
	Fn9901(m, b+3776, b+672, b+656, b+640)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
o:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ap
	dm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dm
	aq = ap & 4294967295
	if aq == 72 {
		goto H
	}
	dn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = do
	Fn9115(m, b+3776, b+624)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ar
	Fn10116(m, b+608)
	a = m.M
H:
	ey = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	R = base.I32_trunc_sat_f64_u(ey)
	z = f + R
	e = 0
b:
	if aq != 72 {
		goto I
	}
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if S <= e {
		goto f
	}
	if uint32(S) <= uint32(e) {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(bt) <= uint32(e) {
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(z)+4))
	j = *(*int64)(unsafe.Add(a, uint32(f+bu+e<<3)))
	if j == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(j) {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = j
h:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ax
	dy = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dy
	if base.I32_wrap_i64(ax) != 0 {
		goto K
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(R)
	ay = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ay
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dz
	Fn9424(m, b+3776, b+544, e)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dB
K:
	g = e + 1
i:
	I = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = n
	az = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = az
	eB = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = I
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[35]))))
	eC = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = az
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dC
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = t
	dD = *(*int64)(unsafe.Add(a, uint32(l2)))
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aA
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dD
	Fn9876(m, b+1552, b+528, b+512, b+496, b+480)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dJ
	Fn9900(m, b+3776, b+464, b+448)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	if l == 0 {
		goto L
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	V = base.I32_trunc_sat_f64_u(x)
	if l != 7 {
		goto p
	}
	if V != 0 {
		goto p
	}
L:
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = n
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aB
	eD = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = eD
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[35]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aC
	eE = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = eE
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dN
	Fn9876(m, b+3776, b+96, b+80, b+64, b+48)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b))) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dR
	Fn9901(m, b+3776, b+32, b+16, b)
	a = m.M
	bF = m.ExcPending
	if bF == 0 {
		e = g
		goto b
	}
a:
	return
s:
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = b1
	Fn10157(m, b+1648, b+1328, 212672, 6316152)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = b5
	Fn9881(m, b+1696, b+1312, b+1296)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	f = a7
	goto v
t:
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bV
	Fn8737(m, b+3776, b+1232)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bX
	goto u
w:
	er = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	aP = base.F64_convert_i32_u(base.B2i32(ab != 7) | base.B2i32(base.I32_trunc_sat_f64_u(er) != 0))
	goto x
y:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(N)
	goto z
A:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(P)
	goto B
q:
	db = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dc
	goto n
j:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = r
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = r
	Fn9626(m, b+3776, b+960, b+944, b+928)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = da
	goto q
D:
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cY
	Fn10157(m, b+3776, b+800, 296120, 6316224)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ah
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cZ
	Fn9870(m, b+3776, b+784, b+768, b+752)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = c4
	goto n
C:
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cI
	Fn8778(m, b+1472, b+1056)
	a = m.M
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	if 1 < uint64(ag+-1) {
		goto M
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) == 1 {
		goto r
	}
	goto j
E:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = q
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = q
	Fn8725(m, b+3776, b+848, b+832, b+816)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cE
	goto F
r:
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cO
	Fn10157(m, b+3776, b+1024, 296120, 5909280)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = F
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cS
	Fn9870(m, b+3776, b+1008, b+992, b+976)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cU
	goto q
M:
	if ag == 0 {
		goto j
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cK
	bk = Fn10003(m, b+1040)
	a = m.M
	if bk == 0 {
		goto j
	}
	goto r
g:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = aw
	goto h
f:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if dv != 0 {
		goto N
	}
	eA = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	if base.I32_trunc_sat_f64_u(eA) == 0 {
		goto O
	}
N:
	Fn10117(m)
	a = m.M
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dx
	Fn9116(m, b+3776, b+560)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
O:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
	m.G0 = b + 3792
	return
I:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dq
	Fn9207(m, b+3776, b+592)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ds
	ez = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	A = f + base.I32_trunc_sat_f64_u(ez)
	bw = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(bw) < 3 {
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(bx) <= 2 {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(A)+4))
	k = *(*int64)(unsafe.Add(a, uint32(f+by)+16))
	if k == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(k) {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = k
l:
	au = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if 1 < uint64(au+-1) {
		goto Q
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	aT = float64(0)
	if base.F64_gt(aS, aT)|base.F64_lt(aS, aT) != 1 {
		g = e
		goto i
	}
	goto f
J:
	if j&4398046511104 != 0 {
		T = b + 3776
		*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto h
k:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = at
	goto l
P:
	if k&4398046511104 != 0 {
		U = b + 1408
		*(*int64)(unsafe.Add(a, uint32(U)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto l
Q:
	if au == 0 {
		g = e
		goto i
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = du
	bz = Fn10003(m, b+576)
	a = m.M
	if bz == 0 {
		g = e
		goto i
	}
	goto f
p:
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = l
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	aU = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	if l != 1 {
		goto R
	}
	if aF != 1 {
		goto d
	}
	if base.F64_eq(x, aU) != 0 {
		e = g
		goto b
	}
d:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = d1
	aV = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	X = base.I32_wrap_i64(aG)
	o = l
	p = x
S:
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = o
	if o != 1 {
		goto T
	}
	if aG != 1 {
		goto c
	}
	if base.F64_eq(p, aV) != 0 {
		goto e
	}
c:
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aH
	eF = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = eF
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[35]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aI
	eG = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = eG
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aH
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	eb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aI
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ed
	Fn9876(m, b+3776, b+304, b+288, b+272, b+256)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aJ
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eh
	Fn9901(m, b+3776, b+240, b+224, b+208)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aL
	eH = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = p
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[35]))))
	eI = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aL
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = w
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	ej = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aM
	el = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = el
	Fn9876(m, b+3776, b+192, b+176, b+160, b+144)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
	em = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = en
	Fn9900(m, b+3776, b+128, b+112)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	eJ = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	o = eo
	p = eJ
	goto S
R:
	W = base.I32_wrap_i64(aF)
	B = base.I32_wrap_i64(l)
	if B&-129 != 67 {
		goto U
	}
	if W&-129 == 67 {
		goto V
	}
U:
	if B != W {
		goto d
	}
	if B != 4 {
		goto W
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dV
	bG = Fn10146(m, b+432, b+416)
	a = m.M
	if bG == 0 {
		e = g
		goto b
	}
	goto d
V:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dZ
	bH = Fn10130(m, b+400, b+384)
	a = m.M
	if bH != 0 {
		e = g
		goto b
	}
	goto d
W:
	if V == base.I32_trunc_sat_f64_u(aU) {
		e = g
		goto b
	}
	goto d
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = n
	e = g
	goto b
T:
	C = base.I32_wrap_i64(o)
	if C&-129 != 67 {
		goto X
	}
	if X&-129 == 67 {
		goto Y
	}
X:
	if C != X {
		goto c
	}
	if C == 4 {
		goto Z
	}
	if base.I32_trunc_sat_f64_u(p) != base.I32_trunc_sat_f64_u(aV) {
		goto c
	}
	goto e
Y:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d9
	bJ = Fn10130(m, b+336, b+320)
	a = m.M
	if bJ != 0 {
		goto e
	}
	goto c
Z:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d5
	bI = Fn10146(m, b+368, b+352)
	a = m.M
	if bI == 0 {
		goto e
	}
	goto c
	goto c
}
func Fn3328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aM, b, aN, aO, aP, g, d, aQ, f, c, u, aR, v, h, aS, w int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, x int32
	var y, a8, z, A, a9, B, C, ba, D, E, bb, F, G, bc, H, I int32
	var bd, J, K, be, L, N, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ int32
	var e, bK, bL, O, bM, bN, bO, P, Q, bP, bQ, bR, bS, bT, bU, bV int64
	var bW, bX, bY, bZ, R, b0, b1, b2, S, b3, b4, b5, b6, b7, T, b8 int64
	var b9, ca, cb, cc, U, cd, ce, cf, cg, ch, V, ci, cj, ck, cl, cm int64
	var W, i, cn, X, Y, j, co, Z, aa, k, cp, ab, ac, l, cq, ad int64
	var ae, n, cr, af, ag, o, cs, ah, ai, p, ct, aj, q, cu, ak, r int64
	var cv, cw, cx, s, cy, cz, cA, t, cB, cC, cD, al, cE, cF, am, cG int64
	var cH, an, cI, cJ, ao, cK, cL, ap, cM, cN, aq, cO, cP, ar, cQ, cR int64
	var as, cS, cT, at, cU, cV, au, cW, cX, av, cY, cZ, aw, c0, c1, ax int64
	var c2, c3, ay, c4, c5, az, c6, c7, aA, c8, c9, aB, da, db, aC, dc int64
	var dd, aD, de, df, aE, dg, dh, aF, di, dj, aG, dk, dl, aH, dm, dn int64
	var aI, do, dp, aJ, dq, dr, aK, aL int64
	var ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH float64
	var dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX float64
	var dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb float64
	_ = aP
	aM = m.G0
	b = aM - 3344
	m.G0 = b
	if 33030144 <= uint32(b+1296) {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aN-(b+1296)) < 131073 {
		goto b
	}
	Fn8678(m, b+1296)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = e
	aP = 0
	g = *(*int32)(unsafe.Add(a, _consts[5]))
	d = Fn10114(m, l1, 37)
	a = m.M
	aQ = Fn10113(m, g+3535, d)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + f
	u = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+256)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(c)+248)) = base.F64_convert_i32_u(aQ)
	Fn10056(m, d)
	a = m.M
	aR = Fn10113(m, g+3539, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+288)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(c)+280)) = base.F64_convert_i32_u(aR)
	Fn10056(m, d)
	a = m.M
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bL
	v = 2
	Fn9120(m, b+1264, v)
	a = m.M
	ds = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	h = f + base.I32_trunc_sat_f64_u(ds)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	aS = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aS)
	w = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[37])))
	if w != 0 {
		goto d
	}
	aT = Fn10115(m, 456568)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(aT)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = O
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bO
	Fn9394(m, b+1120, b+960, 2270472, b+944)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
e:
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = P
	Q = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = Q
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = P
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bS
	Fn9304(m, b+1120, b+928, b+912, b+896)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bT
	dt = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = dt
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aW == 0 {
		goto f
	}
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bX
	Fn9166(m, b+1120, b+880, 454976, b+864, 4082280, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bZ
	aY = Fn10113(m, g+3536, d)
	a = m.M
	R = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(aY)
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = R
	Fn9166(m, b+1280, b+848, 456152, b+832, 4087104, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = Fn10113(m, g+3540, d)
	a = m.M
	S = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(a0)
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = S
	Fn9166(m, b+1120, b+816, 456888, b+800, 4087896, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = b7
	a2 = Fn10113(m, g+3534, d)
	a = m.M
	T = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(a2)
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = T
	Fn9166(m, b+1120, b+784, 435256, b+768, 4089624, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cc
	a4 = Fn10113(m, g+3532, d)
	a = m.M
	U = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(a4)
	cd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = U
	Fn9166(m, b+1120, b+752, 456384, b+736, 4090776, 1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ch
	a6 = Fn10113(m, g+3533, d)
	a = m.M
	V = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(a6)
	ci = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = V
	Fn9166(m, b+1120, b+720, 457424, b+704, 4091928, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 37
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(x)
	y = f + x
	W = int64(*(*uint8)(unsafe.Add(a, uint32(y)+1584)))
	du = *(*float64)(unsafe.Add(a, uint32(y)+1576))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = W
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = W
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = i
	Fn9881(m, b+1120, b+688, b+672)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	dv = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	X = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = dv
	if uint32(base.I32_wrap_i64(X)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 37
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(z)
	A = f + z
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(A)+1824)))
	dw = *(*float64)(unsafe.Add(a, uint32(A)+1816))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = Y
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = j
	co = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = co
	Fn9881(m, b+1120, b+656, b+640)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	dx = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(Z)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = dx
	if uint32(base.I32_wrap_i64(Z)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 37
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(B)
	C = f + B
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(C)+2432)))
	dy = *(*float64)(unsafe.Add(a, uint32(C)+2424))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aa
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = k
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cp
	Fn9881(m, b+1120, b+624, b+608)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	dz = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = dz
	if uint32(base.I32_wrap_i64(ab)) < 3 {
		goto i
	}
	Fn10056(m, d)
	a = m.M
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 37
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(D)
	E = f + D
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(E)+1888)))
	dA = *(*float64)(unsafe.Add(a, uint32(E)+1880))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ac
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = l
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cq
	Fn9881(m, b+1120, b+592, b+576)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	dB = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(ad)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = dB
	if uint32(base.I32_wrap_i64(ad)) < 3 {
		goto j
	}
	Fn10056(m, d)
	a = m.M
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 37
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(F)
	G = f + F
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(G)+2448)))
	dC = *(*float64)(unsafe.Add(a, uint32(G)+2440))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ae
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = n
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cr
	Fn9881(m, b+1120, b+560, b+544)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	dD = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	af = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(af)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = dD
	if uint32(base.I32_wrap_i64(af)) < 3 {
		goto k
	}
	Fn10056(m, d)
	a = m.M
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 37
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(H)
	I = f + H
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(I)+1568)))
	dE = *(*float64)(unsafe.Add(a, uint32(I)+1560))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ag
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = o
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cs
	Fn9881(m, b+1120, b+528, b+512)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	dF = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(ah)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = dF
	if uint32(base.I32_wrap_i64(ah)) < 3 {
		goto l
	}
	Fn10056(m, d)
	a = m.M
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 37
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(J)
	K = f + J
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(K)+576)))
	dG = *(*float64)(unsafe.Add(a, uint32(K)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = dG
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = p
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ct
	Fn9881(m, b+1168, b+496, b+480)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 37
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(L)
	N = f + L
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(N)+1776)))
	dH = *(*float64)(unsafe.Add(a, uint32(N)+1768))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aj
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = q
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cu
	Fn9881(m, b+1120, b+464, b+448)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	dI = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ak)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = dI
	if uint32(base.I32_wrap_i64(ak)) < 3 {
		goto m
	}
	Fn10056(m, d)
	a = m.M
m:
	r = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = r
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cv
	if r == 0 {
		goto c
	}
	if r != 7 {
		goto n
	}
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.I32_trunc_sat_f64_u(dJ) == 0 {
		goto c
	}
n:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cx
	Fn10157(m, b+1120, b+432, 209680, 4092000)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = s
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cy
	dK = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(c)+408)) = dK
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto o
	}
	Fn10056(m, d)
	a = m.M
o:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cA
	Fn10157(m, b+1120, b+416, 178760, 4092072)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = t
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cB
	dL = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	*(*uint8)(unsafe.Add(a, uint32(c)+304)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+296)) = dL
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto p
	}
	Fn10056(m, d)
	a = m.M
p:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cD
	Fn10157(m, b+1120, b+400, 178848, 4092144)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	dM = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	al = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+400)) = uint8(al)
	*(*float64)(unsafe.Add(a, uint32(c)+392)) = dM
	if uint32(base.I32_wrap_i64(al)) < 3 {
		goto q
	}
	Fn10056(m, d)
	a = m.M
q:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cF
	Fn10157(m, b+1120, b+384, 178984, 4092216)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	dN = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	am = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = dN
	if uint32(base.I32_wrap_i64(am)) < 3 {
		goto r
	}
	Fn10056(m, d)
	a = m.M
r:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cH
	Fn10157(m, b+1120, b+368, 179232, 4092288)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	dO = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	an = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+320)) = uint8(an)
	*(*float64)(unsafe.Add(a, uint32(c)+312)) = dO
	if uint32(base.I32_wrap_i64(an)) < 3 {
		goto s
	}
	Fn10056(m, d)
	a = m.M
s:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cJ
	Fn10157(m, b+1120, b+352, 207232, 4092360)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	dP = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+544)) = uint8(ao)
	*(*float64)(unsafe.Add(a, uint32(c)+536)) = dP
	if uint32(base.I32_wrap_i64(ao)) < 3 {
		goto t
	}
	Fn10056(m, d)
	a = m.M
t:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cL
	Fn10157(m, b+1120, b+336, 179528, 4092432)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+336)) = uint8(ap)
	*(*float64)(unsafe.Add(a, uint32(c)+328)) = dQ
	if uint32(base.I32_wrap_i64(ap)) < 3 {
		goto u
	}
	Fn10056(m, d)
	a = m.M
u:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cN
	Fn10157(m, b+1120, b+320, 216848, 4092504)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	dR = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+368)) = uint8(aq)
	*(*float64)(unsafe.Add(a, uint32(c)+360)) = dR
	if uint32(base.I32_wrap_i64(aq)) < 3 {
		goto v
	}
	Fn10056(m, d)
	a = m.M
v:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cP
	Fn10157(m, b+1120, b+304, 180392, 4092576)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	dS = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+560)) = uint8(ar)
	*(*float64)(unsafe.Add(a, uint32(c)+552)) = dS
	if uint32(base.I32_wrap_i64(ar)) < 3 {
		goto w
	}
	Fn10056(m, d)
	a = m.M
w:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cR
	Fn10157(m, b+1120, b+288, 182800, 4092648)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	dT = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	as = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+192)) = uint8(as)
	*(*float64)(unsafe.Add(a, uint32(c)+184)) = dT
	if uint32(base.I32_wrap_i64(as)) < 3 {
		goto x
	}
	Fn10056(m, d)
	a = m.M
x:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cT
	Fn10157(m, b+1120, b+272, 217448, 4092720)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	dU = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	at = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+512)) = uint8(at)
	*(*float64)(unsafe.Add(a, uint32(c)+504)) = dU
	if uint32(base.I32_wrap_i64(at)) < 3 {
		goto y
	}
	Fn10056(m, d)
	a = m.M
y:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cV
	Fn10157(m, b+1120, b+256, 183536, 4092792)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	dV = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	au = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+384)) = uint8(au)
	*(*float64)(unsafe.Add(a, uint32(c)+376)) = dV
	if uint32(base.I32_wrap_i64(au)) < 3 {
		goto z
	}
	Fn10056(m, d)
	a = m.M
z:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cX
	Fn10157(m, b+1120, b+240, 217000, 4092864)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	dW = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	av = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(av)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = dW
	if uint32(base.I32_wrap_i64(av)) < 3 {
		goto A
	}
	Fn10056(m, d)
	a = m.M
A:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cZ
	Fn10157(m, b+1120, b+224, 217056, 4092936)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	dX = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aw)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = dX
	if uint32(base.I32_wrap_i64(aw)) < 3 {
		goto B
	}
	Fn10056(m, d)
	a = m.M
B:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c1
	Fn10157(m, b+1120, b+208, 217032, 4093008)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	dY = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+224)) = uint8(ax)
	*(*float64)(unsafe.Add(a, uint32(c)+216)) = dY
	if uint32(base.I32_wrap_i64(ax)) < 3 {
		goto C
	}
	Fn10056(m, d)
	a = m.M
C:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c3
	Fn10157(m, b+1120, b+192, 98624, 4093080)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+576)) = uint8(ay)
	*(*float64)(unsafe.Add(a, uint32(c)+568)) = dZ
	if uint32(base.I32_wrap_i64(ay)) < 3 {
		goto D
	}
	Fn10056(m, d)
	a = m.M
D:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c5
	Fn10157(m, b+1120, b+176, 100824, 4093152)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	az = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+464)) = uint8(az)
	*(*float64)(unsafe.Add(a, uint32(c)+456)) = d0
	if uint32(base.I32_wrap_i64(az)) < 3 {
		goto E
	}
	Fn10056(m, d)
	a = m.M
E:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c7
	Fn10157(m, b+1120, b+160, 101728, 4093224)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+176)) = uint8(aA)
	*(*float64)(unsafe.Add(a, uint32(c)+168)) = d1
	if uint32(base.I32_wrap_i64(aA)) < 3 {
		goto F
	}
	Fn10056(m, d)
	a = m.M
F:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c9
	Fn10157(m, b+1120, b+144, 102664, 4093296)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+480)) = uint8(aB)
	*(*float64)(unsafe.Add(a, uint32(c)+472)) = d2
	if uint32(base.I32_wrap_i64(aB)) < 3 {
		goto G
	}
	Fn10056(m, d)
	a = m.M
G:
	da = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = db
	Fn10157(m, b+1120, b+128, 104192, 4093368)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+528)) = uint8(aC)
	*(*float64)(unsafe.Add(a, uint32(c)+520)) = d3
	if uint32(base.I32_wrap_i64(aC)) < 3 {
		goto H
	}
	Fn10056(m, d)
	a = m.M
H:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dd
	Fn10157(m, b+1120, b+112, 106808, 4093440)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(aD)
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = d4
	if uint32(base.I32_wrap_i64(aD)) < 3 {
		goto I
	}
	Fn10056(m, d)
	a = m.M
I:
	de = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = df
	Fn10157(m, b+1120, b+96, 107328, 4093512)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+208)) = uint8(aE)
	*(*float64)(unsafe.Add(a, uint32(c)+200)) = d5
	if uint32(base.I32_wrap_i64(aE)) < 3 {
		goto J
	}
	Fn10056(m, d)
	a = m.M
J:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dh
	Fn10157(m, b+1120, b+80, 111328, 4093584)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+496)) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(c)+488)) = d6
	if uint32(base.I32_wrap_i64(aF)) < 3 {
		goto K
	}
	Fn10056(m, d)
	a = m.M
K:
	di = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dj
	Fn10157(m, b+1120, b+64, 217088, 4093656)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+240)) = uint8(aG)
	*(*float64)(unsafe.Add(a, uint32(c)+232)) = d7
	if uint32(base.I32_wrap_i64(aG)) < 3 {
		goto L
	}
	Fn10056(m, d)
	a = m.M
L:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dl
	Fn10157(m, b+1120, b+48, 188392, 4093728)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+352)) = uint8(aH)
	*(*float64)(unsafe.Add(a, uint32(c)+344)) = d8
	if uint32(base.I32_wrap_i64(aH)) < 3 {
		goto M
	}
	Fn10056(m, d)
	a = m.M
M:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dn
	Fn10157(m, b+1120, b+32, 188448, 4093800)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+592)) = uint8(aI)
	*(*float64)(unsafe.Add(a, uint32(c)+584)) = d9
	if uint32(base.I32_wrap_i64(aI)) < 3 {
		goto N
	}
	Fn10056(m, d)
	a = m.M
N:
	do = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dp
	Fn10157(m, b+1120, b+16, 129600, 4093872)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ea = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(aJ)
	*(*float64)(unsafe.Add(a, uint32(c)+264)) = ea
	if uint32(base.I32_wrap_i64(aJ)) < 3 {
		goto O
	}
	Fn10056(m, d)
	a = m.M
O:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b))) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dr
	Fn10157(m, b+1120, b, 196352, 4093944)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	eb = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+448)) = uint8(aK)
	*(*float64)(unsafe.Add(a, uint32(c)+440)) = eb
	if uint32(base.I32_wrap_i64(aK)) < 3 {
		goto P
	}
	Fn10056(m, d)
	a = m.M
P:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
	m.G0 = b + 3344
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(w)
	goto e
c:
	Fn10017(m, 42, 96968)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bI, b, bJ, bK, bL, bM, bN, bO, c, ae, K, e, af, bP, bQ, ag int32
	var bR, bS, L, bT, bU, bV, ah, bW, f, bX, ai, r, bY, s, N, bZ int32
	var aj, ak, al, b0, am, b1, b2, b3, an, t, b4, u, O, b5, ao, ap int32
	var aq, b6, ar, v, b7, w, P, b8, as, at, au, b9, ca, cb, av, x int32
	var cc, y, Q, cd, aw, ax, ay, ce, az, z, cf, A, R, cg, aA, aB int32
	var aC, ch, ci, aD, B, cj, C, S, ck, aE, aF, aG, cl, aH, D, cm int32
	var E, T, cn, aI, aJ, aK, co, cp, cq, cr, aL, cs, ct, cu, cv, cw int32
	var cx, cy, aM, F, cz, G, U, cA, aN, aO, aP, cB, aQ, V, aR, cC int32
	var cD, aS, H, cE, I, W, cF, aT, aU, aV, cG, aW, cH, cI, aX, cJ int32
	var d, aY, cK, cL, aZ, a0, cM, cN, a1, a2, cO, cP, cQ, cR, h, cS int64
	var X, a3, cT, cU, Y, cV, cW, Z, i, a4, a5, cX, cY, j, cZ, c0 int64
	var c1, c2, c3, c4, c5, k, c6, c7, c8, c9, a6, da, db, a7, a8, dc int64
	var dd, de, df, dg, dh, di, dj, dk, dl, a9, ba, dm, dn, do, dp, dq int64
	var dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, bb int64
	var bc, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU int64
	var dV, dW, dX, dY, dZ, d0, bd, be, d1, d2, d3, d4, d5, d6, d7, d8 int64
	var d9, g, ea, eb, ec, ed, bf, ee, ef, eg, eh, ei, ej, ek, bg, l int64
	var el, bh, bi, bj, bk, bl, em, en, bm, n, bn, bo, bp, bq, eo, ep int64
	var eq, er, es, et, eu, J, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE int64
	var eF, eG, eH, aa, br, eI, eJ, eK, eL, eM, eN, eO, bs, eP, eQ, eR int64
	var eS, eT, eU, bt, bu, eV, eW int64
	var bv, bw, eX, eY, bx, eZ, ab, ac, e0, by, bz, o, bA, e1, p, bB float64
	var bC, bD, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff float64
	var q, bE, bF, bG, fg, fh, ad, fi, bH, fj float64
	_ = cq
	bI = m.G0
	b = bI - 3536
	m.G0 = b
	if 33030144 <= uint32(b+1456) {
		goto m
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bJ-(b+1456)) < 131073 {
		goto m
	}
	Fn8678(m, b+1456)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
m:
	d = 0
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
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(aY+-1) {
		goto D
	}
	bv = *(*float64)(unsafe.Add(a, uint32(l3)))
	bw = float64(0)
	if base.F64_gt(bv, bw)|base.F64_lt(bv, bw) != 1 {
		goto h
	}
E:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = a1
	eX = *(*float64)(unsafe.Add(a, uint32(l3)))
	a2 = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if a2 == 72 {
		goto F
	}
	cO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cP
	Fn9115(m, b+1440, b+960)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cR
	Fn10116(m, b+944)
	a = m.M
F:
	bO = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = base.I32_trunc_sat_f64_u(eX)
	K = c + ae
	e = bO
c:
	if a2 != 72 {
		goto G
	}
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if af <= e {
		goto i
	}
	if uint32(af) <= uint32(e) {
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(bP) <= uint32(e) {
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	h = *(*int64)(unsafe.Add(a, uint32(c+bQ+e<<3)))
	if h == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(h) {
		goto H
	}
	Y = 1
	ab = base.F64_reinterpret_i64(h)
n:
	j = Y
	o = ab
	f = e + 1
j:
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = j
	if 1 < uint64(j+-1) {
		goto I
	}
	bA = float64(0)
	if base.F64_gt(o, bA)|base.F64_lt(o, bA) != 1 {
		e = f
		goto c
	}
J:
	ai = 0
	e1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c1 == 7 {
		goto K
	}
	r = ai
L:
	if r == 0 {
		s = ai
		goto M
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bY
M:
	if s == 0 {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+4186464+s<<2&28)))
	if int32(uint32(N)>>16) != s {
		goto o
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aj = c + bZ
	ak = N & 65535
	al = ak << 3
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	am = aj + al + N&65528 + 8
	k = c2
N:
	p = *(*float64)(unsafe.Add(a, uint32(am)))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = k
	if 1 < uint64(k+-1) {
		goto O
	}
	bB = float64(0)
	if base.F64_gt(p, bB)|base.F64_lt(p, bB) == 1 {
		goto p
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = 4607182418800017408
	aX = 1
P:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	if eM != 0 {
		goto Q
	}
	fj = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	if base.I32_trunc_sat_f64_u(fj) == 0 {
		goto R
	}
Q:
	Fn10117(m)
	a = m.M
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eO
	Fn9116(m, b+3520, b+96)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
R:
	bs = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if aX == 0 {
		goto S
	}
	if bs == 0 {
		goto T
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eS
	Fn10004(m, l0, b+48, b+32)
	a = m.M
d:
	m.G0 = b + 3536
	return
a:
	return
h:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bM == 0 {
		goto U
	}
	aZ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aZ
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cN
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto d
D:
	if aY == 0 {
		goto h
	}
	cK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cL
	bL = Fn10003(m, b+976)
	a = m.M
	if bL != 0 {
		goto E
	}
	goto h
U:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
i:
	aX = 0
	goto P
G:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cW
	Fn9207(m, b+3520, b+928)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	L = c + base.I32_trunc_sat_f64_u(e0)
	bT = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(bT) < 3 {
		goto k
	}
	bU = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if uint32(bU) <= 2 {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(L)+4))
	i = *(*int64)(unsafe.Add(a, uint32(c+bV)+16))
	if i == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(i) {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = i
l:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if 1 < uint64(a5+-1) {
		goto W
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	bz = float64(0)
	if base.F64_gt(by, bz)|base.F64_lt(by, bz) == 1 {
		goto i
	}
	j = Z
	o = ac
	f = e
	goto j
f:
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(ae)
	a3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a3
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cT
	Fn9424(m, b+3520, b+896, e)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	eZ = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	Y = cU
	ab = eZ
	goto n
H:
	if h&4398046511104 == 0 {
		goto X
	}
	ag = b + 3520
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ag))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	cS = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	eY = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	X = cS
	bx = eY
Y:
	if base.I32_wrap_i64(X) != 0 {
		Y = X
		ab = bx
		goto n
	}
	goto f
X:
	X = int64(uint64(h)>>43) & 255
	bx = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto Y
k:
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = a4
	goto l
V:
	if i&4398046511104 != 0 {
		ah = b + 1216
		*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto l
W:
	if a5 == 0 {
		j = Z
		o = ac
		f = e
		goto j
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cY
	bW = Fn10003(m, b+912)
	a = m.M
	if bW != 0 {
		goto i
	}
	j = Z
	o = ac
	f = e
	goto j
I:
	if j == 0 {
		e = f
		goto c
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c0
	bX = Fn10003(m, b+880)
	a = m.M
	if bX == 0 {
		e = f
		goto c
	}
	goto J
K:
	r = base.I32_trunc_sat_f64_u(e1)
	goto L
o:
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c4
	Fn9162(m, b+3520, b+864, 214592, 4186464)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	am = b + 3520
	k = c5
	goto N
p:
	if base.I32_wrap_i64(j) != 6 {
		goto Z
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c9
	Fn8778(m, b+1200, b+704)
	a = m.M
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if 1 < uint64(a6+-1) {
		goto aa
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) == 1 {
		goto q
	}
r:
	aD = 0
	fb = *(*float64)(unsafe.Add(a, uint32(l2)))
	dP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dP == 7 {
		goto ab
	}
	B = aD
ac:
	if B == 0 {
		C = aD
		goto ad
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = cj
ad:
	if C == 0 {
		goto s
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+4186752+C<<2&28)))
	if int32(uint32(S)>>16) != C {
		goto s
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	aE = c + ck
	aF = S & 65535
	aG = aF << 3
	dQ = int64(*(*uint8)(unsafe.Add(a, uint32(aE+aF+aG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = dQ
	fc = *(*float64)(unsafe.Add(a, uint32(aE+aG+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = fc
ae:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dW
	aH = 0
	fd = *(*float64)(unsafe.Add(a, uint32(l2)))
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dX == 7 {
		goto af
	}
	D = aH
ag:
	if D == 0 {
		E = aH
		goto ah
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = cm
ah:
	if E == 0 {
		goto t
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+4186824+E<<2&28)))
	if int32(uint32(T)>>16) != E {
		goto t
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	aI = c + cn
	aJ = T & 65535
	aK = aJ << 3
	dY = int64(*(*uint8)(unsafe.Add(a, uint32(aI+aJ+aK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = dY
	fe = *(*float64)(unsafe.Add(a, uint32(aI+aK+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = fe
ai:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = be
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bd
	Fn9876(m, b+3520, b+512, b+496, b+480, b+464)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = d8
aj:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	ff = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	g = d9
	q = ff
ak:
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = g
	cq = base.B2i32(1 < uint64(g+-1))
	if 1 < uint64(g+-1) {
		goto al
	}
	bE = float64(0)
	if base.F64_gt(q, bE)|base.F64_lt(q, bE) == 1 {
		goto u
	}
e:
	if 1 < uint64(g+-1) {
		goto am
	}
	bG = float64(0)
	if base.F64_gt(q, bG)|base.F64_lt(q, bG) == 1 {
		goto v
	}
w:
	aM = 0
	fh = *(*float64)(unsafe.Add(a, uint32(l2)))
	eq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eq == 7 {
		goto an
	}
	F = aM
ao:
	if F == 0 {
		G = aM
		goto ap
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = cz
ap:
	if G == 0 {
		goto x
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+4186968+G<<2&28)))
	if int32(uint32(U)>>16) != G {
		goto x
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	aN = c + cA
	aO = U & 65535
	aP = aO << 3
	er = int64(*(*uint8)(unsafe.Add(a, uint32(aN+aO+aP&524224))))
	J = er
	aQ = aN + aP + U&65528 + 8
aq:
	ad = *(*float64)(unsafe.Add(a, uint32(aQ)))
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = J
	if J != 1 {
		goto ar
	}
	if k != 1 {
		goto b
	}
	if base.F64_eq(ad, p) != 0 {
		goto g
	}
	goto b
O:
	if k == 0 {
		goto b
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c7
	b1 = Fn10003(m, b+848)
	a = m.M
	if b1 == 0 {
		goto b
	}
	goto p
Z:
	du = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dv
	Fn10157(m, b+1296, b+832, 96720, 6236232)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	av = 0
	e6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dw == 7 {
		goto as
	}
	x = av
at:
	if x == 0 {
		y = av
		goto au
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = cc
au:
	if y == 0 {
		goto y
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+6236304+y<<2&28)))
	if int32(uint32(Q)>>16) != y {
		goto y
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aw = c + cd
	ax = Q & 65535
	ay = ax << 3
	dx = int64(*(*uint8)(unsafe.Add(a, uint32(aw+ax+ay&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = dx
	e7 = *(*float64)(unsafe.Add(a, uint32(aw+ay+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = e7
av:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dB
	az = 0
	e8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dC == 7 {
		goto aw
	}
	z = az
ax:
	if z == 0 {
		A = az
		goto ay
	}
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = cf
ay:
	if A == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+6236376+A<<2&28)))
	if int32(uint32(R)>>16) != A {
		goto z
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aA = c + cg
	aB = R & 65535
	aC = aB << 3
	dD = int64(*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = dD
	e9 = *(*float64)(unsafe.Add(a, uint32(aA+aC+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = e9
az:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bc
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bc
	Fn9933(m, b+3520, b+784, b+768, b+752, b+736, b+720)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	fa = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	g = dO
	q = fa
	goto ak
q:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a7
	Fn10157(m, b+1344, b+672, 96720, 4186536)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	an = 0
	e2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dc == 7 {
		goto aA
	}
	t = an
aB:
	if t == 0 {
		u = an
		goto aC
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = b4
aC:
	if u == 0 {
		goto A
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+4186608+u<<2&28)))
	if int32(uint32(O)>>16) != u {
		goto A
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	ao = c + b5
	ap = O & 65535
	aq = ap << 3
	dd = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = dd
	e3 = *(*float64)(unsafe.Add(a, uint32(ao+aq+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = e3
aD:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dh
	ar = 0
	e4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if di == 7 {
		goto aE
	}
	v = ar
aF:
	if v == 0 {
		w = ar
		goto aG
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = b7
aG:
	if w == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+4186680+w<<2&28)))
	if int32(uint32(P)>>16) != w {
		goto B
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	as = c + b8
	at = P & 65535
	au = at << 3
	dj = int64(*(*uint8)(unsafe.Add(a, uint32(as+at+au&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = dj
	e5 = *(*float64)(unsafe.Add(a, uint32(as+au+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = e5
aH:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ba
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ba
	Fn9933(m, b+1376, b+624, b+608, b+592, b+576, b+560)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto aj
aa:
	if a6 == 0 {
		goto r
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = db
	b2 = Fn10003(m, b+688)
	a = m.M
	if b2 == 0 {
		goto r
	}
	goto q
aA:
	t = base.I32_trunc_sat_f64_u(e2)
	goto aB
A:
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = df
	Fn9162(m, b+3520, b+656, 245536, 4186608)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto aD
aE:
	v = base.I32_trunc_sat_f64_u(e4)
	goto aF
B:
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dl
	Fn9162(m, b+3520, b+640, 245536, 4186680)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto aH
as:
	x = base.I32_trunc_sat_f64_u(e6)
	goto at
y:
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dz
	Fn9162(m, b+3520, b+816, 245536, 6236304)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto av
aw:
	z = base.I32_trunc_sat_f64_u(e8)
	goto ax
z:
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dF
	Fn9162(m, b+3520, b+800, 245536, 6236376)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto az
ab:
	B = base.I32_trunc_sat_f64_u(fb)
	goto ac
s:
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dS
	Fn9162(m, b+3520, b+544, 245536, 4186752)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto ae
af:
	D = base.I32_trunc_sat_f64_u(fd)
	goto ag
t:
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d0
	Fn9162(m, b+3520, b+528, 245536, 4186824)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto ai
aI:
	bm = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bm
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = n
	bn = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bn
	bo = 4691739123583549440
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bo
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = n
	bq = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = n
	Fn9118(m, b+1184, b+416, b+400, b+384, b+368)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ep
	Fn10015(m, b+352)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aL = base.I32_wrap_i64(g)
	if uint32(aL&-5) < 3 {
		goto e
	}
	if aL&-129 == 67 {
		goto e
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ed
	Fn10157(m, b+3520, b+432, 54560, 4186896)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 2
	bf = int64(*(*uint32)(unsafe.Add(a, uint32(b)+3528)))
	if bf == 6 {
		goto aJ
	}
	bF = float64(0)
aK:
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = bF
	if bf == 6 {
		goto aI
	}
	goto e
al:
	if g == 0 {
		goto e
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eb
	cr = Fn10003(m, b+448)
	a = m.M
	if cr == 0 {
		goto e
	}
	goto u
aJ:
	bF = float64(1)
	goto aK
v:
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if eg&4294967167 != 67 {
		goto aL
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = ei
aM:
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bg
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = l
	el = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = el
	fg = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = 4691742696996339712
	Fn10143(m, b+3520, 3, b+1072)
	a = m.M
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bi
	bj = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bj
	bk = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = l
	bl = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	Fn9118(m, b+1056, b+304, b+288, b+272, b+256)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = en
	Fn10015(m, b+240)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	if g == 0 {
		goto w
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ef
	ct = Fn10003(m, b+336)
	a = m.M
	if ct == 0 {
		goto w
	}
	goto v
aL:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ek
	Fn9072(m, b+3520, b+320)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto aM
an:
	F = base.I32_trunc_sat_f64_u(fh)
	goto ao
x:
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = et
	Fn9162(m, b+3520, b+224, 214592, 4186968)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	J = eu
	aQ = b + 3520
	goto aq
g:
	aS = 0
	fi = *(*float64)(unsafe.Add(a, uint32(l2)))
	eD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eD == 7 {
		goto aN
	}
	H = aS
aO:
	if H == 0 {
		I = aS
		goto aP
	}
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = cE
aP:
	if I == 0 {
		goto C
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+4187040+I<<2&28)))
	if int32(uint32(W)>>16) != I {
		goto C
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	aT = c + cF
	aU = W & 65535
	aV = aU << 3
	eE = int64(*(*uint8)(unsafe.Add(a, uint32(aT+aU+aV&524224))))
	aa = eE
	aW = aT + aV + W&65528 + 8
aQ:
	bH = *(*float64)(unsafe.Add(a, uint32(aW)))
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aa
	br = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = br
	if aa != br {
		goto aR
	}
	if base.F64_gt(bH, float64(0)) == 0 {
		e = f
		goto c
	}
	goto b
ar:
	V = base.I32_wrap_i64(J)
	aR = base.I32_wrap_i64(k)
	if aR&-129 != 67 {
		goto aS
	}
	if V&-129 == 67 {
		goto aT
	}
aS:
	if V != aR {
		goto b
	}
	if V != 4 {
		goto aU
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ey
	cC = Fn10146(m, b+208, b+192)
	a = m.M
	if cC == 0 {
		goto g
	}
	goto b
aT:
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eC
	cD = Fn10130(m, b+176, b+160)
	a = m.M
	if cD == 0 {
		goto b
	}
	goto g
aU:
	if base.I32_trunc_sat_f64_u(ad) == base.I32_trunc_sat_f64_u(p) {
		goto g
	}
	goto b
aN:
	H = base.I32_trunc_sat_f64_u(fi)
	goto aO
C:
	eF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eG
	Fn9162(m, b+3520, b+144, 454912, 4187040)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	aa = eH
	aW = b + 3520
	goto aQ
aR:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eL
	cH = Fn10149(m, b+128, b+112)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if cH != 1 {
		e = f
		goto c
	}
	goto b
S:
	if bs == 0 {
		goto aV
	}
	bt = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bt
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bt
	eV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eW
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto d
T:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eU
	goto d
aV:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
}
func Fn3818(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bb, b, bc, bd, be, B, bf, bg, bh, bi, bj, e, Q, y, R, l int32
	var n, bk, bl, C, u, S, bm, bn, T, bo, U, f, bp, bq, br, V int32
	var bs, bt, bu, bv, W, g, bw, bx, by, X, bz, bA, bB, bC, bD, D int32
	var bE, Y, z, bF, bG, bH, Z, A, aa, ab, E, bI, bJ, v, ac, ad int32
	var bK, bL, bM, ae, af, ag, ah, ai, bN, aj, ak, bO, bP, al, am, bQ int32
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, co, cp int32
	var c, F, cq, cr, an, cs, ct, cu, cv, cw, cx, h, ao, G, cy, ap int64
	var cz, cA, o, i, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM int64
	var cN, cO, cP, cQ, aq, ar, cR, as, cS, cT, cU, at, cV, cW, cX, cY int64
	var j, cZ, H, au, c0, c1, I, c2, c3, c4, c5, c6, c7, c8, c9, da int64
	var db, dc, dd, de, df, dg, dh, av, di, dj, dk, dl, dm, dn, do, dp int64
	var dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF int64
	var dG, dH, dI, dJ, dK, dL, dM, J, dN, dO, dP, aw, dQ, dR, ax, dS int64
	var ay, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7 int64
	var d8, az, p, aA, aB, aC, aD, d9, ea, eb, ec, K, ed, ee, ef, aE int64
	var eg, aF, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu int64
	var ev, ew, aG, ex, ey, L, ez, eA, eB, N, eC, aH, q, aI, aJ, aK int64
	var aL, eD, eE, eF, eG, aM, aN, eH, eI, aO, eJ, eK, aP, eL, eM, aQ int64
	var aR, r, aS, aT, aU, aV, eN, eO, aW, s, aX, aY, aZ, a0, eP, eQ int64
	var a1, t, a2, a3, a4, a5, eR, eS int64
	var eT, eU, eV, eW, a6, d, eX, eY, a7, eZ, O, e0, w, e1, e2, k float64
	var x, e3, e4, a8, P, a9, ba, e5, e6, e7, e8, e9, fa, fb, fc, fd float64
	var fe float64
	_, _ = bk, bl
	bb = m.G0
	b = bb - 3872
	m.G0 = b
	if 33030144 <= uint32(b+1808) {
		goto q
	}
	bc = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bc-(b+1808)) < 131073 {
		goto q
	}
	Fn8678(m, b+1808)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
q:
	c = 0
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
	Fn3817(m, l0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if F == 0 {
		goto d
	}
	eT = *(*float64)(unsafe.Add(a, uint32(l2)))
	B = base.I32_trunc_sat_f64_u(eT)
	if F != 7 {
		goto I
	}
	if B == 0 {
		goto d
	}
I:
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cr
	Fn10157(m, b+1792, b+1232, 292424, 3646680)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	if an == 0 {
		goto r
	}
	if an != 7 {
		goto J
	}
	eU = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	if base.I32_trunc_sat_f64_u(eU) == 0 {
		goto r
	}
J:
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ct
	Fn10157(m, b+3856, b+1216, 292424, 3646752)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+3864))
	if bh != 2 {
		goto s
	}
	eV = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	if base.I32_trunc_sat_f64_u(eV) != 0 {
		goto s
	}
r:
	cu = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cv
	Fn9551(m, b+3856, b+1120)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cx
	bj = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	eW = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	Q = base.I32_trunc_sat_f64_u(eW)
	y = e + Q
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if R < 1 {
		goto t
	}
	l = e + B
	a6 = base.F64_convert_i32_u(B)
	n = base.I32_wrap_i64(F)
	bk = base.B2i32(n != 72)
	bl = base.B2i32(n&-129 != 67)
	C = e
	u = bj
	S = R
K:
	if uint32(S) <= uint32(u) {
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(bm) <= uint32(u) {
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h = *(*int64)(unsafe.Add(a, uint32(C+bn)))
	if h == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(h) {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = h
h:
	G = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = G
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cy
	if base.I32_wrap_i64(G) != 0 {
		o = G
		goto M
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(Q)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ap
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cz
	Fn9424(m, b+1776, b+1104, u)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	o = cA
M:
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = o
	d = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = d
	if n != 72 {
		goto N
	}
	if o != 1 {
		goto i
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto u
	}
	f = base.I32_trunc_sat_f64_u(d)
O:
	if 2147483646 < uint32(f) {
		goto v
	}
	if base.F64_ne(d, base.F64_convert_i32_u(f)) != 0 {
		goto v
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(bp) <= uint32(f) {
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(bq) <= uint32(f) {
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(l)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+br+f<<3)))
	if i == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(i) {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = i
k:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ar
	cR = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = cR
	if base.I32_wrap_i64(ar) != 0 {
		goto Q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = a6
	as = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = as
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cS
	Fn9424(m, b+1728, b+992, f)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
Q:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cU
l:
	at = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	if at == 0 {
		goto c
	}
	if at != 7 {
		goto R
	}
	eX = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	if base.I32_trunc_sat_f64_u(eX) == 0 {
		goto c
	}
R:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = cY
	if n != 72 {
		goto S
	}
	if o != 1 {
		goto m
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto w
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto w
	}
	g = base.I32_trunc_sat_f64_u(d)
T:
	if 2147483646 < uint32(g) {
		goto x
	}
	if base.F64_ne(d, base.F64_convert_i32_u(g)) != 0 {
		goto x
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(bw) <= uint32(g) {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(bx) <= uint32(g) {
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(l)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+by+g<<3)))
	if j == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(j) {
		goto U
	}
	I = 1
	O = base.F64_reinterpret_i64(j)
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = O
n:
	av = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1736)))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+1720))
	if bD != 1 {
		goto V
	}
	D = base.I32_wrap_i64(av)
	if D == 72 {
		goto W
	}
	if D == 81 {
		goto X
	}
	if D != 0 {
		goto Y
	}
	Fn10017(m, 42, 96824)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
z:
	a1 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = a1
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = t
	a2 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = a2
	a3 = 4689097821775724544
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = a3
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = t
	a5 = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	Fn9118(m, b+1312, b+64, b+48, b+32, b+16)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b))) = eS
	Fn10015(m, b)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aW = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aW
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = s
	aX = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aX
	aY = 4689095072996655104
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aY
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = s
	a0 = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	Fn9118(m, b+1392, b+160, b+144, b+128, b+112)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eQ
	Fn10015(m, b+96)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aR = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aR
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = r
	aS = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aS
	aT = 4689093561168166912
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aT
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = r
	aV = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = r
	Fn9118(m, b+1472, b+256, b+240, b+224, b+208)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eO
	Fn10015(m, b+192)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = b + 3872
	return
b:
	eF = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eG
	Fn10157(m, b+3856, b+304, 139232, 3647688)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aM
	cg = Fn10129(m, b+288, 268952, 8)
	a = m.M
	if cg == 0 {
		goto d
	}
	eH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eI
	Fn10157(m, b+3856, b+272, 310720, 3647760)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	if aO == 0 {
		goto Z
	}
	if aO != 7 {
		goto B
	}
	fc = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	if base.I32_trunc_sat_f64_u(fc) != 0 {
		goto B
	}
Z:
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eK
	Fn10157(m, b+3856, b+176, 310752, 3647832)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	if aP == 0 {
		goto aa
	}
	if aP != 7 {
		goto A
	}
	fd = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	if base.I32_trunc_sat_f64_u(fd) != 0 {
		goto A
	}
aa:
	eL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eM
	Fn10157(m, b+3856, b+80, 310784, 3647904)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	if aQ == 0 {
		goto d
	}
	if aQ != 7 {
		goto z
	}
	fe = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	if base.I32_trunc_sat_f64_u(fe) != 0 {
		goto z
	}
	goto d
o:
	ev = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ew
	Fn10157(m, b+3856, b+656, 263352, 3647472)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	if aG == 0 {
		goto p
	}
	if aG != 7 {
		goto ab
	}
	e9 = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	if base.I32_trunc_sat_f64_u(e9) == 0 {
		goto p
	}
ab:
	ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ey
	Fn10157(m, b+3856, b+640, 262312, 3647544)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = L
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ez
	if L == 0 {
		goto p
	}
	if L != 7 {
		goto b
	}
	fa = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	if base.I32_trunc_sat_f64_u(fa) != 0 {
		goto b
	}
p:
	eA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eB
	Fn10157(m, b+3856, b+624, 262312, 3647616)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = N
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = eC
	if N == 0 {
		goto b
	}
	if N != 7 {
		goto ac
	}
	fb = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	if base.I32_trunc_sat_f64_u(fb) == 0 {
		goto b
	}
ac:
	aH = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aH
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = q
	aI = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aI
	aJ = 4689092186778632192
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aJ
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = q
	aL = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = q
	Fn9118(m, b+1552, b+608, b+592, b+576, b+560)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eE
	Fn10015(m, b+544)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ec
	Fn10157(m, b+3856, b+464, 263352, 3647184)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = K
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ed
	if K == 0 {
		goto ad
	}
	if K != 7 {
		goto b
	}
	e7 = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	if base.I32_trunc_sat_f64_u(e7) != 0 {
		goto b
	}
ad:
	ee = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ef
	Fn10157(m, b+3856, b+448, 262312, 3647256)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aE
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = 0
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = aF
	if aE != aF {
		goto ae
	}
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	if base.F64_gt(e8, float64(0)) != 0 {
		goto C
	}
	goto b
s:
	az = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = az
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = p
	aA = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aA
	aB = 4689091224705957888
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aB
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = p
	aD = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = p
	Fn9118(m, b+1680, b+1200, b+1184, b+1168, b+1152)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ea
	Fn10015(m, b+1136)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn10017(m, 42, 96824)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn10017(m, 42, 96824)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	dL = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dM
	Fn10157(m, b+3856, b+672, 263336, 3646824)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = J
	dN = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = dN
	ba = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	if J != 1 {
		goto ah
	}
	if base.F64_eq(ba, float64(1)) != 0 {
		goto D
	}
	goto o
g:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = ao
	goto h
L:
	if h&4398046511104 != 0 {
		T = b + 3856
		*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto h
j:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = aq
	goto k
i:
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cO
	Fn9878(m, b+3856, b+1056, b+1040)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cQ
	goto l
N:
	if n&-129 != 67 {
		goto i
	}
	if o != 1 {
		goto i
	}
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cI
	Fn9060(m, b+3856, b+1088, b+1072)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cK
	goto l
u:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ai
	}
	U = 0
aj:
	f = U
	goto O
ai:
	U = -1
	goto aj
v:
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cE
	Fn9878(m, b+1744, b+1024, b+1008)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto l
P:
	if i&4398046511104 != 0 {
		V = b + 3856
		*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto k
c:
	al = u + 1
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	if al < am {
		C = C + 8
		u = al
		S = am
		goto K
	}
	goto t
m:
	dc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = df
	Fn9878(m, b+3856, b+944, b+928)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dh
	goto n
S:
	if n&-129 != 67 {
		goto m
	}
	if o != 1 {
		goto m
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c9
	Fn9060(m, b+3856, b+976, b+960)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = db
	goto n
w:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ak
	}
	W = 0
al:
	g = W
	goto T
ak:
	W = -1
	goto al
x:
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c5
	Fn9878(m, b+1696, b+912, b+896)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto n
e:
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = a6
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = au
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c0
	Fn9424(m, b+3856, b+880, g)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	eZ = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	I = c1
	O = eZ
	goto y
U:
	if j&4398046511104 == 0 {
		goto am
	}
	X = b + 3856
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	eY = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	H = cZ
	a7 = eY
an:
	if base.I32_wrap_i64(H) != 0 {
		I = H
		O = a7
		goto y
	}
	goto e
am:
	H = int64(uint64(j)>>43) & 255
	a7 = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto an
V:
	if av == 0 {
		goto ag
	}
	dF = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dK
	Fn9292(m, b+3856, b+864, b+848, b+832)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto c
Y:
	dz = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dE
	Fn9292(m, b+3856, b+720, b+704, b+688)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto c
X:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	if dq != 1 {
		goto ao
	}
	e1 = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	k = e1
ap:
	x = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	if base.F64_gt(x, float64(-1)) == 0 {
		goto E
	}
	if base.F64_lt(x, float64(4.294967296e+09)) == 0 {
		goto E
	}
	A = base.I32_trunc_sat_f64_u(x)
aq:
	if base.F64_ne(x, base.F64_convert_i32_u(A)) != 0 {
		goto c
	}
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	aa = e + base.I32_trunc_sat_f64_u(e3)
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab != -1 {
		ai = ab
		goto ar
	}
	dv = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dw
	E = b + 800
	bI = 0
	bJ = m.G0
	v = bJ - 16
	m.G0 = v
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	e4 = *(*float64)(unsafe.Add(a, uint32(E)))
	ad = ac + base.I32_trunc_sat_f64_u(e4)
	bK = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(bK-bL+ac)))
	if bM&2147483647 == 2147483646 {
		ah = bI
		goto as
	}
	dx = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(v))) = dy
	ae = Fn9061(m, v)
	a = m.M
	af = 0
	if af < ae {
		goto at
	}
	ag = af
au:
	ah = ag
as:
	m.G0 = v + 16
	ai = ah
ar:
	if uint32(ai) <= uint32(A) {
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto av
	}
	ak = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
aw:
	*(*uint8)(unsafe.Add(a, uint32(e+bN+A)+4)) = uint8(ak)
	goto c
W:
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	w = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	if base.F64_gt(w, float64(-1)) == 0 {
		goto F
	}
	if base.F64_lt(w, float64(4.294967296e+09)) == 0 {
		goto F
	}
	z = base.I32_trunc_sat_f64_u(w)
ax:
	if 2147483646 < uint32(z) {
		goto G
	}
	if base.F64_ne(w, base.F64_convert_i32_u(z)) != 0 {
		goto G
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dj
	Fn10112(m, base.I32_trunc_sat_f64_u(e0), z, b+736)
	a = m.M
	goto c
F:
	if base.F64_gt(w, float64(0)) != 0 {
		goto ay
	}
	Y = 0
az:
	z = Y
	goto ax
ay:
	Y = -1
	goto az
G:
	dk = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dp
	Fn9292(m, b+3856, b+784, b+768, b+752)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto c
ao:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+1704))
	if bG != 1 {
		goto aA
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = ds
aB:
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	k = e2
	goto ap
aA:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = du
	Fn9062(m, b+3856, b+816)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto aB
E:
	if base.F64_gt(x, float64(0)) != 0 {
		goto aC
	}
	Z = 0
aD:
	A = Z
	goto aq
aC:
	Z = -1
	goto aD
at:
	ag = ae
	goto au
av:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		aj = 0
		goto aE
	}
	a8 = float64(4.294967296e+09)
	P = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), a8)), k)
	if base.F64_lt(P, float64(0)) != 0 {
		goto aF
	}
	a9 = P
aG:
	aj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a9))
aE:
	ak = aj
	goto aw
aF:
	a9 = base.F64_add(P, a8)
	goto aG
D:
	dO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dP
	Fn10157(m, b+3856, b+528, 262312, 3646896)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	if aw == 0 {
		goto aH
	}
	if aw != 7 {
		goto f
	}
	e5 = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	if base.I32_trunc_sat_f64_u(e5) != 0 {
		goto f
	}
aH:
	dQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dR
	Fn10157(m, b+3856, b+512, 263352, 3646968)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ax
	dS = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = 0
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = ay
	if ax != ay {
		goto aI
	}
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	if base.F64_gt(e6, float64(0)) != 0 {
		goto H
	}
	goto f
ah:
	if base.I32_wrap_i64(J) != 1 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(ba) != 1 {
		goto o
	}
	goto D
H:
	dX = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d0
	Fn10157(m, b+3856, b+352, 263352, 3647040)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = d2
	bW = *(*int32)(unsafe.Add(a, uint32(b)+1784))
	if bW == 0 {
		goto af
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d6
	Fn9166(m, b+3856, b+336, 262312, b+320, 3647112, 1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = d8
	goto b
aI:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dW
	bT = Fn10149(m, b+496, b+480)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT != 1 {
		goto f
	}
	goto H
C:
	el = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eo
	Fn10157(m, b+3856, b+400, 262312, 3647328)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eq
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+1752))
	if b7 == 0 {
		goto aJ
	}
	er = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eu
	Fn9166(m, b+1712, b+384, 263352, b+368, 3647400, 1)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto b
ae:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ek
	b4 = Fn10149(m, b+432, b+416)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 != 1 {
		goto b
	}
	goto C
aJ:
	Fn10017(m, 42, 96824)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var an, b, ao, ap, f, c, n, S, T, aq, ar, U, V, as, at, au int32
	var d, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, W, g, o, X, bi, bj, bk, bl, bm, h, p, Y, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var e, x, Z, bV, bW, bX, bY, bZ, b0, b1, b2, b3, aa, b4, y, z int64
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck int64
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int64
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int64
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int64
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm int64
	var dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int64
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS int64
	var dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8 int64
	var d9, ea, ab, ac, eb, ec, i, ed, q, ee, ef, eg, r, A, eh, ei int64
	var ej, ek, ad, el, em, en, eo, ep, eq, er, es, et, j, eu, s, ev int64
	var ew, ex, t, B, ey, ez, eA, eB, ae, eC, eD, eE, eF, eG, eH, eI int64
	var eJ, eK, k, eL, u, af, ag, eM, ah, eN, eO, eP, eQ, v, w, eR int64
	var eS, eT, eU, eV, eW, eX, eY, ai, aj, eZ, e0, e1, e2, e3, e4, l int64
	var e5, C, e6, e7, e8, e9, ak int64
	var fa, fb, fc, D, E, F, G, H, I, J, K, L, N, al, am, O float64
	var P, Q, R float64
	an = m.G0
	b = an - 3360
	m.G0 = b
	if 33030144 <= uint32(b+1312) {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ao-(b+1312)) < 131073 {
		goto c
	}
	Fn8678(m, b+1312)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = e
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, l1, 1)
	a = m.M
	n = f + c
	fa = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = fa
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(x)
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto m
	}
	Fn10056(m, c)
	a = m.M
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(S)
	T = f + S
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[38]))))
	fb = *(*float64)(unsafe.Add(a, uint32(T)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = Z
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bV
	Fn10157(m, b+1232, b+1088, 127168, 5821656)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = b3
	Fn9876(m, b+1216, b+1072, b+1056, b+1040, b+1024)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(U)
	V = f + U
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(V)+2816)))
	fc = *(*float64)(unsafe.Add(a, uint32(V)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aa
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = b4
	Fn10157(m, b+1168, b+1008, 127168, 5821728)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = y
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = y
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ca
	Fn9876(m, b+1168, b+992, b+976, b+960, b+944)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cc
	au = 0
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	av = Fn10113(m, d+7011, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(av)
	aw = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if aw == au {
		goto n
	}
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cg
	Fn9166(m, b+1168, b+928, 250352, b+912, 5821872, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ck
	ay = Fn10113(m, d+7012, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(ay)
	az = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if az == 0 {
		goto o
	}
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = co
	Fn9166(m, b+1168, b+896, 468432, b+880, 5822016, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cs
	aB = Fn10113(m, d+7013, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if aC == 0 {
		goto p
	}
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cw
	Fn9166(m, b+1168, b+864, 56584, b+848, 5822160, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cA
	aE = Fn10113(m, d+7014, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if aF == 0 {
		goto q
	}
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cE
	Fn9166(m, b+1168, b+832, 250344, b+816, 5822304, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cI
	aH = Fn10113(m, d+7015, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if aI == 0 {
		goto r
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cM
	Fn9166(m, b+1168, b+800, 468440, b+784, 5822448, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cQ
	aK = Fn10113(m, d+7016, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(aK)
	aL = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if aL == 0 {
		goto s
	}
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cU
	Fn9166(m, b+1168, b+768, 56576, b+752, 5822592, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cY
	aN = Fn10113(m, d+7017, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(aN)
	aO = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if aO == 0 {
		goto t
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c2
	Fn9166(m, b+1168, b+736, 215848, b+720, 5822736, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c6
	aQ = Fn10113(m, d+7018, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(aQ)
	aR = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if aR == 0 {
		goto u
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = da
	Fn9166(m, b+1168, b+704, 838840, b+688, 5822880, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = de
	aT = Fn10113(m, d+7019, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(aT)
	aU = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if aU == 0 {
		goto v
	}
	df = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = di
	Fn9166(m, b+1168, b+672, 729296, b+656, 5823024, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dm
	aW = Fn10113(m, d+7020, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(aW)
	aX = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if aX == 0 {
		goto w
	}
	dn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dq
	Fn9166(m, b+1168, b+640, 729208, b+624, 5823168, 1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = du
	aZ = Fn10113(m, d+7021, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(aZ)
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if a0 == 0 {
		goto x
	}
	dv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dy
	Fn9166(m, b+1168, b+608, 729192, b+592, 5823312, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dC
	a2 = Fn10113(m, d+7022, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(a2)
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if a3 == 0 {
		goto y
	}
	dD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dG
	Fn9166(m, b+1168, b+576, 729224, b+560, 5823456, 1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dK
	a5 = Fn10113(m, d+7023, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if a6 == 0 {
		goto z
	}
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dO
	Fn9166(m, b+1168, b+544, 729160, b+528, 5823600, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dS
	a8 = Fn10113(m, d+7024, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(a8)
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if a9 == 0 {
		goto A
	}
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dW
	Fn9166(m, b+1168, b+512, 838848, b+496, 5823744, 1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d0
	bb = Fn10113(m, d+7025, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(bb)
	bc = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if bc == 0 {
		goto B
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d4
	Fn9166(m, b+1168, b+480, 838856, b+464, 5823816, 1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d8
	Fn10157(m, b+1264, b+448, 721928, 5823888)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ea
	Fn10157(m, b+1248, b+432, 723760, 5823960)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ac
	eb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ab
	Fn10157(m, b+1168, b+416, 725136, 5824032)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = i
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ed
	if i == 0 {
		goto C
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	if i != 7 {
		q = i
		E = D
		goto d
	}
	if base.I32_trunc_sat_f64_u(D) != 0 {
		q = i
		E = D
		goto d
	}
C:
	q = 1
	E = math.Float64frombits(uint64(0xfff0000000000000))
d:
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = q
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eg
	Fn10157(m, b+1168, b+400, 748008, 5824104)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if r == 0 {
		goto D
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	if r != 7 {
		A = r
		G = F
		goto e
	}
	if base.I32_trunc_sat_f64_u(F) != 0 {
		A = r
		G = F
		goto e
	}
D:
	A = 1
	G = math.Float64frombits(uint64(0xfff0000000000000))
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = G
	W = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	g = Fn10049(m, W, 72)
	a = m.M
	o = f + g
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = g + 16
	X = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ei
	Fn10109(m, g, X, b+384)
	a = m.M
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ek
	Fn10109(m, g, 1, b+368)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(g)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ad
	el = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = el
	Fn8761(m, b+1296, b+352)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if bj == 0 {
		goto E
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ep
	Fn9166(m, b+1168, b+336, 838872, b+320, 5824176, 1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = et
	Fn10157(m, b+1168, b+304, 724936, 5824248)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = j
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eu
	if j == 0 {
		goto F
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	if j != 7 {
		s = j
		I = H
		goto f
	}
	if base.I32_trunc_sat_f64_u(H) != 0 {
		s = j
		I = H
		goto f
	}
F:
	s = 1
	I = math.Float64frombits(uint64(0x7ff0000000000000))
f:
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = s
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ex
	Fn10157(m, b+1168, b+288, 747808, 5824320)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if t == 0 {
		goto G
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	if t != 7 {
		B = t
		K = J
		goto g
	}
	if base.I32_trunc_sat_f64_u(J) != 0 {
		B = t
		K = J
		goto g
	}
G:
	B = 1
	K = math.Float64frombits(uint64(0x7ff0000000000000))
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = K
	h = Fn10049(m, W, 72)
	a = m.M
	p = f + h
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = h + 16
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ez
	Fn10109(m, h, Y, b+272)
	a = m.M
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eB
	Fn10109(m, h, 1, b+256)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(h)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ae
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eC
	Fn8762(m, b+1280, b+240)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if bo == 0 {
		goto H
	}
	eD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eG
	Fn9166(m, b+1168, b+224, 838888, b+208, 5824392, 1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eK
	Fn10157(m, b+1168, b+192, 444352, 5824464)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = k
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eL
	if k == 0 {
		goto I
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	if k != 7 {
		u = k
		N = L
		goto h
	}
	if base.I32_trunc_sat_f64_u(L) != 0 {
		u = k
		N = L
		goto h
	}
I:
	u = 195
	N = float64(0)
h:
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = u
	af = 4686656493645201408
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = af
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eM
	Fn9889(m, b+1216, b+176, b+160)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if 1 < uint64(ah+-1) {
		goto J
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) != 1 {
		goto b
	}
i:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if bv == 0 {
		goto K
	}
	eV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eY
	Fn9166(m, b+1168, b+96, 838904, b+80, 5824608, 1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if x&4294967295 == 0 {
		goto L
	}
	ai = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ai
	aj = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aj
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	Fn9166(m, b+1168, b+64, 431824, b+48, 5824680, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e4
	Fn10157(m, b+1168, b+32, 444352, 5824752)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = l
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = e5
	if l == 0 {
		goto M
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	if l != 7 {
		C = l
		R = Q
		goto j
	}
	if base.I32_trunc_sat_f64_u(Q) != 0 {
		C = l
		R = Q
		goto j
	}
M:
	C = 7
	R = float64(0)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = R
	bz = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if bz == 0 {
		goto N
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b))) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e9
	Fn9166(m, b+1168, b+16, 444352, b, 5824824, 1)
	a = m.M
	bA = m.ExcPending
	if bA == 0 {
		ak = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
		*(*int64)(unsafe.Add(a, uint32(l0))) = ak
		m.G0 = b + 3360
		return
	}
a:
	return
N:
	Fn10017(m, 42, 96824)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn10017(m, 42, 96824)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn10017(m, 42, 96824)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn10017(m, 42, 96824)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn10017(m, 42, 96824)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn10017(m, 42, 96824)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn10017(m, 42, 96824)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn10017(m, 42, 96824)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn10017(m, 42, 96824)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn10017(m, 42, 96824)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn10017(m, 42, 96824)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn10017(m, 42, 96824)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn10017(m, 42, 96824)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn10017(m, 42, 96824)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn10017(m, 42, 96824)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn10017(m, 42, 96824)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn10017(m, 42, 96824)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn10017(m, 42, 96824)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn10017(m, 42, 96824)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn10017(m, 42, 96824)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eQ
	Fn10157(m, b+1168, b+128, 729160, 5824536)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if v == 0 {
		goto O
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	if v != 7 {
		w = v
		P = O
		goto k
	}
	if base.I32_trunc_sat_f64_u(O) != 0 {
		w = v
		P = O
		goto k
	}
O:
	w = 1
	P = float64(0.5)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = w
	if base.I32_wrap_i64(w) == 1 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = 0
l:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eU
	goto i
J:
	if ah == 0 {
		goto b
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eO
	bs = Fn10003(m, b+144)
	a = m.M
	if bs != 0 {
		goto i
	}
	goto b
P:
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eS
	Fn9475(m, b+1168, b+112)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn4061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bq, b, br, bs, bt, bu, bv, g, u, S, x, f, T, bw, bx, U int32
	var by, y, bz, bA, bB, V, bC, bD, h, s, bE, W, bF, bG, X, z int32
	var bH, bI, bJ, Y, bK, bL, bM, Z, bN, bO, bP, bQ, bR, bS, bT, aa int32
	var ab, A, B, bU, bV, bW, bX, i, bY, bZ, b0, b1, C, ac, j, b2 int32
	var b3, ad, b4, b5, b6, b7, b8, D, ae, k, b9, ca, af, cb, cc, ag int32
	var l, ah, cd, ce, cf, cg, ch, ai, aj, E, F, ci, cj, ak, n, al int32
	var ck, cl, cm, cn, co, cp, cq, am, G, cr, cs, d, ct int32
	var c, cu, cv, an, ao, cw, cx, cy, cz, o, cA, cB, cC, cD, p, ap int64
	var aq, cE, cF, ar, as, cG, at, cH, cI, H, au, av, cJ, cK, aw, ax int64
	var I, ay, cL, cM, cN, cO, cP, v, q, J, az, cQ, cR, aA, aB, aC int64
	var cS, cT, cU, cV, aD, aE, cW, aF, cX, cY, cZ, K, c0, aG, aH, c1 int64
	var c2, c3, c4, aI, aJ, aK, aL, c5, c6, w, t, c7, c8, c9, da, db int64
	var aM, aN, dc, dd, aO, aP, aQ, L, de, df, dg, dh, di, dj, dk, dl int64
	var dm, dn, aR, aS, do, dp, r, aT, dq, aU, aV, dr, ds, aW, aX, dt int64
	var du, aY, aZ, dv, dw, dx, a0, dy, dz, dA, dB, dC, dD, dE, a1, a2 int64
	var dF, dG, dH, dI, dJ, a3, a4, dK, dL, dM, dN, dO, dP, dQ, dR, dS int64
	var dT, dU, dV, dW, a5, a6, dX, dY, N, dZ, a7, a8, O, d0, d1, d2 int64
	var d3, d4, d5, d6, d7, d8, d9, ea, eb, a9, ba, ec, ed, ee, ef, eg int64
	var eh, ei, ej, ek, el, em, en, eo, bb, bc, bd, be, ep, eq, er, es int64
	var P, et, bf, eu, ev, ew, ex, ey, ez, eA, eB, e, eC, eD, eE, eF int64
	var eG int64
	var eH, bg, eI, bh, bi, eJ, eK, eL, eM, bj, Q, R, eN, eO, bk, bl float64
	var eP, eQ, eR, eS, eT, bm, bn, eU, bo, bp, eV float64
	bq = m.G0
	b = bq - 3552
	m.G0 = b
	if 33030144 <= uint32(b+1504) {
		goto p
	}
	br = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(br-(b+1504)) < 131073 {
		goto p
	}
	Fn8678(m, b+1504)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
p:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = c
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cv
	Fn10157(m, b+1472, b+1072, 623672, 4779312)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = an
	eH = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	ao = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1480)))
	if ao == 72 {
		goto t
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cx
	Fn9115(m, b+1456, b+1056)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cz
	Fn10116(m, b+1040)
	a = m.M
t:
	bv = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	u = g + l1
	S = base.I32_trunc_sat_f64_u(eH)
	x = g + S
	bg = base.F64_convert_i32_u(l1)
	f = bv
c:
	if ao != 72 {
		goto u
	}
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	if T <= f {
		goto e
	}
	if uint32(T) <= uint32(f) {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(bw) <= uint32(f) {
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(x)+4))
	o = *(*int64)(unsafe.Add(a, uint32(g+bx+f<<3)))
	if o == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(o) {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = o
g:
	as = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = as
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cG
	if base.I32_wrap_i64(as) != 0 {
		goto w
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(S)
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = at
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cH
	Fn9424(m, b+1424, b+992, f)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
w:
	h = f + 1
h:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cI
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = H
	au = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = au
	s = base.I32_wrap_i64(au)
	if uint32(s+-80) < 12 {
		J = H
		goto q
	}
	eJ = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	av = 0
	if s == 72 {
		v = av
		goto i
	}
	if s == 195 {
		v = av
		goto i
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cK
	Fn9115(m, b+1232, b+976)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aw
	Fn10116(m, b+960)
	a = m.M
	eK = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	W = base.I32_trunc_sat_f64_u(eK)
	I = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	ay = I & 4294967295
	if ay != 0 {
		goto x
	}
	if W == 0 {
		v = I
		goto i
	}
x:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cM
	Fn8912(m, b+1232, b+928)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cO
	Fn9207(m, b+1232, b+912)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	eL = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	Z = base.B2i32(ay == 0) | base.B2i32(W != 0)
	bj = eL
	aG = cP
	aH = I
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = bj
	if aH != 0 {
		goto z
	}
	if Z == 0 {
		goto A
	}
z:
	Fn10117(m)
	a = m.M
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c2
	Fn9116(m, b+1232, b+832)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
A:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c4
	Fn10157(m, b+1232, b+816, 183536, 4779384)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aI
	Fn10157(m, b+1232, b+800, 111736, 4779456)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aL
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aK
	Fn9900(m, b+1232, b+784, b+768)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if w == 0 {
		goto B
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	if w != 7 {
		R = Q
		t = w
		goto r
	}
	if base.I32_trunc_sat_f64_u(Q) != 0 {
		R = Q
		t = w
		goto r
	}
B:
	R = float64(0)
	t = 7
r:
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = t
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = c7
	if base.I32_wrap_i64(t) != 7 {
		goto C
	}
	eN = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	if base.I32_trunc_sat_f64_u(eN) == 0 {
		goto j
	}
C:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+1496))
	if bR != 7 {
		goto s
	}
	eO = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	if base.I32_trunc_sat_f64_u(eO) != 0 {
		goto s
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = c9
	f = h
	goto c
a:
	return
b:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if eC != 0 {
		goto D
	}
	eV = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	if base.I32_trunc_sat_f64_u(eV) == 0 {
		goto E
	}
D:
	Fn10117(m)
	a = m.M
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b))) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eE
	Fn9116(m, b+1232, b)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
E:
	if d == 0 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
G:
	m.G0 = b + 3552
	return
e:
	e = 0
	d = 0
	goto b
H:
	e = 7
	d = 1
	goto b
f:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ar
	goto g
u:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cB
	Fn9207(m, b+1232, b+1024)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cD
	eI = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	y = g + base.I32_trunc_sat_f64_u(eI)
	bz = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(bz) < 3 {
		goto k
	}
	bA = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(bA) <= 2 {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(y)+4))
	p = *(*int64)(unsafe.Add(a, uint32(g+bB)+16))
	if p == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(p) {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = p
l:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if 1 < uint64(aq+-1) {
		goto J
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	bi = float64(0)
	if base.F64_gt(bh, bi)|base.F64_lt(bh, bi) == 1 {
		goto e
	}
	h = f
	goto h
v:
	if o&4398046511104 != 0 {
		U = b + 1232
		*(*int64)(unsafe.Add(a, uint32(U)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto g
k:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ap
	goto l
I:
	if p&4398046511104 != 0 {
		V = b + 1200
		*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto l
J:
	if aq == 0 {
		h = f
		goto h
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cF
	bC = Fn10003(m, b+1008)
	a = m.M
	if bC != 0 {
		goto e
	}
	h = f
	goto h
m:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	eM = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	Z = 0
	bj = eM
	aG = c0
	aH = K
	goto y
d:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aE
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cW
	if base.I32_wrap_i64(aE) != 0 {
		goto K
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(X)
	aF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aF
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cX
	Fn9424(m, b+1376, b+944, 1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
K:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cZ
	K = v
	goto m
n:
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aD
	goto d
q:
	if s&-129 != 67 {
		goto L
	}
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = az
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cR
	aA = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = az
	Fn9060(m, b+1392, b+864, b+848)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	K = J
	goto m
i:
	if s != 72 {
		J = v
		goto q
	}
	X = base.I32_trunc_sat_f64_u(eJ)
	z = g + X
	bH = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(bH) < 2 {
		goto n
	}
	bI = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(bI) <= 1 {
		goto n
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	q = *(*int64)(unsafe.Add(a, uint32(g+bJ)+8))
	if q == 0 {
		goto n
	}
	if !(18444492273895866367 < uint64(q)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1232)) = q
		goto d
	}
	if q&4398046511104 != 0 {
		Y = b + 1232
		*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto d
L:
	aB = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aB
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aC
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aC
	Fn9878(m, b+1232, b+896, b+880)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cV
	K = J
	goto m
j:
	goto H
s:
	da = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = db
	Fn10157(m, b+1232, b+752, 139696, 4779528)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aM
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dd
	Fn10157(m, b+1344, b+736, 139696, 4779600)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	bl = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if aP != 1 {
		goto M
	}
	aa = 1
	aQ = 7
	if aO != 1 {
		e = aQ
		d = aa
		goto b
	}
	if base.F64_eq(bk, bl) == 0 {
		e = aQ
		d = aa
		goto b
	}
o:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dn
	Fn10157(m, b+1232, b+656, 139696, 4779672)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aR
	bX = Fn10129(m, b+640, 595928, 9)
	a = m.M
	if bX != 0 {
		goto N
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dp
	i = 1
	r = 7
	bY = Fn10129(m, b+336, 595816, 10)
	a = m.M
	if bY == 0 {
		e = r
		d = i
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = bg
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(u)+1120)))
	eP = *(*float64)(unsafe.Add(a, uint32(u)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aT
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dq
	Fn10157(m, b+1232, b+320, 487464, 4780032)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aU
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ds
	Fn10157(m, b+1232, b+304, 139696, 4780104)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aW
	b1 = Fn10129(m, b+288, 595816, 10)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_s(b1)
	C = Fn10106(m, 0, 2)
	a = m.M
	ac = 3
	Fn9120(m, b+1232, ac)
	a = m.M
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = du
	eQ = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	j = g + base.I32_trunc_sat_f64_u(eQ)
	b2 = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(b2)
	b3 = 1799
	*(*uint16)(unsafe.Add(a, uint32(j)+17)) = uint16(b3)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4688354277037441024
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = aY
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = aY
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41])))
	if ad != 0 {
		goto O
	}
	b4 = Fn10115(m, 636032)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(b4)
	aZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aZ
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dx
	Fn9394(m, b+1232, b+272, 2388264, b+256)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
P:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d9
	Fn10112(m, C, 0, b+240)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+C))) = 1
	ak = 4
	Fn9120(m, b+1232, ak)
	a = m.M
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eb
	eU = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	n = g + base.I32_trunc_sat_f64_u(eU)
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 122161091
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = a9
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 4693710341773721600
	*(*float64)(unsafe.Add(a, uint32(n)+40)) = base.F64_convert_i32_u(C)
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = a9
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(ak)
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[42])))
	if al != 0 {
		goto Q
	}
	ck = Fn10115(m, 636072)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(ck)
	ba = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ba
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ee
	Fn9394(m, b+1232, b+224, 2388336, b+208)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
R:
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = em
	Fn9876(m, b+1232, b+192, b+176, b+160, b+144)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eo
	Fn10157(m, b+1232, b+128, 430200, 4780176)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bb
	Fn10157(m, b+1232, b+112, 368, 4780248)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bd
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eq
	Fn10157(m, b+1312, b+96, 430200, 4780320)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = es
	Fn10157(m, b+1232, b+80, 368, 4780392)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = P
	et = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = et
	bo = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	bp = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if bf != 1 {
		goto S
	}
	if P != 1 {
		e = r
		d = i
		goto b
	}
	if base.F64_eq(bo, bp) != 0 {
		f = h
		goto c
	}
	e = r
	d = i
	goto b
M:
	ab = base.I32_wrap_i64(aO)
	A = base.I32_wrap_i64(aP)
	if A&-129 != 67 {
		goto T
	}
	if ab&-129 == 67 {
		goto U
	}
T:
	B = 1
	L = 7
	if A != ab {
		e = L
		d = B
		goto b
	}
	if A != 4 {
		goto V
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dh
	bU = Fn10146(m, b+720, b+704)
	a = m.M
	if bU == 0 {
		goto o
	}
	e = L
	d = B
	goto b
V:
	if base.I32_trunc_sat_f64_u(bk) != base.I32_trunc_sat_f64_u(bl) {
		e = L
		d = B
		goto b
	}
	goto o
U:
	di = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dl
	bV = Fn10130(m, b+688, b+672)
	a = m.M
	if bV == 0 {
		goto j
	}
	goto o
O:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(ad)
	goto P
N:
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = bg
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(u)+1120)))
	eR = *(*float64)(unsafe.Add(a, uint32(u)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a0
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dy
	Fn10157(m, b+1328, b+624, 487464, 4779744)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dC
	Fn10157(m, b+1296, b+608, 139696, 4779816)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dE
	b8 = Fn10129(m, b+592, 595928, 9)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_s(b8)
	D = Fn10106(m, 0, 2)
	a = m.M
	ae = 3
	Fn9120(m, b+1264, ae)
	a = m.M
	eS = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	k = g + base.I32_trunc_sat_f64_u(eS)
	b9 = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(b9)
	ca = 1799
	*(*uint16)(unsafe.Add(a, uint32(k)+17)) = uint16(ca)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4688354277037441024
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = a1
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = a1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(ae)
	af = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43])))
	if af != 0 {
		goto W
	}
	cb = Fn10115(m, 635904)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(cb)
	a2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a2
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dH
	Fn9394(m, b+1232, b+576, 2388120, b+560)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
X:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dJ
	Fn10112(m, D, 0, b+544)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+D))) = 1
	ag = 4
	Fn9120(m, b+1248, ag)
	a = m.M
	eT = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	l = g + base.I32_trunc_sat_f64_u(eT)
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 122161091
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = a3
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4693709242262093824
	*(*float64)(unsafe.Add(a, uint32(l)+40)) = base.F64_convert_i32_u(D)
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = a3
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
	if ah != 0 {
		goto Y
	}
	cd = Fn10115(m, 635944)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(cd)
	a4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a4
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dM
	Fn9394(m, b+1232, b+528, 2388192, b+512)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
Z:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dU
	Fn9876(m, b+1232, b+496, b+480, b+464, b+448)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dW
	Fn10157(m, b+1232, b+432, 3152, 4779888)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = a5
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dY
	Fn10157(m, b+1232, b+416, 3152, 4779960)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = N
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dZ
	bm = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	bn = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	if a7 != 1 {
		goto aa
	}
	ai = 1
	a8 = 7
	if N != 1 {
		e = a8
		d = ai
		goto b
	}
	if base.F64_eq(bm, bn) != 0 {
		f = h
		goto c
	}
	e = a8
	d = ai
	goto b
W:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(af)
	goto X
Y:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(ah)
	goto Z
aa:
	aj = base.I32_wrap_i64(N)
	E = base.I32_wrap_i64(a7)
	if E&-129 != 67 {
		goto ab
	}
	if aj&-129 == 67 {
		goto ac
	}
ab:
	F = 1
	O = 7
	if E != aj {
		e = O
		d = F
		goto b
	}
	if E != 4 {
		goto ad
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d3
	ci = Fn10146(m, b+400, b+384)
	a = m.M
	if ci == 0 {
		f = h
		goto c
	}
	e = O
	d = F
	goto b
ac:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d7
	cj = Fn10130(m, b+368, b+352)
	a = m.M
	if cj != 0 {
		f = h
		goto c
	}
	goto j
ad:
	if base.I32_trunc_sat_f64_u(bm) == base.I32_trunc_sat_f64_u(bn) {
		f = h
		goto c
	}
	e = O
	d = F
	goto b
Q:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(al)
	goto R
S:
	am = base.I32_wrap_i64(P)
	G = base.I32_wrap_i64(bf)
	if G&-129 != 67 {
		goto ae
	}
	if am&-129 == 67 {
		goto af
	}
ae:
	if G != am {
		e = r
		d = i
		goto b
	}
	if G != 4 {
		goto ag
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ex
	cr = Fn10146(m, b+64, b+48)
	a = m.M
	if cr == 0 {
		f = h
		goto c
	}
	e = r
	d = i
	goto b
af:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eB
	cs = Fn10130(m, b+32, b+16)
	a = m.M
	if cs != 0 {
		f = h
		goto c
	}
	e = r
	d = i
	goto b
ag:
	if base.I32_trunc_sat_f64_u(bo) == base.I32_trunc_sat_f64_u(bp) {
		f = h
		goto c
	}
	e = r
	d = i
	goto b
F:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eG
	goto G
}
func Fn5694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var br, b, bs, bt, bu, bv, bw, g, H, w, d, I, bx, by, J, bz int32
	var x, bA, bB, bC, K, bD, bE, bF, bG, L, y, e, N, bH, bI, O int32
	var bJ, z, bK, bL, bM, P, Q, bN, bO, bP, bQ, R, A, f, S, bR int32
	var bS, T, bT, B, bU, bV, bW, U, V, bX, bY, bZ, s, h, b0, b1 int32
	var b2, b3, b4, b5, b6, t, i, b7, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, j, u, ch, W, ci, cj, X, C, ck, cl, cm, Y, cn, co, cp int32
	var Z, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz int32
	var c, cA, cB, aa, ab, cC, cD, cE, cF, k, cG, cH, cI, cJ, l, ac int64
	var ad, cK, cL, cM, cN, cO, cP, cQ, ae, cR, af, ag, cS, cT, ah, ai int64
	var n, cU, cV, o, aj, ak, cW, cX, cY, cZ, c0, c1, c2, al, c3, am int64
	var an, c4, c5, ao, ap, p, c6, c7, c8, c9, q, aq, ar, da, db, dc int64
	var dd, de, as, at, au, df, av, dg, dh, di, aw, ax, ay, dj, dk, dl int64
	var dm, dn, do, dp, az, aA, dq, dr, aB, ds, dt, du, dv, dw, dx, aC int64
	var aD, dy, aE, dz, dA, dB, aF, aG, aH, aI, aJ, dC, dD, dE, dF, dG int64
	var dH, dI, aK, aL, aM, aN, dJ, dK, aO, dL, dM, dN, dO, aP, aQ, dP int64
	var dQ, aR, aS, dR, aT, dS, dT, aU, aV, D, aW, dU, dV, aX, aY, E int64
	var aZ, dW, dX, dY, dZ, d0, d1, v, a0, r, a1, a2, d2, a3, d3, d4 int64
	var d5, F, a4, d6, d7, a5, a6, a7, d8, d9, ea, eb, G, ec, ed, a8 int64
	var ee, ef, eg, eh, a9, ba, bb, ei, ej, ek, el, em, en, eo, ep, eq int64
	var er, es, bc, et, eu, ev, ew, bd, be, ex, ey int64
	var ez, eA, bf, bg, eB, eC, eD, bh, bi, eE, eF, eG, bj, bk, eH, eI float64
	var bl, bm, eJ, bn, bo, eK, eL, eM, bp, bq float64
	br = m.G0
	b = br - 3408
	m.G0 = b
	if 33030144 <= uint32(b+1360) {
		goto z
	}
	bs = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bs-(b+1360)) < 131073 {
		goto z
	}
	Fn8678(m, b+1360)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
z:
	c = 0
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
	cA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cB
	Fn10157(m, b+1344, b+960, 143416, 6029016)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aa
	ez = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1352)))
	if ab == 72 {
		goto C
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cD
	Fn9115(m, b+1328, b+944)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cF
	Fn10116(m, b+928)
	a = m.M
C:
	bw = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	H = base.I32_trunc_sat_f64_u(ez)
	w = g + H
	d = bw
b:
	if ab != 72 {
		goto D
	}
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if I <= d {
		goto e
	}
	if uint32(I) <= uint32(d) {
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(bx) <= uint32(d) {
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(w)+4))
	k = *(*int64)(unsafe.Add(a, uint32(g+by+d<<3)))
	if k == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(k) {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = k
g:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aS
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dR
	if base.I32_wrap_i64(aS) != 0 {
		goto F
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(H)
	aT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aT
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dS
	Fn9424(m, b+1296, b+336, d)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
F:
	j = d + 1
h:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dT
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aV
	u = base.I32_wrap_i64(aV)
	if 11 < uint32(u+-80) {
		goto G
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = D
	F = D
H:
	if u&-129 != 67 {
		goto I
	}
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = a4
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d7
	a5 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a4
	Fn9060(m, b+1264, b+208, b+192)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	G = F
A:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ed
	Z = 0
	a8 = G
J:
	if a8 != 0 {
		goto K
	}
	if Z == 0 {
		goto L
	}
K:
	Fn10117(m)
	a = m.M
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ef
	Fn9116(m, b+1168, b+176)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
L:
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eh
	Fn10157(m, b+1168, b+160, 183536, 6029088)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a9
	Fn10157(m, b+1168, b+144, 368, 6029160)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bb
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ei
	if base.I32_wrap_i64(bb) != 7 {
		d = j
		goto b
	}
	eM = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	if base.I32_trunc_sat_f64_u(eM) != 0 {
		d = j
		goto b
	}
	ej = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ek
	Fn10157(m, b+1232, b+128, 593864, 6029232)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = em
	Fn10157(m, b+1216, b+112, 183536, 6029304)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eo
	Fn10157(m, b+1200, b+96, 593888, 6029376)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = es
	Fn9886(m, b+1072, b+80, b+64)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(bc+-1) {
		goto M
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	bq = float64(0)
	if base.F64_gt(bp, bq)|base.F64_lt(bp, bq) != 1 {
		d = j
		goto b
	}
B:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ew
	Fn10157(m, b+1168, b+32, 183536, 6029448)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bd
	ex = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ey
	Fn5690(m, b+1168, l1, b+16, b)
	a = m.M
	cz = m.ExcPending
	if cz == 0 {
		d = j
		goto b
	}
a:
	return
f:
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aR
	goto g
e:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	if cM != 0 {
		goto N
	}
	eB = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if base.I32_trunc_sat_f64_u(eB) == 0 {
		goto O
	}
N:
	Fn10117(m)
	a = m.M
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cO
	Fn9116(m, b+1168, b+880)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
O:
	cP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cQ
	Fn10157(m, b+1168, b+864, 319032, 6029520)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ae
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cR
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = af
	eC = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	ag = ae & 4294967295
	if ag == 72 {
		goto P
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cT
	Fn9115(m, b+1168, b+848)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ah
	Fn10116(m, b+832)
	a = m.M
P:
	L = base.I32_trunc_sat_f64_u(eC)
	y = g + L
	e = 0
c:
	if ag != 72 {
		goto Q
	}
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if N <= e {
		goto i
	}
	if uint32(N) <= uint32(e) {
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(bH) <= uint32(e) {
		goto j
	}
	bI = *(*int32)(unsafe.Add(a, uint32(y)+4))
	n = *(*int64)(unsafe.Add(a, uint32(g+bI+e<<3)))
	if n == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(n) {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = n
k:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aD
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dy
	if base.I32_wrap_i64(aD) != 0 {
		goto S
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(L)
	aE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aE
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dz
	Fn9424(m, b+1168, b+528, e)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dB
S:
	t = b + 1296
	i = e + 1
l:
	aF = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aF
	Fn10157(m, b+1168, b+512, 183536, 6029592)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aH
	Fn10157(m, b+1168, b+496, 368, 6029664)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aJ
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dC
	if base.I32_wrap_i64(aJ) != 7 {
		e = i
		goto c
	}
	eJ = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	if base.I32_trunc_sat_f64_u(eJ) != 0 {
		e = i
		goto c
	}
	dD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dE
	Fn10157(m, b+1168, b+480, 593864, 6029736)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dI
	Fn10157(m, b+1168, b+464, 183536, 6029808)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aK
	Fn10157(m, b+1168, b+448, 593888, 6029880)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aN
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aM
	Fn9886(m, b+1024, b+432, b+416)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if 1 < uint64(aO+-1) {
		goto T
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	bo = float64(0)
	if base.F64_gt(bn, bo)|base.F64_lt(bn, bo) != 1 {
		e = i
		goto c
	}
U:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dO
	Fn10157(m, b+1168, b+384, 183536, 6029952)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aP
	dP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dQ
	Fn5690(m, b+1168, l1, b+368, b+352)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	e = i
	goto c
D:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cH
	Fn9207(m, b+1168, b+912)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cJ
	eA = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	x = g + base.I32_trunc_sat_f64_u(eA)
	bA = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(bA) < 3 {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(bB) <= 2 {
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(x)+4))
	l = *(*int64)(unsafe.Add(a, uint32(g+bC)+16))
	if l == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(l) {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = l
n:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if 1 < uint64(ad+-1) {
		goto W
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) != 1 {
		j = d
		goto h
	}
	goto e
E:
	if k&4398046511104 != 0 {
		J = b + 1168
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto g
m:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ac
	goto n
V:
	if l&4398046511104 != 0 {
		K = b + 1136
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto n
W:
	if ad == 0 {
		j = d
		goto h
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cL
	bD = Fn10003(m, b+896)
	a = m.M
	if bD == 0 {
		j = d
		goto h
	}
	goto e
j:
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aC
	goto k
i:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	if cY != 0 {
		goto X
	}
	eE = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if base.I32_trunc_sat_f64_u(eE) == 0 {
		goto Y
	}
X:
	Fn10117(m)
	a = m.M
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c0
	Fn9116(m, b+1168, b+784)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
Y:
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c2
	Fn10157(m, b+1168, b+768, 625464, 6030024)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = al
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c3
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = am
	eF = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	an = al & 4294967295
	if an == 72 {
		goto Z
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c5
	Fn9115(m, b+1168, b+752)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ao
	Fn10116(m, b+736)
	a = m.M
Z:
	R = base.I32_trunc_sat_f64_u(eF)
	A = g + R
	f = 0
d:
	if an != 72 {
		goto aa
	}
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if S <= f {
		goto o
	}
	if uint32(S) <= uint32(f) {
		goto p
	}
	bR = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(bR) <= uint32(f) {
		goto p
	}
	bS = *(*int32)(unsafe.Add(a, uint32(A)+4))
	p = *(*int64)(unsafe.Add(a, uint32(g+bS+f<<3)))
	if p == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(p) {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = p
q:
	au = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = au
	df = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = df
	if base.I32_wrap_i64(au) != 0 {
		goto ac
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(R)
	av = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = av
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dg
	Fn9424(m, b+1168, b+672, f)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = di
ac:
	s = b + 1296
	h = f + 1
r:
	aw = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aw
	Fn10157(m, b+1168, b+656, 368, 6030096)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ay
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dj
	if base.I32_wrap_i64(ay) != 7 {
		f = h
		goto d
	}
	eI = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	if base.I32_trunc_sat_f64_u(eI) != 0 {
		f = h
		goto d
	}
	dk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dl
	Fn10157(m, b+1168, b+640, 593864, 6030168)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dp
	Fn10157(m, b+1168, b+624, 593888, 6030240)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aA
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = az
	Fn9886(m, b+976, b+608, b+592)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if 1 < uint64(aB+-1) {
		goto ad
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+976))
	bm = float64(0)
	if base.F64_gt(bl, bm)|base.F64_lt(bl, bm) != 1 {
		f = h
		goto d
	}
ae:
	du = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dx
	Fn5690(m, b+1168, l1, b+560, b+544)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	f = h
	goto d
Q:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cV
	Fn9207(m, b+1184, b+816)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	eD = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	z = g + base.I32_trunc_sat_f64_u(eD)
	bK = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(bK) < 3 {
		goto s
	}
	bL = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(bL) <= 2 {
		goto s
	}
	bM = *(*int32)(unsafe.Add(a, uint32(z)+4))
	o = *(*int64)(unsafe.Add(a, uint32(g+bM)+16))
	if o == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(o) {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = o
t:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(ak+-1) {
		goto ag
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	bi = float64(0)
	if base.F64_gt(bh, bi)|base.F64_lt(bh, bi) != 1 {
		t = b + 1184
		i = e
		goto l
	}
	goto i
R:
	if n&4398046511104 != 0 {
		O = b + 1168
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto k
s:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aj
	goto t
af:
	if o&4398046511104 != 0 {
		P = b + 1040
		*(*int64)(unsafe.Add(a, uint32(P)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto t
ag:
	Q = b + 1184
	if ak == 0 {
		t = Q
		i = e
		goto l
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cX
	bN = Fn10003(m, b+800)
	a = m.M
	if bN == 0 {
		t = Q
		i = e
		goto l
	}
	goto i
p:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = at
	goto q
o:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	if dc != 0 {
		goto ah
	}
	eH = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if base.I32_trunc_sat_f64_u(eH) == 0 {
		goto ai
	}
ah:
	Fn10117(m)
	a = m.M
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = de
	Fn9116(m, b+1168, b+688)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
ai:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	m.G0 = b + 3408
	return
aa:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c7
	Fn9207(m, b+1168, b+720)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c9
	eG = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	B = g + base.I32_trunc_sat_f64_u(eG)
	bU = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(bU) < 3 {
		goto u
	}
	bV = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(bV) <= 2 {
		goto u
	}
	bW = *(*int32)(unsafe.Add(a, uint32(B)+4))
	q = *(*int64)(unsafe.Add(a, uint32(g+bW)+16))
	if q == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(q) {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = q
v:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if 1 < uint64(ar+-1) {
		goto ak
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+992))
	bk = float64(0)
	if base.F64_gt(bj, bk)|base.F64_lt(bj, bk) != 1 {
		s = b + 1184
		h = f
		goto r
	}
	goto o
ab:
	if p&4398046511104 != 0 {
		T = b + 1168
		*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto q
u:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aq
	goto v
aj:
	if q&4398046511104 != 0 {
		U = b + 992
		*(*int64)(unsafe.Add(a, uint32(U)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto v
ak:
	V = b + 1184
	if ar == 0 {
		s = V
		h = f
		goto r
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = db
	bX = Fn10003(m, b+704)
	a = m.M
	if bX == 0 {
		s = V
		h = f
		goto r
	}
	goto o
ad:
	if aB == 0 {
		f = h
		goto d
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dt
	b4 = Fn10003(m, b+576)
	a = m.M
	if b4 == 0 {
		f = h
		goto d
	}
	goto ae
T:
	if aO == 0 {
		e = i
		goto c
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dM
	cd = Fn10003(m, b+400)
	a = m.M
	if cd == 0 {
		e = i
		goto c
	}
	goto U
G:
	eK = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	aW = 0
	if u == 72 {
		v = aW
		goto w
	}
	if u == 195 {
		v = aW
		goto w
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dV
	Fn9115(m, b+1168, b+320)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aX
	Fn10116(m, b+304)
	a = m.M
	eL = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	W = base.I32_trunc_sat_f64_u(eL)
	E = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	aZ = E & 4294967295
	if aZ != 0 {
		goto al
	}
	if W == 0 {
		v = E
		goto w
	}
al:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dX
	Fn8912(m, b+1168, b+272)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d1
	Fn9207(m, b+1280, b+256)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	Z = base.B2i32(aZ == 0) | base.B2i32(W != 0)
	a8 = E
	goto J
w:
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = a0
	if u != 72 {
		F = v
		goto H
	}
	X = base.I32_trunc_sat_f64_u(eK)
	C = g + X
	ck = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(ck) < 2 {
		goto x
	}
	cl = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(cl) <= 1 {
		goto x
	}
	cm = *(*int32)(unsafe.Add(a, uint32(C)+4))
	r = *(*int64)(unsafe.Add(a, uint32(g+cm)+8))
	if r == 0 {
		goto x
	}
	if 18444492273895866367 < uint64(r) {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = r
y:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = a2
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = d2
	if base.I32_wrap_i64(a2) != 0 {
		goto an
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(X)
	a3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a3
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d3
	Fn9424(m, b+1248, b+288, 1)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
an:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d5
	G = v
	goto A
x:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = a1
	goto y
am:
	if r&4398046511104 != 0 {
		Y = b + 1168
		*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto y
I:
	a6 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = a6
	a7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = a7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a7
	Fn9878(m, b+1168, b+240, b+224)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eb
	G = F
	goto A
M:
	if bc == 0 {
		d = j
		goto b
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eu
	cx = Fn10003(m, b+48)
	a = m.M
	if cx == 0 {
		d = j
		goto b
	}
	goto B
	goto B
}
func Fn5701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bq, b, br, bs, J, c, K, L, bt, N, z, bu, j, O, bv, bw int32
	var P, bx, A, by, bz, bA, Q, bB, bC, bD, k, bE, bF, bG, R, f int32
	var bH, bI, S, bJ, bK, bL, T, u, bM, U, bN, bO, V, q, bP, W int32
	var bQ, bR, X, Y, g, bS, Z, bT, bU, aa, e, bV, ab, bW, bX, bY int32
	var B, v, bZ, ac, C, r, b0, b1, b2, ad, ae, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, af, cd, ag, ce, cf, cg, ch, ah, s, ci, ai int32
	var cj, ck, cl, aj, h, ak, al, cm, cn, co, cp, am, t, cq, an, cr int32
	var cs, ct, ao, i, ap, aq, cu, cv, w, x, ar, as, cw int32
	var d, at, cx, au, av, cy, cz, cA, cB, l, cC, cD, cE, cF, n, aw int64
	var ax, cG, cH, cI, cJ, cK, cL, ay, az, cM, cN, cO, cP, cQ, cR, cS int64
	var cT, aA, cU, cV, cW, cX, cY, cZ, aB, c0, c1, c2, c3, c4, c5, c6 int64
	var c7, aC, c8, c9, da, db, dc, dd, de, df, dg, aD, dh, di, dj, dk int64
	var dl, dm, dn, aE, do, dp, dq, dr, ds, aF, D, dt, aG, du, dv, aH int64
	var E, F, aI, dw, dx, aJ, aK, G, aL, y, o, H, aM, aN, dy, dz int64
	var dA, dB, dC, dD, dE, aO, aP, dF, dG, aQ, aR, dH, dI, dJ, dK, aS int64
	var aT, dL, dM, dN, dO, aU, aV, dP, aW, dQ, p, aX, aY, dR, aZ, dS int64
	var dT, dU, I, dV, a0, a1, dW, dX, a2, a3, a4, a5, dY, dZ, d0, a6 int64
	var d1, d2, d3, d4, d5, d6, d7, a7, d8, d9, ea, eb, ec, ed, ee, ef int64
	var eg, eh, ei, ej, ek, a8, a9, el, em, en, ba, eo, ep, eq, er, es int64
	var et, bb, eu, ev, ew, bc, ex, ey, ez, eA, eB, bd, eC, eD, eE, eF int64
	var eG int64
	var be, eH, eI, bf, bg, eJ, bh, eK, eL, eM, bi, eN, bj, eO, eP, eQ float64
	var eR, bk, eS, bl, eT, eU, eV, bm, eW, eX, eY, bn, eZ, bo, e0, e1 float64
	var bp, e2, e3, e4 float64
	bq = m.G0
	b = bq - 3520
	m.G0 = b
	if 33030144 <= uint32(b+1408) {
		goto l
	}
	br = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(br-(b+1408)) < 131073 {
		goto l
	}
	Fn8678(m, b+1408)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
l:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = d
	J = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	K = Fn10106(m, J, 2)
	a = m.M
	L = c + K
	*(*int32)(unsafe.Add(a, uint32(L))) = J
	be = base.F64_convert_i32_u(K)
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = be
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = at
	cx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = d
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = au
	av = at & 4294967295
	if av == au {
		goto s
	}
	cy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cz
	Fn9115(m, b+1360, b+864)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cB
	Fn10116(m, b+848)
	a = m.M
s:
	eH = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	N = base.I32_trunc_sat_f64_u(eH)
	z = c + N
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	j = 0
m:
	if av != 72 {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if O <= j {
		goto b
	}
	if uint32(O) <= uint32(j) {
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(bv) <= uint32(j) {
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(z)+4))
	l = *(*int64)(unsafe.Add(a, uint32(c+bw+j<<3)))
	if l == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(l) {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = l
d:
	D = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = D
	dt = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dt
	if base.I32_wrap_i64(D) != 0 {
		aH = D
		goto v
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(N)
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aG
	du = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = du
	Fn9424(m, b+1344, b+560, j)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	aH = dv
v:
	B = j + 1
	E = aH
w:
	bm = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = bm
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = E
	v = base.I32_wrap_i64(E)
	if uint32(v+-80) < 12 {
		H = F
		goto n
	}
	aI = 0
	if v == 72 {
		y = aI
		goto o
	}
	if v == 195 {
		y = aI
		goto o
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dx
	Fn9115(m, b+3504, b+544)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aJ
	Fn10116(m, b+528)
	a = m.M
	eW = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	ac = base.I32_trunc_sat_f64_u(eW)
	G = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	aL = G & 4294967295
	if aL != 0 {
		goto p
	}
	if ac != 0 {
		goto p
	}
	y = G
o:
	if v != 72 {
		H = y
		goto n
	}
	C = base.I32_trunc_sat_f64_u(bm)
	r = c + C
	b0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b0 == 0 {
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if b1 == 0 {
		goto e
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	o = *(*int64)(unsafe.Add(a, uint32(c+b2)))
	if o == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(o) {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = o
f:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aV
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dP
	if base.I32_wrap_i64(aV) != 0 {
		goto y
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(C)
	aW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aW
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dQ
	Fn9424(m, b+1312, b+512, 0)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
y:
	ca = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(ca) < 2 {
		goto g
	}
	cb = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(cb) <= 1 {
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(r)+4))
	p = *(*int64)(unsafe.Add(a, uint32(c+cc)+8))
	if p == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(p) {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = p
h:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aY
	dR = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dR
	if base.I32_wrap_i64(aY) != 0 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(C)
	aZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aZ
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dS
	Fn9424(m, b+1280, b+496, 1)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
A:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dU
	I = y
q:
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	eY = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	ag = 0
	a0 = dV
	bn = eY
	a1 = I
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = a0
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = bn
	if a1 != 0 {
		goto C
	}
	if ag == 0 {
		goto D
	}
C:
	Fn10117(m)
	a = m.M
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dX
	Fn9116(m, b+3504, b+320)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
D:
	cf = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if cf == 0 {
		goto E
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = a3
	a4 = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = a4
	a5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a5
	Fn9303(m, b+1264, b+304, b+288, -378767545)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dZ
	Fn10157(m, b+1248, b+272, 430152, 5107488)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	eZ = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	ah = 2
	Fn9120(m, b+1232, ah)
	a = m.M
	bo = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	s = c + base.I32_trunc_sat_f64_u(bo)
	ci = 195
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(ci)
	*(*uint8)(unsafe.Add(a, uint32(s)+17)) = uint8(d0)
	*(*float64)(unsafe.Add(a, uint32(s)+32)) = eZ
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = 4658498825491578880
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	if ai != 0 {
		goto F
	}
	cj = Fn10115(m, 674736)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(cj)
	a6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a6
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d3
	Fn9394(m, b+3504, b+256, 2430240, b+240)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
G:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	Fn10157(m, b+1216, b+224, 594416, 5107560)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	aj = 4
	Fn9120(m, b+1200, aj)
	a = m.M
	e1 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	h = c + base.I32_trunc_sat_f64_u(e1)
	ak = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(d6)
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(d7)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = bo
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4682032222616682496
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = 4682411554128265216
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = e0
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aj)
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	if al != 0 {
		goto H
	}
	cm = Fn10115(m, 674768)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(cm)
	a7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ea
	Fn9394(m, b+3504, b+208, 2430312, b+192)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
I:
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eg
	Fn9870(m, b+3504, b+176, b+160, b+144)
	a = m.M
	co = m.ExcPending
	if co == 0 {
		eh = *(*int64)(unsafe.Add(a, uint32(b)+3512))
		*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eh
		ei = *(*int64)(unsafe.Add(a, uint32(b)+3504))
		*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ei
		j = B
		goto m
	}
a:
	return
c:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aF
	goto d
b:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if cJ != 0 {
		goto J
	}
	eJ = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	if base.I32_trunc_sat_f64_u(eJ) == 0 {
		goto K
	}
J:
	Fn10117(m)
	a = m.M
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cL
	Fn9116(m, b+3504, b+800)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
K:
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ay
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ay
	Fn3492(m, b+1376, l1, b+784)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bh = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 37
	k = c + l1
	eK = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[47])))
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[48]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = cM
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = eK
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cO
	Fn10157(m, b+3504, b+768, 621792, 4642224)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cS
	Fn2987(m, b+3488, l1, b+752, b+736)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	eL = *(*float64)(unsafe.Add(a, uint32(b)+3488))
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	eM = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[47])))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[48]))))
	R = 5
	Fn9120(m, b+944, R)
	a = m.M
	bi = *(*float64)(unsafe.Add(a, uint32(b)+944))
	f = c + base.I32_trunc_sat_f64_u(bi)
	bH = 49922
	*(*uint16)(unsafe.Add(a, uint32(f)+18)) = uint16(bH)
	bI = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bI)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(cT)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(bG)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = eL
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 4693342142817370112
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = eM
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(R)
	S = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	if S != 0 {
		goto L
	}
	bJ = Fn10115(m, 621816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_convert_i32_u(bJ)
	aA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aA
	cU = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cW
	Fn9394(m, b+3472, b+720, 2378112, b+704)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	eN = *(*float64)(unsafe.Add(a, uint32(b)+944))
	bj = eN
M:
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = bh
	cX = *(*int64)(unsafe.Add(a, uint32(b)+952))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[48]))))
	eO = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[47])))
	T = 2
	Fn9120(m, b+3504, T)
	a = m.M
	cY = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cZ
	eP = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	u = c + base.I32_trunc_sat_f64_u(eP)
	bM = 18627
	*(*uint16)(unsafe.Add(a, uint32(u)+16)) = uint16(bM)
	*(*float64)(unsafe.Add(a, uint32(u)+32)) = be
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = 4681885987570188288
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(T)
	U = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
	if U != 0 {
		goto N
	}
	bN = Fn10115(m, 674896)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(bN)
	aB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aB
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c2
	Fn9394(m, b+3504, b+688, 2430528, b+672)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
O:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c4
	V = 2
	Fn9120(m, b+3504, V)
	a = m.M
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c6
	eQ = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	q = c + base.I32_trunc_sat_f64_u(eQ)
	eR = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	*(*float64)(unsafe.Add(a, uint32(q)+24)) = eR
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(c7)
	bP = 195
	*(*uint8)(unsafe.Add(a, uint32(q)+17)) = uint8(bP)
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = 4693358291894403072
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(V)
	W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	if W != 0 {
		goto P
	}
	bQ = Fn10115(m, 674928)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(bQ)
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aC
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = da
	Fn9394(m, b+3504, b+656, 2430600, b+640)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
Q:
	db = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dc
	X = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[48]))))
	bk = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = base.I64_extend_i32_u(X) & 255
	eS = *(*float64)(unsafe.Add(a, uint32(l3)))
	dd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Y = 4
	Fn9120(m, b+3504, Y)
	a = m.M
	de = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = df
	bl = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	g = c + base.I32_trunc_sat_f64_u(bl)
	bS = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bS)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4693421032776663040
	eT = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = eT
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(dg)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(dd)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = bk
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = eS
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	if Z != 0 {
		goto R
	}
	bT = Fn10115(m, 674960)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(bT)
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aD
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dj
	Fn9394(m, b+3504, b+624, 2430672, b+608)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
S:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	aa = 5
	Fn9120(m, b+3504, aa)
	a = m.M
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dm
	eU = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	e = c + base.I32_trunc_sat_f64_u(eU)
	eV = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = eV
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(dk)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(dn)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(cX)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(bL)
	bV = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(bV)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = bj
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = eO
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = bl
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = 0
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	if ab != 0 {
		goto T
	}
	bW = Fn10115(m, 675008)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(bW)
	aE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aE
	do = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dq
	Fn9394(m, b+3504, b+592, 2430744, b+576)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
U:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ds
	m.G0 = b + 3520
	return
t:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cD
	Fn9207(m, b+3504, b+832)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cF
	eI = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	A = c + base.I32_trunc_sat_f64_u(eI)
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(by) < 3 {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(bz) <= 2 {
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(A)+4))
	n = *(*int64)(unsafe.Add(a, uint32(c+bA)+16))
	if n == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(n) {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = n
j:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if 1 < uint64(ax+-1) {
		goto W
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) != 1 {
		goto k
	}
	goto b
u:
	if l&4398046511104 != 0 {
		P = b + 3504
		*(*int64)(unsafe.Add(a, uint32(P)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto d
i:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aw
	goto j
V:
	if n&4398046511104 != 0 {
		Q = b + 1168
		*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto j
k:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	B = j
	E = cI
	goto w
W:
	if ax == 0 {
		goto k
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cH
	bB = Fn10003(m, b+816)
	a = m.M
	if bB != 0 {
		goto b
	}
	goto k
L:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(S)
	bj = bi
	goto M
N:
	*(*uint16)(unsafe.Add(a, uint32(u)+6)) = uint16(U)
	goto O
P:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(W)
	goto Q
R:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(Z)
	goto S
T:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(ab)
	goto U
e:
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aU
	goto f
r:
	if ae != 67 {
		goto X
	}
	aQ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aQ
	aR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aR
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aR
	Fn9060(m, b+3504, b+352, b+336)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dK
	I = H
	goto q
Y:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aO
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aP
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aP
	Fn9060(m, b+3504, b+416, b+400)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto r
p:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dB
	Fn9207(m, b+3504, b+480)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dD
	Fn9207(m, b+3504, b+464)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	eX = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	ag = base.B2i32(aL == 0) | base.B2i32(ac != 0)
	a0 = dE
	bn = eX
	a1 = G
	goto B
n:
	ae = v & -129
	if ae == 67 {
		goto Y
	}
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aM
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aN
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aN
	Fn9878(m, b+3504, b+448, b+432)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto r
x:
	if o&4398046511104 != 0 {
		ad = b + 3504
		*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ad))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto f
X:
	aS = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aS
	aT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aT
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aT
	Fn9878(m, b+3504, b+384, b+368)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dO
	I = H
	goto q
g:
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aX
	goto h
z:
	if p&4398046511104 != 0 {
		af = b + 3504
		*(*int64)(unsafe.Add(a, uint32(af)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto h
E:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ek
	Fn10157(m, b+3504, b+128, 430152, 5107632)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = a8
	am = 2
	Fn9120(m, b+3504, am)
	a = m.M
	el = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = em
	bp = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	t = c + base.I32_trunc_sat_f64_u(bp)
	cq = 195
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(cq)
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = 4658498825491578880
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	*(*float64)(unsafe.Add(a, uint32(t)+32)) = e2
	en = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*uint8)(unsafe.Add(a, uint32(t)+17)) = uint8(en)
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(am)
	an = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	if an != 0 {
		goto Z
	}
	cr = Fn10115(m, 674816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(cr)
	ba = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eq
	Fn9394(m, b+3504, b+112, 2430384, b+96)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
aa:
	er = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	Fn10157(m, b+3504, b+80, 594416, 5107704)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bb
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eu
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	ao = 4
	Fn9120(m, b+3504, ao)
	a = m.M
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ew
	e4 = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	i = c + base.I32_trunc_sat_f64_u(e4)
	ap = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(et)
	*(*uint8)(unsafe.Add(a, uint32(i)+19)) = uint8(bb)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = bp
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4682032222616682496
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = 4682411554128265216
	*(*float64)(unsafe.Add(a, uint32(i)+48)) = e3
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(ao)
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	if aq != 0 {
		goto ab
	}
	cu = Fn10115(m, 674848)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(cu)
	bc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ez
	Fn9394(m, b+3504, b+64, 2430456, b+48)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
ac:
	w = Fn10049(m, bu, 72)
	a = m.M
	x = c + w
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 2
	ar = 16
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = w + ar
	as = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = as
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eB
	Fn10109(m, w, as, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(w)
	bd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bd
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b))) = eE
	Fn9301(m, b+3504, b+ar, b)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eG
	j = B
	goto m
F:
	*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(ai)
	goto G
H:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(al)
	goto I
Z:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(an)
	goto aa
ab:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(aq)
	goto ac
}
