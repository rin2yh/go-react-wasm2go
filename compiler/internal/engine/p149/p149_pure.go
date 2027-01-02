package p149

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p148"
	"unsafe"
)

func Fn1213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var bi, a, bj, bk, g, e, d, bl, bm, bn, bo, bp, bq, br, bs, D int32
	var E, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, h, i, F, bD, bE int32
	var bF, bG, G, H, bH, bI, I, J, bJ, bK, K, bL, bM, L, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, N, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl int32
	var c, O, P, cm, u, cn, co, j, Q, cp, cq, R, cr, cs, ct, cu int64
	var cv, cw, cx, cy, S, T, k, U, cz, cA, cB, cC, cD, cE, cF, cG int64
	var cH, V, cI, cJ, l, W, cK, cL, cM, cN, cO, cP, X, cQ, cR, n int64
	var Y, cS, cT, cU, cV, Z, aa, ab, cW, cX, cY, cZ, c0, f, ac, c1 int64
	var c2, c3, ad, c4, c5, c6, c7, c8, c9, o, ae, da, db, af, p, dc int64
	var dd, de, df, dg, dh, di, ag, ah, ai, dj, dk, dl, aj, ak, dm, dn int64
	var do, dp, q, dq, al, am, an, ao, dr, ds, dt, du, r, dv, dw, dx int64
	var dy, dz, dA, dB, dC, dD, dE, ap, dF, dG, aq, ar, v, w, dH, dI int64
	var dJ, dK, dL, dM, as, at, au, av, dN, dO, dP, dQ, s, dR, dS, dT int64
	var dU, dV, dW, dX, dY, aw, ax, ay, az, aA, aB, dZ, d0, aC, aD, d1 int64
	var d2, d3, d4, d5, d6, d7, d8, aE, d9, ea, aF, aG, x, y, aH, aI int64
	var eb, ec, ed, ee, aJ, aK, aL, aM, ef, eg, eh, ei, ej, ek, aN, aO int64
	var el, em, en, eo, ep, eq, er, es, et, eu, z, ev, ew, ex, aP, ey int64
	var ez, aQ, aR, eA, eB, eC, eD, eE, eF, eG, eH, aS, eI, eJ, eK, eL int64
	var eM, eN, eO, eP, eQ, aT, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0 int64
	var e1, e2, aU, aV, t, A, e3, e4, e5, e6, aW, e7, e8, e9, B, C int64
	var fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp int64
	var fq, fr int64
	var fs, aX, aY, aZ, a0, a1, ft, fu, fv, fw, a2, a3, a4, fx, a5, a6 float64
	var a7, fy, fz, fA, a8, a9, fB, ba, bb, bc, bd, be, bf, bg, bh float64
	bi = m.G0
	a = bi - 4192
	m.G0 = a
	if 33030144 <= uint32(a+2144) {
		goto j
	}
	bj = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(bj-(a+2144)) < 131073 {
		goto j
	}
	Fn8678(m, a+2144)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
j:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = c
	g = Fn10114(m, l1, 5)
	b = m.M
	O = int64(*(*uint32)(unsafe.Add(b, uint32(l6)+8)))
	if O != c {
		u = O
		goto A
	}
	Fn9120(m, a+2128, 2)
	b = m.M
	P = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(l6)+8)) = P
	cm = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(l6))) = cm
	u = P
A:
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + g
	*(*uint8)(unsafe.Add(b, uint32(d)+80)) = uint8(u)
	fs = *(*float64)(unsafe.Add(b, uint32(l6)))
	*(*float64)(unsafe.Add(b, uint32(d)+72)) = fs
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto B
	}
	Fn10056(m, g)
	b = m.M
B:
	cn = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = co
	Fn10157(m, a+1792, a+1440, 316016, 4484112)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = j
	Q = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = j
	if 1 < uint64(j+-1) {
		goto C
	}
	aX = *(*float64)(unsafe.Add(b, uint32(a)+2128))
	aY = float64(0)
	if base.F64_gt(aX, aY)|base.F64_lt(aX, aY) != 1 {
		goto c
	}
k:
	S = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = T
	br = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = T
	Fn1210(m, a+1792, br, a+1376)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	a1 = *(*float64)(unsafe.Add(b, uint32(a)+1792))
	k = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*uint8)(unsafe.Add(b, uint32(d)+64)) = uint8(k)
	*(*float64)(unsafe.Add(b, uint32(d)+56)) = a1
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto D
	}
	Fn10056(m, g)
	b = m.M
D:
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = 37
	D = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*float64)(unsafe.Add(b, uint32(a)+2128)) = base.F64_convert_i32_u(D)
	E = e + D
	U = int64(*(*uint8)(unsafe.Add(b, uint32(E)+208)))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = U
	ft = *(*float64)(unsafe.Add(b, uint32(E)+200))
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = ft
	cz = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	cA = *(*int64)(unsafe.Add(b, uint32(l4)))
	cB = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = cz
	Fn9888(m, a+2048, a+1360, a+1344)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(b, uint32(l5)))
	cD = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	cE = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = cD
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = cC
	cF = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = cH
	Fn1212(m, a+2032, a+1328, a+1312, a+1296)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	if V == 0 {
		goto l
	}
	if V != 7 {
		goto E
	}
	fu = *(*float64)(unsafe.Add(b, uint32(a)+2032))
	if base.I32_trunc_sat_f64_u(fu) == 0 {
		goto l
	}
E:
	cI = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = cJ
	Fn10157(m, a+1792, a+1280, 128016, 4485408)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = l
	W = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = W
	fv = *(*float64)(unsafe.Add(b, uint32(a)+2016))
	*(*float64)(unsafe.Add(b, uint32(d)+8)) = fv
	*(*uint8)(unsafe.Add(b, uint32(d)+16)) = uint8(l)
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = l
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto F
	}
	Fn10056(m, g)
	b = m.M
F:
	cK = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = cL
	Fn10157(m, a+2096, a+1264, 128040, 4485480)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = cP
	Fn10157(m, a+2080, a+1248, 316160, 4485552)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	fw = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	X = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*uint8)(unsafe.Add(b, uint32(d)+48)) = uint8(X)
	*(*float64)(unsafe.Add(b, uint32(d)+40)) = fw
	if uint32(base.I32_wrap_i64(X)) < 3 {
		goto G
	}
	Fn10056(m, g)
	b = m.M
G:
	cQ = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = cR
	Fn10157(m, a+1792, a+1232, 128016, 4485624)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = n
	Y = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = n
	if 1 < uint64(n+-1) {
		goto H
	}
	a2 = *(*float64)(unsafe.Add(b, uint32(a)+2128))
	a3 = float64(0)
	if base.F64_gt(a2, a3)|base.F64_lt(a2, a3) == 1 {
		goto m
	}
d:
	cX = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = cY
	bC = int32(*(*uint8)(unsafe.Add(b, _consts[2])))
	h = Fn10049(m, bC, 72)
	b = m.M
	i = e + h
	*(*int64)(unsafe.Add(b, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(i)+4)) = h + 16
	F = 0
	*(*int32)(unsafe.Add(b, uint32(i))) = F
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = c0
	Fn10109(m, h, F, a+1168)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(i))) = 1
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = f
	*(*float64)(unsafe.Add(b, uint32(a)+1744)) = base.F64_convert_i32_u(h)
	ac = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = f
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = c2
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = ac
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = c3
	Fn9185(m, a+1792, a+1152, a+1136, a+1120, a+1104)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = ad
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = c4
	if base.I32_wrap_i64(ad) != 72 {
		goto I
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 1
	fx = *(*float64)(unsafe.Add(b, uint32(a)+2128))
	bE = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(fx))))
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = base.F64_convert_i32_u(bE)
J:
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	o = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*uint8)(unsafe.Add(b, uint32(d)+32)) = uint8(o)
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = c9
	a5 = *(*float64)(unsafe.Add(b, uint32(a)+1968))
	*(*float64)(unsafe.Add(b, uint32(d)+24)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = o
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto K
	}
	Fn10056(m, g)
	b = m.M
K:
	ae = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	if 1 < uint64(ae+-1) {
		goto L
	}
	a6 = *(*float64)(unsafe.Add(b, uint32(a)+2112))
	a7 = float64(0)
	if base.F64_gt(a6, a7)|base.F64_lt(a6, a7) == 1 {
		goto n
	}
o:
	dh = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = di
M:
	ag = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = 37
	ah = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	I = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*float64)(unsafe.Add(b, uint32(a)+2128)) = base.F64_convert_i32_u(I)
	J = e + I
	ai = int64(*(*uint8)(unsafe.Add(b, uint32(J)+208)))
	fz = *(*float64)(unsafe.Add(b, uint32(J)+200))
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = fz
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ai
	dj = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = dl
	Fn9910(m, a+1792, a+1008, a+992, a+976)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = aj
	dm = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = dp
	Fn9874(m, a+1792, a+960, a+944, a+928)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = q
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = dq
	if q == 0 {
		goto p
	}
	fA = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	K = base.I32_trunc_sat_f64_u(fA)
	if q != 7 {
		goto N
	}
	if K == 0 {
		goto p
	}
N:
	bL = *(*int32)(unsafe.Add(b, _consts[3]))
	bM = Fn10113(m, bL+4905, g)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1920)) = base.F64_convert_i32_u(bM)
	L = base.I32_wrap_i64(q)
	if L == 81 {
		goto O
	}
	if L != 72 {
		goto P
	}
	bN = *(*int32)(unsafe.Add(b, uint32(e+K)+12))
	if bN == 0 {
		goto Q
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = al
	Fn10157(m, a+1856, a+768, 97256, 4486992)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = an
	dr = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = du
	Fn9870(m, a+1888, a+752, a+736, a+720)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
R:
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = dC
q:
	N = *(*int32)(unsafe.Add(b, uint32(a)+1912))
	if N == 81 {
		goto S
	}
	if N != 72 {
		goto T
	}
	fB = *(*float64)(unsafe.Add(b, uint32(a)+1904))
	bY = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(fB))+12))
	if bY == 0 {
		goto U
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aw
	Fn10157(m, a+1840, a+464, 97264, 4487136)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	ay = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = ay
	az = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aA
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = d0
	Fn9870(m, a+1872, a+448, a+432, a+416)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
V:
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = d6
r:
	er = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = es
	et = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = eu
	Fn10157(m, a+1792, a+304, 392, 4487280)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = z
	ev = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = ev
	if 1 < uint64(z+-1) {
		goto W
	}
	bc = *(*float64)(unsafe.Add(b, uint32(a)+2128))
	bd = float64(0)
	if base.F64_gt(bc, bd)|base.F64_lt(bc, bd) == 1 {
		goto s
	}
b:
	aW = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	if 1 < uint64(aW+-1) {
		goto X
	}
	bg = *(*float64)(unsafe.Add(b, uint32(a)+2112))
	bh = float64(0)
	if base.F64_gt(bg, bh)|base.F64_lt(bg, bh) == 1 {
		goto t
	}
u:
	cl = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if cl == 0 {
		goto Y
	}
	fm = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = fp
	Fn10004(m, l0, a+16, a)
	b = m.M
e:
	m.G0 = a + 4192
	return
a:
	return
c:
	bn = *(*int32)(unsafe.Add(b, uint32(d)))
	Fn1209(m, a+2080, bn)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	if 1 < uint64(R+-1) {
		goto Z
	}
	aZ = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	a0 = float64(0)
	if base.F64_gt(aZ, a0)|base.F64_lt(aZ, a0) == 1 {
		goto v
	}
f:
	cx = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = cy
	goto k
C:
	if j == 0 {
		goto c
	}
	cp = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cq
	bm = Fn10003(m, a+1424)
	b = m.M
	if bm != 0 {
		goto k
	}
	goto c
v:
	ct = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = cu
	Fn10157(m, a+2064, a+1392, 316072, 4484760)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = cw
	goto f
Z:
	if R == 0 {
		goto f
	}
	cr = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = cs
	bp = Fn10003(m, a+1408)
	b = m.M
	if bp == 0 {
		goto f
	}
	goto v
l:
	Fn10017(m, 42, 96968)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cU = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = cV
	Fn10157(m, a+1792, a+1200, 128016, 4485696)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = Z
	Fn10157(m, a+1792, a+1184, 222240, 4485768)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = ab
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = cW
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 2
	if base.I32_wrap_i64(ab) == 1 {
		goto aa
	}
	a4 = float64(0)
ab:
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = a4
	goto d
H:
	if n == 0 {
		goto d
	}
	cS = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = cT
	bz = Fn10003(m, a+1216)
	b = m.M
	if bz == 0 {
		goto d
	}
	goto m
aa:
	a4 = float64(1)
	goto ab
I:
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = c6
	Fn9872(m, a+1792, a+1088)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = c8
	goto J
n:
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 37
	G = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = base.F64_convert_i32_u(G)
	H = e + G
	af = int64(*(*uint8)(unsafe.Add(b, uint32(H)+224)))
	fy = *(*float64)(unsafe.Add(b, uint32(H)+216))
	*(*float64)(unsafe.Add(b, uint32(a)+2080)) = fy
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = af
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = af
	dc = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = de
	Fn9870(m, a+1792, a+1056, a+1040, a+1024)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = dg
	goto M
L:
	if ae == 0 {
		goto o
	}
	da = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = db
	bG = Fn10003(m, a+1072)
	b = m.M
	if bG == 0 {
		goto o
	}
	goto n
w:
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = dY
	goto q
g:
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = s
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = dU
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = s
	Fn9106(m, a+1792, a+816, a+800, a+784)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = dW
	goto w
p:
	Fn10017(m, 42, 97192)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	as = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = as
	Fn10157(m, a+1824, a+656, 97256, 6255240)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = au
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = dQ
	Fn9870(m, a+1904, a+640, a+624, a+608)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto q
O:
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = dE
	Fn8778(m, a+1696, a+912)
	b = m.M
	ap = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	if 1 < uint64(ap+-1) {
		goto ac
	}
	a8 = *(*float64)(unsafe.Add(b, uint32(a)+1696))
	a9 = float64(0)
	if base.F64_gt(a8, a9)|base.F64_lt(a8, a9) == 1 {
		goto x
	}
	goto g
Q:
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = r
	dv = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = dy
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = r
	Fn8733(m, a+1792, a+704, a+688, a+672)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = dA
	goto R
x:
	aq = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = aq
	Fn10157(m, a+1792, a+880, 97256, 4487064)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = v
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = dK
	Fn9870(m, a+1792, a+864, a+848, a+832)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = dM
	goto w
ac:
	if ap == 0 {
		goto g
	}
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = dG
	bR = Fn10003(m, a+896)
	b = m.M
	if bR == 0 {
		goto g
	}
	goto x
y:
	ep = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = eq
	goto r
h:
	aN = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = aN
	aO = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = aO
	el = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = em
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aO
	Fn9179(m, a+1792, a+496, a+480)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = eo
	goto y
T:
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aJ
	Fn10157(m, a+1808, a+368, 97264, 6255312)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aL = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = aL
	aM = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aM
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ei
	Fn9870(m, a+1792, a+352, a+336, a+320)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = ek
	goto r
S:
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = d8
	Fn8778(m, a+1632, a+592)
	b = m.M
	aE = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	if 1 < uint64(aE+-1) {
		goto ad
	}
	ba = *(*float64)(unsafe.Add(b, uint32(a)+1632))
	bb = float64(0)
	if base.F64_gt(ba, bb)|base.F64_lt(ba, bb) == 1 {
		goto z
	}
	goto h
U:
	aC = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = aC
	aD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = aD
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = d2
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aD
	Fn9192(m, a+1792, a+400, a+384)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = d4
	goto V
z:
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aF
	Fn10157(m, a+1792, a+560, 97264, 4487208)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = x
	aH = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = aH
	aI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = x
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ec
	Fn9870(m, a+1792, a+544, a+528, a+512)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = ee
	goto y
ad:
	if aE == 0 {
		goto h
	}
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = ea
	b2 = Fn10003(m, a+576)
	b = m.M
	if b2 == 0 {
		goto h
	}
	goto z
s:
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	if 1 < uint64(aP+-1) {
		goto ae
	}
	be = *(*float64)(unsafe.Add(b, uint32(a)+1984))
	bf = float64(0)
	if base.F64_gt(be, bf)|base.F64_lt(be, bf) != 1 {
		goto i
	}
	goto b
W:
	if z == 0 {
		goto b
	}
	ew = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ex
	b9 = Fn10003(m, a+288)
	b = m.M
	if b9 == 0 {
		goto b
	}
	goto s
i:
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = 4676634170280116224
	if o != 1 {
		goto af
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2080)) = base.F64_add(a5, float64(1))
ag:
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = eH
	Fn8883(m, a+1792, a+224, a+208)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = aS
	eI = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = eI
	if aS&4294967167 != 67 {
		goto ah
	}
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = eK
ai:
	eN = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = eQ
	Fn10157(m, a+1792, a+176, 392, 4487352)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = aT
	eR = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = eR
	if aT&4294967167 != 67 {
		goto aj
	}
	eS = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = eT
ak:
	eW = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	if eY&4294967167 != 67 {
		goto al
	}
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = e0
am:
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = aV
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = t
	A = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = A
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = e4
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = A
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = e6
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = A
	Fn10143(m, a+1936, 7, a+1456)
	b = m.M
	goto b
ae:
	if aP == 0 {
		goto i
	}
	ey = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ez
	ca = Fn10003(m, a+272)
	b = m.M
	if ca != 0 {
		goto b
	}
	goto i
af:
	aQ = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = aQ
	aR = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aR
	eA = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = eB
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aR
	Fn9558(m, a+1792, a+256, a+240)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = eD
	goto ag
ah:
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = eM
	Fn9072(m, a+1792, a+192)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto ai
aj:
	eU = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = eV
	Fn9072(m, a+1792, a+160)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto ak
al:
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = e2
	Fn9072(m, a+1792, a+144)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto am
t:
	*(*float64)(unsafe.Add(b, uint32(a)+2128)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = k
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = e9
	Fn10157(m, a+1792, a+112, 313664, 4487424)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = B
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = fd
	Fn9870(m, a+1792, a+96, a+80, a+64)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = ff
	ck = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if ck == 0 {
		goto an
	}
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = fj
	Fn10004(m, l0, a+48, a+32)
	b = m.M
	goto e
X:
	if aW == 0 {
		goto u
	}
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = e8
	ch = Fn10003(m, a+128)
	b = m.M
	if ch == 0 {
		goto u
	}
	goto t
an:
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(l0))) = fl
	goto e
Y:
	fq = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(l0))) = fr
	goto e
}
func Fn3462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bQ, b, bR, bS, bT, bU, U, c, e, bV, f, A, bW, V, W, X int32
	var bX, bY, Y, g, bZ, h, B, b0, Z, aa, ab, b1, b2, ac, i, b3 int32
	var j, C, b4, ad, ae, af, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, cj, ck, cl, ag, k, cm, l, D, cn, ah, ai, aj int32
	var co, cp, cq, cr, ak, n, cs, o, E, ct, al, am, an, cu, cv, ao int32
	var p, cw, q, F, cx, ap, aq, ar, cy, cz, cA, cB, cC, as, at, cD int32
	var cE, cF, cG, cH, au, r, cI, s, G, cJ, av, aw, ax, cK, cL, t int32
	var cM, cN, cO, cP, cQ, cR, ay, u, cS, v, H, cT, az, aA, aB, cU int32
	var cV, aC, w, cW, x, I, cX, aD, aE, aF, cY, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, J, c9, da, db, aG, y, dc, z, K, dd, aH int32
	var aI, aJ, de, df, dg int32
	var d, aK, dh, di, aL, dj, dk, dl, dm, dn, do, dp, aM, aN, dq, dr int64
	var ds, dt, du, dv, dw, dx, L, N, aO, aP, dy, dz, dA, dB, dC, dD int64
	var aQ, dE, aR, aS, dF, dG, dH, dI, aT, dJ, dK, aU, aV, dL, dM, aW int64
	var dN, dO, aX, aY, dP, dQ, aZ, dR, dS, a0, a1, dT, dU, a2, dV, dW int64
	var dX, dY, dZ, d0, a3, d1, d2, a4, d3, d4, a5, a6, d5, d6, d7, d8 int64
	var d9, ea, eb, ec, ed, ee, O, P, a7, a8, ef, eg, eh, ei, ej, ek int64
	var el, em, en, eo, ep, eq, a9, er, es, et, eu, ev, ew, ex, ey, ez int64
	var eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, ba, bb, bc, bd, eK, eL int64
	var eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1 int64
	var e2, e3, e4, Q, R, e5, e6, e7, e8, e9, fa, fb, fc, be, fd, fe int64
	var ff, bf, bg, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, bh, bi, fq int64
	var fr, bj, fs, ft, fu, fv, fw, fx, bk, fy, fz, fA, fB, fC, fD, fE int64
	var fF, fG, fH, fI, fJ, fK, S, T, bl, bm, fL, fM, fN, fO, fP, fQ int64
	var fR, fS, bn, fT, bo, bp, bq, br, fU, fV, fW, fX, fY, fZ, bs, f0 int64
	var f1, bt, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf int64
	var gg, gh, gi, gj, gk, bu, bv, gl, gm, gn, gp, gq, gr int64
	var bw, bx, by, gs, gt, gu, gv, gw, gx, bz, bA, bB, bC, bD, bE, bF float64
	var bG, bH, bI, bJ, bK, gy, gz, gA, gB, gC, gD, gE, gF, gG, bL, gH float64
	var bM, bN, gI, gJ, gK, gL, gM, bO, bP, gN, gO float64
	bQ = m.G0
	b = bQ - 4016
	m.G0 = b
	if 33030144 <= uint32(b+1968) {
		goto i
	}
	bR = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bR-(b+1968)) < 131073 {
		goto i
	}
	Fn8678(m, b+1968)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
i:
	d = 0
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
	aK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(aK+-1) {
		goto A
	}
	bw = *(*float64)(unsafe.Add(a, uint32(l4)))
	bx = float64(0)
	if base.F64_gt(bw, bx)|base.F64_lt(bw, bx) != 1 {
		goto d
	}
B:
	by = float64(98992)
C:
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = by
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aL
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dl
	Fn9907(m, b+1744, b+1424)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	U = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	gs = *(*float64)(unsafe.Add(a, uint32(l2)))
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dm == 7 {
		goto D
	}
	e = U
E:
	if e == 0 {
		f = U
		goto F
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = bV
F:
	if f == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[4])))
	if int32(uint32(A)>>16) != f {
		goto j
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	V = c + bW
	W = A & 65535
	X = W << 3
	dn = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dn
	gt = *(*float64)(unsafe.Add(a, uint32(V+X+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = gt
G:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aM
	Fn10157(m, b+1904, b+1392, 124552, 3639408)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = dt
	Y = 0
	gu = *(*float64)(unsafe.Add(a, uint32(l2)))
	du = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if du == 7 {
		goto H
	}
	g = Y
I:
	if g == 0 {
		h = Y
		goto J
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bZ
J:
	if h == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[5])))
	if int32(uint32(B)>>16) != h {
		goto k
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	Z = c + b0
	aa = B & 65535
	ab = aa << 3
	dv = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dv
	gv = *(*float64)(unsafe.Add(a, uint32(Z+ab+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = gv
K:
	L = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = L
	aO = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aO
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = L
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dy
	Fn9870(m, b+1888, b+1360, b+1344, b+1328)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	ac = 0
	gw = *(*float64)(unsafe.Add(a, uint32(l2)))
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dA == 7 {
		goto L
	}
	i = ac
M:
	if i == 0 {
		j = ac
		goto N
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = b3
N:
	if j == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[6])))
	if int32(uint32(C)>>16) != j {
		goto l
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	ad = c + b4
	ae = C & 65535
	af = ae << 3
	dB = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dB
	gx = *(*float64)(unsafe.Add(a, uint32(ad+af+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = gx
O:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aQ
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = dE
	if base.I32_wrap_i64(aQ) == 0 {
		goto P
	}
	aR = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = aR
	aS = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aS
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aS
	Fn9166(m, b+1744, b+1296, 124552, b+1280, 3639624, 1)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dI
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	if 1 < uint64(aT+-1) {
		goto Q
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	bA = float64(0)
	if base.F64_gt(bz, bA)|base.F64_lt(bz, bA) == 1 {
		goto m
	}
n:
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = e0
	au = 0
	gF = *(*float64)(unsafe.Add(a, uint32(l2)))
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e1 == 7 {
		goto R
	}
	r = au
S:
	if r == 0 {
		s = au
		goto T
	}
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = cI
T:
	if s == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[7])))
	if int32(uint32(G)>>16) != s {
		goto o
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	av = c + cJ
	aw = G & 65535
	ax = aw << 3
	e2 = int64(*(*uint8)(unsafe.Add(a, uint32(av+aw+ax&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = e2
	gG = *(*float64)(unsafe.Add(a, uint32(av+ax+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = gG
U:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = R
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fc
	Fn9933(m, b+1744, b+672, b+656, b+640, b+624, b+608)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
V:
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 37
	bL = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = bL
	t = c + l1
	be = int64(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	gH = *(*float64)(unsafe.Add(a, uint32(t)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = be
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fd
	Fn10157(m, b+1872, b+592, 376, 3640560)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ff
	Fn8763(m, b+1552, b+576)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	bf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bf
	bg = 4688562771929858048
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bf
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fj
	Fn9218(m, b+1856, b+560, b+544, b+528)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fp
	Fn9870(m, b+1744, b+512, b+496, b+480)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	bh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bh
	bi = 4638918722424143872
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bi
	fq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bi
	Fn9906(m, b+1520, b+464, b+448)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	if 1 < uint64(bj+-1) {
		goto W
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	bN = float64(0)
	if base.F64_gt(bM, bN)|base.F64_lt(bM, bN) == 1 {
		goto p
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = bL
	fR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fS
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	gM = *(*float64)(unsafe.Add(a, uint32(t)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bn
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fT
	Fn10157(m, b+1744, b+272, 376, 3640920)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bo
	Fn8763(m, b+1472, b+256)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bq
	br = 4688813323142037504
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bq
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fX
	Fn9218(m, b+1840, b+240, b+224, b+208)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fZ
	Fn10157(m, b+1824, b+192, 145296, 3640992)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	if 1 < uint64(bs+-1) {
		goto X
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	bP = float64(0)
	J = base.F64_gt(bO, bP) | base.F64_lt(bO, bP)
r:
	bt = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bt
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f3
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_s(J)
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bt
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f4
	Fn9876(m, b+1792, b+160, b+144, b+128, b+112)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(b)+1944))
	if da == 0 {
		goto Y
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gc
	Fn9166(m, b+1776, b+96, 127048, b+80, 3641064, 1)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
Z:
	gd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ge
	aG = 0
	gN = *(*float64)(unsafe.Add(a, uint32(l2)))
	gf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gf == 7 {
		goto aa
	}
	y = aG
ab:
	if y == 0 {
		z = aG
		goto ac
	}
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = dc
ac:
	if z == 0 {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[8])))
	if int32(uint32(K)>>16) != z {
		goto s
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aH = c + dd
	aI = K & 65535
	aJ = aI << 3
	gg = int64(*(*uint8)(unsafe.Add(a, uint32(aH+aI+aJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gg
	gO = *(*float64)(unsafe.Add(a, uint32(aH+aJ+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = gO
t:
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = gk
ad:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bv
	gl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b))) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gr
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	df = m.ExcPending
	if df == 0 {
		m.G0 = b + 4016
		return
	}
a:
	return
d:
	by = float64(98968)
	goto C
A:
	if aK == 0 {
		goto d
	}
	dh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = di
	bT = Fn10003(m, b+1440)
	a = m.M
	if bT != 0 {
		goto B
	}
	goto d
D:
	e = base.I32_trunc_sat_f64_u(gs)
	goto E
j:
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dp
	Fn9162(m, b+1744, b+1408, 245536, 3639336)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto G
H:
	g = base.I32_trunc_sat_f64_u(gu)
	goto I
k:
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dx
	Fn9162(m, b+1744, b+1376, 310312, 3639480)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto K
L:
	i = base.I32_trunc_sat_f64_u(gw)
	goto M
l:
	dC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dD
	Fn9162(m, b+1744, b+1312, 245536, 3639552)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto O
Y:
	Fn10017(m, 42, 96824)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(a3+-1) {
		goto ae
	}
	bH = *(*float64)(unsafe.Add(a, uint32(l5)))
	bI = float64(0)
	if base.F64_gt(bH, bI)|base.F64_lt(bH, bI) != 1 {
		goto f
	}
c:
	ck = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ck == 0 {
		goto af
	}
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = a5
	a6 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = a6
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a6
	Fn9166(m, b+1744, b+896, 111736, b+880, 3639768, 1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ea
	ag = 0
	gy = *(*float64)(unsafe.Add(a, uint32(l2)))
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eb == 7 {
		goto ag
	}
	k = ag
ah:
	if k == 0 {
		l = ag
		goto ai
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = cm
ai:
	if l == 0 {
		goto u
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[9])))
	if int32(uint32(D)>>16) != l {
		goto u
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	ah = c + cn
	ai = D & 65535
	aj = ai << 3
	ec = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ec
	gz = *(*float64)(unsafe.Add(a, uint32(ah+aj+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = gz
aj:
	O = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = P
	a7 = 4681544039453949952
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = a7
	a8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = O
	ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a8
	Fn9876(m, b+1840, b+848, b+832, b+816, b+800)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+1944))
	if cq == 0 {
		goto ak
	}
	ej = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = em
	Fn9166(m, b+1824, b+784, 127048, b+768, 3639912, 1)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	ak = 0
	gA = *(*float64)(unsafe.Add(a, uint32(l2)))
	en = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if en == 7 {
		goto al
	}
	n = ak
am:
	if n == 0 {
		o = ak
		goto an
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = cs
an:
	if o == 0 {
		goto v
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[10])))
	if int32(uint32(E)>>16) != o {
		goto v
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	al = c + ct
	am = E & 65535
	an = am << 3
	eo = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eo
	gB = *(*float64)(unsafe.Add(a, uint32(al+an+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = gB
ao:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = a9
	er = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = er
	if base.I32_wrap_i64(a9) == 0 {
		goto ap
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ev
	Fn9166(m, b+1744, b+736, 124552, b+720, 3640056, 1)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ez
	ao = 0
	gC = *(*float64)(unsafe.Add(a, uint32(l2)))
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eA == 7 {
		goto aq
	}
	p = ao
ar:
	if p == 0 {
		q = ao
		goto as
	}
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = cw
as:
	if q == 0 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[11])))
	if int32(uint32(F)>>16) != q {
		goto w
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ap = c + cx
	aq = F & 65535
	ar = aq << 3
	eB = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eB
	gD = *(*float64)(unsafe.Add(a, uint32(ap+ar+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = gD
at:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = eF
	goto ad
au:
	Fn10017(m, 42, 96824)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn10017(m, 42, 96824)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aU
	aV = 4635400285215260672
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = aV
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aU
	Fn9906(m, b+1696, b+1248, b+1232)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	if 1 < uint64(aW+-1) {
		goto av
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	bC = float64(0)
	if base.F64_gt(bB, bC)|base.F64_lt(bB, bC) != 1 {
		goto g
	}
b:
	ce = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ce == 0 {
		goto au
	}
	dX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d0
	Fn9166(m, b+1936, b+1104, 111736, b+1088, 3639696, 1)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto V
Q:
	if aT == 0 {
		goto n
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dK
	b7 = Fn10003(m, b+1264)
	a = m.M
	if b7 == 0 {
		goto n
	}
	goto m
g:
	aX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aX
	aY = 4638918722424143872
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aY
	dP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aX
	Fn9906(m, b+1664, b+1200, b+1184)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if 1 < uint64(aZ+-1) {
		goto aw
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	bE = float64(0)
	if base.F64_gt(bD, bE)|base.F64_lt(bD, bE) != 1 {
		goto h
	}
	goto b
av:
	if aW == 0 {
		goto g
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dO
	b9 = Fn10003(m, b+1216)
	a = m.M
	if b9 != 0 {
		goto b
	}
	goto g
h:
	a0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = a0
	a1 = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = a1
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = a0
	Fn9906(m, b+1632, b+1152, b+1136)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if 1 < uint64(a2+-1) {
		goto ax
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	bG = float64(0)
	if base.F64_gt(bF, bG)|base.F64_lt(bF, bG) == 1 {
		goto b
	}
	goto e
aw:
	if aZ == 0 {
		goto h
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dS
	cb = Fn10003(m, b+1168)
	a = m.M
	if cb != 0 {
		goto b
	}
	goto h
ax:
	if a2 == 0 {
		goto e
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dW
	cd = Fn10003(m, b+1120)
	a = m.M
	if cd == 0 {
		goto e
	}
	goto b
x:
	eG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eJ
	Fn10155(m, b+1744, b+1040, 245448, 3640200, 1)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bb
	bc = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bc
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bc
	as = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(as)
	at = c + as
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(at)+1296)))
	gE = *(*float64)(unsafe.Add(a, uint32(at)+1288))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bd
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eK
	Fn10157(m, b+1808, b+1024, 310232, 3640272)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eM
	Fn10155(m, b+1776, b+1008, 245536, 3640344, 1)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eO
	Fn10157(m, b+1760, b+992, 262944, 3640416)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eS = *(*int64)(unsafe.Add(a, uint32(l2)))
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eR
	Fn9876(m, b+1568, b+976, b+960, b+944, b+928)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eY
	Fn10015(m, b+912)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(a4+-1) {
		goto ay
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(l4)))
	bK = float64(0)
	if base.F64_gt(bJ, bK)|base.F64_lt(bJ, bK) != 1 {
		goto c
	}
	goto x
ae:
	if a3 == 0 {
		goto f
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d2
	ci = Fn10003(m, b+1072)
	a = m.M
	if ci != 0 {
		goto c
	}
	goto f
ay:
	if a4 == 0 {
		goto c
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d4
	cj = Fn10003(m, b+1056)
	a = m.M
	if cj != 0 {
		goto x
	}
	goto c
ap:
	Fn10017(m, 42, 96824)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn10017(m, 42, 96824)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn10017(m, 42, 96824)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	k = base.I32_trunc_sat_f64_u(gy)
	goto ah
u:
	ed = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ee
	Fn9162(m, b+1744, b+864, 310360, 3639840)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto aj
al:
	n = base.I32_trunc_sat_f64_u(gA)
	goto am
v:
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eq
	Fn9162(m, b+1744, b+752, 245536, 3639984)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto ao
aq:
	p = base.I32_trunc_sat_f64_u(gC)
	goto ar
w:
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eD
	Fn9162(m, b+1744, b+704, 245008, 3640128)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto at
R:
	r = base.I32_trunc_sat_f64_u(gF)
	goto S
o:
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e4
	Fn9162(m, b+1744, b+688, 280192, 3640488)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto U
p:
	ay = 0
	gI = *(*float64)(unsafe.Add(a, uint32(l2)))
	fu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fu == 7 {
		goto az
	}
	u = ay
aA:
	if u == 0 {
		v = ay
		goto aB
	}
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = cS
aB:
	if v == 0 {
		goto y
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[12])))
	if int32(uint32(H)>>16) != v {
		goto y
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	az = c + cT
	aA = H & 65535
	aB = aA << 3
	fv = int64(*(*uint8)(unsafe.Add(a, uint32(az+aA+aB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fv
	gJ = *(*float64)(unsafe.Add(a, uint32(az+aB+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = gJ
aC:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bk
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fy
	if base.I32_wrap_i64(bk) == 0 {
		goto aD
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fC
	Fn9166(m, b+1744, b+400, 124552, b+384, 3640704, 1)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fG
	aC = 0
	gK = *(*float64)(unsafe.Add(a, uint32(l2)))
	fH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fH == 7 {
		goto aE
	}
	w = aC
aF:
	if w == 0 {
		x = aC
		goto aG
	}
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = cW
aG:
	if x == 0 {
		goto z
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[13])))
	if int32(uint32(I)>>16) != x {
		goto z
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aD = c + cX
	aE = I & 65535
	aF = aE << 3
	fI = int64(*(*uint8)(unsafe.Add(a, uint32(aD+aE+aF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fI
	gL = *(*float64)(unsafe.Add(a, uint32(aD+aF+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = gL
aH:
	S = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = S
	bl = 4681544039453949952
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bl
	bm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = S
	fL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fL
	Fn9870(m, b+1840, b+352, b+336, b+320)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+1944))
	if c0 == 0 {
		goto aI
	}
	fN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fQ
	Fn9166(m, b+1824, b+304, 127048, b+288, 3640848, 1)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto Z
W:
	if bj == 0 {
		goto q
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ft
	cR = Fn10003(m, b+432)
	a = m.M
	if cR == 0 {
		goto q
	}
	goto p
az:
	u = base.I32_trunc_sat_f64_u(gI)
	goto aA
y:
	fw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fx
	Fn9162(m, b+1744, b+416, 245536, 3640632)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto aC
aI:
	Fn10017(m, 42, 96824)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	Fn10017(m, 42, 96824)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	w = base.I32_trunc_sat_f64_u(gK)
	goto aF
z:
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fK
	Fn9162(m, b+1744, b+368, 310312, 3640776)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto aH
X:
	if base.B2i32(bs == 0) != 0 {
		J = 0
		goto r
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f1
	c8 = Fn10003(m, b+176)
	a = m.M
	J = c8
	goto r
aa:
	y = base.I32_trunc_sat_f64_u(gN)
	goto ab
s:
	gh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gi
	Fn9162(m, b+1744, b+64, 245008, 3641136)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto t
	goto t
}
func Fn5488(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var bx, a, by, bz, bA, bB, d, i, bC, bD, bE, bF, bG, T, j, U int32
	var C, bH, bI, bJ, V, bK, bL, bM, bN, bO, bP, bQ, bR, bS, W, X int32
	var bT, bU, bV, bW, bX, bY, bZ, w, x, Y, Z, b0, b1, b2, b3, aa int32
	var ab, b4, b5, b6, b7, b8, ac, b9, ad, ca, cb, cc, cd, ce, cf, cg int32
	var ch, ci, cj, ck, cl, ae, D, g, af, cm, cn, ag, co, E, cp, cq int32
	var cr, ah, ai, cs, ct, cu, s, t, cv, cw, cx, aj, F, ak, al, f int32
	var am, cy, cz, an, cA, G, cB, cC, cD, ao, ap, cE, cF, cG, u, r int32
	var cH, aq, y, cI, cJ, cK, ar, z, as, H, cL, cM, v, at, au, cN int32
	var cO, cP, av, aw, ax, ay, az, cQ, aA, aB, cR int32
	var c, aC, cS, cT, cU, cV, cW, cX, cY, cZ, k, c0, c1, c2, c3, c4 int64
	var c5, c6, c7, c8, c9, da, db, dc, dd, de, df, aD, aE, dg, aF, dh int64
	var di, dj, aG, aH, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, I, du int64
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK int64
	var dL, dM, dN, dO, dP, dQ, aI, aJ, aK, aL, dR, dS, dT, dU, dV, dW int64
	var dX, dY, aM, dZ, d0, d1, d2, d3, d4, d5, aN, aO, aP, aQ, d6, d7 int64
	var d8, d9, ea, eb, ec, ed, aR, aS, J, K, ee, ef, eg, eh, ei, ej int64
	var A, ek, el, em, en, eo, ep, B, eq, aT, aU, aV, aW, er, es, et int64
	var eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, aX, eF, eG, aY, aZ int64
	var L, N, eH, eI, eJ, eK, eL, eM, a0, a1, eN, eO, eP, eQ, eR, eS int64
	var eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, a2, e3, a3, a4, e4, e5 int64
	var a5, a6, l, e6, e7, e8, e9, n, a7, a8, fa, fb, fc, fd, fe, ff int64
	var fg, a9, ba, fh, bb, fi, fj, fk, O, bc, fl, fm, fn, fo, fp, fq int64
	var fr, fs, ft, fu, fv, fw, bd, be, fx, fy, bf, bg, o, fz, fA, fB int64
	var fC, p, bh, bi, fD, fE, fF, fG, fH, bj, bk, fI, bl, fJ, fK, fL int64
	var bm, P, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ int64
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf int64
	var gg, gh int64
	var h, gi, gj, gk, gl, bn, bo, gm, gn, gp, bp, bq, gq, Q, gr, br float64
	var bs, gs, gt, gu, e, gv, bt, bu, gw, R, gx, gy, q, gz, bv, S float64
	var bw float64
	_ = bC
	bx = m.G0
	a = bx - 3824
	m.G0 = a
	if 33030144 <= uint32(a+1776) {
		goto t
	}
	by = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(by-(a+1776)) < 131073 {
		goto t
	}
	Fn8678(m, a+1776)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
t:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = c
	aC = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = c
	Fn9311(m, a+1760, a+1360, a+1344)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = int32(*(*uint8)(unsafe.Add(b, _consts[2])))
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	i = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	bC = base.B2i32(i != 72)
	h = float64(0)
I:
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1744)) = h
	if i != 72 {
		goto J
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = 1
	gi = *(*float64)(unsafe.Add(b, uint32(l2)))
	bD = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(gi))))
	*(*float64)(unsafe.Add(b, uint32(a)+1728)) = base.F64_convert_i32_u(bD)
K:
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	if cU != 1 {
		goto u
	}
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	if cV != 1 {
		goto u
	}
	gj = *(*float64)(unsafe.Add(b, uint32(a)+1744))
	gk = *(*float64)(unsafe.Add(b, uint32(a)+1728))
	if base.F64_lt(gj, gk) != 0 {
		goto v
	}
L:
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = ed
	Fn9551(m, a+1744, a+1280)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(b, _consts[3]))
	b4 = Fn10113(m, ab+4640, aa)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1728)) = base.F64_convert_i32_u(b4)
	gn = *(*float64)(unsafe.Add(b, uint32(a)+1744))
	b5 = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(gn))+12))
	if b5 == aa {
		goto M
	}
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = aR
	Fn10157(m, a+1504, a+1264, 97256, 4445304)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = J
	ee = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = eh
	Fn9870(m, a+1504, a+1248, a+1232, a+1216)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = ej
N:
	B = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = B
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = eq
	if B == 0 {
		goto w
	}
	gp = *(*float64)(unsafe.Add(b, uint32(a)+1680))
	ac = base.I32_trunc_sat_f64_u(gp)
	if B != 7 {
		goto O
	}
	if ac == 0 {
		goto w
	}
O:
	b9 = Fn10113(m, ab+4641, 0)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1664)) = base.F64_convert_i32_u(b9)
	ad = base.I32_wrap_i64(B)
	if ad == 81 {
		goto P
	}
	if ad != 72 {
		goto Q
	}
	ca = *(*int32)(unsafe.Add(b, uint32(d+ac)+12))
	if ca == 0 {
		goto R
	}
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = aT
	Fn10157(m, a+1584, a+1024, 435952, 4445376)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = aV
	er = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = eu
	Fn9870(m, a+1616, a+1008, a+992, a+976)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
S:
	eB = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = eC
x:
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = a2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = e3
	a3 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = a3
	a4 = a2 & 4294967295
	if a4 == 72 {
		goto T
	}
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = e5
	Fn9115(m, a+1504, a+864)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = a5
	Fn10116(m, a+848)
	b = m.M
T:
	gq = *(*float64)(unsafe.Add(b, uint32(a)+1744))
	ae = base.I32_trunc_sat_f64_u(gq)
	D = d + ae
	Q = float64(0)
	g = 0
y:
	if a4 != 72 {
		goto U
	}
	af = *(*int32)(unsafe.Add(b, uint32(D)))
	if af <= g {
		goto b
	}
	if uint32(af) <= uint32(g) {
		goto c
	}
	cm = *(*int32)(unsafe.Add(b, uint32(D)+8))
	if uint32(cm) <= uint32(g) {
		goto c
	}
	cn = *(*int32)(unsafe.Add(b, uint32(D)+4))
	l = *(*int64)(unsafe.Add(b, uint32(d+cn+g<<3)))
	if l == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(l) {
		goto V
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = l
d:
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = ba
	fh = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = fh
	if base.I32_wrap_i64(ba) != 0 {
		goto W
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = base.F64_convert_i32_u(ae)
	bb = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bb
	fi = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = fi
	Fn9424(m, a+1504, a+784, g)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = fk
W:
	s = a + 1664
	t = g + 1
e:
	O = *(*int64)(unsafe.Add(b, uint32(s)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = O
	bc = *(*int64)(unsafe.Add(b, uint32(s)))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = O
	if base.I32_wrap_i64(O) != 1 {
		goto X
	}
	fl = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = fo
	Fn9290(m, a+1504, a+736, a+720)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = fq
Y:
	bd = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = bd
	be = int64(*(*uint32)(unsafe.Add(b, uint32(a)+1672)))
	if be == 72 {
		goto Z
	}
	fx = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = fy
	Fn9115(m, a+1504, a+704)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bf
	Fn10116(m, a+688)
	b = m.M
Z:
	gt = *(*float64)(unsafe.Add(b, uint32(a)+1664))
	aj = base.I32_trunc_sat_f64_u(gt)
	F = d + aj
	gu = *(*float64)(unsafe.Add(b, uint32(l2)))
	ak = base.I32_trunc_sat_f64_u(gu)
	al = d + ak
	e = Q
	f = 0
f:
	if be != 72 {
		goto aa
	}
	am = *(*int32)(unsafe.Add(b, uint32(F)))
	if am <= f {
		goto g
	}
	if uint32(am) <= uint32(f) {
		goto h
	}
	cy = *(*int32)(unsafe.Add(b, uint32(F)+8))
	if uint32(cy) <= uint32(f) {
		goto h
	}
	cz = *(*int32)(unsafe.Add(b, uint32(F)+4))
	o = *(*int64)(unsafe.Add(b, uint32(d+cz+f<<3)))
	if o == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(o) {
		goto ab
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = o
i:
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = bk
	fI = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = fI
	if base.I32_wrap_i64(bk) != 0 {
		goto ac
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1392)) = base.F64_convert_i32_u(aj)
	bl = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bl
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = fJ
	Fn9424(m, a+1504, a+624, f)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = fL
ac:
	u = a + 1584
	r = f + 1
j:
	bm = *(*int64)(unsafe.Add(b, uint32(u)))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = bm
	P = *(*int64)(unsafe.Add(b, uint32(u)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1584)) = e
	R = base.F64_add(e, float64(1))
	if i == 72 {
		goto ad
	}
	if i == 81 {
		goto ae
	}
	if i != 0 {
		goto af
	}
	Fn10017(m, 42, 96824)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
J:
	cS = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = cT
	Fn9872(m, a+1728, a+1328)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto K
v:
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1696)) = h
	if i != 72 {
		goto ag
	}
	if base.F64_gt(h, float64(-1)) == 0 {
		goto z
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto z
	}
	j = base.I32_trunc_sat_f64_u(h)
ah:
	if 2147483646 < uint32(j) {
		goto A
	}
	if base.F64_ne(h, base.F64_convert_i32_u(j)) != 0 {
		goto A
	}
	gl = *(*float64)(unsafe.Add(b, uint32(l2)))
	U = base.I32_trunc_sat_f64_u(gl)
	C = d + U
	bH = *(*int32)(unsafe.Add(b, uint32(C)))
	if uint32(bH) <= uint32(j) {
		goto k
	}
	bI = *(*int32)(unsafe.Add(b, uint32(C)+8))
	if uint32(bI) <= uint32(j) {
		goto k
	}
	bJ = *(*int32)(unsafe.Add(b, uint32(C)+4))
	k = *(*int64)(unsafe.Add(b, uint32(d+bJ+j<<3)))
	if k == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(k) {
		goto ai
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = k
l:
	aE = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = aE
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = dg
	if base.I32_wrap_i64(aE) != 0 {
		goto aj
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = base.F64_convert_i32_u(U)
	aF = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aF
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = dh
	Fn9424(m, a+1664, a+368, j)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
aj:
	di = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = dj
m:
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aG
	Fn5487(m, a+1648, a+352)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(b, uint32(a)+1656))
	if bP != 1 {
		goto ak
	}
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = dn
	Fn9290(m, a+1696, a+304, a+288)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
al:
	I = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = I
	du = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = du
	if 1 < uint64(I+-1) {
		goto am
	}
	bn = *(*float64)(unsafe.Add(b, uint32(a)+1696))
	bo = float64(0)
	if base.F64_gt(bn, bo)|base.F64_lt(bn, bo) != 1 {
		goto n
	}
B:
	bW = *(*int32)(unsafe.Add(b, uint32(a)+1688))
	if bW != 72 {
		goto an
	}
	gm = *(*float64)(unsafe.Add(b, uint32(a)+1680))
	bX = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(gm))+12))
	if bX == 0 {
		goto ao
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aI
	Fn10157(m, a+1632, a+96, 111680, 4445232)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aK
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = dU
	Fn9870(m, a+1504, a+80, a+64, a+48)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = dW
ap:
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = d5
aq:
	h = base.F64_add(h, float64(1))
	goto I
u:
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = cZ
	bF = Fn10149(m, a+1312, a+1296)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF != -1 {
		goto L
	}
	goto v
k:
	aD = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = aD
	goto l
ag:
	if i&-129 != 67 {
		goto ar
	}
	c4 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = c7
	Fn9060(m, a+1504, a+432, a+416)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = c9
	goto m
z:
	if base.F64_gt(h, float64(0)) != 0 {
		goto as
	}
	T = 0
at:
	j = T
	goto ah
as:
	T = -1
	goto at
A:
	c0 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = c3
	Fn9878(m, a+1680, a+400, a+384)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto m
ai:
	if k&4398046511104 != 0 {
		V = a + 1504
		*(*int64)(unsafe.Add(b, uint32(V)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1504)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto l
ar:
	da = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = da
	db = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = dd
	Fn9878(m, a+1504, a+464, a+448)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = df
	goto m
ak:
	do = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = dr
	Fn9290(m, a+1504, a+336, a+320)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = dt
	goto al
n:
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = dA
	W = 0
	X = Fn10106(m, W, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+X))) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+1616)) = base.F64_convert_i32_u(X)
	bT = *(*int32)(unsafe.Add(b, uint32(a)+1640))
	if bT != 1 {
		goto au
	}
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = dG
	Fn9292(m, a+1600, a+208, a+192, a+176)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
av:
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = dQ
	goto B
am:
	if I == 0 {
		goto n
	}
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = dw
	bS = Fn10003(m, a+272)
	b = m.M
	if bS != 0 {
		goto B
	}
	goto n
au:
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = dM
	Fn9292(m, a+1504, a+256, a+240, a+224)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = dO
	goto av
an:
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aN
	Fn10157(m, a+1568, a+160, 111680, 6251496)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aP
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d9
	Fn9870(m, a+1504, a+144, a+128, a+112)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = eb
	goto aq
ao:
	w = Fn10049(m, bB, 72)
	b = m.M
	x = d + w
	*(*int64)(unsafe.Add(b, uint32(x)+8)) = 2
	Y = 16
	*(*int32)(unsafe.Add(b, uint32(x)+4)) = w + Y
	Z = 0
	*(*int32)(unsafe.Add(b, uint32(x))) = Z
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = dY
	Fn10109(m, w, Z, a+32)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(x))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = base.F64_convert_i32_u(w)
	aM = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aM
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a))) = d1
	Fn9301(m, a+1504, a+Y, a)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = d3
	goto ap
M:
	A = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = A
	ek = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = en
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = A
	Fn8733(m, a+1504, a+1200, a+1184, a+1168)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = ep
	goto N
C:
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = e2
	goto x
o:
	eV = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = eY
	Fn9055(m, a+1504, a+1056, a+1040)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = e0
	goto C
w:
	Fn10017(m, 42, 97192)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = a0
	Fn10157(m, a+1552, a+928, 435952, 6251568)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = eS
	Fn9870(m, a+1504, a+912, a+896, a+880)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = eU
	goto x
P:
	eD = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = eE
	Fn8778(m, a+1440, a+1152)
	b = m.M
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	if 1 < uint64(aX+-1) {
		goto aw
	}
	bp = *(*float64)(unsafe.Add(b, uint32(a)+1440))
	bq = float64(0)
	if base.F64_gt(bp, bq)|base.F64_lt(bp, bq) == 1 {
		goto D
	}
	goto o
R:
	ev = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ey
	Fn8739(m, a+1504, a+960, a+944)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ez = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = eA
	goto S
D:
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = aY
	Fn10157(m, a+1504, a+1120, 435952, 4445448)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = L
	eH = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = eK
	Fn9870(m, a+1504, a+1104, a+1088, a+1072)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = eM
	goto C
aw:
	if aX == 0 {
		goto o
	}
	eF = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = eG
	ce = Fn10003(m, a+1136)
	b = m.M
	if ce == 0 {
		goto o
	}
	goto D
c:
	a9 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = a9
	goto d
b:
	fc = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	if fc != 0 {
		goto ax
	}
	gs = *(*float64)(unsafe.Add(b, uint32(a)+1728))
	if base.I32_trunc_sat_f64_u(gs) == 0 {
		goto ay
	}
ax:
	Fn10117(m)
	b = m.M
	fd = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = fe
	Fn9116(m, a+1504, a+800)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
ay:
	ff = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = fg
	m.G0 = a + 3824
	return
U:
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = e7
	Fn9207(m, a+1504, a+832)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = e9
	gr = *(*float64)(unsafe.Add(b, uint32(a)+1728))
	E = d + base.I32_trunc_sat_f64_u(gr)
	cp = *(*int32)(unsafe.Add(b, uint32(E)))
	if uint32(cp) < 3 {
		goto p
	}
	cq = *(*int32)(unsafe.Add(b, uint32(E)+8))
	if uint32(cq) <= 2 {
		goto p
	}
	cr = *(*int32)(unsafe.Add(b, uint32(E)+4))
	n = *(*int64)(unsafe.Add(b, uint32(d+cr)+16))
	if n == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(n) {
		goto az
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = n
q:
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	if 1 < uint64(a8+-1) {
		goto aA
	}
	br = *(*float64)(unsafe.Add(b, uint32(a)+1408))
	bs = float64(0)
	if base.F64_gt(br, bs)|base.F64_lt(br, bs) != 1 {
		s = a + 1568
		t = g
		goto e
	}
	goto b
V:
	if l&4398046511104 != 0 {
		ag = a + 1504
		*(*int64)(unsafe.Add(b, uint32(ag)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ag))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1504)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto d
p:
	a7 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = a7
	goto q
az:
	if n&4398046511104 != 0 {
		ah = a + 1408
		*(*int64)(unsafe.Add(b, uint32(ah)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ah))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1408)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto q
aA:
	ai = a + 1568
	if a8 == 0 {
		s = ai
		t = g
		goto e
	}
	fa = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = fb
	cs = Fn10003(m, a+816)
	b = m.M
	if cs == 0 {
		s = ai
		t = g
		goto e
	}
	goto b
X:
	fr = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = fu
	Fn9290(m, a+1504, a+768, a+752)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = fw
	goto Y
h:
	bj = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = bj
	goto i
g:
	fF = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	if fF != 0 {
		goto aB
	}
	gw = *(*float64)(unsafe.Add(b, uint32(a)+1632))
	if base.I32_trunc_sat_f64_u(gw) == 0 {
		Q = e
		g = t
		goto y
	}
aB:
	Fn10117(m)
	b = m.M
	fG = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = fH
	Fn9116(m, a+1504, a+640)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	Q = e
	g = t
	goto y
aa:
	fz = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = fA
	Fn9207(m, a+1504, a+672)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = fC
	gv = *(*float64)(unsafe.Add(b, uint32(a)+1632))
	G = d + base.I32_trunc_sat_f64_u(gv)
	cB = *(*int32)(unsafe.Add(b, uint32(G)))
	if uint32(cB) < 3 {
		goto r
	}
	cC = *(*int32)(unsafe.Add(b, uint32(G)+8))
	if uint32(cC) <= 2 {
		goto r
	}
	cD = *(*int32)(unsafe.Add(b, uint32(G)+4))
	p = *(*int64)(unsafe.Add(b, uint32(d+cD)+16))
	if p == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(p) {
		goto aC
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = p
s:
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	if 1 < uint64(bi+-1) {
		goto aD
	}
	bt = *(*float64)(unsafe.Add(b, uint32(a)+1376))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) != 1 {
		u = a + 1568
		r = f
		goto j
	}
	goto g
ab:
	if o&4398046511104 != 0 {
		an = a + 1504
		*(*int64)(unsafe.Add(b, uint32(an)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(an))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1504)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto i
r:
	bh = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = bh
	goto s
aC:
	if p&4398046511104 != 0 {
		ao = a + 1376
		*(*int64)(unsafe.Add(b, uint32(ao)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ao))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto s
aD:
	ap = a + 1568
	if bi == 0 {
		u = ap
		r = f
		goto j
	}
	fD = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = fE
	cE = Fn10003(m, a+656)
	b = m.M
	if cE == 0 {
		u = ap
		r = f
		goto j
	}
	goto g
af:
	ga = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = gf
	Fn9292(m, a+1504, a+512, a+496, a+480)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = gh
	e = R
	f = r
	goto f
ae:
	if P != 1 {
		goto aE
	}
	gx = *(*float64)(unsafe.Add(b, uint32(a)+1600))
	q = gx
aF:
	if base.F64_gt(e, float64(-1)) == 0 {
		goto E
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto E
	}
	z = base.I32_trunc_sat_f64_u(e)
aG:
	if base.F64_ne(e, base.F64_convert_i32_u(z)) != 0 {
		goto F
	}
	as = *(*int32)(unsafe.Add(b, uint32(al)))
	if as != -1 {
		az = as
		goto aH
	}
	f4 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = f5
	H = a + 592
	cL = 0
	cM = m.G0
	v = cM - 16
	m.G0 = v
	at = *(*int32)(unsafe.Add(b, _consts[0]))
	gz = *(*float64)(unsafe.Add(b, uint32(H)))
	au = at + base.I32_trunc_sat_f64_u(gz)
	cN = *(*int32)(unsafe.Add(b, uint32(au)+4))
	cO = *(*int32)(unsafe.Add(b, uint32(au)+8))
	cP = *(*int32)(unsafe.Add(b, uint32(cN-cO+at)))
	if cP&2147483647 == 2147483646 {
		ay = cL
		goto aI
	}
	f6 = *(*int64)(unsafe.Add(b, uint32(H)+8))
	*(*int64)(unsafe.Add(b, uint32(v)+8)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(H)))
	*(*int64)(unsafe.Add(b, uint32(v))) = f7
	av = Fn9061(m, v)
	b = m.M
	aw = 0
	if aw < av {
		goto aJ
	}
	ax = aw
aK:
	ay = ax
aI:
	m.G0 = v + 16
	az = ay
aH:
	if uint32(az) <= uint32(z) {
		goto F
	}
	cQ = *(*int32)(unsafe.Add(b, uint32(al)+4))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto aL
	}
	aB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
aM:
	*(*uint8)(unsafe.Add(b, uint32(d+cQ+z)+4)) = uint8(aB)
F:
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = f9
	e = R
	f = r
	goto f
ad:
	if base.F64_gt(e, float64(-1)) == 0 {
		goto G
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto G
	}
	y = base.I32_trunc_sat_f64_u(e)
aN:
	if 2147483646 < uint32(y) {
		goto H
	}
	if base.F64_ne(e, base.F64_convert_i32_u(y)) != 0 {
		goto H
	}
	fM = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = fN
	Fn10112(m, ak, y, a+528)
	b = m.M
	fO = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = fP
aO:
	fY = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = fZ
	e = R
	f = r
	goto f
G:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aP
	}
	aq = 0
aQ:
	y = aq
	goto aN
aP:
	aq = -1
	goto aQ
H:
	fQ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = fV
	Fn9292(m, a+1504, a+576, a+560, a+544)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = fX
	goto aO
aE:
	cJ = *(*int32)(unsafe.Add(b, uint32(a)+1608))
	if cJ != 1 {
		goto aR
	}
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = f1
aS:
	gy = *(*float64)(unsafe.Add(b, uint32(a)+1504))
	q = gy
	goto aF
aR:
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = f3
	Fn9062(m, a+1504, a+608)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto aS
E:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aT
	}
	ar = 0
aU:
	z = ar
	goto aG
aT:
	ar = -1
	goto aU
aJ:
	ax = av
	goto aK
aL:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		aA = 0
		goto aV
	}
	bv = float64(4.294967296e+09)
	S = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), bv)), q)
	if base.F64_lt(S, float64(0)) != 0 {
		goto aW
	}
	bw = S
aX:
	aA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bw))
aV:
	aB = aA
	goto aM
aW:
	bw = base.F64_add(S, bv)
	goto aX
}
func Fn5673(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bN, b, bO, bP, v, bQ, g, I, w, x, bR, bS, bT, bU, J, bV int32
	var bW, K, y, c, L, bX, bY, bZ, z, b0, b1, b2, N, b3, b4, b5 int32
	var e, q, b6, O, b7, b8, P, A, b9, ca, cb, cc, cd, ce, Q, r int32
	var cf, B, R, cg, ch, ci, cj, i, f, ck, cl, cm, S, T, cn, co int32
	var cp, cq, U, V, cr, cs, ct, cu, W, X, cv, cw, cx, cy, cz, cA int32
	var cB, Y, Z, cC, cD, cE, cF, aa, cG, cH, cI, ab, cJ, cK, cL, ac int32
	var ad, cM, cN, cO, cP, ae, af, cQ, cR, cS, cT, cU, ag, cV, cW, cX int32
	var cY, cZ, c0, c1, s, t, ah, c2, c3, c4, c5, c6, c7, c8, c9, ai int32
	var h, da, aj, db, dc, dd, de, df, dg, ak, dh, di, dj, dk int32
	var d, al, dl, dm, dn, do, dp, am, an, dq, dr, ds, dt, j, du, dv int64
	var dw, dx, k, ao, ap, dy, dz, dA, dB, dC, aq, ar, as, dD, at, dE int64
	var dF, C, au, av, dG, dH, aw, ax, D, ay, dI, dJ, dK, dL, dM, u int64
	var l, E, az, dN, dO, aA, aB, aC, dP, dQ, dR, dS, aD, aE, dT, aF int64
	var dU, dV, dW, F, dX, n, aG, dY, dZ, d0, d1, aH, d2, d3, d4, d5 int64
	var d6, G, H, aI, d7, aJ, d8, d9, aK, aL, ea, eb, aM, aN, ec, ed int64
	var aO, aP, ee, ef, aQ, aR, eg, eh, aS, aT, ei, ej, aU, aV, ek, el int64
	var aW, aX, em, en, aY, aZ, eo, ep, a0, a1, eq, er, a2, a3, es, et int64
	var a4, a5, eu, ev, a6, a7, ew, ex, a8, a9, ey, ez, ba, bb, eA, eB int64
	var bc, bd, eC, eD, be, bf, eE, eF, bg, bh, eG, eH, bi, bj, eI, eJ int64
	var bk, bl, eK, eL, bm, bn, bo, bp, bq, eM, eN, eO, eP, eQ, eR, eS int64
	var eT, eU, eV, eW, eX, eY, eZ, br, e0, e1, e2, e3, e4, bs, e5, e6 int64
	var bt, e7, e8, bu, bv, e9, fa, bw, fb, fc, fd, fe, ff, fg, fh, fi int64
	var fj, fk, fl, bx, fm, fn, fo, fp, fq, fr, fs, by, ft, fu, bz, bA int64
	var bB, bC, fv, fw, fx, fy, fz, bD, bE, bF, bG, bH, bI, bJ, o, bK int64
	var fA, fB int64
	var fC, fD, bL, bM, fE, fF, fG, fH, fI, p, fJ, fK, fL, fM, fN, fO float64
	var fP, fQ, fR float64
	bN = m.G0
	b = bN - 4432
	m.G0 = b
	if 33030144 <= uint32(b+2320) {
		goto o
	}
	bO = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bO-(b+2320)) < 131073 {
		goto o
	}
	Fn8678(m, b+2320)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
o:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = d
	v = Fn10114(m, l1, 1)
	a = m.M
	bQ = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	I = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	w = Fn10049(m, I, 72)
	a = m.M
	x = g + w
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = w + 16
	*(*int32)(unsafe.Add(a, uint32(x))) = bQ
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_u(w)
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = d
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = al
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dl
	Fn8862(m, b+2304, b+1504, b+1488, b+1472)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dn
	Fn10157(m, b+2288, b+1456, 127048, 5163720)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dp
	Fn10157(m, b+2272, b+1440, 622128, 5163792)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = am
	fC = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	an = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2280)))
	if an == 72 {
		goto s
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dr
	Fn9115(m, b+2256, b+1424)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dt
	Fn10116(m, b+1408)
	a = m.M
s:
	J = g + v
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[3]))
	K = base.I32_trunc_sat_f64_u(fC)
	y = g + K
	c = bV
c:
	if an != 72 {
		goto t
	}
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if L <= c {
		goto f
	}
	if uint32(L) <= uint32(c) {
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(bX) <= uint32(c) {
		goto g
	}
	bY = *(*int32)(unsafe.Add(a, uint32(y)+4))
	j = *(*int64)(unsafe.Add(a, uint32(g+bY+c<<3)))
	if j == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(j) {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = j
h:
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = as
	dD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = dD
	if base.I32_wrap_i64(as) != 0 {
		goto v
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(K)
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = at
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dE
	Fn9424(m, b+2224, b+1344, c)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
v:
	e = c + 1
i:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = dF
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = C
	au = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = au
	q = base.I32_wrap_i64(au)
	if uint32(q+-80) < 12 {
		E = C
		goto p
	}
	fF = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	av = 0
	if q == 72 {
		u = av
		goto j
	}
	if q == 195 {
		u = av
		goto j
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dH
	Fn9115(m, b+4416, b+1328)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aw
	Fn10116(m, b+1312)
	a = m.M
	fG = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	O = base.I32_trunc_sat_f64_u(fG)
	D = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	ay = D & 4294967295
	if ay != 0 {
		goto w
	}
	if O == 0 {
		u = D
		goto j
	}
w:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dJ
	Fn8912(m, b+4416, b+1280)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dL
	Fn9207(m, b+4416, b+1264)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	fH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	Q = base.B2i32(ay == 0) | base.B2i32(O != 0)
	p = fH
	n = dM
	aG = D
x:
	*(*float64)(unsafe.Add(a, uint32(J)+8)) = p
	r = base.I32_wrap_i64(n)
	*(*uint8)(unsafe.Add(a, uint32(J)+16)) = uint8(r)
	if uint32(r) < 3 {
		goto y
	}
	Fn10056(m, v)
	a = m.M
y:
	if (base.B2i32(aG != 0)|Q)&1 == 0 {
		goto z
	}
	Fn10117(m)
	a = m.M
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dZ
	Fn9116(m, b+4416, b+1184)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
z:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = d1
	B = Fn10114(m, v, 1)
	a = m.M
	R = g + B
	*(*uint8)(unsafe.Add(a, uint32(R)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(R)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(B)
	cg = Fn10113(m, bW+8289, B)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u(cg)
	aH = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aH
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d4
	Fn5662(m, b+4416, b+1168, b+1152)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = n
	if n == 0 {
		goto q
	}
	if n != 7 {
		goto A
	}
	if base.I32_trunc_sat_f64_u(p) == 0 {
		goto q
	}
A:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d6
	Fn10157(m, b+4416, b+1136, 622144, 5163936)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = G
	Fn10157(m, b+4416, b+1120, 139696, 5164008)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aI
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = d7
	i = base.I32_wrap_i64(aI)
	if i|128 != 195 {
		goto b
	}
	fJ = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	f = g + base.I32_trunc_sat_f64_u(fJ)
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	switch ck + -2 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	case 6:
		goto H
	default:
	case 9:
		goto I
	case 10:
		goto J
	}
b:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bA
	Fn10157(m, b+4416, b+96, 139696, 5164656)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bC
	fv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fv
	if bC&4294967167 != 67 {
		goto K
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = fx
r:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bE
	bF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = 4693594068419084288
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = 4681425292198150144
	ak = b + 4416
	Fn10143(m, ak, 3, b+1520)
	a = m.M
	bG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bH
	bI = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
	bJ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bJ
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = o
	bK = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	Fn9118(m, ak, b+64, b+48, b+32, b+16)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b))) = fB
	Fn10015(m, b)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
L:
	Fn10017(m, 42, 96824)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn10017(m, 42, 96968)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ar
	goto h
f:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	if dA != 0 {
		goto M
	}
	fE = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	if base.I32_trunc_sat_f64_u(fE) == 0 {
		goto N
	}
M:
	Fn10117(m)
	a = m.M
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dC
	Fn9116(m, b+4416, b+1360)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
N:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	m.G0 = b + 4432
	return
t:
	du = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dv
	Fn9207(m, b+4416, b+1392)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = dx
	fD = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	z = g + base.I32_trunc_sat_f64_u(fD)
	b0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(b0) < 3 {
		goto k
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(b1) <= 2 {
		goto k
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	k = *(*int64)(unsafe.Add(a, uint32(g+b2)+16))
	if k == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(k) {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = k
l:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	if 1 < uint64(ap+-1) {
		goto P
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	bM = float64(0)
	if base.F64_gt(bL, bM)|base.F64_lt(bL, bM) != 1 {
		e = c
		goto i
	}
	goto f
u:
	if j&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto h
k:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ao
	goto l
O:
	if k&4398046511104 != 0 {
		N = b + 2016
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto l
P:
	if ap == 0 {
		e = c
		goto i
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dz
	b3 = Fn10003(m, b+1376)
	a = m.M
	if b3 == 0 {
		e = c
		goto i
	}
	goto f
m:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	fI = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	Q = 0
	p = fI
	n = dX
	aG = F
	goto x
e:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aE
	dT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = dT
	if base.I32_wrap_i64(aE) != 0 {
		goto Q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(P)
	aF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aF
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dU
	Fn9424(m, b+2192, b+1296, 1)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
Q:
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = dW
	F = u
	goto m
n:
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aD
	goto e
p:
	if q&-129 != 67 {
		goto R
	}
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = az
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dO
	aA = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = az
	Fn9060(m, b+2208, b+1216, b+1200)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	F = E
	goto m
j:
	if q != 72 {
		E = u
		goto p
	}
	P = base.I32_trunc_sat_f64_u(fF)
	A = g + P
	b9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(b9) < 2 {
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(ca) <= 1 {
		goto n
	}
	cb = *(*int32)(unsafe.Add(a, uint32(A)+4))
	l = *(*int64)(unsafe.Add(a, uint32(g+cb)+8))
	if l == 0 {
		goto n
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = l
		goto e
	}
	if l&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto e
R:
	aB = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aB
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aC
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aC
	Fn9878(m, b+4416, b+1248, b+1232)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = dS
	F = E
	goto m
S:
	by = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = by
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fu
	bz = 4683538553546735616
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = by
	de = Fn10130(m, b+320, b+304)
	a = m.M
	if de != 0 {
		c = e
		goto c
	}
	goto b
T:
	bs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bs
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e6
	bt = 4688349878990929920
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bs
	c3 = Fn10130(m, b+784, b+768)
	a = m.M
	if c3 == 0 {
		goto b
	}
	fL = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	c4 = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(fL))))
	if c4 == 0 {
		c = e
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = p
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e8
	Fn10157(m, b+4416, b+752, 142488, 5164224)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bu
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fa
	Fn10157(m, b+4416, b+736, 598376, 5164296)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bw
	fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fd
	fM = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	Fn10157(m, b+4416, b+720, 111736, 5164368)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ff
	fN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	Fn10157(m, b+4416, b+704, 128032, 5164440)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fi
	fO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	Fn10157(m, b+4416, b+688, 268120, 5164512)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	fP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	fk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	ai = 6
	Fn9120(m, b+2096, ai)
	a = m.M
	fQ = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	h = g + base.I32_trunc_sat_f64_u(fQ)
	da = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(da)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4693593930980130816
	fR = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = fR
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(fj)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(fl)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(bw)
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(fg)
	*(*uint8)(unsafe.Add(a, uint32(h)+21)) = uint8(fk)
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = fM
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = fN
	*(*float64)(unsafe.Add(a, uint32(h)+56)) = fO
	*(*float64)(unsafe.Add(a, uint32(h)+64)) = fP
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22])))
	if aj != 0 {
		goto U
	}
	db = Fn10115(m, 679136)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(db)
	bx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bx
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fo
	Fn9394(m, b+4416, b+672, 2436288, b+656)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
V:
	if r == 0 {
		goto L
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fs
	Fn9166(m, b+4416, b+640, 622144, b+624, 5164584, 1)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	c = e
	goto c
d:
	fK = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	cX = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(fK))+12))
	if cX == 0 {
		goto W
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bo
	bp = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bp
	bq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bq
	Fn9303(m, b+2128, b+256, b+240, -378767545)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eN
	Fn10157(m, b+2112, b+224, 598376, 5164080)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eT
	Fn9870(m, b+4416, b+208, b+192, b+176)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = eV
	c = e
	goto c
X:
	bl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bl
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eL
	bm = 4683243884430491648
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bl
	cW = Fn10130(m, b+608, b+592)
	a = m.M
	if cW == 0 {
		goto b
	}
	goto d
J:
	if i != 195 {
		goto Y
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	ag = cT
Z:
	if ag != 112 {
		goto b
	}
	bj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bj
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eJ
	bk = 4693593930980130816
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bj
	cV = Fn10130(m, b+1104, b+1088)
	a = m.M
	if cV != 0 {
		c = e
		goto c
	}
	goto b
I:
	if i != 195 {
		goto aa
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	ae = cO
ab:
	af = ae & 65535
	if af == 117 {
		goto ac
	}
	if af != 109 {
		goto b
	}
	bd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bd
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eD
	be = 4693591525798445056
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bd
	cQ = Fn10130(m, b+1008, b+992)
	a = m.M
	if cQ != 0 {
		c = e
		goto c
	}
	goto b
G:
	if i != 195 {
		goto ad
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	ac = cK
ae:
	ad = ac & 65535
	if ad == 116 {
		goto af
	}
	if ad != 108 {
		goto b
	}
	a9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = a9
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ez
	ba = 4693418558875500544
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a9
	cM = Fn10130(m, b+944, b+928)
	a = m.M
	if cM != 0 {
		c = e
		goto c
	}
	goto b
B:
	if i != 195 {
		goto ag
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	ab = cH
ah:
	if ab != 105 {
		goto b
	}
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = a7
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ex
	a8 = 4683238936628166656
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a7
	cJ = Fn10130(m, b+912, b+896)
	a = m.M
	if cJ != 0 {
		c = e
		goto c
	}
	goto b
D:
	if i != 195 {
		goto ai
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	aa = cE
aj:
	if aa != 103 {
		goto b
	}
	a5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = a5
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ev
	a6 = 4686656218767294464
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a5
	cG = Fn10130(m, b+880, b+864)
	a = m.M
	if cG != 0 {
		c = e
		goto c
	}
	goto b
E:
	if i != 195 {
		goto ak
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	Y = cA
al:
	Z = Y & 65535
	switch Z + -115 {
	case 0:
		goto T
	case 1:
		goto am
	case 2, 3:
		goto b
	case 4:
		goto X
	default:
	}
	if Z != 108 {
		goto b
	}
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = a1
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = er
	a2 = 4683786218540892160
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a1
	cC = Fn10130(m, b+816, b+800)
	a = m.M
	if cC != 0 {
		c = e
		goto c
	}
	goto b
F:
	if i != 195 {
		goto an
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	W = ct
ao:
	X = W & 65535
	switch X + -98 {
	case 0:
		goto ap
	case 1, 2, 3:
		goto b
	case 4:
		goto aq
	default:
	}
	switch X + -114 {
	case 0:
		goto ar
	case 1:
		goto as
	default:
		goto b
	}
C:
	if i != 195 {
		goto at
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	U = cp
au:
	V = U & 65535
	if V == 116 {
		goto av
	}
	if V != 102 {
		goto b
	}
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aN
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ed
	aO = 4683238386872352768
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aN
	cr = Fn10130(m, b+384, b+368)
	a = m.M
	if cr != 0 {
		goto d
	}
	goto b
H:
	if i != 195 {
		goto aw
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	S = cl
ax:
	T = S & 65535
	switch T + -111 {
	case 0:
		goto S
	case 1, 2, 3:
		goto b
	case 4:
		goto ay
	default:
	}
	if T != 100 {
		goto b
	}
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aJ
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d9
	aK = 4693550294112403456
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aJ
	cn = Fn10130(m, b+288, b+272)
	a = m.M
	if cn != 0 {
		goto d
	}
	goto b
aw:
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	S = cm
	goto ax
ay:
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aL
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eb
	aM = 4693408869429280768
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aL
	co = Fn10130(m, b+352, b+336)
	a = m.M
	if co != 0 {
		c = e
		goto c
	}
	goto b
at:
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	U = cq
	goto au
av:
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aP
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ef
	aQ = 4683241685407236096
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aP
	cs = Fn10130(m, b+416, b+400)
	a = m.M
	if cs != 0 {
		c = e
		goto c
	}
	goto b
an:
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	W = cu
	goto ao
as:
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aZ
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ep
	a0 = 4683239486383980544
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aZ
	cz = Fn10130(m, b+576, b+560)
	a = m.M
	if cz != 0 {
		c = e
		goto c
	}
	goto b
ar:
	aX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aX
	em = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = en
	aY = 4663002425118949376
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aX
	cy = Fn10130(m, b+544, b+528)
	a = m.M
	if cy != 0 {
		c = e
		goto c
	}
	goto b
ap:
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aV
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = el
	aW = 4693387085355155456
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aV
	cx = Fn10130(m, b+512, b+496)
	a = m.M
	if cx != 0 {
		c = e
		goto c
	}
	goto b
aq:
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aR
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eh
	aS = 4687010536389345280
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aR
	cv = Fn10130(m, b+480, b+464)
	a = m.M
	if cv != 0 {
		goto d
	}
	aT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aT
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ej
	aU = 4687011086145159168
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aT
	cw = Fn10130(m, b+448, b+432)
	a = m.M
	if cw != 0 {
		goto d
	}
	goto b
ak:
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	Y = cB
	goto al
am:
	a3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = a3
	es = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = et
	a4 = 4683240585895608320
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a3
	cD = Fn10130(m, b+848, b+832)
	a = m.M
	if cD != 0 {
		c = e
		goto c
	}
	goto b
ai:
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	aa = cF
	goto aj
ag:
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	ab = cI
	goto ah
ad:
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	ac = cL
	goto ae
af:
	bb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bb
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eB
	bc = 4693414504426373120
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bb
	cN = Fn10130(m, b+976, b+960)
	a = m.M
	if cN != 0 {
		c = e
		goto c
	}
	goto b
aa:
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	ae = cP
	goto ab
ac:
	bf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bf
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eF
	bg = 4693593793541177344
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bf
	cR = Fn10130(m, b+1072, b+1056)
	a = m.M
	if cR != 0 {
		c = e
		goto c
	}
	bh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bh
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eH
	bi = 4693533182962696192
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bh
	cS = Fn10130(m, b+1040, b+1024)
	a = m.M
	if cS != 0 {
		c = e
		goto c
	}
	goto b
Y:
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	ag = cU
	goto Z
W:
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eX
	Fn10157(m, b+2176, b+160, 598376, 5164152)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	s = Fn10049(m, I, 72)
	a = m.M
	t = g + s
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = s + 16
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = ah
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eZ
	Fn10109(m, s, ah, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(s)
	br = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = br
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e2
	Fn9301(m, b+4416, b+128, b+112)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = e4
	c = e
	goto c
U:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(aj)
	goto V
K:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fz
	Fn9072(m, b+4416, b+80)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn5674(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bs, b, bt, bu, B, R, d, S, C, t, T, U, q, u, bv, f int32
	var V, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, W, D, bI int32
	var e, X, bJ, bK, Y, bL, E, bM, bN, bO, Z, bP, bQ, bR, bS, bT int32
	var p, r, bU, aa, bV, bW, ab, F, bX, bY, bZ, ac, b0, b1, b2, ad int32
	var ae, b3, G, af, b4, b5, b6, b7, b8, ag, H, g, ah, b9, ca, ai int32
	var cb, I, cc, cd, ce, aj, cf, cg, ch, s, ci, cj, ck, cl, cm, cn int32
	var ak, co, al, i, cp, cq, am, cr, cs, ct, cu, cv, an, h, ao, ap int32
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, v int32
	var w, aq, cL, cM int32
	var c, ar, cN, cO, cP, cQ, cR, as, cS, cT, cU, cV, cW, cX, cY, cZ int64
	var at, au, c0, c1, c2, c3, c4, c5, av, aw, c6, ax, c7, c8, ay, az int64
	var j, c9, da, db, dc, k, aA, aB, dd, de, df, dg, dh, di, dj, aC int64
	var aD, dk, dl, aE, aF, dm, aG, dn, do, J, aH, aI, dp, dq, aJ, aK int64
	var K, aL, dr, ds, dt, du, dv, x, l, L, aM, dw, dx, aN, aO, aP int64
	var dy, dz, dA, dB, aQ, aR, dC, aS, dD, dE, dF, N, dG, y, aT, dH int64
	var dI, dJ, dK, aU, dL, dM, dN, dO, dP, O, aV, aW, aX, dQ, dR, dS int64
	var dT, n, dU, dV, dW, dX, o, aY, aZ, dY, dZ, d0, d1, d2, a0, a1 int64
	var d3, a2, d4, z, a3, d5, d6, P, Q, a4, a5, d7, d8, a6, a7, a8 int64
	var d9, a9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en int64
	var ba, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC int64
	var eD, eE, bb, bc, bd, be, bf, bg, bh, bi, eF, eG, bj, bk, eH, eI int64
	var eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, bl, eX int64
	var eY, eZ, e0, e1 int64
	var e2, e3, bm, bn, e4, e5, bo, bp, e6, e7, e8, e9, fa, A, fb, fc float64
	var bq, br, fd, fe, ff, fg, fh, fi float64
	bs = m.G0
	b = bs - 3856
	m.G0 = b
	if 33030144 <= uint32(b+1808) {
		goto t
	}
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bt-(b+1808)) < 131073 {
		goto t
	}
	Fn8678(m, b+1808)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
t:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = c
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
	B = Fn10114(m, l1, 1)
	a = m.M
	R = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	S = Fn10106(m, R, 2)
	a = m.M
	C = d + S
	*(*int32)(unsafe.Add(a, uint32(C))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 37
	t = d + B
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(T)
	U = d + T
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(U)+1120)))
	e2 = *(*float64)(unsafe.Add(a, uint32(U)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(S)
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ar
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cN
	q = b + 1392
	u = b + 1176
	bv = m.G0
	f = bv - 48
	m.G0 = f
	V = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if V == 6 {
		goto A
	}
	if V != 33 {
		goto B
	}
	cO = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cP
	Fn8721(m, f+32, f+16)
	a = m.M
	cQ = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = cR
	Fn8779(m, q, f)
	a = m.M
u:
	m.G0 = f + 48
	as = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if 1 < uint64(as+-1) {
		goto C
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	bn = float64(0)
	if base.F64_gt(bm, bn)|base.F64_lt(bm, bn) == 1 {
		goto v
	}
w:
	Fn10017(m, 42, 243456)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
A:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	e3 = *(*float64)(unsafe.Add(a, uint32(u)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+base.I32_trunc_sat_f64_u(e3))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[23]))))
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(int32(uint32(by)>>4) & 1)
	goto u
B:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	goto u
v:
	Fn9120(m, b+1728, 4)
	a = m.M
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cV
	Fn10157(m, b+1712, b+1144, 376, 5071560)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cZ
	Fn9306(m, b+1376, b+1128, b+1112)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = -2251799813685248
	at = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = au
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = au
	Fn9895(m, b+1776, b+1096, b+1080, b+1064, 0, b+1368)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c3
	Fn10157(m, b+1760, b+1048, 127048, 5071632)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c5
	Fn10157(m, b+1744, b+1032, 622128, 5071704)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aw
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = c6
	ax = aw & 4294967295
	if ax == 72 {
		goto D
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c8
	Fn9115(m, b+1376, b+1016)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ay
	Fn10116(m, b+1000)
	a = m.M
D:
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[3]))
	e4 = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	W = base.I32_trunc_sat_f64_u(e4)
	D = d + W
	bI = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	e = bG
c:
	if ax != 72 {
		goto E
	}
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if X <= e {
		goto d
	}
	if uint32(X) <= uint32(e) {
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(bJ) <= uint32(e) {
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(D)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+bK+e<<3)))
	if j == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(j) {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = j
f:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aF
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dm
	if base.I32_wrap_i64(aF) != 0 {
		goto G
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1352)) = base.F64_convert_i32_u(W)
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aG
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dn
	Fn9424(m, b+1680, b+888, e)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
G:
	p = e + 1
g:
	do = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = do
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = J
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aH
	r = base.I32_wrap_i64(aH)
	if uint32(r+-80) < 12 {
		L = J
		goto x
	}
	e7 = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	aI = 0
	if r == 72 {
		x = aI
		goto h
	}
	if r == 195 {
		x = aI
		goto h
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dq
	Fn9115(m, b+1376, b+872)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aJ
	Fn10116(m, b+856)
	a = m.M
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	aa = base.I32_trunc_sat_f64_u(e8)
	K = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	aL = K & 4294967295
	if aL != 0 {
		goto H
	}
	if aa == 0 {
		x = K
		goto h
	}
H:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ds
	Fn8912(m, b+1376, b+824)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = du
	Fn9207(m, b+1376, b+808)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	e9 = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	ad = base.B2i32(aL == 0) | base.B2i32(aa != 0)
	y = dv
	A = e9
	aT = K
I:
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(t)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = A
	ae = base.I32_wrap_i64(y)
	if uint32(ae) < 3 {
		goto J
	}
	Fn10056(m, B)
	a = m.M
J:
	if (base.B2i32(aT != 0)|ad)&1 == 0 {
		goto K
	}
	Fn10117(m)
	a = m.M
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dI
	Fn9116(m, b+1376, b+728)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
K:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dK
	G = Fn10114(m, B, 1)
	a = m.M
	af = d + G
	*(*uint8)(unsafe.Add(a, uint32(af)+16)) = uint8(ae)
	*(*float64)(unsafe.Add(a, uint32(af)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(G)
	b4 = Fn10113(m, bH+8428, G)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(b4)
	aU = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aU
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dN
	Fn5662(m, b+1376, b+712, b+696)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if b6 == 0 {
		goto i
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dP
	Fn10157(m, b+1376, b+680, 622176, 5071848)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = O
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aV
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aV
	aX = O & 4294967295
	if aX == 72 {
		goto L
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dR
	Fn9115(m, b+1616, b+664)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dT
	Fn10116(m, b+648)
	a = m.M
L:
	fb = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	ag = base.I32_trunc_sat_f64_u(fb)
	H = d + ag
	g = 0
y:
	if aX != 72 {
		goto M
	}
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	if ah <= g {
		goto j
	}
	if uint32(ah) <= uint32(g) {
		goto k
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(b9) <= uint32(g) {
		goto k
	}
	ca = *(*int32)(unsafe.Add(a, uint32(H)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+ca+g<<3)))
	if n == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(n) {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = n
l:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = a1
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = d3
	if base.I32_wrap_i64(a1) != 0 {
		goto O
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1272)) = base.F64_convert_i32_u(ag)
	a2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a2
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d4
	Fn9424(m, b+1568, b+584, g)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
O:
	s = g + 1
m:
	z = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = z
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = z
	if z == 0 {
		goto z
	}
	if z != 7 {
		goto P
	}
	fe = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	if base.I32_trunc_sat_f64_u(fe) == 0 {
		goto z
	}
P:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d6
	Fn10157(m, b+1376, b+568, 3152, 5071920)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = P
	Fn10157(m, b+1376, b+552, 139696, 5071992)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a4
	ck = Fn10129(m, b+536, 606096, 13)
	a = m.M
	if ck != 0 {
		goto Q
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d8
	cl = Fn10129(m, b+520, 606224, 11)
	a = m.M
	if cl == 0 {
		g = s
		goto y
	}
Q:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a6
	Fn10157(m, b+1520, b+504, 593312, 5072064)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(t)))
	ak = d + cn
	ff = *(*float64)(unsafe.Add(a, uint32(ak)+1096))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = ff
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(ak)+1104)))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d9
	Fn10157(m, b+1488, b+488, 465008, 5072136)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	al = 3
	Fn9120(m, b+1472, al)
	a = m.M
	fg = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	i = d + base.I32_trunc_sat_f64_u(fg)
	cp = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(cp)
	cq = 50115
	*(*uint16)(unsafe.Add(a, uint32(i)+17)) = uint16(cq)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4694018479907405824
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4694018686065836032
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = 4694019098382696448
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(al)
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	if am != 0 {
		goto R
	}
	cr = Fn10115(m, 672264)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1240)) = base.F64_convert_i32_u(cr)
	a9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ec
	Fn9394(m, b+1376, b+472, 2427792, b+456)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
S:
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ei
	Fn9870(m, b+1456, b+440, b+424, b+408)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ek
	Fn10157(m, b+1440, b+392, 593496, 5072208)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = em
	Fn10157(m, b+1376, b+376, 128032, 5072280)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	fh = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	en = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	an = 3
	Fn9120(m, b+1424, an)
	a = m.M
	fi = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	h = d + base.I32_trunc_sat_f64_u(fi)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(en)
	ao = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(ao)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = fh
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = 4694018686065836032
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(an)
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	if ap != 0 {
		goto T
	}
	cw = Fn10115(m, 672304)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1224)) = base.F64_convert_i32_u(cw)
	ba = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ba
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eq
	Fn9394(m, b+1376, b+360, 2427864, b+344)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
U:
	er = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ew
	Fn9870(m, b+1408, b+328, b+312, b+296)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eC
	Fn9870(m, b+1376, b+280, b+264, b+248)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	g = s
	goto y
C:
	if as == 0 {
		goto w
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cT
	bz = Fn10003(m, b+1160)
	a = m.M
	if bz == 0 {
		goto w
	}
	goto v
e:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aE
	goto f
d:
	df = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	if df != 0 {
		goto V
	}
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	if base.I32_trunc_sat_f64_u(e6) == 0 {
		goto W
	}
V:
	Fn10117(m)
	a = m.M
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dh
	Fn9116(m, b+1376, b+952)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
W:
	di = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dj
	Fn10157(m, b+1376, b+936, 631168, 5072784)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aC
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dl
	Fn9881(m, l0, b+920, b+904)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	m.G0 = b + 3856
	return
E:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = da
	Fn9207(m, b+1376, b+984)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dc
	e5 = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	E = d + base.I32_trunc_sat_f64_u(e5)
	bM = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(bM) < 3 {
		goto n
	}
	bN = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(bN) <= 2 {
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(E)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+bO)+16))
	if k == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(k) {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = k
o:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	if 1 < uint64(aB+-1) {
		goto Y
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+1336))
	bp = float64(0)
	if base.F64_gt(bo, bp)|base.F64_lt(bo, bp) != 1 {
		p = e
		goto g
	}
	goto d
F:
	if j&4398046511104 != 0 {
		Y = b + 1376
		*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto f
n:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aA
	goto o
X:
	if k&4398046511104 != 0 {
		Z = b + 1336
		*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1336)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto o
Y:
	if aB == 0 {
		p = e
		goto g
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = de
	bP = Fn10003(m, b+968)
	a = m.M
	if bP == 0 {
		p = e
		goto g
	}
	goto d
p:
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	fa = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	ad = 0
	y = dG
	A = fa
	aT = N
	goto I
b:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aR
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dC
	if base.I32_wrap_i64(aR) != 0 {
		goto Z
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1320)) = base.F64_convert_i32_u(ab)
	aS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aS
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dD
	Fn9424(m, b+1632, b+840, 1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
Z:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dF
	N = x
	goto p
q:
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aQ
	goto b
x:
	if r&-129 != 67 {
		goto aa
	}
	aM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aM
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dx
	aN = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aM
	Fn9060(m, b+1648, b+760, b+744)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	N = L
	goto p
h:
	if r != 72 {
		L = x
		goto x
	}
	ab = base.I32_trunc_sat_f64_u(e7)
	F = d + ab
	bX = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(bX) < 2 {
		goto q
	}
	bY = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(bY) <= 1 {
		goto q
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+bZ)+8))
	if l == 0 {
		goto q
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1376)) = l
		goto b
	}
	if l&4398046511104 != 0 {
		ac = b + 1376
		*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ac))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto b
aa:
	aO = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aO
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aP
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aP
	Fn9878(m, b+1376, b+792, b+776)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dB
	N = L
	goto p
i:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eE
	Fn10157(m, b+1376, b+232, 622144, 5072352)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bb
	Fn10157(m, b+1376, b+216, 139696, 5072424)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bd
	cD = Fn10129(m, b+200, 123768, 3)
	a = m.M
	if cD == 0 {
		e = p
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if cE == 0 {
		goto ab
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bg
	bh = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bh
	bi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bi
	Fn9303(m, b+1584, b+184, b+168, -378767545)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eG
	Fn10157(m, b+1376, b+152, 622144, 5072496)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bj
	Fn10157(m, b+1536, b+136, 142504, 5072568)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eM
	Fn9870(m, b+1376, b+120, b+104, b+88)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eO
	e = p
	goto c
ac:
	Fn10017(m, 42, 96968)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = a0
	goto l
j:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if d0 != 0 {
		goto ad
	}
	fd = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	if base.I32_trunc_sat_f64_u(fd) == 0 {
		goto i
	}
ad:
	Fn10117(m)
	a = m.M
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d2
	Fn9116(m, b+1376, b+600)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto i
M:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dV
	Fn9207(m, b+1376, b+632)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dX
	fc = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	I = d + base.I32_trunc_sat_f64_u(fc)
	cc = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(cc) < 3 {
		goto r
	}
	cd = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(cd) <= 2 {
		goto r
	}
	ce = *(*int32)(unsafe.Add(a, uint32(I)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+ce)+16))
	if o == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(o) {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = o
s:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	if 1 < uint64(aZ+-1) {
		goto af
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)+1256))
	br = float64(0)
	if base.F64_gt(bq, br)|base.F64_lt(bq, br) != 1 {
		s = g
		goto m
	}
	goto j
N:
	if n&4398046511104 != 0 {
		ai = b + 1376
		*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ai))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto l
r:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aY
	goto s
ae:
	if o&4398046511104 != 0 {
		aj = b + 1256
		*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1256)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto s
af:
	if aZ == 0 {
		s = g
		goto m
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dZ
	cf = Fn10003(m, b+616)
	a = m.M
	if cf == 0 {
		s = g
		goto m
	}
	goto j
z:
	goto ac
R:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(am)
	goto S
T:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(ap)
	goto U
ab:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eQ
	Fn10157(m, b+1600, b+72, 622144, 5072640)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eS
	Fn10157(m, b+1376, b+56, 142504, 5072712)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eU
	v = Fn10049(m, bI, 72)
	a = m.M
	w = d + v
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = v + 16
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = aq
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eW
	Fn10109(m, v, aq, b+40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1192)) = base.F64_convert_i32_u(v)
	bl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bl
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eZ
	Fn9301(m, b+1376, b+24, b+8)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = e1
	e = p
	goto c
}
func Fn6725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var be, a, bf, bg, i, F, e, j, bh, bi, bj, bk, G, bl, bm, bn int32
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, bG, bH, bI, bJ, bK, H, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var bT, bU, bV, I, J, bW, K, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, b8, b9, L, ca, N, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, O, d, P, cq, cr int32
	var c, Q, R, S, T, k, U, V, cs, ct, f, cu, cv, cw, cx, W int64
	var cy, X, Y, cz, cA, Z, cB, cC, cD, cE, cF, aa, n, cG, cH, cI int64
	var cJ, cK, cL, cM, cN, cO, ab, cP, cQ, ac, ad, ae, af, ag, cR, cS int64
	var cT, cU, cV, cW, cX, ah, ai, cY, aj, cZ, c0, c1, c2, c3, ak, o int64
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, w, df, dg, dh, al int64
	var am, g, di, dj, dk, dl, dm, dn, an, ao, h, do, dp, ap, dq, aq int64
	var ar, x, y, dr, ds, dt, du, dv, dw, p, dx, dy, dz, dA, dB, dC int64
	var dD, dE, dF, dG, as, dH, dI, at, au, z, A, dJ, dK, dL, dM, dN int64
	var dO, av, aw, ax, dP, dQ, dR, dS, dT, dU, dV, q, dW, dX, dY, dZ int64
	var d0, d1, d2, d3, d4, d5, d6, l, ay, az, aA, aB, d7, d8, d9, ea int64
	var eb, ec, ed, r, ee, ef, eg, eh, ei, ej, ek, el, em, en, aC, eo int64
	var ep, aD, aE, aF, eq, er, es, et, eu, ev, ew, aG, aH, aI, aJ, ex int64
	var ey, ez, eA, s, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, aK int64
	var aL, aM, aN, t, eM, aO, aP, B, C, eN, eO, eP, eQ, u, eR, eS int64
	var eT, eU, eV, eW, aQ, eX, eY, aR, aS, D, E, eZ, e0, e1, e2, aT int64
	var aU, e3, e4, e5, e6, e7, e8, e9, v, fa, fb, fc, fd, aV, aW, aX int64
	var fe, ff, aY, aZ, fg, fh, fi, fj, fk, fl, a0, a1, a2, fm, fn, fo int64
	var a3, fp, fq, fr int64
	var fs, ft, fu, fv, a4, a5, fw, fx, fy, a6, a7, fz, fA, fB, fC, a8 float64
	var a9, fD, fE, fF, ba, bb, fG, bc, bd, fH, fI, fJ, fK, fL float64
	be = m.G0
	a = be - 4368
	m.G0 = a
	if 33030144 <= uint32(a+2320) {
		goto g
	}
	bf = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(bf-(a+2320)) < 131073 {
		goto g
	}
	Fn8678(m, a+2320)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
g:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = c
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	F = 3
	e = Fn10114(m, l1, F)
	b = m.M
	j = i + e
	fs = *(*float64)(unsafe.Add(b, uint32(l3)))
	*(*float64)(unsafe.Add(b, uint32(j)+24)) = fs
	Q = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*uint8)(unsafe.Add(b, uint32(j)+32)) = uint8(Q)
	if uint32(base.I32_wrap_i64(Q)) < uint32(F) {
		goto v
	}
	Fn10056(m, e)
	b = m.M
v:
	ft = *(*float64)(unsafe.Add(b, uint32(l4)))
	*(*float64)(unsafe.Add(b, uint32(j)+40)) = ft
	R = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*uint8)(unsafe.Add(b, uint32(j)+48)) = uint8(R)
	if uint32(base.I32_wrap_i64(R)) < 3 {
		goto w
	}
	Fn10056(m, e)
	b = m.M
w:
	S = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = S
	T = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = T
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = k
	U = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = k
	Fn9121(m, a+2064, a+1696, a+1680, a+1664)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	fu = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	V = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*uint8)(unsafe.Add(b, uint32(j)+16)) = uint8(V)
	*(*float64)(unsafe.Add(b, uint32(j)+8)) = fu
	if uint32(base.I32_wrap_i64(V)) < 3 {
		goto x
	}
	Fn10056(m, e)
	b = m.M
x:
	cs = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = ct
	Fn10157(m, a+2288, a+1648, 599480, 5863704)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = f
	cu = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = cv
	Fn2996(m, a+2304, e, a+1632, a+1616, a+1600)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = cx
	Fn10157(m, a+2064, a+1584, 135176, 5863776)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = W
	cy = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = cy
	G = base.I32_wrap_i64(W)
	if G == 81 {
		goto y
	}
	if G != 72 {
		goto z
	}
	fv = *(*float64)(unsafe.Add(b, uint32(a)+2288))
	bl = *(*int32)(unsafe.Add(b, uint32(i+base.I32_trunc_sat_f64_u(fv))+12))
	if bl == 0 {
		goto A
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = X
	Fn10157(m, a+2208, a+1424, 97256, 5863848)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = cA
	bn = *(*int32)(unsafe.Add(b, _consts[3]))
	bo = Fn10113(m, bn+7441, e)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2176)) = base.F64_convert_i32_u(bo)
	Z = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = Z
	cB = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = cF
	Fn9870(m, a+2240, a+1408, a+1392, a+1376)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
B:
	cL = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = cM
h:
	db = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = de
	Fn10157(m, a+2064, a+1248, 158320, 5863992)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = w
	df = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = df
	if w == 0 {
		goto i
	}
	if w != 7 {
		goto C
	}
	fx = *(*float64)(unsafe.Add(b, uint32(a)+2288))
	if base.I32_trunc_sat_f64_u(fx) == 0 {
		goto i
	}
C:
	dg = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = dh
	Fn10157(m, a+2064, a+1232, 158320, 5864064)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = am
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = am
	Fn2996(m, a+2064, e, a+1216, a+1200, a+1184)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = dj
D:
	dk = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = dn
	Fn10157(m, a+2064, a+1168, 621896, 5864136)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = ao
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = an
	Fn2996(m, a+2144, e, a+1152, a+1136, a+1120)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = dp
	Fn10157(m, a+2064, a+1104, 624552, 5864208)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = ap
	dq = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = dq
	H = base.I32_wrap_i64(ap)
	if H == 81 {
		goto E
	}
	if H != 72 {
		goto F
	}
	fy = *(*float64)(unsafe.Add(b, uint32(a)+2288))
	bL = *(*int32)(unsafe.Add(b, uint32(i+base.I32_trunc_sat_f64_u(fy))+12))
	if bL == 0 {
		goto G
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = aq
	Fn10157(m, a+2064, a+944, 97256, 5864280)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = x
	dr = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = du
	Fn9870(m, a+2064, a+928, a+912, a+896)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = dw
H:
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = dE
j:
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	fA = *(*float64)(unsafe.Add(b, uint32(a)+2256))
	d5 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = d6
	Fn10157(m, a+2064, a+768, 594648, 5864424)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = l
	ay = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = ay
	if l == 0 {
		goto k
	}
	fB = *(*float64)(unsafe.Add(b, uint32(a)+2256))
	I = base.I32_trunc_sat_f64_u(fB)
	if l != 7 {
		goto I
	}
	if I == 0 {
		goto k
	}
I:
	J = *(*int32)(unsafe.Add(b, _consts[3]))
	bW = Fn10113(m, J+7443, e)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+2240)) = base.F64_convert_i32_u(bW)
	K = base.I32_wrap_i64(l)
	if K == 81 {
		goto J
	}
	if K != 72 {
		goto K
	}
	bX = *(*int32)(unsafe.Add(b, uint32(i+I)+12))
	if bX == 0 {
		goto L
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = az
	Fn10157(m, a+2064, a+608, 97256, 5866224)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	fC = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	*(*float64)(unsafe.Add(b, uint32(a)+2128)) = fC
	aB = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aB
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = eb
	Fn9870(m, a+2064, a+592, a+576, a+560)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = ed
M:
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = el
l:
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	fE = *(*float64)(unsafe.Add(b, uint32(a)+2224))
	Fn10157(m, a+2064, a+432, 183536, 5866368)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aK
	Fn10157(m, a+2064, a+416, 111736, 5866440)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = aM
	t = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = t
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = eM
	if t == 0 {
		goto m
	}
	fF = *(*float64)(unsafe.Add(b, uint32(a)+2224))
	L = base.I32_trunc_sat_f64_u(fF)
	if t != 7 {
		goto N
	}
	if L == 0 {
		goto m
	}
N:
	ca = Fn10113(m, J+7445, 0)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+2208)) = base.F64_convert_i32_u(ca)
	N = base.I32_wrap_i64(t)
	if N == 81 {
		goto O
	}
	if N != 72 {
		goto P
	}
	cb = *(*int32)(unsafe.Add(b, uint32(i+L)+12))
	if cb == 0 {
		goto Q
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aO
	Fn10157(m, a+2064, a+256, 97256, 5866656)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = B
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = eQ
	Fn9870(m, a+2064, a+240, a+224, a+208)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
b:
	bc = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	aV = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = aV
	*(*float64)(unsafe.Add(b, uint32(a)+2192)) = bc
	aW = aV
	bd = bc
R:
	aX = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	if aX == 0 {
		goto n
	}
	if aX != 7 {
		goto S
	}
	fH = *(*float64)(unsafe.Add(b, uint32(a)+2160))
	if base.I32_trunc_sat_f64_u(fH) == 0 {
		goto n
	}
S:
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ff
	Fn10157(m, a+2064, a+80, 183536, 5866800)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aY
	Fn10157(m, a+2096, a+64, 111736, 5866872)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = fh
T:
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = fl
	Fn10157(m, a+2064, a+48, 183536, 5866944)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = a0
	Fn10157(m, a+2064, a+32, 111736, 5867016)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = a2
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = fm
	fI = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	O = 6
	Fn9120(m, l0, O)
	b = m.M
	fJ = *(*float64)(unsafe.Add(b, uint32(l0)))
	d = i + base.I32_trunc_sat_f64_u(fJ)
	fK = *(*float64)(unsafe.Add(b, uint32(a)+2240))
	*(*float64)(unsafe.Add(b, uint32(d)+24)) = fK
	fn = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*float64)(unsafe.Add(b, uint32(d)+32)) = bd
	*(*uint8)(unsafe.Add(b, uint32(d)+16)) = uint8(fn)
	*(*uint8)(unsafe.Add(b, uint32(d)+17)) = uint8(aW)
	fL = *(*float64)(unsafe.Add(b, uint32(a)+2112))
	*(*float64)(unsafe.Add(b, uint32(d)+40)) = fL
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*uint8)(unsafe.Add(b, uint32(d)+20)) = uint8(d4)
	*(*uint8)(unsafe.Add(b, uint32(d)+18)) = uint8(fo)
	*(*uint8)(unsafe.Add(b, uint32(d)+19)) = uint8(a2)
	*(*uint8)(unsafe.Add(b, uint32(d)+21)) = uint8(eL)
	*(*float64)(unsafe.Add(b, uint32(d)+48)) = fI
	*(*float64)(unsafe.Add(b, uint32(d)+56)) = fA
	*(*float64)(unsafe.Add(b, uint32(d)+64)) = fE
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(O)
	P = *(*int32)(unsafe.Add(b, uint32(i)+uint32(_consts[26])))
	if P != 0 {
		goto U
	}
	cq = Fn10115(m, 845232)
	b = m.M
	a3 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = a3
	*(*float64)(unsafe.Add(b, uint32(a)+1712)) = base.F64_convert_i32_u(cq)
	fp = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a))) = fr
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = a3
	Fn9394(m, a+2064, a+16, 2541840, a)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
V:
	m.G0 = a + 4368
	return
a:
	return
o:
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = da
	goto h
c:
	bC = *(*int32)(unsafe.Add(b, _consts[3]))
	bD = Fn10113(m, bC+7441, e)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2176)) = base.F64_convert_i32_u(bD)
	ak = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = ak
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = o
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = c6
	Fn9106(m, a+2064, a+1472, a+1456, a+1440)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = c8
	goto o
z:
	ah = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = ah
	Fn10157(m, a+2064, a+1312, 97256, 6313776)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = cY
	fw = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	*(*float64)(unsafe.Add(b, uint32(a)+2128)) = fw
	bz = *(*int32)(unsafe.Add(b, _consts[3]))
	bA = Fn10113(m, bz+7441, e)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2176)) = base.F64_convert_i32_u(bA)
	aj = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = aj
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = c3
	Fn9870(m, a+2256, a+1296, a+1280, a+1264)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto h
y:
	cN = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = cO
	Fn8778(m, a+1952, a+1568)
	b = m.M
	ab = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	if 1 < uint64(ab+-1) {
		goto W
	}
	a4 = *(*float64)(unsafe.Add(b, uint32(a)+1952))
	a5 = float64(0)
	if base.F64_gt(a4, a5)|base.F64_lt(a4, a5) == 1 {
		goto p
	}
	goto c
A:
	bq = *(*int32)(unsafe.Add(b, _consts[3]))
	br = Fn10113(m, bq+7441, e)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2176)) = base.F64_convert_i32_u(br)
	aa = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = aa
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = n
	cG = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = cI
	Fn8733(m, a+2064, a+1360, a+1344, a+1328)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = cK
	goto B
p:
	ac = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = ac
	Fn10157(m, a+2064, a+1536, 97256, 5863920)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = ae
	bv = *(*int32)(unsafe.Add(b, _consts[3]))
	bw = Fn10113(m, bv+7441, e)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2176)) = base.F64_convert_i32_u(bw)
	ag = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = ag
	cR = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = cV
	Fn9870(m, a+2064, a+1520, a+1504, a+1488)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = cX
	goto o
W:
	if ab == 0 {
		goto c
	}
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = cQ
	bt = Fn10003(m, a+1552)
	b = m.M
	if bt == 0 {
		goto c
	}
	goto p
i:
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = 0
	goto D
q:
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = d3
	goto j
d:
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = q
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = dZ
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = q
	Fn9106(m, a+2064, a+992, a+976, a+960)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = d1
	goto q
F:
	av = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = av
	Fn10157(m, a+2064, a+832, 97256, 6313848)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	fz = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	*(*float64)(unsafe.Add(b, uint32(a)+2128)) = fz
	ax = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = ax
	dP = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = dT
	Fn9870(m, a+2064, a+816, a+800, a+784)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = dV
	goto j
E:
	dF = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = dG
	Fn8778(m, a+1840, a+1088)
	b = m.M
	as = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	if 1 < uint64(as+-1) {
		goto X
	}
	a6 = *(*float64)(unsafe.Add(b, uint32(a)+1840))
	a7 = float64(0)
	if base.F64_gt(a6, a7)|base.F64_lt(a6, a7) == 1 {
		goto r
	}
	goto d
G:
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = p
	dx = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = dA
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = p
	Fn8733(m, a+2064, a+880, a+864, a+848)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = dC
	goto H
r:
	at = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = at
	Fn10157(m, a+2064, a+1056, 97256, 5864352)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = z
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = dM
	Fn9870(m, a+2064, a+1040, a+1024, a+1008)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = dO
	goto q
X:
	if as == 0 {
		goto d
	}
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = dI
	bP = Fn10003(m, a+1072)
	b = m.M
	if bP == 0 {
		goto d
	}
	goto r
s:
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = eI
	goto l
e:
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = s
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = eE
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = s
	Fn9106(m, a+2064, a+656, a+640, a+624)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = eG
	goto s
k:
	Fn10017(m, 42, 97192)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aG = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aG
	Fn10157(m, a+2112, a+496, 97256, 6313992)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aI
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = eA
	Fn9870(m, a+2224, a+480, a+464, a+448)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto l
J:
	em = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = en
	Fn8778(m, a+1792, a+752)
	b = m.M
	aC = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	if 1 < uint64(aC+-1) {
		goto Y
	}
	a8 = *(*float64)(unsafe.Add(b, uint32(a)+1792))
	a9 = float64(0)
	if base.F64_gt(a8, a9)|base.F64_lt(a8, a9) == 1 {
		goto t
	}
	goto e
L:
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = r
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = eh
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = r
	Fn8733(m, a+2064, a+544, a+528, a+512)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = ej
	goto M
t:
	aD = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aD
	Fn10157(m, a+2064, a+720, 97256, 5866296)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	fD = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	*(*float64)(unsafe.Add(b, uint32(a)+2128)) = fD
	aF = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aF
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = eu
	Fn9870(m, a+2064, a+704, a+688, a+672)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = ew
	goto s
Y:
	if aC == 0 {
		goto e
	}
	eo = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = ep
	b1 = Fn10003(m, a+736)
	b = m.M
	if b1 == 0 {
		goto e
	}
	goto t
f:
	v = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = v
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = fd
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = v
	Fn9106(m, a+2064, a+304, a+288, a+272)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto b
m:
	Fn10017(m, 42, 97192)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	aT = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aT
	Fn10157(m, a+2080, a+144, 97256, 6314064)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e8
	Fn9870(m, a+2192, a+128, a+112, a+96)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	fG = *(*float64)(unsafe.Add(b, uint32(a)+2192))
	aW = e9
	bd = fG
	goto R
O:
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = eW
	Fn8778(m, a+1744, a+400)
	b = m.M
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	if 1 < uint64(aQ+-1) {
		goto Z
	}
	ba = *(*float64)(unsafe.Add(b, uint32(a)+1744))
	bb = float64(0)
	if base.F64_gt(ba, bb)|base.F64_lt(ba, bb) == 1 {
		goto u
	}
	goto f
Q:
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = u
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = eU
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = u
	Fn8733(m, a+2064, a+192, a+176, a+160)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto b
u:
	aR = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aR
	Fn10157(m, a+2064, a+368, 97256, 5866728)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = D
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = e2
	Fn9870(m, a+2064, a+352, a+336, a+320)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto b
Z:
	if aQ == 0 {
		goto f
	}
	eX = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = eY
	cf = Fn10003(m, a+384)
	b = m.M
	if cf == 0 {
		goto f
	}
	goto u
n:
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = 0
	goto T
U:
	*(*uint16)(unsafe.Add(b, uint32(d)+6)) = uint16(P)
	goto V
}
func Fn7787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32) {
	a := m.M
	var bf, b, bg, bh, bi, bj, bk, bl, d, bm, bn, e, bo, bp, bq, br int32
	var f, bs, bt, g, bu, bv, bw, h, bx, by, i, bz, bA, bB, bC, bD int32
	var bE, bF, bG, bH, j, bI, bJ, bK, bL, k, bM, bN, l, bO, bP, bQ int32
	var bR, bS, n, bT, bU, bV, o, bW, bX, p, bY, bZ, b0, q, b1, b2 int32
	var b3, r, b4, b5, b6, s, b7, b8, t, b9, ca, cb, cc, cd int32
	var c, ce, cf, u, cg, ch, ci, cj, v, ck, cl, w, x, cm, cn, co int64
	var cp, y, z, cq, cr, A, cs, ct, B, cu, cv, C, cw, cx, D, cy int64
	var cz, E, cA, cB, F, G, cC, cD, cE, cF, cG, cH, H, I, cI, cJ int64
	var J, cK, K, L, cL, cM, cN, cO, cP, cQ, N, cR, cS, O, cT, cU int64
	var cV, cW, cX, cY, P, cZ, c0, Q, c1, c2, R, S, c3, c4, c5, c6 int64
	var T, U, c7, c8, c9, da, db, dc, V, W, dd, de, df, dg, dh, di int64
	var X, dj, dk, dl, dm, Y, dn, do, dp, dq, dr, ds, Z, aa, ab, dt int64
	var ac, du, ad, ae, dv, dw, dx, dy, dz, dA, af, dB, dC, ag, dD, dE int64
	var ah, dF, dG, ai, aj, dH, dI, dJ, dK, dL, dM, ak, al, dN, dO, am int64
	var dP, an, ao, dQ, dR, dS, dT, dU, dV, ap, aq, dW, dX, dY, dZ, d0 int64
	var d1, d2, d3, ar, d4, d5, d6, d7, d8, as, d9, at, ea, eb, au, ec int64
	var ed, av, ee, ef, aw, ax, eg, eh, ay, az, ei, ej, ek, el, em, en int64
	var aA, aB, eo, ep, aC, eq, aD, aE, er, es, et, eu, ev, ew, aF, aG int64
	var ex, ey, aH, ez, eA, eB, eC, eD, eE, aI, eF, aJ, aK, eG, eH, eI int64
	var eJ, eK, eL, aL, eM, eN, aM, eO, eP, eQ, eR, eS, eT, aN, eU, eV int64
	var aO, eW, eX, aP, eY, eZ, aQ, e0, e1, e2, e3, e4, e5, aR, aS, e6 int64
	var e7, e8, e9, fa, fb, aT, aU, fc, fd, aV, aW, fe, ff, fg, fh, fi int64
	var fj, aX, aY, fk, fl, aZ, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv int64
	var fw, fx, fy, fz, fA, fB, fC, fD int64
	var a0, a1, a2, a3, fE, fF, a4, a5, fG, fH, fI, fJ, fK, fL, a6, a7 float64
	var a8, a9, fM, fN, ba, bb, fO, fP, fQ, bc, fR, fS, bd, be, fT, fU float64
	var fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6 float64
	bf = m.G0
	b = bf - 4288
	m.G0 = b
	if 33030144 <= uint32(b+2224) {
		goto t
	}
	bg = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bg-(b+2224)) < 131073 {
		goto t
	}
	Fn8678(m, b+2224)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
t:
	c = 0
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
	ce = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cf
	Fn7783(m, b+4272, b+1520)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	if 1 < uint64(u+-1) {
		goto N
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	a1 = float64(0)
	if base.F64_gt(a0, a1)|base.F64_lt(a0, a1) == 1 {
		goto u
	}
v:
	ci = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cj
	Fn7783(m, b+4272, b+1488)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	if 1 < uint64(v+-1) {
		goto O
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	a3 = float64(0)
	if base.F64_gt(a2, a3)|base.F64_lt(a2, a3) == 1 {
		goto w
	}
x:
	cy = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cz
	Fn7783(m, b+4272, b+1328)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	if 1 < uint64(E+-1) {
		goto P
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	a5 = float64(0)
	if base.F64_gt(a4, a5)|base.F64_lt(a4, a5) == 1 {
		goto y
	}
z:
	i = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if i < 6 {
		goto c
	}
	fL = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.B2i32(i == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fL) == 0) != 0 {
		goto c
	}
	if i|128 == 195 {
		goto c
	}
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = T
	U = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = U
	c7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	c8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c7
	Fn9293(m, b+4272, b+1072, b+1056)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = da
Q:
	V = 4683494573081624576
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = V
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = W
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = de
	Fn9233(m, b+4272, b+1040, b+1024)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = dg
d:
	dh = *(*int64)(unsafe.Add(a, uint32(l12)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = di
	Fn7783(m, b+4272, b+1008)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	if 1 < uint64(X+-1) {
		goto R
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	a7 = float64(0)
	if base.F64_gt(a6, a7)|base.F64_lt(a6, a7) == 1 {
		goto A
	}
B:
	dl = *(*int64)(unsafe.Add(a, uint32(l13)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dm
	Fn7783(m, b+4272, b+976)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	if 1 < uint64(Y+-1) {
		goto S
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	a9 = float64(0)
	if base.F64_gt(a8, a9)|base.F64_lt(a8, a9) == 1 {
		goto C
	}
D:
	dD = *(*int64)(unsafe.Add(a, uint32(l14)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l14)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dE
	Fn7783(m, b+4272, b+832)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	if 1 < uint64(ah+-1) {
		goto T
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	bb = float64(0)
	if base.F64_gt(ba, bb)|base.F64_lt(ba, bb) == 1 {
		goto E
	}
F:
	ax = *(*int64)(unsafe.Add(a, uint32(l15)+8))
	if 1 < uint64(ax+-1) {
		goto U
	}
	bd = *(*float64)(unsafe.Add(a, uint32(l15)))
	be = float64(0)
	if base.F64_gt(bd, be)|base.F64_lt(bd, be) == 1 {
		goto G
	}
H:
	s = *(*int32)(unsafe.Add(a, uint32(l11)+8))
	if s < 6 {
		goto e
	}
	f3 = *(*float64)(unsafe.Add(a, uint32(l11)))
	if base.B2i32(s == 7)&base.B2i32(base.I32_trunc_sat_f64_u(f3) == 0) != 0 {
		goto e
	}
	if s|128 == 195 {
		goto e
	}
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aR
	aS = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aS
	e6 = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	e7 = *(*int64)(unsafe.Add(a, uint32(l11)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e6
	Fn9293(m, b+4272, b+192, b+176)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = e9
V:
	aT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aT
	aU = 4683495122837438464
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aT
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fd
	Fn9233(m, l11, b+160, b+144)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if t < 6 {
		goto f
	}
	f4 = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.B2i32(t == 7)&base.B2i32(base.I32_trunc_sat_f64_u(f4) == 0) != 0 {
		goto f
	}
	if t|128 == 195 {
		goto f
	}
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aV
	aW = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aW
	fe = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ff = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fe
	Fn9293(m, b+4272, b+128, b+112)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = fh
W:
	aX = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aX
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aY
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aY
	Fn9233(m, b+4272, b+96, b+80)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aZ
	fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = fm
	if aZ != 1 {
		goto I
	}
	fn = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	if fn != 1 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 1
	f5 = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	f6 = *(*float64)(unsafe.Add(a, uint32(l11)))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_add(f5, f6)
X:
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fv
	Fn9918(m, b+4272, b+32)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fx
	cd = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cd == 0 {
		goto Y
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fB
	Fn10004(m, l0, b+16, b)
	a = m.M
Z:
	m.G0 = b + 4288
	return
a:
	return
u:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	goto d
N:
	if u == 0 {
		goto v
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ch
	bj = Fn10003(m, b+1504)
	a = m.M
	if bj == 0 {
		goto v
	}
	goto u
w:
	d = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if d < 6 {
		goto g
	}
	fE = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fE) == 0) != 0 {
		goto g
	}
	if d|128 == 195 {
		goto g
	}
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = w
	x = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = x
	cm = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = w
	Fn9293(m, b+2208, b+1456, b+1440)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
aa:
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = y
	z = 4683494573081624576
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = y
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cr
	Fn9233(m, b+2192, b+1424, b+1408)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+2200))
	if e < 6 {
		goto h
	}
	fF = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fF) == 0) != 0 {
		goto h
	}
	if e|128 == 195 {
		goto h
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = A
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ct
	B = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = A
	Fn9293(m, b+2176, b+1392, b+1376)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
ab:
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = C
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cx
	D = 4691797397699821568
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = C
	Fn9233(m, l5, b+1360, b+1344)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto d
O:
	if v == 0 {
		goto x
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cl
	bl = Fn10003(m, b+1472)
	a = m.M
	if bl == 0 {
		goto x
	}
	goto w
g:
	co = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = cp
	goto aa
h:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = cv
	goto ab
y:
	f = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if f < 6 {
		goto i
	}
	fG = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fG) == 0) != 0 {
		goto i
	}
	if f|128 == 195 {
		goto i
	}
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = F
	G = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = G
	cC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	cD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cC
	Fn9293(m, b+4272, b+1296, b+1280)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = cF
ac:
	H = 4683494573081624576
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = H
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = I
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cJ
	Fn9233(m, b+4272, b+1264, b+1248)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = J
	cK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = cK
	g = base.I32_wrap_i64(J)
	if g < 6 {
		goto j
	}
	fH = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fH) == 0) != 0 {
		goto j
	}
	if g|128 == 195 {
		goto j
	}
	K = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = L
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = L
	Fn9293(m, b+4272, b+1232, b+1216)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = cO
ad:
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = N
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cS
	O = 4682408805349195776
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = N
	Fn9233(m, b+2160, b+1200, b+1184)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	if cT != 1 {
		goto J
	}
	cU = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if cU != 1 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 1
	fI = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	fJ = *(*float64)(unsafe.Add(a, uint32(l7)))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_add(fI, fJ)
k:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = c2
ae:
	R = 4691797535138775040
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = R
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = S
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = S
	Fn9233(m, b+4272, b+1104, b+1088)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = c6
	goto d
P:
	if E == 0 {
		goto z
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cB
	br = Fn10003(m, b+1312)
	a = m.M
	if br == 0 {
		goto z
	}
	goto y
i:
	cG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = cH
	goto ac
j:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = cQ
	goto ad
J:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cY
	Fn9558(m, b+2144, b+1168, b+1152)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+2152))
	if h < 6 {
		goto k
	}
	fK = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.B2i32(h == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fK) == 0) != 0 {
		goto k
	}
	if h|128 == 195 {
		goto k
	}
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = P
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c0
	Q = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = P
	Fn9293(m, b+2128, b+1136, b+1120)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto ae
c:
	db = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = dc
	goto Q
A:
	*(*int64)(unsafe.Add(a, uint32(l11)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l11))) = 0
	goto b
R:
	if X == 0 {
		goto B
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dk
	bC = Fn10003(m, b+992)
	a = m.M
	if bC == 0 {
		goto B
	}
	goto A
C:
	bF = *(*int32)(unsafe.Add(a, uint32(l12)+8))
	if bF != 1 {
		goto af
	}
	dp = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l12)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = dq
ag:
	fM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_add(fM, float64(1))
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = Z
	aa = 4683494023325810688
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = aa
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = Z
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dt
	Fn9233(m, b+4272, b+928, b+912)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ac
	du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = du
	j = base.I32_wrap_i64(ac)
	if j < 6 {
		goto l
	}
	fN = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fN) == 0) != 0 {
		goto l
	}
	if j|128 == 195 {
		goto l
	}
	ad = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ae
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ae
	Fn9293(m, b+4272, b+896, b+880)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dy
ah:
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = af
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dC
	ag = 4691797397699821568
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = af
	Fn9233(m, l11, b+864, b+848)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto b
S:
	if Y == 0 {
		goto D
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = do
	bE = Fn10003(m, b+960)
	a = m.M
	if bE == 0 {
		goto D
	}
	goto C
af:
	dr = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l12)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ds
	Fn9062(m, b+4272, b+944)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto ag
l:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dA
	goto ah
E:
	k = *(*int32)(unsafe.Add(a, uint32(l12)+8))
	if k < 6 {
		goto m
	}
	fO = *(*float64)(unsafe.Add(a, uint32(l12)))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fO) == 0) != 0 {
		goto m
	}
	if k|128 == 195 {
		goto m
	}
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ai
	aj = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = aj
	dH = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	dI = *(*int64)(unsafe.Add(a, uint32(l12)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dH
	Fn9293(m, b+4272, b+800, b+784)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = dK
ai:
	ak = 4683494023325810688
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ak
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = al
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dO
	Fn9233(m, b+4272, b+768, b+752)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = am
	dP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = dP
	l = base.I32_wrap_i64(am)
	if l < 6 {
		goto n
	}
	fP = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	if base.B2i32(l == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fP) == 0) != 0 {
		goto n
	}
	if l|128 == 195 {
		goto n
	}
	an = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = an
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ao
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ao
	Fn9293(m, b+4272, b+736, b+720)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dT
aj:
	ap = 4682408805349195776
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ap
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aq
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aq
	Fn9233(m, b+4272, b+704, b+688)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = dZ
	bQ = *(*int32)(unsafe.Add(a, uint32(l13)+8))
	if bQ != 1 {
		goto ak
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l13)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = d1
al:
	fQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	bc = base.F64_add(fQ, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = bc
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ar
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	if d4 != ar {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 1
	fR = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_add(bc, fR)
o:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = ed
an:
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = av
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ef
	aw = 4691797535138775040
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = av
	Fn9233(m, l11, b+592, b+576)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto b
T:
	if ah == 0 {
		goto F
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dG
	bL = Fn10003(m, b+816)
	a = m.M
	if bL == 0 {
		goto F
	}
	goto E
m:
	dL = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l12)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = dM
	goto ai
n:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dV
	goto aj
ak:
	d2 = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l13)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d3
	Fn9062(m, b+4272, b+672)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto al
am:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d8
	Fn9558(m, b+4272, b+656, b+640)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = as
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = d9
	n = base.I32_wrap_i64(as)
	if n < 6 {
		goto o
	}
	fS = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	if base.B2i32(n == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fS) == 0) != 0 {
		goto o
	}
	if n|128 == 195 {
		goto o
	}
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = at
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eb
	au = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = at
	Fn9293(m, b+2112, b+624, b+608)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto an
G:
	o = *(*int32)(unsafe.Add(a, uint32(l12)+8))
	if o < 6 {
		goto p
	}
	fT = *(*float64)(unsafe.Add(a, uint32(l12)))
	if base.B2i32(o == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fT) == 0) != 0 {
		goto p
	}
	if o|128 == 195 {
		goto p
	}
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ay
	az = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = az
	ei = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	ej = *(*int64)(unsafe.Add(a, uint32(l12)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ei
	Fn9293(m, b+4272, b+544, b+528)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = el
ao:
	aA = 4683495122837438464
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aA
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aB
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ep
	Fn9233(m, b+4272, b+512, b+496)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aC
	eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = eq
	p = base.I32_wrap_i64(aC)
	if p < 6 {
		goto q
	}
	fU = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	if base.B2i32(p == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fU) == 0) != 0 {
		goto q
	}
	if p|128 == 195 {
		goto q
	}
	aD = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = aD
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aE
	er = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aE
	Fn9293(m, b+4272, b+480, b+464)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = eu
ap:
	aF = 4682408805349195776
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = aF
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aG
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aG
	Fn9233(m, b+4272, b+448, b+432)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aH
	ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ez
	if aH != 1 {
		goto K
	}
	eA = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	if eA != 1 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 1
	fV = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	fW = *(*float64)(unsafe.Add(a, uint32(l13)))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_add(fV, fW)
r:
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = eL
aq:
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eN
	aM = 4682408805349195776
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aL
	Fn9233(m, b+2112, b+352, b+336)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	if eO != 1 {
		goto L
	}
	eP = *(*int64)(unsafe.Add(a, uint32(l14)+8))
	if eP != 1 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 1
	fY = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	fZ = *(*float64)(unsafe.Add(a, uint32(l14)))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_add(fY, fZ)
s:
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = eX
ar:
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aP
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eZ
	aQ = 4663697316467703808
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aP
	Fn9233(m, b+2064, b+256, b+240)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if e0 != 1 {
		goto M
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(l15)+8))
	if e1 != 1 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(l11)+8)) = 1
	f1 = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	f2 = *(*float64)(unsafe.Add(a, uint32(l15)))
	*(*float64)(unsafe.Add(a, uint32(l11))) = base.F64_add(f1, f2)
	goto b
U:
	if ax == 0 {
		goto H
	}
	eg = *(*int64)(unsafe.Add(a, uint32(l15)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l15)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eh
	bV = Fn10003(m, b+560)
	a = m.M
	if bV == 0 {
		goto H
	}
	goto G
p:
	em = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l12)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = en
	goto ao
q:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ew
	goto ap
K:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l13)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eE
	Fn9558(m, b+4272, b+416, b+400)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aI
	eF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = eF
	q = base.I32_wrap_i64(aI)
	if q < 6 {
		goto r
	}
	fX = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.B2i32(q == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fX) == 0) != 0 {
		goto r
	}
	if q|128 == 195 {
		goto r
	}
	aJ = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aJ
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aK
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aK
	Fn9293(m, b+4272, b+384, b+368)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = eJ
	goto aq
L:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l14)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l14)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eT
	Fn9558(m, b+2096, b+320, b+304)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+2104))
	if r < 6 {
		goto s
	}
	f0 = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	if base.B2i32(r == 7)&base.B2i32(base.I32_trunc_sat_f64_u(f0) == 0) != 0 {
		goto s
	}
	if r|128 == 195 {
		goto s
	}
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aN
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eV
	aO = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aN
	Fn9293(m, b+2080, b+288, b+272)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto ar
M:
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l15)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l15)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e5
	Fn9558(m, l11, b+224, b+208)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto b
e:
	fa = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l11)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = fb
	goto V
f:
	fi = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = fj
	goto W
I:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l11)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fr
	Fn9558(m, b+4272, b+64, b+48)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ft
	goto X
Y:
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fD
	goto Z
}
func Fn9316(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var hO, b, hP, cU, hQ, r, f, hR, hS, cV, ax, br, cW, w, ay, bs int32
	var cX, cY, cZ, c0, bt, c1, bu, T, c2, c3, c4, c5, az, bv, U, c6 int32
	var c7, c8, bw, bx, c9, da, db, dc, dd, hT, hU, hV, hW, de, aA, hX int32
	var aB, aC, df, dg, dh, V, by, di, dj, bz, bA, dk, dl, dm, aD, hY int32
	var hZ, h0, h1, c, aE, bB, dn, x, bC, do, dp, dq, dr, bD, ds, bE int32
	var W, dt, du, dv, dw, aF, bF, X, dx, dy, dz, bG, bH, dA, dB, dC int32
	var dD, dE, bI, aG, dF, dG, h2, dH, aH, bJ, h3, dI, bK, dJ, dK, Y int32
	var dL, dM, n, dN, y, aI, h4, bL, Z, dO, dP, dQ, dR, aJ, dS, h5 int32
	var h6, dT, dU, aa, bM, h7, dV, h8, dW, dX, h9, dY, aK, ia, bN, bO int32
	var aL, dZ, d0, ib, aM, bP, aN, ic, d1, ab, d2, d3, id, d4, d5, ie int32
	var d6, bQ, ig, ih, d7, bR, d8, d9, ac, ea, ii, ij, bS, bT, bU, ik int32
	var eb, il, z, im, ec, in, io, aO, ed, ip, iq, ee, ef, eg, eh, ei int32
	var A, ir, bV, bW, is, ej, B, bX, ek, el, aP, aQ, bY, it, em, aR int32
	var bZ, C, iu, iv, iw, ix, iy, ad, en, aS, b0, iz, eo, ep, eq, er int32
	var iA, b1, es, et, eu, ev, ew, ex, ey, iB, ez, eA, eB, b2, iC, eC int32
	var eD, iD, eE, eF, iE, eG, eH, eI, d, b3, iF, iG, iH, eJ, eK, b4 int32
	var iI, iJ, iK, iL, iM, iN, iO, aT, b5, eL, D, aU, b6, eM, eN, eO int32
	var eP, b7, eQ, b8, ae, eR, eS, eT, eU, aV, b9, af, eV, eW, eX, ca int32
	var cb, eY, eZ, e0, e1, e2, cc, aW, e3, e4, iP, e5, aX, cd, iQ, e6 int32
	var ce, e7, e8, ag, e9, fa, o, fb, g, E, aY, iR, cf, ah, fc, fd int32
	var fe, ff, aZ, fg, iS, iT, fh, fi, ai, cg, iU, fj, iV, fk, fl, iW int32
	var fm, a0, iX, ch, ci, a1, fn, fo, iY, a2, cj, a3, iZ, fp, aj, fq int32
	var fr, i0, fs, ft, i1, fu, ck, i2, i3, fv, cl, fw, fx, ak, fy, i4 int32
	var i5, cm, cn, co, i6, fz, i7, F, i8, fA, i9, ja, a4, fB, jb, jc int32
	var fC, fD, fE, fF, fG, G, jd, cp, cq, je, fH, H, cr, fI, fJ, a5 int32
	var a6, cs, jf, fK, a7, ct, I, jg, jh, ji, jj, jk, al, fL, a8, cu int32
	var jl, fM, fN, fO, fP, jm, cv, fQ, fR, fS, fT, fU, fV, fW, jn, fX int32
	var fY, fZ, cw, jo, f0, f1, jp, f2, f3, jq, f4, f5, f6, cx, a9, f7 int32
	var f8, jr, f9, ba, cy, js, ga, cz, gb, gc, am, gd, ge, p, h, J int32
	var bb, jt, cA, an, gf, gg, gh, gi, bc, gj, ju, jv, gk, gl, ao, cB int32
	var jw, gm, jx, gn, gp, jy, gq, bd, jz, cC, cD, be, gr, gs, jA, bf int32
	var cE, bg, jB, gt, ap, gu, gv, jC, gw, gx, jD, gy, cF, jE, jF, gz int32
	var cG, gA, gB, aq, gC, jG, jH, cH, cI, cJ, jI, gD, jJ, K, jK, gE int32
	var gF, gG, jL, jM, bh, gH, jN, jO, gI, gJ, gK, gL, gM, gN, L, jP int32
	var cK, cL, jQ, gO, N, cM, gP, gQ, bi, bj, cN, jR, gR, bk, cO, O int32
	var jS, jT, jU, jV, jW, ar, gS, bl, cP, jX, gT, gU, gV, gW, jY, cQ int32
	var gX, gY, gZ, g0, g1, g2, g3, jZ, g4, g5, g6, cR, j0, g7, g8, j1 int32
	var g9, ha, j2, q int32
	var bm, j3, bn, hb, hc, j4, hd, he, j, bo, j5, s, hf, bp, P, i float64
	var hg, k, j6, as, Q, hh, hi, hj, hk, hl, hm, j7, hn, l, j8, at float64
	var R, ho, j9, au, S, hp, e float64
	var av, hq, hr, ka, kb, aw, kc, kd, ke, kf, kg, kh, bq, ki, kj, kk int64
	var kl, t, km, kn, ko, cS, kp, kq, kr, ks, kt, ku, hs, u, ht, kv int64
	var kw, kx, ky, hu, hv, kz, kA, hw, kB, kC, kD, cT, kE, hx, hy, hz int64
	var kF, kG, hA, hB, kH, kI, hC, kJ, kK, hD, hE, kL, kM, hF, v, hG int64
	var kN, kO, kP, kQ, hH, hI, kR, kS, hJ, kT, kU, hK, kV, kW, kX, kY int64
	var hL, hM, kZ, k0, hN, k1, k2 int64
	hO = m.G0
	b = hO - 704
	m.G0 = b
	bm = *(*float64)(unsafe.Add(a, uint32(l2)))
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(av) != 7 {
		bn = bm
		aw = av
		goto w
	}
	if base.I32_trunc_sat_f64_u(bm) == 0 {
		bn = bm
		aw = av
		goto w
	}
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = av
	hq = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hq
	hr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hr
	ka = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ka
	Fn9293(m, b+656, b+592, b+576)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto d
	}
	j3 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	kb = *(*int64)(unsafe.Add(a, uint32(b)+664))
	bn = j3
	aw = kb
w:
	cU = base.I32_wrap_i64(aw)
	if cU != 5 {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bn
x:
	kg = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = kh
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bq == 0 {
		goto y
	}
	hb = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = base.I32_trunc_sat_f64_u(hb)
	if bq != 7 {
		goto af
	}
	if r == 0 {
		goto y
	}
af:
	f = base.I32_wrap_i64(bq)
	if f == 7 {
		goto ag
	}
	if f != 33 {
		goto ah
	}
	ki = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kl
	Fn8789(m, b+624, b+432, b+416)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto d
	}
	hc = float64(1)
	j4 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.I32_trunc_sat_f64_u(j4) != 0 {
		goto ai
	}
	hd = float64(0)
aj:
	hS = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if hS != 0 {
		goto ak
	}
	he = hd
al:
	e = he
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 704
	return
d:
	return
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bn
	if cU&-129 == 67 {
		kc = *(*int64)(unsafe.Add(a, uint32(b)+696))
		*(*int64)(unsafe.Add(a, uint32(b)+680)) = kc
		kd = *(*int64)(unsafe.Add(a, uint32(b)+688))
		*(*int64)(unsafe.Add(a, uint32(b)+672)) = kd
		goto x
	}
	ke = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = kf
	Fn9072(m, b+672, b+560)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto d
	}
	goto x
o:
	if r == 0 {
		q = cV
		goto f
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	J = h + r
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(J)+6)))
	if bb != 0 {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bq
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = hb
	jt = *(*int32)(unsafe.Add(a, uint32(J)))
	cA = jt * 20
	an = *(*int32)(unsafe.Add(a, uint32(J)+12))
	gf = cA + an
	if ax != 5 {
		goto an
	}
	if cA < 1 {
		goto e
	}
	gg = base.I32_trunc_sat_f64_u(j)
	gh = 2147483647
	if uint32(gg) < uint32(gh) {
		goto ao
	}
	gi = gh
ap:
	bc = an
aq:
	gj = h + bc
	ju = *(*int32)(unsafe.Add(a, uint32(gj+4)))
	if ju != gi {
		goto ar
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(gj+18))))
	if jv&255 == 5 {
		K = bc
		goto h
	}
ar:
	gk = bc + 20
	if gk < gf {
		bc = gk
		goto aq
	}
e:
	q = 0
f:
	if q != 0 {
		goto as
	}
	hp = float64(0)
at:
	e = hp
	goto c
k:
	gd = (int32(uint32(am)>>15) ^ am) * -2048144777
	ge = (int32(uint32(gd)>>13) ^ gd) * -1028477379
	p = int32(uint32(ge)>>16) ^ ge
	goto o
au:
	cx = bs + w
	if bs < 4 {
		ba = w
		cy = 374761393
		goto av
	}
	a9 = w
	f7 = 374761393
aw:
	f8 = a9 + 4
	jr = *(*int32)(unsafe.Add(a, uint32(ay+4+a9)))
	f9 = base.I32_rotl(jr*-1028477379+f7, int32(17)) * 668265263
	if a9+8 <= cx {
		a9 = f8
		f7 = f9
		goto aw
	}
	ba = f8
	cy = f9
av:
	if cx == ba {
		cz = cy
		goto ax
	}
	js = *(*int32)(unsafe.Add(a, uint32(ay+ba)+4))
	ga = -1
	cz = base.I32_rotl(js&int32(int64(ga<<(uint((cx-ba)<<3)%32))^int64(ga))*-1028477379+cy, int32(17)) * 668265263
ax:
	gb = (int32(uint32(cz)>>15) ^ cz) * -2048144777
	gc = (int32(uint32(gb)>>13) ^ gb) * -1028477379
	p = int32(uint32(gc)>>16) ^ gc
	goto o
ah:
	if 11 < uint32(f+-80) {
		goto ay
	}
	km = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if km&4294967167 != 67 {
		goto g
	}
	kn = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ko
	Fn8938(m, b+688, b+144)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto d
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if base.I32_wrap_i64(cS) != 1 {
		goto g
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+688))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cS
	if cS == 1 {
		s = bo
		goto az
	}
	kp = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = kq
	Fn9067(m, b+688, b)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto d
	}
	j5 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	s = j5
az:
	hf = float64(0)
	if base.F64_gt(s, hf) == 0 {
		goto z
	}
	if base.F64_le(s, float64(2.147483647e+09)) == 0 {
		goto z
	}
	if base.F64_eq(s, base.F64_trunc(s)) != 0 {
		goto aA
	}
z:
	if base.F64_ne(base.F64_sub(s, base.F64_trunc(s)), float64(0)) != 0 {
		e = hf
		goto c
	}
aA:
	bp = float64(0)
	hW = 0
	de = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = de + r
	hX = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(de+(hX-aB)+-4)))
	if aC < hW {
		i = bp
		goto l
	}
	df = *(*int32)(unsafe.Add(a, uint32(aA)))
	if -1 < df {
		bA = df
		goto A
	}
	if 83 <= uint32(f) {
		goto aB
	}
	V = 1
p:
	by = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if -1 < by {
		goto aC
	}
	if aC < aB {
		i = bp
		goto l
	}
	P = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aC-aB), base.F64_convert_i32_u(V)))
	if base.F64_gt(P, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(P, float64(2.147483648e+09)) == 0 {
		goto B
	}
	bz = base.I32_trunc_sat_f64_s(P)
aD:
	if bz < 0 {
		i = bp
		goto l
	}
	bA = bz
A:
	i = base.F64_convert_i32_u(bA)
l:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto C
	}
	dm = base.I32_trunc_sat_f64_s(i)
aE:
	e = base.F64_convert_i32_u(base.F64_ge(bo, float64(0)) & base.F64_lt(bo, base.F64_convert_i32_s(dm)))
	goto c
y:
	Fn10017(m, 42, 3064)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	cV = 0
	j = *(*float64)(unsafe.Add(a, uint32(b)+640))
	t = *(*int64)(unsafe.Add(a, uint32(b)+648))
	ax = base.I32_wrap_i64(t)
	if ax == 5 {
		p = cV
		goto o
	}
	br = base.I32_trunc_sat_f64_u(j)
	cW = 2147483647
	if uint32(br) < uint32(cW) {
		goto aF
	}
	w = cW
aG:
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = *(*int32)(unsafe.Add(a, uint32(ay+br)))
	if ax != 67 {
		goto au
	}
	cX = 1
	cY = bs << (uint(cX) % 32)
	if cX <= cY {
		goto aH
	}
	am = 374761393
	goto k
ai:
	hd = hc
	goto aj
ak:
	he = hc
	goto al
aF:
	w = br
	goto aG
aH:
	cZ = cY + w
	c0 = 0
	bt = c0
	c1 = c0
	bu = 374761393
	T = w + 2
aI:
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(ay+T+2))))
	c3 = int32(int64(c2&255<<(uint(bt)%32)) | int64(c1))
	c4 = bt + 8
	if c4 != 32 {
		az = c4
		bv = c3
		U = bu
		goto aJ
	}
	c5 = 0
	az = c5
	bv = c5
	U = base.I32_rotl(c3*-1028477379+bu, int32(17)) * 668265263
aJ:
	c6 = int32(uint32(c2) >> 8)
	if c6 == 0 {
		bw = az
		bx = bv
		goto aK
	}
	c7 = int32(int64(c6<<(uint(az)%32)) | int64(bv))
	c8 = az + 8
	if c8 == 32 {
		goto aL
	}
	bw = c8
	bx = c7
aK:
	if cZ <= T {
		goto aM
	}
	db = bw
	dc = bx
	dd = U
aN:
	bt = db
	c1 = dc
	bu = dd
	T = T + 2
	goto aI
aM:
	if bw == 0 {
		am = U
		goto k
	}
	am = base.I32_rotl(bx*-1028477379+U, int32(17)) * 668265263
	goto k
aL:
	c9 = base.I32_rotl(c7*-1028477379+U, int32(17)) * 668265263
	da = 0
	if T < cZ {
		db = da
		dc = da
		dd = c9
		goto aN
	}
	am = c9
	goto k
m:
	e = float64(1)
	goto c
g:
	kL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kM
	Fn9295(m, b+688, b+128)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto d
	}
	hF = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if base.I32_wrap_i64(hF) != 7 {
		goto a
	}
	hn = *(*float64)(unsafe.Add(a, uint32(b)+688))
	l = *(*float64)(unsafe.Add(a, uint32(b)+640))
	v = *(*int64)(unsafe.Add(a, uint32(b)+648))
	aT = base.I32_wrap_i64(v)
	if aT == 5 {
		o = 0
		goto D
	}
	b5 = base.I32_trunc_sat_f64_u(l)
	eL = 2147483647
	if uint32(b5) < uint32(eL) {
		goto aO
	}
	D = eL
aP:
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	b6 = *(*int32)(unsafe.Add(a, uint32(aU+b5)))
	if aT != 67 {
		goto aQ
	}
	eM = 1
	eN = b6 << (uint(eM) % 32)
	if eM <= eN {
		goto aR
	}
	ag = 374761393
q:
	e9 = (int32(uint32(ag)>>15) ^ ag) * -2048144777
	fa = (int32(uint32(e9)>>13) ^ e9) * -1028477379
	o = int32(uint32(fa)>>16) ^ fa
D:
	fb = base.I32_trunc_sat_f64_u(hn)
	if fb == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	E = g + fb
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(E)+6)))
	if aY != 0 {
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hF
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = hn
	iR = *(*int32)(unsafe.Add(a, uint32(E)))
	cf = iR * 20
	ah = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fc = cf + ah
	if aT != 5 {
		goto aT
	}
	if cf < 1 {
		goto a
	}
	fd = base.I32_trunc_sat_f64_u(l)
	fe = 2147483647
	if uint32(fd) < uint32(fe) {
		goto aU
	}
	ff = fe
aV:
	aZ = ah
aW:
	fg = g + aZ
	iS = *(*int32)(unsafe.Add(a, uint32(fg+4)))
	if iS != ff {
		goto aX
	}
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(fg+18))))
	if iT&255 == 5 {
		F = aZ
		goto i
	}
aX:
	fh = aZ + 20
	if fh < fc {
		aZ = fh
		goto aW
	}
a:
	e = float64(0)
	goto c
ay:
	if 71 < f {
		goto aY
	}
	if f == 36 {
		goto E
	}
	if f != 67 {
		goto g
	}
E:
	hk = *(*float64)(unsafe.Add(a, uint32(b)+640))
	cT = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 0
	eJ = *(*int32)(unsafe.Add(a, _consts[0]))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ+r)))
	kE = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = kE
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cT
	b4 = Fn9209(m, b+400)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto d
	}
	if b4 == -1 {
		goto aZ
	}
	if b4 < eK {
		goto a0
	}
	hx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hx
n:
	hm = float64(1)
	iN = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if iN != 0 {
		e = hm
		goto c
	}
	j7 = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.I32_trunc_sat_f64_u(j7) != 0 {
		e = hm
		goto c
	}
	goto g
aB:
	if !(85 <= uint32(f)) {
		V = 2
		goto p
	}
	if !(87 <= uint32(f)) {
		V = 4
		goto p
	}
	if f == 90 {
		goto a1
	}
	dg = 8
a2:
	if f == 89 {
		goto a3
	}
	dh = dg
a4:
	V = dh
	goto p
a1:
	dg = 4
	goto a2
a3:
	dh = 2
	goto a4
B:
	if base.F64_lt(P, float64(0)) != 0 {
		goto a5
	}
	di = 2147483647
a6:
	if base.F64_ne(P, P) != 0 {
		goto a7
	}
	dj = di
a8:
	bz = dj
	goto aD
aC:
	if by*V+aB <= aC {
		bA = by
		goto A
	}
	i = bp
	goto l
a5:
	di = -2147483648
	goto a6
a7:
	dj = 0
	goto a8
C:
	if base.F64_lt(i, float64(0)) != 0 {
		goto a9
	}
	dk = 2147483647
ba:
	if base.F64_ne(i, i) != 0 {
		goto bb
	}
	dl = dk
bc:
	dm = dl
	goto aE
a9:
	dk = -2147483648
	goto ba
bb:
	dl = 0
	goto bc
aY:
	if f == 195 {
		goto E
	}
	if f != 72 {
		goto g
	}
	kr = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ks
	aD = Fn9209(m, b+288)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto d
	}
	if aD == -1 {
		goto g
	}
	kt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ku
	Fn9295(m, b+688, b+272)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto d
	}
	hs = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if base.I32_wrap_i64(hs) == 7 {
		goto bd
	}
	h0 = *(*int32)(unsafe.Add(a, _consts[0]))
	d = h0
b:
	hi = float64(0)
	b3 = d + r
	iF = *(*int32)(unsafe.Add(a, uint32(b3)))
	if uint32(iF) <= uint32(aD) {
		e = hi
		goto c
	}
	iG = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	if uint32(iG) <= uint32(aD) {
		e = hi
		goto c
	}
	iH = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	kD = *(*int64)(unsafe.Add(a, uint32(d+iH+aD<<3)))
	if kD != 0 {
		goto be
	}
	hj = float64(0)
bf:
	e = hj
	goto c
bd:
	hg = *(*float64)(unsafe.Add(a, uint32(b)+688))
	h1 = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*float64)(unsafe.Add(a, uint32(b)+640))
	u = *(*int64)(unsafe.Add(a, uint32(b)+648))
	aE = base.I32_wrap_i64(u)
	if aE == 5 {
		n = h1
		goto F
	}
	bB = base.I32_trunc_sat_f64_u(k)
	dn = 2147483647
	if uint32(bB) < uint32(dn) {
		goto bg
	}
	x = dn
bh:
	bC = *(*int32)(unsafe.Add(a, uint32(c+bB)))
	if aE != 67 {
		goto bi
	}
	do = 1
	dp = bC << (uint(do) % 32)
	if do <= dp {
		goto bj
	}
	Y = 374761393
r:
	dL = (int32(uint32(Y)>>15) ^ Y) * -2048144777
	dM = (int32(uint32(dL)>>13) ^ dL) * -1028477379
	n = int32(uint32(dM)>>16) ^ dM
F:
	dN = base.I32_trunc_sat_f64_u(hg)
	if dN == 0 {
		d = c
		goto b
	}
	y = c + dN
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(y)+6)))
	if aI != 0 {
		goto bk
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hs
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = hg
	h4 = *(*int32)(unsafe.Add(a, uint32(y)))
	bL = h4 * 20
	Z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dO = bL + Z
	if aE != 5 {
		goto bl
	}
	if bL < 1 {
		d = c
		goto b
	}
	dP = base.I32_trunc_sat_f64_u(k)
	dQ = 2147483647
	if uint32(dP) < uint32(dQ) {
		goto bm
	}
	dR = dQ
bn:
	aJ = Z
bo:
	dS = c + aJ
	h5 = *(*int32)(unsafe.Add(a, uint32(dS+4)))
	if h5 != dR {
		goto bp
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(dS+18))))
	if h6&255 == 5 {
		z = aJ
		goto j
	}
bp:
	dT = aJ + 20
	if dT < dO {
		aJ = dT
		goto bo
	}
	d = c
	goto b
bg:
	x = bB
	goto bh
bi:
	bI = bC + x
	if bC < 4 {
		aH = x
		bJ = 374761393
		goto bq
	}
	aG = x
	dF = 374761393
br:
	dG = aG + 4
	h2 = *(*int32)(unsafe.Add(a, uint32(c+4+aG)))
	dH = base.I32_rotl(h2*-1028477379+dF, int32(17)) * 668265263
	if aG+8 <= bI {
		aG = dG
		dF = dH
		goto br
	}
	aH = dG
	bJ = dH
bq:
	if bI == aH {
		bK = bJ
		goto bs
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(c+aH)+4))
	dI = -1
	bK = base.I32_rotl(h3&int32(int64(dI<<(uint((bI-aH)<<3)%32))^int64(dI))*-1028477379+bJ, int32(17)) * 668265263
bs:
	dJ = (int32(uint32(bK)>>15) ^ bK) * -2048144777
	dK = (int32(uint32(dJ)>>13) ^ dJ) * -1028477379
	n = int32(uint32(dK)>>16) ^ dK
	goto F
bj:
	dq = dp + x
	dr = 0
	bD = dr
	ds = dr
	bE = 374761393
	W = x + 2
bt:
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(c+W+2))))
	du = int32(int64(dt&255<<(uint(bD)%32)) | int64(ds))
	dv = bD + 8
	if dv != 32 {
		aF = dv
		bF = du
		X = bE
		goto bu
	}
	dw = 0
	aF = dw
	bF = dw
	X = base.I32_rotl(du*-1028477379+bE, int32(17)) * 668265263
bu:
	dx = int32(uint32(dt) >> 8)
	if dx == 0 {
		bG = aF
		bH = bF
		goto bv
	}
	dy = int32(int64(dx<<(uint(aF)%32)) | int64(bF))
	dz = aF + 8
	if dz == 32 {
		goto bw
	}
	bG = dz
	bH = dy
bv:
	if dq <= W {
		goto bx
	}
	dC = bG
	dD = bH
	dE = X
by:
	bD = dC
	ds = dD
	bE = dE
	W = W + 2
	goto bt
bx:
	if bG == 0 {
		Y = X
		goto r
	}
	Y = base.I32_rotl(bH*-1028477379+X, int32(17)) * 668265263
	goto r
bw:
	dA = base.I32_rotl(dy*-1028477379+X, int32(17)) * 668265263
	dB = 0
	if W < dq {
		dC = dB
		dD = dB
		dE = dA
		goto by
	}
	Y = dA
	goto r
G:
	if eI != 0 {
		goto m
	}
	d = c
	goto b
H:
	if base.F64_lt(Q, float64(0)) != 0 {
		goto bz
	}
	eG = 2147483647
bA:
	if base.F64_ne(Q, Q) != 0 {
		goto bB
	}
	eH = eG
bC:
	eI = eH
	goto G
bk:
	if aE != 5 {
		goto bD
	}
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if ec == 0 {
		d = c
		goto b
	}
	in = *(*int32)(unsafe.Add(a, _consts[29]))
	io = *(*int32)(unsafe.Add(a, uint32(c+in+aI*24)+8))
	aO = io + c + 17
	ed = ec
bE:
	ip = *(*int32)(unsafe.Add(a, uint32(aO+-5)))
	if ip != base.I32_trunc_sat_f64_u(k) {
		goto bF
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if iq&255 == 5 {
		goto m
	}
bF:
	ee = ed + -1
	if ee == 0 {
		d = c
		goto b
	}
	aO = aO + 12
	ed = ee
	goto bE
j:
	if z == 0 {
		d = c
		goto b
	}
	im = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Q = base.F64_add(base.F64_div(base.F64_convert_i32_s(z-im), float64(20)), float64(1))
	if base.F64_gt(Q, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(Q, float64(2.147483648e+09)) == 0 {
		goto H
	}
	eI = base.I32_trunc_sat_f64_s(Q)
	goto G
bl:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if dU&8 != 0 {
		goto bG
	}
	if bL < 1 {
		d = c
		goto b
	}
	aa = Z
bH:
	bM = c + aa
	h7 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if h7 != n {
		goto bI
	}
	dV = *(*int32)(unsafe.Add(a, uint32(bM+4)))
	if dV == base.I32_trunc_sat_f64_u(k) {
		z = aa
		goto j
	}
	ht = int64(*(*uint8)(unsafe.Add(a, uint32(bM+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(dV)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ht
	kv = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = kw
	h8 = Fn10130(m, b+176, b+160)
	a = m.M
	if h8 != 0 {
		z = aa
		goto j
	}
bI:
	dW = aa + 20
	if dW < dO {
		aa = dW
		goto bH
	}
	d = c
	goto b
bm:
	dR = dP
	goto bn
bG:
	if dU&32 == 0 {
		goto bJ
	}
	kx = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ky
	dX = b + 688
	h9 = 0
	dY = *(*int32)(unsafe.Add(a, _consts[0]))
	j6 = *(*float64)(unsafe.Add(a, uint32(b+224)))
	aK = dY + base.I32_trunc_sat_f64_u(j6)
	ia = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	bN = dY + ia
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+19)))
	aL = bO & 31
	dZ = *(*int32)(unsafe.Add(a, uint32(aK)))
	d0 = int32(1) << (uint(bO) % 32)
	if d0 < 16 {
		aM = h9
		goto I
	}
	if 15 < uint32(aL) {
		goto bK
	}
	as = base.F64_convert_i32_u(int32(5) << (uint(aL) % 32))
bL:
	if base.F64_gt(as, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(as, float64(2.147483648e+09)) == 0 {
		goto J
	}
	aM = base.I32_trunc_sat_f64_s(as)
I:
	bP = int32(int64(bN) + int64(int32(20)<<(uint(bO)%32)))
	if aM == 0 {
		goto bM
	}
	base.MemoryFill(m, bP, int32(0), aM)
bM:
	if dZ < 1 {
		goto bN
	}
	aN = 0
bO:
	ic = *(*int32)(unsafe.Add(a, uint32(bN+aN*20)))
	d1 = ic
bP:
	ab = d1 & int32(int64(int32(2)<<(uint(aL)%32))+int64(int32(-1)))
	if d0 < 32769 {
		goto bQ
	}
	d2 = 2
	d3 = bP + int32(uint32(ab)>>(uint(d2)%32))*20 + ab<<(uint(d2)%32)&12
	id = *(*int32)(unsafe.Add(a, uint32(d3)))
	if id != 0 {
		goto K
	}
	d4 = aN + 1
	*(*int32)(unsafe.Add(a, uint32(d3))) = d4
	bQ = d4
bR:
	if bQ != dZ {
		aN = bQ
		goto bO
	}
bN:
	hu = 0
	*(*int64)(unsafe.Add(a, uint32(dX))) = hu
	*(*int64)(unsafe.Add(a, uint32(dX)+8)) = hu
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+4)))
	ih = ig & 223
	*(*uint8)(unsafe.Add(a, uint32(aK)+4)) = uint8(ih)
bJ:
	d7 = c + Z
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(d7)+19)))
	d8 = int32(int64(d7) + int64(int32(20)<<(uint(bR)%32)))
	d9 = n
bS:
	ac = d9 & int32(int64(int32(2)<<(uint(bR)%32))+int64(int32(-1)))
	if int32(1)<<(uint(bR)%32) < 32769 {
		goto bT
	}
	ea = 2
	ii = *(*int32)(unsafe.Add(a, uint32(d8+int32(uint32(ac)>>(uint(ea)%32))*20+ac<<(uint(ea)%32)&12)))
	bS = ii
bU:
	if bS == 0 {
		d = c
		goto b
	}
	bT = Z + -20 + bS*20
	bU = c + bT
	ik = *(*int32)(unsafe.Add(a, uint32(bU)))
	if ik != n {
		goto bV
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	if eb == base.I32_trunc_sat_f64_u(k) {
		z = bT
		goto j
	}
	hv = int64(*(*uint8)(unsafe.Add(a, uint32(bU)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(eb)
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hv
	kz = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = kA
	il = Fn10130(m, b+208, b+192)
	a = m.M
	if il != 0 {
		z = bT
		goto j
	}
bV:
	d9 = ac + 1
	goto bS
J:
	ib = Fn10005(m, as)
	a = m.M
	aM = ib
	goto I
bK:
	as = base.F64_convert_i32_s(int32(10) << (uint(aL) % 32))
	goto bL
bW:
	d6 = aN + 1
	*(*uint16)(unsafe.Add(a, uint32(d5))) = uint16(d6)
	bQ = d6
	goto bR
K:
	d1 = ab + 1
	goto bP
bQ:
	d5 = bP + ab>>3*20 + ab<<1&14
	ie = int32(*(*uint16)(unsafe.Add(a, uint32(d5))))
	if ie == 0 {
		goto bW
	}
	goto K
bT:
	ij = int32(*(*uint16)(unsafe.Add(a, uint32(d8+ac>>3*20+ac<<1&14))))
	bS = ij
	goto bU
bD:
	if aI == 1 {
		d = c
		goto b
	}
	ef = *(*int32)(unsafe.Add(a, _consts[29]))
	eg = aI * 24
	eh = ef + eg
	ei = c + eh
	A = int32(*(*uint16)(unsafe.Add(a, uint32(ei)+6)))
	if 11 < uint32(A) {
		goto bX
	}
	if A == 0 {
		d = c
		goto b
	}
	ir = *(*int32)(unsafe.Add(a, uint32(ei)+8))
	bV = c + ir + 8
	bW = 0
bY:
	is = *(*int32)(unsafe.Add(a, uint32(bV)))
	if is == n {
		goto bZ
	}
	ej = bW + 1
	if A != ej {
		bV = bV + 12
		bW = ej
		goto bY
	}
	d = c
	goto b
L:
	hh = float64(1)
	iD = *(*int32)(unsafe.Add(a, uint32(c+eD+eg)+8))
	eE = c + iD + eC*12
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	if eF == base.I32_trunc_sat_f64_u(k) {
		e = hh
		goto c
	}
	hw = int64(*(*uint8)(unsafe.Add(a, uint32(eE+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(eF)
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hw
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hw
	kB = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = kC
	iE = Fn10130(m, b+256, b+240)
	a = m.M
	if iE == 0 {
		d = c
		goto b
	}
	e = hh
	goto c
bZ:
	eC = bW + 1
	eD = ef
	goto L
bX:
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	bX = B + eh
	ek = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	el = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	aP = 32
b0:
	aQ = aP << 1
	if aP < A<<1 {
		aP = aQ
		goto b0
	}
	bY = aP + -1
	if ek != 0 {
		es = ek
		goto b1
	}
	if uint32(aQ) < 8193 {
		goto b2
	}
	it = Fn10019(m, aQ, 0)
	a = m.M
	ad = it
s:
	en = 2147483647
	if uint32(ad) < uint32(en) {
		goto b3
	}
	aS = en
b4:
	if A < 1 {
		goto b5
	}
	b0 = 0
b6:
	iz = *(*int32)(unsafe.Add(a, uint32(B+el+8+b0*12)))
	eo = iz
b7:
	ep = eo & bY
	eq = 1
	er = B + aS + ep<<(uint(eq)%32)
	iA = int32(*(*uint16)(unsafe.Add(a, uint32(er))))
	if iA != 0 {
		eo = ep + eq
		goto b7
	}
	b1 = b0 + 1
	*(*uint16)(unsafe.Add(a, uint32(er))) = uint16(b1)
	if b1 < A {
		b0 = b1
		goto b6
	}
b5:
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = aS
	es = aS
b1:
	et = B + es
	eu = n & bY
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(et+eu<<1))))
	if ev == 0 {
		goto M
	}
	ew = ev
	ex = eu
b8:
	ey = ew & 65535
	iB = *(*int32)(unsafe.Add(a, uint32(B+el+-4+ey*12)))
	if iB == n {
		goto b9
	}
	ez = 1
	eA = (ex + ez) & bY
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(et+eA<<(uint(ez)%32)))))
	if eB == 0 {
		goto M
	}
	ew = eB
	ex = eA
	goto b8
N:
	if b2 == 0 {
		d = c
		goto b
	}
	iC = *(*int32)(unsafe.Add(a, _consts[29]))
	eC = b2
	eD = iC
	goto L
b2:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aQ)>>3))+uint32(_consts[30]))))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(em<<1)+uint32(_consts[31]))))
	bZ = em * 12
	C = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[32])))
	iu = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[33])))
	if uint32(iu) <= uint32(C) {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[32]))) = C + aR
	iv = 0
	iw = *(*int32)(unsafe.Add(a, _consts[34]))
	ix = 254
	*(*uint8)(unsafe.Add(a, uint32(iw+int32(uint32(C)>>4)))) = uint8(ix)
	if aR == iv {
		ad = C
		goto s
	}
	base.MemoryFill(m, B+C, int32(0), aR)
	ad = C
	goto s
ca:
	iy = Fn10019(m, aR, 0)
	a = m.M
	ad = iy
	goto s
b3:
	aS = ad
	goto b4
M:
	b2 = 0
	goto N
b9:
	b2 = ey
	goto N
bz:
	eG = -2147483648
	goto bA
bB:
	eH = 0
	goto bC
be:
	hj = float64(1)
	goto bf
aZ:
	if base.I32_wrap_i64(cT) != 195 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cT
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = hk
	iL = *(*int32)(unsafe.Add(a, uint32(eJ+base.I32_trunc_sat_f64_u(hk))))
	if iL != 6 {
		goto t
	}
	hC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hC
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = kK
	hD = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hC
	iM = Fn10130(m, b+320, b+304)
	a = m.M
	if iM == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_s(eK)
	goto n
a0:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(r)
	hl = base.F64_convert_i32_s(b4)
	if f != 195 {
		goto cb
	}
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = hl
	hy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hy
	hz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hz
	kF = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = kF
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hz
	kG = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kG
	Fn9060(m, b+608, b+352, b+336)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto d
	}
	goto n
cb:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = hl
	hA = 67
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hA
	hB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hB
	kH = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = kH
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hA
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hB
	kI = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = kI
	Fn9060(m, b+608, b+384, b+368)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto d
	}
	goto n
t:
	hE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hE
	goto n
aO:
	D = b5
	goto aP
aQ:
	cc = b6 + D
	if b6 < 4 {
		aX = D
		cd = 374761393
		goto cc
	}
	aW = D
	e3 = 374761393
cd:
	e4 = aW + 4
	iP = *(*int32)(unsafe.Add(a, uint32(aU+4+aW)))
	e5 = base.I32_rotl(iP*-1028477379+e3, int32(17)) * 668265263
	if aW+8 <= cc {
		aW = e4
		e3 = e5
		goto cd
	}
	aX = e4
	cd = e5
cc:
	if cc == aX {
		ce = cd
		goto ce
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(aU+aX)+4))
	e6 = -1
	ce = base.I32_rotl(iQ&int32(int64(e6<<(uint((cc-aX)<<3)%32))^int64(e6))*-1028477379+cd, int32(17)) * 668265263
ce:
	e7 = (int32(uint32(ce)>>15) ^ ce) * -2048144777
	e8 = (int32(uint32(e7)>>13) ^ e7) * -1028477379
	o = int32(uint32(e8)>>16) ^ e8
	goto D
aR:
	eO = eN + D
	eP = 0
	b7 = eP
	eQ = eP
	b8 = 374761393
	ae = D + 2
cf:
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(aU+ae+2))))
	eS = int32(int64(eR&255<<(uint(b7)%32)) | int64(eQ))
	eT = b7 + 8
	if eT != 32 {
		aV = eT
		b9 = eS
		af = b8
		goto cg
	}
	eU = 0
	aV = eU
	b9 = eU
	af = base.I32_rotl(eS*-1028477379+b8, int32(17)) * 668265263
cg:
	eV = int32(uint32(eR) >> 8)
	if eV == 0 {
		ca = aV
		cb = b9
		goto ch
	}
	eW = int32(int64(eV<<(uint(aV)%32)) | int64(b9))
	eX = aV + 8
	if eX == 32 {
		goto ci
	}
	ca = eX
	cb = eW
ch:
	if eO <= ae {
		goto cj
	}
	e0 = ca
	e1 = cb
	e2 = af
ck:
	b7 = e0
	eQ = e1
	b8 = e2
	ae = ae + 2
	goto cf
cj:
	if ca == 0 {
		ag = af
		goto q
	}
	ag = base.I32_rotl(cb*-1028477379+af, int32(17)) * 668265263
	goto q
ci:
	eY = base.I32_rotl(eW*-1028477379+af, int32(17)) * 668265263
	eZ = 0
	if ae < eO {
		e0 = eZ
		e1 = eZ
		e2 = eY
		goto ck
	}
	ag = eY
	goto q
O:
	if f6 != 0 {
		goto m
	}
	goto a
P:
	if base.F64_lt(R, float64(0)) != 0 {
		goto cl
	}
	f4 = 2147483647
cm:
	if base.F64_ne(R, R) != 0 {
		goto cn
	}
	f5 = f4
co:
	f6 = f5
	goto O
aS:
	if aT != 5 {
		goto cp
	}
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if fA == 0 {
		goto a
	}
	i9 = *(*int32)(unsafe.Add(a, _consts[29]))
	ja = *(*int32)(unsafe.Add(a, uint32(g+i9+aY*24)+8))
	a4 = ja + g + 17
	fB = fA
cq:
	jb = *(*int32)(unsafe.Add(a, uint32(a4+-5)))
	if jb != base.I32_trunc_sat_f64_u(l) {
		goto cr
	}
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if jc&255 == 5 {
		goto m
	}
cr:
	fC = fB + -1
	if fC == 0 {
		goto a
	}
	a4 = a4 + 12
	fB = fC
	goto cq
i:
	if F == 0 {
		goto a
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	R = base.F64_add(base.F64_div(base.F64_convert_i32_s(F-i8), float64(20)), float64(1))
	if base.F64_gt(R, float64(-2.147483649e+09)) == 0 {
		goto P
	}
	if base.F64_lt(R, float64(2.147483648e+09)) == 0 {
		goto P
	}
	f6 = base.I32_trunc_sat_f64_s(R)
	goto O
aT:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if fi&8 != 0 {
		goto cs
	}
	if cf < 1 {
		goto a
	}
	ai = ah
ct:
	cg = g + ai
	iU = *(*int32)(unsafe.Add(a, uint32(cg)))
	if iU != o {
		goto cu
	}
	fj = *(*int32)(unsafe.Add(a, uint32(cg+4)))
	if fj == base.I32_trunc_sat_f64_u(l) {
		F = ai
		goto i
	}
	hG = int64(*(*uint8)(unsafe.Add(a, uint32(cg+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(fj)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hG
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hG
	kN = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kO
	iV = Fn10130(m, b+32, b+16)
	a = m.M
	if iV != 0 {
		F = ai
		goto i
	}
cu:
	fk = ai + 20
	if fk < fc {
		ai = fk
		goto ct
	}
	goto a
aU:
	ff = fd
	goto aV
cs:
	if fi&32 == 0 {
		goto cv
	}
	kP = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kQ
	fl = b + 688
	iW = 0
	fm = *(*int32)(unsafe.Add(a, _consts[0]))
	j8 = *(*float64)(unsafe.Add(a, uint32(b+80)))
	a0 = fm + base.I32_trunc_sat_f64_u(j8)
	iX = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	ch = fm + iX
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+19)))
	a1 = ci & 31
	fn = *(*int32)(unsafe.Add(a, uint32(a0)))
	fo = int32(1) << (uint(ci) % 32)
	if fo < 16 {
		a2 = iW
		goto Q
	}
	if 15 < uint32(a1) {
		goto cw
	}
	at = base.F64_convert_i32_u(int32(5) << (uint(a1) % 32))
cx:
	if base.F64_gt(at, float64(-2.147483649e+09)) == 0 {
		goto R
	}
	if base.F64_lt(at, float64(2.147483648e+09)) == 0 {
		goto R
	}
	a2 = base.I32_trunc_sat_f64_s(at)
Q:
	cj = int32(int64(ch) + int64(int32(20)<<(uint(ci)%32)))
	if a2 == 0 {
		goto cy
	}
	base.MemoryFill(m, cj, int32(0), a2)
cy:
	if fn < 1 {
		goto cz
	}
	a3 = 0
cA:
	iZ = *(*int32)(unsafe.Add(a, uint32(ch+a3*20)))
	fp = iZ
cB:
	aj = fp & int32(int64(int32(2)<<(uint(a1)%32))+int64(int32(-1)))
	if fo < 32769 {
		goto cC
	}
	fq = 2
	fr = cj + int32(uint32(aj)>>(uint(fq)%32))*20 + aj<<(uint(fq)%32)&12
	i0 = *(*int32)(unsafe.Add(a, uint32(fr)))
	if i0 != 0 {
		goto S
	}
	fs = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(fr))) = fs
	ck = fs
cD:
	if ck != fn {
		a3 = ck
		goto cA
	}
cz:
	hH = 0
	*(*int64)(unsafe.Add(a, uint32(fl))) = hH
	*(*int64)(unsafe.Add(a, uint32(fl)+8)) = hH
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+4)))
	i3 = i2 & 223
	*(*uint8)(unsafe.Add(a, uint32(a0)+4)) = uint8(i3)
cv:
	fv = g + ah
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(fv)+19)))
	fw = int32(int64(fv) + int64(int32(20)<<(uint(cl)%32)))
	fx = o
cE:
	ak = fx & int32(int64(int32(2)<<(uint(cl)%32))+int64(int32(-1)))
	if int32(1)<<(uint(cl)%32) < 32769 {
		goto cF
	}
	fy = 2
	i4 = *(*int32)(unsafe.Add(a, uint32(fw+int32(uint32(ak)>>(uint(fy)%32))*20+ak<<(uint(fy)%32)&12)))
	cm = i4
cG:
	if cm == 0 {
		goto a
	}
	cn = ah + -20 + cm*20
	co = g + cn
	i6 = *(*int32)(unsafe.Add(a, uint32(co)))
	if i6 != o {
		goto cH
	}
	fz = *(*int32)(unsafe.Add(a, uint32(co)+4))
	if fz == base.I32_trunc_sat_f64_u(l) {
		F = cn
		goto i
	}
	hI = int64(*(*uint8)(unsafe.Add(a, uint32(co)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(fz)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hI
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hI
	kR = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kS
	i7 = Fn10130(m, b+64, b+48)
	a = m.M
	if i7 != 0 {
		F = cn
		goto i
	}
cH:
	fx = ak + 1
	goto cE
R:
	iY = Fn10005(m, at)
	a = m.M
	a2 = iY
	goto Q
cw:
	at = base.F64_convert_i32_s(int32(10) << (uint(a1) % 32))
	goto cx
cI:
	fu = a3 + 1
	*(*uint16)(unsafe.Add(a, uint32(ft))) = uint16(fu)
	ck = fu
	goto cD
S:
	fp = aj + 1
	goto cB
cC:
	ft = cj + aj>>3*20 + aj<<1&14
	i1 = int32(*(*uint16)(unsafe.Add(a, uint32(ft))))
	if i1 == 0 {
		goto cI
	}
	goto S
cF:
	i5 = int32(*(*uint16)(unsafe.Add(a, uint32(fw+ak>>3*20+ak<<1&14))))
	cm = i5
	goto cG
cp:
	if aY == 1 {
		goto a
	}
	fD = *(*int32)(unsafe.Add(a, _consts[29]))
	fE = aY * 24
	fF = fD + fE
	fG = g + fF
	G = int32(*(*uint16)(unsafe.Add(a, uint32(fG)+6)))
	if 11 < uint32(G) {
		goto cJ
	}
	if G == 0 {
		goto a
	}
	jd = *(*int32)(unsafe.Add(a, uint32(fG)+8))
	cp = g + jd + 8
	cq = 0
cK:
	je = *(*int32)(unsafe.Add(a, uint32(cp)))
	if je == o {
		goto cL
	}
	fH = cq + 1
	if G != fH {
		cp = cp + 12
		cq = fH
		goto cK
	}
	goto a
T:
	ho = float64(1)
	jp = *(*int32)(unsafe.Add(a, uint32(g+f1+fE)+8))
	f2 = g + jp + f0*12
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	if f3 == base.I32_trunc_sat_f64_u(l) {
		e = ho
		goto c
	}
	hJ = int64(*(*uint8)(unsafe.Add(a, uint32(f2+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(f3)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hJ
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hJ
	kT = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kU
	jq = Fn10130(m, b+112, b+96)
	a = m.M
	if jq == 0 {
		goto a
	}
	e = ho
	goto c
cL:
	f0 = cq + 1
	f1 = fD
	goto T
cJ:
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	cr = H + fF
	fI = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	a5 = 32
cM:
	a6 = a5 << 1
	if a5 < G<<1 {
		a5 = a6
		goto cM
	}
	cs = a5 + -1
	if fI != 0 {
		fQ = fI
		goto cN
	}
	if uint32(a6) < 8193 {
		goto cO
	}
	jf = Fn10019(m, a6, 0)
	a = m.M
	al = jf
u:
	fL = 2147483647
	if uint32(al) < uint32(fL) {
		goto cP
	}
	a8 = fL
cQ:
	if G < 1 {
		goto cR
	}
	cu = 0
cS:
	jl = *(*int32)(unsafe.Add(a, uint32(H+fJ+8+cu*12)))
	fM = jl
cT:
	fN = fM & cs
	fO = 1
	fP = H + a8 + fN<<(uint(fO)%32)
	jm = int32(*(*uint16)(unsafe.Add(a, uint32(fP))))
	if jm != 0 {
		fM = fN + fO
		goto cT
	}
	cv = cu + 1
	*(*uint16)(unsafe.Add(a, uint32(fP))) = uint16(cv)
	if cv < G {
		cu = cv
		goto cS
	}
cR:
	*(*int32)(unsafe.Add(a, uint32(cr)+12)) = a8
	fQ = a8
cN:
	fR = H + fQ
	fS = o & cs
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(fR+fS<<1))))
	if fT == 0 {
		goto U
	}
	fU = fT
	fV = fS
cU:
	fW = fU & 65535
	jn = *(*int32)(unsafe.Add(a, uint32(H+fJ+-4+fW*12)))
	if jn == o {
		goto cV
	}
	fX = 1
	fY = (fV + fX) & cs
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(fR+fY<<(uint(fX)%32)))))
	if fZ == 0 {
		goto U
	}
	fU = fZ
	fV = fY
	goto cU
V:
	if cw == 0 {
		goto a
	}
	jo = *(*int32)(unsafe.Add(a, _consts[29]))
	f0 = cw
	f1 = jo
	goto T
cO:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a6)>>3))+uint32(_consts[30]))))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(fK<<1)+uint32(_consts[31]))))
	ct = fK * 12
	I = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[32])))
	jg = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[33])))
	if uint32(jg) <= uint32(I) {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[32]))) = I + a7
	jh = 0
	ji = *(*int32)(unsafe.Add(a, _consts[34]))
	jj = 254
	*(*uint8)(unsafe.Add(a, uint32(ji+int32(uint32(I)>>4)))) = uint8(jj)
	if a7 == jh {
		al = I
		goto u
	}
	base.MemoryFill(m, H+I, int32(0), a7)
	al = I
	goto u
cW:
	jk = Fn10019(m, a7, 0)
	a = m.M
	al = jk
	goto u
cP:
	a8 = al
	goto cQ
U:
	cw = 0
	goto V
cV:
	cw = fW
	goto V
cl:
	f4 = -2147483648
	goto cm
cn:
	f5 = 0
	goto co
am:
	if ax != 5 {
		goto cX
	}
	gG = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if gG == 0 {
		goto e
	}
	jL = *(*int32)(unsafe.Add(a, _consts[29]))
	jM = *(*int32)(unsafe.Add(a, uint32(h+jL+bb*24)+8))
	bh = jM + h + 17
	gH = gG
cY:
	jN = *(*int32)(unsafe.Add(a, uint32(bh+-5)))
	if jN != base.I32_trunc_sat_f64_u(j) {
		goto cZ
	}
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if jO&255 == 5 {
		goto W
	}
cZ:
	gI = gH + -1
	if gI == 0 {
		goto e
	}
	bh = bh + 12
	gH = gI
	goto cY
h:
	if K == 0 {
		goto e
	}
	jK = *(*int32)(unsafe.Add(a, uint32(J)+12))
	S = base.F64_add(base.F64_div(base.F64_convert_i32_s(K-jK), float64(20)), float64(1))
	if base.F64_gt(S, float64(-2.147483649e+09)) == 0 {
		goto X
	}
	if base.F64_lt(S, float64(2.147483648e+09)) == 0 {
		goto X
	}
	q = base.I32_trunc_sat_f64_s(S)
	goto f
an:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if gl&8 != 0 {
		goto c0
	}
	if cA < 1 {
		goto e
	}
	ao = an
c1:
	cB = h + ao
	jw = *(*int32)(unsafe.Add(a, uint32(cB)))
	if jw != p {
		goto c2
	}
	gm = *(*int32)(unsafe.Add(a, uint32(cB+4)))
	if gm == base.I32_trunc_sat_f64_u(j) {
		K = ao
		goto h
	}
	hK = int64(*(*uint8)(unsafe.Add(a, uint32(cB+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(gm)
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hK
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hK
	kV = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kW
	jx = Fn10130(m, b+464, b+448)
	a = m.M
	if jx != 0 {
		K = ao
		goto h
	}
c2:
	gn = ao + 20
	if gn < gf {
		ao = gn
		goto c1
	}
	goto e
ao:
	gi = gg
	goto ap
c0:
	if gl&32 == 0 {
		goto c3
	}
	kX = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = kY
	gp = b + 688
	jy = 0
	gq = *(*int32)(unsafe.Add(a, _consts[0]))
	j9 = *(*float64)(unsafe.Add(a, uint32(b+512)))
	bd = gq + base.I32_trunc_sat_f64_u(j9)
	jz = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	cC = gq + jz
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+19)))
	be = cD & 31
	gr = *(*int32)(unsafe.Add(a, uint32(bd)))
	gs = int32(1) << (uint(cD) % 32)
	if gs < 16 {
		bf = jy
		goto Y
	}
	if 15 < uint32(be) {
		goto c4
	}
	au = base.F64_convert_i32_u(int32(5) << (uint(be) % 32))
c5:
	if base.F64_gt(au, float64(-2.147483649e+09)) == 0 {
		goto Z
	}
	if base.F64_lt(au, float64(2.147483648e+09)) == 0 {
		goto Z
	}
	bf = base.I32_trunc_sat_f64_s(au)
Y:
	cE = int32(int64(cC) + int64(int32(20)<<(uint(cD)%32)))
	if bf == 0 {
		goto c6
	}
	base.MemoryFill(m, cE, int32(0), bf)
c6:
	if gr < 1 {
		goto c7
	}
	bg = 0
c8:
	jB = *(*int32)(unsafe.Add(a, uint32(cC+bg*20)))
	gt = jB
c9:
	ap = gt & int32(int64(int32(2)<<(uint(be)%32))+int64(int32(-1)))
	if gs < 32769 {
		goto da
	}
	gu = 2
	gv = cE + int32(uint32(ap)>>(uint(gu)%32))*20 + ap<<(uint(gu)%32)&12
	jC = *(*int32)(unsafe.Add(a, uint32(gv)))
	if jC != 0 {
		goto aa
	}
	gw = bg + 1
	*(*int32)(unsafe.Add(a, uint32(gv))) = gw
	cF = gw
db:
	if cF != gr {
		bg = cF
		goto c8
	}
c7:
	hL = 0
	*(*int64)(unsafe.Add(a, uint32(gp))) = hL
	*(*int64)(unsafe.Add(a, uint32(gp)+8)) = hL
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+4)))
	jF = jE & 223
	*(*uint8)(unsafe.Add(a, uint32(bd)+4)) = uint8(jF)
c3:
	gz = h + an
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(gz)+19)))
	gA = int32(int64(gz) + int64(int32(20)<<(uint(cG)%32)))
	gB = p
dc:
	aq = gB & int32(int64(int32(2)<<(uint(cG)%32))+int64(int32(-1)))
	if int32(1)<<(uint(cG)%32) < 32769 {
		goto dd
	}
	gC = 2
	jG = *(*int32)(unsafe.Add(a, uint32(gA+int32(uint32(aq)>>(uint(gC)%32))*20+aq<<(uint(gC)%32)&12)))
	cH = jG
de:
	if cH == 0 {
		goto e
	}
	cI = an + -20 + cH*20
	cJ = h + cI
	jI = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if jI != p {
		goto df
	}
	gD = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	if gD == base.I32_trunc_sat_f64_u(j) {
		K = cI
		goto h
	}
	hM = int64(*(*uint8)(unsafe.Add(a, uint32(cJ)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(gD)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hM
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = k0
	jJ = Fn10130(m, b+496, b+480)
	a = m.M
	if jJ != 0 {
		K = cI
		goto h
	}
df:
	gB = aq + 1
	goto dc
Z:
	jA = Fn10005(m, au)
	a = m.M
	bf = jA
	goto Y
c4:
	au = base.F64_convert_i32_s(int32(10) << (uint(be) % 32))
	goto c5
dg:
	gy = bg + 1
	*(*uint16)(unsafe.Add(a, uint32(gx))) = uint16(gy)
	cF = gy
	goto db
aa:
	gt = ap + 1
	goto c9
da:
	gx = cE + ap>>3*20 + ap<<1&14
	jD = int32(*(*uint16)(unsafe.Add(a, uint32(gx))))
	if jD == 0 {
		goto dg
	}
	goto aa
dd:
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(gA+aq>>3*20+aq<<1&14))))
	cH = jH
	goto de
X:
	if base.F64_lt(S, float64(0)) != 0 {
		goto dh
	}
	gE = 2147483647
di:
	if base.F64_ne(S, S) != 0 {
		goto dj
	}
	gF = gE
dk:
	q = gF
	goto f
dh:
	gE = -2147483648
	goto di
dj:
	gF = 0
	goto dk
W:
	q = 1
	goto f
cX:
	if bb == 1 {
		goto e
	}
	gJ = 0
	gK = *(*int32)(unsafe.Add(a, _consts[29]))
	gL = bb * 24
	gM = gK + gL
	gN = h + gM
	L = int32(*(*uint16)(unsafe.Add(a, uint32(gN)+6)))
	if 11 < uint32(L) {
		goto dl
	}
	if L == 0 {
		q = gJ
		goto f
	}
	jP = *(*int32)(unsafe.Add(a, uint32(gN)+8))
	cK = h + jP + 8
	cL = 0
dm:
	jQ = *(*int32)(unsafe.Add(a, uint32(cK)))
	if jQ == p {
		goto dn
	}
	gO = cL + 1
	if L == gO {
		goto e
	}
	cK = cK + 12
	cL = gO
	goto dm
ab:
	j1 = *(*int32)(unsafe.Add(a, uint32(h+g8+gL)+8))
	g9 = h + j1 + g7*12
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	if ha == base.I32_trunc_sat_f64_u(j) {
		goto W
	}
	hN = int64(*(*uint8)(unsafe.Add(a, uint32(g9+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(ha)
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hN
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hN
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = k2
	j2 = Fn10130(m, b+544, b+528)
	a = m.M
	q = base.B2i32(j2 != 0)
	goto f
dn:
	g7 = cL + 1
	g8 = gK
	goto ab
dl:
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	cM = N + gM
	gP = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	gQ = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	bi = 32
do:
	bj = bi << 1
	if bi < L<<1 {
		bi = bj
		goto do
	}
	cN = bi + -1
	if gP != 0 {
		gX = gP
		goto dp
	}
	if uint32(bj) < 8193 {
		goto dq
	}
	jR = Fn10019(m, bj, 0)
	a = m.M
	ar = jR
v:
	gS = 2147483647
	if uint32(ar) < uint32(gS) {
		goto dr
	}
	bl = gS
ds:
	if L < 1 {
		goto dt
	}
	cP = 0
du:
	jX = *(*int32)(unsafe.Add(a, uint32(N+gQ+8+cP*12)))
	gT = jX
dv:
	gU = gT & cN
	gV = 1
	gW = N + bl + gU<<(uint(gV)%32)
	jY = int32(*(*uint16)(unsafe.Add(a, uint32(gW))))
	if jY != 0 {
		gT = gU + gV
		goto dv
	}
	cQ = cP + 1
	*(*uint16)(unsafe.Add(a, uint32(gW))) = uint16(cQ)
	if cQ < L {
		cP = cQ
		goto du
	}
dt:
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = bl
	gX = bl
dp:
	gY = N + gX
	gZ = p & cN
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(gY+gZ<<1))))
	if g0 == 0 {
		goto ac
	}
	g1 = g0
	g2 = gZ
dw:
	g3 = g1 & 65535
	jZ = *(*int32)(unsafe.Add(a, uint32(N+gQ+-4+g3*12)))
	if jZ == p {
		goto dx
	}
	g4 = 1
	g5 = (g2 + g4) & cN
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(gY+g5<<(uint(g4)%32)))))
	if g6 == 0 {
		goto ac
	}
	g1 = g6
	g2 = g5
	goto dw
ad:
	if cR == 0 {
		q = gJ
		goto f
	}
	j0 = *(*int32)(unsafe.Add(a, _consts[29]))
	g7 = cR
	g8 = j0
	goto ab
dq:
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bj)>>3))+uint32(_consts[30]))))
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(gR<<1)+uint32(_consts[31]))))
	cO = gR * 12
	O = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[32])))
	jS = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[33])))
	if uint32(jS) <= uint32(O) {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[32]))) = O + bk
	jT = 0
	jU = *(*int32)(unsafe.Add(a, _consts[34]))
	jV = 254
	*(*uint8)(unsafe.Add(a, uint32(jU+int32(uint32(O)>>4)))) = uint8(jV)
	if bk == jT {
		ar = O
		goto v
	}
	base.MemoryFill(m, N+O, int32(0), bk)
	ar = O
	goto v
dy:
	jW = Fn10019(m, bk, 0)
	a = m.M
	ar = jW
	goto v
dr:
	bl = ar
	goto ds
ac:
	cR = 0
	goto ad
dx:
	cR = g3
	goto ad
as:
	hp = float64(1)
	goto at
}
func Fn9360(m *base.Module) int32 {
	b := m.M
	var cs, a, e, ct, cu, cv, c, d, f, g, h, cw, cx, cy, cz, cA int32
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
	e = *(*int32)(unsafe.Add(b, _consts[35]))
	if e != 0 {
		i = e
		goto b
	}
	ct = 0
	cu = *(*int32)(unsafe.Add(b, _consts[0]))
	cv = int32(*(*uint8)(unsafe.Add(b, _consts[36])))
	c = Fn10049(m, cv, 7)
	b = m.M
	d = cu + c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = ct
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
	*(*int32)(unsafe.Add(b, _consts[35])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+3680)) = base.F64_convert_i32_u(c)
	j = 4677931594000891904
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
	Fn9338(m, a+3632, a+2192, a+2176, a+2160, cw)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	p = 4677932693512519680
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
	Fn9338(m, a+3632, a+2144, a+2128, a+2112, 0)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	t = 4677933793024147456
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
	Fn9338(m, a+3632, a+2096, a+2080, a+2064, 0)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	x = 4677934892535775232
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
	Fn9338(m, a+3632, a+2048, a+2032, a+2016, 0)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	B = 4677937091559030784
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
	Fn9338(m, a+3632, a+2000, a+1984, a+1968, 0)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	F = 4677939290582286336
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
	Fn9338(m, a+3632, a+1952, a+1936, a+1920, 0)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	J = 4677940390093914112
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
	Fn9338(m, a+3632, a+1904, a+1888, a+1872, 0)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	O = 4677942589117169664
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
	Fn9338(m, a+3632, a+1856, a+1840, a+1824, 0)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	S = 4677944788140425216
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = S
	T = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = T
	U = 4680858493954031616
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
	Fn9338(m, a+3632, a+1808, a+1792, a+1776, 10)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	W = 4677945887652052992
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = W
	X = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = X
	Y = 4680863991512170496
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
	Fn9338(m, a+3632, a+1760, a+1744, a+1728, 10)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	aa = 4677946987163680768
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = aa
	ab = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = ab
	ac = 4680862342244728832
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
	Fn9338(m, a+3632, a+1712, a+1696, a+1680, 10)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	ae = 4677948086675308544
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = ae
	af = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = af
	ag = 4680862892000542720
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
	Fn9338(m, a+3632, a+1664, a+1648, a+1632, 10)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	ai = 4677950285698564096
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = ai
	aj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = aj
	ak = 4680859043709845504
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
	Fn9338(m, a+3632, a+1616, a+1600, a+1584, 10)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	am = 4677952484721819648
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = am
	an = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = an
	ao = 4680863441756356608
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
	Fn9338(m, a+3632, a+1568, a+1552, a+1536, 10)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aq = 4677954683745075200
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = aq
	ar = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = ar
	as = 4680868939314495488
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
	Fn9338(m, a+3632, a+1520, a+1504, a+1488, 10)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	au = 4677955783256702976
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = au
	av = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = av
	aw = 4680855745174962176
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
	Fn9338(m, a+3632, a+1472, a+1456, a+1440, 10)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	ay = 4677956882768330752
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = ay
	az = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = az
	aA = 4680867839802867712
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
	Fn9338(m, a+3632, a+1424, a+1408, a+1392, 10)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aC = 4677957982279958528
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = aC
	aD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = aD
	aE = 4680857394442403840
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
	Fn9338(m, a+3632, a+1376, a+1360, a+1344, 10)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	aG = 4677959081791586304
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = aG
	aH = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = aH
	aI = 4680870038826123264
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
	Fn9338(m, a+3632, a+1328, a+1312, a+1296, 10)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aK = 4677960181303214080
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = aK
	aL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = aL
	aM = 4680868389558681600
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
	Fn9338(m, a+3632, a+1280, a+1264, a+1248, 10)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	aO = 4677961280814841856
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = aO
	aP = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = aP
	aQ = 4680857944198217728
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
	Fn9338(m, a+3632, a+1232, a+1216, a+1200, 10)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	aS = 4677962380326469632
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = aS
	aT = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = aT
	aU = 4680870588581937152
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
	Fn9338(m, a+3632, a+1184, a+1168, a+1152, 10)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	aW = 4677963479838097408
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = aW
	aX = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = aX
	aY = 4680853546151706624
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
	Fn9338(m, a+3632, a+1136, a+1120, a+1104, 10)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	a0 = 4677965678861352960
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = a0
	a1 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = a1
	a2 = 4680852446640078848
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
	Fn9338(m, a+3632, a+1088, a+1072, a+1056, 10)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	a4 = 4677967877884608512
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = a4
	a5 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = a5
	a6 = 4680855195419148288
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
	Fn9338(m, a+3632, a+1040, a+1024, a+1008, 10)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	a8 = 4677970076907864064
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = a8
	a9 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = a9
	ba = 4680852996395892736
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
	Fn9338(m, a+3632, a+992, a+976, a+960, 10)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	bc = 4677971176419491840
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = bc
	bd = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = bd
	be = 4680851896884264960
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
	Fn9338(m, a+3632, a+944, a+928, a+912, 10)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bg = 4677972275931119616
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = bg
	bh = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = bh
	bi = 4680854095907520512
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
	Fn9338(m, a+3632, a+896, a+880, a+864, 10)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bk = 4677973375442747392
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = bk
	bl = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = bl
	bm = 4680854645663334400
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
	Fn9338(m, a+3632, a+848, a+832, a+816, 10)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bo = 4677975574466002944
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = bo
	bp = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = bp
	bq = 4680865640779612160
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
	Fn9338(m, a+3632, a+800, a+784, a+768, 10)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	bs = 4677976673977630720
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = bs
	bt = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = bt
	bu = 4680851347128451072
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
	Fn9338(m, a+3632, a+752, a+736, a+720, 10)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bw = 4677977773489258496
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = bw
	bx = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = bx
	by = 4680860143221473280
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
	Fn9338(m, a+3632, a+704, a+688, a+672, 10)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	bA = 4677979972512514048
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = bA
	bB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = bB
	bC = 4680856294930776064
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
	Fn9338(m, a+3632, a+656, a+640, a+624, 10)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bE = 4677981072024141824
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = bE
	bF = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = bF
	bG = 4680866740291239936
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
	Fn9338(m, a+3632, a+608, a+592, a+576, 10)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	bI = 4677983271047397376
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = bI
	bJ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = bJ
	bK = 4680871138337751040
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
	Fn9338(m, a+3632, a+560, a+544, a+528, 10)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bM = 4677985470070652928
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = bM
	bN = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = bN
	bO = 4680867290047053824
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
	Fn9338(m, a+3632, a+512, a+496, a+480, 10)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	bQ = 4677986569582280704
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = bQ
	bR = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = bR
	bS = 4680856844686589952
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
	Fn9338(m, a+3632, a+464, a+448, a+432, 10)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bU = 4677988768605536256
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = bU
	bV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = bV
	bW = 4680860692977287168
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
	Fn9338(m, a+3632, a+416, a+400, a+384, 10)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bY = 4677990967628791808
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = bY
	bZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = bZ
	b0 = 4680859593465659392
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
	Fn9338(m, a+3632, a+368, a+352, a+336, 10)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	b2 = 4677993166652047360
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = b2
	b3 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = b3
	b4 = 4680861792488914944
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
	Fn9338(m, a+3632, a+320, a+304, a+288, 10)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	b6 = 4677994266163675136
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = b6
	b7 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = b7
	b8 = 4680866190535426048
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
	Fn9338(m, a+3632, a+272, a+256, a+240, 10)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	ca = 4677996465186930688
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = ca
	cb = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = cb
	cc = 4680861242733101056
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
	Fn9338(m, a+3632, a+224, a+208, a+192, 10)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	ce = 4678006360791580672
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = ce
	cf = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = cf
	cg = 4680869489070309376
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
	Fn9338(m, a+3632, a+176, a+160, a+144, 10)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	ci = 4678008559814836224
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = ci
	cj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = cj
	ck = 4680864541267984384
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
	Fn9338(m, a+3632, a+128, a+112, a+96, 10)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	cm = 4678009659326464000
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = cm
	cn = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = cn
	co = 4680865091023798272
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
	Fn9338(m, a+3632, a+80, a+64, a+48, 10)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	cq = 4678010758838091776
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = cq
	cr = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = cr
	*(*int64)(unsafe.Add(b, uint32(a))) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cr
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = eK
	eL = *(*int64)(unsafe.Add(b, _consts[37]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = eL
	eM = *(*int64)(unsafe.Add(b, _consts[38]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = eM
	Fn9338(m, a+3632, a+32, a+16, a, 2)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(b, _consts[35]))
	i = dh
b:
	m.G0 = a + 3696
	return i
c:
	h = f
	goto d
a:
	return 0
}
func Fn10567(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	c = *(*int32)(unsafe.Add(a, uint32(b+base.I32_wrap_i64(l1))+4))
	Fn1138(m, l0, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
