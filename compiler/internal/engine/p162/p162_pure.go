package p162

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p161"
	"unsafe"
)

func Fn730(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var bi, a, bj, bk, bl, d, o, bm, bn, bo, I, y, e, J, bp, bq int32
	var K, br, z, bs, bt, bu, L, bv, bw, bx, s, by, bz, A, bA, N int32
	var O, h, B, bB, bC, bD, P, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, Q, C, f, R, bS, bT, S, bU, D, bV, bW int32
	var bX, T, bY, bZ, b0, E, U, b1, b2, b3, b4, b5, b6, u, v, V int32
	var b7, b8, b9, ca, cb, cc, cd, ce int32
	var c, W, cf, X, Y, p, Z, aa, ab, cg, ch, ci, cj, i, ck, cl int64
	var cm, cn, j, ac, ad, co, cp, cq, cr, cs, ae, af, ct, ag, cu, w int64
	var x, ah, ai, F, aj, ak, cv, cw, k, cx, cy, cz, cA, cB, cC, cD int64
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, al, am, cO, an, cP, cQ int64
	var cR, cS, cT, G, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int64
	var c6, c7, ao, ap, c8, c9, da, db, dc, aq, dd, de, df, dg, ar, as int64
	var at, au, av, aw, ax, q, ay, dh, di, az, dj, aA, aB, dk, dl, aC int64
	var aD, l, dm, dn, do, dp, n, aE, aF, dq, dr, ds, dt, du, dv, aG int64
	var H, dw, aH, dx, dy, aI, aJ, dz, dA, aK, dB, dC, dD, dE, aL, aM int64
	var dF, dG, aN, aO, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS int64
	var aP, dT, dU, dV, dW, g, aQ, dX, dY, dZ, aR, d0, d1, d2, d3, d4 int64
	var aS, aT, aU, aV, aW, aX, aY, r, aZ, d5, d6, d7, d8, a0, d9, ea int64
	var eb, ec, a1, a2, ed, ee, a3, a4, ef, eg, eh, ei, ej, ek, el, em int64
	var en, eo, ep, eq, er, es, et, eu int64
	var ev, ew, ex, a5, a6, ey, ez, eA, t, a7, a8, a9, eB, eC, eD, eE float64
	var ba, bb, eF, eG, bc, bd, be, bf, bg, bh float64
	bi = m.G0
	a = bi - 3856
	m.G0 = a
	if 33030144 <= uint32(a+1792) {
		goto u
	}
	bj = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(bj-(a+1792)) < 131073 {
		goto u
	}
	Fn8678(m, a+1792)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
u:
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
	bl = 0
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	o = d + l1
	W = int64(*(*uint8)(unsafe.Add(b, uint32(o)+16)))
	ev = *(*float64)(unsafe.Add(b, uint32(o)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+1776)) = ev
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = W
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = cf
	Fn10157(m, a+1760, a+1120, 149184, 5600976)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	X = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = X
	Y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = Y
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = p
	Z = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = p
	ew = *(*float64)(unsafe.Add(b, uint32(a)+1760))
	aa = int64(*(*uint32)(unsafe.Add(b, uint32(a)+1768)))
	Fn9121(m, l0, a+1104, a+1088, a+1072)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ab = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = ab
	if aa == 72 {
		goto H
	}
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = ch
	Fn9115(m, a+1776, a+1056)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = cj
	Fn10116(m, a+1040)
	b = m.M
H:
	I = base.I32_trunc_sat_f64_u(ew)
	y = d + I
	e = bl
v:
	if aa != 72 {
		goto I
	}
	J = *(*int32)(unsafe.Add(b, uint32(y)))
	if J <= e {
		goto c
	}
	if uint32(J) <= uint32(e) {
		goto d
	}
	bp = *(*int32)(unsafe.Add(b, uint32(y)+8))
	if uint32(bp) <= uint32(e) {
		goto d
	}
	bq = *(*int32)(unsafe.Add(b, uint32(y)+4))
	i = *(*int64)(unsafe.Add(b, uint32(d+bq+e<<3)))
	if i == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(i) {
		goto J
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = i
e:
	af = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = af
	ct = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = ct
	if base.I32_wrap_i64(af) != 0 {
		goto K
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1552)) = base.F64_convert_i32_u(I)
	ag = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = ag
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = cu
	Fn9424(m, a+1728, a+976, e)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
K:
	s = e + 1
f:
	w = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = w
	Fn10157(m, a+3840, a+960, 721928, 5601048)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ah
	Fn10157(m, a+1696, a+944, 753968, 5601120)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	if F == 0 {
		goto L
	}
	ez = *(*float64)(unsafe.Add(b, uint32(a)+1696))
	A = base.I32_trunc_sat_f64_u(ez)
	if F != 7 {
		goto w
	}
	if A != 0 {
		goto w
	}
L:
	aj = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = aj
M:
	G = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	if 1 < uint64(G+-1) {
		goto N
	}
	a7 = *(*float64)(unsafe.Add(b, uint32(a)+1680))
	a8 = float64(0)
	if base.F64_gt(a7, a8)|base.F64_lt(a7, a8) == 1 {
		goto x
	}
b:
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1728)) = base.F64_convert_i32_u(l1)
	ap = int64(*(*uint8)(unsafe.Add(b, uint32(o)+16)))
	eB = *(*float64)(unsafe.Add(b, uint32(o)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+1696)) = eB
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ap
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c8
	Fn10157(m, a+1680, a+128, 149184, 5601336)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = dc
	Fn9879(m, a+3840, a+112, a+96)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	eC = *(*float64)(unsafe.Add(b, uint32(a)+3840))
	aq = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = aq
	*(*float64)(unsafe.Add(b, uint32(a)+3840)) = eC
	if aq&4294967167 != 67 {
		goto O
	}
	dd = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = de
P:
	ar = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = as
	at = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = 4694734605574471680
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = 4683926956029247488
	Fn10143(m, a+3840, 3, a+1456)
	b = m.M
	au = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = av
	aw = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = aw
	ax = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ax
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = q
	ay = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = q
	Fn9118(m, a+1440, a+64, a+48, a+32, a+16)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a))) = di
	Fn10015(m, a)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	ae = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = ae
	goto e
c:
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	if cq != 0 {
		goto Q
	}
	ey = *(*float64)(unsafe.Add(b, uint32(a)+1776))
	if base.I32_trunc_sat_f64_u(ey) == 0 {
		goto R
	}
Q:
	Fn10117(m)
	b = m.M
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cs
	Fn9116(m, a+3840, a+992)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
R:
	m.G0 = a + 3856
	return
I:
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = cl
	Fn9207(m, a+3840, a+1024)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = cn
	ex = *(*float64)(unsafe.Add(b, uint32(a)+1776))
	z = d + base.I32_trunc_sat_f64_u(ex)
	bs = *(*int32)(unsafe.Add(b, uint32(z)))
	if uint32(bs) < 3 {
		goto g
	}
	bt = *(*int32)(unsafe.Add(b, uint32(z)+8))
	if uint32(bt) <= 2 {
		goto g
	}
	bu = *(*int32)(unsafe.Add(b, uint32(z)+4))
	j = *(*int64)(unsafe.Add(b, uint32(d+bu)+16))
	if j == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(j) {
		goto S
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = j
h:
	ad = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	if 1 < uint64(ad+-1) {
		goto T
	}
	a5 = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) != 1 {
		s = e
		goto f
	}
	goto c
J:
	if i&4398046511104 != 0 {
		K = a + 3840
		*(*int64)(unsafe.Add(b, uint32(K)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3840)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
g:
	ac = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = ac
	goto h
S:
	if j&4398046511104 != 0 {
		L = a + 1536
		*(*int64)(unsafe.Add(b, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1536)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto h
T:
	if ad == 0 {
		s = e
		goto f
	}
	co = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = cp
	bv = Fn10003(m, a+1008)
	b = m.M
	if bv == 0 {
		s = e
		goto f
	}
	goto c
w:
	ak = int64(*(*uint8)(unsafe.Add(b, uint32(o)+16)))
	eA = *(*float64)(unsafe.Add(b, uint32(o)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+1664)) = eA
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = ak
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = cv
	Fn10157(m, a+1648, a+928, 130808, 5601192)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	N = base.I32_wrap_i64(F)
	if N != 72 {
		goto U
	}
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	if cw != 1 {
		goto i
	}
	t = *(*float64)(unsafe.Add(b, uint32(a)+1648))
	if base.F64_gt(t, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(t, float64(4.294967296e+09)) == 0 {
		goto y
	}
	h = base.I32_trunc_sat_f64_u(t)
V:
	if 2147483646 < uint32(h) {
		goto z
	}
	if base.F64_ne(t, base.F64_convert_i32_u(h)) != 0 {
		goto z
	}
	B = d + A
	bB = *(*int32)(unsafe.Add(b, uint32(B)))
	if uint32(bB) <= uint32(h) {
		goto j
	}
	bC = *(*int32)(unsafe.Add(b, uint32(B)+8))
	if uint32(bC) <= uint32(h) {
		goto j
	}
	bD = *(*int32)(unsafe.Add(b, uint32(B)+4))
	k = *(*int64)(unsafe.Add(b, uint32(d+bD+h<<3)))
	if k == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(k) {
		goto W
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = k
k:
	am = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = am
	cO = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = cO
	if base.I32_wrap_i64(am) != 0 {
		goto X
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1520)) = base.F64_convert_i32_u(A)
	an = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = an
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = cP
	Fn9424(m, a+1616, a+816, h)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
X:
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = cR
l:
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = cT
	goto M
j:
	al = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = al
	goto k
i:
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cL
	Fn9878(m, a+3840, a+880, a+864)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = cN
	goto l
U:
	if N&-129 != 67 {
		goto i
	}
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	if cB != 1 {
		goto i
	}
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cF
	Fn9060(m, a+3840, a+912, a+896)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = cH
	goto l
y:
	if base.F64_gt(t, float64(0)) != 0 {
		goto Y
	}
	O = 0
Z:
	h = O
	goto V
Y:
	O = -1
	goto Z
z:
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = cA
	Fn9878(m, a+1632, a+848, a+832)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto l
W:
	if k&4398046511104 != 0 {
		P = a + 3840
		*(*int64)(unsafe.Add(b, uint32(P)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3840)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto k
m:
	az = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = az
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = dj
	aA = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = aA
	aB = az & 4294967295
	if aB == 72 {
		goto aa
	}
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = dl
	Fn9115(m, a+3840, a+736)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aC
	Fn10116(m, a+720)
	b = m.M
aa:
	eD = *(*float64)(unsafe.Add(b, uint32(a)+1728))
	Q = base.I32_trunc_sat_f64_u(eD)
	C = d + Q
	f = 0
A:
	if aB != 72 {
		goto ab
	}
	R = *(*int32)(unsafe.Add(b, uint32(C)))
	if R <= f {
		goto n
	}
	if uint32(R) <= uint32(f) {
		goto o
	}
	bS = *(*int32)(unsafe.Add(b, uint32(C)+8))
	if uint32(bS) <= uint32(f) {
		goto o
	}
	bT = *(*int32)(unsafe.Add(b, uint32(C)+4))
	l = *(*int64)(unsafe.Add(b, uint32(d+bT+f<<3)))
	if l == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(l) {
		goto ac
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = l
p:
	H = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = H
	dw = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = dw
	if base.I32_wrap_i64(H) != 0 {
		aI = H
		goto ad
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = base.F64_convert_i32_u(Q)
	aH = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aH
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = dx
	Fn9424(m, a+1664, a+656, f)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	aI = dy
ad:
	E = f + 1
	aJ = aI
	U = a + 1664
ae:
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = aJ
	eG = *(*float64)(unsafe.Add(b, uint32(U)))
	*(*float64)(unsafe.Add(b, uint32(a)+1680)) = eG
	dz = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = dA
	Fn8778(m, a+1344, a+640)
	b = m.M
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	if 1 < uint64(aK+-1) {
		goto af
	}
	bc = *(*float64)(unsafe.Add(b, uint32(a)+1344))
	bd = float64(0)
	if base.F64_gt(bc, bd)|base.F64_lt(bc, bd) == 1 {
		goto B
	}
C:
	dN = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = dQ
	Fn8758(m, a+3840, a+528, a+512)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = dS
ag:
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	if 1 < uint64(aP+-1) {
		goto ah
	}
	be = *(*float64)(unsafe.Add(b, uint32(a)+1664))
	bf = float64(0)
	if base.F64_gt(be, bf)|base.F64_lt(be, bf) == 1 {
		goto D
	}
E:
	d7 = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = d8
	Fn8778(m, a+1152, a+304)
	b = m.M
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	if 1 < uint64(a0+-1) {
		goto ai
	}
	bg = *(*float64)(unsafe.Add(b, uint32(a)+1152))
	bh = float64(0)
	if base.F64_gt(bg, bh)|base.F64_lt(bg, bh) == 1 {
		goto q
	}
F:
	en = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = es
	Fn8759(m, a+3840, a+176, a+160, a+144)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = eu
	f = E
	goto A
x:
	switch base.I32_wrap_i64(G) + -11 {
	case 0:
		goto aj
	case 1:
		goto ak
	default:
	}
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = c5
	Fn10157(m, a+3840, a+752, 293344, 5601264)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = c7
G:
	a9 = *(*float64)(unsafe.Add(b, uint32(a)+1728))
	ao = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	if ao != 1 {
		goto al
	}
	if base.F64_eq(a9, float64(0)) != 0 {
		goto b
	}
	goto m
N:
	if G == 0 {
		goto b
	}
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = cV
	bI = Fn10003(m, a+800)
	b = m.M
	if bI == 0 {
		goto b
	}
	goto x
aj:
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = c1
	Fn8796(m, a+3840, a+784)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = c3
	goto G
ak:
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = cX
	Fn8760(m, a+3840, a+768)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = cZ
	goto G
al:
	if base.I32_wrap_i64(ao) != 1 {
		goto m
	}
	if base.I32_trunc_sat_f64_u(a9) != 0 {
		goto m
	}
	goto b
O:
	df = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = dg
	Fn9072(m, a+1504, a+80)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto P
o:
	aG = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = aG
	goto p
n:
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	if dt != 0 {
		goto am
	}
	eF = *(*float64)(unsafe.Add(b, uint32(a)+1696))
	if base.I32_trunc_sat_f64_u(eF) == 0 {
		e = s
		goto v
	}
am:
	Fn10117(m)
	b = m.M
	du = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = dv
	Fn9116(m, a+3840, a+672)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	e = s
	goto v
ab:
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = dn
	Fn9207(m, a+3840, a+704)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = dp
	eE = *(*float64)(unsafe.Add(b, uint32(a)+1696))
	D = d + base.I32_trunc_sat_f64_u(eE)
	bV = *(*int32)(unsafe.Add(b, uint32(D)))
	if uint32(bV) < 3 {
		goto r
	}
	bW = *(*int32)(unsafe.Add(b, uint32(D)+8))
	if uint32(bW) <= 2 {
		goto r
	}
	bX = *(*int32)(unsafe.Add(b, uint32(D)+4))
	n = *(*int64)(unsafe.Add(b, uint32(d+bX)+16))
	if n == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(n) {
		goto an
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = n
s:
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	if 1 < uint64(aF+-1) {
		goto ao
	}
	ba = *(*float64)(unsafe.Add(b, uint32(a)+1360))
	bb = float64(0)
	if base.F64_gt(ba, bb)|base.F64_lt(ba, bb) != 1 {
		goto t
	}
	goto n
ac:
	if l&4398046511104 != 0 {
		S = a + 3840
		*(*int64)(unsafe.Add(b, uint32(S)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3840)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto p
r:
	aE = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aE
	goto s
an:
	if n&4398046511104 != 0 {
		T = a + 1360
		*(*int64)(unsafe.Add(b, uint32(T)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1360)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto s
t:
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	E = f
	aJ = ds
	U = a + 1632
	goto ae
ao:
	if aF == 0 {
		goto t
	}
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = dr
	bY = Fn10003(m, a+688)
	b = m.M
	if bY != 0 {
		goto n
	}
	goto t
B:
	dD = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = dE
	aL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = aL
	aM = 4686342583075471360
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = aM
	dF = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	dG = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = dG
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = dF
	Fn9303(m, a+3840, a+608, a+592, -1535856657)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aN
	dH = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	dI = *(*int64)(unsafe.Add(b, uint32(l0)))
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = dK
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = dI
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = dH
	Fn9870(m, a+3840, a+576, a+560, a+544)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = dM
	goto ag
af:
	if aK == 0 {
		goto C
	}
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = dC
	b1 = Fn10003(m, a+624)
	b = m.M
	if b1 == 0 {
		goto C
	}
	goto B
D:
	b6 = int32(*(*uint8)(unsafe.Add(b, _consts[2])))
	u = Fn10049(m, b6, 72)
	b = m.M
	v = d + u
	*(*int64)(unsafe.Add(b, uint32(v)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(v)+4)) = u + 16
	V = 0
	*(*int32)(unsafe.Add(b, uint32(v))) = V
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = dW
	Fn10109(m, u, V, a+480)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(v))) = 1
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = g
	*(*float64)(unsafe.Add(b, uint32(a)+1280)) = base.F64_convert_i32_u(u)
	aQ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = g
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = dY
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aQ
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = dZ
	Fn9185(m, a+3840, a+464, a+448, a+432, a+416)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = aR
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = d0
	if aR&4294967167 != 67 {
		goto ap
	}
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = d2
aq:
	aS = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = aT
	aU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = 4694735086610808832
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = 4683926956029247488
	Fn10143(m, a+3840, 3, a+1232)
	b = m.M
	aV = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = aW
	aX = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = aX
	aY = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = aY
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = r
	aZ = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = r
	Fn9118(m, a+1216, a+384, a+368, a+352, a+336)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = d6
	Fn10015(m, a+320)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	if aP == 0 {
		goto E
	}
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = dU
	b5 = Fn10003(m, a+496)
	b = m.M
	if b5 == 0 {
		goto E
	}
	goto D
ap:
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = d4
	Fn9072(m, a+3840, a+400)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto aq
q:
	eb = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = ec
	a1 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = a1
	a2 = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = a2
	ed = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	ee = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ee
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ed
	Fn9303(m, a+3840, a+272, a+256, 1512546099)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = a3
	ef = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	eg = *(*int64)(unsafe.Add(b, uint32(l0)))
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ei
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = eg
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ef
	ej = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ek
	Fn9876(m, a+3840, a+240, a+224, a+208, a+192)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = em
	f = E
	goto A
ai:
	if a0 == 0 {
		goto F
	}
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ea
	cb = Fn10003(m, a+288)
	b = m.M
	if cb == 0 {
		goto F
	}
	goto q
	goto q
}
func Fn2487(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aU, b, aV, aW, e, c, aX, aY, aZ, a0, a1, a2, z, C, a3, a4 int32
	var D, E, a5, a6, F, a7, a8, G, H, k, a9, I, ba, bb, J, K int32
	var f, bc, L, bd, be, bf, bg, bh, bi, bj, o, p, N, bk, bl, bm int32
	var O, bn, bo, P, Q, bp, bq, R, br, bs, bt, S, bu, bv, bw, T int32
	var g, bx, U, by, bz, bA, V, h, bB, W, bC, bD, bE, bF, bG, bH int32
	var bI, q, r, X, bJ, bK, bL, Y, Z, bM, aa, n, bN, ab, bO, bP int32
	var bQ, ac, bR, bS, ad, i, bT, bU, ae, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, af, j, b3, ag, b4, b5, b6, b7 int32
	var d, b8, ah, ai, aj, b9, ca, cb, cc, cd, ak, al, am, ce, cf, an int64
	var cg, ch, ci, ao, ap, cj, s, ck, cl, cm, cn, co, cp, cq, cr, cs int64
	var ct, aq, cu, t, cv, cw, cx, cy, cz, cA, cB, ar, cC, cD, cE, cF int64
	var cG, as, cH, cI, cJ, cK, cL, at, cM, cN, cO, cP, cQ, cR, cS, au int64
	var cT, cU, cV, av, aw, ax, cW, cX, cY, cZ, c0, ay, az, c1, u, c2 int64
	var c3, c4, c5, c6, c7, c8, c9, da, db, aA, dc, v, dd, de, df, dg int64
	var dh, di, dj, dk, aB, dl, w, dm, dn, do, dp, dq, dr, ds, aC, dt int64
	var du, dv, dw, dx, aD, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI int64
	var dJ, dK, aE, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, A int64
	var dX, dY, dZ, d0, x, d1, d2, d3, d4, d5, d6, d7, d8, d9, aF, ea int64
	var eb, ec, ed, ee, aG, aH, y, ef, eg, eh, ei, ej, ek, el, aI, em int64
	var en, eo, ep, eq, er, es, aJ, et, aK, aL, aM, aN, eu, ev, ew, ex int64
	var aO, ey, ez, eA int64
	var eB, eC, aP, eD, l, eE, eF, B, eG, eH, eI, eJ, eK, aQ, eL, aR float64
	var eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, aS float64
	var e1, e2, e3, e4, e5, e6, e7, aT, e8, e9, fa, fb, fc, fd, fe, ff float64
	var fg, fh float64
	aU = m.G0
	b = aU - 4048
	m.G0 = b
	if 33030144 <= uint32(b+2000) {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aV-(b+2000)) < 131073 {
		goto c
	}
	Fn8678(m, b+2000)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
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
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	c = e + l1
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	eB = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = b8
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	eC = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ah
	ai = 4683291163430486016
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ai
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ai
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = b9
	Fn9900(m, b+1920, b+1280, b+1264)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cd
	Fn3517(m, b+1984, aY, b+1248, b+1232)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	aP = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	al = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	eD = *(*float64)(unsafe.Add(a, uint32(c)+8))
	l = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = eD
	eE = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = al
	am = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = am
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cf
	Fn2488(m, b+1904, b+1216, b+1200)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	eF = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = eF
	an = int64(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = an
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cg
	Fn10157(m, b+1968, b+1184, 139696, 4565256)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ci
	a2 = Fn10129(m, b+1168, 98904, 14)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = l
	B = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = B
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = base.I64_extend_i32_u(z) & 255
	if a2 == 0 {
		goto f
	}
	C = z & 255
	if C == 0 {
		goto d
	}
	if C != 7 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(B) == 0 {
		goto d
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = l
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ao
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ap
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ao
	Fn3492(m, b+1888, a3, b+1152)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(D)
	E = e + D
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(E)+1616)))
	eG = *(*float64)(unsafe.Add(a, uint32(E)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cj
	Fn9120(m, b+1856, 2)
	a = m.M
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = s
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cp
	Fn9876(m, b+1584, b+1136, b+1120, b+1104, b+1088)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	eH = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	F = e + a6
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(F)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cr
	eI = *(*float64)(unsafe.Add(a, uint32(F)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = eI
	Fn9120(m, b+1824, 2)
	a = m.M
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ct
	eJ = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = eJ
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aq
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cu
	Fn10157(m, b+1776, b+1072, 129200, 4565328)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = t
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cA
	Fn9876(m, b+1584, b+1056, b+1040, b+1024, b+1008)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	eK = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	aQ = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = aQ
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = base.I64_extend_i32_u(G) & 255
	H = 4
	Fn9120(m, b+1744, H)
	a = m.M
	eL = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	k = e + base.I32_trunc_sat_f64_u(eL)
	*(*uint8)(unsafe.Add(a, uint32(k)+18)) = uint8(ak)
	a9 = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(a9)
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(cB)
	*(*uint8)(unsafe.Add(a, uint32(k)+19)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = eK
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4681533044337672192
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = aP
	*(*float64)(unsafe.Add(a, uint32(k)+48)) = aQ
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(H)
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	if I != 0 {
		goto h
	}
	ba = Fn10115(m, 599680)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(ba)
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ar
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cE
	Fn9394(m, b+1584, b+992, 2354208, b+976)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
i:
	aR = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = aR
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = base.I64_extend_i32_u(J) & 255
	eM = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	K = 5
	Fn9120(m, b+1712, K)
	a = m.M
	eN = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	f = e + base.I32_trunc_sat_f64_u(eN)
	eO = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = eO
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	bc = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(bc)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(cG)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(cq)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(cF)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = eH
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = eM
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = aR
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(K)
	L = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	if L != 0 {
		goto j
	}
	bd = Fn10115(m, 599728)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(bd)
	as = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = as
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cJ
	Fn9394(m, b+1584, b+960, 2354280, b+944)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
k:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+1944))
	if bf != 72 {
		goto l
	}
	eP = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	bg = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(eP))+12))
	if bg == 0 {
		goto m
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cL
	Fn10157(m, b+1584, b+864, 111680, 4565400)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	eQ = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = eQ
	at = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = at
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cQ
	Fn9870(m, b+1584, b+848, b+832, b+816)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
b:
	dW = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = dW
	e5 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = e5
	A = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = A
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(Y)
	Z = e + Y
	dX = int64(*(*uint8)(unsafe.Add(a, uint32(Z)+1616)))
	e6 = *(*float64)(unsafe.Add(a, uint32(Z)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = dX
	Fn9120(m, b+1584, 2)
	a = m.M
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = dZ
	d0 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d0
	e7 = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(l0))) = e7
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = x
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d6
	Fn9876(m, b+1872, b+272, b+256, b+240, b+224)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aa = 2
	Fn9120(m, b+1584, aa)
	a = m.M
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = d8
	aT = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	n = e + base.I32_trunc_sat_f64_u(aT)
	bN = 195
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(bN)
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 4693357261102252032
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = e8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(d9)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5])))
	if ab != 0 {
		goto n
	}
	bO = Fn10115(m, 599896)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(bO)
	aF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aF
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ec
	Fn9394(m, b+1584, b+208, 2354496, b+192)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
o:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = e + bQ
	ed = int64(*(*uint8)(unsafe.Add(a, uint32(ac)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ed
	e9 = *(*float64)(unsafe.Add(a, uint32(ac)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = e9
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	Fn9120(m, b+1584, 2)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aH
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aG
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ei
	Fn9876(m, b+1808, b+176, b+160, b+144, b+128)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	fa = *(*float64)(unsafe.Add(a, uint32(c)+24))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	ad = 5
	Fn9120(m, b+1584, ad)
	a = m.M
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ek
	fb = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	i = e + base.I32_trunc_sat_f64_u(fb)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = aT
	bT = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(bT)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4693360284759228416
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(ee)
	fc = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = fc
	el = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	bU = 7
	*(*uint8)(unsafe.Add(a, uint32(i)+19)) = uint8(bU)
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(el)
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(bS)
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(i)+56)) = fa
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6])))
	if ae != 0 {
		goto p
	}
	bV = Fn10115(m, 599928)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(bV)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aI
	em = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eo
	Fn9394(m, b+1584, b+112, 2354568, b+96)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
q:
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = es
	Fn6919(m, b+1584, bX, b+80, b+64)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	fd = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = fd
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	et = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = et
	Fn10157(m, b+1584, b+48, 111736, 4565688)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aK
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aM
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aN
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aN
	Fn3492(m, b+1584, b0, b+32)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ev
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 37
	fe = *(*float64)(unsafe.Add(a, uint32(c)+24))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	af = 5
	Fn9120(m, l0, af)
	a = m.M
	ff = *(*float64)(unsafe.Add(a, uint32(l0)))
	j = e + base.I32_trunc_sat_f64_u(ff)
	fg = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = fg
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4693384474015039488
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4686656218767294464
	b3 = 50115
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(b3)
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(ew)
	fh = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	*(*float64)(unsafe.Add(a, uint32(j)+48)) = fh
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*uint8)(unsafe.Add(a, uint32(j)+19)) = uint8(ex)
	*(*uint8)(unsafe.Add(a, uint32(j)+20)) = uint8(b2)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(af)
	*(*float64)(unsafe.Add(a, uint32(j)+56)) = fe
	ag = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	if ag != 0 {
		goto r
	}
	b4 = Fn10115(m, 599984)
	a = m.M
	aO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aO
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(b4)
	ey = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b))) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aO
	Fn9394(m, b+1584, b+16, 2354640, b)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
s:
	m.G0 = b + 4048
	return
a:
	return
e:
	Fn10017(m, 42, 97192)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 97192)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	O = z & 255
	if O == 0 {
		goto e
	}
	if O != 7 {
		goto t
	}
	if base.I32_trunc_sat_f64_u(B) == 0 {
		goto e
	}
t:
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = l
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ay
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = az
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ay
	Fn3492(m, b+1888, bn, b+752)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(P)
	Q = e + P
	c1 = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+1616)))
	eS = *(*float64)(unsafe.Add(a, uint32(Q)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = c1
	Fn9120(m, b+1856, 2)
	a = m.M
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = u
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c7
	Fn9876(m, b+1584, b+736, b+720, b+704, b+688)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	eT = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	R = e + bq
	c9 = int64(*(*uint8)(unsafe.Add(a, uint32(R)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = c9
	eU = *(*float64)(unsafe.Add(a, uint32(R)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = eU
	Fn9120(m, b+1824, 2)
	a = m.M
	da = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = db
	eV = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = eV
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aA
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dc
	Fn10157(m, b+1776, b+672, 599480, 4565472)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = v
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = di
	Fn9876(m, b+1584, b+656, b+640, b+624, b+608)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	eW = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	S = e + bt
	dk = int64(*(*uint8)(unsafe.Add(a, uint32(S)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dk
	eX = *(*float64)(unsafe.Add(a, uint32(S)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = eX
	Fn9120(m, b+1744, 2)
	a = m.M
	eY = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = eY
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aB
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dl
	Fn10157(m, b+1712, b+592, 111688, 4565544)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = w
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dr
	Fn9876(m, b+1584, b+576, b+560, b+544, b+528)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	eZ = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	e0 = *(*float64)(unsafe.Add(a, uint32(c)+24))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	T = 5
	Fn9120(m, b+1696, T)
	a = m.M
	aS = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	g = e + base.I32_trunc_sat_f64_u(aS)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(ak)
	bx = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bx)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(dj)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(ds)
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(bw)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = eW
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4693396568642945024
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = eZ
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = aP
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = e0
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(T)
	U = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
	if U != 0 {
		goto u
	}
	by = Fn10115(m, 599784)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(by)
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aC
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dv
	Fn9394(m, b+1584, b+512, 2354352, b+496)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = l
	e1 = *(*float64)(unsafe.Add(a, uint32(c)+24))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	V = 5
	Fn9120(m, b+1664, V)
	a = m.M
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	h = e + base.I32_trunc_sat_f64_u(e2)
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = e3
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	bB = 7
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(bB)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(dx)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(c8)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(dw)
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(bA)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = eT
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = aS
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(h)+56)) = e1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(V)
	W = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	if W != 0 {
		goto w
	}
	bC = Fn10115(m, 599840)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(bC)
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aD
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dA
	Fn9394(m, b+1584, b+480, 2354424, b+464)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
x:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+1944))
	if bE != 72 {
		goto y
	}
	e4 = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	bF = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(e4))+12))
	if bF == 0 {
		goto z
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dC
	Fn10157(m, b+1648, b+384, 111680, 4565616)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dI
	Fn9870(m, b+1584, b+368, b+352, b+336)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
h:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(I)
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(L)
	goto k
l:
	av = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = av
	Fn10157(m, b+1584, b+928, 111680, 6261072)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	eR = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = eR
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ax
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c0
	Fn9870(m, b+1584, b+912, b+896, b+880)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
m:
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	o = Fn10049(m, bj, 72)
	a = m.M
	p = e + o
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o + 16
	N = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = N
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cS
	Fn10109(m, o, N, b+800)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(o)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = au
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cV
	Fn9301(m, b+1584, b+784, b+768)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
u:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(U)
	goto v
w:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(W)
	goto x
y:
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dP
	Fn10157(m, b+1632, b+448, 111680, 6261144)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dV
	Fn9870(m, b+1584, b+432, b+416, b+400)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto b
z:
	bI = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	q = Fn10049(m, bI, 72)
	a = m.M
	r = e + q
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q + 16
	X = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = X
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dK
	Fn10109(m, q, X, b+320)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(q)
	aE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aE
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dN
	Fn9301(m, b+1584, b+304, b+288)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto b
n:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(ab)
	goto o
p:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(ae)
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(ag)
	goto s
}
func Fn2600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var aY, a, aZ, a0, f, c, a1, J, Q, R, S, K, a2, a3, a4, T int32
	var U, L, N, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, O int32
	var bh, bi, V, W, bj, bk, bl, bm, bn, P, bo, bp, X, Y, bq, br int32
	var bs, bt, bu, h, i, Z, bv, bw, bx int32
	var d, aa, by, ab, ac, bz, ad, j, ae, af, bA, bB, bC, k, ag, bD int64
	var bE, bF, g, ah, bG, bH, bI, bJ, bK, bL, bM, bN, l, bO, bP, bQ int64
	var bR, bS, bT, ai, n, bU, aj, ak, o, al, am, bV, bW, bX, bY, an int64
	var p, ao, ap, bZ, q, aq, ar, b0, b1, b2, b3, b4, b5, as, r, at int64
	var au, b6, s, av, aw, ax, b7, t, b8, b9, ca, cb, cc, cd, ce, cf int64
	var cg, ch, u, ay, ci, cj, ck, cl, cm, v, cn, co, cp, cq, cr, cs int64
	var w, az, ct, cu, cv, cw, cx, cy, aA, cz, cA, cB, aB, x, cC, aC int64
	var aD, aE, aF, y, cD, cE, cF, cG, cH, z, aG, cI, cJ, cK, A, aH int64
	var aI, cL, cM, cN, cO, cP, cQ, B, cR, cS, cT, cU, cV, cW, cX, cY int64
	var C, aJ, aK, aL, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da int64
	var db, aM, D, dc, aN, aO, E, dd, de, df, dg, dh, di, dj, F, aP int64
	var dk, dl, dm, G, aQ, aR, dn, do, dp, dq, dr, ds, aS, aT, H, dt int64
	var du, dv, dw, dx, dy, I, aU, aV, aW, dz, dA, dB, dC, dD, aX, dE int64
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS int64
	var dT, dU, dV, dW, dX, dY, e, dZ, d0, d1, d2, d3, d4, d5, d6, d7 float64
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei float64
	aY = m.G0
	a = aY - 5120
	m.G0 = a
	if 33030144 <= uint32(a+3072) {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aZ-(a+3072)) < 131073 {
		goto b
	}
	Fn8678(m, a+3072)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = d
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	c = f + l1
	aa = int64(*(*uint8)(unsafe.Add(b, uint32(c)+80)))
	dT = *(*float64)(unsafe.Add(b, uint32(c)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+3040)) = dT
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = aa
	by = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = by
	ab = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = ab
	ac = 4692012077345144832
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = d
	Fn9870(m, a+3056, a+1792, a+1776, a+1760)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	J = 0
	Q = 2
	R = Fn10106(m, J, Q)
	b = m.M
	S = f + R
	*(*int32)(unsafe.Add(b, uint32(S))) = J
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+3024)) = base.F64_convert_i32_u(R)
	bz = int64(*(*uint8)(unsafe.Add(b, uint32(c)+96)))
	dU = *(*float64)(unsafe.Add(b, uint32(c)+88))
	*(*float64)(unsafe.Add(b, uint32(a)+3040)) = dU
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = bz
	K = Fn10106(m, J, Q)
	b = m.M
	ad = int64(*(*uint8)(unsafe.Add(b, uint32(c)+80)))
	dV = *(*float64)(unsafe.Add(b, uint32(c)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+2992)) = dV
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = j
	ae = 4685274407529086976
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = ae
	af = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = af
	bA = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = bA
	Fn9870(m, a+2528, a+1744, a+1728, a+1712)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = bC
	Fn10112(m, K, 0, a+1696)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(f+K))) = 1
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = k
	dW = *(*float64)(unsafe.Add(b, uint32(c)+104))
	*(*float64)(unsafe.Add(b, uint32(a)+2944)) = dW
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+2976)) = base.F64_convert_i32_u(K)
	ag = int64(*(*uint8)(unsafe.Add(b, uint32(c)+112)))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = k
	bD = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = ag
	bF = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = bF
	Fn9870(m, a+2928, a+1680, a+1664, a+1648)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = g
	ah = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = ah
	bG = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = bL
	Fn9933(m, a+3008, a+1632, a+1616, a+1600, a+1584, a+1568)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	bM = int64(*(*uint8)(unsafe.Add(b, uint32(c)+128)))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = bM
	dX = *(*float64)(unsafe.Add(b, uint32(c)+120))
	*(*float64)(unsafe.Add(b, uint32(a)+3040)) = dX
	T = 0
	U = 2
	L = Fn10106(m, T, U)
	b = m.M
	bN = int64(*(*uint8)(unsafe.Add(b, uint32(c)+144)))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = bN
	dY = *(*float64)(unsafe.Add(b, uint32(c)+136))
	*(*float64)(unsafe.Add(b, uint32(a)+2992)) = dY
	l = 37
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = l
	e = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+2976)) = e
	bO = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = bP
	bQ = int64(*(*uint8)(unsafe.Add(b, uint32(c)+160)))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = bQ
	dZ = *(*float64)(unsafe.Add(b, uint32(c)+152))
	*(*float64)(unsafe.Add(b, uint32(a)+2960)) = dZ
	N = Fn10106(m, T, U)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = l
	*(*float64)(unsafe.Add(b, uint32(a)+2928)) = e
	bR = int64(*(*uint8)(unsafe.Add(b, uint32(c)+208)))
	bS = int64(*(*uint8)(unsafe.Add(b, uint32(c)+192)))
	bT = int64(*(*uint8)(unsafe.Add(b, uint32(c)+176)))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = l
	d0 = *(*float64)(unsafe.Add(b, uint32(c)+200))
	d1 = *(*float64)(unsafe.Add(b, uint32(c)+184))
	d2 = *(*float64)(unsafe.Add(b, uint32(c)+168))
	*(*float64)(unsafe.Add(b, uint32(a)+2832)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = l
	*(*float64)(unsafe.Add(b, uint32(a)+2864)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = bT
	*(*float64)(unsafe.Add(b, uint32(a)+2896)) = d2
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = bS
	*(*float64)(unsafe.Add(b, uint32(a)+2880)) = d1
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = bR
	*(*float64)(unsafe.Add(b, uint32(a)+2848)) = d0
	ai = int64(*(*uint8)(unsafe.Add(b, uint32(c)+80)))
	d3 = *(*float64)(unsafe.Add(b, uint32(c)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+2816)) = d3
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = ai
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = ai
	bU = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = bU
	aj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = aj
	ak = 4685274407529086976
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = n
	Fn9870(m, a+2800, a+1552, a+1536, a+1520)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = o
	al = 4683252130767699968
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = al
	am = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = am
	bV = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = bY
	Fn9876(m, a+2784, a+1504, a+1488, a+1472, a+1456)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2768)) = e
	an = int64(*(*uint8)(unsafe.Add(b, uint32(c)+224)))
	d4 = *(*float64)(unsafe.Add(b, uint32(c)+216))
	*(*float64)(unsafe.Add(b, uint32(a)+2752)) = d4
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = p
	ao = 4647925921678884864
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = ao
	ap = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = ap
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = bZ
	Fn9870(m, a+2736, a+1440, a+1424, a+1408)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = q
	aq = 4683499520883949568
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = aq
	ar = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = ar
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = b5
	Fn9933(m, a+2720, a+1392, a+1376, a+1360, a+1344, a+1328)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2704)) = e
	as = int64(*(*uint8)(unsafe.Add(b, uint32(c)+80)))
	d5 = *(*float64)(unsafe.Add(b, uint32(c)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+2688)) = d5
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = r
	at = 4691231424089423872
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = at
	au = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = au
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = b6
	Fn9870(m, a+2672, a+1312, a+1296, a+1280)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2656)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = 37
	d6 = *(*float64)(unsafe.Add(b, uint32(c)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+2640)) = d6
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = s
	av = 4685274407529086976
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = av
	aw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = aw
	ax = int64(*(*uint8)(unsafe.Add(b, uint32(c)+80)))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = aw
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = b7
	Fn9870(m, a+2624, a+1264, a+1248, a+1232)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = t
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = cf
	Fn9933(m, a+2240, a+1216, a+1200, a+1184, a+1168, a+1152)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = ch
	Fn10112(m, N, 0, a+1136)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(f+N))) = 1
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = u
	*(*float64)(unsafe.Add(b, uint32(a)+2608)) = base.F64_convert_i32_u(N)
	ay = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = ay
	ci = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = u
	ck = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = cm
	Fn9876(m, a+2592, a+1120, a+1104, a+1088, a+1072)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	v = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = v
	cn = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = cq
	Fn9870(m, a+2192, a+1056, a+1040, a+1024)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = cs
	Fn10112(m, L, 0, a+1008)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(f+L))) = 1
	w = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = w
	*(*float64)(unsafe.Add(b, uint32(a)+2576)) = base.F64_convert_i32_u(L)
	az = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = az
	ct = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = w
	cv = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = cv
	Fn9870(m, a+2912, a+992, a+976, a+960)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(b, uint32(S)+12))
	if bf == 0 {
		goto c
	}
	cw = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cx
	Fn10157(m, a+2992, a+944, 111680, 4330608)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cy = int64(*(*uint8)(unsafe.Add(b, uint32(c)+240)))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = cy
	d7 = *(*float64)(unsafe.Add(b, uint32(c)+232))
	*(*float64)(unsafe.Add(b, uint32(a)+2944)) = d7
	O = Fn10106(m, 0, 2)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2928)) = e
	aA = 37
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = aA
	d8 = *(*float64)(unsafe.Add(b, uint32(c)+264))
	cz = int64(*(*uint8)(unsafe.Add(b, uint32(c)+272)))
	d9 = *(*float64)(unsafe.Add(b, uint32(c)+248))
	cA = int64(*(*uint8)(unsafe.Add(b, uint32(c)+256)))
	cB = int64(*(*uint8)(unsafe.Add(b, uint32(c)+288)))
	ea = *(*float64)(unsafe.Add(b, uint32(c)+280))
	*(*float64)(unsafe.Add(b, uint32(a)+2832)) = ea
	*(*float64)(unsafe.Add(b, uint32(a)+2816)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = cA
	*(*float64)(unsafe.Add(b, uint32(a)+2896)) = d9
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = cz
	*(*float64)(unsafe.Add(b, uint32(a)+2864)) = d8
	aB = int64(*(*uint8)(unsafe.Add(b, uint32(c)+80)))
	eb = *(*float64)(unsafe.Add(b, uint32(c)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+2800)) = eb
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = aB
	x = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = aB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = cC
	aC = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = aC
	aD = 4685274407529086976
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = x
	Fn9870(m, a+2144, a+928, a+912, a+896)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = aF
	y = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = y
	cD = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = aE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = cG
	Fn9876(m, a+2768, a+880, a+864, a+848, a+832)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2752)) = e
	cH = int64(*(*uint8)(unsafe.Add(b, uint32(c)+304)))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = cH
	ec = *(*float64)(unsafe.Add(b, uint32(c)+296))
	*(*float64)(unsafe.Add(b, uint32(a)+2736)) = ec
	V = 0
	W = Fn10106(m, V, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(f+W))) = V
	z = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = z
	*(*float64)(unsafe.Add(b, uint32(a)+2720)) = base.F64_convert_i32_u(W)
	aG = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aG
	cI = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = cJ
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = z
	cK = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = cK
	Fn9870(m, a+2704, a+816, a+800, a+784)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	A = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = A
	aH = 4683517662825807872
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = aH
	aI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = aI
	cL = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = cQ
	Fn9933(m, a+2688, a+768, a+752, a+736, a+720, a+704)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	B = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = B
	cR = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = cW
	Fn9876(m, a+2032, a+688, a+672, a+656, a+640)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = cY
	Fn10112(m, O, 0, a+624)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(f+O))) = 1
	C = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = C
	aJ = 4683242235163049984
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = aJ
	*(*float64)(unsafe.Add(b, uint32(a)+2672)) = base.F64_convert_i32_u(O)
	aK = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = aK
	aL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aL
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = c0
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aK
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = c1
	Fn9876(m, a+2656, a+608, a+592, a+576, a+560)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c7
	Fn9870(m, a+3040, a+544, a+528, a+512)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
d:
	dH = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = dM
	Fn2601(m, a+2144, l1, a+64, a+48, a+32)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if bx == 0 {
		goto e
	}
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = dQ
	Fn10004(m, l0, a+16, a)
	b = m.M
f:
	m.G0 = a + 5120
	return
a:
	return
c:
	c8 = int64(*(*uint8)(unsafe.Add(b, uint32(c)+240)))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = c8
	ed = *(*float64)(unsafe.Add(b, uint32(c)+232))
	*(*float64)(unsafe.Add(b, uint32(a)+2992)) = ed
	P = Fn10106(m, 0, 2)
	b = m.M
	c9 = int64(*(*uint8)(unsafe.Add(b, uint32(c)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = 37
	ee = *(*float64)(unsafe.Add(b, uint32(c)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+2928)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = c9
	*(*float64)(unsafe.Add(b, uint32(a)+2960)) = ee
	da = int64(*(*uint8)(unsafe.Add(b, uint32(c)+272)))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = da
	ef = *(*float64)(unsafe.Add(b, uint32(c)+264))
	*(*float64)(unsafe.Add(b, uint32(a)+2896)) = ef
	db = int64(*(*uint8)(unsafe.Add(b, uint32(c)+288)))
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = db
	eg = *(*float64)(unsafe.Add(b, uint32(c)+280))
	*(*float64)(unsafe.Add(b, uint32(a)+2880)) = eg
	eh = *(*float64)(unsafe.Add(b, uint32(c)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+2848)) = eh
	aM = int64(*(*uint8)(unsafe.Add(b, uint32(c)+80)))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = aM
	D = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aM
	dc = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = dc
	aN = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = aN
	aO = 4685274407529086976
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = D
	Fn9870(m, a+2832, a+496, a+480, a+464)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	E = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = E
	dd = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = di
	Fn9876(m, a+2816, a+448, a+432, a+416, a+400)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2800)) = e
	dj = int64(*(*uint8)(unsafe.Add(b, uint32(c)+304)))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = dj
	ei = *(*float64)(unsafe.Add(b, uint32(c)+296))
	*(*float64)(unsafe.Add(b, uint32(a)+2784)) = ei
	X = 0
	Y = Fn10106(m, X, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(f+Y))) = X
	F = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = F
	*(*float64)(unsafe.Add(b, uint32(a)+2768)) = base.F64_convert_i32_u(Y)
	aP = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aP
	dk = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = dl
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = F
	dm = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = dm
	Fn9870(m, a+2752, a+384, a+368, a+352)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	G = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = G
	aQ = 4683517662825807872
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = aQ
	aR = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aR
	dn = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ds
	Fn9933(m, a+2144, a+336, a+320, a+304, a+288, a+272)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = aT
	H = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = H
	dt = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = dw
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aT
	Fn9876(m, a+1872, a+256, a+240, a+224, a+208)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = dy
	Fn10112(m, P, 0, a+192)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(f+P))) = 1
	I = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = I
	aU = 4683242235163049984
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = aU
	*(*float64)(unsafe.Add(b, uint32(a)+2720)) = base.F64_convert_i32_u(P)
	aV = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = aV
	aW = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aW
	dz = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = dA
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aV
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dB
	Fn9876(m, a+2704, a+176, a+160, a+144, a+128)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = int32(*(*uint8)(unsafe.Add(b, _consts[2])))
	h = Fn10049(m, bu, 72)
	b = m.M
	i = f + h
	*(*int64)(unsafe.Add(b, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(i)+4)) = h + 16
	Z = 0
	*(*int32)(unsafe.Add(b, uint32(i))) = Z
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = dD
	Fn10109(m, h, Z, a+112)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(i))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1808)) = base.F64_convert_i32_u(h)
	aX = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aX
	dE = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = dG
	Fn9301(m, a+3040, a+96, a+80)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto d
e:
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(l0))) = dS
	goto f
}
func Fn2695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bO, b, bP, bQ, ae, c, i, bR, j, L, bS, af, ag, ah, bT, ai int32
	var k, bU, l, N, bV, aj, ak, al, bW, bX, bY, bZ, am, b0, b1, b2 int32
	var an, n, b3, o, O, b4, ao, ap, aq, b5, b6, ar, p, b7, q, P int32
	var b8, as, at, au, b9, ca, cb, av, cc, aw, r, cd, s, Q, ce, ax int32
	var ay, az, cf, cg, aA, t, ch, u, R, ci, aB, aC, aD, cj, ck, cl int32
	var aE, v, cm, w, S, cn, aF, aG, aH, co, cp, aI, x, cq, y, T int32
	var cr, aJ, aK, aL, cs, ct, aM, z, cu, A, U, cv, aN, aO, aP, cw int32
	var aQ, B, cx, C, V, cy, aR, aS, aT, cz, cA, cB, cC, aU, cD, cE int32
	var cF, W, cG, cH, cI, aV, D, cJ, E, X, cK, aW, aX, aY, cL, cM int32
	var cN, cO, aZ, F, cP, G, Y, cQ, a0, a1, a2, cR, cS, cT, cU, cV int32
	var cW, cX int32
	var d, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, a3, a4, c8, a5, c9 int64
	var da, a6, db, a7, dc, dd, de, df, dg, g, e, dh, di, dj, dk, Z int64
	var aa, a8, H, a9, dl, dm, dn, do, dp, dq, ba, bb, bc, dr, ds, dt int64
	var du, dv, dw, dx, dy, bd, be, I, bf, dz, dA, dB, dC, dD, dE, dF int64
	var dG, dH, bg, bh, ab, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, bi, bj int64
	var bk, J, bl, dR, dS, dT, dU, dV, dW, dX, dY, bm, bn, bo, K, bp int64
	var dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, bq, br int64
	var ed, bs, ee, ef, bt, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq int64
	var bu, er, es, et, eu, ev, ew, bv, ex, bw, ey, ez, bx, eA, by, eB int64
	var eC, bz, eD, eE, eF, eG, eH, eI, eJ, eK, bA, bB, eL, eM, bC, eN int64
	var eO, eP, bD, bE, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, bF int64
	var e0, e1, e2, e3, e4, ac, e5, bG, e6, h, f, e7, e8, e9, fa, bH float64
	var bI, fb, fc, bJ, fd, fe, bK, bL, ff, fg, fh, fi, fj, fk, fl, fm float64
	var fn, ad, fo, bM, bN, fp, fq, fr, fs, ft, fu float64
	_ = cc
	bO = m.G0
	b = bO - 3536
	m.G0 = b
	if 33030144 <= uint32(b+1472) {
		goto j
	}
	bP = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bP-(b+1472)) < 131073 {
		goto j
	}
	Fn8678(m, b+1472)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
j:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = d
	ae = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	e0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cY == 7 {
		goto E
	}
	i = ae
F:
	if i == 0 {
		j = ae
		goto G
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bR
G:
	if j == 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[10])))
	if int32(uint32(L)>>16) != j {
		goto k
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	af = c + bS
	ag = L & 65535
	ah = ag << 3
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = cZ
	e1 = *(*float64)(unsafe.Add(a, uint32(af+ah+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = e1
H:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = c3
	ai = 0
	e2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c4 == 7 {
		goto I
	}
	k = ai
J:
	if k == 0 {
		l = ai
		goto K
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bU
K:
	if l == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[11])))
	if int32(uint32(N)>>16) != l {
		goto l
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	aj = c + bV
	ak = N & 65535
	al = ak << 3
	c5 = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = c5
	e3 = *(*float64)(unsafe.Add(a, uint32(aj+al+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = e3
L:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a3
	Fn10157(m, b+1424, b+944, 125312, 3197184)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	if c8 != 1 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 1
	e4 = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_add(e4, float64(1))
N:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+1464))
	if bZ != 195 {
		goto f
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if db != 1 {
		goto f
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	if base.F64_ge(ac, float64(0)) == 0 {
		goto f
	}
	e5 = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	am = c + base.I32_trunc_sat_f64_u(e5)
	b0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if base.F64_lt(ac, base.F64_convert_i32_s(b0)) == 0 {
		goto f
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(am+base.I32_trunc_sat_f64_u(ac))+4)))
	a7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = a7
	bG = base.F64_convert_i32_u(b1)
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = bG
	g = a7
	h = bG
O:
	f = *(*float64)(unsafe.Add(a, uint32(l3)))
	e = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if e != 1 {
		goto P
	}
	if base.F64_eq(f, float64(123)) != 0 {
		goto m
	}
b:
	ar = 0
	e9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dn == 7 {
		goto Q
	}
	p = ar
R:
	if p == 0 {
		q = ar
		goto S
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = b7
S:
	if q == 0 {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[12])))
	if int32(uint32(P)>>16) != q {
		goto n
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	as = c + b8
	at = P & 65535
	au = at << 3
	do = int64(*(*uint8)(unsafe.Add(a, uint32(as+at+au&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = do
	fa = *(*float64)(unsafe.Add(a, uint32(as+au+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = fa
T:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ba
	Fn10157(m, b+1440, b+848, 263400, 3197400)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	if 1 < uint64(bc+-1) {
		goto U
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	bI = float64(0)
	if base.F64_gt(bH, bI)|base.F64_lt(bH, bI) == 1 {
		goto o
	}
c:
	aA = 0
	fd = *(*float64)(unsafe.Add(a, uint32(l2)))
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dE == 7 {
		goto V
	}
	t = aA
W:
	if t == 0 {
		u = aA
		goto X
	}
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = ch
X:
	if u == 0 {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[13])))
	if int32(uint32(R)>>16) != u {
		goto p
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aB = c + ci
	aC = R & 65535
	aD = aC << 3
	dF = int64(*(*uint8)(unsafe.Add(a, uint32(aB+aC+aD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = dF
	fe = *(*float64)(unsafe.Add(a, uint32(aB+aD+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = fe
Y:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bg
	Fn10157(m, b+3520, b+720, 263400, 3197616)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ab
	dI = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dI
	if 1 < uint64(ab+-1) {
		goto Z
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	bL = float64(0)
	if base.F64_gt(bK, bL)|base.F64_lt(bK, bL) == 1 {
		goto q
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(l1)
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = d2
	aM = 0
	fj = *(*float64)(unsafe.Add(a, uint32(l2)))
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d3 == 7 {
		goto aa
	}
	z = aM
ab:
	if z == 0 {
		A = aM
		goto ac
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = cu
ac:
	if A == 0 {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[14])))
	if int32(uint32(U)>>16) != A {
		goto r
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aN = c + cv
	aO = U & 65535
	aP = aO << 3
	d4 = int64(*(*uint8)(unsafe.Add(a, uint32(aN+aO+aP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = d4
	fk = *(*float64)(unsafe.Add(a, uint32(aN+aP+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = fk
ad:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = d8
	aQ = 0
	fl = *(*float64)(unsafe.Add(a, uint32(l2)))
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d9 == 7 {
		goto ae
	}
	B = aQ
af:
	if B == 0 {
		C = aQ
		goto ag
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = cx
ag:
	if C == 0 {
		goto s
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[15])))
	if int32(uint32(V)>>16) != C {
		goto s
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	aR = c + cy
	aS = V & 65535
	aT = aS << 3
	ea = int64(*(*uint8)(unsafe.Add(a, uint32(aR+aS+aT&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = ea
	fm = *(*float64)(unsafe.Add(a, uint32(aR+aT+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = fm
ah:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bq
	Fn10157(m, b+1312, b+496, 125312, 3197976)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if ed != 1 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 1
	fn = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_add(fn, float64(2))
aj:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+1352))
	if cC != 195 {
		goto g
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if eg != 1 {
		goto g
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	if base.F64_ge(ad, float64(0)) == 0 {
		goto g
	}
	fo = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	aU = c + base.I32_trunc_sat_f64_u(fo)
	cD = *(*int32)(unsafe.Add(a, uint32(aU)))
	if base.F64_lt(ad, base.F64_convert_i32_s(cD)) == 0 {
		goto g
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aU+base.I32_trunc_sat_f64_u(ad))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(cE)
ak:
	W = c + l1
	cG = *(*int32)(unsafe.Add(a, uint32(W)))
	el = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eq
	Fn2693(m, b+3520, cG, b+416, b+400, b+384)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if 1 < uint64(bu+-1) {
		goto al
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	bN = float64(0)
	if base.F64_gt(bM, bN)|base.F64_lt(bM, bN) == 1 {
		goto t
	}
u:
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(W)+16)))
	fu = *(*float64)(unsafe.Add(a, uint32(W)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bC
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eN
	Fn10157(m, b+1232, b+192, 376, 3198264)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eP
	Fn8763(m, b+1008, b+176)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	bD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bD
	bE = 4688296415238029312
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bD
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eT
	Fn9218(m, b+1216, b+160, b+144, b+128)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eZ
	Fn9870(m, b+3520, b+112, b+96, b+80)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
e:
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bF
	*(*int64)(unsafe.Add(a, uint32(l0))) = bF
	m.G0 = b + 3536
	return
a:
	return
E:
	i = base.I32_trunc_sat_f64_u(e0)
	goto F
k:
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c1
	Fn9162(m, b+3520, b+976, 45304, 3197040)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto H
I:
	k = base.I32_trunc_sat_f64_u(e2)
	goto J
l:
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c7
	Fn9162(m, b+3520, b+960, 245536, 3197112)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto L
M:
	a5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = a5
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = da
	a6 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a5
	Fn9558(m, b+1408, b+928, b+912)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto N
f:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = df
	Fn9869(m, b+1392, b+896, b+880)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	g = dg
	h = e6
	goto O
m:
	if g != 1 {
		goto am
	}
	if base.F64_ne(h, float64(124)) != 0 {
		goto b
	}
an:
	an = 0
	e7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dh == 7 {
		goto ao
	}
	n = an
ap:
	if n == 0 {
		o = an
		goto aq
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = b3
aq:
	if o == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[16])))
	if int32(uint32(O)>>16) != o {
		goto v
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ao = c + b4
	ap = O & 65535
	aq = ap << 3
	di = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = di
	e8 = *(*float64)(unsafe.Add(a, uint32(ao+aq+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = e8
ar:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = Z
	a8 = 4618441417868443648
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = a8
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = H
	a9 = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(b))) = a9
	Fn9876(m, b+3520, b+48, b+32, b+16, b)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto e
P:
	if base.I32_wrap_i64(e) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(f) != 123 {
		goto b
	}
	goto m
am:
	if base.I32_wrap_i64(g) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(h) != 124 {
		goto b
	}
	goto an
ao:
	n = base.I32_trunc_sat_f64_u(e7)
	goto ap
v:
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dk
	Fn9162(m, b+3520, b+64, 265416, 3197256)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto ar
Q:
	p = base.I32_trunc_sat_f64_u(e9)
	goto R
n:
	dp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dq
	Fn9162(m, b+3520, b+864, 245536, 3197328)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto T
o:
	if e != 1 {
		goto as
	}
	if base.F64_eq(f, float64(62)) != 0 {
		goto h
	}
	if base.F64_ne(f, float64(60)) != 0 {
		goto c
	}
h:
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = du
	aw = 0
	fb = *(*float64)(unsafe.Add(a, uint32(l2)))
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dv == 7 {
		goto at
	}
	r = aw
au:
	if r == 0 {
		s = aw
		goto av
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = cd
av:
	if s == 0 {
		goto w
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[17])))
	if int32(uint32(Q)>>16) != s {
		goto w
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ax = c + ce
	ay = Q & 65535
	az = ay << 3
	dw = int64(*(*uint8)(unsafe.Add(a, uint32(ax+ay+az&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = dw
	fc = *(*float64)(unsafe.Add(a, uint32(ax+az+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = fc
aw:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bd
	if e != 1 {
		goto ax
	}
	if base.F64_ne(f, float64(62)) != 0 {
		goto i
	}
ay:
	bJ = float64(48)
az:
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = bJ
	bf = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = I
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dC = *(*int64)(unsafe.Add(a, uint32(l2)))
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dB
	Fn9876(m, b+3520, b+800, b+784, b+768, b+752)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto e
U:
	if bc == 0 {
		goto c
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ds
	cb = Fn10003(m, b+832)
	a = m.M
	if cb == 0 {
		goto c
	}
	goto o
as:
	av = base.I32_trunc_sat_f64_u(f)
	cc = base.B2i32(base.I32_wrap_i64(e) != 1)
	if base.I32_wrap_i64(e) != 1 {
		goto aA
	}
	if av == 62 {
		goto h
	}
aA:
	if base.I32_wrap_i64(e) != 1 {
		goto c
	}
	if av != 60 {
		goto c
	}
	goto h
at:
	r = base.I32_trunc_sat_f64_u(fb)
	goto au
w:
	dx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dy
	Fn9162(m, b+3520, b+816, 265416, 3197472)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto aw
i:
	bJ = float64(47)
	goto az
ax:
	if base.I32_wrap_i64(e) != 1 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(f) == 62 {
		goto ay
	}
	goto i
V:
	t = base.I32_trunc_sat_f64_u(fd)
	goto W
p:
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dH
	Fn9162(m, b+3520, b+736, 245536, 3197544)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto Y
q:
	if e != 1 {
		goto aB
	}
	if base.F64_ne(f, float64(63)) != 0 {
		goto d
	}
aC:
	if g != 1 {
		goto aD
	}
	if base.F64_eq(h, float64(46)) != 0 {
		goto x
	}
y:
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dU
	aI = 0
	fh = *(*float64)(unsafe.Add(a, uint32(l2)))
	dV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dV == 7 {
		goto aE
	}
	x = aI
aF:
	if x == 0 {
		y = aI
		goto aG
	}
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = cq
aG:
	if y == 0 {
		goto z
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[18])))
	if int32(uint32(T)>>16) != y {
		goto z
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aJ = c + cr
	aK = T & 65535
	aL = aK << 3
	dW = int64(*(*uint8)(unsafe.Add(a, uint32(aJ+aK+aL&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = dW
	fi = *(*float64)(unsafe.Add(a, uint32(aJ+aL+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = fi
aH:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bn
	bo = 4625478292286210048
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bo
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = K
	bp = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bm
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dZ
	Fn9876(m, b+3520, b+672, b+656, b+640, b+624)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto e
Z:
	if ab == 0 {
		goto d
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dK
	cl = Fn10003(m, b+704)
	a = m.M
	if cl == 0 {
		goto d
	}
	goto q
aB:
	if base.I32_wrap_i64(e) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(f) != 63 {
		goto d
	}
	goto aC
x:
	dL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dM
	aE = 0
	ff = *(*float64)(unsafe.Add(a, uint32(l2)))
	dN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dN == 7 {
		goto aI
	}
	v = aE
aJ:
	if v == 0 {
		w = aE
		goto aK
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = cm
aK:
	if w == 0 {
		goto A
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[19])))
	if int32(uint32(S)>>16) != w {
		goto A
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aF = c + cn
	aG = S & 65535
	aH = aG << 3
	dO = int64(*(*uint8)(unsafe.Add(a, uint32(aF+aG+aH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = dO
	fg = *(*float64)(unsafe.Add(a, uint32(aF+aH+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = fg
aL:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bj
	bk = 4625759767262920704
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bk
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = J
	bl = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bi
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dR
	Fn9876(m, b+3520, b+592, b+576, b+560, b+544)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto e
aD:
	if base.I32_wrap_i64(g) != 1 {
		goto y
	}
	if base.I32_trunc_sat_f64_u(h) != 46 {
		goto y
	}
	goto x
aI:
	v = base.I32_trunc_sat_f64_u(ff)
	goto aJ
A:
	dP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dQ
	Fn9162(m, b+3520, b+608, 265416, 3197688)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto aL
aE:
	x = base.I32_trunc_sat_f64_u(fh)
	goto aF
z:
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dY
	Fn9162(m, b+3520, b+688, 265416, 3197760)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto aH
aa:
	z = base.I32_trunc_sat_f64_u(fj)
	goto ab
r:
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d6
	Fn9162(m, b+3520, b+528, 45304, 3197832)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto ad
ae:
	B = base.I32_trunc_sat_f64_u(fl)
	goto af
s:
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ec
	Fn9162(m, b+3520, b+512, 245536, 3197904)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto ah
ai:
	bs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bs
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ef
	bt = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bs
	Fn9558(m, b+1296, b+480, b+464)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto aj
g:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ek
	Fn9869(m, b+1280, b+448, b+432)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto ak
t:
	aV = 0
	fp = *(*float64)(unsafe.Add(a, uint32(l2)))
	et = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if et == 7 {
		goto aM
	}
	D = aV
aN:
	if D == 0 {
		E = aV
		goto aO
	}
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = cJ
aO:
	if E == 0 {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[20])))
	if int32(uint32(X)>>16) != E {
		goto B
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	aW = c + cK
	aX = X & 65535
	aY = aX << 3
	eu = int64(*(*uint8)(unsafe.Add(a, uint32(aW+aX+aY&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = eu
	fq = *(*float64)(unsafe.Add(a, uint32(aW+aY+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = fq
aP:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bv
	ex = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ex
	if base.I32_wrap_i64(bv) == 0 {
		goto aQ
	}
	bw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bw
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ez
	bx = 4683347788279316480
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bw
	Fn9303(m, b+1232, b+336, b+320, 1558171334)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if eA != 1 {
		goto aR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	fr = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_add(fr, float64(2))
aS:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eG
	Fn9166(m, b+1248, b+272, 125312, b+256, 3198120, 1)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	aZ = 0
	fs = *(*float64)(unsafe.Add(a, uint32(l2)))
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eH == 7 {
		goto aT
	}
	F = aZ
aU:
	if F == 0 {
		G = aZ
		goto aV
	}
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = cP
aV:
	if G == 0 {
		goto C
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[21])))
	if int32(uint32(Y)>>16) != G {
		goto C
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	a0 = c + cQ
	a1 = Y & 65535
	a2 = a1 << 3
	eI = int64(*(*uint8)(unsafe.Add(a, uint32(a0+a1+a2&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = eI
	ft = *(*float64)(unsafe.Add(a, uint32(a0+a2+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = ft
D:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bA
	eL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eM
	Fn9881(m, b+3520, b+224, b+208)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto e
al:
	if bu == 0 {
		goto u
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = es
	cI = Fn10003(m, b+368)
	a = m.M
	if cI == 0 {
		goto u
	}
	goto t
aM:
	D = base.I32_trunc_sat_f64_u(fp)
	goto aN
B:
	ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ew
	Fn9162(m, b+3520, b+352, 245536, 3198048)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto aP
aQ:
	Fn10017(m, 42, 96824)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	by = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = by
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eC
	bz = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = by
	Fn9558(m, b+1040, b+304, b+288)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto aS
aT:
	F = base.I32_trunc_sat_f64_u(fs)
	goto aU
C:
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eK
	Fn9162(m, b+3520, b+240, 280320, 3198192)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto D
	goto D
}
func Fn3104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aY, b, aZ, a0, a1, a2, a3, d, k, C, u, a4, D, E, e, F int32
	var a5, a6, G, a7, v, a8, a9, ba, H, bb, bc, bd, be, l, f, bf int32
	var I, J, w, bg, bh, bi, K, bj, bk, bl, bm, bn, L, x, bo, bp int32
	var bq, N, br, bs, bt, O, bu, P, bv, bw, bx, by, bz, bA, bB, bC int32
	var n, o, Q, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, bR int32
	var c, R, S, p, bS, bT, T, U, bU, bV, bW, bX, g, bY, bZ, b0 int64
	var b1, h, V, W, b2, b3, b4, b5, b6, b7, b8, X, Y, Z, b9, aa int64
	var ca, cb, y, ab, ac, cc, cd, ad, ae, z, af, q, i, A, ag, ce int64
	var cf, ah, ai, aj, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr int64
	var ak, al, cs, am, ct, cu, cv, B, an, ao, j, ap, aq, cw, cx, cy int64
	var cz, ar, as, cA, cB, cC, cD, at, au, cE, av, cF, cG, cH, cI, cJ int64
	var aw, cK, cL, cM, cN, r, cO, ax, ay, cP, cQ, az, cR, cS, cT, cU int64
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, aA int64
	var aB, da, db, s, dc, dd, de, df, aC, aD, dg, dh, di, dj, dk, dl int64
	var aE, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA int64
	var dB, dC, aF, aG, aH, dD, t, dE, dF, dG, dH, dI, dJ, aI, dK, dL int64
	var aJ, aK, dM, dN, dO, dP, dQ, dR, aL, aM, dS, dT, dU, dV, dW, dX int64
	var dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, aN, aO, d8, d9, ea, eb int64
	var aP, aQ, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep int64
	var eq, er, es, et, eu, ev, ew, ex, aR, aS, ey, ez, eA, eB, eC, eD int64
	var eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN int64
	var eO, eP, aT, aU, eQ, aV, eR, eS, eT, eU, eV, eW, eX, aW, aX, eY float64
	var eZ, e0 float64
	aY = m.G0
	b = aY - 3904
	m.G0 = b
	if 33030144 <= uint32(b+1840) {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aZ-(b+1840)) < 131073 {
		goto l
	}
	Fn8678(m, b+1840)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
l:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = c
	R = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if base.I32_wrap_i64(R) != 0 {
		p = R
		goto w
	}
	S = 1
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l6))) = 0
	p = S
w:
	bS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bT
	Fn10157(m, b+1824, b+1120, 130624, 6128016)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = T
	eO = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	U = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1832)))
	if U == 72 {
		goto x
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bV
	Fn9115(m, b+1808, b+1104)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bX
	Fn10116(m, b+1088)
	a = m.M
x:
	a3 = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	k = d + l1
	C = base.I32_trunc_sat_f64_u(eO)
	u = d + C
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	D = b + 1312
	E = b + 1248
	e = a3
m:
	if U != 72 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if F <= e {
		goto b
	}
	if uint32(F) <= uint32(e) {
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(a5) <= uint32(e) {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	g = *(*int64)(unsafe.Add(a, uint32(d+a6+e<<3)))
	if g == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(g) {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = g
d:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = Z
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = b9
	if base.I32_wrap_i64(Z) != 0 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(C)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aa
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ca
	Fn9424(m, b+1776, b+1024, e)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
A:
	l = e + 1
e:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cb
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = y
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ab
	aV = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	f = base.I32_wrap_i64(ab)
	if uint32(f+-80) < 12 {
		A = y
		goto n
	}
	ac = 0
	if f == 72 {
		q = ac
		goto o
	}
	if f == 195 {
		q = ac
		goto o
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cd
	Fn9115(m, b+3888, b+1008)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ad
	Fn10116(m, b+992)
	a = m.M
	eR = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	I = base.I32_trunc_sat_f64_u(eR)
	z = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	af = z & 4294967295
	if af != 0 {
		goto p
	}
	if I != 0 {
		goto p
	}
	q = z
o:
	if f != 72 {
		A = q
		goto n
	}
	J = base.I32_trunc_sat_f64_u(aV)
	w = d + J
	bg = *(*int32)(unsafe.Add(a, uint32(w)))
	if bg == 0 {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if bh == 0 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(w)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+bi)))
	if i == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(i) {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = i
g:
	al = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = al
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cs
	if base.I32_wrap_i64(al) != 0 {
		goto C
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(J)
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = am
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ct
	Fn9424(m, b+1712, b+976, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
C:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = cv
	B = q
q:
	an = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = an
	if f != 72 {
		goto D
	}
	L = base.I32_trunc_sat_f64_u(aV)
	x = d + L
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(bo) < 2 {
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(bp) <= 1 {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+bq)+8))
	if j == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(j) {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = j
i:
	au = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = au
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cE
	if base.I32_wrap_i64(au) != 0 {
		goto F
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(L)
	av = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = av
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cF
	Fn9424(m, b+1680, b+800, 1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
F:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cH
r:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = cJ
	O = 0
	aw = B
G:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cL
	if aw != 0 {
		goto H
	}
	if O == 0 {
		goto I
	}
H:
	Fn10117(m)
	a = m.M
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cN
	Fn9116(m, b+3888, b+784)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
I:
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = r
	cO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cO
	if r == 0 {
		goto s
	}
	eS = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	P = base.I32_trunc_sat_f64_u(eS)
	if r != 7 {
		goto J
	}
	if P == 0 {
		goto s
	}
J:
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ax
	ay = 4691518808941133824
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ax
	cP = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cQ
	Fn8883(m, b+3888, b+768, b+752)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	eT = *(*float64)(unsafe.Add(a, uint32(b)+3888))
	az = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = eT
	if az&4294967167 != 67 {
		goto K
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cS
L:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	if cX&4294967167 != 67 {
		goto M
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = cZ
N:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	eU = *(*float64)(unsafe.Add(a, uint32(b)+3888))
	Fn10157(m, b+1648, b+704, 896072, 6128088)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if c5&4294967167 != 67 {
		goto O
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = c7
P:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aB
	da = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(E))) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = db
	*(*int64)(unsafe.Add(a, uint32(D))) = aB
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = aA
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = 4687606746569506816
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c4
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = 4682408805349195776
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = 4693603826584780800
	Fn10143(m, b+1616, 7, b+1232)
	a = m.M
	if base.I32_wrap_i64(r) != 72 {
		goto Q
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d+P)+12))
	if bA == 0 {
		goto R
	}
	dc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = df
	Fn10157(m, b+1552, b+608, 111680, 6128160)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aD
	dg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dh = *(*int64)(unsafe.Add(a, uint32(l4)))
	di = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dg
	Fn9870(m, b+1584, b+592, b+576, b+560)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
S:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ds
T:
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(l1)
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[22]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aF
	eV = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = eV
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[24]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aG
	eW = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = eW
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[26]))))
	eX = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = eX
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aF
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = t
	dE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aH
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dH
	Fn9933(m, b+1632, b+496, b+480, b+464, b+448, b+432)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if bH != 6 {
		goto U
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dJ
	Fn8778(m, b+1184, b+272)
	a = m.M
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if 1 < uint64(aI+-1) {
		goto V
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	aX = float64(0)
	if base.F64_gt(aW, aX)|base.F64_lt(aW, aX) == 1 {
		goto t
	}
u:
	es = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ex
	if p != 1 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 1
	e0 = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_add(e0, float64(1))
v:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b))) = eJ
	Fn9933(m, b+3888, b+64, b+48, b+32, b+16, b)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eL
X:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eN
	e = l
	goto m
a:
	return
c:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = Y
	goto d
b:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if b4 != 0 {
		goto Y
	}
	eQ = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	if base.I32_trunc_sat_f64_u(eQ) == 0 {
		goto Z
	}
Y:
	Fn10117(m)
	a = m.M
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = b6
	Fn9116(m, b+3888, b+1040)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
Z:
	bd = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bd == 0 {
		goto aa
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b8
ab:
	m.G0 = b + 3904
	return
y:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bZ
	Fn9207(m, b+3888, b+1072)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = b1
	eP = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	v = d + base.I32_trunc_sat_f64_u(eP)
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(a8) < 3 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(a9) <= 2 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(v)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+ba)+16))
	if h == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(h) {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = h
k:
	W = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if 1 < uint64(W+-1) {
		goto ad
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	aU = float64(0)
	if base.F64_gt(aT, aU)|base.F64_lt(aT, aU) != 1 {
		l = e
		goto e
	}
	goto b
z:
	if g&4398046511104 != 0 {
		G = b + 3888
		*(*int64)(unsafe.Add(a, uint32(G)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
j:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = V
	goto k
ac:
	if h&4398046511104 != 0 {
		H = b + 1456
		*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto k
ad:
	if W == 0 {
		l = e
		goto e
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = b3
	bb = Fn10003(m, b+1056)
	a = m.M
	if bb == 0 {
		l = e
		goto e
	}
	goto b
aa:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	goto ab
f:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = ak
	goto g
p:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cl
	Fn9207(m, b+1744, b+960)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cp
	Fn9207(m, b+3888, b+944)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = cr
	O = base.B2i32(af == 0) | base.B2i32(I != 0)
	aw = z
	goto G
n:
	if f&-129 != 67 {
		goto ae
	}
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ag
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cf
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ag
	Fn9060(m, b+1728, b+896, b+880)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	B = A
	goto q
B:
	if i&4398046511104 != 0 {
		K = b + 3888
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto g
ae:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ai
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aj
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aj
	Fn9878(m, b+3888, b+928, b+912)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = cj
	B = A
	goto q
h:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = at
	goto i
D:
	if f&-129 != 67 {
		goto af
	}
	ap = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ap
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aq
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aq
	Fn9060(m, b+3888, b+832, b+816)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cz
	goto r
E:
	if j&4398046511104 != 0 {
		N = b + 3888
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto i
af:
	ar = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ar
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = as
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = as
	Fn9878(m, b+3888, b+864, b+848)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cD
	goto r
s:
	Fn10017(m, 42, 97192)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cU
	Fn9072(m, b+1344, b+736)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto L
M:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c1
	Fn9072(m, b+3888, b+720)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto N
O:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c9
	Fn9072(m, b+3888, b+688)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto P
Q:
	dt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dw
	Fn10157(m, b+1520, b+672, 111680, 6324792)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dA = *(*int64)(unsafe.Add(a, uint32(l4)))
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dz
	Fn9870(m, b+1600, b+656, b+640, b+624)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto T
R:
	n = Fn10049(m, a4, 72)
	a = m.M
	o = d + n
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = n + 16
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dl
	Fn10109(m, n, Q, b+544)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	aE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aE
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(n)
	dm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dn = *(*int64)(unsafe.Add(a, uint32(l4)))
	do = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dm
	Fn9301(m, b+3888, b+528, b+512)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dq
	goto S
U:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aN
	Fn10157(m, b+3888, b+416, 96720, 6324864)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eb
	if p != 1 {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 1
	eZ = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_add(eZ, float64(1))
ah:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ep
	Fn9924(m, b+3888, b+368, b+352, b+336, b+320, b+304, b+288)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = er
	e = l
	goto m
t:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aJ
	Fn10157(m, b+1568, b+240, 96720, 6128232)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dR
	if p != 1 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 1
	eY = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_add(eY, float64(1))
aj:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d5
	Fn9924(m, b+3888, b+192, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = d7
	goto X
V:
	if aI == 0 {
		goto u
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dL
	bI = Fn10003(m, b+256)
	a = m.M
	if bI == 0 {
		goto u
	}
	goto t
ai:
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aL
	aM = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aM
	dS = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aL
	Fn9558(m, b+1504, b+224, b+208)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto aj
ag:
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aP
	aQ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aQ
	ec = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aP
	Fn9558(m, b+1488, b+400, b+384)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto ah
W:
	aR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aR
	aS = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aS
	ey = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	Fn9558(m, b+1536, b+96, b+80)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto v
	goto v
}
func Fn3177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b8, b, b9, ca, cb, cc, aq, e, h, cd, i, N, ce, ar, as, at int32
	var cf, cg, au, j, ch, k, O, ci, av, aw, ax, cj, ck, cl, cm, ay int32
	var f, l, cn, n, P, co, az, aA, aB, cp, cq, aC, o, cr, p, Q int32
	var cs, aD, aE, aF, ct, cu, cv, aG, cw, cx, aH, cy, d, aI, q, cz int32
	var r, R, cA, aJ, aK, aL, cB, cC, aM, s, cD, t, S, cE, aN, aO int32
	var aP, cF, cG, c, aQ, u, cH, v, T, cI, aR, aS, aT, cJ, cK, cL int32
	var cM, cN, aU, w, cO, x, U, cP, aV, aW, aX, cQ, cR, aY, y, cS int32
	var z, V, cT, aZ, a0, a1, cU, cV, a2, A, cW, B, W, cX, a3, a4 int32
	var a5, cY, cZ, a6, C, c0, D, X, c1, a7, a8, a9, c2, c3, c4, c5 int32
	var c6, ba, E, c7, F, Y, c8, bb, bc, bd, c9, da, be, G, db, H int32
	var Z, dc, bf, bg, bh, dd, de, bi, I, df, J, aa, dg, bj, bk, bl int32
	var dh, di, bm, K, dj, L, ab, dk, bn, bo, bp, dl, dm, dn, do int32
	var g, dp, dq, bq, dr, ds, dt, du, dv, dw, dx, dy, ac, ad, br, bs int64
	var dz, dA, dB, dC, dD, dE, bt, bu, dF, dG, dH, dI, ae, dJ, dK, dL int64
	var dM, dN, dO, dP, dQ, dR, af, ag, bv, bw, dS, dT, dU, dV, dW, dX int64
	var bx, by, dY, dZ, d0, d1, ah, d2, d3, d4, d5, d6, d7, d8, d9, ea int64
	var ai, aj, bz, bA, eb, ec, ed, ee, ef, eg, bB, bC, eh, ei, ej, ek int64
	var el, em, en, eo, bD, bE, ep, eq, er, es, et, eu, ev, ew, ex, ey int64
	var ak, ez, eA, eB, eC, eD, eE, eF, bF, bG, eG, eH, eI, eJ, eK, eL int64
	var eM, eN, al, am, bH, bI, eO, eP, eQ, eR, eS, eT, bJ, bK, eU, eV int64
	var eW, eX, eY, eZ, e0, e1, bL, bM, e2, e3, e4, e5, e6, e7, e8, e9 int64
	var fa, fb, an, fc, fd, fe, ff, fg, fh, fi, bN, bO, fj, fk, fl, fm int64
	var fn, fo, fp, fq, ao, ap, bP, bQ, fr, fs, ft, fu, fv, fw, bR, bS int64
	var fx, fy, fz, fA, fB, fC, fD, fE, bT, bU, fF, fG, bV, bW, fH, fI int64
	var fJ, fK, fL, fM, bX int64
	var bY, bZ, fN, fO, fP, fQ, b0, b1, fR, fS, fT, fU, b2, b3, fV, fW float64
	var fX, fY, fZ, f0, b4, b5, f1, f2, f3, f4, f5, f6, f7, f8, b6, b7 float64
	var f9, ga, gb, gc, gd, ge, gf, gg float64
	b8 = m.G0
	b = b8 - 3280
	m.G0 = b
	if 33030144 <= uint32(b+1232) {
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(b9-(b+1232)) < 131073 {
		goto g
	}
	Fn8678(m, b+1232)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
g:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = g
	dp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dq
	Fn10157(m, b+1216, b+1040, 123784, 3878232)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if 1 < uint64(bq+-1) {
		goto B
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	bZ = float64(0)
	if base.F64_gt(bY, bZ)|base.F64_lt(bY, bZ) == 1 {
		goto h
	}
b:
	dH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dI
	Fn10157(m, b+1136, b+896, 123896, 3878448)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ae
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dJ
	if 1 < uint64(ae+-1) {
		goto C
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	b1 = float64(0)
	if base.F64_gt(b0, b1)|base.F64_lt(b0, b1) == 1 {
		goto i
	}
c:
	d0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d1
	Fn10157(m, b+1136, b+752, 177440, 3878664)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ah
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = d2
	if 1 < uint64(ah+-1) {
		goto D
	}
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	b3 = float64(0)
	if base.F64_gt(b2, b3)|base.F64_lt(b2, b3) == 1 {
		d = aG
		goto j
	}
	c = aG
d:
	ej = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ek
	aQ = 0
	fZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	el = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if el == 7 {
		goto E
	}
	u = aQ
F:
	if u == 0 {
		v = aQ
		goto G
	}
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = cH
G:
	if v == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[28])))
	if int32(uint32(T)>>16) != v {
		goto k
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aR = c + cI
	aS = T & 65535
	aT = aS << 3
	em = int64(*(*uint8)(unsafe.Add(a, uint32(aR+aS+aT&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = em
	f0 = *(*float64)(unsafe.Add(a, uint32(aR+aT+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = f0
H:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bD
	ep = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eq
	Fn10157(m, b+1168, b+592, 368, 3878952)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eu = *(*int64)(unsafe.Add(a, uint32(l2)))
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = et
	Fn9870(m, b+1136, b+576, b+560, b+544)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ey
	Fn10157(m, b+1136, b+528, 177168, 3879024)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ak
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ez
	if 1 < uint64(ak+-1) {
		goto I
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	b5 = float64(0)
	if base.F64_gt(b4, b5)|base.F64_lt(b4, b5) == 1 {
		goto l
	}
e:
	fa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fb
	Fn10157(m, b+1136, b+256, 6328, 3879456)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = an
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fc
	if 1 < uint64(an+-1) {
		goto J
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	b7 = float64(0)
	if base.F64_gt(b6, b7)|base.F64_lt(b6, b7) == 1 {
		goto m
	}
f:
	do = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if do == 0 {
		goto K
	}
	fL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fM
L:
	m.G0 = b + 3280
	return
a:
	return
h:
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = du
	aq = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	fN = *(*float64)(unsafe.Add(a, uint32(l2)))
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dv == 7 {
		goto M
	}
	h = aq
N:
	if h == 0 {
		i = aq
		goto O
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(e+h)+6)))
	i = cd
O:
	if i == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(e+i<<2&28)+uint32(_consts[29])))
	if int32(uint32(N)>>16) != i {
		goto n
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e+h)+12))
	ar = e + ce
	as = N & 65535
	at = as << 3
	dw = int64(*(*uint8)(unsafe.Add(a, uint32(ar+as+at&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dw
	fO = *(*float64)(unsafe.Add(a, uint32(ar+at+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = fO
P:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ac
	br = 4683242784918863872
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = br
	bs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ad
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = br
	Fn9870(m, b+1136, b+992, b+976, b+960)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	au = 0
	fP = *(*float64)(unsafe.Add(a, uint32(l2)))
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dB == 7 {
		goto Q
	}
	j = au
R:
	if j == 0 {
		k = au
		goto S
	}
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(e+j)+6)))
	k = ch
S:
	if k == 0 {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(e+k<<2&28)+uint32(_consts[30])))
	if int32(uint32(O)>>16) != k {
		goto o
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e+j)+12))
	av = e + ci
	aw = O & 65535
	ax = aw << 3
	dC = int64(*(*uint8)(unsafe.Add(a, uint32(av+aw+ax&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dC
	fQ = *(*float64)(unsafe.Add(a, uint32(av+ax+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = fQ
T:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bt
	dF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dG
	Fn9881(m, b+1136, b+928, b+912)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto b
B:
	if bq == 0 {
		goto b
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ds
	cc = Fn10003(m, b+1024)
	a = m.M
	if cc == 0 {
		goto b
	}
	goto h
M:
	h = base.I32_trunc_sat_f64_u(fN)
	goto N
n:
	dx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dy
	Fn9162(m, b+1136, b+1008, 444072, 3878304)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto P
Q:
	j = base.I32_trunc_sat_f64_u(fP)
	goto R
o:
	dD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dE
	Fn9162(m, b+1136, b+944, 444040, 3878376)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto T
i:
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dN
	ay = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	fR = *(*float64)(unsafe.Add(a, uint32(l2)))
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dO == 7 {
		goto U
	}
	l = ay
V:
	if l == 0 {
		n = ay
		goto W
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(f+l)+6)))
	n = cn
W:
	if n == 0 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(f+n<<2&28)+uint32(_consts[31])))
	if int32(uint32(P)>>16) != n {
		goto p
	}
	co = *(*int32)(unsafe.Add(a, uint32(f+l)+12))
	az = f + co
	aA = P & 65535
	aB = aA << 3
	dP = int64(*(*uint8)(unsafe.Add(a, uint32(az+aA+aB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dP
	fS = *(*float64)(unsafe.Add(a, uint32(az+aB+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = fS
X:
	af = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = af
	bv = 4683250481500258304
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bv
	bw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ag
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bv
	Fn9870(m, b+1136, b+848, b+832, b+816)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	aC = 0
	fT = *(*float64)(unsafe.Add(a, uint32(l2)))
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dU == 7 {
		goto Y
	}
	o = aC
Z:
	if o == 0 {
		p = aC
		goto aa
	}
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(f+o)+6)))
	p = cr
aa:
	if p == 0 {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f+p<<2&28)+uint32(_consts[32])))
	if int32(uint32(Q)>>16) != p {
		goto q
	}
	cs = *(*int32)(unsafe.Add(a, uint32(f+o)+12))
	aD = f + cs
	aE = Q & 65535
	aF = aE << 3
	dV = int64(*(*uint8)(unsafe.Add(a, uint32(aD+aE+aF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dV
	fU = *(*float64)(unsafe.Add(a, uint32(aD+aF+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = fU
ab:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bx
	dY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dZ
	Fn9881(m, b+1136, b+784, b+768)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto c
C:
	if ae == 0 {
		goto c
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dL
	cm = Fn10003(m, b+880)
	a = m.M
	if cm == 0 {
		goto c
	}
	goto i
U:
	l = base.I32_trunc_sat_f64_u(fR)
	goto V
p:
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dR
	Fn9162(m, b+1136, b+864, 444072, 3878520)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto X
Y:
	o = base.I32_trunc_sat_f64_u(fT)
	goto Z
q:
	dW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dX
	Fn9162(m, b+1136, b+800, 444040, 3878592)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto ab
j:
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = d6
	aI = 0
	fV = *(*float64)(unsafe.Add(a, uint32(l2)))
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d7 == 7 {
		goto ac
	}
	q = aI
ad:
	if q == 0 {
		r = aI
		goto ae
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(d+q)+6)))
	r = cz
ae:
	if r == 0 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(d+r<<2&28)+uint32(_consts[33])))
	if int32(uint32(R)>>16) != r {
		goto r
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d+q)+12))
	aJ = d + cA
	aK = R & 65535
	aL = aK << 3
	d8 = int64(*(*uint8)(unsafe.Add(a, uint32(aJ+aK+aL&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d8
	fW = *(*float64)(unsafe.Add(a, uint32(aJ+aL+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = fW
af:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ai
	bz = 4685336804813963264
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bz
	bA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aj
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bz
	Fn9870(m, b+1136, b+704, b+688, b+672)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aM = 0
	fX = *(*float64)(unsafe.Add(a, uint32(l2)))
	ed = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ed == 7 {
		goto ag
	}
	s = aM
ah:
	if s == 0 {
		t = aM
		goto ai
	}
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(d+s)+6)))
	t = cD
ai:
	if t == 0 {
		goto s
	}
	S = *(*int32)(unsafe.Add(a, uint32(d+t<<2&28)+uint32(_consts[34])))
	if int32(uint32(S)>>16) != t {
		goto s
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d+s)+12))
	aN = d + cE
	aO = S & 65535
	aP = aO << 3
	ee = int64(*(*uint8)(unsafe.Add(a, uint32(aN+aO+aP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ee
	fY = *(*float64)(unsafe.Add(a, uint32(aN+aP+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = fY
aj:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bB
	eh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ei
	Fn9881(m, b+1136, b+640, b+624)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	c = d
	goto d
D:
	if ah == 0 {
		cw = *(*int32)(unsafe.Add(a, _consts[1]))
		c = cw
		goto d
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d4
	cx = 0
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	cy = Fn10003(m, b+736)
	a = m.M
	if cy == cx {
		c = aH
		goto d
	}
	d = aH
	goto j
ac:
	q = base.I32_trunc_sat_f64_u(fV)
	goto ad
r:
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ea
	Fn9162(m, b+1136, b+720, 444072, 3878736)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto af
ag:
	s = base.I32_trunc_sat_f64_u(fX)
	goto ah
s:
	ef = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eg
	Fn9162(m, b+1136, b+656, 444040, 3878808)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto aj
E:
	u = base.I32_trunc_sat_f64_u(fZ)
	goto F
k:
	en = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eo
	Fn9162(m, b+1136, b+608, 444072, 3878880)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto H
l:
	aU = 0
	f1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eC == 7 {
		goto ak
	}
	w = aU
al:
	if w == 0 {
		x = aU
		goto am
	}
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = cO
am:
	if x == 0 {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[35])))
	if int32(uint32(U)>>16) != x {
		goto t
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aV = c + cP
	aW = U & 65535
	aX = aW << 3
	eD = int64(*(*uint8)(unsafe.Add(a, uint32(aV+aW+aX&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eD
	f2 = *(*float64)(unsafe.Add(a, uint32(aV+aX+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = f2
an:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bF
	eG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eH
	Fn9881(m, b+1136, b+480, b+464)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eJ
	aY = 0
	f3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	eK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eK == 7 {
		goto ao
	}
	y = aY
ap:
	if y == 0 {
		z = aY
		goto aq
	}
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = cS
aq:
	if z == 0 {
		goto u
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[36])))
	if int32(uint32(V)>>16) != z {
		goto u
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aZ = c + cT
	a0 = V & 65535
	a1 = a0 << 3
	eL = int64(*(*uint8)(unsafe.Add(a, uint32(aZ+a0+a1&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eL
	f4 = *(*float64)(unsafe.Add(a, uint32(aZ+a1+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = f4
ar:
	al = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = al
	bH = 4683247182965374976
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bH
	bI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = am
	eO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bH
	Fn9870(m, b+1136, b+432, b+416, b+400)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	a2 = 0
	f5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eQ == 7 {
		goto as
	}
	A = a2
at:
	if A == 0 {
		B = a2
		goto au
	}
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = cW
au:
	if B == 0 {
		goto v
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[37])))
	if int32(uint32(W)>>16) != B {
		goto v
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	a3 = c + cX
	a4 = W & 65535
	a5 = a4 << 3
	eR = int64(*(*uint8)(unsafe.Add(a, uint32(a3+a4+a5&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eR
	f6 = *(*float64)(unsafe.Add(a, uint32(a3+a5+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = f6
av:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bJ
	eU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eV
	Fn9881(m, b+1136, b+368, b+352)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eX
	a6 = 0
	f7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	eY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eY == 7 {
		goto aw
	}
	C = a6
ax:
	if C == 0 {
		D = a6
		goto ay
	}
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = c0
ay:
	if D == 0 {
		goto w
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[38])))
	if int32(uint32(X)>>16) != D {
		goto w
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	a7 = c + c1
	a8 = X & 65535
	a9 = a8 << 3
	eZ = int64(*(*uint8)(unsafe.Add(a, uint32(a7+a8+a9&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eZ
	f8 = *(*float64)(unsafe.Add(a, uint32(a7+a9+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = f8
az:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bL
	e2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e3
	Fn10157(m, b+1152, b+320, 177168, 3879384)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e6
	Fn9870(m, b+1136, b+304, b+288, b+272)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto e
I:
	if ak == 0 {
		goto e
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eB
	cN = Fn10003(m, b+512)
	a = m.M
	if cN == 0 {
		goto e
	}
	goto l
ak:
	w = base.I32_trunc_sat_f64_u(f1)
	goto al
t:
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eF
	Fn9162(m, b+1136, b+496, 444040, 3879096)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto an
ao:
	y = base.I32_trunc_sat_f64_u(f3)
	goto ap
u:
	eM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eN
	Fn9162(m, b+1136, b+448, 444072, 3879168)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto ar
as:
	A = base.I32_trunc_sat_f64_u(f5)
	goto at
v:
	eS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eT
	Fn9162(m, b+1136, b+384, 444040, 3879240)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto av
aw:
	C = base.I32_trunc_sat_f64_u(f7)
	goto ax
w:
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e1
	Fn9162(m, b+1136, b+336, 443768, 3879312)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto az
m:
	ba = 0
	f9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ff = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ff == 7 {
		goto aA
	}
	E = ba
aB:
	if E == 0 {
		F = ba
		goto aC
	}
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = c7
aC:
	if F == 0 {
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[39])))
	if int32(uint32(Y)>>16) != F {
		goto x
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	bb = c + c8
	bc = Y & 65535
	bd = bc << 3
	fg = int64(*(*uint8)(unsafe.Add(a, uint32(bb+bc+bd&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fg
	ga = *(*float64)(unsafe.Add(a, uint32(bb+bd+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = ga
aD:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bN
	fj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fk
	Fn9881(m, b+1136, b+208, b+192)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fm
	be = 0
	gb = *(*float64)(unsafe.Add(a, uint32(l2)))
	fn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fn == 7 {
		goto aE
	}
	G = be
aF:
	if G == 0 {
		H = be
		goto aG
	}
	db = int32(*(*uint16)(unsafe.Add(a, uint32(c+G)+6)))
	H = db
aG:
	if H == 0 {
		goto y
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[40])))
	if int32(uint32(Z)>>16) != H {
		goto y
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c+G)+12))
	bf = c + dc
	bg = Z & 65535
	bh = bg << 3
	fo = int64(*(*uint8)(unsafe.Add(a, uint32(bf+bg+bh&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fo
	gc = *(*float64)(unsafe.Add(a, uint32(bf+bh+Z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = gc
aH:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ao
	bP = 4633781804099174400
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bP
	bQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	fr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bP
	Fn9870(m, b+1136, b+160, b+144, b+128)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bi = 0
	gd = *(*float64)(unsafe.Add(a, uint32(l2)))
	ft = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ft == 7 {
		goto aI
	}
	I = bi
aJ:
	if I == 0 {
		J = bi
		goto aK
	}
	df = int32(*(*uint16)(unsafe.Add(a, uint32(c+I)+6)))
	J = df
aK:
	if J == 0 {
		goto z
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[41])))
	if int32(uint32(aa)>>16) != J {
		goto z
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c+I)+12))
	bj = c + dg
	bk = aa & 65535
	bl = bk << 3
	fu = int64(*(*uint8)(unsafe.Add(a, uint32(bj+bk+bl&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fu
	ge = *(*float64)(unsafe.Add(a, uint32(bj+bl+aa&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = ge
aL:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bR
	fx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fy
	Fn9881(m, b+1136, b+96, b+80)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fA
	bm = 0
	gf = *(*float64)(unsafe.Add(a, uint32(l2)))
	fB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fB == 7 {
		goto aM
	}
	K = bm
aN:
	if K == 0 {
		L = bm
		goto aO
	}
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(c+K)+6)))
	L = dj
aO:
	if L == 0 {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+L<<2&28)+uint32(_consts[42])))
	if int32(uint32(ab)>>16) != L {
		goto A
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c+K)+12))
	bn = c + dk
	bo = ab & 65535
	bp = bo << 3
	fC = int64(*(*uint8)(unsafe.Add(a, uint32(bn+bo+bp&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fC
	gg = *(*float64)(unsafe.Add(a, uint32(bn+bp+ab&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = gg
aP:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bT
	fF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fG
	Fn10157(m, b+1136, b+48, 6328, 3879816)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bW
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fJ
	Fn9870(m, b+1136, b+32, b+16, b)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto f
J:
	if an == 0 {
		goto f
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fe
	c6 = Fn10003(m, b+240)
	a = m.M
	if c6 == 0 {
		goto f
	}
	goto m
aA:
	E = base.I32_trunc_sat_f64_u(f9)
	goto aB
x:
	fh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fi
	Fn9162(m, b+1136, b+224, 444040, 3879528)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto aD
aE:
	G = base.I32_trunc_sat_f64_u(gb)
	goto aF
y:
	fp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fq
	Fn9162(m, b+1136, b+176, 444056, 3879600)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto aH
aI:
	I = base.I32_trunc_sat_f64_u(gd)
	goto aJ
z:
	fv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fw
	Fn9162(m, b+1136, b+112, 444040, 3879672)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto aL
aM:
	K = base.I32_trunc_sat_f64_u(gf)
	goto aN
A:
	fD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fE
	Fn9162(m, b+1136, b+64, 443768, 3879744)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto aP
K:
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bX
	*(*int64)(unsafe.Add(a, uint32(l0))) = bX
	goto L
}
func Fn3195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bh, b, bi, bj, g, i, e, Q, R, S, bk, bl, bm, T, U, A int32
	var d, V, bn, bo, W, bp, B, bq, br, bs, X, bt, bu, bv, bw, bx int32
	var by, bz, l, bA, bB, f, bC, bD, bE, bF, bG, bH, bI, bJ, bK, C int32
	var bL, bM, bN, bO, Y, bP, bQ, bR, o, bS, bT, bU, bV, bW, bX, bY int32
	var Z, bZ, aa, ab, ac, n, p, b0, h, ad, b1, b2, b3, b4, ae, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, D int32
	var q, cl, cm, cn, co, cp, cq, cr, af, E, cs, ct, F, cu, ag, ah int32
	var ai, cv, cw int32
	var c, aj, ak, r, cx, cy, cz, al, s, cA, am, an, cB, cC, cD, cE int64
	var j, cF, cG, cH, cI, k, ao, ap, cJ, cK, cL, cM, cN, aq, cO, cP int64
	var G, t, cQ, cR, cS, cT, cU, cV, cW, cX, ar, as, cY, cZ, c0, c1 int64
	var c2, c3, c4, c5, at, au, c6, av, c7, u, v, aw, ax, c8, c9, ay int64
	var da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, az, do int64
	var dp, dq, dr, ds, dt, aA, du, dv, dw, dx, dy, dz, H, dA, dB, I int64
	var J, K, L, dC, dD, dE, dF, aB, dG, dH, dI, dJ, dK, aC, aD, dL int64
	var dM, N, aE, aF, aG, dN, dO, dP, dQ, dR, aH, dS, dT, dU, dV, dW int64
	var dX, aI, aJ, dY, dZ, aK, aL, d0, d1, d2, d3, aM, d4, d5, aN, d6 int64
	var d7, d8, d9, ea, aO, eb, ec, aP, w, ed, ee, ef, x, eg, y, eh int64
	var ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex int64
	var ey, ez, eA, aQ, eB, eC, eD, eE, eF, aR, aS, eG, eH, eI, eJ, eK int64
	var eL, eM, eN, eO, eP, aT, aU, z, eQ, eR, eS, eT, eU, eV, eW, aV int64
	var eX, eY, eZ, e0, e1, aW, aX, e2, aY, aZ, e3, a0, a1, a2, a3, O float64
	var a4, e4, a5, a6, a7, e5, e6, e7, e8, e9, a8, a9, ba, bb, bc, fa float64
	var fb, bd, fc, fd, be, bf, P, bg, fe, ff float64
	bh = m.G0
	b = bh - 3696
	m.G0 = b
	if 33030144 <= uint32(b+1632) {
		goto o
	}
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bi-(b+1632)) < 131073 {
		goto o
	}
	Fn8678(m, b+1632)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
o:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	i = Fn10114(m, l1, 4)
	a = m.M
	e = g + i
	eX = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = eX
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(aj)
	if uint32(base.I32_wrap_i64(aj)) < 3 {
		goto B
	}
	Fn10056(m, i)
	a = m.M
B:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	R = *(*int32)(unsafe.Add(a, uint32(g+Q)))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(R)
	S = g + R
	eY = *(*float64)(unsafe.Add(a, uint32(S)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = eY
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(Q)
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[44]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ak
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = r
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cz
	Fn9870(m, b+3680, b+1160, b+1144, b+1128)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	eZ = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	al = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(al)
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = eZ
	if uint32(base.I32_wrap_i64(al)) < 3 {
		goto C
	}
	Fn10056(m, i)
	a = m.M
C:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = s
	cA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cA
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = am
	an = am & 4294967295
	if an == 72 {
		goto D
	}
	cB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cC
	Fn9115(m, b+1600, b+1112)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cE
	Fn10116(m, b+1096)
	a = m.M
D:
	bm = 0
	T = *(*int32)(unsafe.Add(a, _consts[45]))
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	U = base.I32_trunc_sat_f64_u(e0)
	A = g + U
	d = bm
b:
	if an != 72 {
		goto E
	}
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	if V <= d {
		goto f
	}
	if uint32(V) <= uint32(d) {
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(bn) <= uint32(d) {
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, uint32(A)+4))
	j = *(*int64)(unsafe.Add(a, uint32(g+bo+d<<3)))
	if j == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(j) {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = j
h:
	au = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = au
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = c6
	if base.I32_wrap_i64(au) != 0 {
		goto G
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(U)
	av = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = av
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c7
	Fn9424(m, b+1536, b+904, d)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
G:
	f = d + 1
i:
	u = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = u
	Fn10157(m, b+3680, b+888, 721928, 5561592)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aw
	Fn10157(m, b+1504, b+872, 722080, 5561664)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c9
	Fn10157(m, b+1488, b+856, 749424, 5561736)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	if 1 < uint64(ay+-1) {
		goto H
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	a1 = float64(0)
	if base.F64_gt(a0, a1)|base.F64_lt(a0, a1) == 1 {
		goto p
	}
q:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	O = *(*float64)(unsafe.Add(a, uint32(e)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = base.I64_extend_i32_u(C) & 255
	if 1 < uint32((C+-1)&255) {
		goto I
	}
	a4 = float64(0)
	if base.F64_gt(O, a4)|base.F64_lt(O, a4) == 1 {
		d = f
		goto b
	}
d:
	ds = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dt
	Fn10157(m, b+3680, b+696, 710344, 5562024)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aA
	du = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = du
	if base.I32_wrap_i64(aA) != 72 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 1
	e4 = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	bN = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(e4))))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(bN)
K:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	H = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dz
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = H
	Y = base.I32_wrap_i64(H)
	if uint32(Y) < 3 {
		goto L
	}
	Fn10056(m, i)
	a = m.M
L:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dB
	Fn10157(m, b+3680, b+664, 721928, 5562096)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = I
	Fn10157(m, b+3680, b+648, 721656, 5562168)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = L
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = K
	dE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dF
	Fn9870(m, b+1392, b+632, b+616, b+600)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = a6
	o = *(*int32)(unsafe.Add(a, uint32(b)+1400))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(o)
	if uint32(o) <= 2 {
		goto r
	}
	Fn10056(m, i)
	a = m.M
	if o != 33 {
		goto r
	}
	bS = *(*int32)(unsafe.Add(a, _consts[46]))
	if bS != 0 {
		a7 = float64(87832)
		goto M
	}
	bT = Fn9365(m)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	a7 = base.F64_convert_i32_u(bT)
M:
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = a7
	aB = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aB
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aB
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dI
	Fn9164(m, b+3680, b+568, b+552)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	Z = 1
N:
	e5 = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	if base.F64_eq(e5, float64(0)) != 0 {
		goto j
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aC == 0 {
		goto O
	}
	if aC != 7 {
		goto s
	}
	e6 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(e6) != 0 {
		goto s
	}
O:
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aD
j:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	if 1 < uint64(aM+-1) {
		goto P
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	bb = float64(0)
	if base.F64_gt(ba, bb)|base.F64_lt(ba, bb) != 1 {
		goto k
	}
t:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	if aO == 0 {
		goto u
	}
	if aO != 7 {
		goto Q
	}
	fb = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	if base.I32_trunc_sat_f64_u(fb) == 0 {
		goto u
	}
Q:
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ec
R:
	x = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = x
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eg
	if x == 0 {
		goto v
	}
	if x != 7 {
		goto S
	}
	fc = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	if base.I32_trunc_sat_f64_u(fc) == 0 {
		goto v
	}
S:
	D = Fn10114(m, i, 2)
	a = m.M
	q = g + D
	*(*uint8)(unsafe.Add(a, uint32(q)+32)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(q)+24)) = a5
	*(*float64)(unsafe.Add(a, uint32(q)+8)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(D)
	cl = Fn10113(m, T+6159, D)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(cl)
	if base.I32_wrap_i64(x) != 32 {
		goto T
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = y
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	Fn8768(m, b+3680, b+216, b+200, b+184)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = em
U:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ey
	d = f
	goto b
a:
	return
V:
	Fn10017(m, 42, 97192)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = at
	goto h
f:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if cL != 0 {
		goto W
	}
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	if base.I32_trunc_sat_f64_u(e2) == 0 {
		goto X
	}
W:
	Fn10117(m)
	a = m.M
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cN
	Fn9116(m, b+3680, b+1048)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
X:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	if 1 < uint64(aq+-1) {
		goto Y
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	aZ = float64(0)
	if base.F64_gt(aY, aZ)|base.F64_lt(aY, aZ) == 1 {
		goto w
	}
	l = l2
e:
	c4 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c5
	m.G0 = b + 3696
	return
E:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cG
	Fn9207(m, b+3680, b+1080)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cI
	e1 = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	B = g + base.I32_trunc_sat_f64_u(e1)
	bq = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(bq) < 3 {
		goto l
	}
	br = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(br) <= 2 {
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(B)+4))
	k = *(*int64)(unsafe.Add(a, uint32(g+bs)+16))
	if k == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(k) {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = k
m:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	if 1 < uint64(ap+-1) {
		goto aa
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	aX = float64(0)
	if base.F64_gt(aW, aX)|base.F64_lt(aW, aX) != 1 {
		f = d
		goto i
	}
	goto f
F:
	if j&4398046511104 != 0 {
		W = b + 3680
		*(*int64)(unsafe.Add(a, uint32(W)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto h
l:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ao
	goto m
Z:
	if k&4398046511104 != 0 {
		X = b + 1328
		*(*int64)(unsafe.Add(a, uint32(X)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto m
aa:
	if ap == 0 {
		f = d
		goto i
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cK
	bt = Fn10003(m, b+1064)
	a = m.M
	if bt == 0 {
		f = d
		goto i
	}
	goto f
x:
	Fn10017(m, 42, 97192)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	G = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	if G == 0 {
		goto x
	}
	if G != 7 {
		goto ab
	}
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	if base.I32_trunc_sat_f64_u(e3) == 0 {
		goto x
	}
ab:
	bw = Fn10113(m, T+6161, i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(bw)
	if base.I32_wrap_i64(G) != 32 {
		goto ac
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = t
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = t
	Fn8768(m, b+3680, b+952, b+936, b+920)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cV
	l = b + 1600
	goto e
Y:
	if aq == 0 {
		l = l2
		goto e
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cP
	bv = Fn10003(m, b+1032)
	a = m.M
	if bv == 0 {
		l = l2
		goto e
	}
	goto w
ac:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cX
	Fn10157(m, b+3680, b+1016, 54560, 6300168)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ar
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c1
	Fn9870(m, b+3680, b+1000, b+984, b+968)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = c3
	l = b + 1600
	goto e
p:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dd
	Fn10157(m, b+1456, b+824, 721928, 5561808)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = df
	Fn10157(m, b+1440, b+808, 722080, 5561880)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dh
	Fn10157(m, b+1424, b+792, 749424, 5561952)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dn
	Fn9870(m, b+1472, b+776, b+760, b+744)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	if 1 < uint64(az+-1) {
		goto ad
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	a3 = float64(0)
	if base.F64_gt(a2, a3)|base.F64_lt(a2, a3) != 1 {
		d = f
		goto b
	}
	goto d
H:
	if ay == 0 {
		goto q
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = db
	bF = Fn10003(m, b+840)
	a = m.M
	if bF == 0 {
		goto q
	}
	goto p
ad:
	if az == 0 {
		d = f
		goto b
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dp
	bK = Fn10003(m, b+728)
	a = m.M
	if bK == 0 {
		d = f
		goto b
	}
	goto d
I:
	if C&255 == 0 {
		goto d
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dr
	bL = Fn10003(m, b+712)
	a = m.M
	if bL != 0 {
		d = f
		goto b
	}
	goto d
J:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dw
	Fn9872(m, b+3680, b+680)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dy
	goto K
r:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dK
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[47]))
	Fn9034(m, b+3680, b+584, 32, bX)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	Z = bW
	goto N
s:
	dL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dM
	Fn10157(m, b+3680, b+536, 135208, 5562240)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = N
	aE = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = N
	if base.I32_wrap_i64(N) != 2 {
		goto j
	}
	e7 = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	if base.I32_trunc_sat_f64_u(e7) != 0 {
		goto j
	}
	aF = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aF
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(g+aa)))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(ab)
	ac = g + ab
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[48]))))
	e8 = *(*float64)(unsafe.Add(a, uint32(ac)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aG
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dN
	n = b + 1296
	p = b + 520
	b0 = m.G0
	h = b0 - 48
	m.G0 = h
	ad = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ad == 6 {
		goto ae
	}
	if ad != 33 {
		goto af
	}
	dO = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = dP
	Fn8721(m, h+32, h+16)
	a = m.M
	dQ = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h))) = dR
	Fn8779(m, n, h)
	a = m.M
y:
	m.G0 = h + 48
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if 1 < uint64(aH+-1) {
		goto ag
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	a9 = float64(0)
	if base.F64_gt(a8, a9)|base.F64_lt(a8, a9) == 1 {
		goto z
	}
A:
	Fn10017(m, 42, 243456)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	b1 = *(*int32)(unsafe.Add(a, _consts[1]))
	e9 = *(*float64)(unsafe.Add(a, uint32(p)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+base.I32_trunc_sat_f64_u(e9))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+uint32(_consts[50]))))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(int32(uint32(b3)>>4) & 1)
	goto y
af:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	goto y
z:
	ae = b + 3680
	Fn9120(m, ae, 2)
	a = m.M
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dX
	Fn10157(m, ae, b+488, 376, 5562312)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aJ
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aI
	Fn9306(m, b+3680, b+472, b+456)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = -2251799813685248
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aL
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aL
	Fn9895(m, b+1280, b+440, b+424, b+408, 0, b+1272)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d3
	Fn10015(m, b+392)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	if aH == 0 {
		goto A
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dT
	b4 = Fn10003(m, b+504)
	a = m.M
	if b4 == 0 {
		goto A
	}
	goto z
v:
	goto V
ah:
	ez = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eA
	Fn10157(m, b+3680, b+168, 710344, 5562456)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aQ
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eB
	if base.I32_wrap_i64(aQ) != 72 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 1
	fd = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	cq = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(fd))))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(cq)
aj:
	be = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	bf = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	if aS != 1 {
		goto ak
	}
	if aR != 1 {
		goto c
	}
	if base.F64_eq(be, bf) != 0 {
		d = f
		goto b
	}
c:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	P = *(*float64)(unsafe.Add(a, uint32(e)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = base.I64_extend_i32_u(F) & 255
	if 1 < uint32((F+-1)&255) {
		goto al
	}
	bg = float64(0)
	if base.F64_gt(P, bg)|base.F64_lt(P, bg) == 1 {
		d = f
		goto b
	}
n:
	aT = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aT
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(g+ag)))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(ah)
	ai = g + ah
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[44]))))
	fe = *(*float64)(unsafe.Add(a, uint32(ai)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aU
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	eR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eU
	Fn9876(m, b+3680, b+56, b+40, b+24, b+8)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = eW
	ff = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = ff
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(aV)
	if uint32(base.I32_wrap_i64(aV)) < 3 {
		d = f
		goto b
	}
	Fn10056(m, i)
	a = m.M
	d = f
	goto b
k:
	if Z == 0 {
		goto am
	}
	cb = *(*int32)(unsafe.Add(a, _consts[46]))
	if cb != 0 {
		bc = float64(87832)
		goto an
	}
	cc = Fn9365(m)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	bc = base.F64_convert_i32_u(cc)
an:
	*(*float64)(unsafe.Add(a, uint32(b)+1256)) = bc
	aN = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aN
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aN
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d8
	Fn9164(m, b+3680, b+344, b+328)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
ao:
	fa = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	if base.F64_eq(fa, float64(0)) != 0 {
		goto ah
	}
	goto t
P:
	if aM == 0 {
		goto k
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d5
	ca = Fn10003(m, b+376)
	a = m.M
	if ca != 0 {
		goto t
	}
	goto k
am:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ea
	cf = *(*int32)(unsafe.Add(a, _consts[47]))
	Fn9034(m, b+3680, b+360, 32, cf)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto ao
u:
	ch = *(*int32)(unsafe.Add(a, _consts[46]))
	if ch != 0 {
		bd = float64(87832)
		goto ap
	}
	ci = Fn9365(m)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	bd = base.F64_convert_i32_u(ci)
ap:
	*(*float64)(unsafe.Add(a, uint32(b)+1240)) = bd
	aP = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aP
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = w
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ed
	Fn9043(m, b+3680, b+312, b+296)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ef
	goto R
T:
	en = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eo
	Fn10157(m, b+1376, b+280, 54560, 6300096)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eu
	Fn9870(m, b+3680, b+264, b+248, b+232)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ew
	goto U
ai:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eD
	Fn9872(m, b+3680, b+152)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eF
	goto aj
ak:
	af = base.I32_wrap_i64(aR)
	E = base.I32_wrap_i64(aS)
	if E&-129 != 67 {
		goto aq
	}
	if af&-129 == 67 {
		goto ar
	}
aq:
	if E != af {
		goto c
	}
	if E != 4 {
		goto as
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eJ
	cs = Fn10146(m, b+136, b+120)
	a = m.M
	if cs == 0 {
		d = f
		goto b
	}
	goto c
ar:
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eN
	ct = Fn10130(m, b+104, b+88)
	a = m.M
	if ct != 0 {
		d = f
		goto b
	}
	goto c
as:
	if base.I32_trunc_sat_f64_u(be) == base.I32_trunc_sat_f64_u(bf) {
		d = f
		goto b
	}
	goto c
al:
	if F&255 == 0 {
		goto n
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eP
	cu = Fn10003(m, b+72)
	a = m.M
	if cu != 0 {
		d = f
		goto b
	}
	goto n
	goto n
}
func Fn3816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var bg, a, bh, bi, bj, bk, bl, e, g, bm, bn, bo, bp, bq, br, V int32
	var h, W, K, bs, bt, bu, X, bv, bw, bx, by, bz, bA, Y, bB, bC int32
	var bD, bE, bF, Z, i, L, N, bG, bH, bI, aa, bJ, bK, bL, bM, O int32
	var bN, bO, bP, ab, bQ, P, Q, ac, bR, bS, r, bT, ad, bU, bV, s int32
	var bW, ae, bX, bY, t, bZ, af, b0, b1, u, b2, ag, b3, v, b4, ah int32
	var b5, ai, w, b6, b7, x, b8, aj, b9, ca, cb, cc, cd, ce, y, z int32
	var ak, cf, cg, ch, ci, cj int32
	var c, ck, cl, A, al, am, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int64
	var cw, cx, cy, cz, B, an, ao, j, cA, R, ap, cB, cC, S, cD, cE int64
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int64
	var cV, cW, aq, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, k int64
	var c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int64
	var dp, dq, dr, ds, T, dt, ar, as, du, dv, dw, dx, dy, dz, at, au int64
	var dA, av, dB, dC, dD, dE, dF, dG, dH, aw, ax, C, ay, az, aA, aB int64
	var aC, dI, dJ, aD, aE, D, aF, aG, aH, aI, aJ, dK, dL, dM, dN, aK int64
	var aL, E, aM, aN, aO, aP, aQ, dO, dP, dQ, dR, l, dS, dT, aR, aS int64
	var dU, dV, dW, dX, aT, aU, dY, dZ, d0, d1, d2, aV, q, aW, d3, d4 int64
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, n, aX, eh, ei int64
	var F, ej, aY, ek, aZ, a0, a1, el, G, em, en, eo, H, ep, eq, er int64
	var es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, a2, eF, eG int64
	var eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, a3 int64
	var a4, I, f, eS, eT, eU, eV, eW, a5, eX, U, a6, a7, a8, a9, d float64
	var eY, eZ, e0, e1, e2, e3, e4, ba, bb, bc, bd, p, be, e5, J, e6 float64
	var o, bf, e7, e8, e9 float64
	_, _ = bm, bB
	bg = m.G0
	a = bg - 3936
	m.G0 = a
	if 33030144 <= uint32(a+1872) {
		goto h
	}
	bh = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(bh-(a+1872)) < 131073 {
		goto h
	}
	Fn8678(m, a+1872)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
h:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = c
	ck = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = cl
	Fn10157(m, a+1840, a+1248, 3152, 2872536)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = A
	al = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = A
	am = 4686003108860395520
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = A
	Fn9329(m, a+1824, a+1232, a+1216)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = cp
	Fn9888(m, a+1856, a+1200, a+1184)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	g = *(*int32)(unsafe.Add(b, uint32(a)+1864))
	bm = base.B2i32(g != 72)
	a4 = float64(0)
	I = a4
	f = a4
w:
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1840)) = f
	if g != 72 {
		goto x
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = 1
	eS = *(*float64)(unsafe.Add(b, uint32(a)+1856))
	bn = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(eS))))
	*(*float64)(unsafe.Add(b, uint32(a)+1824)) = base.F64_convert_i32_u(bn)
y:
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	if cu != 1 {
		goto i
	}
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	if cv != 1 {
		goto i
	}
	eT = *(*float64)(unsafe.Add(b, uint32(a)+1840))
	eU = *(*float64)(unsafe.Add(b, uint32(a)+1824))
	if base.F64_lt(eT, eU) != 0 {
		goto j
	}
z:
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = 0
	bB = base.B2i32(g != 72)
	d = float64(0)
A:
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1840)) = d
	if g != 72 {
		goto B
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = 1
	eY = *(*float64)(unsafe.Add(b, uint32(a)+1856))
	bC = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(eY))))
	*(*float64)(unsafe.Add(b, uint32(a)+1824)) = base.F64_convert_i32_u(bC)
C:
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	if c3 != 1 {
		goto k
	}
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	if c4 != 1 {
		goto k
	}
	eZ = *(*float64)(unsafe.Add(b, uint32(a)+1840))
	e0 = *(*float64)(unsafe.Add(b, uint32(a)+1824))
	if base.F64_lt(eZ, e0) != 0 {
		goto l
	}
D:
	o = *(*float64)(unsafe.Add(b, uint32(a)+1760))
	n = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	aX = n & -129
	if aX != 67 {
		goto E
	}
	v = -32
F:
	b4 = *(*int32)(unsafe.Add(b, uint32(v)+uint32(_consts[51])))
	if b4 != base.I32_trunc_sat_f64_u(o) {
		goto G
	}
	*(*int32)(unsafe.Add(b, uint32(v)+uint32(_consts[52]))) = 0
G:
	ah = v + 4
	if ah != 0 {
		v = ah
		goto F
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = n
	*(*float64)(unsafe.Add(b, uint32(a)+3920)) = o
H:
	eh = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = ei
	b5 = Fn10003(m, a+1072)
	b = m.M
	if b5 == 0 {
		goto b
	}
I:
	F = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = F
	ej = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = ej
	if F == 0 {
		goto m
	}
	e7 = *(*float64)(unsafe.Add(b, uint32(a)+1840))
	ai = base.I32_trunc_sat_f64_u(e7)
	if F != 7 {
		goto J
	}
	if ai == 0 {
		goto m
	}
J:
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1824)) = base.F64_convert_i32_u(l1)
	w = e + l1
	aY = int64(*(*uint8)(unsafe.Add(b, uint32(w)+16)))
	e8 = *(*float64)(unsafe.Add(b, uint32(w)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+1808)) = e8
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = aY
	ek = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = ek
	Fn10157(m, a+3920, a+1056, 129480, 2872608)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = aZ
	e9 = *(*float64)(unsafe.Add(b, uint32(w)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+1712)) = e9
	a1 = int64(*(*uint8)(unsafe.Add(b, uint32(w)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = a1
	el = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = el
	Fn10157(m, a+1696, a+1040, 188632, 2872680)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if aX != 67 {
		goto K
	}
	x = -32
L:
	b8 = *(*int32)(unsafe.Add(b, uint32(x)+uint32(_consts[51])))
	if b8 != base.I32_trunc_sat_f64_u(o) {
		goto M
	}
	*(*int32)(unsafe.Add(b, uint32(x)+uint32(_consts[52]))) = 0
M:
	aj = x + 4
	if aj != 0 {
		x = aj
		goto L
	}
K:
	*(*float64)(unsafe.Add(b, uint32(a)+1680)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = n
	G = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = G
	em = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = en
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = n
	eo = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = eo
	Fn9870(m, a+1664, a+1024, a+1008, a+992)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	H = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = H
	ep = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = es
	et = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = eu
	Fn9876(m, a+1648, a+976, a+960, a+944, a+928)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if base.I32_wrap_i64(F) != 72 {
		goto N
	}
	cb = *(*int32)(unsafe.Add(b, uint32(e+ai)+12))
	if cb == 0 {
		goto O
	}
	ev = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = ew
	Fn10157(m, a+1632, a+848, 111680, 2872752)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	eA = *(*int64)(unsafe.Add(b, uint32(l5)))
	eB = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = eC
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = eA
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = ez
	Fn9870(m, a+3920, a+832, a+816, a+800)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
b:
	ci = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if ci == 0 {
		goto P
	}
	eQ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = eR
Q:
	m.G0 = a + 3936
	return
a:
	return
x:
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = cr
	Fn9872(m, a+3920, a+1168)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = ct
	goto y
j:
	B = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = B
	an = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = B
	ao = 4686003658616209408
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = B
	Fn9329(m, a+1808, a+176, a+160)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1792)) = f
	if g != 72 {
		goto R
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto n
	}
	h = base.I32_trunc_sat_f64_u(f)
S:
	if 2147483646 < uint32(h) {
		goto o
	}
	if base.F64_ne(f, base.F64_convert_i32_u(h)) != 0 {
		goto o
	}
	eV = *(*float64)(unsafe.Add(b, uint32(a)+1856))
	W = base.I32_trunc_sat_f64_u(eV)
	K = e + W
	bs = *(*int32)(unsafe.Add(b, uint32(K)))
	if uint32(bs) <= uint32(h) {
		goto c
	}
	bt = *(*int32)(unsafe.Add(b, uint32(K)+8))
	if uint32(bt) <= uint32(h) {
		goto c
	}
	bu = *(*int32)(unsafe.Add(b, uint32(K)+4))
	j = *(*int64)(unsafe.Add(b, uint32(e+bu+h<<3)))
	if j == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(j) {
		goto T
	}
	U = base.F64_reinterpret_i64(j)
	S = 1
p:
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = S
	*(*float64)(unsafe.Add(b, uint32(a)+1776)) = U
d:
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = cW
	Fn9603(m, a+1520, a+32, a+16)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	if 1 < uint64(aq+-1) {
		goto U
	}
	a6 = *(*float64)(unsafe.Add(b, uint32(a)+1520))
	a7 = float64(0)
	Y = base.F64_gt(a6, a7) | base.F64_lt(a6, a7) ^ 1
V:
	if Y != 0 {
		goto W
	}
	a8 = f
X:
	a9 = a8
Y:
	I = a9
	f = base.F64_add(f, float64(1))
	goto w
i:
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = cz
	bp = Fn10149(m, a+1152, a+1136)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp != -1 {
		goto z
	}
	goto j
R:
	if g&-129 != 67 {
		goto Z
	}
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cK
	Fn9060(m, a+3920, a+112, a+96)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = cM
	goto d
n:
	if base.F64_gt(f, float64(0)) != 0 {
		goto aa
	}
	V = 0
ab:
	h = V
	goto S
aa:
	V = -1
	goto ab
o:
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cG
	Fn9878(m, a+1776, a+80, a+64)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto d
c:
	*(*float64)(unsafe.Add(b, uint32(a)+1536)) = base.F64_convert_i32_u(W)
	ap = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ap
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cB
	Fn9424(m, a+3920, a+48, h)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	eX = *(*float64)(unsafe.Add(b, uint32(a)+3920))
	U = eX
	S = cC
	goto p
T:
	if j&4398046511104 == 0 {
		goto ac
	}
	X = a + 3920
	*(*int64)(unsafe.Add(b, uint32(X)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	cA = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	eW = *(*float64)(unsafe.Add(b, uint32(a)+3920))
	a5 = eW
	R = cA
ad:
	if base.I32_wrap_i64(R) != 0 {
		U = a5
		S = R
		goto p
	}
	goto c
ac:
	a5 = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	R = int64(uint64(j)>>43) & 255
	goto ad
Z:
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cQ
	Fn9878(m, a+3920, a+144, a+128)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = cS
	goto d
U:
	if aq == 0 {
		a9 = I
		goto Y
	}
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a))) = cY
	bA = Fn10003(m, a)
	b = m.M
	Y = base.B2i32(bA == 0)
	goto V
W:
	a8 = I
	goto X
B:
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = c0
	Fn9872(m, a+3920, a+1120)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = c2
	goto C
l:
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1808)) = d
	if g != 72 {
		goto ae
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto q
	}
	i = base.I32_trunc_sat_f64_u(d)
af:
	if 2147483646 < uint32(i) {
		goto r
	}
	if base.F64_ne(d, base.F64_convert_i32_u(i)) != 0 {
		goto r
	}
	e1 = *(*float64)(unsafe.Add(b, uint32(a)+1856))
	L = base.I32_trunc_sat_f64_u(e1)
	N = e + L
	bG = *(*int32)(unsafe.Add(b, uint32(N)))
	if uint32(bG) <= uint32(i) {
		goto e
	}
	bH = *(*int32)(unsafe.Add(b, uint32(N)+8))
	if uint32(bH) <= uint32(i) {
		goto e
	}
	bI = *(*int32)(unsafe.Add(b, uint32(N)+4))
	k = *(*int64)(unsafe.Add(b, uint32(e+bI+i<<3)))
	if k == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(k) {
		goto ag
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = k
f:
	au = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = au
	dA = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = dA
	if base.I32_wrap_i64(au) != 0 {
		goto ah
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1504)) = base.F64_convert_i32_u(L)
	av = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = av
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = dB
	Fn9424(m, a+3920, a+576, i)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = dD
ah:
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = dF
	ab = L
ai:
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = dH
	aw = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = aw
	bQ = *(*int32)(unsafe.Add(b, uint32(e+ab)))
	*(*float64)(unsafe.Add(b, uint32(a)+1792)) = base.F64_convert_i32_u(bQ)
	*(*float64)(unsafe.Add(b, uint32(a)+1808)) = d
	P = a + 1792
	Q = base.F64_eq(d, float64(0))
s:
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = 1
	e4 = *(*float64)(unsafe.Add(b, uint32(P)))
	ba = base.F64_add(e4, float64(-1))
	*(*float64)(unsafe.Add(b, uint32(a)+1776)) = ba
	ac = Q
	bb = ba
aj:
	ax = 4686004208372023296
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = ax
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = C
	ay = 4686004483249930240
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = C
	Fn9329(m, a+3920, a+560, a+544)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = aA
	aB = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = aB
	aC = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aC
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = dJ
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = az
	Fn9898(m, a+1728, a+528, a+512, a+496)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if ac != 0 {
		goto ak
	}
	bc = *(*float64)(unsafe.Add(b, uint32(a)+1728))
	aD = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	if aD&-129 != 67 {
		goto al
	}
	r = -32
am:
	bT = *(*int32)(unsafe.Add(b, uint32(r)+uint32(_consts[51])))
	if bT != base.I32_trunc_sat_f64_u(bc) {
		goto an
	}
	*(*int32)(unsafe.Add(b, uint32(r)+uint32(_consts[52]))) = 0
an:
	ad = r + 4
	if ad != 0 {
		r = ad
		goto am
	}
al:
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = aD
	*(*float64)(unsafe.Add(b, uint32(a)+1808)) = bc
	aE = 4686004758127837184
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = aE
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = D
	aF = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = D
	Fn9329(m, a+3920, a+480, a+464)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = aH
	aI = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = aI
	aJ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = dL
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aG
	Fn9898(m, a+3920, a+448, a+432, a+416)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = dN
ak:
	if base.F64_eq(d, bb) != 0 {
		goto ao
	}
	bd = *(*float64)(unsafe.Add(b, uint32(a)+1728))
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	if aK&-129 != 67 {
		goto ap
	}
	s = -32
aq:
	bW = *(*int32)(unsafe.Add(b, uint32(s)+uint32(_consts[51])))
	if bW != base.I32_trunc_sat_f64_u(bd) {
		goto ar
	}
	*(*int32)(unsafe.Add(b, uint32(s)+uint32(_consts[52]))) = 0
ar:
	ae = s + 4
	if ae != 0 {
		s = ae
		goto aq
	}
ap:
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = aK
	*(*float64)(unsafe.Add(b, uint32(a)+1808)) = bd
	aL = 4686005033005744128
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = aL
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = E
	aM = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = E
	Fn9329(m, a+3920, a+400, a+384)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = aO
	aP = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = aP
	aQ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aQ
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = dP
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aN
	Fn9898(m, a+3920, a+368, a+352, a+336)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = dR
ao:
	p = *(*float64)(unsafe.Add(b, uint32(a)+1728))
	l = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	if l&-129 != 67 {
		goto as
	}
	t = -32
at:
	bZ = *(*int32)(unsafe.Add(b, uint32(t)+uint32(_consts[51])))
	if bZ != base.I32_trunc_sat_f64_u(p) {
		goto au
	}
	*(*int32)(unsafe.Add(b, uint32(t)+uint32(_consts[52]))) = 0
au:
	af = t + 4
	if af != 0 {
		t = af
		goto at
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = l
	*(*float64)(unsafe.Add(b, uint32(a)+3920)) = p
av:
	dS = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = dT
	b0 = Fn10003(m, a+320)
	b = m.M
	if b0 == 0 {
		goto g
	}
aw:
	if base.F64_eq(d, I) != 0 {
		J = p
		q = l
		goto ax
	}
	if l&4294967167 != 67 {
		goto ay
	}
	aR = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = aR
	aS = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = aS
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = dV
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aS
	Fn10122(m, a+3920, a+272, a+256)
	b = m.M
	dW = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = dX
az:
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = d2
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = aV
	e5 = *(*float64)(unsafe.Add(b, uint32(a)+1728))
	J = e5
	q = aV
ax:
	if q&-129 != 67 {
		goto aA
	}
	u = -32
aB:
	b2 = *(*int32)(unsafe.Add(b, uint32(u)+uint32(_consts[51])))
	if b2 != base.I32_trunc_sat_f64_u(J) {
		goto aC
	}
	*(*int32)(unsafe.Add(b, uint32(u)+uint32(_consts[52]))) = 0
aC:
	ag = u + 4
	if ag != 0 {
		u = ag
		goto aB
	}
aA:
	*(*float64)(unsafe.Add(b, uint32(a)+1808)) = J
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = q
	if q&4294967167 != 67 {
		goto t
	}
	if aW&4294967167 != 67 {
		goto t
	}
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d6
	Fn10122(m, a+3920, a+240, a+224)
	b = m.M
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = d8
u:
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = eg
g:
	d = base.F64_add(d, float64(1))
	goto A
k:
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = c8
	bE = Fn10149(m, a+1104, a+1088)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != -1 {
		goto D
	}
	goto l
e:
	at = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = at
	goto f
v:
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = dq
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = 1
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = ds
	*(*float64)(unsafe.Add(b, uint32(a)+1808)) = d
	Fn9872(m, a+3920, a+672)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = T
	dt = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = dt
	O = base.F64_eq(d, float64(0))
	if base.I32_wrap_i64(T) != 4 {
		goto aD
	}
	ar = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = ar
	as = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = as
	du = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = dv
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = as
	Fn9070(m, a+3920, 1, a+640, a+624)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = dx
	e3 = *(*float64)(unsafe.Add(b, uint32(a)+1776))
	ac = O
	bb = e3
	goto aj
aE:
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = dm
	Fn9878(m, a+3920, a+736, a+720)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = do
	goto v
r:
	df = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = di
	Fn9878(m, a+1792, a+608, a+592)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	e2 = *(*float64)(unsafe.Add(b, uint32(a)+1856))
	ab = base.I32_trunc_sat_f64_u(e2)
	goto ai
ae:
	if g&-129 != 67 {
		goto aE
	}
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = dc
	Fn9060(m, a+3920, a+704, a+688)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = de
	goto v
q:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aF
	}
	Z = 0
aG:
	i = Z
	goto af
aF:
	Z = -1
	goto aG
ag:
	if k&4398046511104 != 0 {
		aa = a + 3920
		*(*int64)(unsafe.Add(b, uint32(aa)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3920)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto f
aD:
	if T == 1 {
		P = a + 1792
		Q = O
		goto s
	}
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = dz
	Fn9067(m, a+3920, a+656)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	P = a + 3920
	Q = O
	goto s
as:
	*(*float64)(unsafe.Add(b, uint32(a)+3920)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = l
	if 1 < uint64(l+-1) {
		goto aH
	}
	be = float64(0)
	if base.F64_gt(p, be)|base.F64_lt(p, be) == 1 {
		goto aw
	}
	goto g
aH:
	if l == 0 {
		goto g
	}
	goto av
ay:
	aT = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = aT
	aU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = aU
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = dZ
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aU
	Fn9559(m, a+3920, a+304, a+288)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = d1
	goto az
t:
	if q != 1 {
		goto aI
	}
	if aW == 1 {
		*(*int64)(unsafe.Add(b, uint32(a)+1800)) = 1
		e6 = *(*float64)(unsafe.Add(b, uint32(a)+1760))
		*(*float64)(unsafe.Add(b, uint32(a)+1792)) = base.F64_add(J, e6)
		goto u
	}
aI:
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ec
	Fn9559(m, a+3920, a+208, a+192)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = ee
	goto u
m:
	Fn10017(m, 42, 97192)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*float64)(unsafe.Add(b, uint32(a)+3920)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = n
	if 1 < uint64(n+-1) {
		goto aJ
	}
	bf = float64(0)
	if base.F64_gt(o, bf)|base.F64_lt(o, bf) == 1 {
		goto I
	}
	goto b
aJ:
	if n == 0 {
		goto b
	}
	goto H
N:
	eI = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = eJ
	Fn10157(m, a+1616, a+912, 111680, 6192240)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	eN = *(*int64)(unsafe.Add(b, uint32(l5)))
	eO = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = eP
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = eN
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = eM
	Fn9870(m, a+3920, a+896, a+880, a+864)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto b
O:
	ce = int32(*(*uint8)(unsafe.Add(b, _consts[2])))
	y = Fn10049(m, ce, 72)
	b = m.M
	z = e + y
	*(*int64)(unsafe.Add(b, uint32(z)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(z)+4)) = y + 16
	ak = 0
	*(*int32)(unsafe.Add(b, uint32(z))) = ak
	eD = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = eE
	Fn10109(m, y, ak, a+784)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(z))) = 1
	a2 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = a2
	*(*float64)(unsafe.Add(b, uint32(a)+1264)) = base.F64_convert_i32_u(y)
	eF = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	eG = *(*int64)(unsafe.Add(b, uint32(l5)))
	eH = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = eH
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = eG
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = eF
	Fn9301(m, a+3920, a+768, a+752)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto b
P:
	a3 = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = a3
	*(*int64)(unsafe.Add(b, uint32(l0))) = a3
	goto Q
}
func Fn4146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a4, b, a5, a6, a7, a8, a9, ba, D, E, F, d, G, H, bb, bc int32
	var I, v, J, e, K, bd, be, L, bf, w, bg, bh, bi, N, bj, bk int32
	var O, l, bl, P, bm, bn, bo, bp, f, bq, br, bs, bt, bu, bv, Q int32
	var R, x, bw, bx, by, S, bz, bA, bB, bC, T, U, y, bD, bE, bF int32
	var V, bG, bH, bI, bJ, bK, bL, bM, W, X, bN, bO, bP, bQ, Y, Z int32
	var z, bR, bS, bT, aa, bU, bV, bW, bX, bY, bZ, ab, b0, b1, b2, b3 int32
	var n, o, ac, ad, b4, b5, b6, b7, b8, b9, ca, cb, cc, p, q, ae int32
	var cd int32
	var c, ce, cf, cg, af, ag, ah, ch, ci, cj, ck, g, cl, cm, cn, co int64
	var h, ai, aj, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, ak, cz, cA int64
	var cB, cC, cD, cE, cF, cG, cH, al, am, cI, an, cJ, A, B, ao, cK int64
	var cL, cM, ap, aq, cN, cO, cP, cQ, cR, cS, cT, cU, i, ar, cV, cW int64
	var as, at, au, cX, cY, cZ, c0, av, aw, c1, ax, c2, c3, c4, c5, c6 int64
	var c7, c8, j, ay, c9, da, az, aA, aB, db, dc, dd, de, aC, aD, df int64
	var aE, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du int64
	var C, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int64
	var dK, dL, dM, dN, k, aF, aG, dO, dP, dQ, dR, aH, aI, dS, dT, dU int64
	var dV, aJ, aK, dW, aL, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7 int64
	var d8, d9, ea, eb, ec, ed, r, ee, ef, eg, s, eh, ei, ej, ek, el int64
	var em, aM, aN, en, eo, ep, eq, er, es, et, eu, aO, ev, ew, ex, ey int64
	var ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, aP, aQ, aR int64
	var aS, eM, eN, t, eO, eP, eQ, eR, aT, aU, eS, eT, eU, eV, eW, eX int64
	var eY, eZ, u, e0, e1, e2, e3, e4, e5, e6, e7, aV, e8, e9, fa, fb int64
	var fc int64
	var fd, aW, aX, fe, aY, aZ, ff, fg, fh, fi, a0, a1, fj, fk, a2, a3 float64
	var fl, fm float64
	a4 = m.G0
	b = a4 - 3824
	m.G0 = b
	if 33030144 <= uint32(b+1744) {
		goto p
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a5-(b+1744)) < 131073 {
		goto p
	}
	Fn8678(m, b+1744)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
p:
	c = 0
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
	a7 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if a7 != 0 {
		goto w
	}
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[45]))
	ba = Fn10113(m, a9+5969, a8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_convert_i32_u(ba)
w:
	D = b + 3808
	E = 2
	Fn9120(m, D, E)
	a = m.M
	ce = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ce
	fd = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = fd
	F = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	G = Fn10106(m, F, E)
	a = m.M
	H = d + G
	*(*int32)(unsafe.Add(a, uint32(H))) = F
	cf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cg
	Fn10157(m, D, b+1184, 710344, 5487432)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ag
	aW = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = aW
	ah = ag & 4294967295
	if ah == 72 {
		goto x
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ci
	Fn9115(m, b+1696, b+1168)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ck
	Fn10116(m, b+1152)
	a = m.M
x:
	aX = base.F64_convert_i32_u(G)
	I = base.I32_trunc_sat_f64_u(aW)
	v = d + I
	J = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	e = 0
b:
	if ah != 72 {
		goto y
	}
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if K <= e {
		goto c
	}
	if uint32(K) <= uint32(e) {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(bd) <= uint32(e) {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = *(*int64)(unsafe.Add(a, uint32(d+be+e<<3)))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = g
e:
	am = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = am
	cI = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cI
	if base.I32_wrap_i64(am) != 0 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(I)
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = an
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cJ
	Fn9424(m, b+1664, b+1024, e)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
A:
	f = e + 1
f:
	A = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = A
	Fn10157(m, b+3808, b+1008, 430584, 5487504)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ao
	cK = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cK
	if base.I32_wrap_i64(ao) != 72 {
		goto B
	}
	fi = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	br = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(fi))))
	a1 = base.F64_convert_i32_u(br)
C:
	if base.F64_gt(a1, float64(0)) != 0 {
		goto q
	}
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = aX
	b8 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if b8 == 0 {
		goto E
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aP
	Fn10157(m, b+3808, b+944, 111680, 5487864)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aR
	eM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = eN
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = t
	eO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = t
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eR
	Fn9870(m, b+3808, b+928, b+912, b+896)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aU
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aT
	Fn9870(m, b+3808, b+880, b+864, b+848)
	a = m.M
	cb = m.ExcPending
	if cb == 0 {
		eW = *(*int64)(unsafe.Add(a, uint32(b)+3816))
		*(*int64)(unsafe.Add(a, uint32(b)+1624)) = eW
		eX = *(*int64)(unsafe.Add(a, uint32(b)+3808))
		*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eX
		e = f
		goto b
	}
a:
	return
d:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = al
	goto e
c:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	if cr != 0 {
		goto F
	}
	ff = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	if base.I32_trunc_sat_f64_u(ff) == 0 {
		goto G
	}
F:
	Fn10117(m)
	a = m.M
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ct
	Fn9116(m, b+3808, b+1104)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
G:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cv
	O = 2
	Fn9120(m, b+3808, O)
	a = m.M
	cw = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cx
	fg = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	l = d + base.I32_trunc_sat_f64_u(fg)
	bl = 72
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(bl)
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(cy)
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = aX
	fh = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = fh
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(O)
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	if P != 0 {
		goto H
	}
	bm = Fn10115(m, 722768)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(bm)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ak
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cB
	Fn9394(m, b+3808, b+1088, 2477688, b+1072)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
I:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bo == 0 {
		goto J
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cF
	Fn10004(m, l0, b+1056, b+1040)
	a = m.M
K:
	m.G0 = b + 3824
	return
y:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cm
	Fn9207(m, b+3808, b+1136)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = co
	fe = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	w = d + base.I32_trunc_sat_f64_u(fe)
	bg = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(bg) < 3 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(bh) <= 2 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+bi)+16))
	if h == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(h) {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = h
h:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	if 1 < uint64(aj+-1) {
		goto M
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	aZ = float64(0)
	if base.F64_gt(aY, aZ)|base.F64_lt(aY, aZ) != 1 {
		f = e
		goto f
	}
	goto c
z:
	if g&4398046511104 != 0 {
		L = b + 3808
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
g:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ai
	goto h
L:
	if h&4398046511104 != 0 {
		N = b + 1440
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto h
M:
	if aj == 0 {
		f = e
		goto f
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cq
	bj = Fn10003(m, b+1120)
	a = m.M
	if bj == 0 {
		f = e
		goto f
	}
	goto c
H:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(P)
	goto I
J:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cH
	goto K
q:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cU
	Fn10157(m, b+1616, b+736, 430584, 5487576)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+1624))
	if Q != 72 {
		goto N
	}
	fj = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	R = base.I32_trunc_sat_f64_u(fj)
	x = d + R
	bw = *(*int32)(unsafe.Add(a, uint32(x)))
	if bw == 0 {
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if bx == 0 {
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(x)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+by)))
	if i == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(i) {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = i
j:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aw
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = c1
	if base.I32_wrap_i64(aw) != 0 {
		goto P
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(R)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ax
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c2
	Fn9424(m, b+1584, b+656, 0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
P:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = c4
r:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c8
	Fn10157(m, b+1568, b+640, 430584, 5487648)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	if T != 72 {
		goto Q
	}
	fk = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	U = base.I32_trunc_sat_f64_u(fk)
	y = d + U
	bD = *(*int32)(unsafe.Add(a, uint32(y)))
	if bD == 0 {
		goto k
	}
	bE = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if bE == 0 {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(y)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+bF)))
	if j == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(j) {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = j
l:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aD
	df = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = df
	if base.I32_wrap_i64(aD) != 0 {
		goto S
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(U)
	aE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aE
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dg
	Fn9424(m, b+1536, b+560, 0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
S:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = di
s:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+1560))
	if bJ != 1 {
		goto T
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dm
	Fn9290(m, b+3808, b+512, b+496)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = do
U:
	C = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = C
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dv
	if 1 < uint64(C+-1) {
		goto V
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	a3 = float64(0)
	if base.F64_gt(a2, a3)|base.F64_lt(a2, a3) != 1 {
		goto m
	}
t:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+1592))
	if bN != 1 {
		goto W
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dD
	Fn9292(m, b+1504, b+416, b+400, b+384)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
X:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dN
	Fn10157(m, b+1632, b+368, 430584, 5487720)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if Y != 72 {
		goto Y
	}
	fl = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	Z = base.I32_trunc_sat_f64_u(fl)
	z = d + Z
	bR = *(*int32)(unsafe.Add(a, uint32(z)))
	if bR == 0 {
		goto n
	}
	bS = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if bS == 0 {
		goto n
	}
	bT = *(*int32)(unsafe.Add(a, uint32(z)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+bT)))
	if k == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(k) {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = k
o:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aK
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dW
	if base.I32_wrap_i64(aK) != 0 {
		goto aa
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(Z)
	aL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aL
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dX
	Fn9424(m, b+3808, b+288, 0)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dZ
aa:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = d1
u:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+1624))
	if bX != 1 {
		goto ab
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d5
	Fn9290(m, b+3808, b+240, b+224)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = d7
ac:
	r = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = r
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ee
	if r == 0 {
		goto v
	}
	fm = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	ab = base.I32_trunc_sat_f64_u(fm)
	if r != 7 {
		goto ad
	}
	if ab == 0 {
		goto v
	}
ad:
	ef = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eg
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = s
	eh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ek
	Fn9870(m, b+3808, b+208, b+192, b+176)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = em
	if base.I32_wrap_i64(r) != 72 {
		goto ae
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d+ab)+12))
	if b1 == 0 {
		goto af
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	Fn10157(m, b+1488, b+96, 111680, 5487792)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = es
	Fn9870(m, b+1520, b+80, b+64, b+48)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
ag:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eB
	e = f
	goto b
ah:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cQ
	bt = Fn10149(m, b+976, b+960)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt != 1 {
		goto D
	}
	goto q
B:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cM
	Fn9872(m, b+3808, b+992)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+3792)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = 0
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = aq
	if ap != aq {
		goto ah
	}
	a1 = a0
	goto C
i:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = av
	goto j
N:
	if Q&-129 != 67 {
		goto ai
	}
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ar
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cW
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ar
	Fn9060(m, b+1600, b+688, b+672)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto r
O:
	if i&4398046511104 != 0 {
		S = b + 3808
		*(*int64)(unsafe.Add(a, uint32(S)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto j
ai:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = at
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = au
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = au
	Fn9878(m, b+3808, b+720, b+704)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = c0
	goto r
k:
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = aC
	goto l
Q:
	if T&-129 != 67 {
		goto aj
	}
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ay
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = da
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ay
	Fn9060(m, b+1552, b+592, b+576)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto s
R:
	if j&4398046511104 != 0 {
		V = b + 3808
		*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto l
aj:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aA
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aB
	db = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aB
	Fn9878(m, b+3808, b+624, b+608)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = de
	goto s
T:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ds
	Fn9290(m, b+3808, b+544, b+528)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = du
	goto U
m:
	W = 0
	X = Fn10106(m, W, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+X))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(X)
	goto t
V:
	if C == 0 {
		goto m
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dx
	bM = Fn10003(m, b+480)
	a = m.M
	if bM != 0 {
		goto t
	}
	goto m
W:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dJ
	Fn9292(m, b+3808, b+464, b+448, b+432)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dL
	goto X
n:
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = aJ
	goto o
Y:
	if Y&-129 != 67 {
		goto ak
	}
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aF
	aG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aG
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aG
	Fn9060(m, b+3808, b+320, b+304)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dR
	goto u
Z:
	if k&4398046511104 != 0 {
		aa = b + 3808
		*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto o
ak:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aH
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aI
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aI
	Fn9878(m, b+3808, b+352, b+336)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dV
	goto u
ab:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eb
	Fn9290(m, b+3808, b+272, b+256)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ed
	goto ac
v:
	Fn10017(m, 42, 97192)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eD
	Fn10157(m, b+1472, b+160, 111680, 6291312)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eJ
	Fn9870(m, b+3808, b+144, b+128, b+112)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eL
	e = f
	goto b
af:
	n = Fn10049(m, J, 72)
	a = m.M
	o = d + n
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	ac = 16
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = n + ac
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	et = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eu
	Fn10109(m, n, ad, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(n)
	aO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aO
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b))) = ex
	Fn9301(m, b+3808, b+ac, b)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ez
	goto ag
E:
	eY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eZ
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = u
	e0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = u
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e3
	Fn9870(m, b+3808, b+832, b+816, b+800)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = e5
	p = Fn10049(m, J, 72)
	a = m.M
	q = d + p
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = p + 16
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = e7
	Fn10109(m, p, ae, b+784)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(p)
	aV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aV
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fa
	Fn9301(m, b+3808, b+768, b+752)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fc
	e = f
	goto b
}
func Fn5416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var S, b, T, U, e, i, c, V, W, q, X, Y, j, Z, r, aa int32
	var ab, k, ac, s, ad, ae, af, ag, o, t, f, u, p, ah, ai, aj int32
	var v, ak, al, am, an, w, x, ao, y, z, ap, aq, ar, as, A, at int32
	var au, av int32
	var d, B, aw, ax, ay, az, C, D, aA, aB, aC, aD, aE, aF, aG, aH int64
	var aI, aJ, aK, aL, aM, aN, g, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var aX, aY, aZ, a0, a1, a2, a3, E, F, a4, G, a5, a6, a7, H, I int64
	var J, l, a8, a9, ba, bb, bc, K, n, bd, be, bf, bg, bh, bi, bj int64
	var L, bk, bl, bm, N, O, bn, bo, bp, bq, br, bs, P, bt, bu, Q int64
	var bv, bw, bx, R, by, bz, h, bA, bB, bC, bD, bE, bF, bG float64
	_ = ac
	S = m.G0
	b = S - 2688
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(T-(b+624)) < 131073 {
		goto h
	}
	Fn8678(m, b+624)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
h:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	i = Fn10114(m, l1, 2)
	a = m.M
	c = e + i
	bv = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = bv
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(B)
	if uint32(base.I32_wrap_i64(B)) < 3 {
		goto n
	}
	Fn10056(m, i)
	a = m.M
n:
	aw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ax
	Fn8719(m, b+2672, b+416)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	if base.F64_ne(bw, float64(0)) != 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if W == 0 {
		goto p
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
b:
	m.G0 = b + 2688
	return
a:
	return
o:
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	X = *(*int32)(unsafe.Add(a, _consts[45]))
	Y = Fn10113(m, X+390, i)
	a = m.M
	Fn9120(m, b+592, 2)
	a = m.M
	bx = *(*float64)(unsafe.Add(a, uint32(b)+592))
	j = e + base.I32_trunc_sat_f64_u(bx)
	Z = 6
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(Z)
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = base.F64_convert_i32_u(Y)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	if r != 0 {
		goto q
	}
	aa = Fn10115(m, 128776)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(aa)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = D
	aA = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aC
	Fn9394(m, b+2672, b+400, 2103864, b+384)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
r:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aE
	k = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	ac = base.B2i32(k != 72)
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	R = *(*float64)(unsafe.Add(a, uint32(c)+24))
	if k != 72 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	by = *(*float64)(unsafe.Add(a, uint32(l6)))
	ad = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(by))))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(ad)
t:
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = base.I64_extend_i32_u(s) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = R
	if s&255 != 1 {
		goto i
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if aJ != 1 {
		goto i
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_lt(R, bz) != 0 {
		goto j
	}
u:
	av = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if av == 0 {
		goto v
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bu
	goto b
p:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto b
q:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(r)
	goto r
s:
	aF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aG
	Fn9872(m, b+2672, b+368)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aI
	goto t
j:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	h = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = base.I64_extend_i32_u(o) & 255
	if k != 72 {
		goto w
	}
	if o&255 != 1 {
		goto d
	}
	if base.F64_gt(h, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto k
	}
	f = base.I32_trunc_sat_f64_u(h)
x:
	if 2147483646 < uint32(f) {
		goto l
	}
	if base.F64_ne(h, base.F64_convert_i32_u(f)) != 0 {
		goto l
	}
	bA = *(*float64)(unsafe.Add(a, uint32(l6)))
	u = base.I32_trunc_sat_f64_u(bA)
	p = e + u
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(ah) <= uint32(f) {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(ai) <= uint32(f) {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g = *(*int64)(unsafe.Add(a, uint32(e+aj+f<<3)))
	if g == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(g) {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = g
f:
	F = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = F
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a4
	if base.I32_wrap_i64(F) != 0 {
		goto z
	}
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(u)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a5
	Fn9424(m, b+544, b+224, f)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
z:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a7
g:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 37
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(w)
	x = e + w
	H = int64(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	I = *(*int64)(unsafe.Add(a, uint32(b)+560))
	bB = *(*float64)(unsafe.Add(a, uint32(x)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bB
	J = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = I
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	Fn9933(m, b+2672, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 37
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(y)
	z = e + y
	K = int64(*(*uint8)(unsafe.Add(a, uint32(z)+32)))
	bC = *(*float64)(unsafe.Add(a, uint32(z)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bC
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	bd = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	Fn9933(m, b+2672, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	L = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	bD = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	bk = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bk
	Fn9067(m, b+576, b+48)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bm
	ar = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if ar != 4 {
		goto A
	}
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = N
	O = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn9085(m, b+528, b+32)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+536))
	A = base.B2i32(bn == 1)
B:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if bo != 1 {
		goto m
	}
	if A == 0 {
		goto m
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+528))
	bF = *(*float64)(unsafe.Add(a, uint32(b)+544))
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(at)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_add(bF, bE)
	goto c
i:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aN
	af = Fn10149(m, b+352, b+336)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != -1 {
		goto u
	}
	goto j
e:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = E
	goto f
d:
	aY = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a1
	Fn9878(m, b+2672, b+288, b+272)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a3
	goto g
w:
	if k&-129 != 67 {
		goto d
	}
	if o&255 != 1 {
		goto d
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aV
	Fn9060(m, b+2672, b+320, b+304)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aX
	goto g
k:
	if base.F64_gt(h, float64(0)) != 0 {
		goto C
	}
	t = 0
D:
	f = t
	goto x
C:
	t = -1
	goto D
l:
	aO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aR
	Fn9878(m, b+560, b+256, b+240)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto g
y:
	if g&4398046511104 != 0 {
		v = b + 2672
		*(*int64)(unsafe.Add(a, uint32(v)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto f
A:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = 4607182418800017408
	A = 1
	goto B
m:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bs
	Fn9558(m, b+2672, b+16, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	P = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(P)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = bG
	if uint32(base.I32_wrap_i64(P)) < 3 {
		goto c
	}
	Fn10056(m, i)
	a = m.M
	goto c
v:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	goto b
}
func Fn7166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var aU, b, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var y, a9, z, ba, bb, bc, bd, be, bf, A, bg, s, bh, bi, B, bj int32
	var C, bk, bl, bm, bn, D, bo, bp, bq, E, br, bs, F, bt, bu, bv int32
	var bw, bx, by, bz, bA, G, bB, bC, bD, bE, bF, bG, bH, H, bI, I int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, f, bS, bT, bU, bV, bW, bX int32
	var J, bY, bZ, b0, K, b1, b2 int32
	var c, L, b3, b4, b5, b6, b7, N, O, P, b8, b9, ca, cb, cc, cd int64
	var ce, cf, Q, cg, ch, ci, cj, ck, R, cl, cm, cn, co, cp, S, cq int64
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, t, cA, cB, cC, cD, cE, cF int64
	var cG, u, cH, T, cI, cJ, g, h, cK, cL, cM, cN, i, U, cO, cP int64
	var cQ, cR, V, W, X, Y, Z, cS, cT, cU, aa, j, cV, cW, cX, cY int64
	var cZ, c0, c1, c2, c3, ab, c4, c5, ac, ad, v, w, ae, c6, c7, c8 int64
	var c9, da, af, ag, ah, ai, db, dc, dd, de, aj, k, df, dg, dh, di int64
	var dj, dk, dl, dm, dn, do, dp, ak, al, dq, dr, ds, dt, l, am, du int64
	var dv, dw, dx, an, n, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI int64
	var dJ, dK, dL, dM, dN, dO, ao, ap, dP, dQ, aq, ar, dR, dS, dT, dU int64
	var dV, dW, as, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9 int64
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, x, ej, o, p, ek, el, em int64
	var en, at, eo, ep, eq, er, au, av, es, et, eu, ev, aw, ew, ex, ey int64
	var ax, ay, ez, eA, q, r, eB, eC, az, aA, aB, d, aC, eD, eE, eF int64
	var aD, aE, aF, e, aG, eG, eH, eI int64
	var eJ, eK, eL, eM, eN, eO, aH, aI, aJ, aK, eP, eQ, eR, aL, aM, eS float64
	var eT, eU, eV, aN, aO, eW, eX, aP, aQ, aR, aS, eY, aT, eZ, e0, e1 float64
	var e2, e3 float64
	aU = m.G0
	b = aU - 6176
	m.G0 = b
	if 33030144 <= uint32(b+2080) {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aV-(b+2080)) < 131073 {
		goto h
	}
	Fn8678(m, b+2080)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
h:
	c = 0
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
	L = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if L == 1 {
		N = L
		goto C
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = b4
	Fn9067(m, b+4128, b+1456)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = b6
	b7 = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	N = b7
C:
	if base.I32_wrap_i64(N) != 4 {
		goto D
	}
	O = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = O
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = P
	Fn9085(m, b+1792, b+1440)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cb
	Fn9070(m, b+4128, 1, b+1424, b+1408)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = cd
E:
	ce = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 0
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Q
	cg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if cg != Q {
		goto F
	}
	eK = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_lt(eK, float64(0)) == 0 {
		goto i
	}
G:
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(l1)
	b0 = *(*int32)(unsafe.Add(a, _consts[1]))
	K = b0 + l1
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(K)+608)))
	e3 = *(*float64)(unsafe.Add(a, uint32(K)+600))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = e3
	aE = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = aE
	aF = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aF
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = e
	aG = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	Fn9118(m, b+1760, b+64, b+48, b+32, b+16)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b))) = eI
	Fn10015(m, b)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
D:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 1
	eJ = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_add(eJ, float64(-1))
	goto E
i:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 0
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = R
	cl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if cl != R {
		goto H
	}
	eL = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.F64_lt(eL, float64(0)) == 0 {
		goto j
	}
I:
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(l1)
	bX = *(*int32)(unsafe.Add(a, _consts[1]))
	J = bX + l1
	az = int64(*(*uint8)(unsafe.Add(a, uint32(J)+624)))
	e2 = *(*float64)(unsafe.Add(a, uint32(J)+616))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = e2
	aA = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = aA
	aB = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aB
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = d
	aC = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	Fn9118(m, b+1696, b+144, b+128, b+112, b+96)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eF
	Fn10015(m, b+80)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ch = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ck
	a0 = Fn10149(m, b+1392, b+1376)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == -1 {
		goto G
	}
	goto i
j:
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if S == 0 {
		goto k
	}
	if S != 7 {
		goto J
	}
	eM = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(eM) == 0 {
		goto k
	}
J:
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cr
	Fn10157(m, b+2064, b+1328, 437744, 3755760)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cv
	Fn10157(m, b+2048, b+1312, 437760, 3755832)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cz
	Fn9879(m, b+2016, b+1296, b+1280)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = t
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cA
	if t == 1 {
		goto K
	}
	if base.I32_wrap_i64(t) == 1 {
		goto l
	}
m:
	u = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = u
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cH
	if u == 1 {
		goto L
	}
	if base.I32_wrap_i64(u) == 1 {
		goto n
	}
M:
	if 33030144 <= uint32(b+4128) {
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bc-(b+4128)) < 131073 {
		goto o
	}
	Fn8678(m, b+4128)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
o:
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cN
	Fn10157(m, b+4128, b+1184, 437816, 3755904)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = i
	U = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = i
	if 1 < uint64(i+-1) {
		goto N
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) != 1 {
		goto c
	}
p:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dr
	if 33030144 <= uint32(b+4128) {
		goto q
	}
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bw-(b+4128)) < 131073 {
		goto q
	}
	Fn8678(m, b+4128)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
q:
	ds = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dt
	Fn10157(m, b+4128, b+800, 437912, 3756192)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = l
	am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = l
	if 1 < uint64(l+-1) {
		goto O
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) != 1 {
		goto d
	}
r:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dO
	Fn9878(m, b+4128, b+656, b+640)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ao
	dP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dQ
	Fn9878(m, b+1872, b+624, b+608)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	if aq == 0 {
		goto P
	}
	if aq != 7 {
		goto s
	}
	eX = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	if base.I32_trunc_sat_f64_u(eX) != 0 {
		goto s
	}
P:
	ar = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 1 < uint64(ar+-1) {
		goto Q
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l7)))
	aQ = float64(0)
	if base.F64_gt(aP, aQ)|base.F64_lt(aP, aQ) == 1 {
		goto t
	}
u:
	q = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = q
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	Fn7167(m, b+2064, b+176, b+160)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
R:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eC
b:
	m.G0 = b + 6176
	return
H:
	cm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cp
	a2 = Fn10149(m, b+1360, b+1344)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == -1 {
		goto I
	}
	goto j
v:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cL
	goto b
e:
	g = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = g
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = g
	Fn7167(m, b+2048, b+1216, b+1200)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto v
k:
	Fn10017(m, 42, 96968)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cE
	Fn9879(m, b+4128, b+1264, b+1248)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cG
	goto m
K:
	eN = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	if base.F64_ne(eN, float64(-1)) != 0 {
		goto m
	}
	goto l
n:
	T = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 1 < uint64(T+-1) {
		goto S
	}
	aH = *(*float64)(unsafe.Add(a, uint32(l7)))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) == 1 {
		goto w
	}
	goto e
L:
	eO = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	if base.F64_ne(eO, float64(-1)) != 0 {
		goto M
	}
	goto n
w:
	y = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
	z = Fn10106(m, y, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9+z))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_u(z)
	goto v
S:
	if T == 0 {
		goto e
	}
	cI = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cJ
	a8 = Fn10003(m, b+1232)
	a = m.M
	if a8 == 0 {
		goto e
	}
	goto w
f:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ei
	Fn7162(m, b+1840, l1, b+464, b+448, b+432, b+416, b+400)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = x
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ej
	if x == 1 {
		goto T
	}
	if base.I32_wrap_i64(x) == 1 {
		goto x
	}
U:
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = en
	Fn9878(m, b+1824, b+352, b+336)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 37
	aT = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = aT
	bR = *(*int32)(unsafe.Add(a, _consts[1]))
	f = bR + l1
	at = int64(*(*uint8)(unsafe.Add(a, uint32(f)+672)))
	eZ = *(*float64)(unsafe.Add(a, uint32(f)+664))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = at
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = at
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eq
	Fn9878(m, b+1984, b+320, b+304)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if er != 1 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 1
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_add(e0, float64(1))
W:
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = aT
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(f)+688)))
	e1 = *(*float64)(unsafe.Add(a, uint32(f)+680))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aw
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aw
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ey
	Fn9878(m, b+4128, b+256, b+240)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ay
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ax
	Fn7167(m, l0, b+224, b+208)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto b
X:
	Fn10017(m, 42, 96824)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn10017(m, 42, 96824)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = cR
	A = *(*int32)(unsafe.Add(a, uint32(b)+2040))
	if A == 81 {
		goto Z
	}
	if A != 72 {
		goto aa
	}
	bg = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	eP = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	bh = *(*int32)(unsafe.Add(a, uint32(s+base.I32_trunc_sat_f64_u(eP))+12))
	if bh == bg {
		goto ab
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = V
	Fn10157(m, b+1920, b+1008, 97256, 3755976)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = Y
	B = s + l1
	eQ = *(*float64)(unsafe.Add(a, uint32(B)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = eQ
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(B)+576)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = X
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = Z
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cU
	Fn9870(m, b+1952, b+992, b+976, b+960)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
ac:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = c1
y:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+1992))
	if bu == 0 {
		goto Y
	}
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dp
	Fn9166(m, b+4128, b+832, 437816, b+816, 3756120, 1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ak
	goto p
N:
	if i == 0 {
		goto c
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cP
	bf = Fn10003(m, b+1168)
	a = m.M
	if bf != 0 {
		goto p
	}
	goto c
z:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = dl
	goto y
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(l1)
	bs = *(*int32)(unsafe.Add(a, _consts[1]))
	F = bs + l1
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(F)+576)))
	eV = *(*float64)(unsafe.Add(a, uint32(F)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aj
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = k
	df = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = k
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dh
	Fn9106(m, b+4128, b+1056, b+1040, b+1024)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = dj
	goto z
aa:
	af = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = af
	Fn10157(m, b+4128, b+896, 97256, 6216000)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	eT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = eT
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	bq = *(*int32)(unsafe.Add(a, _consts[1]))
	E = bq + l1
	eU = *(*float64)(unsafe.Add(a, uint32(E)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ah
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(E)+576)))
	db = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ah
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ai
	de = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = de
	Fn9870(m, b+1968, b+880, b+864, b+848)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto y
Z:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c3
	Fn8778(m, b+1584, b+1152)
	a = m.M
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	if 1 < uint64(ab+-1) {
		goto ad
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) == 1 {
		goto A
	}
	goto g
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(l1)
	C = s + l1
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(C)+576)))
	eR = *(*float64)(unsafe.Add(a, uint32(C)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aa
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = j
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = j
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cX
	Fn8733(m, b+4128, b+944, b+928, b+912)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cZ
	goto ac
A:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ac
	Fn10157(m, b+4128, b+1120, 97256, 3756048)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = v
	bn = *(*int32)(unsafe.Add(a, _consts[1]))
	D = bn + l1
	eS = *(*float64)(unsafe.Add(a, uint32(D)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = eS
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(D)+576)))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = v
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ae
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c8
	Fn9870(m, b+4128, b+1104, b+1088, b+1072)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = da
	goto z
ad:
	if ab == 0 {
		goto g
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c5
	bl = Fn10003(m, b+1136)
	a = m.M
	if bl == 0 {
		goto g
	}
	goto A
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 37
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dx
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(l1)
	bA = *(*int32)(unsafe.Add(a, _consts[1]))
	G = bA + l1
	an = int64(*(*uint8)(unsafe.Add(a, uint32(G)+256)))
	eW = *(*float64)(unsafe.Add(a, uint32(G)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = eW
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = an
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = n
	dz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dA
	Fn9870(m, b+1936, b+768, b+752, b+736)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dE
	Fn7156(m, b+1920, l1, b+720, b+704)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+1992))
	if bD == 0 {
		goto X
	}
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dI
	Fn9166(m, b+1904, b+688, 437912, b+672, 3756912, 1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = dK
	goto r
O:
	if l == 0 {
		goto d
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dv
	bz = Fn10003(m, b+784)
	a = m.M
	if bz != 0 {
		goto r
	}
	goto d
s:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dW
	Fn9878(m, b+1856, b+592, b+576)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 1 < uint64(as+-1) {
		goto ae
	}
	aR = *(*float64)(unsafe.Add(a, uint32(l7)))
	aS = float64(0)
	if base.F64_gt(aR, aS)|base.F64_lt(aR, aS) == 1 {
		goto B
	}
	goto f
t:
	H = 0
	bI = *(*int32)(unsafe.Add(a, _consts[1]))
	I = Fn10106(m, H, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI+I))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(I)
	goto R
Q:
	if ar == 0 {
		goto u
	}
	dR = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dS
	bH = Fn10003(m, b+192)
	a = m.M
	if bH == 0 {
		goto u
	}
	goto t
B:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d8
	Fn7168(m, l0, l1, b+544, b+528, b+512, b+496, b+480)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto b
ae:
	if as == 0 {
		goto f
	}
	dX = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dY
	bK = Fn10003(m, b+560)
	a = m.M
	if bK == 0 {
		goto f
	}
	goto B
x:
	o = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o
	Fn7167(m, l0, b+384, b+368)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto b
T:
	eY = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	if base.F64_ne(eY, float64(-1)) != 0 {
		goto U
	}
	goto x
V:
	au = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = au
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = av
	es = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = av
	Fn9558(m, b+4128, b+288, b+272)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ev
	goto W
}
