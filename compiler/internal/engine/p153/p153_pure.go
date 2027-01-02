package p153

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p152"
	"unsafe"
)

func Fn251(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var bm, a, bn, bo, H, e, d, l, bp, n, w, bq, I, J, K, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, o int32
	var bH, L, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, N, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, b1, O, g, P, b2, b3, b4, b5, b6, i int32
	var Q, b7, b8, b9, ca, cb, cc, cd, ce, cf, R, cg, ch, ci, cj, ck int32
	var S, T, h, U, cl, cm, cn, p, co, cp, V, cq, cr, f int32
	var c, W, cs, ct, cu, X, Y, Z, cv, cw, aa, cx, cy, ab, cz, cA int64
	var cB, ac, ad, cC, cD, cE, cF, cG, cH, ae, af, cI, cJ, cK, cL, ag int64
	var cM, ah, ai, j, cN, q, cO, aj, cP, cQ, ak, al, r, cR, cS, cT int64
	var cU, cV, am, cW, cX, cY, an, ao, cZ, c0, c1, c2, s, ap, aq, c3 int64
	var c4, ar, as, at, au, c5, x, y, av, c6, aw, ax, z, ay, c7, c8 int64
	var az, aA, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm int64
	var dn, aB, aC, aD, do, dp, dq, dr, aE, aF, ds, dt, aG, du, dv, dw int64
	var dx, dy, dz, dA, aH, aI, t, aJ, aK, aL, dB, dC, dD, dE, dF, dG int64
	var dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, aM, aN, u int64
	var aO, dU, dV, dW, dX, dY, dZ, d0, d1, aP, d2, d3, d4, aQ, aR, d5 int64
	var d6, aS, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, aT int64
	var aU, A, ek, el, aV, aW, aX, em, en, eo, ep, eq, er, v, es, aY int64
	var et, aZ, a0, B, a1, eu, ev, a2, a3, a4, ew, ex, ey, ez, eA, eB int64
	var eC, eD, eE, eF, eG, eH, eI, eJ, eK, a5, a6, a7, eL, eM, eN, a8 int64
	var eO, eP, eQ, eR, eS, a9, eT, eU, eV, eW, ba, eX, eY, eZ, bb, e0 int64
	var e1, e2, e3, e4 int64
	var bc, k, e5, bd, e6, be, bf, e7, e8, e9, C, D, bg, bh, fa, fb float64
	var E, fc, F, fd, fe, ff, fg, fh, fi, G, bi, bj, fj, fk, fl, fm float64
	var fn, bk, fo, bl, fp, fq, fr float64
	bm = m.G0
	a = bm - 4080
	m.G0 = a
	if 33030144 <= uint32(a+2016) {
		goto e
	}
	bn = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(bn-(a+2016)) < 131073 {
		goto e
	}
	Fn8678(m, a+2016)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
e:
	c = 0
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
	H = 0
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	bc = *(*float64)(unsafe.Add(b, uint32(d)+72))
	W = int64(*(*uint8)(unsafe.Add(b, uint32(d)+80)))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = W
	*(*float64)(unsafe.Add(b, uint32(a)+1952)) = bc
	if W == 7 {
		goto s
	}
	l = H
t:
	if l == 0 {
		n = H
		goto u
	}
	bp = int32(*(*uint16)(unsafe.Add(b, uint32(e+l)+6)))
	n = bp
u:
	k = base.F64_convert_i32_u(l1)
	if n == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(b, uint32(e+n<<2&28)+uint32(_consts[2])))
	if int32(uint32(w)>>16) != n {
		goto f
	}
	bq = *(*int32)(unsafe.Add(b, uint32(e+l)+12))
	I = e + bq
	J = w & 65535
	K = J << 3
	cs = int64(*(*uint8)(unsafe.Add(b, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = cs
	e5 = *(*float64)(unsafe.Add(b, uint32(I+K+w&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+4064)) = e5
v:
	X = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = X
	bs = Fn10129(m, a+1104, 726680, 13)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1968)) = k
	if bs != 0 {
		goto w
	}
	bd = float64(726720)
x:
	*(*float64)(unsafe.Add(b, uint32(a)+1920)) = bd
	Z = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	e6 = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+1952)) = e6
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = 195
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = Z
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = cw
	Fn10157(m, a+1936, a+1088, 726640, 5800776)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	if 1 < uint64(aa+-1) {
		goto y
	}
	be = *(*float64)(unsafe.Add(b, uint32(a)+1936))
	bf = float64(0)
	if base.F64_gt(be, bf)|base.F64_lt(be, bf) == 1 {
		goto g
	}
h:
	aQ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = aQ
	aR = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = aR
	d5 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = d6
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aQ
	Fn9878(m, a+1344, a+384, a+368)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(b, uint32(d)+24))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = base.I64_extend_i32_u(i)
	*(*float64)(unsafe.Add(b, uint32(a)+4064)) = G
	bi = *(*float64)(unsafe.Add(b, uint32(a)+1344))
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	if aS != 1 {
		goto z
	}
	if i != 1 {
		goto c
	}
	if base.F64_eq(bi, G) != 0 {
		goto d
	}
c:
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = 4682414302907334656
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	if ef&4294967167 != 67 {
		goto A
	}
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = eh
B:
	aT = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = aU
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = 0
	ek = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = el
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = A
	aV = 4683504468686274560
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = A
	Fn10143(m, a+1696, 5, a+1232)
	b = m.M
	aW = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = aW
	aX = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = aX
	em = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = em
	en = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = en
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aW
	Fn9878(m, a+1968, a+240, a+224)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ep
	Fn10157(m, a+1952, a+208, 725912, 5801640)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = er
	Fn10157(m, a+4064, a+192, 111736, 5801712)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = v
	es = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = es
	if v == 0 {
		goto i
	}
	bj = *(*float64)(unsafe.Add(b, uint32(a)+1936))
	if v != 7 {
		goto C
	}
	if base.I32_trunc_sat_f64_u(bj) == 0 {
		goto i
	}
C:
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = v
	*(*float64)(unsafe.Add(b, uint32(a)+1920)) = bj
D:
	eN = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = eN
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = a8
	eO = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	if eO != 1 {
		goto j
	}
	if a8 != 1 {
		goto j
	}
	fm = *(*float64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = 1
	fn = *(*float64)(unsafe.Add(b, uint32(a)+1696))
	bk = base.F64_add(fm, fn)
	*(*float64)(unsafe.Add(b, uint32(a)+1952)) = bk
	S = 1
	bl = bk
E:
	T = 2
	Fn9120(m, a+4064, T)
	b = m.M
	eU = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = eV
	fp = *(*float64)(unsafe.Add(b, uint32(a)+1936))
	h = e + base.I32_trunc_sat_f64_u(fp)
	fq = *(*float64)(unsafe.Add(b, uint32(a)+1968))
	*(*float64)(unsafe.Add(b, uint32(h)+24)) = fq
	eW = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*uint8)(unsafe.Add(b, uint32(h)+16)) = uint8(eW)
	*(*uint8)(unsafe.Add(b, uint32(h)+17)) = uint8(S)
	*(*float64)(unsafe.Add(b, uint32(h)+32)) = bl
	*(*uint16)(unsafe.Add(b, uint32(h))) = uint16(T)
	U = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[3])))
	if U != 0 {
		goto F
	}
	cl = Fn10115(m, 837584)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1136)) = base.F64_convert_i32_u(cl)
	ba = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ba
	eX = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a))) = eZ
	Fn9394(m, a+4064, a+16, 2533128, a)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	f = a + 1936
b:
	e3 = *(*int64)(unsafe.Add(b, uint32(f)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(f)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = e4
	m.G0 = a + 4080
	return
a:
	return
s:
	l = base.I32_trunc_sat_f64_u(bc)
	goto t
f:
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = cu
	Fn9162(m, a+4064, a+1120, 149488, 5800704)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto v
w:
	bd = float64(726704)
	goto x
g:
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1920)) = k
	ab = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	e7 = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+1904)) = e7
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ab
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = cz
	Fn10157(m, a+1888, a+1056, 726640, 5800848)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = cB
	Fn10157(m, a+1872, a+1040, 682296, 5800920)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ac = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = ac
	ad = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = ad
	cC = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = cD
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = ac
	Fn9878(m, a+1856, a+1024, a+1008)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = cH
	Fn9900(m, a+2000, a+992, a+976)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	if ae == 0 {
		goto G
	}
	if ae != 7 {
		goto k
	}
	e8 = *(*float64)(unsafe.Add(b, uint32(a)+2000))
	if base.I32_trunc_sat_f64_u(e8) != 0 {
		goto k
	}
G:
	af = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = af
H:
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1920)) = k
	ag = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	e9 = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+1904)) = e9
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ag
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cM
	Fn10157(m, a+4064, a+944, 726640, 5801064)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = ah
	Fn10157(m, a+4064, a+928, 521488, 5801136)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = j
	cN = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = cN
	if j == 0 {
		goto I
	}
	C = *(*float64)(unsafe.Add(b, uint32(a)+1872))
	if j != 7 {
		q = j
		D = C
		goto l
	}
	if base.I32_trunc_sat_f64_u(C) != 0 {
		q = j
		D = C
		goto l
	}
I:
	bC = 0
	bD = *(*int32)(unsafe.Add(b, _consts[4]))
	bE = Fn10113(m, bD+6846, bC)
	b = m.M
	q = 6
	D = base.F64_convert_i32_u(bE)
l:
	*(*float64)(unsafe.Add(b, uint32(a)+1856)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = q
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = cO
	aj = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	if 1 < uint64(aj+-1) {
		goto J
	}
	bg = *(*float64)(unsafe.Add(b, uint32(a)+1840))
	bh = float64(0)
	if base.F64_gt(bg, bh)|base.F64_lt(bg, bh) == 1 {
		goto m
	}
n:
	an = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = an
	ao = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = ao
	cZ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = c0
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = an
	Fn9878(m, a+1920, a+816, a+800)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = c2
	Fn10157(m, a+1904, a+784, 837488, 5801208)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	if s == 0 {
		goto o
	}
	E = *(*float64)(unsafe.Add(b, uint32(a)+1904))
	if s != 7 {
		goto K
	}
	if base.I32_trunc_sat_f64_u(E) == 0 {
		goto o
	}
K:
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = s
	*(*float64)(unsafe.Add(b, uint32(a)+1888)) = E
	y = s
	F = E
L:
	if y != 7 {
		goto M
	}
	if base.I32_trunc_sat_f64_u(F) == 0 {
		goto p
	}
M:
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = y
	*(*float64)(unsafe.Add(b, uint32(a)+1872)) = F
N:
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = dr
	aE = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = aE
	aF = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = aF
	ds = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = dt
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aF
	Fn9878(m, a+4064, a+576, a+560)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = aG
	du = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = du
	if base.I32_wrap_i64(aG) == 0 {
		goto O
	}
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = dy
	Fn9166(m, a+4064, a+544, 837488, a+528, 5801568, 1)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = dA
	aH = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = aI
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = t
	aJ = 4694489826798338048
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = aJ
	aK = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aJ
	Fn9870(m, a+4064, a+512, a+496, a+480)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = aL
	dB = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = dB
	if aL&4294967167 != 67 {
		goto P
	}
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = dD
Q:
	dG = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	if dI&4294967167 != 67 {
		goto R
	}
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = dK
S:
	dN = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	if dP&4294967167 != 67 {
		goto T
	}
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = dR
U:
	aM = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = aN
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = u
	aO = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = aO
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = dV
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = 4695441316673224704
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = dX
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = 4683504468686274560
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = aO
	Fn10143(m, a+4064, 7, a+1376)
	b = m.M
	dY = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = dZ
	O = 2
	Fn9120(m, a+1760, O)
	b = m.M
	fg = *(*float64)(unsafe.Add(b, uint32(a)+1760))
	g = e + base.I32_trunc_sat_f64_u(fg)
	fh = *(*float64)(unsafe.Add(b, uint32(a)+1920))
	*(*float64)(unsafe.Add(b, uint32(g)+24)) = fh
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*uint8)(unsafe.Add(b, uint32(g)+16)) = uint8(d0)
	fi = *(*float64)(unsafe.Add(b, uint32(a)+1824))
	*(*float64)(unsafe.Add(b, uint32(g)+32)) = fi
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*uint8)(unsafe.Add(b, uint32(g)+17)) = uint8(d1)
	*(*uint16)(unsafe.Add(b, uint32(g))) = uint16(O)
	P = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[5])))
	if P != 0 {
		goto V
	}
	b2 = Fn10115(m, 837512)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1360)) = base.F64_convert_i32_u(b2)
	aP = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aP
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = d4
	Fn9394(m, a+4064, a+416, 2532984, a+400)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	f = a + 1760
	goto b
y:
	if aa == 0 {
		goto h
	}
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = cy
	bu = Fn10003(m, a+1072)
	b = m.M
	if bu == 0 {
		goto h
	}
	goto g
k:
	cI = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = cJ
	Fn10157(m, a+1824, a+960, 111736, 5800992)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = cL
	goto H
m:
	ak = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = al
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = r
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cS
	Fn9870(m, a+1904, a+896, a+880, a+864)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Fn9120(m, a+4064, 2)
	b = m.M
	cT = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = cU
	fa = *(*float64)(unsafe.Add(b, uint32(a)+1888))
	o = e + base.I32_trunc_sat_f64_u(fa)
	fb = *(*float64)(unsafe.Add(b, uint32(a)+1904))
	*(*float64)(unsafe.Add(b, uint32(o)+24)) = fb
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*uint8)(unsafe.Add(b, uint32(o)+16)) = uint8(cV)
	bH = 1
	*(*uint16)(unsafe.Add(b, uint32(o))) = uint16(bH)
	L = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[6])))
	if L != 0 {
		goto W
	}
	bI = Fn10115(m, 837464)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1632)) = base.F64_convert_i32_u(bI)
	am = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = am
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = cY
	Fn9394(m, a+4064, a+848, 2532912, a+832)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	f = a + 1888
	goto b
J:
	if aj == 0 {
		goto n
	}
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = cQ
	bF = Fn10003(m, a+912)
	b = m.M
	if bF == 0 {
		goto n
	}
	goto m
W:
	*(*uint16)(unsafe.Add(b, uint32(o)+6)) = uint16(L)
	f = a + 1888
	goto b
O:
	Fn10017(m, 42, 96824)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn10017(m, 42, 96824)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*float64)(unsafe.Add(b, uint32(a)+1856)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = 37
	fd = *(*float64)(unsafe.Add(b, uint32(d)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+1776)) = fd
	av = int64(*(*uint8)(unsafe.Add(b, uint32(d)+80)))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = av
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = c6
	Fn10157(m, a+4064, a+704, 835480, 5801424)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aw
	Fn9067(m, a+4064, a+688)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = z
	ay = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = ay
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = c8
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = z
	if base.I32_wrap_i64(z) != 4 {
		goto Y
	}
	az = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = az
	aA = 4683343939988619264
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = az
	Fn9085(m, a+1728, a+672)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	N = base.B2i32(c9 == 1)
Z:
	da = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	if da != 1 {
		goto q
	}
	if N == 0 {
		goto q
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = 1
	fe = *(*float64)(unsafe.Add(b, uint32(a)+1744))
	ff = *(*float64)(unsafe.Add(b, uint32(a)+1728))
	*(*float64)(unsafe.Add(b, uint32(a)+1712)) = base.F64_add(fe, ff)
aa:
	bT = *(*int32)(unsafe.Add(b, uint32(a)+1768))
	if bT == 0 {
		goto X
	}
	df = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = di
	Fn9166(m, a+4064, a+624, 835480, a+608, 5801496, 1)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	if dj&4294967167 != 67 {
		goto ab
	}
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = dl
ac:
	aB = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = aC
	aD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = 4694482748692234240
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = 0
	Fn10143(m, a+4064, 3, a+1536)
	b = m.M
	do = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = dp
	goto N
o:
	ap = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = ap
	aq = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = aq
	c3 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = c4
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aq
	Fn9878(m, a+4064, a+768, a+752)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ar
	Fn10157(m, a+4064, a+736, 725912, 5801280)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = at
	Fn10157(m, a+1840, a+720, 111736, 5801352)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = c5
	x = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = x
	if x == 0 {
		goto p
	}
	fc = *(*float64)(unsafe.Add(b, uint32(a)+1888))
	y = x
	F = fc
	goto L
Y:
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = 4607182418800017408
	N = 1
	goto Z
q:
	db = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = de
	Fn9558(m, a+1712, a+656, a+640)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto aa
ab:
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = dn
	Fn9072(m, a+4064, a+592)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto ac
P:
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = dF
	Fn9072(m, a+4064, a+464)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto Q
R:
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = dM
	Fn9072(m, a+4064, a+448)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto S
T:
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dT
	Fn9072(m, a+4064, a+432)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto U
V:
	*(*uint16)(unsafe.Add(b, uint32(g)+6)) = uint16(P)
	f = a + 1760
	goto b
d:
	Fn9120(m, a+1952, 2)
	b = m.M
	fr = *(*float64)(unsafe.Add(b, uint32(a)+1952))
	p = e + base.I32_trunc_sat_f64_u(fr)
	co = 195
	*(*uint8)(unsafe.Add(b, uint32(p)+16)) = uint8(co)
	*(*int64)(unsafe.Add(b, uint32(p)+24)) = 4682414302907334656
	cp = 1
	*(*uint16)(unsafe.Add(b, uint32(p))) = uint16(cp)
	V = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[7])))
	if V != 0 {
		goto ad
	}
	cq = Fn10115(m, 837544)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = base.F64_convert_i32_u(cq)
	bb = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bb
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = e2
	Fn9394(m, a+4064, a+288, 2533056, a+272)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	f = a + 1952
	goto b
z:
	Q = base.I32_wrap_i64(aS)
	if Q&-129 != 67 {
		goto ae
	}
	if i&127 == 67 {
		goto af
	}
ae:
	if Q != i {
		goto c
	}
	if i != 4 {
		goto ag
	}
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ea
	b7 = Fn10146(m, a+352, a+336)
	b = m.M
	if b7 == 0 {
		goto d
	}
	goto c
ag:
	if base.I32_trunc_sat_f64_u(bi) == base.I32_trunc_sat_f64_u(G) {
		goto d
	}
	goto c
af:
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ee
	b8 = Fn10130(m, a+320, a+304)
	b = m.M
	if b8 == 0 {
		goto c
	}
	goto d
A:
	ei = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ej
	Fn9072(m, a+4064, a+256)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto B
ah:
	Fn10017(m, 42, 96824)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*float64)(unsafe.Add(b, uint32(a)+1904)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = 37
	fj = *(*float64)(unsafe.Add(b, uint32(d)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+1680)) = fj
	aY = int64(*(*uint8)(unsafe.Add(b, uint32(d)+80)))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aY
	et = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = et
	Fn10157(m, a+4064, a+176, 835480, 5801784)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aZ
	Fn9067(m, a+4064, a+160)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = B
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = a1
	eu = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = ev
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = B
	if base.I32_wrap_i64(B) != 4 {
		goto ai
	}
	a2 = 4683343939988619264
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = a2
	a3 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = a3
	Fn9085(m, a+4064, a+144)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = a4
	ew = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = ew
	R = base.B2i32(a4 == 1)
aj:
	ex = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	if ex != 1 {
		goto r
	}
	if R == 0 {
		goto r
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = 1
	fk = *(*float64)(unsafe.Add(b, uint32(a)+1840))
	fl = *(*float64)(unsafe.Add(b, uint32(a)+1824))
	*(*float64)(unsafe.Add(b, uint32(a)+1760)) = base.F64_add(fk, fl)
ak:
	ch = *(*int32)(unsafe.Add(b, uint32(a)+1864))
	if ch == 0 {
		goto ah
	}
	eC = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = eF
	Fn9166(m, a+1744, a+96, 835480, a+80, 5801856, 1)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	if eG&4294967167 != 67 {
		goto al
	}
	eH = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = eI
am:
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = a6
	a7 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = 4695441866429038592
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = 0
	Fn10143(m, a+4064, 3, a+1152)
	b = m.M
	eL = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = eM
	goto D
ai:
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = 4607182418800017408
	R = 1
	goto aj
r:
	ey = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = eB
	Fn9558(m, a+1760, a+128, a+112)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto ak
al:
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = eK
	Fn9072(m, a+4064, a+64)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto am
j:
	eP = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = eS
	Fn9558(m, a+4064, a+48, a+32)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = a9
	eT = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = eT
	fo = *(*float64)(unsafe.Add(b, uint32(a)+1952))
	S = base.I32_wrap_i64(a9)
	bl = fo
	goto E
F:
	*(*uint16)(unsafe.Add(b, uint32(h)+6)) = uint16(U)
	f = a + 1936
	goto b
ad:
	*(*uint16)(unsafe.Add(b, uint32(p)+6)) = uint16(V)
	f = a + 1952
	goto b
}
func Fn2893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bg, b, bh, bi, bj, e, z, h, g, bk, f, c, bl, bm, bn, A int32
	var bo, bp, bq, B, br, bs, C, bt, bu, bv, D, bw, bx, by, E, bz int32
	var bA, bB, F, bC, bD, G, bE, H, j, bF, k, t, bG, I, J, K int32
	var bH, bI, L, bJ, bK, N, bL, bM, bN, O, bO, bP, P, bQ, bR, Q int32
	var bS, R, l, bT, n, u, bU, S, T, U, bV, bW, V, bX, bY, bZ int32
	var b0, b1, b2, b3, b4, v, b5, b6, b7, W, b8, b9, X, ca, cb, cc int32
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, Y int32
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, w, cC, cD, cE, cF, cG int32
	var cH, cI, cJ, x, cK, cL, cM, cN int32
	var d, Z, aa, cO, cP, ab, cQ, cR, ac, ad, cS, cT, ae, af, cU, cV int64
	var ag, ah, cW, cX, ai, aj, cY, cZ, ak, c0, c1, c2, c3, al, c4, c5 int64
	var am, c6, c7, o, c8, an, c9, da, ao, db, dc, dd, de, ap, aq, df int64
	var dg, ar, dh, di, dj, dk, as, dl, dm, at, au, dn, do, av, aw, dp int64
	var dq, ax, dr, ds, dt, du, ay, dv, dw, az, dx, dy, aA, aB, dz, dA int64
	var i, aC, dB, dC, aD, aE, dD, dE, dF, dG, p, dH, dI, dJ, dK, dL int64
	var dM, dN, dO, aF, dP, dQ, aG, aH, dR, dS, dT, dU, dV, dW, aI, aJ int64
	var aK, aL, dX, dY, dZ, d0, d1, d2, aM, aN, d3, d4, d5, d6, d7, d8 int64
	var d9, ea, eb, ec, aO, ed, ee, aP, ef, eg, eh, ei, ej, ek, el, em int64
	var en, eo, ep, eq, er, es, et, eu, ev, ew, aQ, aR, ex, ey, ez, eA int64
	var q, eB, eC, eD, eE, eF, eG, eH, eI, aS, eJ, eK, aT, aU, eL, eM int64
	var eN, eO, eP, eQ, aV, aW, aX, aY, eR, eS, eT, eU, eV, eW, eX, eY int64
	var eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe int64
	var ff, fg, aZ, a0, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, a1, fr int64
	var fs, a2, a3, ft, fu, a4, fv, fw, a5, r, fx, fy, fz, fA, fB, fC int64
	var fD, fE, s, fF, fG, fH, fI, fJ, fK, fL, fM int64
	var fN, fO, fP, fQ, fR, fS, a6, a7, fT, fU, fV, fW, a8, fX, fY, a9 float64
	var ba, bb, bc, y, bd, be, bf float64
	bg = m.G0
	b = bg - 4224
	m.G0 = b
	if 33030144 <= uint32(b+2176) {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bh-(b+2176)) < 131073 {
		goto j
	}
	Fn8678(m, b+2176)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
j:
	d = 0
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
	bj = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	z = 3
	h = Fn10114(m, bj, z)
	a = m.M
	g = e + h
	fN = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = fN
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(Z)
	if uint32(base.I32_wrap_i64(Z)) < uint32(z) {
		goto z
	}
	Fn10056(m, h)
	a = m.M
z:
	fO = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = fO
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(aa)
	if uint32(base.I32_wrap_i64(aa)) < 3 {
		goto A
	}
	Fn10056(m, h)
	a = m.M
A:
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cP
	Fn10157(m, b+2160, b+1648, 97528, 3103368)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+2168))
	if f|128 != 195 {
		goto b
	}
	fP = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	c = e + base.I32_trunc_sat_f64_u(fP)
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	switch bl + -10 {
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
	case 7:
		goto I
	default:
	case 10:
		goto J
	case 13:
		goto K
	case 14:
		goto L
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
c:
	m.G0 = b + 4224
	return
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
e:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fM
	goto c
k:
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fK
	goto e
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = s
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = s
	Fn9051(m, b+2048, b+528, b+512, b+496)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto k
g:
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fE
	goto c
l:
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fC
	goto g
h:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = r
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = r
	Fn9051(m, b+2048, b+1152, b+1136, b+1120)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto l
m:
	Fn10017(m, 42, 97192)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = a4
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fw
	a5 = 4681885987570188288
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a4
	cK = Fn10130(m, b+48, b+32)
	a = m.M
	if cK != 0 {
		goto d
	}
	goto b
n:
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(a3+-1) {
		goto N
	}
	be = *(*float64)(unsafe.Add(a, uint32(l3)))
	bf = float64(0)
	x = base.F64_gt(be, bf) | base.F64_lt(be, bf) ^ 1
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(x)
	goto c
O:
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = a1
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fs
	a2 = 4681738103256252416
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a1
	cI = Fn10130(m, b+800, b+784)
	a = m.M
	if cI == 0 {
		goto b
	}
	goto n
p:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aZ
	fh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fi
	Fn10157(m, b+2096, b+1552, 133880, 3104664)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	fm = *(*int64)(unsafe.Add(a, uint32(l1)))
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fl
	fp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fq
	Fn9876(m, l0, b+1536, b+1520, b+1504, b+1488)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto c
q:
	ff = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fg
	Fn9162(m, b+1760, b+1568, 245336, 3104592)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto p
r:
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fe
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 2
	y = base.F64_convert_i32_u(w)
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = y
	bd = float64(0)
	if base.F64_gt(y, bd)|base.F64_lt(y, bd) != 0 {
		goto P
	}
	eX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = e0
	Fn10155(m, b+2080, b+1392, 245336, 3104448, 1)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = e2
	Fn10157(m, b+2064, b+1376, 127160, 3104520)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	e6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = e5
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fa
	Fn9876(m, b+2112, b+1360, b+1344, b+1328, b+1312)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
P:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fc
	goto r
Q:
	if base.B2i32(ap == 0) == 0 {
		goto R
	}
	w = 1
	goto i
s:
	cq = *(*int32)(unsafe.Add(a, _consts[4]))
	cr = Fn10113(m, cq+1684, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = base.F64_convert_i32_u(cr)
	Y = base.I32_wrap_i64(o)
	if Y == 81 {
		goto S
	}
	if Y != 72 {
		goto T
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e+N)+12))
	if cs == 0 {
		goto U
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ew
	Fn10157(m, b+2064, b+1104, 269488, 3104304)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aQ
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eA
	Fn9870(m, b+2080, b+1088, b+1072, b+1056)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
V:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = eG
	goto g
W:
	aO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aO
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ee
	aP = 4682098193314349056
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aO
	cm = Fn10130(m, b+176, b+160)
	a = m.M
	if cm == 0 {
		goto b
	}
	ef = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ei
	Fn10155(m, b+2128, b+144, 245336, 3104016, 1)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = em
	Fn10157(m, b+2096, b+128, 141216, 3104088)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	eq = *(*int64)(unsafe.Add(a, uint32(l1)))
	er = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ep
	et = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eu
	Fn9876(m, l0, b+112, b+96, b+80, b+64)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto c
t:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aM
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d4
	Fn10157(m, b+2096, b+880, 3152, 3103944)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d7
	eb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ec
	Fn9876(m, l0, b+864, b+848, b+832, b+816)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto c
u:
	d1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d2
	Fn9162(m, b+1760, b+896, 245336, 3103872)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto t
X:
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aw
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dq
	ax = 4681739752523694080
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aw
	bZ = Fn10130(m, b+752, b+736)
	a = m.M
	if bZ == 0 {
		goto b
	}
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ds
	Fn10157(m, b+2144, b+720, 130624, 3103440)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+2152))
	if b1 != 72 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 1
	fV = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	b2 = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(fV))))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(b2)
	v = b + 2128
v:
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 1
	fW = *(*float64)(unsafe.Add(a, uint32(v)))
	a8 = base.F64_add(fW, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = a8
	b5 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(b5)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = a8
w:
	dz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dA
	Fn10157(m, b+1760, b+640, 130624, 3103512)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = i
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aC
	if i == 0 {
		goto m
	}
	fY = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	W = base.I32_trunc_sat_f64_u(fY)
	if i != 7 {
		goto Z
	}
	if W == 0 {
		goto m
	}
Z:
	b8 = *(*int32)(unsafe.Add(a, _consts[4]))
	b9 = Fn10113(m, b8+1683, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = base.F64_convert_i32_u(b9)
	X = base.I32_wrap_i64(i)
	if X == 81 {
		goto aa
	}
	if X != 72 {
		goto ab
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e+W)+12))
	if ca == 0 {
		goto ac
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dC
	Fn10157(m, b+2064, b+480, 269488, 3103800)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aD
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dG
	Fn9870(m, b+2080, b+464, b+448, b+432)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
ad:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = dM
	goto e
ae:
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = au
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = do
	av = 4681883788546932736
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = au
	bY = Fn10130(m, b+272, b+256)
	a = m.M
	if bY == 0 {
		goto b
	}
	goto d
L:
	if f != 195 {
		goto af
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	V = bV
ag:
	if V != 79 {
		goto b
	}
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = as
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dm
	at = 4681778235430666240
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = as
	bX = Fn10130(m, b+1632, b+1616)
	a = m.M
	if bX != 0 {
		goto n
	}
	goto b
K:
	if f != 195 {
		goto ah
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	Q = bQ
ai:
	if Q != 80 {
		goto b
	}
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aq
	df = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dg
	ar = 4681769439337644032
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aq
	bS = Fn10130(m, b+1600, b+1584)
	a = m.M
	if bS == 0 {
		goto b
	}
	dh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = di
	R = 0
	fT = *(*float64)(unsafe.Add(a, uint32(l1)))
	dj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dj == 7 {
		goto aj
	}
	l = R
ak:
	if l == 0 {
		n = R
		goto al
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(e+l)+6)))
	n = bT
al:
	if n == 0 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(e+n<<2&28)+uint32(_consts[8])))
	if int32(uint32(u)>>16) != n {
		goto q
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e+l)+12))
	S = e + bU
	T = u & 65535
	U = T << 3
	dk = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dk
	fU = *(*float64)(unsafe.Add(a, uint32(S+U+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = fU
	goto p
J:
	if f != 195 {
		goto am
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	O = bM
an:
	if O != 65 {
		goto b
	}
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = an
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = da
	ao = 4681464874616750080
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = an
	bO = Fn10130(m, b+1472, b+1456)
	a = m.M
	if bO == 0 {
		goto b
	}
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dc
	Fn10157(m, b+2144, b+1440, 131160, 3104376)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = de
	P = Fn10129(m, b+1424, 127784, 1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_s(P)
	if P == 0 {
		goto r
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(ap+-1) {
		goto Q
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	a7 = float64(0)
	w = base.F64_gt(a6, a7) | base.F64_lt(a6, a7) ^ 1
	goto i
G:
	if f != 195 {
		goto ao
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	L = bH
ap:
	if L != 65 {
		goto b
	}
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = al
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c5
	am = 4681450031209775104
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = al
	bJ = Fn10130(m, b+1296, b+1280)
	a = m.M
	if bJ == 0 {
		goto b
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c7
	Fn10157(m, b+2144, b+1264, 130952, 3104160)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = o
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = c8
	if o == 0 {
		goto aq
	}
	fS = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	N = base.I32_trunc_sat_f64_u(fS)
	if o != 7 {
		goto s
	}
	if N != 0 {
		goto s
	}
aq:
	Fn10017(m, 42, 97192)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if f != 195 {
		goto ar
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	G = bC
as:
	if G != 79 {
		goto b
	}
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aj
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cZ
	ak = 4682032222616682496
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aj
	bE = Fn10130(m, b+928, b+912)
	a = m.M
	if bE == 0 {
		goto b
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = c1
	H = 0
	fQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c2 == 7 {
		goto at
	}
	j = H
au:
	if j == 0 {
		k = H
		goto av
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(e+j)+6)))
	k = bF
av:
	if k == 0 {
		goto u
	}
	t = *(*int32)(unsafe.Add(a, uint32(e+k<<2&28)+uint32(_consts[9])))
	if int32(uint32(t)>>16) != k {
		goto u
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e+j)+12))
	I = e + bG
	J = t & 65535
	K = J << 3
	c3 = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = c3
	fR = *(*float64)(unsafe.Add(a, uint32(I+K+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = fR
	goto t
H:
	if f != 195 {
		goto aw
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	F = bA
ax:
	switch F&65535 + -77 {
	case 0:
		goto O
	default:
		goto b
	case 2:
		goto X
	}
C:
	if f != 195 {
		goto ay
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	E = bx
az:
	switch E&65535 + -82 {
	case 0:
		goto ae
	default:
		goto b
	case 4:
		goto aA
	}
I:
	if f != 195 {
		goto aB
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	D = bu
aC:
	if D != 65 {
		goto b
	}
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = af
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cV
	ag = 4681468173151633408
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	bw = Fn10130(m, b+240, b+224)
	a = m.M
	if bw != 0 {
		goto d
	}
	goto b
D:
	if f != 195 {
		goto aD
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	C = br
aE:
	if C != 65 {
		goto b
	}
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ad
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cT
	ae = 4681453329744658432
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ad
	bt = Fn10130(m, b+208, b+192)
	a = m.M
	if bt != 0 {
		goto d
	}
	goto b
E:
	if f != 195 {
		goto aF
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	B = bp
aG:
	switch B&65535 + -79 {
	case 0:
		goto M
	default:
		goto b
	case 4:
		goto W
	}
B:
	if f != 195 {
		goto aH
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	A = bm
aI:
	if A != 73 {
		goto b
	}
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ab
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cR
	ac = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ac
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	bo = Fn10130(m, b+16, b)
	a = m.M
	if bo != 0 {
		goto d
	}
	goto b
aH:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	A = bn
	goto aI
aF:
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	B = bq
	goto aG
aD:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	C = bs
	goto aE
aB:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	D = bv
	goto aC
ay:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	E = by
	goto az
aA:
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ah
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cX
	ai = 4681884888058560512
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ah
	bz = Fn10130(m, b+304, b+288)
	a = m.M
	if bz != 0 {
		goto d
	}
	goto b
aw:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	F = bB
	goto ax
ar:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	G = bD
	goto as
at:
	j = base.I32_trunc_sat_f64_u(fQ)
	goto au
ao:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	L = bI
	goto ap
am:
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	O = bN
	goto an
ah:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	Q = bR
	goto ai
aj:
	l = base.I32_trunc_sat_f64_u(fT)
	goto ak
af:
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	V = bW
	goto ag
aJ:
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = az
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dy
	aA = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = az
	Fn9070(m, b+2112, 1, b+672, b+656)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	fX = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aB)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = fX
	if uint32(base.I32_wrap_i64(aB)) < 3 {
		goto w
	}
	Fn10056(m, h)
	a = m.M
	goto w
Y:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = du
	Fn9872(m, b+2128, b+704)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	if base.I32_wrap_i64(ay) == 4 {
		goto aJ
	}
	if ay == 1 {
		v = b + 2128
		goto v
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dw
	Fn9067(m, b+1760, b+688)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	v = b + 1760
	goto v
ab:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aI
	Fn10157(m, b+2032, b+368, 269488, 6200448)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aK
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d0
	Fn9870(m, b+2096, b+352, b+336, b+320)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto e
aa:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dO
	Fn8778(m, b+1728, b+624)
	a = m.M
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	if 1 < uint64(aF+-1) {
		goto aK
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	ba = float64(0)
	if base.F64_gt(a9, ba)|base.F64_lt(a9, ba) == 1 {
		goto x
	}
	goto f
ac:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = p
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = p
	Fn9187(m, b+2080, b+416, b+400, b+384)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto ad
x:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aG
	Fn10157(m, b+2016, b+592, 269488, 6200376)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dW
	Fn9870(m, b+2048, b+576, b+560, b+544)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto k
aK:
	if aF == 0 {
		goto f
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dQ
	ce = Fn10003(m, b+608)
	a = m.M
	if ce == 0 {
		goto f
	}
	goto x
T:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aV
	Fn10157(m, b+2032, b+992, 269488, 6200592)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aX
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = eU
	Fn9870(m, b+2096, b+976, b+960, b+944)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto g
S:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eI
	Fn8778(m, b+1680, b+1248)
	a = m.M
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if 1 < uint64(aS+-1) {
		goto aL
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	bc = float64(0)
	if base.F64_gt(bb, bc)|base.F64_lt(bb, bc) == 1 {
		goto y
	}
	goto h
U:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = q
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = q
	Fn9187(m, b+2080, b+1040, b+1024, b+1008)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto V
y:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aT
	Fn10157(m, b+2016, b+1216, 269488, 6200520)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eQ
	Fn9870(m, b+2048, b+1200, b+1184, b+1168)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto l
aL:
	if aS == 0 {
		goto h
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eK
	cw = Fn10003(m, b+1232)
	a = m.M
	if cw == 0 {
		goto h
	}
	goto y
R:
	eV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eW
	cB = Fn10003(m, b+1408)
	a = m.M
	w = base.B2i32(cB == 0)
	goto i
N:
	if base.B2i32(a3 == 0) != 0 {
		x = 1
		goto o
	}
	ft = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fu
	cJ = Fn10003(m, b+768)
	a = m.M
	x = base.B2i32(cJ == 0)
	goto o
}
func Fn3232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a7, b, a8, a9, ba, V, W, J, D, bb, bc, bd, be, f, X, bf int32
	var E, bg, bh, bi, c, F, bj, bk, bl, bm, bn, bo, bp, g, bq, Y int32
	var Z, G, aa, h, ab, K, br, bs, bt, ac, bu, bv, bw, bx, d, by int32
	var bz, bA, bB, ad, i, ae, L, bC, bD, bE, af, bF, bG, bH, ag, j int32
	var ah, N, bI, bJ, bK, ai, bL, bM, bN, bO, bP, H, I, aj, bQ, bR int32
	var bS, bT, O, ak, k, al, P, bU, bV, bW, am, bX, bY, bZ, b0, b1 int32
	var an, l, ao, Q, b2, b3, b4, ap, b5, b6, b7, b8, aq, ar, n, as int32
	var R, b9, ca, cb, at, cc, cd, ce, cf, cg, au, o, av, S, ch, ci int32
	var cj, aw, ck, cl, cm, cn, co, cp, cq, cr int32
	var e, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int64
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, ax, ay int64
	var az, aA, T, p, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int64
	var c7, c8, c9, da, db, dc, aB, aC, dd, aD, de, df, dg, dh, di, dj int64
	var dk, U, dl, dm, dn, aE, aF, do, dp, q, dq, dr, ds, dt, du, dv int64
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, r, dG, dH, dI, dJ, dK int64
	var dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, aG, aH, dY int64
	var aI, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, aJ, ea, eb, ec int64
	var aK, aL, ed, aM, ee, ef, eg, eh, ei, aN, aO, ej, ek, el, em, s int64
	var en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC int64
	var eD, eE, aP, aQ, eF, aR, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP int64
	var t, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4 int64
	var e5, e6, aS, aT, e7, aU, e8, e9, fa, fb, fc, u, fd, fe, ff, fg int64
	var fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, aV, aW int64
	var fv, aX, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, v, fH, fI int64
	var fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY int64
	var aY, aZ, fZ, a0, f0, f1, f2, f3, f4, f5, f6, a1, a2, f7, f8, f9 int64
	var ga int64
	var a3, gb, w, gc, a4, a5, x, gd, y, ge, a6, z, gf, A, B, gg float64
	var C, gh float64
	_ = bq
	a7 = m.G0
	b = a7 - 3664
	m.G0 = b
	if 33030144 <= uint32(b+1616) {
		goto y
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a8-(b+1616)) < 131073 {
		goto y
	}
	Fn8678(m, b+1616)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
y:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = e
	ba = 2
	V = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V<<1)+uint32(_consts[11]))))
	J = V * 12
	D = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[12])))
	bb = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[13])))
	if uint32(bb) <= uint32(D) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[12]))) = D + W
	bc = *(*int32)(unsafe.Add(a, _consts[14]))
	bd = 72
	*(*uint8)(unsafe.Add(a, uint32(bc+int32(uint32(D)>>4)))) = uint8(bd)
	f = D
V:
	X = 0
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	E = bf + f
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(E))) = X
	cs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cv
	Fn9878(m, b+1584, b+1280, b+1264)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cx
	Fn10157(m, b+1568, b+1248, 317016, 4498224)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cz
	bi = 0
	Fn10112(m, f, bi, b+1232)
	a = m.M
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cB
	Fn10112(m, f, 1, b+1216)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 37
	a3 = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(f)
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	F = c + l1
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cC
	gb = *(*float64)(unsafe.Add(a, uint32(F)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = gb
	cD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cG
	Fn9878(m, b+1552, b+1200, b+1184)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cI
	Fn10157(m, b+1536, b+1168, 317016, 4498296)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cM
	Fn9878(m, b+1520, b+1152, b+1136)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cQ
	Fn9878(m, l0, b+1120, b+1104)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cU
	Fn9878(m, b+1504, b+1088, b+1072)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ax
	Fn10157(m, b+1424, b+1056, 317016, 4498368)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = az
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bq = base.B2i32(g != 72)
	Y = g & -129
	Z = 67
	G = base.B2i32(Y == Z)
W:
	T = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	if g != 72 {
		goto X
	}
	if T != 1 {
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	if base.F64_gt(w, float64(-1)) == 0 {
		goto z
	}
	if base.F64_lt(w, float64(4.294967296e+09)) == 0 {
		goto z
	}
	h = base.I32_trunc_sat_f64_u(w)
Y:
	if 2147483646 < uint32(h) {
		goto A
	}
	if base.F64_ne(w, base.F64_convert_i32_u(h)) != 0 {
		goto A
	}
	gc = *(*float64)(unsafe.Add(a, uint32(l3)))
	ab = base.I32_trunc_sat_f64_u(gc)
	K = c + ab
	br = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(br) <= uint32(h) {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(bs) <= uint32(h) {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(K)+4))
	p = *(*int64)(unsafe.Add(a, uint32(c+bt+h<<3)))
	if p == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(p) {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = p
d:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aC
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dd
	if base.I32_wrap_i64(aC) != 0 {
		goto aa
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(ab)
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aD
	de = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = de
	Fn9424(m, b+1424, b+944, h)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dg
aa:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = di
	d = 1
e:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dk
	Fn10157(m, b+1424, b+928, 317016, 4498440)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = U
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dl
	if 1 < uint64(U+-1) {
		goto ab
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	a5 = float64(0)
	if base.F64_gt(a4, a5)|base.F64_lt(a4, a5) == 1 {
		goto B
	}
C:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cp != 0 {
		goto ac
	}
	Fn10017(m, 42, 96824)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
U:
	be = Fn10019(m, W, 72)
	a = m.M
	f = be
	goto V
c:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aB
	goto d
b:
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = da
	Fn9878(m, b+1424, b+1008, b+992)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dc
	d = base.B2i32(T == 1)
	goto e
X:
	if Y != Z {
		goto b
	}
	if T != 1 {
		goto b
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c4
	Fn9060(m, b+1424, b+1040, b+1024)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = c6
	d = 1
	goto e
z:
	if base.F64_gt(w, float64(0)) != 0 {
		goto ad
	}
	aa = 0
ae:
	h = aa
	goto Y
ad:
	aa = -1
	goto ae
A:
	cV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cY
	Fn9878(m, b+1424, b+976, b+960)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = c0
	d = 1
	goto e
Z:
	if p&4398046511104 != 0 {
		ac = b + 1424
		*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ac))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto d
B:
	bA = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	if bA == 0 {
		goto af
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aE
	Fn10157(m, b+1488, b+896, 435512, 4498512)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dp
	if g != 72 {
		goto ag
	}
	if d == 0 {
		goto D
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	if base.F64_gt(x, float64(-1)) == 0 {
		goto E
	}
	if base.F64_lt(x, float64(4.294967296e+09)) == 0 {
		goto E
	}
	i = base.I32_trunc_sat_f64_u(x)
ah:
	if 2147483646 < uint32(i) {
		goto F
	}
	if base.F64_ne(x, base.F64_convert_i32_u(i)) != 0 {
		goto F
	}
	gd = *(*float64)(unsafe.Add(a, uint32(l3)))
	ae = base.I32_trunc_sat_f64_u(gd)
	L = c + ae
	bC = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(bC) <= uint32(i) {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if uint32(bD) <= uint32(i) {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(L)+4))
	q = *(*int64)(unsafe.Add(a, uint32(c+bE+i<<3)))
	if q == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(q) {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = q
g:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aL
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ed
	if base.I32_wrap_i64(aL) != 0 {
		goto aj
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(ae)
	aM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aM
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ee
	Fn9424(m, b+1440, b+784, i)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
aj:
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = eg
h:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ei
	Fn10157(m, b+1424, b+768, 317016, 4498584)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aO
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aN
	Fn9870(m, b+1424, b+752, b+736, b+720)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
ak:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 37
	a6 = *(*float64)(unsafe.Add(a, uint32(F)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = a3
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = base.I64_extend_i32_u(O) & 255
	if g != 72 {
		goto al
	}
	if d == 0 {
		goto G
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	if base.F64_gt(z, float64(-1)) == 0 {
		goto H
	}
	if base.F64_lt(z, float64(4.294967296e+09)) == 0 {
		goto H
	}
	k = base.I32_trunc_sat_f64_u(z)
am:
	if 2147483646 < uint32(k) {
		goto I
	}
	if base.F64_ne(z, base.F64_convert_i32_u(k)) != 0 {
		goto I
	}
	gf = *(*float64)(unsafe.Add(a, uint32(l3)))
	al = base.I32_trunc_sat_f64_u(gf)
	P = c + al
	bU = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(bU) <= uint32(k) {
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(bV) <= uint32(k) {
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(P)+4))
	s = *(*int64)(unsafe.Add(a, uint32(c+bW+k<<3)))
	if s == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(s) {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = s
j:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aQ
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eF
	if base.I32_wrap_i64(aQ) != 0 {
		goto ao
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(al)
	aR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aR
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eG
	Fn9424(m, b+1424, b+432, k)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eI
ao:
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eK
k:
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eM
	Fn10157(m, b+1424, b+416, 317016, 4498728)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eO
	if O&255 != 72 {
		goto ap
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	if eP != 1 {
		goto l
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	if base.F64_gt(A, float64(-1)) == 0 {
		goto J
	}
	if base.F64_lt(A, float64(4.294967296e+09)) == 0 {
		goto J
	}
	l = base.I32_trunc_sat_f64_u(A)
aq:
	if 2147483646 < uint32(l) {
		goto K
	}
	if base.F64_ne(A, base.F64_convert_i32_u(l)) != 0 {
		goto K
	}
	ao = base.I32_trunc_sat_f64_u(a6)
	Q = c + ao
	b2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(b2) <= uint32(l) {
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(b3) <= uint32(l) {
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	t = *(*int64)(unsafe.Add(a, uint32(c+b4+l<<3)))
	if t == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(t) {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = t
n:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aT
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = e7
	if base.I32_wrap_i64(aT) != 0 {
		goto as
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(ao)
	aU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aU
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e8
	Fn9424(m, b+1424, b+304, l)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fa
as:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fc
o:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+1480))
	if aq != 72 {
		goto at
	}
	if d == 0 {
		goto L
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	if base.F64_gt(B, float64(-1)) == 0 {
		goto M
	}
	if base.F64_lt(B, float64(4.294967296e+09)) == 0 {
		goto M
	}
	n = base.I32_trunc_sat_f64_u(B)
au:
	if 2147483646 < uint32(n) {
		goto N
	}
	if base.F64_ne(B, base.F64_convert_i32_u(n)) != 0 {
		goto N
	}
	gg = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	as = base.I32_trunc_sat_f64_u(gg)
	R = c + as
	b9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(b9) <= uint32(n) {
		goto p
	}
	ca = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(ca) <= uint32(n) {
		goto p
	}
	cb = *(*int32)(unsafe.Add(a, uint32(R)+4))
	u = *(*int64)(unsafe.Add(a, uint32(c+cb+n<<3)))
	if u == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(u) {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = u
q:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aW
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fv
	if base.I32_wrap_i64(aW) != 0 {
		goto aw
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_u(as)
	aX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aX
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fw
	Fn9424(m, b+1424, b+192, n)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fy
aw:
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fA
r:
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fE
	Fn3231(m, b+1424, b+176, b+160)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fG
	if g != 72 {
		goto ax
	}
	if d == 0 {
		goto O
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	if base.F64_gt(C, float64(-1)) == 0 {
		goto P
	}
	if base.F64_lt(C, float64(4.294967296e+09)) == 0 {
		goto P
	}
	o = base.I32_trunc_sat_f64_u(C)
ay:
	if 2147483646 < uint32(o) {
		goto Q
	}
	if base.F64_ne(C, base.F64_convert_i32_u(o)) != 0 {
		goto Q
	}
	gh = *(*float64)(unsafe.Add(a, uint32(l3)))
	av = base.I32_trunc_sat_f64_u(gh)
	S = c + av
	ch = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(ch) <= uint32(o) {
		goto s
	}
	ci = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if uint32(ci) <= uint32(o) {
		goto s
	}
	cj = *(*int32)(unsafe.Add(a, uint32(S)+4))
	v = *(*int64)(unsafe.Add(a, uint32(c+cj+o<<3)))
	if v == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(v) {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = v
t:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aZ
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fZ
	if base.I32_wrap_i64(aZ) != 0 {
		goto aA
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(av)
	a0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f0
	Fn9424(m, b+1424, b+48, o)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = f2
aA:
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = f4
u:
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f6
	Fn10157(m, b+1424, b+32, 317016, 4498800)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = a1
	goto W
ab:
	if U == 0 {
		goto C
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dn
	bz = Fn10003(m, b+912)
	a = m.M
	if bz == 0 {
		goto C
	}
	goto B
f:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aK
	goto g
af:
	if g != 72 {
		goto aB
	}
	if d == 0 {
		goto R
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	if base.F64_gt(y, float64(-1)) == 0 {
		goto S
	}
	if base.F64_lt(y, float64(4.294967296e+09)) == 0 {
		goto S
	}
	j = base.I32_trunc_sat_f64_u(y)
aC:
	if 2147483646 < uint32(j) {
		goto T
	}
	if base.F64_ne(y, base.F64_convert_i32_u(j)) != 0 {
		goto T
	}
	ge = *(*float64)(unsafe.Add(a, uint32(l3)))
	ah = base.I32_trunc_sat_f64_u(ge)
	N = c + ah
	bI = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(bI) <= uint32(j) {
		goto v
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(bJ) <= uint32(j) {
		goto v
	}
	bK = *(*int32)(unsafe.Add(a, uint32(N)+4))
	r = *(*int64)(unsafe.Add(a, uint32(c+bK+j<<3)))
	if r == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(r) {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = r
w:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aH
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dY
	if base.I32_wrap_i64(aH) != 0 {
		goto aE
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(ah)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aI
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dZ
	Fn9424(m, b+1424, b+608, j)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = d1
aE:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = d3
x:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d5
	Fn10157(m, b+1424, b+592, 317016, 4498656)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = d7
	H = Fn10049(m, bp, 72)
	a = m.M
	I = c + H
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = H + 16
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = aj
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d9
	Fn10109(m, H, aj, b+576)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(H)
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aJ
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ec
	Fn8742(m, b+1424, b+560, b+544)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto ak
D:
	dA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dD
	Fn9878(m, b+1424, b+848, b+832)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dF
	goto h
ag:
	if G&d != 1 {
		goto D
	}
	du = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dx
	Fn9060(m, b+1424, b+880, b+864)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dz
	goto h
E:
	if base.F64_gt(x, float64(0)) != 0 {
		goto aF
	}
	ad = 0
aG:
	i = ad
	goto ah
aF:
	ad = -1
	goto aG
F:
	dq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dt
	Fn9878(m, b+1456, b+816, b+800)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto h
ai:
	if q&4398046511104 != 0 {
		af = b + 1424
		*(*int64)(unsafe.Add(a, uint32(af)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto g
v:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aG
	goto w
R:
	dS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dV
	Fn9878(m, b+1424, b+672, b+656)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dX
	goto x
aB:
	if G&d != 1 {
		goto R
	}
	dM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dP
	Fn9060(m, b+1424, b+704, b+688)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dR
	goto x
S:
	if base.F64_gt(y, float64(0)) != 0 {
		goto aH
	}
	ag = 0
aI:
	j = ag
	goto aC
aH:
	ag = -1
	goto aI
T:
	dG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dJ
	Fn9878(m, b+1424, b+640, b+624)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dL
	goto x
aD:
	if r&4398046511104 != 0 {
		ai = b + 1424
		*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ai))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto w
i:
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aP
	goto j
G:
	ez = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eC
	Fn9878(m, b+1424, b+496, b+480)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eE
	goto k
al:
	if G&d != 1 {
		goto G
	}
	et = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ew
	Fn9060(m, b+1424, b+528, b+512)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ey
	goto k
H:
	if base.F64_gt(z, float64(0)) != 0 {
		goto aJ
	}
	ak = 0
aK:
	k = ak
	goto am
aJ:
	ak = -1
	goto aK
I:
	en = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eq
	Fn9878(m, b+1424, b+464, b+448)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = es
	goto k
an:
	if s&4398046511104 != 0 {
		am = b + 1424
		*(*int64)(unsafe.Add(a, uint32(am)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto j
m:
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aS
	goto n
l:
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e4
	Fn9878(m, b+1424, b+368, b+352)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = e6
	goto o
ap:
	if O&127 != 67 {
		goto l
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	if eU != 1 {
		goto l
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eY
	Fn9060(m, b+1424, b+400, b+384)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = e0
	goto o
J:
	if base.F64_gt(A, float64(0)) != 0 {
		goto aL
	}
	an = 0
aM:
	l = an
	goto aq
aL:
	an = -1
	goto aM
K:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eT
	Fn9878(m, b+1472, b+336, b+320)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto o
ar:
	if t&4398046511104 != 0 {
		ap = b + 1424
		*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ap))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto n
p:
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aV
	goto q
L:
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fs
	Fn9878(m, b+1424, b+256, b+240)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fu
	goto r
at:
	if base.B2i32(aq&-129 == 67)&d != 1 {
		goto L
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fm
	Fn9060(m, b+1424, b+288, b+272)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fo
	goto r
M:
	if base.F64_gt(B, float64(0)) != 0 {
		goto aN
	}
	ar = 0
aO:
	n = ar
	goto au
aN:
	ar = -1
	goto aO
N:
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fg
	Fn9878(m, b+1424, b+224, b+208)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fi
	goto r
av:
	if u&4398046511104 != 0 {
		at = b + 1424
		*(*int64)(unsafe.Add(a, uint32(at)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(at))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto q
s:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aY
	goto t
O:
	fT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fW
	Fn9878(m, b+1424, b+112, b+96)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fY
	goto u
ax:
	if G&d != 1 {
		goto O
	}
	fN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fQ
	Fn9060(m, b+1424, b+144, b+128)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fS
	goto u
P:
	if base.F64_gt(C, float64(0)) != 0 {
		goto aP
	}
	au = 0
aQ:
	o = au
	goto ay
aP:
	au = -1
	goto aQ
Q:
	fH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fK
	Fn9878(m, b+1424, b+80, b+64)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fM
	goto u
az:
	if v&4398046511104 != 0 {
		aw = b + 1424
		*(*int64)(unsafe.Add(a, uint32(aw)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto t
ac:
	f7 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b))) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ga
	Fn9166(m, b+1424, b+16, 582960, b, 4498872, 1)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	m.G0 = b + 3664
	return
}
func Fn3418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var aZ, a, a0, a1, e, f, c, F, h, a2, G, a3, a4, a5, H, I int32
	var a6, a7, a8, g, a9, ba, bb, bc, bd, J, K, be, bf, bg, bh, bi int32
	var bj, bk, L, N, bl, bm, bn, bo, bp, bq, br, O, P, bs, bt, bu int32
	var bv, bw, bx, by, Q, R, bz, bA, bB, bC, bD, bE, bF, S, T, bG int32
	var bH, bI, bJ, bK, bL, bM, U, V, bN, bO, bP, bQ, bR, bS, bT, W int32
	var X, bU, bV, bW, bX, bY, bZ, b0, Y, Z, b1, b2, b3, b4, b5, b6 int32
	var b7, aa, ab, b8, b9, ca, cb, cc, cd, ce, ac, ad, cf, cg, ch, ci int32
	var cj, ck, cl int32
	var d, ae, cm, cn, af, co, cp, cq, ag, ah, cr, cs, ct, cu, ai, i int64
	var cv, aj, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, j, cG, cH, cI int64
	var cJ, ak, k, cK, al, cL, cM, cN, cO, cP, cQ, am, an, cR, cS, cT int64
	var cU, l, cV, cW, cX, cY, ao, n, cZ, ap, c0, c1, c2, c3, c4, c5 int64
	var aq, ar, c6, c7, c8, c9, o, da, db, dc, dd, as, p, de, at, df int64
	var dg, dh, di, dj, dk, au, av, dl, dm, dn, do, q, dp, dq, dr, ds int64
	var aw, r, dt, ax, du, dv, dw, dx, dy, dz, ay, az, dA, dB, dC, dD int64
	var s, dE, dF, dG, dH, aA, t, dI, aB, dJ, dK, dL, dM, dN, dO, aC int64
	var aD, dP, dQ, dR, dS, u, dT, dU, dV, dW, aE, v, dX, aF, dY, dZ int64
	var d0, d1, d2, d3, aG, aH, d4, d5, d6, d7, w, d8, d9, ea, eb, aI int64
	var x, ec, aJ, ed, ee, ef, eg, eh, ei, aK, aL, ej, ek, el, em, y int64
	var en, eo, ep, eq, aM, z, er, aN, es, et, eu, ev, ew, ex, aO, aP int64
	var ey, ez, eA, eB, A, eC, eD, eE, eF, aQ, B, eG, aR, eH, eI, eJ int64
	var eK, eL, eM, aS, aT, eN, eO, eP, eQ, C, eR, eS, eT, eU, aU, D int64
	var eV, aV, eW, eX, eY, eZ, e0, e1, aW, aX, e2, e3, e4, e5, E, e6 int64
	var e7, e8, e9, aY int64
	var fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp float64
	var fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF float64
	var fG, fH, fI float64
	aZ = m.G0
	a = aZ - 4512
	m.G0 = a
	if 33030144 <= uint32(a+2464) {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(a0-(a+2464)) < 131073 {
		goto b
	}
	Fn8678(m, a+2464)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = d
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	f = Fn10114(m, l1, 12)
	b = m.M
	c = e + f
	fa = *(*float64)(unsafe.Add(b, uint32(l3)))
	*(*float64)(unsafe.Add(b, uint32(c)+8)) = fa
	ae = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*uint8)(unsafe.Add(b, uint32(c)+16)) = uint8(ae)
	if uint32(base.I32_wrap_i64(ae)) < 3 {
		goto d
	}
	Fn10056(m, f)
	b = m.M
d:
	cm = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = cn
	F = 2
	Fn9120(m, a+2432, F)
	b = m.M
	fb = *(*float64)(unsafe.Add(b, uint32(a)+2432))
	h = e + base.I32_trunc_sat_f64_u(fb)
	*(*uint8)(unsafe.Add(b, uint32(h)+16)) = uint8(F)
	*(*int64)(unsafe.Add(b, uint32(h)+24)) = 4607182418800017408
	a2 = 1
	*(*uint16)(unsafe.Add(b, uint32(h))) = uint16(a2)
	G = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[15])))
	if G != 0 {
		goto e
	}
	a3 = Fn10115(m, 448816)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2224)) = base.F64_convert_i32_u(a3)
	af = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = af
	co = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = cq
	Fn9394(m, a+2208, a+1824, 2264136, a+1808)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
f:
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = ag
	ah = 4681387359046991872
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = ah
	cr = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = ag
	ct = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = cu
	Fn9304(m, a+2208, a+1792, a+1776, a+1760)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = 37
	H = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = base.F64_convert_i32_u(H)
	I = e + H
	ai = int64(*(*uint8)(unsafe.Add(b, uint32(I)+2048)))
	fc = *(*float64)(unsafe.Add(b, uint32(I)+2040))
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = fc
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = i
	cv = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = cv
	Fn9881(m, a+2416, a+1744, a+1728)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	fd = *(*float64)(unsafe.Add(b, uint32(a)+2416))
	*(*float64)(unsafe.Add(b, uint32(c)+24)) = fd
	aj = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*uint8)(unsafe.Add(b, uint32(c)+32)) = uint8(aj)
	if uint32(base.I32_wrap_i64(aj)) < 3 {
		goto g
	}
	Fn10056(m, f)
	b = m.M
g:
	cw = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = cx
	Fn9551(m, a+2448, a+1712)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = 0
	g = *(*int32)(unsafe.Add(b, _consts[4]))
	a9 = Fn10113(m, g+3308, f)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = base.F64_convert_i32_u(a9)
	fe = *(*float64)(unsafe.Add(b, uint32(a)+2448))
	ba = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(fe))+12))
	if ba == a8 {
		goto h
	}
	cy = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = cz
	Fn10157(m, a+2400, a+1696, 167048, 3978816)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = cF
	Fn9870(m, a+2208, a+1680, a+1664, a+1648)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
i:
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = 37
	J = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = base.F64_convert_i32_u(J)
	K = e + J
	ak = int64(*(*uint8)(unsafe.Add(b, uint32(K)+2080)))
	ff = *(*float64)(unsafe.Add(b, uint32(K)+2072))
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = ff
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = k
	cK = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = cK
	Fn9881(m, a+2384, a+1584, a+1568)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	fg = *(*float64)(unsafe.Add(b, uint32(a)+2384))
	*(*float64)(unsafe.Add(b, uint32(c)+40)) = fg
	al = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*uint8)(unsafe.Add(b, uint32(c)+48)) = uint8(al)
	if uint32(base.I32_wrap_i64(al)) < 3 {
		goto j
	}
	Fn10056(m, f)
	b = m.M
j:
	cL = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = cM
	Fn9551(m, a+2208, a+1552)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = cO
	bg = Fn10113(m, g+3310, f)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = base.F64_convert_i32_u(bg)
	fh = *(*float64)(unsafe.Add(b, uint32(a)+2448))
	bh = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(fh))+12))
	if bh == 0 {
		goto k
	}
	cP = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = cQ
	Fn10157(m, a+2208, a+1536, 167048, 3978888)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = am
	cR = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = cU
	Fn9870(m, a+2208, a+1520, a+1504, a+1488)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
l:
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = 37
	L = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = base.F64_convert_i32_u(L)
	N = e + L
	ao = int64(*(*uint8)(unsafe.Add(b, uint32(N)+2192)))
	fi = *(*float64)(unsafe.Add(b, uint32(N)+2184))
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = fi
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = n
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cZ
	Fn9881(m, a+2368, a+1424, a+1408)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	fj = *(*float64)(unsafe.Add(b, uint32(a)+2368))
	*(*float64)(unsafe.Add(b, uint32(c)+56)) = fj
	ap = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*uint8)(unsafe.Add(b, uint32(c)+64)) = uint8(ap)
	if uint32(base.I32_wrap_i64(ap)) < 3 {
		goto m
	}
	Fn10056(m, f)
	b = m.M
m:
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = c1
	Fn9551(m, a+2208, a+1392)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = c3
	bn = Fn10113(m, g+3312, f)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = base.F64_convert_i32_u(bn)
	fk = *(*float64)(unsafe.Add(b, uint32(a)+2448))
	bo = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(fk))+12))
	if bo == 0 {
		goto n
	}
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = c5
	Fn10157(m, a+2208, a+1376, 167048, 3978960)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aq
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = c9
	Fn9870(m, a+2208, a+1360, a+1344, a+1328)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
o:
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = 37
	O = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = base.F64_convert_i32_u(O)
	P = e + O
	as = int64(*(*uint8)(unsafe.Add(b, uint32(P)+2032)))
	fl = *(*float64)(unsafe.Add(b, uint32(P)+2024))
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = fl
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = p
	de = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = de
	Fn9881(m, a+2352, a+1264, a+1248)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	fm = *(*float64)(unsafe.Add(b, uint32(a)+2352))
	*(*float64)(unsafe.Add(b, uint32(c)+72)) = fm
	at = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*uint8)(unsafe.Add(b, uint32(c)+80)) = uint8(at)
	if uint32(base.I32_wrap_i64(at)) < 3 {
		goto p
	}
	Fn10056(m, f)
	b = m.M
p:
	df = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = dg
	Fn9551(m, a+2208, a+1232)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = di
	bu = Fn10113(m, g+3314, f)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = base.F64_convert_i32_u(bu)
	fn = *(*float64)(unsafe.Add(b, uint32(a)+2448))
	bv = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(fn))+12))
	if bv == 0 {
		goto q
	}
	dj = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = dk
	Fn10157(m, a+2208, a+1216, 167048, 3979032)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = au
	dl = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = do
	Fn9870(m, a+2208, a+1200, a+1184, a+1168)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
r:
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = 37
	Q = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = base.F64_convert_i32_u(Q)
	R = e + Q
	aw = int64(*(*uint8)(unsafe.Add(b, uint32(R)+2016)))
	fo = *(*float64)(unsafe.Add(b, uint32(R)+2008))
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = fo
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = r
	dt = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = dt
	Fn9881(m, a+2336, a+1104, a+1088)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	fp = *(*float64)(unsafe.Add(b, uint32(a)+2336))
	*(*float64)(unsafe.Add(b, uint32(c)+88)) = fp
	ax = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*uint8)(unsafe.Add(b, uint32(c)+96)) = uint8(ax)
	if uint32(base.I32_wrap_i64(ax)) < 3 {
		goto s
	}
	Fn10056(m, f)
	b = m.M
s:
	du = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = dv
	Fn9551(m, a+2208, a+1072)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = dx
	bB = Fn10113(m, g+3316, f)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = base.F64_convert_i32_u(bB)
	fq = *(*float64)(unsafe.Add(b, uint32(a)+2448))
	bC = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(fq))+12))
	if bC == 0 {
		goto t
	}
	dy = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = dz
	Fn10157(m, a+2208, a+1056, 167048, 3979104)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = ay
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = dD
	Fn9870(m, a+2208, a+1040, a+1024, a+1008)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
u:
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = 37
	S = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = base.F64_convert_i32_u(S)
	T = e + S
	aA = int64(*(*uint8)(unsafe.Add(b, uint32(T)+2128)))
	fr = *(*float64)(unsafe.Add(b, uint32(T)+2120))
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = fr
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = t
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = dI
	Fn9881(m, a+2320, a+944, a+928)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	fs = *(*float64)(unsafe.Add(b, uint32(a)+2320))
	*(*float64)(unsafe.Add(b, uint32(c)+104)) = fs
	aB = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*uint8)(unsafe.Add(b, uint32(c)+112)) = uint8(aB)
	if uint32(base.I32_wrap_i64(aB)) < 3 {
		goto v
	}
	Fn10056(m, f)
	b = m.M
v:
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = dK
	Fn9551(m, a+2208, a+912)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = dM
	bI = Fn10113(m, g+3318, f)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = base.F64_convert_i32_u(bI)
	ft = *(*float64)(unsafe.Add(b, uint32(a)+2448))
	bJ = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(ft))+12))
	if bJ == 0 {
		goto w
	}
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = dO
	Fn10157(m, a+2208, a+896, 167048, 3979176)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = aC
	dP = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = dS
	Fn9870(m, a+2208, a+880, a+864, a+848)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
x:
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = 37
	U = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = base.F64_convert_i32_u(U)
	V = e + U
	aE = int64(*(*uint8)(unsafe.Add(b, uint32(V)+2144)))
	fu = *(*float64)(unsafe.Add(b, uint32(V)+2136))
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = fu
	v = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = v
	dX = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = dX
	Fn9881(m, a+2304, a+784, a+768)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	fv = *(*float64)(unsafe.Add(b, uint32(a)+2304))
	*(*float64)(unsafe.Add(b, uint32(c)+120)) = fv
	aF = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*uint8)(unsafe.Add(b, uint32(c)+128)) = uint8(aF)
	if uint32(base.I32_wrap_i64(aF)) < 3 {
		goto y
	}
	Fn10056(m, f)
	b = m.M
y:
	dY = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = dZ
	Fn9551(m, a+2208, a+752)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = d1
	bP = Fn10113(m, g+3320, f)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = base.F64_convert_i32_u(bP)
	fw = *(*float64)(unsafe.Add(b, uint32(a)+2448))
	bQ = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(fw))+12))
	if bQ == 0 {
		goto z
	}
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = d3
	Fn10157(m, a+2208, a+736, 167048, 3979248)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aG
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = d7
	Fn9870(m, a+2208, a+720, a+704, a+688)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
A:
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = 37
	W = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = base.F64_convert_i32_u(W)
	X = e + W
	aI = int64(*(*uint8)(unsafe.Add(b, uint32(X)+2176)))
	fx = *(*float64)(unsafe.Add(b, uint32(X)+2168))
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = fx
	x = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = x
	ec = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ec
	Fn9881(m, a+2288, a+624, a+608)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	fy = *(*float64)(unsafe.Add(b, uint32(a)+2288))
	*(*float64)(unsafe.Add(b, uint32(c)+136)) = fy
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*uint8)(unsafe.Add(b, uint32(c)+144)) = uint8(aJ)
	if uint32(base.I32_wrap_i64(aJ)) < 3 {
		goto B
	}
	Fn10056(m, f)
	b = m.M
B:
	ed = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ee
	Fn9551(m, a+2208, a+592)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = eg
	bW = Fn10113(m, g+3322, f)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = base.F64_convert_i32_u(bW)
	fz = *(*float64)(unsafe.Add(b, uint32(a)+2448))
	bX = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(fz))+12))
	if bX == 0 {
		goto C
	}
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = ei
	Fn10157(m, a+2208, a+576, 167048, 3979320)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aK
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = em
	Fn9870(m, a+2208, a+560, a+544, a+528)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
D:
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = 37
	Y = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = base.F64_convert_i32_u(Y)
	Z = e + Y
	aM = int64(*(*uint8)(unsafe.Add(b, uint32(Z)+2208)))
	fA = *(*float64)(unsafe.Add(b, uint32(Z)+2200))
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = fA
	z = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = z
	er = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = er
	Fn9881(m, a+2272, a+464, a+448)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	fB = *(*float64)(unsafe.Add(b, uint32(a)+2272))
	*(*float64)(unsafe.Add(b, uint32(c)+152)) = fB
	aN = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*uint8)(unsafe.Add(b, uint32(c)+160)) = uint8(aN)
	if uint32(base.I32_wrap_i64(aN)) < 3 {
		goto E
	}
	Fn10056(m, f)
	b = m.M
E:
	es = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = et
	Fn9551(m, a+2208, a+432)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = ev
	b3 = Fn10113(m, g+3324, f)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = base.F64_convert_i32_u(b3)
	fC = *(*float64)(unsafe.Add(b, uint32(a)+2448))
	b4 = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(fC))+12))
	if b4 == 0 {
		goto F
	}
	ew = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ex
	Fn10157(m, a+2208, a+416, 167048, 3979392)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aO
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = eB
	Fn9870(m, a+2208, a+400, a+384, a+368)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
G:
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = 37
	aa = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = base.F64_convert_i32_u(aa)
	ab = e + aa
	aQ = int64(*(*uint8)(unsafe.Add(b, uint32(ab)+2224)))
	fD = *(*float64)(unsafe.Add(b, uint32(ab)+2216))
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = fD
	B = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = B
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = eG
	Fn9881(m, a+2256, a+304, a+288)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	fE = *(*float64)(unsafe.Add(b, uint32(a)+2256))
	*(*float64)(unsafe.Add(b, uint32(c)+168)) = fE
	aR = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*uint8)(unsafe.Add(b, uint32(c)+176)) = uint8(aR)
	if uint32(base.I32_wrap_i64(aR)) < 3 {
		goto H
	}
	Fn10056(m, f)
	b = m.M
H:
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = eI
	Fn9551(m, a+2208, a+272)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = eK
	ca = Fn10113(m, g+3326, f)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = base.F64_convert_i32_u(ca)
	fF = *(*float64)(unsafe.Add(b, uint32(a)+2448))
	cb = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(fF))+12))
	if cb == 0 {
		goto I
	}
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = eM
	Fn10157(m, a+2208, a+256, 167048, 3979464)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aS
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = eQ
	Fn9870(m, a+2208, a+240, a+224, a+208)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
J:
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = 37
	ac = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = base.F64_convert_i32_u(ac)
	ad = e + ac
	aU = int64(*(*uint8)(unsafe.Add(b, uint32(ad)+2160)))
	fG = *(*float64)(unsafe.Add(b, uint32(ad)+2152))
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = fG
	D = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = D
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = eV
	Fn9881(m, a+2240, a+144, a+128)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	fH = *(*float64)(unsafe.Add(b, uint32(a)+2240))
	*(*float64)(unsafe.Add(b, uint32(c)+184)) = fH
	aV = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*uint8)(unsafe.Add(b, uint32(c)+192)) = uint8(aV)
	if uint32(base.I32_wrap_i64(aV)) < 3 {
		goto K
	}
	Fn10056(m, f)
	b = m.M
K:
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = eX
	Fn9551(m, a+2208, a+112)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = eZ
	ch = Fn10113(m, g+3328, f)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = base.F64_convert_i32_u(ch)
	fI = *(*float64)(unsafe.Add(b, uint32(a)+2448))
	ci = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(fI))+12))
	if ci == 0 {
		goto L
	}
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e1
	Fn10157(m, a+2208, a+96, 167048, 3979536)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aW
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e5
	Fn9870(m, a+2208, a+80, a+64, a+48)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
c:
	aY = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aY
	*(*int64)(unsafe.Add(b, uint32(l0))) = aY
	m.G0 = a + 4512
	return
a:
	return
e:
	*(*uint16)(unsafe.Add(b, uint32(h)+6)) = uint16(G)
	goto f
h:
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = j
	cG = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = cJ
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = j
	Fn9190(m, a+2208, a+1632, a+1616, a+1600)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto i
k:
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = l
	cV = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = l
	Fn9190(m, a+2208, a+1472, a+1456, a+1440)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto l
n:
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = o
	da = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = dd
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = o
	Fn9190(m, a+2208, a+1312, a+1296, a+1280)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto o
q:
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = q
	dp = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ds
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = q
	Fn9190(m, a+2208, a+1152, a+1136, a+1120)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto r
t:
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = s
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = dH
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = s
	Fn9190(m, a+2208, a+992, a+976, a+960)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto u
w:
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = u
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = dW
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = u
	Fn9190(m, a+2208, a+832, a+816, a+800)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto x
z:
	w = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = w
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = eb
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = w
	Fn9190(m, a+2208, a+672, a+656, a+640)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto A
C:
	y = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = y
	en = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = eq
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = y
	Fn9190(m, a+2208, a+512, a+496, a+480)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto D
F:
	A = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = A
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = eF
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = A
	Fn9190(m, a+2208, a+352, a+336, a+320)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto G
I:
	C = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = C
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = eU
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = C
	Fn9190(m, a+2208, a+192, a+176, a+160)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto J
L:
	E = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = E
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e9
	*(*int64)(unsafe.Add(b, uint32(a))) = E
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = E
	Fn9190(m, a+2208, a+32, a+16, a)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b1, b, b2, b3, b4, c, F, G, b5, e, b6, f, H, b7, al, am int32
	var an, b8, b9, ca, cb, cc, cd, ce, cf, ao, g, cg, h, I, ch, ap int32
	var aq, ar, ci, cj, ck, cl, cm, as, i, cn, j, J, co, at, au, av int32
	var cp, cq, aw, k, cr, l, K, cs, ax, ay, az, ct, cu, cv, cw, aA int32
	var n, cx, o, L, cy, aB, aC, aD, cz, cA, cB, cC, cD, cE, cF, aE int32
	var p, cG, q, N, cH, aF, aG, aH, cI, cJ, cK, aI, r, cL, s, O int32
	var cM, aJ, aK, aL, cN, cO, cP, cQ, cR, cS, cT, t, cU, u, P, cV int32
	var aM, aN, aO, cW, cX, cY, aP, v, cZ, w, Q, c0, aQ, aR, aS, c1 int32
	var c2, c3, c4, aT, x, c5, y, R, c6, aU, aV, aW, c7, c8, c9, aX int32
	var z, da, A, S, db, aY, aZ, a0, dc, dd, de, df, dg, dh, di, dj int32
	var dk, dl, dm, a1, B, dn, C, T, do, a2, a3, a4, dp, a5, a6, dq int32
	var dr, a7, D, ds, E, U, dt, a8, a9, ba, du, dv, dw int32
	var d, bb, dx, dy, dz, dA, dB, dC, dD, dE, bc, bd, dF, dG, dH, dI int64
	var dJ, dK, be, bf, dL, dM, bg, bh, dN, dO, bi, dP, dQ, dR, dS, dT int64
	var dU, bj, bk, dV, dW, dX, dY, bl, bm, dZ, d0, bn, d1, d2, d3, d4 int64
	var d5, d6, d7, d8, V, W, bo, bp, d9, ea, eb, ec, ed, ee, ef, eg int64
	var bq, br, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu int64
	var ev, ew, X, Y, bs, bt, ex, ey, bu, bv, ez, eA, eB, eC, eD, eE int64
	var eF, eG, Z, aa, ab, ac, bw, bx, eH, eI, eJ, eK, eL, eM, eN, eO int64
	var eP, eQ, by, bz, bA, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1 int64
	var e2, e3, bB, bC, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff int64
	var ad, ae, bD, bE, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr int64
	var fs, ft, fu, fv, fw, fx, af, ag, bF, bG, fy, fz, bH, fA, fB, fC int64
	var fD, fE, fF, bI, bJ, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ int64
	var fR, ah, fS, fT, fU, fV, fW, ai, fX, fY, fZ, f0, f1, f2, f3, f4 int64
	var f5, bK, bL, bM, f6, bN, bO, f7, f8, f9, ga, gb, gc, gd, ge, gf int64
	var gg, gh, gi, aj, ak, bP, bQ, gj, gk, gl, gm int64
	var gn, gp, gq, bR, bS, gr, gs, bT, bU, gt, gu, gv, gw, gx, gy, gz float64
	var gA, gB, gC, gD, gE, gF, gG, gH, gI, bV, bW, gJ, gK, bX, bY, bZ float64
	var b0, gL, gM, gN, gO, gP float64
	b1 = m.G0
	b = b1 - 3680
	m.G0 = b
	if 33030144 <= uint32(b+1632) {
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(b2-(b+1632)) < 131073 {
		goto g
	}
	Fn8678(m, b+1632)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
g:
	d = 0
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
	b4 = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	F = Fn10114(m, l1, 1)
	a = m.M
	G = c + F
	gn = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(G)+8)) = gn
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(G)+16)) = uint8(bb)
	if uint32(base.I32_wrap_i64(bb)) < 3 {
		goto A
	}
	Fn10056(m, F)
	a = m.M
A:
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dy
	Fn9907(m, b+1488, b+1264)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dA
	gp = *(*float64)(unsafe.Add(a, uint32(l2)))
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dB == 7 {
		goto B
	}
	e = 0
C:
	if e == 0 {
		f = b4
		goto D
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = b6
D:
	if f == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[16])))
	if int32(uint32(H)>>16) != f {
		goto h
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	al = c + b7
	am = H & 65535
	an = am << 3
	dC = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dC
	gq = *(*float64)(unsafe.Add(a, uint32(al+an+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = gq
E:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bc
	dF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dG
	Fn9881(m, b+1584, b+1232, b+1216)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+1624))
	if ca == 0 {
		goto F
	}
	dH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dK
	Fn9166(m, b+1568, b+1200, 142488, b+1184, 3408288, 1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cc == 0 {
		goto G
	}
	be = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = be
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bf
	dL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = be
	Fn9166(m, b+1616, b+1168, 142504, b+1152, 3408360, 1)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	bg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bg
	bh = 4633922541587529728
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bh
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bg
	Fn9906(m, b+1456, b+1136, b+1120)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if 1 < uint64(bi+-1) {
		goto H
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	bS = float64(0)
	if base.F64_gt(bR, bS)|base.F64_lt(bR, bS) == 1 {
		goto i
	}
c:
	fq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ft
	aT = 0
	gH = *(*float64)(unsafe.Add(a, uint32(l2)))
	fu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fu == 7 {
		goto I
	}
	x = aT
J:
	if x == 0 {
		y = aT
		goto K
	}
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = c5
K:
	if y == 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[17])))
	if int32(uint32(R)>>16) != y {
		goto j
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aU = c + c6
	aV = R & 65535
	aW = aV << 3
	fv = int64(*(*uint8)(unsafe.Add(a, uint32(aU+aV+aW&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fv
	gI = *(*float64)(unsafe.Add(a, uint32(aU+aW+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = gI
L:
	af = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = af
	bF = 4634415122796773376
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bF
	bG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = af
	fy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fy
	Fn9870(m, b+1312, b+368, b+352, b+336)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if 1 < uint64(bH+-1) {
		goto M
	}
	bV = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	bW = float64(0)
	if base.F64_gt(bV, bW)|base.F64_lt(bV, bW) == 1 {
		goto k
	}
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = 0
N:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+1624))
	if dh == 0 {
		goto O
	}
	fK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fN
	Fn9166(m, b+1488, b+256, 142520, b+240, 3409656, 1)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fR
	Fn10157(m, b+1488, b+224, 142504, 3409728)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ah
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fS
	if 1 < uint64(ah+-1) {
		goto P
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	bY = float64(0)
	if base.F64_gt(bX, bY)|base.F64_lt(bX, bY) != 1 {
		goto d
	}
b:
	gd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ge
	a7 = 0
	gO = *(*float64)(unsafe.Add(a, uint32(l2)))
	gf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gf == 7 {
		goto Q
	}
	D = a7
R:
	if D == 0 {
		E = a7
		goto S
	}
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = ds
S:
	if E == 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[18])))
	if int32(uint32(U)>>16) != E {
		goto m
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	a8 = c + dt
	a9 = U & 65535
	ba = a9 << 3
	gg = int64(*(*uint8)(unsafe.Add(a, uint32(a8+a9+ba&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gg
	gP = *(*float64)(unsafe.Add(a, uint32(a8+ba+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = gP
n:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ak
	bP = 4682106439651557376
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bP
	bQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	gj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gm
	*(*int64)(unsafe.Add(a, uint32(b))) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bQ
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	dv = m.ExcPending
	if dv == 0 {
		m.G0 = b + 3680
		return
	}
a:
	return
B:
	e = base.I32_trunc_sat_f64_u(gp)
	goto C
h:
	dD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dE
	Fn9162(m, b+1488, b+1248, 291664, 3408216)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto E
T:
	Fn10017(m, 42, 96824)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn10017(m, 42, 96824)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn10017(m, 42, 96824)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eM
	aI = 0
	gB = *(*float64)(unsafe.Add(a, uint32(l2)))
	eN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eN == 7 {
		goto W
	}
	r = aI
X:
	if r == 0 {
		s = aI
		goto Y
	}
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = cL
Y:
	if s == 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[19])))
	if int32(uint32(O)>>16) != s {
		goto p
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aJ = c + cM
	aK = O & 65535
	aL = aK << 3
	eO = int64(*(*uint8)(unsafe.Add(a, uint32(aJ+aK+aL&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eO
	gC = *(*float64)(unsafe.Add(a, uint32(aJ+aL+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = gC
Z:
	by = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = by
	cO = 0
	cP = *(*int32)(unsafe.Add(a, _consts[4]))
	cQ = Fn10113(m, cP+2097, F)
	a = m.M
	bA = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bA
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eR
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(cQ)
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bA
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eT
	Fn9870(m, b+1520, b+640, b+624, b+608)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+1624))
	if cS == 0 {
		goto U
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eZ
	Fn9166(m, b+1504, b+592, 127048, b+576, 3409152, 1)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	gD = *(*float64)(unsafe.Add(a, uint32(l2)))
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e0 == 7 {
		goto aa
	}
	t = 0
ab:
	if t == 0 {
		u = cO
		goto ac
	}
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = cU
ac:
	if u == 0 {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[20])))
	if int32(uint32(P)>>16) != u {
		goto q
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aM = c + cV
	aN = P & 65535
	aO = aN << 3
	e1 = int64(*(*uint8)(unsafe.Add(a, uint32(aM+aN+aO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = e1
	gE = *(*float64)(unsafe.Add(a, uint32(aM+aO+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = gE
ad:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bB
	Fn10157(m, b+1600, b+544, 214584, 3409296)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e7
	Fn9881(m, b+1488, b+528, b+512)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fb
	aP = 0
	gF = *(*float64)(unsafe.Add(a, uint32(l2)))
	fc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fc == 7 {
		goto ae
	}
	v = aP
af:
	if v == 0 {
		w = aP
		goto ag
	}
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = cZ
ag:
	if w == 0 {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[21])))
	if int32(uint32(Q)>>16) != w {
		goto r
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aQ = c + c0
	aR = Q & 65535
	aS = aR << 3
	fd = int64(*(*uint8)(unsafe.Add(a, uint32(aQ+aR+aS&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fd
	gG = *(*float64)(unsafe.Add(a, uint32(aQ+aS+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = gG
ah:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ae
	bD = 4681500058988838912
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bD
	bE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ad
	fg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bE
	Fn9876(m, b+1536, b+480, b+464, b+448, b+432)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+1624))
	if c3 == 0 {
		goto T
	}
	fk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fn
	Fn9166(m, b+1488, b+416, 142504, b+400, 3409440, 1)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fp
	goto c
e:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+1560))
	if cE == 0 {
		goto V
	}
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bu
	bv = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bv
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bv
	Fn9166(m, b+1488, b+768, 132904, b+752, 3408792, 1)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eC
	aE = 0
	gz = *(*float64)(unsafe.Add(a, uint32(l2)))
	eD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eD == 7 {
		goto ai
	}
	p = aE
aj:
	if p == 0 {
		q = aE
		goto ak
	}
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = cG
ak:
	if q == 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[22])))
	if int32(uint32(N)>>16) != q {
		goto s
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	aF = c + cH
	aG = N & 65535
	aH = aG << 3
	eE = int64(*(*uint8)(unsafe.Add(a, uint32(aF+aG+aH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eE
	gA = *(*float64)(unsafe.Add(a, uint32(aF+aH+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = gA
al:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Z
	Fn10157(m, b+1488, b+720, 214544, 3408936)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ac
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bw
	bx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ab
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eI
	Fn9870(m, b+1488, b+704, b+688, b+672)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto o
am:
	Fn10017(m, 42, 96824)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn10017(m, 42, 96824)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn10017(m, 42, 96824)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ao = 0
	gr = *(*float64)(unsafe.Add(a, uint32(l2)))
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dR == 7 {
		goto an
	}
	g = ao
ao:
	if g == 0 {
		h = ao
		goto ap
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = cg
ap:
	if h == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[23])))
	if int32(uint32(I)>>16) != h {
		goto t
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	ap = c + ch
	aq = I & 65535
	ar = aq << 3
	dS = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dS
	gs = *(*float64)(unsafe.Add(a, uint32(ap+ar+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = gs
aq:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bj
	dV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dW
	Fn9881(m, b+1552, b+1072, b+1056)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dY
	Fn9907(m, b+1488, b+1040)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	bl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bl
	bm = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bm
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bm
	Fn9906(m, b+1424, b+1024, b+1008)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	if 1 < uint64(bn+-1) {
		goto ar
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	bU = float64(0)
	if base.F64_gt(bT, bU)|base.F64_lt(bT, bU) == 1 {
		goto u
	}
	goto e
H:
	if bi == 0 {
		goto c
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dQ
	cf = Fn10003(m, b+1104)
	a = m.M
	if cf == 0 {
		goto c
	}
	goto i
an:
	g = base.I32_trunc_sat_f64_u(gr)
	goto ao
t:
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dU
	Fn9162(m, b+1488, b+1088, 244960, 3408432)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto aq
u:
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = d4
	as = 0
	gt = *(*float64)(unsafe.Add(a, uint32(l2)))
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d5 == 7 {
		goto as
	}
	i = as
at:
	if i == 0 {
		j = as
		goto au
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = cn
au:
	if j == 0 {
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[24])))
	if int32(uint32(J)>>16) != j {
		goto v
	}
	co = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	at = c + co
	au = J & 65535
	av = au << 3
	d6 = int64(*(*uint8)(unsafe.Add(a, uint32(at+au+av&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = d6
	gu = *(*float64)(unsafe.Add(a, uint32(at+av+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = gu
av:
	V = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = V
	bo = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bo
	bp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = W
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bo
	Fn9870(m, b+1488, b+960, b+944, b+928)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ec
	aw = 0
	gv = *(*float64)(unsafe.Add(a, uint32(l2)))
	ed = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ed == 7 {
		goto aw
	}
	k = aw
ax:
	if k == 0 {
		l = aw
		goto ay
	}
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = cr
ay:
	if l == 0 {
		goto w
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[25])))
	if int32(uint32(K)>>16) != l {
		goto w
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	ax = c + cs
	ay = K & 65535
	az = ay << 3
	ee = int64(*(*uint8)(unsafe.Add(a, uint32(ax+ay+az&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ee
	gw = *(*float64)(unsafe.Add(a, uint32(ax+az+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = gw
az:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bq
	eh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ei
	Fn9881(m, b+1488, b+896, b+880)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ek
	cv = *(*int32)(unsafe.Add(a, uint32(b)+1624))
	if cv == 0 {
		goto am
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eo
	Fn9166(m, b+1488, b+864, 132904, b+848, 3408648, 1)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = es
	aA = 0
	gx = *(*float64)(unsafe.Add(a, uint32(l2)))
	et = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if et == 7 {
		goto aA
	}
	n = aA
aB:
	if n == 0 {
		o = aA
		goto aC
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = cx
aC:
	if o == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[26])))
	if int32(uint32(L)>>16) != o {
		goto x
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	aB = c + cy
	aC = L & 65535
	aD = aC << 3
	eu = int64(*(*uint8)(unsafe.Add(a, uint32(aB+aC+aD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eu
	gy = *(*float64)(unsafe.Add(a, uint32(aB+aD+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = gy
aD:
	X = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = X
	bs = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bs
	bt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = Y
	ex = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bs
	Fn9870(m, b+1488, b+816, b+800, b+784)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto o
ar:
	if bn == 0 {
		goto e
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d2
	cm = Fn10003(m, b+992)
	a = m.M
	if cm == 0 {
		goto e
	}
	goto u
as:
	i = base.I32_trunc_sat_f64_u(gt)
	goto at
v:
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d8
	Fn9162(m, b+1488, b+976, 268080, 3408504)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto av
aw:
	k = base.I32_trunc_sat_f64_u(gv)
	goto ax
w:
	ef = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eg
	Fn9162(m, b+1488, b+912, 294680, 3408576)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto az
aA:
	n = base.I32_trunc_sat_f64_u(gx)
	goto aB
x:
	ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ew
	Fn9162(m, b+1488, b+832, 268080, 3408720)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto aD
ai:
	p = base.I32_trunc_sat_f64_u(gz)
	goto aj
s:
	eF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eG
	Fn9162(m, b+1488, b+736, 268120, 3408864)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto al
W:
	r = base.I32_trunc_sat_f64_u(gB)
	goto X
p:
	eP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eQ
	Fn9162(m, b+1488, b+656, 292560, 3409008)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto Z
aa:
	t = base.I32_trunc_sat_f64_u(gD)
	goto ab
q:
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e3
	Fn9162(m, b+1488, b+560, 268120, 3409224)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto ad
ae:
	v = base.I32_trunc_sat_f64_u(gF)
	goto af
r:
	fe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ff
	Fn9162(m, b+1488, b+496, 245008, 3409368)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto ah
I:
	x = base.I32_trunc_sat_f64_u(gH)
	goto J
j:
	fw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fx
	Fn9162(m, b+1488, b+384, 264544, 3409512)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto L
k:
	aX = 0
	gJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	fC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fC == 7 {
		goto aE
	}
	z = aX
aF:
	if z == 0 {
		A = aX
		goto aG
	}
	da = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = da
aG:
	if A == 0 {
		goto y
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[27])))
	if int32(uint32(S)>>16) != A {
		goto y
	}
	db = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aY = c + db
	aZ = S & 65535
	a0 = aZ << 3
	fD = int64(*(*uint8)(unsafe.Add(a, uint32(aY+aZ+a0&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fD
	gK = *(*float64)(unsafe.Add(a, uint32(aY+a0+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = gK
aH:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bI
	fG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fH
	Fn9881(m, b+1488, b+288, b+272)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fJ
	goto N
M:
	if bH == 0 {
		goto l
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fB
	c9 = Fn10003(m, b+320)
	a = m.M
	if c9 == 0 {
		goto l
	}
	goto k
aE:
	z = base.I32_trunc_sat_f64_u(gJ)
	goto aF
y:
	fE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fF
	Fn9162(m, b+1488, b+304, 291664, 3409584)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto aH
O:
	Fn10017(m, 42, 96824)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fW
	Fn10157(m, b+1488, b+192, 142520, 3409800)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ai
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fX
	if 1 < uint64(ai+-1) {
		goto aI
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	b0 = float64(0)
	if base.F64_gt(bZ, b0)|base.F64_lt(bZ, b0) != 1 {
		goto f
	}
	goto b
P:
	if ah == 0 {
		goto d
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fU
	dk = Fn10003(m, b+208)
	a = m.M
	if dk != 0 {
		goto b
	}
	goto d
f:
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = f1
	a1 = 0
	gL = *(*float64)(unsafe.Add(a, uint32(l2)))
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f2 == 7 {
		goto aJ
	}
	B = a1
aK:
	if B == 0 {
		C = a1
		goto aL
	}
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = dn
aL:
	if C == 0 {
		goto z
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[28])))
	if int32(uint32(T)>>16) != C {
		goto z
	}
	do = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	a2 = c + do
	a3 = T & 65535
	a4 = a3 << 3
	f3 = int64(*(*uint8)(unsafe.Add(a, uint32(a2+a3+a4&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = f3
	gM = *(*float64)(unsafe.Add(a, uint32(a2+a4+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = gM
aM:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 37
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(a5)
	a6 = c + a5
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(a6)+144)))
	gN = *(*float64)(unsafe.Add(a, uint32(a6)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = gN
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bM
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f6
	Fn10157(m, b+1488, b+144, 236560, 3409944)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bO
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ga = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f9
	gb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gc
	Fn9876(m, b+1488, b+128, b+112, b+96, b+80)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto b
aI:
	if ai == 0 {
		goto f
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fZ
	dm = Fn10003(m, b+176)
	a = m.M
	if dm != 0 {
		goto b
	}
	goto f
aJ:
	B = base.I32_trunc_sat_f64_u(gL)
	goto aK
z:
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f5
	Fn9162(m, b+1488, b+160, 245448, 3409872)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto aM
Q:
	D = base.I32_trunc_sat_f64_u(gO)
	goto R
m:
	gh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gi
	Fn9162(m, b+1488, b+64, 245008, 3410016)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn4132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ab, b, ac, ad, ae, j, f, k, af, c, t, ag, ah, ai, aj, ak int32
	var al, am, g, l, an, d, u, ao, ap, aq, ar, v, as, at, au, av int32
	var aw, ax, ay, az int32
	var n, w, aA, aB, aC, aD, aE, x, aF, aG, aH, aI, aJ, aK, aL, aM int64
	var y, z, A, B, aN, p, o, C, D, E, aO, q, F, G, aP, aQ int64
	var H, aR, aS, aT, aU, aV, I, aW, aX, aY, aZ, a0, a1, J, K, a2 int64
	var a3, L, N, O, P, a4, r, Q, R, S, a5, s, T, U, a6, a7 int64
	var a8, a9, V, W, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int64
	var bm, bn, X, Y, h, e, bo, bp, Z, aa, i float64
	ab = m.G0
	b = ab - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ac-(b+480)) < 131073 {
		goto f
	}
	Fn8678(m, b+480)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
f:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = n
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	j = ae + l1
	w = int64(*(*uint8)(unsafe.Add(a, uint32(j)+368)))
	bm = *(*float64)(unsafe.Add(a, uint32(j)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = w
	aA = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aA
	f = b + 416
	k = b + 336
	af = m.G0
	c = af - 48
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if t == 6 {
		goto q
	}
	if t != 33 {
		goto r
	}
	aB = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aC
	Fn8721(m, c+32, c+16)
	a = m.M
	aD = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = aE
	Fn8779(m, f, c)
	a = m.M
g:
	m.G0 = c + 48
	x = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(x+-1) {
		goto s
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+416))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto h
	}
i:
	Fn10017(m, 42, 243456)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
q:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	bn = *(*float64)(unsafe.Add(a, uint32(k)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+base.I32_trunc_sat_f64_u(bn))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[29]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(ai)>>4) & 1)
	goto g
r:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto g
h:
	Fn9120(m, b+448, 8)
	a = m.M
	aH = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aI
	Fn10157(m, b+432, b+304, 376, 4239456)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aM
	Fn9306(m, b+400, b+288, b+272)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(l4)))
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	z = y + -1
	if 3 < uint64(z) {
		goto b
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto t
	}
	A = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(A) {
		goto u
	}
	B = A
v:
	p = B
j:
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = p
	e = *(*float64)(unsafe.Add(a, uint32(l6)))
	o = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	C = o + -1
	if 3 < uint64(C) {
		goto c
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto w
	}
	D = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(D) {
		goto x
	}
	E = D
y:
	q = E
k:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	F = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = G
	aP = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	Fn9895(m, l4, b+256, b+240, b+224, 2, b+384)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	H = int64(*(*uint8)(unsafe.Add(a, uint32(j)+368)))
	bo = *(*float64)(unsafe.Add(a, uint32(j)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	aR = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aR
	g = b + 368
	l = b + 208
	an = m.G0
	d = an - 48
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if u == 6 {
		goto z
	}
	if u != 33 {
		goto A
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aT
	Fn8721(m, d+32, d+16)
	a = m.M
	aU = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = aV
	Fn8779(m, g, d)
	a = m.M
l:
	m.G0 = d + 48
	I = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(I+-1) {
		goto B
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+368))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) == 1 {
		goto m
	}
n:
	Fn10017(m, 42, 243456)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if x == 0 {
		goto i
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aG
	aj = Fn10003(m, b+320)
	a = m.M
	if aj == 0 {
		goto i
	}
	goto h
b:
	p = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto j
t:
	if base.F64_ge(h, float64(0)) == 0 {
		goto C
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
C:
	aN = Fn9997(m, h)
	a = m.M
	p = aN
	goto j
u:
	B = 9221120237041090560
	goto v
c:
	q = o<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto k
w:
	if base.F64_ge(e, float64(0)) == 0 {
		goto D
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
D:
	aO = Fn9997(m, e)
	a = m.M
	q = aO
	goto k
x:
	E = 9221120237041090560
	goto y
z:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	bp = *(*float64)(unsafe.Add(a, uint32(l)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+base.I32_trunc_sat_f64_u(bp))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[29]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(aq)>>4) & 1)
	goto l
A:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto l
m:
	v = b + 400
	Fn9120(m, v, 8)
	a = m.M
	aY = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a1
	Fn10157(m, v, b+176, 376, 4239528)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = K
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	Fn9306(m, b+400, b+160, b+144)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(l5)))
	L = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	N = L + -1
	if 3 < uint64(N) {
		goto d
	}
	switch base.I32_wrap_i64(N) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto E
	}
	O = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(O) {
		goto F
	}
	P = O
G:
	r = P
o:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = r
	Q = o + -1
	if 3 < uint64(Q) {
		goto e
	}
	switch base.I32_wrap_i64(Q) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto H
	}
	R = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(R) {
		goto I
	}
	S = R
J:
	s = S
p:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	T = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	Fn9895(m, l5, b+128, b+112, b+96, 2, b+352)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a9
	Fn10157(m, b+464, b+80, 468616, 4239600)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	ba = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bd
	Fn9870(m, b+400, b+64, b+48, b+32)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bf
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ax == 0 {
		goto K
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj
	Fn10004(m, l0, b+16, b)
	a = m.M
L:
	m.G0 = b + 2528
	return
B:
	if I == 0 {
		goto n
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aX
	ar = Fn10003(m, b+192)
	a = m.M
	if ar == 0 {
		goto n
	}
	goto m
d:
	r = L<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto o
E:
	if base.F64_ge(i, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	a4 = Fn9997(m, i)
	a = m.M
	r = a4
	goto o
F:
	P = 9221120237041090560
	goto G
e:
	s = o<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto p
H:
	if base.F64_ge(e, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	a5 = Fn9997(m, e)
	a = m.M
	s = a5
	goto p
I:
	S = 9221120237041090560
	goto J
K:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bl
	goto L
}
func Fn4134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var bD, a, bE, bF, s, c, d, t, u, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, e, bS, bT, v, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg int32
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw int32
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM int32
	var cN, r, cO, cP, cQ, cR, cS, cT, cU, w, cV, cW, cX, cY int32
	var f, x, cZ, y, g, z, A, B, h, C, D, E, i, F, G, H int64
	var j, I, J, K, k, L, N, O, l, P, Q, R, n, S, T, U int64
	var o, V, W, X, p, Y, Z, aa, q, ab, ac, ad, ae, c0, af, ag int64
	var c1, c2, c3, c4, ah, ai, aj, c5, c6, c7, ak, al, am, c8, c9, da int64
	var an, ao, ap, db, dc, dd, aq, ar, as, de, df, dg, at, au, av, dh int64
	var di, dj, aw, ax, ay, dk, dl, dm, az, aA, aB, dn, do, dp, aC, aD int64
	var aE, dq, dr, ds, aF, aG, aH, dt, du, dv, aI, aJ, aK, dw, dx, dy int64
	var aL, aM, aN, dz, dA, dB, aO, aP, aQ, dC, dD, dE, aR, aS, aT, dF int64
	var dG, dH, aU, aV, aW, dI, dJ, dK, aX, aY, aZ, dL, dM, dN, a0, a1 int64
	var a2, dO, dP, dQ, a3, a4, a5, dR, dS, dT, a6, a7, a8, dU, dV, dW int64
	var a9, ba, bb, dX, dY, dZ, bc, bd, be, d0, d1, d2, bf, bg, bh, d3 int64
	var d4, d5, bi, bj, bk, d6, d7, d8, bl, bm, bn, d9, ea, eb, bo, bp int64
	var bq, ec, ed, ee, br, bs, bt, ef, eg, eh, bu, bv, bw, ei, ej, bx int64
	var by, bz, bA, ek, el, em, en, eo, ep, bB int64
	var eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, bC float64
	bD = m.G0
	a = bD - 5328
	m.G0 = a
	if 33030144 <= uint32(a+3280) {
		goto b
	}
	bE = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(bE-(a+3280)) < 131073 {
		goto b
	}
	Fn8678(m, a+3280)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = f
	s = *(*int32)(unsafe.Add(b, _consts[0]))
	c = Fn10114(m, l1, 18)
	b = m.M
	d = s + c
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*float64)(unsafe.Add(b, uint32(a)+3264)) = base.F64_convert_i32_u(t)
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = 37
	u = s + t
	eq = *(*float64)(unsafe.Add(b, uint32(u)+3064))
	*(*float64)(unsafe.Add(b, uint32(a)+3248)) = eq
	x = int64(*(*uint8)(unsafe.Add(b, uint32(u)+3072)))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = f
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = cZ
	Fn9881(m, a+3200, a+1856, a+1840)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	er = *(*float64)(unsafe.Add(b, uint32(a)+3200))
	y = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*uint8)(unsafe.Add(b, uint32(d)+224)) = uint8(y)
	*(*float64)(unsafe.Add(b, uint32(d)+216)) = er
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto c
	}
	Fn10056(m, c)
	b = m.M
c:
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = g
	z = 4678008559814836224
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = z
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = A
	Fn9405(m, a+3200, a+1824, a+1808, a+1792)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	es = *(*float64)(unsafe.Add(b, uint32(a)+3200))
	B = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*uint8)(unsafe.Add(b, uint32(d)+16)) = uint8(B)
	*(*float64)(unsafe.Add(b, uint32(d)+8)) = es
	if uint32(base.I32_wrap_i64(B)) < 3 {
		goto d
	}
	Fn10056(m, c)
	b = m.M
d:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = h
	C = 4644900065679245312
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = D
	Fn9405(m, a+3200, a+1776, a+1760, a+1744)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	et = *(*float64)(unsafe.Add(b, uint32(a)+3200))
	E = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*uint8)(unsafe.Add(b, uint32(d)+160)) = uint8(E)
	*(*float64)(unsafe.Add(b, uint32(d)+152)) = et
	if uint32(base.I32_wrap_i64(E)) < 3 {
		goto e
	}
	Fn10056(m, c)
	b = m.M
e:
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = i
	F = 4692132748746293248
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = F
	G = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = G
	Fn9405(m, a+3200, a+1728, a+1712, a+1696)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	eu = *(*float64)(unsafe.Add(b, uint32(a)+3200))
	H = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*uint8)(unsafe.Add(b, uint32(d)+48)) = uint8(H)
	*(*float64)(unsafe.Add(b, uint32(d)+40)) = eu
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto f
	}
	Fn10056(m, c)
	b = m.M
f:
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = j
	I = 4692133161063153664
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = I
	J = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = J
	Fn9405(m, a+3200, a+1680, a+1664, a+1648)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	ev = *(*float64)(unsafe.Add(b, uint32(a)+3200))
	K = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*uint8)(unsafe.Add(b, uint32(d)+64)) = uint8(K)
	*(*float64)(unsafe.Add(b, uint32(d)+56)) = ev
	if uint32(base.I32_wrap_i64(K)) < 3 {
		goto g
	}
	Fn10056(m, c)
	b = m.M
g:
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = k
	L = 4692133435941060608
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = L
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = N
	Fn9405(m, a+3200, a+1632, a+1616, a+1600)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	ew = *(*float64)(unsafe.Add(b, uint32(a)+3200))
	O = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*uint8)(unsafe.Add(b, uint32(d)+80)) = uint8(O)
	*(*float64)(unsafe.Add(b, uint32(d)+72)) = ew
	if uint32(base.I32_wrap_i64(O)) < 3 {
		goto h
	}
	Fn10056(m, c)
	b = m.M
h:
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = l
	P = 4691077904778395648
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = P
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = Q
	Fn9405(m, a+3200, a+1584, a+1568, a+1552)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	ex = *(*float64)(unsafe.Add(b, uint32(a)+3200))
	R = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*uint8)(unsafe.Add(b, uint32(d)+96)) = uint8(R)
	*(*float64)(unsafe.Add(b, uint32(d)+88)) = ex
	if uint32(base.I32_wrap_i64(R)) < 3 {
		goto i
	}
	Fn10056(m, c)
	b = m.M
i:
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = n
	S = 4692133710818967552
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = S
	T = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = T
	Fn9405(m, a+3200, a+1536, a+1520, a+1504)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	ey = *(*float64)(unsafe.Add(b, uint32(a)+3200))
	U = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*uint8)(unsafe.Add(b, uint32(d)+112)) = uint8(U)
	*(*float64)(unsafe.Add(b, uint32(d)+104)) = ey
	if uint32(base.I32_wrap_i64(U)) < 3 {
		goto j
	}
	Fn10056(m, c)
	b = m.M
j:
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = o
	V = 4692134123135827968
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = V
	W = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = W
	Fn9405(m, a+3200, a+1488, a+1472, a+1456)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	ez = *(*float64)(unsafe.Add(b, uint32(a)+3200))
	X = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*uint8)(unsafe.Add(b, uint32(d)+176)) = uint8(X)
	*(*float64)(unsafe.Add(b, uint32(d)+168)) = ez
	if uint32(base.I32_wrap_i64(X)) < 3 {
		goto k
	}
	Fn10056(m, c)
	b = m.M
k:
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = p
	Y = 4689853323702960128
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = Y
	Z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = Z
	Fn9405(m, a+3200, a+1440, a+1424, a+1408)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	eA = *(*float64)(unsafe.Add(b, uint32(a)+3200))
	aa = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*uint8)(unsafe.Add(b, uint32(d)+208)) = uint8(aa)
	*(*float64)(unsafe.Add(b, uint32(d)+200)) = eA
	if uint32(base.I32_wrap_i64(aa)) < 3 {
		goto l
	}
	Fn10056(m, c)
	b = m.M
l:
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = q
	ab = 4692134398013734912
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = ab
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = ac
	Fn9405(m, a+3200, a+1392, a+1376, a+1360)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	eB = *(*float64)(unsafe.Add(b, uint32(a)+3200))
	ad = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*uint8)(unsafe.Add(b, uint32(d)+128)) = uint8(ad)
	*(*float64)(unsafe.Add(b, uint32(d)+120)) = eB
	if uint32(base.I32_wrap_i64(ad)) < 3 {
		goto m
	}
	Fn10056(m, c)
	b = m.M
m:
	bR = 0
	e = *(*int32)(unsafe.Add(b, _consts[4]))
	bS = Fn10113(m, e+4237, bR)
	b = m.M
	bT = 6
	*(*uint8)(unsafe.Add(b, uint32(d)+32)) = uint8(bT)
	*(*float64)(unsafe.Add(b, uint32(d)+24)) = base.F64_convert_i32_u(bS)
	Fn10056(m, c)
	b = m.M
	v = e + 4238
	bU = Fn10113(m, v, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3232)) = base.F64_convert_i32_u(bU)
	ae = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = ae
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = c0
	Fn10157(m, a+3264, a+1344, 376, 4366032)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	af = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = af
	ag = 4645322278144311296
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = af
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = c4
	Fn9136(m, a+3200, a+1328, a+1312, a+1296, 0)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = Fn10113(m, e+4239, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2656)) = base.F64_convert_i32_u(bX)
	ah = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = ah
	ai = 4678008559814836224
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = ai
	aj = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = aj
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = c7
	Fn9431(m, a+3200, a+1280, a+1264, a+1248)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = Fn10113(m, e+4240, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2624)) = base.F64_convert_i32_u(bZ)
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = ak
	al = 4678008559814836224
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = al
	am = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = am
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = da
	Fn9216(m, a+3200, a+1232, a+1216, a+1200)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = Fn10113(m, e+4241, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2592)) = base.F64_convert_i32_u(b1)
	an = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = an
	ao = 4692133161063153664
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = ao
	ap = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ap
	db = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = dd
	Fn9431(m, a+3200, a+1184, a+1168, a+1152)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = Fn10113(m, e+4242, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2560)) = base.F64_convert_i32_u(b3)
	aq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = aq
	ar = 4692133161063153664
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = ar
	as = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = as
	de = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = dg
	Fn9216(m, a+3200, a+1136, a+1120, a+1104)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = Fn10113(m, e+4243, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2528)) = base.F64_convert_i32_u(b5)
	at = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = at
	au = 4692133435941060608
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = au
	av = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = av
	dh = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = dj
	Fn9431(m, a+3200, a+1088, a+1072, a+1056)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = Fn10113(m, e+4244, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2496)) = base.F64_convert_i32_u(b7)
	aw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = aw
	ax = 4692133435941060608
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = ax
	ay = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = ay
	dk = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = dm
	Fn9216(m, a+3200, a+1040, a+1024, a+1008)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = Fn10113(m, e+4245, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2464)) = base.F64_convert_i32_u(b9)
	az = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = az
	aA = 4692132748746293248
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = aA
	aB = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = aB
	dn = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = dp
	Fn9431(m, a+3200, a+992, a+976, a+960)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = Fn10113(m, e+4247, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = base.F64_convert_i32_u(cb)
	aC = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = aC
	aD = 4692132748746293248
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = aD
	aE = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = aE
	dq = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = ds
	Fn9216(m, a+3200, a+944, a+928, a+912)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = Fn10113(m, e+4248, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2400)) = base.F64_convert_i32_u(cd)
	aF = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = aF
	aG = 4644900065679245312
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = aG
	aH = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = aH
	dt = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = dv
	Fn9216(m, a+3200, a+896, a+880, a+864)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = Fn10113(m, e+4249, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2368)) = base.F64_convert_i32_u(cf)
	aI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = aI
	aJ = 4692137421670711296
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = aJ
	aK = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aK
	dw = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = dy
	Fn9216(m, a+3200, a+848, a+832, a+816)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = Fn10113(m, e+4250, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2336)) = base.F64_convert_i32_u(ch)
	aL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = aL
	aM = 4692137696548618240
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = aM
	aN = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = aN
	dz = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = dB
	Fn9430(m, a+3200, a+800, a+784, a+768)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = Fn10113(m, e+4251, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2304)) = base.F64_convert_i32_u(cj)
	aO = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = aO
	aP = 4684979738412843008
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = aP
	aQ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aQ
	dC = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = dE
	Fn9430(m, a+3200, a+752, a+736, a+720)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = Fn10113(m, e+4252, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2272)) = base.F64_convert_i32_u(cl)
	aR = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = aR
	aS = 4686547916871958528
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = aS
	aT = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aT
	dF = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = dH
	Fn9430(m, a+3200, a+704, a+688, a+672)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = Fn10113(m, e+4254, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2240)) = base.F64_convert_i32_u(cn)
	aU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = aU
	aV = 4691882197534113792
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = aV
	aW = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aW
	dI = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = dK
	Fn9430(m, a+3200, a+656, a+640, a+624)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = Fn10113(m, e+4256, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2208)) = base.F64_convert_i32_u(cp)
	aX = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = aX
	aY = 4689132318953046016
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = aY
	aZ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aZ
	dL = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = dN
	Fn9430(m, a+3200, a+608, a+592, a+576)
	b = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = Fn10113(m, e+4258, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2176)) = base.F64_convert_i32_u(cr)
	a0 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = a0
	a1 = 4691202974226055168
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = a1
	a2 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = a2
	dO = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = dQ
	Fn9430(m, a+3200, a+560, a+544, a+528)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = Fn10113(m, e+4261, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2144)) = base.F64_convert_i32_u(ct)
	a3 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = a3
	a4 = 4692138933499199488
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = a4
	a5 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = a5
	dR = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = dT
	Fn9430(m, a+3200, a+512, a+496, a+480)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = Fn10113(m, e+4262, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2112)) = base.F64_convert_i32_u(cv)
	a6 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = a6
	a7 = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = a7
	a8 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = a8
	dU = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dW
	Fn9430(m, a+3200, a+464, a+448, a+432)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = Fn10113(m, e+4263, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2080)) = base.F64_convert_i32_u(cx)
	a9 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = a9
	ba = 4686342583075471360
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = ba
	bb = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bb
	dX = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = dZ
	Fn9430(m, a+3200, a+416, a+400, a+384)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = Fn10113(m, e+4264, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2048)) = base.F64_convert_i32_u(cz)
	bc = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = bc
	bd = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = bd
	be = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = be
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = d2
	Fn9430(m, a+3200, a+368, a+352, a+336)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = Fn10113(m, e+4265, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2016)) = base.F64_convert_i32_u(cB)
	bf = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = bf
	bg = 4691233073356865536
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = bg
	bh = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bh
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = d5
	Fn9430(m, a+3200, a+320, a+304, a+288)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = Fn10113(m, e+4266, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1984)) = base.F64_convert_i32_u(cD)
	bi = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = bi
	bj = 4686542969069633536
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = bj
	bk = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bk
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = d8
	Fn9430(m, a+3200, a+272, a+256, a+240)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = Fn10113(m, e+4267, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1952)) = base.F64_convert_i32_u(cF)
	bl = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = bl
	bm = 4692139208377106432
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = bm
	bn = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bn
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = eb
	Fn9430(m, a+3200, a+224, a+208, a+192)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = Fn10113(m, e+4268, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1920)) = base.F64_convert_i32_u(cH)
	bo = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = bo
	bp = 4692139345816059904
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = bp
	bq = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bq
	ec = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ee
	Fn9430(m, a+3200, a+176, a+160, a+144)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = Fn10113(m, e+4269, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1888)) = base.F64_convert_i32_u(cJ)
	br = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = br
	bs = 4692139483255013376
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = bs
	bt = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bt
	ef = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = eh
	Fn9430(m, a+3200, a+128, a+112, a+96)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(b, uint32(a)+3240))
	if cL == 6 {
		goto n
	}
	cM = Fn10113(m, v, c)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+3232)) = base.F64_convert_i32_u(cM)
n:
	cN = Fn10113(m, e+4271, c)
	b = m.M
	r = 6
	*(*uint8)(unsafe.Add(b, uint32(d)+288)) = uint8(r)
	*(*float64)(unsafe.Add(b, uint32(d)+280)) = base.F64_convert_i32_u(cN)
	Fn10056(m, c)
	b = m.M
	cO = Fn10113(m, e+4272, c)
	b = m.M
	*(*uint8)(unsafe.Add(b, uint32(d)+240)) = uint8(r)
	*(*float64)(unsafe.Add(b, uint32(d)+232)) = base.F64_convert_i32_u(cO)
	Fn10056(m, c)
	b = m.M
	cP = Fn10113(m, e+4273, c)
	b = m.M
	*(*uint8)(unsafe.Add(b, uint32(d)+144)) = uint8(r)
	*(*float64)(unsafe.Add(b, uint32(d)+136)) = base.F64_convert_i32_u(cP)
	Fn10056(m, c)
	b = m.M
	cQ = Fn10113(m, e+4274, c)
	b = m.M
	*(*uint8)(unsafe.Add(b, uint32(d)+256)) = uint8(r)
	*(*float64)(unsafe.Add(b, uint32(d)+248)) = base.F64_convert_i32_u(cQ)
	Fn10056(m, c)
	b = m.M
	bu = int64(*(*uint32)(unsafe.Add(b, uint32(a)+3224)))
	if bu == 6 {
		bw = bu
		goto o
	}
	bv = 6
	cR = Fn10113(m, e+4275, 0)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = bv
	*(*float64)(unsafe.Add(b, uint32(a)+3216)) = base.F64_convert_i32_u(cR)
	bw = bv
o:
	ei = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ej
	Fn10157(m, a+3200, a+80, 376, 4371216)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = by
	bz = 4645322278144311296
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = bz
	bA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bA
	ek = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = el
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bx
	Fn9136(m, a+3200, a+64, a+48, a+32, 0)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if base.I32_wrap_i64(bw) != 6 {
		goto p
	}
	eC = *(*float64)(unsafe.Add(b, uint32(a)+3216))
	bC = eC
q:
	w = 6
	*(*uint8)(unsafe.Add(b, uint32(d)+272)) = uint8(w)
	*(*float64)(unsafe.Add(b, uint32(d)+264)) = bC
	Fn10056(m, c)
	b = m.M
	cV = Fn10113(m, e+4276, c)
	b = m.M
	*(*uint8)(unsafe.Add(b, uint32(d)+192)) = uint8(w)
	*(*float64)(unsafe.Add(b, uint32(d)+184)) = base.F64_convert_i32_u(cV)
	Fn10056(m, c)
	b = m.M
	cW = *(*int32)(unsafe.Add(b, uint32(l4)+8))
	if cW != 0 {
		goto r
	}
	Fn10017(m, 42, 96824)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
p:
	cU = Fn10113(m, e+4275, 0)
	b = m.M
	bC = base.F64_convert_i32_u(cU)
	goto q
r:
	em = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = em
	en = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a))) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ep
	Fn9166(m, a+3200, a+16, 96504, a, 4371720, 1)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bB = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bB
	*(*int64)(unsafe.Add(b, uint32(l0))) = bB
	m.G0 = a + 5328
	return
}
func Fn4428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cw, b, cx, cy, au, c, l, cz, n, P, cA, av, aw, ax, cB, cC int32
	var ay, o, cD, p, Q, cE, az, aA, aB, cF, cG, aC, q, cH, r, R int32
	var cI, aD, aE, aF, cJ, cK, cL, cM, f, cN, cO, cP, cQ, cR, cS, aG int32
	var aH, cT, aI, aJ, aK, cU, cV, aL, aM, aN, cW, aO, aP, aQ, aR, j int32
	var cX, s, S, cY, aS, aT, aU, aV, cZ, aW, t, c0, u, T, c1, aX int32
	var aY, aZ, c2, c3, c4, c5, c6, c7, a0, k, c8, v, U, c9, a1, a2 int32
	var a3, a4, da, a5, w, db, x, V, dc, a6, a7, a8, dd, de, df, dg int32
	var a9, y, dh, z, W, di, ba, bb, bc, dj, dk, bd, A, dl, B, X int32
	var dm, be, bf, bg, dn, do, dp, bh, C, dq, D, Y, dr, bi, bj, bk int32
	var ds, dt, du, dv, bl, E, dw, F, Z, dx, bm, bn, bo, dy, dz, bp int32
	var G, dA, H, aa, dB, bq, br, bs, dC, dD, dE, bt, I, dF, J, ab int32
	var dG, bu, bv, bw, dH, dI, bx, K, dJ, L, ac, dK, by, bz, bA, dL int32
	var dM, dN, dO, dP, dQ int32
	var d, dR, dS, dT, dU, dV, dW, ad, ae, bB, bC, dX, dY, dZ, d0, d1 int64
	var d2, bD, bE, d3, d4, d5, d6, d7, d8, d9, ea, af, ag, bF, bG, eb int64
	var ec, bH, bI, ed, ee, bJ, ef, eg, eh, bK, ei, bL, ej, ek, bM, el int64
	var em, en, eo, ep, eq, er, es, et, bN, ah, bO, eu, ev, ew, ex, ey int64
	var ez, eA, eB, eC, N, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN int64
	var bP, bQ, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, bR, eY, bS, bT int64
	var eZ, bU, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, ai, aj int64
	var bV, bW, fc, fd, fe, ff, bX, fg, fh, fi, fj, fk, fl, bY, bZ, fm int64
	var fn, fo, fp, fq, fr, fs, ft, b0, b1, fu, fv, b2, b3, fw, fx, fy int64
	var fz, fA, fB, fC, fD, fE, fF, ak, al, b4, O, b5, fG, fH, fI, fJ int64
	var am, fK, fL, fM, fN, fO, fP, fQ, b6, b7, fR, fS, fT, fU, fV, fW int64
	var fX, fY, b8, b9, fZ, f0, ca, cb, f1, f2, f3, f4, f5, f6, f7, f8 int64
	var f9, ga, an, ao, cc, cd, gb, gc, gd, ge, gf, gg, gh, gi, ce, cf int64
	var gj, gk, cg, ch, gl, gm, gn, gp, gq, gr, ci int64
	var gs, gt, gu, gv, gw, gx, cj, gy, gz, gA, gB, e, ck, ap, cl, g float64
	var cm, aq, cn, gC, h, co, ar, cp, i, cq, as, cr, at, gD, gE, gF float64
	var gG, gH, gI, gJ, gK, cs, ct, gL, gM, gN, gO, gP, gQ, cu, cv, gR float64
	var gS, gT, gU, gV, gW, gX, gY float64
	cw = m.G0
	b = cw - 3552
	m.G0 = b
	if 33030144 <= uint32(b+1472) {
		goto d
	}
	cx = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cx-(b+1472)) < 131073 {
		goto d
	}
	Fn8678(m, b+1472)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
d:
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
	dR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dS
	au = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	gs = *(*float64)(unsafe.Add(a, uint32(l3)))
	dT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dT == 7 {
		goto w
	}
	l = au
x:
	if l == 0 {
		n = au
		goto y
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = cz
y:
	if n == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[30])))
	if int32(uint32(P)>>16) != n {
		goto e
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	av = c + cA
	aw = P & 65535
	ax = aw << 3
	dU = int64(*(*uint8)(unsafe.Add(a, uint32(av+aw+ax&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = dU
	gt = *(*float64)(unsafe.Add(a, uint32(av+ax+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = gt
z:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ad
	bB = 4683238386872352768
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bB
	bC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ae
	dX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bB
	Fn9870(m, b+3536, b+1152, b+1136, b+1120)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	ay = 0
	gu = *(*float64)(unsafe.Add(a, uint32(l3)))
	dZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dZ == 7 {
		goto A
	}
	o = ay
B:
	if o == 0 {
		p = ay
		goto C
	}
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = cD
C:
	if p == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[31])))
	if int32(uint32(Q)>>16) != p {
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	az = c + cE
	aA = Q & 65535
	aB = aA << 3
	d0 = int64(*(*uint8)(unsafe.Add(a, uint32(az+aA+aB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = d0
	gv = *(*float64)(unsafe.Add(a, uint32(az+aB+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = gv
D:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bD
	d3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d4
	Fn9881(m, b+3536, b+1088, b+1072)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = d6
	aC = 0
	gw = *(*float64)(unsafe.Add(a, uint32(l3)))
	d7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if d7 == 7 {
		goto E
	}
	q = aC
F:
	if q == 0 {
		r = aC
		goto G
	}
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = cH
G:
	if r == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[32])))
	if int32(uint32(R)>>16) != r {
		goto g
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	aD = c + cI
	aE = R & 65535
	aF = aE << 3
	d8 = int64(*(*uint8)(unsafe.Add(a, uint32(aD+aE+aF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = d8
	gx = *(*float64)(unsafe.Add(a, uint32(aD+aF+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = gx
H:
	af = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = af
	bF = 4630826316843712512
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bF
	bG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ag
	eb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bF
	Fn9870(m, b+3536, b+1040, b+1024, b+1008)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cL == 0 {
		goto I
	}
	bH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bH
	bI = 4691375460112662528
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bI
	ed = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bH
	Fn9303(m, b+1424, b+992, b+976, 1230706525)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 37
	cj = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = cj
	f = c + l1
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(f)+64)))
	gy = *(*float64)(unsafe.Add(a, uint32(f)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bJ
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ef
	Fn10157(m, b+1376, b+960, 442360, 6218376)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eh
	Fn10157(m, b+1360, b+944, 442488, 6218448)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	gz = *(*float64)(unsafe.Add(a, uint32(f)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = gz
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(f)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bK
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ei
	gA = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	Fn10157(m, b+1328, b+928, 442360, 6218520)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ek
	Fn10157(m, b+1312, b+912, 442392, 6218592)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if base.I32_wrap_i64(bL) == 4 {
		goto J
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if bM&4294967295 != 4 {
		goto K
	}
J:
	el = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eo
	Fn9070(m, b+1296, 7, b+864, b+848)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	ah = ep
L:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	if base.I32_wrap_i64(bO) == 4 {
		goto M
	}
	if ah&4294967295 != 4 {
		goto N
	}
M:
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ex
	Fn9070(m, b+3536, 7, b+800, b+784)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	gC = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	N = ey
	at = gC
O:
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = at
	aR = 0
	gD = *(*float64)(unsafe.Add(a, uint32(l3)))
	eD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eD == 7 {
		goto P
	}
	j = aR
Q:
	if j == 0 {
		s = aR
		goto R
	}
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	s = cX
R:
	if s == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[33])))
	if int32(uint32(S)>>16) != s {
		goto h
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	aS = c + cY
	aT = S & 65535
	aU = 3
	aV = aT << (uint(aU) % 32)
	*(*float64)(unsafe.Add(a, uint32(aS+aV+S&65528)+8)) = at
	*(*uint8)(unsafe.Add(a, uint32(aS+aT+aV&524224))) = uint8(N)
	if uint32(base.I32_wrap_i64(N)) < uint32(aU) {
		goto i
	}
	Fn10056(m, j)
	a = m.M
i:
	eI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eJ
	aW = 0
	gE = *(*float64)(unsafe.Add(a, uint32(l3)))
	eK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eK == 7 {
		goto S
	}
	t = aW
T:
	if t == 0 {
		u = aW
		goto U
	}
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = c0
U:
	if u == 0 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[34])))
	if int32(uint32(T)>>16) != u {
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aX = c + c1
	aY = T & 65535
	aZ = aY << 3
	eL = int64(*(*uint8)(unsafe.Add(a, uint32(aX+aY+aZ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = eL
	gF = *(*float64)(unsafe.Add(a, uint32(aX+aZ+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = gF
V:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bP
	eO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eP
	Fn10157(m, b+1408, b+720, 127168, 3822576)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eT = *(*int64)(unsafe.Add(a, uint32(l3)))
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eS
	Fn9870(m, b+3536, b+704, b+688, b+672)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = eX
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(f)+64)))
	gG = *(*float64)(unsafe.Add(a, uint32(f)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bR
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eY
	Fn10157(m, b+3536, b+656, 442360, 3822648)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bS
	Fn10157(m, b+1392, b+640, 444608, 3822720)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+1464))
	if c7 == 0 {
		goto W
	}
	a0 = 0
	gH = *(*float64)(unsafe.Add(a, uint32(l3)))
	eZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eZ == 7 {
		goto X
	}
	k = a0
Y:
	if k == 0 {
		v = a0
		goto Z
	}
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	v = c8
Z:
	if v == 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[35])))
	if int32(uint32(U)>>16) != v {
		goto k
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	c9 = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	a1 = c + c9
	a2 = U & 65535
	a3 = 3
	a4 = a2 << (uint(a3) % 32)
	gI = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	*(*float64)(unsafe.Add(a, uint32(a1+a4+U&65528)+8)) = gI
	*(*uint8)(unsafe.Add(a, uint32(a1+a2+a4&524224))) = uint8(bU)
	if uint32(base.I32_wrap_i64(bU)) < uint32(a3) {
		goto l
	}
	Fn10056(m, k)
	a = m.M
l:
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = e7
	a5 = 0
	gJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	e8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if e8 == 7 {
		goto aa
	}
	w = a5
ab:
	if w == 0 {
		x = a5
		goto ac
	}
	db = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = db
ac:
	if x == 0 {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[36])))
	if int32(uint32(V)>>16) != x {
		goto m
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	a6 = c + dc
	a7 = V & 65535
	a8 = a7 << 3
	e9 = int64(*(*uint8)(unsafe.Add(a, uint32(a6+a7+a8&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = e9
	gK = *(*float64)(unsafe.Add(a, uint32(a6+a8+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = gK
ad:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ai
	bV = 4633500329122463744
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bV
	bW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aj
	fc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bV
	Fn9870(m, b+3536, b+576, b+560, b+544)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ff
	Fn10157(m, b+1456, b+528, 97168, 3822936)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if 1 < uint64(bX+-1) {
		goto ae
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	ct = float64(0)
	if base.F64_gt(cs, ct)|base.F64_lt(cs, ct) == 1 {
		goto n
	}
b:
	fA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fB
	bh = 0
	gP = *(*float64)(unsafe.Add(a, uint32(l3)))
	fC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fC == 7 {
		goto af
	}
	C = bh
ag:
	if C == 0 {
		D = bh
		goto ah
	}
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = dq
ah:
	if D == 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[37])))
	if int32(uint32(Y)>>16) != D {
		goto o
	}
	dr = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	bi = c + dr
	bj = Y & 65535
	bk = bj << 3
	fD = int64(*(*uint8)(unsafe.Add(a, uint32(bi+bj+bk&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = fD
	gQ = *(*float64)(unsafe.Add(a, uint32(bi+bk+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = gQ
ai:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ak
	b4 = 4633500329122463744
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = b4
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = O
	b5 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = al
	fG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b5
	Fn9876(m, b+3536, b+352, b+336, b+320, b+304)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fJ
	Fn10157(m, b+3536, b+288, 134776, 3823296)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = am
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fK
	if 1 < uint64(am+-1) {
		goto aj
	}
	cu = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	cv = float64(0)
	if base.F64_gt(cu, cv)|base.F64_lt(cu, cv) == 1 {
		goto p
	}
c:
	f5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = f6
	bt = 0
	gV = *(*float64)(unsafe.Add(a, uint32(l3)))
	f7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if f7 == 7 {
		goto ak
	}
	I = bt
al:
	if I == 0 {
		J = bt
		goto am
	}
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(c+I)+6)))
	J = dF
am:
	if J == 0 {
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[38])))
	if int32(uint32(ab)>>16) != J {
		goto q
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c+I)+12))
	bu = c + dG
	bv = ab & 65535
	bw = bv << 3
	f8 = int64(*(*uint8)(unsafe.Add(a, uint32(bu+bv+bw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = f8
	gW = *(*float64)(unsafe.Add(a, uint32(bu+bw+ab&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = gW
an:
	an = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = an
	cc = 4630967054332067840
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cc
	cd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	gb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cc
	Fn9870(m, b+3536, b+112, b+96, b+80)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ge
	bx = 0
	gX = *(*float64)(unsafe.Add(a, uint32(l3)))
	gf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gf == 7 {
		goto ao
	}
	K = bx
ap:
	if K == 0 {
		L = bx
		goto aq
	}
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+K)+6)))
	L = dJ
aq:
	if L == 0 {
		goto r
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+L<<2&28)+uint32(_consts[39])))
	if int32(uint32(ac)>>16) != L {
		goto r
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c+K)+12))
	by = c + dK
	bz = ac & 65535
	bA = bz << 3
	gg = int64(*(*uint8)(unsafe.Add(a, uint32(by+bz+bA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = gg
	gY = *(*float64)(unsafe.Add(a, uint32(by+bA+ac&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = gY
ar:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ce
	gj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gk
	Fn10157(m, b+3536, b+48, 127048, 3823728)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ch
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gn
	Fn9870(m, b+3536, b+32, b+16, b)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dO == 0 {
		goto as
	}
	gq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gr
at:
	m.G0 = b + 3552
	return
a:
	return
w:
	l = base.I32_trunc_sat_f64_u(gs)
	goto x
e:
	dV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dW
	Fn9162(m, b+3536, b+1168, 444072, 3822216)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto z
A:
	o = base.I32_trunc_sat_f64_u(gu)
	goto B
f:
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d2
	Fn9162(m, b+3536, b+1104, 444040, 3822288)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto D
E:
	q = base.I32_trunc_sat_f64_u(gw)
	goto F
g:
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ea
	Fn9162(m, b+3536, b+1056, 444056, 3822360)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto H
W:
	Fn10017(m, 42, 96824)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn10017(m, 42, 96824)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if bL == 1 {
		e = gA
		goto au
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = er
	Fn9067(m, b+3536, b+896)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	gB = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	e = gB
au:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto av
	}
	aH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
aw:
	if bM == 1 {
		aI = b + 1312
		goto ax
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = et
	Fn9067(m, b+3520, b+880)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	aI = b + 3520
ax:
	g = *(*float64)(unsafe.Add(a, uint32(aI)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto ay
	}
	aK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
az:
	bN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bN
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_s(aK | aH)
	ah = bN
	goto L
av:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		aG = 0
		goto aA
	}
	ck = float64(4.294967296e+09)
	ap = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), ck)), e)
	if base.F64_lt(ap, float64(0)) != 0 {
		goto aB
	}
	cl = ap
aC:
	aG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cl))
aA:
	aH = aG
	goto aw
aB:
	cl = base.F64_add(ap, ck)
	goto aC
ay:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		aJ = 0
		goto aD
	}
	cm = float64(4.294967296e+09)
	aq = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), cm)), g)
	if base.F64_lt(aq, float64(0)) != 0 {
		goto aE
	}
	cn = aq
aF:
	aJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cn))
aD:
	aK = aJ
	goto az
aE:
	cn = base.F64_add(aq, cm)
	goto aF
N:
	if bO == 1 {
		aL = b + 1424
		goto aG
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eA
	Fn9067(m, b+3536, b+832)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	aL = b + 3536
aG:
	h = *(*float64)(unsafe.Add(a, uint32(aL)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto aH
	}
	aN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
aI:
	if ah == 1 {
		aO = b + 1296
		goto aJ
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eC
	Fn9067(m, b+3520, b+816)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	aO = b + 3520
aJ:
	i = *(*float64)(unsafe.Add(a, uint32(aO)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto aK
	}
	aQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
aL:
	N = 1
	at = base.F64_convert_i32_s(aQ | aN)
	goto O
aH:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		aM = 0
		goto aM
	}
	co = float64(4.294967296e+09)
	ar = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), co)), h)
	if base.F64_lt(ar, float64(0)) != 0 {
		goto aN
	}
	cp = ar
aO:
	aM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cp))
aM:
	aN = aM
	goto aI
aN:
	cp = base.F64_add(ar, co)
	goto aO
aK:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		aP = 0
		goto aP
	}
	cq = float64(4.294967296e+09)
	as = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), cq)), i)
	if base.F64_lt(as, float64(0)) != 0 {
		goto aQ
	}
	cr = as
aR:
	aP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cr))
aP:
	aQ = aP
	goto aL
aQ:
	cr = base.F64_add(as, cq)
	goto aR
P:
	j = base.I32_trunc_sat_f64_u(gD)
	goto Q
h:
	eE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eH
	Fn9166(m, b+3536, b+768, 444232, b+752, 3822432, 1)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto i
S:
	t = base.I32_trunc_sat_f64_u(gE)
	goto T
j:
	eM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eN
	Fn9162(m, b+3536, b+736, 443768, 3822504)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto V
X:
	k = base.I32_trunc_sat_f64_u(gH)
	goto Y
k:
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e3
	Fn9166(m, b+3536, b+624, 444232, b+608, 3822792, 1)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto l
aa:
	w = base.I32_trunc_sat_f64_u(gJ)
	goto ab
m:
	fa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fb
	Fn9162(m, b+3536, b+592, 444056, 3822864)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto ad
n:
	a9 = 0
	gL = *(*float64)(unsafe.Add(a, uint32(l3)))
	fi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fi == 7 {
		goto aS
	}
	y = a9
aT:
	if y == 0 {
		z = a9
		goto aU
	}
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = dh
aU:
	if z == 0 {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[40])))
	if int32(uint32(W)>>16) != z {
		goto s
	}
	di = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	ba = c + di
	bb = W & 65535
	bc = bb << 3
	fj = int64(*(*uint8)(unsafe.Add(a, uint32(ba+bb+bc&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = fj
	gM = *(*float64)(unsafe.Add(a, uint32(ba+bc+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = gM
aV:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bY
	fm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fn
	Fn9881(m, b+3536, b+480, b+464)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fp
	bd = 0
	gN = *(*float64)(unsafe.Add(a, uint32(l3)))
	fq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fq == 7 {
		goto aW
	}
	A = bd
aX:
	if A == 0 {
		B = bd
		goto aY
	}
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = dl
aY:
	if B == 0 {
		goto t
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[41])))
	if int32(uint32(X)>>16) != B {
		goto t
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	be = c + dm
	bf = X & 65535
	bg = bf << 3
	fr = int64(*(*uint8)(unsafe.Add(a, uint32(be+bf+bg&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = fr
	gO = *(*float64)(unsafe.Add(a, uint32(be+bg+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = gO
aZ:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = b0
	fu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fv
	Fn10157(m, b+3536, b+432, 97168, 3823152)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = b3
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fy
	Fn9870(m, b+3536, b+416, b+400, b+384)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto b
ae:
	if bX == 0 {
		goto b
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fh
	dg = Fn10003(m, b+512)
	a = m.M
	if dg == 0 {
		goto b
	}
	goto n
aS:
	y = base.I32_trunc_sat_f64_u(gL)
	goto aT
s:
	fk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fl
	Fn9162(m, b+3536, b+496, 444040, 3823008)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto aV
aW:
	A = base.I32_trunc_sat_f64_u(gN)
	goto aX
t:
	fs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ft
	Fn9162(m, b+3536, b+448, 443768, 3823080)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto aZ
af:
	C = base.I32_trunc_sat_f64_u(gP)
	goto ag
o:
	fE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fF
	Fn9162(m, b+3536, b+368, 444056, 3823224)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto ai
p:
	bl = 0
	gR = *(*float64)(unsafe.Add(a, uint32(l3)))
	fN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fN == 7 {
		goto a0
	}
	E = bl
a1:
	if E == 0 {
		F = bl
		goto a2
	}
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = dw
a2:
	if F == 0 {
		goto u
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[42])))
	if int32(uint32(Z)>>16) != F {
		goto u
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	bm = c + dx
	bn = Z & 65535
	bo = bn << 3
	fO = int64(*(*uint8)(unsafe.Add(a, uint32(bm+bn+bo&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = fO
	gS = *(*float64)(unsafe.Add(a, uint32(bm+bo+Z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = gS
a3:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b6
	fR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fS
	Fn9881(m, b+3536, b+240, b+224)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	fT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fU
	bp = 0
	gT = *(*float64)(unsafe.Add(a, uint32(l3)))
	fV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fV == 7 {
		goto a4
	}
	G = bp
a5:
	if G == 0 {
		H = bp
		goto a6
	}
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(c+G)+6)))
	H = dA
a6:
	if H == 0 {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[43])))
	if int32(uint32(aa)>>16) != H {
		goto v
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c+G)+12))
	bq = c + dB
	br = aa & 65535
	bs = br << 3
	fW = int64(*(*uint8)(unsafe.Add(a, uint32(bq+br+bs&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = fW
	gU = *(*float64)(unsafe.Add(a, uint32(bq+bs+aa&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = gU
a7:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = b8
	fZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f0
	Fn10157(m, b+3536, b+192, 134776, 3823512)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cb
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	f4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f3
	Fn9870(m, b+3536, b+176, b+160, b+144)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto c
aj:
	if am == 0 {
		goto c
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fM
	dv = Fn10003(m, b+272)
	a = m.M
	if dv == 0 {
		goto c
	}
	goto p
a0:
	E = base.I32_trunc_sat_f64_u(gR)
	goto a1
u:
	fP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fQ
	Fn9162(m, b+3536, b+256, 444040, 3823368)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto a3
a4:
	G = base.I32_trunc_sat_f64_u(gT)
	goto a5
v:
	fX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fY
	Fn9162(m, b+3536, b+208, 443768, 3823440)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto a7
ak:
	I = base.I32_trunc_sat_f64_u(gV)
	goto al
q:
	f9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ga
	Fn9162(m, b+3536, b+128, 444056, 3823584)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto an
ao:
	K = base.I32_trunc_sat_f64_u(gX)
	goto ap
r:
	gh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gi
	Fn9162(m, b+3536, b+64, 444624, 3823656)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto ar
as:
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ci
	*(*int64)(unsafe.Add(a, uint32(l0))) = ci
	goto at
}
func Fn5018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bV, b, bW, bX, d, ab, v, i, bY, bZ, b0, ac, b1, ad, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, K int32
	var cj, ck, L, cl, cm, ae, af, ag, N, cn, co, cp, cq, cr, cs, ct int32
	var cu, cv, cw, ah, A, B, ai, cx, aj, w, cy, ak, O, P, Q, cz int32
	var cA, cB, C, R, al, am, cC, an, cD, cE, S, T, U, ao, ap, aq int32
	var ar, cF, as, at, V, D, cG, cH, cI, cJ, j, au, cK, E, av, o int32
	var cL, cM, cN, aw, cO, cP, cQ, cR, ax, cS, ay, cT, cU, cV, az, p int32
	var cW, aA, cX, cY, cZ, aB, e, c0, c1, aC, c2, c3, c4, aD, g, c5 int32
	var aE, c6, c7, c8, c9, aF, q, da, aG, db, dc, dd, aH, f, de, df int32
	var aI, dg, dh, di, aJ, h, dj, aK, dk, dl, F, G, aL, dm, dn int32
	var c, aM, aN, r, aO, aP, aQ, do, dp, dq, dr, s, aR, aS, aT, aU int64
	var ds, W, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, H, dD, dE, dF int64
	var dG, dH, dI, dJ, dK, dL, dM, aV, dN, dO, dP, dQ, dR, dS, dT, dU int64
	var dV, dW, aW, dX, dY, dZ, d0, aX, aY, aZ, a0, d1, d2, a1, d3, d4 int64
	var I, d5, d6, d7, d8, d9, ea, eb, a2, a3, t, a4, a5, X, ec, ed int64
	var a6, a7, a8, a9, ba, ee, ef, eg, bb, bc, bd, be, bf, bg, eh, ei int64
	var ej, ek, el, em, bh, en, eo, ep, bi, eq, er, es, k, et, eu, ev int64
	var ew, u, ex, ey, ez, eA, eB, eC, bj, l, bk, bl, eD, bm, eE, eF int64
	var eG, eH, bn, n, bo, bp, eI, bq, eJ, eK, eL, x, br, bs, bt, bu int64
	var bv, eM, eN, bw, bx, eO, eP, eQ, eR, eS, eT, eU, by, eV, eW, eX int64
	var eY, eZ, e0, e1, bz, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc int64
	var fd, fe, bA, bB, bC, ff, fg, fh, fi, fj, fk, fl, fm, fn, bD, fo int64
	var fp, fq, fr, fs, ft, bE, fu, fv, fw, fx, bF, fy, fz, fA, fB, fC int64
	var bG, fD, fE, fF, fG, fH int64
	var fI, fJ, y, z, fK, fL, bH, bI, bJ, bK, bL, bM, J, bN, fM, bO float64
	var Y, Z, bP, aa, bQ, bR, fN, bS, fO, fP, bT, fQ, bU, fR, fS, fT float64
	bV = m.G0
	b = bV - 3984
	m.G0 = b
	if 33030144 <= uint32(b+1936) {
		goto h
	}
	bW = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bW-(b+1936)) < 131073 {
		goto h
	}
	Fn8678(m, b+1936)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
h:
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = 3
	v = Fn10114(m, l1, ab)
	a = m.M
	i = d + v
	fI = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = fI
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+32)) = uint8(aM)
	if uint32(base.I32_wrap_i64(aM)) < uint32(ab) {
		goto o
	}
	Fn10056(m, v)
	a = m.M
o:
	aN = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aN
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = r
	aO = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = r
	aP = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = r
	Fn8869(m, b+1920, b+1224, b+1208, b+1192)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	fJ = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = fJ
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(aQ)
	if uint32(base.I32_wrap_i64(aQ)) < 3 {
		goto p
	}
	Fn10056(m, v)
	a = m.M
p:
	do = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dp
	Fn10157(m, b+1904, b+1176, 594632, 6006264)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dr
	Fn10157(m, b+1888, b+1160, 137896, 6006336)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = s
	ac = *(*int32)(unsafe.Add(a, _consts[4]))
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	y = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	aS = aR + -1
	if 3 < uint64(aS) {
		goto b
	}
	switch base.I32_wrap_i64(aS) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto q
	}
	aT = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(aT) {
		goto r
	}
	aU = aT
s:
	W = aU
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = W
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dy
	ad = 1
	Fn9927(m, b+1872, 2, ac+7355, b+1144, b1, b+1128, b+1112, ad, b+1544)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dA
	Fn9115(m, b+1856, b+1096)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dC
	Fn10116(m, b+1080)
	a = m.M
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = H
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dE
	b4 = Fn9956(m, b+1064, b+1048, 0)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 != 0 {
		L = ad
		goto t
	}
	z = float64(0)
u:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dG
	Fn9957(m, b+1512, b+1032)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	fK = *(*float64)(unsafe.Add(a, uint32(b)+1512))
	b7 = Fn9958(m, b+1016)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 == 0 {
		aV = dJ
		bH = fK
		goto v
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dL
	Fn9477(m, b+1512, b+1000)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	fL = *(*float64)(unsafe.Add(a, uint32(b)+1512))
	aV = dM
	bH = fL
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aV
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = bH
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dO
	Fn10157(m, b+1808, b+984, 694200, 6006408)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dQ
	Fn10157(m, b+1792, b+968, 183536, 6006480)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dS
	Fn10157(m, b+1776, b+952, 593888, 6006552)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dW
	Fn9886(m, b+1824, b+936, b+920)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	if 1 < uint64(aW+-1) {
		goto w
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	bJ = float64(0)
	if base.F64_gt(bI, bJ)|base.F64_lt(bI, bJ) == 1 {
		goto j
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = z
	bK = float64(0)
	if base.F64_gt(z, bK)|base.F64_lt(z, bK) != 0 {
		J = z
		goto x
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	if 1 < uint64(a1+-1) {
		goto y
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	bM = float64(0)
	K = base.F64_gt(bL, bM) | base.F64_lt(bL, bM) ^ 1
k:
	J = base.F64_convert_i32_u(K)
x:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = I
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = I
	cj = Fn9956(m, b+808, b+792, 0)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj == 0 {
		z = J
		goto u
	}
	bN = float64(0)
	L = base.F64_gt(J, bN) | base.F64_lt(J, bN) ^ 1
t:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	if d7 != 0 {
		goto z
	}
	fM = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	if base.I32_trunc_sat_f64_u(fM) == 0 {
		goto A
	}
z:
	Fn10117(m)
	a = m.M
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d9
	Fn9116(m, b+1512, b+776)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
A:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eb
	Fn8796(m, b+1496, b+760)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+1496))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	if a2 != 1 {
		goto B
	}
	ae = base.F64_eq(bO, float64(0))
C:
	if (ae|L)&1 == 0 {
		goto l
	}
D:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
E:
	m.G0 = b + 3984
	return
a:
	return
b:
	W = aR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
	goto i
q:
	if base.F64_ge(y, float64(0)) == 0 {
		goto F
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto b
	}
F:
	ds = Fn9997(m, y)
	a = m.M
	W = ds
	goto i
r:
	aU = 9221120237041090560
	goto s
j:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d0
	Fn10157(m, b+1512, b+888, 183536, 6006624)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aX
	Fn10157(m, b+1512, b+872, 111736, 6006696)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = a0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aZ
	Fn9887(m, b+1512, b+856, b+840)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto c
w:
	if aW == 0 {
		goto c
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dY
	ce = Fn10003(m, b+904)
	a = m.M
	if ce == 0 {
		goto c
	}
	goto j
y:
	if base.B2i32(a1 == 0) != 0 {
		K = 1
		goto k
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d4
	ci = Fn10003(m, b+824)
	a = m.M
	K = base.B2i32(ci == 0)
	goto k
l:
	af = 0
	ag = Fn10106(m, af, 2)
	a = m.M
	N = d + ag
	*(*int32)(unsafe.Add(a, uint32(N))) = af
	a3 = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = a3
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(ag)
	a4 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = a4
	a5 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = t
	Fn9121(m, b+1512, b+744, b+728, b+712)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+1512))
	X = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*uint8)(unsafe.Add(a, uint32(i)+48)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = Y
	if uint32(base.I32_wrap_i64(X)) < 3 {
		goto G
	}
	Fn10056(m, v)
	a = m.M
G:
	ec = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ed
	Fn10157(m, b+1512, b+696, 594632, 6006768)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a6
	Fn10157(m, b+1512, b+680, 137896, 6006840)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = a8
	cq = Fn10113(m, ac+7916, v)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(cq)
	ba = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ba
	cr = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ba
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eg
	Fn5010(m, b+1512, cr, b+664, b+648)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if ct == 0 {
		goto H
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bc
	bd = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bd
	be = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = be
	Fn9303(m, b+1512, b+632, b+616, -378767545)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bf
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ek
	Fn9870(m, b+1512, b+600, b+584, b+568)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	aj = cw
I:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = Y
	w = d + base.I32_trunc_sat_f64_u(Y)
	cy = *(*int32)(unsafe.Add(a, uint32(w)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	O = cy
	P = ak
	Q = ak
J:
	if P != Q {
		goto K
	}
	C = O
	R = P
L:
	al = d + R
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am <= C {
		goto M
	}
	cC = *(*int32)(unsafe.Add(a, uint32(al)+4))
	an = C << 3
	cD = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(d+cD)+4))
	S = C
	T = d + (cC + an)
	U = d + (cE + an)
N:
	k = *(*int64)(unsafe.Add(a, uint32(T)))
	if k != -1 {
		goto O
	}
	ao = 8
	ap = S + 1
	if am != ap {
		S = ap
		T = T + ao
		U = U + ao
		goto N
	}
M:
	et = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eu
	goto E
B:
	if base.I32_wrap_i64(a2) == 1 {
		goto P
	}
	if L != 0 {
		goto D
	}
	goto l
P:
	ae = base.B2i32(base.I32_trunc_sat_f64_u(bO) == 0)
	goto C
H:
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	A = Fn10049(m, ah, 72)
	a = m.M
	B = d + A
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = A + 16
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = ai
	el = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = em
	Fn10109(m, A, ai, b+552)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = base.F64_convert_i32_u(A)
	bh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bh
	en = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ep
	Fn9301(m, b+1512, b+536, b+520)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aj = ah
	goto I
K:
	*(*float64)(unsafe.Add(a, uint32(b)+1400)) = base.F64_convert_i32_s(Q)
	bi = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bi
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bi
	es = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = es
	cz = Fn8894(m, b+504, b+488, O)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(w)))
	C = cz
	R = cB
	goto L
O:
	if 18444492273895866367 < uint64(k) {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = k
m:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ew
	u = *(*int64)(unsafe.Add(a, uint32(U)))
	if 18444492273895866367 < uint64(u) {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = u
n:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ey
	cF = 2
	as = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(as<<1)+uint32(_consts[11]))))
	V = as * 12
	D = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[12])))
	cG = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[13])))
	if uint32(cG) <= uint32(D) {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[12]))) = D + at
	cH = *(*int32)(unsafe.Add(a, _consts[14]))
	cI = 72
	*(*uint8)(unsafe.Add(a, uint32(cH+int32(uint32(D)>>4)))) = uint8(cI)
	j = D
T:
	au = 0
	cK = *(*int32)(unsafe.Add(a, _consts[0]))
	E = cK + j
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(E))) = au
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eA
	av = 0
	Fn10109(m, j, av, b+472)
	a = m.M
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eC
	Fn10109(m, j, 1, b+456)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 72
	Z = base.F64_convert_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = Z
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bj
	o = d + j
	cL = *(*int32)(unsafe.Add(a, uint32(o)))
	if cL == av {
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if cM == 0 {
		goto d
	}
	cN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+cN)))
	if l == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(l) {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = l
e:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bl
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = eD
	if base.I32_wrap_i64(bl) != 0 {
		goto V
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1384)) = Z
	bm = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bm
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eE
	Fn9424(m, b+1512, b+440, 0)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = eG
V:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = eH
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bn
	bP = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	cP = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(cP) < 2 {
		goto f
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(cQ) <= 1 {
		goto f
	}
	cR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+cR)+8))
	if n == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(n) {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = n
g:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bp
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = eI
	if base.I32_wrap_i64(bp) != 0 {
		goto X
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1368)) = Z
	bq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bq
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eJ
	Fn9424(m, b+1512, b+424, 1)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = eL
X:
	x = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = x
	br = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = br
	ay = base.I32_wrap_i64(bn)
	aa = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	cT = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if cT == 0 {
		goto Y
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bt
	bu = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bu
	bv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bv
	Fn9303(m, b+1744, b+408, b+392, -378767545)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eN
	Fn10157(m, b+1512, b+376, 111736, 6007848)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bw
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+1512))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = bQ
	az = 2
	Fn9120(m, b+1712, az)
	a = m.M
	bR = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	p = d + base.I32_trunc_sat_f64_u(bR)
	cW = 195
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(cW)
	*(*uint8)(unsafe.Add(a, uint32(p)+17)) = uint8(ay)
	*(*float64)(unsafe.Add(a, uint32(p)+32)) = bP
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = 4693349152203997184
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(az)
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	if aA != 0 {
		goto Z
	}
	cX = Fn10115(m, 883400)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1336)) = base.F64_convert_i32_u(cX)
	bx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bx
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eQ
	Fn9394(m, b+1512, b+360, 2597280, b+344)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
aa:
	eR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	Fn10157(m, b+1696, b+328, 128032, 6007920)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	fN = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	aB = 5
	Fn9120(m, b+1680, aB)
	a = m.M
	bS = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	e = d + base.I32_trunc_sat_f64_u(bS)
	c0 = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(c0)
	c1 = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(c1)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(eT)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(eU)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = bR
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4693360284759228416
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = aa
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = fN
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	if aC != 0 {
		goto ab
	}
	c2 = Fn10115(m, 883432)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1320)) = base.F64_convert_i32_u(c2)
	by = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = by
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eX
	Fn9394(m, b+1512, b+312, 2597352, b+296)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
ac:
	eY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	Fn10157(m, b+1664, b+280, 128032, 6007992)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	fO = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	aD = 4
	Fn9120(m, b+1648, aD)
	a = m.M
	fP = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	g = d + base.I32_trunc_sat_f64_u(fP)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(e0)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bw)
	c5 = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(c5)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(e1)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = bQ
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = bS
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = fO
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	if aE != 0 {
		goto ad
	}
	c6 = Fn10115(m, 883488)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1304)) = base.F64_convert_i32_u(c6)
	bz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bz
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e4
	Fn9394(m, b+1512, b+264, 2597424, b+248)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
ae:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fa
	Fn9870(m, b+1512, b+232, b+216, b+200)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fc
af:
	dn = *(*int32)(unsafe.Add(a, uint32(w)))
	O = S + 1
	P = dn
	Q = R
	goto J
Q:
	if k&4398046511104 != 0 {
		aq = b + 1512
		*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1512)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto m
R:
	if u&4398046511104 != 0 {
		ar = b + 1512
		*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ar))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1512)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto n
S:
	cJ = Fn10019(m, at, 72)
	a = m.M
	j = cJ
	goto T
d:
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bk
	goto e
U:
	if l&4398046511104 != 0 {
		aw = b + 1512
		*(*int64)(unsafe.Add(a, uint32(aw)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1512)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto e
f:
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bo
	goto g
W:
	if n&4398046511104 != 0 {
		ax = b + 1512
		*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ax))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1512)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto g
Y:
	fd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fe
	Fn10157(m, b+1512, b+184, 111736, 6008064)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bA
	aF = 2
	Fn9120(m, b+1728, aF)
	a = m.M
	bT = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	q = d + base.I32_trunc_sat_f64_u(bT)
	da = 195
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(da)
	*(*uint8)(unsafe.Add(a, uint32(q)+17)) = uint8(ay)
	*(*float64)(unsafe.Add(a, uint32(q)+32)) = bP
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = 4693349152203997184
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(aF)
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	if aG != 0 {
		goto ag
	}
	db = Fn10115(m, 883536)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1288)) = base.F64_convert_i32_u(db)
	bC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bC
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fh
	Fn9394(m, b+1512, b+168, 2597496, b+152)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = aa
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	fj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fk
	Fn10157(m, b+1512, b+136, 128032, 6008136)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	fQ = *(*float64)(unsafe.Add(a, uint32(b)+1512))
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	aH = 5
	Fn9120(m, b+1512, aH)
	a = m.M
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fn
	bU = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	f = d + base.I32_trunc_sat_f64_u(bU)
	de = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(de)
	df = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(df)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(fi)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(fl)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = bT
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4693360284759228416
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = aa
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = fQ
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	if aI != 0 {
		goto ai
	}
	dg = Fn10115(m, 883568)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1272)) = base.F64_convert_i32_u(dg)
	bD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bD
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fq
	Fn9394(m, b+1512, b+120, 2597568, b+104)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
aj:
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	fs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ft
	Fn10157(m, b+1512, b+88, 128032, 6008208)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bE
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fu
	fR = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	aJ = 4
	Fn9120(m, b+1512, aJ)
	a = m.M
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fw
	fS = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	h = d + base.I32_trunc_sat_f64_u(fS)
	fT = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = fT
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(fr)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(fx)
	dj = 7
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(dj)
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(bE)
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = bU
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = fR
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aJ)
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	if aK != 0 {
		goto ak
	}
	dk = Fn10115(m, 883624)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1256)) = base.F64_convert_i32_u(dk)
	bF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fA
	Fn9394(m, b+1512, b+72, 2597640, b+56)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
al:
	F = Fn10049(m, aj, 72)
	a = m.M
	G = d + F
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = F + 16
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = aL
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fC
	Fn10109(m, F, aL, b+40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1240)) = base.F64_convert_i32_u(F)
	bG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bG
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fF
	Fn9301(m, b+1512, b+24, b+8)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fH
	goto af
Z:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(aA)
	goto aa
ab:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(aC)
	goto ac
ad:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(aE)
	goto ae
ag:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(aG)
	goto ah
ai:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(aI)
	goto aj
ak:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(aK)
	goto al
}
func Fn8161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var bF, a, bG, bH, bI, bJ, bK, bL, bM, e, Y, C, l, Z, bN, bO int32
	var aa, bP, D, bQ, bR, bS, ab, bT, bU, bV, bW, w, x, bX, ac, bY int32
	var bZ, ad, E, b0, b1, b2, ae, b3, b4, b5, F, b6, b7, b8, af, G int32
	var d, ag, b9, ca, ah, cb, H, cc, cd, ce, ai, cf, cg, ch, i, ci int32
	var cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, cU, aj, v, cV, ak, cW, cX, cY, al, o, cZ int32
	var am, c0, c1, c2, c3, c4, c5, c6 int32
	var c, c7, c8, c9, da, an, ao, db, dc, dd, de, I, q, df, dg, dh int64
	var di, r, ap, aq, dj, dk, dl, dm, dn, do, dp, ar, as, at, dq, au int64
	var dr, ds, J, av, aw, dt, du, ax, ay, K, az, dv, dw, dx, dy, dz int64
	var y, s, aA, aB, aC, dA, dB, aD, aE, dC, dD, dE, aF, L, dF, aG int64
	var dG, dH, aH, N, O, dI, dJ, dK, dL, aI, aJ, aK, dM, dN, dO, dP int64
	var dQ, f, g, t, dR, dS, dT, dU, u, aL, aM, dV, dW, dX, dY, dZ int64
	var aN, aO, d0, aP, d1, z, aQ, d2, d3, aR, aS, d4, d5, d6, d7, d8 int64
	var d9, aT, aU, ea, eb, aV, aW, ec, ed, aX, aY, aZ, p, ee, ef, eg int64
	var eh, ei, ej, n, j, ek, el, a0, a1, em, en, a2, a3, a4, a5, eo int64
	var ep, a6, eq, er, a7, a8, a9, ba, bb, es, et, eu, bc, bd, be, bf int64
	var ev, ew, bg, ex, ey, ez, eA, bh, bi, bj, bk, eB, eC, P, Q, bl int64
	var bm, eD, eE, A, eF, eG, eH, B, eI, eJ, eK, eL, eM, eN, eO, eP int64
	var eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, R, S, T, U, bn int64
	var bo, e1, e2, e3, e4, e5, e6, e7, e8, bp, bq, e9, fa, fb, br, fc int64
	var fd, fe, ff, fg, fh, fi, bs, fj, fk, fl, fm, fn, fo, fp int64
	var fq, fr, bt, bu, fs, ft, fu, fv, fw, fx, V, bv, fy, h, fz, bw float64
	var bx, fA, fB, by, k, fC, bz, bA, bB, fD, bC, bD, W, fE, X, bE float64
	var fF, fG, fH float64
	bF = m.G0
	a = bF - 3872
	m.G0 = a
	if 33030144 <= uint32(a+1824) {
		goto r
	}
	bG = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(bG-(a+1824)) < 131073 {
		goto r
	}
	Fn8678(m, a+1824)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
r:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = c
	c7 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = c8
	Fn10157(m, a+1808, a+1232, 127048, 5123400)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = da
	Fn10157(m, a+1792, a+1216, 622128, 5123472)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	an = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = an
	fq = *(*float64)(unsafe.Add(b, uint32(a)+1792))
	ao = int64(*(*uint32)(unsafe.Add(b, uint32(a)+1800)))
	if ao == 72 {
		goto y
	}
	db = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = dc
	Fn9115(m, a+1776, a+1200)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = de
	Fn10116(m, a+1184)
	b = m.M
y:
	bL = 0
	bM = *(*int32)(unsafe.Add(b, _consts[4]))
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	Y = base.I32_trunc_sat_f64_u(fq)
	C = e + Y
	I = 0
	l = bL
s:
	if ao != 72 {
		goto z
	}
	Z = *(*int32)(unsafe.Add(b, uint32(C)))
	if Z <= l {
		goto d
	}
	if uint32(Z) <= uint32(l) {
		goto e
	}
	bN = *(*int32)(unsafe.Add(b, uint32(C)+8))
	if uint32(bN) <= uint32(l) {
		goto e
	}
	bO = *(*int32)(unsafe.Add(b, uint32(C)+4))
	q = *(*int64)(unsafe.Add(b, uint32(e+bO+l<<3)))
	if q == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(q) {
		goto A
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = q
f:
	at = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = at
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = dq
	if base.I32_wrap_i64(at) != 0 {
		goto B
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = base.F64_convert_i32_u(Y)
	au = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = au
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = dr
	Fn9424(m, a+1744, a+1120, l)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
B:
	w = l + 1
g:
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = ds
	J = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = J
	av = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = av
	x = base.I32_wrap_i64(av)
	if uint32(x+-80) < 12 {
		aA = J
		goto t
	}
	ft = *(*float64)(unsafe.Add(b, uint32(a)+1760))
	aw = 0
	if x == 72 {
		y = aw
		goto h
	}
	if x == 195 {
		y = aw
		goto h
	}
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = du
	Fn9115(m, a+1456, a+1104)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = ax
	Fn10116(m, a+1088)
	b = m.M
	fu = *(*float64)(unsafe.Add(b, uint32(a)+1744))
	ac = base.I32_trunc_sat_f64_u(fu)
	K = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	az = K & 4294967295
	if az != 0 {
		goto C
	}
	if ac == 0 {
		y = K
		goto h
	}
C:
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = dw
	Fn8912(m, a+1456, a+1056)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = dy
	Fn9207(m, a+1456, a+1040)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	fv = *(*float64)(unsafe.Add(b, uint32(a)+1456))
	V = fv
	F = base.B2i32(az == 0) | base.B2i32(ac != 0)
	N = dz
	O = K
u:
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = N
	*(*float64)(unsafe.Add(b, uint32(a)+1728)) = V
	if O != 0 {
		goto D
	}
	if F == 0 {
		goto E
	}
D:
	Fn10117(m)
	b = m.M
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = dJ
	Fn9116(m, a+1456, a+960)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
E:
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = dL
	Fn10157(m, a+1456, a+944, 622176, 5123544)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aI = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = aJ
	bv = *(*float64)(unsafe.Add(b, uint32(a)+1456))
	*(*float64)(unsafe.Add(b, uint32(a)+1712)) = bv
	aK = aJ & 4294967295
	if aK == 72 {
		goto F
	}
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = dN
	Fn9115(m, a+1696, a+928)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = dP
	Fn10116(m, a+912)
	b = m.M
F:
	af = base.I32_trunc_sat_f64_u(bv)
	G = e + af
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	fy = *(*float64)(unsafe.Add(b, uint32(a)+1568))
	d = 0
	f = I
	g = dQ
	h = fy
b:
	if aK != 72 {
		goto G
	}
	ag = *(*int32)(unsafe.Add(b, uint32(G)))
	if ag <= d {
		goto i
	}
	if uint32(ag) <= uint32(d) {
		goto j
	}
	b9 = *(*int32)(unsafe.Add(b, uint32(G)+8))
	if uint32(b9) <= uint32(d) {
		goto j
	}
	ca = *(*int32)(unsafe.Add(b, uint32(G)+4))
	t = *(*int64)(unsafe.Add(b, uint32(e+ca+d<<3)))
	if t == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(t) {
		goto H
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = t
k:
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = aO
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = d0
	if base.I32_wrap_i64(aO) != 0 {
		goto I
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1360)) = base.F64_convert_i32_u(af)
	aP = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = aP
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = d1
	Fn9424(m, a+1664, a+848, d)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
I:
	i = d + 1
l:
	z = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = z
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = z
	if z == 0 {
		goto v
	}
	if z != 7 {
		goto J
	}
	fB = *(*float64)(unsafe.Add(b, uint32(a)+1680))
	if base.I32_trunc_sat_f64_u(fB) == 0 {
		goto v
	}
J:
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = d3
	Fn10157(m, a+1456, a+832, 3152, 5123616)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = aR
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = d5
	Fn10157(m, a+1600, a+816, 594632, 5123688)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = d9
	Fn10157(m, a+1456, a+800, 139696, 5123760)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aT
	cl = Fn10129(m, a+784, 98552, 18)
	b = m.M
	if cl != 0 {
		goto K
	}
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = eb
	Fn10157(m, a+1456, a+768, 139696, 5123832)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aV
	cn = Fn10129(m, a+752, 98512, 12)
	b = m.M
	if cn == 0 {
		n = f
		j = g
		k = h
		goto L
	}
K:
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ed
	Fn10157(m, a+1456, a+736, 597000, 5123904)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aX
	Fn10157(m, a+1584, a+720, 596928, 5123976)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if f == 6 {
		aZ = g
		by = h
		goto M
	}
	cq = Fn10113(m, bM+8416, l2)
	b = m.M
	aZ = 6
	by = base.F64_convert_i32_u(cq)
M:
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = p
	ee = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = eh
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = p
	ei = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = ej
	Fn8161(m, a+1456, a+704, l2, a+688, a+672, a+656, a+640)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	n = 6
	j = aZ
	k = by
L:
	ek = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = el
	Fn10157(m, a+1456, a+624, 139696, 5124048)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = a0
	ct = Fn10129(m, a+608, 98552, 18)
	b = m.M
	if ct == 0 {
		d = i
		f = n
		g = j
		h = k
		goto b
	}
	em = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = en
	Fn10157(m, a+1456, a+592, 597000, 5124120)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = a2
	Fn10157(m, a+1456, a+576, 596928, 5124192)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = a4
	Fn10157(m, a+1552, a+560, 263232, 5124264)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(b, uint32(a)+1560))
	if cx != 72 {
		goto N
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = 1
	fC = *(*float64)(unsafe.Add(b, uint32(a)+1552))
	cy = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(fC))))
	bz = base.F64_convert_i32_u(cy)
	*(*float64)(unsafe.Add(b, uint32(a)+1536)) = bz
	bB = bz
O:
	if base.F64_ne(bB, float64(0)) != 0 {
		d = i
		f = n
		g = j
		h = k
		goto b
	}
P:
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = er
	Fn10157(m, a+1456, a+528, 597000, 5124336)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = a7
	Fn10157(m, a+1456, a+512, 596928, 5124408)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = a9
	Fn10157(m, a+1456, a+496, 111736, 5124480)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = bb
	es = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = es
	if base.I32_wrap_i64(bb) != 7 {
		d = i
		f = n
		g = j
		h = k
		goto b
	}
	fD = *(*float64)(unsafe.Add(b, uint32(a)+1552))
	if base.I32_trunc_sat_f64_u(fD) != 0 {
		d = i
		f = n
		g = j
		h = k
		goto b
	}
	et = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = eu
	Fn10157(m, a+1456, a+480, 183536, 5124552)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bc
	Fn10157(m, a+1456, a+464, 111736, 5124624)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = bf
	ev = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ew
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = be
	Fn9886(m, a+1296, a+448, a+432)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	if 1 < uint64(bg+-1) {
		goto Q
	}
	bC = *(*float64)(unsafe.Add(b, uint32(a)+1296))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) == 1 {
		d = i
		f = n
		g = j
		h = k
		goto b
	}
w:
	ez = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = eA
	Fn10157(m, a+1456, a+400, 597000, 5124696)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bh
	Fn10157(m, a+1456, a+384, 596928, 5124768)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = bj
	eB = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = eC
	Fn10157(m, a+1456, a+368, 316048, 5124840)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = P
	Fn10157(m, a+1456, a+352, 674248, 5124912)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = bl
	eD = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = eE
	Fn10157(m, a+1456, a+336, 111736, 5124984)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	if A == 0 {
		goto R
	}
	W = *(*float64)(unsafe.Add(b, uint32(a)+1456))
	if A != 7 {
		X = W
		B = A
		goto x
	}
	if base.I32_trunc_sat_f64_u(W) != 0 {
		X = W
		B = A
		goto x
	}
R:
	eF = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = eG
	Fn10157(m, a+1456, a+320, 470784, 5125056)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	fE = *(*float64)(unsafe.Add(b, uint32(a)+1456))
	X = fE
	B = eH
x:
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = B
	eI = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = eL
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = B
	eM = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = eM
	Fn9870(m, a+1504, a+304, a+288, a+272)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = eQ
	Fn10157(m, a+1456, a+256, 3152, 5125128)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = eS
	cP = *(*int32)(unsafe.Add(b, uint32(a)+1608))
	if cP == 0 {
		goto S
	}
	eT = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = eW
	Fn9166(m, a+1456, a+240, 111736, a+224, 5125200, 1)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = e0
	Fn10157(m, a+1456, a+208, 316048, 5125272)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = R
	Fn10157(m, a+1456, a+192, 675760, 5125344)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = U
	bn = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = T
	bo = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = T
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = e4
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bn
	Fn9876(m, a+1456, a+176, a+160, a+144, a+128)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e8
	Fn10157(m, a+1456, a+112, 3152, 5125416)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = bp
	aj = 2
	Fn9120(m, a+1456, aj)
	b = m.M
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = fa
	bE = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	v = e + base.I32_trunc_sat_f64_u(bE)
	cV = 195
	*(*uint8)(unsafe.Add(b, uint32(v)+16)) = uint8(cV)
	*(*int64)(unsafe.Add(b, uint32(v)+24)) = 4693349289642950656
	fF = *(*float64)(unsafe.Add(b, uint32(a)+1552))
	*(*float64)(unsafe.Add(b, uint32(v)+32)) = fF
	fb = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*uint8)(unsafe.Add(b, uint32(v)+17)) = uint8(fb)
	*(*uint16)(unsafe.Add(b, uint32(v))) = uint16(aj)
	ak = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[50])))
	if ak != 0 {
		goto T
	}
	cW = Fn10115(m, 676048)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1264)) = base.F64_convert_i32_u(cW)
	br = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = br
	fc = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = fe
	Fn9394(m, a+1456, a+96, 2431968, a+80)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
U:
	ff = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	Fn10157(m, a+1488, a+64, 128032, 5125488)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	fG = *(*float64)(unsafe.Add(b, uint32(a)+1488))
	fi = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	al = 3
	Fn9120(m, a+1472, al)
	b = m.M
	fH = *(*float64)(unsafe.Add(b, uint32(a)+1472))
	o = e + base.I32_trunc_sat_f64_u(fH)
	*(*uint8)(unsafe.Add(b, uint32(o)+17)) = uint8(fh)
	cZ = 195
	*(*uint8)(unsafe.Add(b, uint32(o)+16)) = uint8(cZ)
	*(*uint8)(unsafe.Add(b, uint32(o)+18)) = uint8(fi)
	*(*int64)(unsafe.Add(b, uint32(o)+24)) = 4693365232561553408
	*(*float64)(unsafe.Add(b, uint32(o)+32)) = bE
	*(*float64)(unsafe.Add(b, uint32(o)+40)) = fG
	*(*uint16)(unsafe.Add(b, uint32(o))) = uint16(al)
	am = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[51])))
	if am != 0 {
		goto V
	}
	c0 = Fn10115(m, 676080)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1248)) = base.F64_convert_i32_u(c0)
	bs = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bs
	fj = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = fl
	Fn9394(m, a+1456, a+48, 2432040, a+32)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
W:
	c2 = *(*int32)(unsafe.Add(b, uint32(a)+1608))
	if c2 == 0 {
		goto X
	}
	fm = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a))) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = fp
	Fn9166(m, a+1456, a+16, 3152, a, 5125560, 1)
	b = m.M
	c3 = m.ExcPending
	if c3 == 0 {
		d = i
		f = n
		g = j
		h = k
		goto b
	}
a:
	return
X:
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = j
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = k
	Fn10017(m, 42, 96824)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = j
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = k
	Fn10017(m, 42, 96824)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = g
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = h
	Fn10017(m, 42, 96968)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	as = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = as
	goto f
d:
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	if dl != 0 {
		goto Z
	}
	fs = *(*float64)(unsafe.Add(b, uint32(a)+1776))
	if base.I32_trunc_sat_f64_u(fs) == 0 {
		goto aa
	}
Z:
	Fn10117(m)
	b = m.M
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = dn
	Fn9116(m, a+1456, a+1136)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
aa:
	bV = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if bV == 0 {
		goto ab
	}
	do = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = dp
ac:
	m.G0 = a + 3872
	return
z:
	df = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = dg
	Fn9207(m, a+1456, a+1168)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = di
	fr = *(*float64)(unsafe.Add(b, uint32(a)+1776))
	D = e + base.I32_trunc_sat_f64_u(fr)
	bQ = *(*int32)(unsafe.Add(b, uint32(D)))
	if uint32(bQ) < 3 {
		goto m
	}
	bR = *(*int32)(unsafe.Add(b, uint32(D)+8))
	if uint32(bR) <= 2 {
		goto m
	}
	bS = *(*int32)(unsafe.Add(b, uint32(D)+4))
	r = *(*int64)(unsafe.Add(b, uint32(e+bS)+16))
	if r == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(r) {
		goto ad
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = r
n:
	aq = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	if 1 < uint64(aq+-1) {
		goto ae
	}
	bt = *(*float64)(unsafe.Add(b, uint32(a)+1424))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) != 1 {
		w = l
		goto g
	}
	goto d
A:
	if q&4398046511104 != 0 {
		aa = a + 1456
		*(*int64)(unsafe.Add(b, uint32(aa)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto f
m:
	ap = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = ap
	goto n
ad:
	if r&4398046511104 != 0 {
		ab = a + 1424
		*(*int64)(unsafe.Add(b, uint32(ab)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ab))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto n
ae:
	if aq == 0 {
		w = l
		goto g
	}
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = dk
	bT = Fn10003(m, a+1152)
	b = m.M
	if bT == 0 {
		w = l
		goto g
	}
	goto d
ab:
	ar = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ar
	*(*int64)(unsafe.Add(b, uint32(l0))) = ar
	goto ac
c:
	L = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = L
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = dF
	if base.I32_wrap_i64(L) != 0 {
		aH = L
		goto af
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1408)) = base.F64_convert_i32_u(ad)
	aG = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = aG
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = dG
	Fn9424(m, a+1712, a+1072, 1)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	aH = dH
af:
	fx = *(*float64)(unsafe.Add(b, uint32(a)+1712))
	V = fx
	F = 0
	N = aH
	O = y
	goto u
o:
	aF = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = aF
	goto c
t:
	if x&-129 != 67 {
		goto ag
	}
	aB = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = aB
	aC = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aC
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = dB
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = aC
	Fn9060(m, a+1456, a+992, a+976)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
ah:
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	fw = *(*float64)(unsafe.Add(b, uint32(a)+1456))
	V = fw
	F = 0
	N = dE
	O = aA
	goto u
h:
	if x != 72 {
		aA = y
		goto t
	}
	ad = base.I32_trunc_sat_f64_u(ft)
	E = e + ad
	b0 = *(*int32)(unsafe.Add(b, uint32(E)))
	if uint32(b0) < 2 {
		goto o
	}
	b1 = *(*int32)(unsafe.Add(b, uint32(E)+8))
	if uint32(b1) <= 1 {
		goto o
	}
	b2 = *(*int32)(unsafe.Add(b, uint32(E)+4))
	s = *(*int64)(unsafe.Add(b, uint32(e+b2)+8))
	if s == 0 {
		goto o
	}
	if !(18444492273895866367 < uint64(s)) {
		*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+1456)) = s
		goto c
	}
	if s&4398046511104 != 0 {
		ae = a + 1456
		*(*int64)(unsafe.Add(b, uint32(ae)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto c
ag:
	aD = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = aD
	aE = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = aE
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = dD
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = aE
	Fn9878(m, a+1456, a+1024, a+1008)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto ah
j:
	aN = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = aN
	goto k
i:
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = g
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = h
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	if dX != 0 {
		goto ai
	}
	fA = *(*float64)(unsafe.Add(b, uint32(a)+1696))
	if base.I32_trunc_sat_f64_u(fA) == 0 {
		I = f
		l = w
		goto s
	}
ai:
	Fn10117(m)
	b = m.M
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = dZ
	Fn9116(m, a+1456, a+864)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	I = f
	l = w
	goto s
G:
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = dS
	Fn9207(m, a+1456, a+896)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = dU
	fz = *(*float64)(unsafe.Add(b, uint32(a)+1696))
	H = e + base.I32_trunc_sat_f64_u(fz)
	cc = *(*int32)(unsafe.Add(b, uint32(H)))
	if uint32(cc) < 3 {
		goto p
	}
	cd = *(*int32)(unsafe.Add(b, uint32(H)+8))
	if uint32(cd) <= 2 {
		goto p
	}
	ce = *(*int32)(unsafe.Add(b, uint32(H)+4))
	u = *(*int64)(unsafe.Add(b, uint32(e+ce)+16))
	if u == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(u) {
		goto aj
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = u
q:
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	if 1 < uint64(aM+-1) {
		goto ak
	}
	bw = *(*float64)(unsafe.Add(b, uint32(a)+1344))
	bx = float64(0)
	if base.F64_gt(bw, bx)|base.F64_lt(bw, bx) != 1 {
		i = d
		goto l
	}
	goto i
H:
	if t&4398046511104 != 0 {
		ah = a + 1456
		*(*int64)(unsafe.Add(b, uint32(ah)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ah))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto k
p:
	aL = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = aL
	goto q
aj:
	if u&4398046511104 != 0 {
		ai = a + 1344
		*(*int64)(unsafe.Add(b, uint32(ai)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ai))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1344)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto q
ak:
	if aM == 0 {
		i = d
		goto l
	}
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = dW
	cf = Fn10003(m, a+880)
	b = m.M
	if cf == 0 {
		i = d
		goto l
	}
	goto i
v:
	goto Y
al:
	if base.I32_wrap_i64(a6) != 1 {
		d = i
		f = n
		g = j
		h = k
		goto b
	}
	if base.I32_trunc_sat_f64_u(bA) != 0 {
		d = i
		f = n
		g = j
		h = k
		goto b
	}
	goto P
N:
	eo = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ep
	Fn9872(m, a+1536, a+544)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	bA = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	if a6 != 1 {
		goto al
	}
	bB = bA
	goto O
Q:
	if bg == 0 {
		goto w
	}
	ex = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ey
	cG = Fn10003(m, a+416)
	b = m.M
	if cG != 0 {
		d = i
		f = n
		g = j
		h = k
		goto b
	}
	goto w
T:
	*(*uint16)(unsafe.Add(b, uint32(v)+6)) = uint16(ak)
	goto U
V:
	*(*uint16)(unsafe.Add(b, uint32(o)+6)) = uint16(am)
	goto W
}
