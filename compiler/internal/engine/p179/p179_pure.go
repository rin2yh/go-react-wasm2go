package p179

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p178"
	"unsafe"
)

func Fn207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var a8, a, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, d, N, O, u int32
	var e, P, bj, bk, Q, bl, v, bm, bn, bo, R, bp, bq, br, bs, bt int32
	var bu, g, h, bv, S, T, w, bw, bx, by, U, bz, bA, bB, V, x int32
	var bC, bD, bE, W, bF, bG, bH, bI, bJ, y, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, X, z, bV, bW, q, A, Y, i, bX, bY, Z int32
	var bZ, b0, aa, j, ab, b1, b2, b3 int32
	var c, b4, b5, ac, ad, ae, af, b6, b7, f, ag, b8, b9, ca, cb, cc int64
	var cd, ce, ah, cf, ai, aj, cg, ch, ci, cj, k, ck, cl, cm, cn, l int64
	var ak, al, co, cp, cq, cr, cs, ct, cu, cv, cw, am, an, cx, ao, cy int64
	var cz, B, ap, aq, cA, cB, ar, as, C, at, p, n, cC, D, au, cD int64
	var E, av, aw, cE, cF, ax, ay, cG, cH, F, cI, G, t, o, az, aA int64
	var cJ, cK, aB, aC, cL, cM, cN, cO, cP, cQ, cR, cS, cT, aD, H, cU int64
	var aE, cV, cW, aF, I, r, cX, cY, cZ, c0, aG, c1, c2, aH, aI, aJ int64
	var aK, c3, c4, c5, c6, c7, c8, c9, da, db, dc, J, dd, de, aL, df int64
	var aM, aN, dg, dh, aO, di, dj, aP, aQ, aR, aS, dk, dl, dm, dn, do int64
	var dp, dq, dr, ds, dt, du, dv, aT, dw, dx, dy, dz, dA, dB, dC, dD int64
	var dE, dF, aU, aV, dG, dH, dI, dJ, dK, aW, aX, dL, dM, dN, dO, dP int64
	var dQ, dR, dS, dT, dU, dV int64
	var dW, dX, aY, aZ, dY, a0, dZ, d0, a1, d1, K, d2, d3, d4, d5, s float64
	var a2, a3, L, a4, d6, a5, a6, a7, d7, d8 float64
	a8 = m.G0
	a = a8 - 3632
	m.G0 = a
	if 33030144 <= uint32(a+1568) {
		goto n
	}
	a9 = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(a9-(a+1568)) < 131073 {
		goto n
	}
	Fn8678(m, a+1568)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
n:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = c
	b4 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = b5
	Fn10157(m, a+1536, a+1040, 433832, 5277984)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ac = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = ac
	ad = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = ad
	ae = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = ae
	af = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = ae
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = b7
	Fn9121(m, a+1552, a+1024, a+1008, a+992)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(b, _consts[1]))
	be = Fn10113(m, bd+7854, l1)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1520)) = base.F64_convert_i32_u(be)
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = f
	ag = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = f
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = cc
	Fn507(m, l0, a+976, l1, a+960, a+944, a+928, a+912)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ce
	Fn10157(m, a+3616, a+896, 433832, 5366832)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = ah
	cf = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = cf
	ai = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = ai
	dW = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	aj = ah & 4294967295
	if aj == 72 {
		goto x
	}
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ch
	Fn9115(m, a+1504, a+880)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cj
	Fn10116(m, a+864)
	b = m.M
x:
	bi = 0
	d = *(*int32)(unsafe.Add(b, _consts[2]))
	N = d + l1
	O = base.I32_trunc_sat_f64_u(dW)
	u = d + O
	e = bi
b:
	if aj != 72 {
		goto y
	}
	P = *(*int32)(unsafe.Add(b, uint32(u)))
	if P <= e {
		goto e
	}
	if uint32(P) <= uint32(e) {
		goto f
	}
	bj = *(*int32)(unsafe.Add(b, uint32(u)+8))
	if uint32(bj) <= uint32(e) {
		goto f
	}
	bk = *(*int32)(unsafe.Add(b, uint32(u)+4))
	k = *(*int64)(unsafe.Add(b, uint32(d+bk+e<<3)))
	if k == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(k) {
		goto z
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = k
g:
	an = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = an
	cx = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = cx
	if base.I32_wrap_i64(an) != 0 {
		goto A
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1264)) = base.F64_convert_i32_u(O)
	ao = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ao
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cy
	Fn9424(m, a+1472, a+768, e)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
A:
	g = e + 1
h:
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = cz
	B = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = B
	ap = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = ap
	a0 = *(*float64)(unsafe.Add(b, uint32(a)+1488))
	h = base.I32_wrap_i64(ap)
	if uint32(h+-80) < 12 {
		E = B
		goto o
	}
	aq = 0
	if h == 72 {
		p = aq
		goto p
	}
	if h == 195 {
		p = aq
		goto p
	}
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = cB
	Fn9115(m, a+3616, a+752)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ar
	Fn10116(m, a+736)
	b = m.M
	dZ = *(*float64)(unsafe.Add(b, uint32(a)+1472))
	S = base.I32_trunc_sat_f64_u(dZ)
	C = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	at = C & 4294967295
	if at != 0 {
		goto q
	}
	if S != 0 {
		goto q
	}
	p = C
p:
	if h != 72 {
		E = p
		goto o
	}
	T = base.I32_trunc_sat_f64_u(a0)
	w = d + T
	bw = *(*int32)(unsafe.Add(b, uint32(w)))
	if bw == 0 {
		goto c
	}
	bx = *(*int32)(unsafe.Add(b, uint32(w)+8))
	if bx == 0 {
		goto c
	}
	by = *(*int32)(unsafe.Add(b, uint32(w)+4))
	n = *(*int64)(unsafe.Add(b, uint32(d+by)))
	if n == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(n) {
		goto B
	}
	G = 1
	K = base.F64_reinterpret_i64(n)
	t = p
r:
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = G
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = K
	if h != 72 {
		goto C
	}
	V = base.I32_trunc_sat_f64_u(a0)
	x = d + V
	bC = *(*int32)(unsafe.Add(b, uint32(x)))
	if uint32(bC) < 2 {
		goto i
	}
	bD = *(*int32)(unsafe.Add(b, uint32(x)+8))
	if uint32(bD) <= 1 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(b, uint32(x)+4))
	o = *(*int64)(unsafe.Add(b, uint32(d+bE)+8))
	if o == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(o) {
		goto D
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = o
j:
	H = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = H
	cU = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = cU
	if base.I32_wrap_i64(H) != 0 {
		aF = H
		goto E
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1184)) = base.F64_convert_i32_u(V)
	aE = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aE
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = cV
	Fn9424(m, a+1440, a+544, 1)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	aF = cW
E:
	d5 = *(*float64)(unsafe.Add(b, uint32(a)+1440))
	y = 0
	I = t
	s = d5
	r = aF
s:
	if I != 0 {
		goto F
	}
	if y == 0 {
		goto G
	}
F:
	Fn10117(m)
	b = m.M
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = cY
	Fn9116(m, a+3616, a+528)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
G:
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c0
	Fn8778(m, a+1136, a+512)
	b = m.M
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	if 1 < uint64(aG+-1) {
		goto H
	}
	a2 = *(*float64)(unsafe.Add(b, uint32(a)+1136))
	a3 = float64(0)
	if base.F64_gt(a2, a3)|base.F64_lt(a2, a3) == 1 {
		goto t
	}
u:
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = dc
	Fn8758(m, a+3616, a+400, a+384)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
I:
	J = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	L = *(*float64)(unsafe.Add(b, uint32(a)+3616))
	*(*float64)(unsafe.Add(b, uint32(a)+3616)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = J
	if 1 < uint64(J+-1) {
		goto J
	}
	a4 = float64(0)
	if base.F64_gt(L, a4)|base.F64_lt(L, a4) != 1 {
		e = g
		goto b
	}
K:
	aL = int64(*(*uint8)(unsafe.Add(b, uint32(N)+1120)))
	d6 = *(*float64)(unsafe.Add(b, uint32(N)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = d6
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aL
	df = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = df
	Fn10157(m, a+3616, a+352, 487464, 5366904)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aM
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = dh
	Fn8778(m, a+1104, a+336)
	b = m.M
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	if 1 < uint64(aO+-1) {
		goto L
	}
	a5 = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) == 1 {
		goto v
	}
w:
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = dt
	Fn8757(m, a+3616, a+224, a+208)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = dv
M:
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = r
	*(*float64)(unsafe.Add(b, uint32(a)+3616)) = s
	a7 = *(*float64)(unsafe.Add(b, uint32(a)+1392))
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	if aT != 1 {
		goto N
	}
	q = base.B2i32(r == 1) & base.F64_eq(a7, s)
d:
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = base.F64_convert_i32_s(q)
	A = Fn10106(m, 0, 2)
	b = m.M
	Y = 3
	Fn9120(m, a+3616, Y)
	b = m.M
	dE = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = dF
	d7 = *(*float64)(unsafe.Add(b, uint32(a)+1360))
	i = d + base.I32_trunc_sat_f64_u(d7)
	bX = 195
	*(*uint8)(unsafe.Add(b, uint32(i)+16)) = uint8(bX)
	bY = 1799
	*(*uint16)(unsafe.Add(b, uint32(i)+17)) = uint16(bY)
	*(*int64)(unsafe.Add(b, uint32(i)+24)) = 4688354277037441024
	aU = 0
	*(*int64)(unsafe.Add(b, uint32(i)+32)) = aU
	*(*int64)(unsafe.Add(b, uint32(i)+40)) = aU
	*(*uint16)(unsafe.Add(b, uint32(i))) = uint16(Y)
	Z = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[3])))
	if Z != 0 {
		goto O
	}
	bZ = Fn10115(m, 702552)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1072)) = base.F64_convert_i32_u(bZ)
	aV = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aV
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = dI
	Fn9394(m, a+3616, a+128, 2463432, a+112)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
P:
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = dK
	Fn10112(m, A, 0, a+96)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+A))) = 1
	aa = 4
	Fn9120(m, a+1344, aa)
	b = m.M
	d8 = *(*float64)(unsafe.Add(b, uint32(a)+1344))
	j = d + base.I32_trunc_sat_f64_u(d8)
	*(*int32)(unsafe.Add(b, uint32(j)+16)) = 1208420291
	aW = 0
	*(*int64)(unsafe.Add(b, uint32(j)+32)) = aW
	*(*int64)(unsafe.Add(b, uint32(j)+24)) = 4694281675503304704
	*(*int64)(unsafe.Add(b, uint32(j)+40)) = aW
	*(*float64)(unsafe.Add(b, uint32(j)+48)) = base.F64_convert_i32_u(A)
	*(*uint16)(unsafe.Add(b, uint32(j))) = uint16(aa)
	ab = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[4])))
	if ab != 0 {
		goto Q
	}
	b1 = Fn10115(m, 702592)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1056)) = base.F64_convert_i32_u(b1)
	aX = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aX
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = dN
	Fn9394(m, a+3616, a+80, 2463504, a+64)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
R:
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a))) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = dV
	Fn9876(m, a+3616, a+48, a+32, a+16, a)
	b = m.M
	b3 = m.ExcPending
	if b3 == 0 {
		e = g
		goto b
	}
a:
	return
f:
	am = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = am
	goto g
e:
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	if cq != 0 {
		goto S
	}
	dY = *(*float64)(unsafe.Add(b, uint32(a)+1504))
	if base.I32_trunc_sat_f64_u(dY) == 0 {
		goto T
	}
S:
	Fn10117(m)
	b = m.M
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = cs
	Fn9116(m, a+3616, a+816)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
T:
	br = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if br == 0 {
		goto U
	}
	ct = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = cw
	Fn9166(m, a+3616, a+800, 433832, a+784, 5366976, 1)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	m.G0 = a + 3632
	return
y:
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = cl
	Fn9207(m, a+3616, a+848)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = cn
	dX = *(*float64)(unsafe.Add(b, uint32(a)+1504))
	v = d + base.I32_trunc_sat_f64_u(dX)
	bm = *(*int32)(unsafe.Add(b, uint32(v)))
	if uint32(bm) < 3 {
		goto k
	}
	bn = *(*int32)(unsafe.Add(b, uint32(v)+8))
	if uint32(bn) <= 2 {
		goto k
	}
	bo = *(*int32)(unsafe.Add(b, uint32(v)+4))
	l = *(*int64)(unsafe.Add(b, uint32(d+bo)+16))
	if l == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(l) {
		goto V
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = l
l:
	al = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	if 1 < uint64(al+-1) {
		goto W
	}
	aY = *(*float64)(unsafe.Add(b, uint32(a)+1248))
	aZ = float64(0)
	if base.F64_gt(aY, aZ)|base.F64_lt(aY, aZ) != 1 {
		g = e
		goto h
	}
	goto e
z:
	if k&4398046511104 != 0 {
		Q = a + 3616
		*(*int64)(unsafe.Add(b, uint32(Q)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3616)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto g
k:
	ak = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = ak
	goto l
V:
	if l&4398046511104 != 0 {
		R = a + 1248
		*(*int64)(unsafe.Add(b, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1248)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto l
W:
	if al == 0 {
		g = e
		goto h
	}
	co = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = cp
	bp = Fn10003(m, a+832)
	b = m.M
	if bp == 0 {
		g = e
		goto h
	}
	goto e
U:
	Fn10017(m, 42, 96824)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aD = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = aD
	goto j
q:
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = cP
	Fn9207(m, a+3616, a+704)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = cQ
	d3 = *(*float64)(unsafe.Add(b, uint32(a)+3616))
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = d3
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = cS
	Fn9207(m, a+3616, a+688)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	d4 = *(*float64)(unsafe.Add(b, uint32(a)+3616))
	y = base.B2i32(at == 0) | base.B2i32(S != 0)
	I = C
	s = d4
	r = cT
	goto s
m:
	cI = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	d1 = *(*float64)(unsafe.Add(b, uint32(a)+3616))
	G = cI
	K = d1
	t = F
	goto r
o:
	if h&-129 != 67 {
		goto X
	}
	av = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = av
	aw = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = aw
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = cF
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aw
	Fn9060(m, a+3616, a+640, a+624)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	F = E
	goto m
c:
	*(*float64)(unsafe.Add(b, uint32(a)+1232)) = base.F64_convert_i32_u(T)
	au = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = au
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = cD
	Fn9424(m, a+3616, a+720, 0)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	F = p
	goto m
B:
	if n&4398046511104 == 0 {
		goto Y
	}
	U = a + 3616
	*(*int64)(unsafe.Add(b, uint32(U)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
	cC = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	d0 = *(*float64)(unsafe.Add(b, uint32(a)+3616))
	D = cC
	a1 = d0
Z:
	if base.I32_wrap_i64(D) != 0 {
		G = D
		K = a1
		t = p
		goto r
	}
	goto c
Y:
	D = int64(uint64(n)>>43) & 255
	a1 = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto Z
X:
	ax = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = ax
	ay = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = ay
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = cH
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = ay
	Fn9878(m, a+3616, a+672, a+656)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	F = E
	goto m
C:
	if h&-129 != 67 {
		goto aa
	}
	az = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = az
	aA = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aA
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = cK
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aA
	Fn9060(m, a+3616, a+576, a+560)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
ab:
	cN = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	d2 = *(*float64)(unsafe.Add(b, uint32(a)+3616))
	y = 0
	I = t
	s = d2
	r = cN
	goto s
D:
	if o&4398046511104 != 0 {
		W = a + 3616
		*(*int64)(unsafe.Add(b, uint32(W)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(W))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3616)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto j
aa:
	aB = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = aB
	aC = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = aC
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = cM
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aC
	Fn9878(m, a+3616, a+608, a+592)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto ab
t:
	aH = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = aI
	aJ = 4686342583075471360
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = aJ
	aK = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aK
	Fn9303(m, a+1424, a+480, a+464, -1535856657)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = c8
	Fn9870(m, a+3616, a+448, a+432, a+416)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto I
H:
	if aG == 0 {
		goto u
	}
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c2
	bL = Fn10003(m, a+496)
	b = m.M
	if bL == 0 {
		goto u
	}
	goto t
J:
	if J == 0 {
		e = g
		goto b
	}
	dd = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = de
	bP = Fn10003(m, a+368)
	b = m.M
	if bP == 0 {
		e = g
		goto b
	}
	goto K
v:
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = aQ
	aR = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = aR
	aS = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aS
	Fn9303(m, a+1360, a+304, a+288, -1892672149)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = dp
	Fn9870(m, a+1392, a+272, a+256, a+240)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto M
L:
	if aO == 0 {
		goto w
	}
	di = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = dj
	bR = Fn10003(m, a+320)
	b = m.M
	if bR == 0 {
		goto w
	}
	goto v
N:
	X = base.I32_wrap_i64(r)
	z = base.I32_wrap_i64(aT)
	if z&-129 != 67 {
		goto ac
	}
	if X&-129 == 67 {
		dw = *(*int64)(unsafe.Add(b, uint32(a)+1400))
		*(*int64)(unsafe.Add(b, uint32(a)+168)) = dw
		dx = *(*int64)(unsafe.Add(b, uint32(a)+1392))
		*(*int64)(unsafe.Add(b, uint32(a)+160)) = dx
		dy = *(*int64)(unsafe.Add(b, uint32(a)+3616))
		*(*int64)(unsafe.Add(b, uint32(a)+144)) = dy
		dz = *(*int64)(unsafe.Add(b, uint32(a)+3624))
		*(*int64)(unsafe.Add(b, uint32(a)+152)) = dz
		bV = Fn10130(m, a+160, a+144)
		b = m.M
		q = bV
		goto d
	}
ac:
	if z != X {
		q = 0
		goto d
	}
	if z == 4 {
		dA = *(*int64)(unsafe.Add(b, uint32(a)+1400))
		*(*int64)(unsafe.Add(b, uint32(a)+200)) = dA
		dB = *(*int64)(unsafe.Add(b, uint32(a)+1392))
		*(*int64)(unsafe.Add(b, uint32(a)+192)) = dB
		dC = *(*int64)(unsafe.Add(b, uint32(a)+3616))
		*(*int64)(unsafe.Add(b, uint32(a)+176)) = dC
		dD = *(*int64)(unsafe.Add(b, uint32(a)+3624))
		*(*int64)(unsafe.Add(b, uint32(a)+184)) = dD
		bW = Fn10146(m, a+192, a+176)
		b = m.M
		q = base.B2i32(bW == 0)
		goto d
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(a7) == base.I32_trunc_sat_f64_u(s))
	goto d
O:
	*(*uint16)(unsafe.Add(b, uint32(i)+6)) = uint16(Z)
	goto P
Q:
	*(*uint16)(unsafe.Add(b, uint32(j)+6)) = uint16(ab)
	goto R
}
func Fn1161(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var bt, a, bu, bv, e, c, bw, bx, f, by, K, bz, L, bA, bB, bC int32
	var bD, bE, p, N, O, P, Q, bF, bG, bH, bI, bJ, bK, bL, bM, R int32
	var bN, bO, bP, g, bQ, S, bR, T, bS, bT, bU, bV, bW, bX, q, U int32
	var V, W, X, bY, bZ, b0, b1, b2, b3, b4, b5, Y, b6, b7, b8, h int32
	var b9, Z, ca, aa, cb, cc, cd, ce, cf, cg, r, ab, ac, ad, ae, ch int32
	var ci, cj, ck, cl, cm, cn, co, af, cp, cq int32
	var d, cr, cs, ct, ag, cu, cv, cw, cx, cy, ah, cz, cA, cB, cC, cD int64
	var cE, cF, cG, cH, s, ai, cI, cJ, aj, cK, cL, ak, al, am, cM, cN int64
	var cO, cP, an, ao, cQ, cR, cS, t, ap, cT, cU, cV, cW, cX, cY, aq int64
	var cZ, u, c0, c1, ar, as, c2, c3, c4, c5, at, au, c6, c7, c8, i int64
	var v, c9, da, db, dc, dd, av, aw, ax, de, df, dg, ay, dh, az, di int64
	var dj, dk, dl, aA, aB, dm, dn, w, aC, do, dp, dq, dr, aD, ds, dt int64
	var aE, aF, aG, du, dv, dw, dx, aH, aI, dy, dz, dA, x, aJ, dB, dC int64
	var dD, dE, dF, dG, aK, dH, y, dI, dJ, aL, aM, dK, dL, dM, dN, aN int64
	var aO, dO, dP, dQ, j, z, dR, dS, dT, dU, dV, aP, aQ, aR, dW, dX int64
	var dY, aS, dZ, aT, d0, d1, d2, d3, aU, aV, d4, d5, A, aW, d6, d7 int64
	var d8, d9, aX, ea, eb, aY, aZ, a0, ec, ed, ee, ef, a1, a2, eg, eh int64
	var ei, B, a3, ej, ek, el, em, en, eo, a4, ep, C, eq, er, a5, a6 int64
	var es, et, eu, ev, a7, a8, ew, ex, ey, k, D, ez, eA, a9 int64
	var eB, eC, eD, eE, ba, bb, bc, eF, E, bd, eG, F, eH, be, bf, eI float64
	var l, bg, eJ, eK, eL, eM, bh, bi, bj, eN, G, eO, H, eP, bk, bl float64
	var eQ, n, bm, eR, eS, eT, eU, bn, bo, bp, eV, I, eW, J, eX, bq float64
	var br, eY, o, bs float64
	bt = m.G0
	a = bt - 3360
	m.G0 = a
	if 33030144 <= uint32(a+1280) {
		goto e
	}
	bu = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(bu-(a+1280)) < 131073 {
		goto e
	}
	Fn8678(m, a+1280)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = d
	e = *(*int32)(unsafe.Add(b, _consts[2]))
	c = e + l1
	eB = *(*float64)(unsafe.Add(b, uint32(c)+24))
	cr = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = cr
	*(*float64)(unsafe.Add(b, uint32(a)+1264)) = eB
	cs = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ct
	Fn10157(m, a+1248, a+992, 127208, 4457400)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	eC = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+1232)) = eC
	ag = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = ag
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ag
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cy
	Fn1160(m, a+1216, a+976, a+960, a+944)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	ah = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = ah
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	f = base.I32_wrap_i64(cz)
	if uint32(f+-80) < 12 {
		goto f
	}
	if f == 195 {
		goto f
	}
	if f != 72 {
		goto r
	}
f:
	cA = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = cB
	aj = d
s:
	if f != 72 {
		goto t
	}
	eE = *(*float64)(unsafe.Add(b, uint32(a)+1216))
	bA = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(eE))))
	bb = base.F64_convert_i32_u(bA)
u:
	bc = float64(0)
	if base.F64_le(bb, bc) == 0 {
		goto g
	}
	E = bc
	t = 0
	p = 0
h:
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = t
	*(*float64)(unsafe.Add(b, uint32(a)+1168)) = E
	N = 0
	ap = aj
	O = N
	P = p
	Q = N
v:
	bF = *(*int32)(unsafe.Add(b, uint32(a)+1192))
	if bF == 0 {
		goto w
	}
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = cW
	Fn9166(m, a+3344, a+800, 127208, a+784, 4457472, 1)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = 37
	bd = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+1184)) = bd
	if Q == 0 {
		goto x
	}
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = cY
	Fn9207(m, a+3344, a+688)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aq
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = cZ
	eG = *(*float64)(unsafe.Add(b, uint32(a)+1168))
	bg = eG
	v = aq
	R = O
y:
	*(*uint8)(unsafe.Add(b, uint32(c)+16)) = uint8(v)
	*(*float64)(unsafe.Add(b, uint32(c)+8)) = bg
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto z
	}
	Fn10056(m, l1)
	b = m.M
z:
	if (base.B2i32(ap != 0)|R)&1 == 0 {
		goto A
	}
	Fn10117(m)
	b = m.M
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = da
	Fn9116(m, a+3344, a+672)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
A:
	db = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = db
	eJ = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+1264)) = eJ
	dc = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = dd
	Fn10157(m, a+3344, a+656, 127256, 4457544)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = aw
	eK = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+1232)) = eK
	ax = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = ax
	de = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = df
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = ax
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = dg
	Fn1160(m, a+1152, a+640, a+624, a+608)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ay = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = ay
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = dh
	az = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = az
	g = base.I32_wrap_i64(az)
	if uint32(g+-80) < 12 {
		goto i
	}
	if g == 195 {
		goto i
	}
	if g != 72 {
		goto B
	}
i:
	di = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = dj
	aD = 0
C:
	if g != 72 {
		goto D
	}
	eM = *(*float64)(unsafe.Add(b, uint32(a)+1136))
	bT = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(eM))))
	bi = base.F64_convert_i32_u(bT)
E:
	bj = float64(0)
	if base.F64_le(bi, bj) == 0 {
		goto j
	}
	G = bj
	x = 0
	q = 0
k:
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = x
	*(*float64)(unsafe.Add(b, uint32(a)+1168)) = G
	U = 0
	aJ = aD
	V = U
	W = q
	X = U
F:
	bY = *(*int32)(unsafe.Add(b, uint32(a)+1192))
	if bY == 0 {
		goto G
	}
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = dE
	Fn9166(m, a+3344, a+464, 127256, a+448, 4457616, 1)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1184)) = bd
	if X == 0 {
		goto H
	}
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = dG
	Fn9207(m, a+3344, a+352)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aK
	dH = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = dH
	eO = *(*float64)(unsafe.Add(b, uint32(a)+1168))
	bm = eO
	z = aK
	Y = V
I:
	*(*uint8)(unsafe.Add(b, uint32(c)+16)) = uint8(z)
	*(*float64)(unsafe.Add(b, uint32(c)+8)) = bm
	if uint32(base.I32_wrap_i64(z)) < 3 {
		goto J
	}
	Fn10056(m, l1)
	b = m.M
J:
	if (base.B2i32(aJ != 0)|Y)&1 == 0 {
		goto K
	}
	Fn10117(m)
	b = m.M
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = dS
	Fn9116(m, a+3344, a+336)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
K:
	dT = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = dT
	eR = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+1264)) = eR
	dU = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = dV
	Fn10157(m, a+3344, a+320, 127232, 4457688)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = aQ
	eS = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+1232)) = eS
	aR = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = aR
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = dX
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aR
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = dY
	Fn1160(m, a+1120, a+304, a+288, a+272)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aS = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = aS
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = dZ
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = aT
	h = base.I32_wrap_i64(aT)
	if uint32(h+-80) < 12 {
		goto l
	}
	if h == 195 {
		goto l
	}
	if h != 72 {
		goto L
	}
l:
	d0 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = d1
	aX = 0
M:
	if h != 72 {
		goto N
	}
	eU = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	cc = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(eU))))
	bo = base.F64_convert_i32_u(cc)
O:
	bp = float64(0)
	if base.F64_le(bo, bp) == 0 {
		goto m
	}
	I = bp
	B = 0
	r = 0
n:
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = B
	*(*float64)(unsafe.Add(b, uint32(a)+1168)) = I
	ab = 0
	ac = ab
	a3 = aX
	ad = ab
	ae = r
P:
	ch = *(*int32)(unsafe.Add(b, uint32(a)+1192))
	if ch == 0 {
		goto Q
	}
	ej = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = em
	Fn9166(m, a+3344, a+128, 127232, a+112, 4457760, 1)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ad == 0 {
		goto R
	}
	en = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = eo
	Fn9207(m, a+3344, a+16)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = a4
	ep = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = ep
	eW = *(*float64)(unsafe.Add(b, uint32(a)+1168))
	af = ac
	bs = eW
	D = a4
S:
	*(*uint8)(unsafe.Add(b, uint32(c)+16)) = uint8(D)
	*(*float64)(unsafe.Add(b, uint32(c)+8)) = bs
	if uint32(base.I32_wrap_i64(D)) < 3 {
		goto T
	}
	Fn10056(m, l1)
	b = m.M
T:
	if (base.B2i32(a3 != 0)|af)&1 == 0 {
		goto U
	}
	Fn10117(m)
	b = m.M
	ez = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a))) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = eA
	Fn9116(m, a+3344, a)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
U:
	a9 = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = a9
	*(*int64)(unsafe.Add(b, uint32(l0))) = a9
	m.G0 = a + 3360
	return
a:
	return
r:
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = cD
	Fn9115(m, a+1200, a+928)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = cF
	Fn10116(m, a+912)
	b = m.M
	cG = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = cH
	eD = *(*float64)(unsafe.Add(b, uint32(a)+1200))
	K = base.I32_trunc_sat_f64_u(eD)
	s = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	ai = s & 4294967295
	if ai != 0 {
		goto V
	}
	if K == 0 {
		aj = s
		goto s
	}
V:
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cJ
	Fn9207(m, a+1168, a+896)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	L = 1
	ap = s
	O = base.B2i32(ai == 0) | base.B2i32(K != 0)
	P = L
	Q = L
	goto v
g:
	an = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = an
	ao = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = ao
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = cR
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = ao
	Fn9878(m, a+3344, a+832, a+816)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	eF = *(*float64)(unsafe.Add(b, uint32(a)+3344))
	E = eF
	t = cS
	p = 1
	goto h
W:
	cM = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = cP
	bC = Fn10149(m, a+864, a+848)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if 2 <= uint32(bC) {
		goto g
	}
	E = float64(0)
	t = al
	p = 0
	goto h
t:
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = cL
	Fn9872(m, a+3344, a+880)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ba = *(*float64)(unsafe.Add(b, uint32(a)+3344))
	ak = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	al = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = ak
	*(*float64)(unsafe.Add(b, uint32(a)+3344)) = ba
	am = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = am
	if ak != am {
		goto W
	}
	bb = ba
	goto u
w:
	Fn10017(m, 42, 96824)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	F = float64(0)
	u = 0
	if P == 0 {
		l = F
		i = u
		goto b
	}
	if f != 72 {
		goto X
	}
	eH = *(*float64)(unsafe.Add(b, uint32(a)+1216))
	bI = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(eH))))
	bf = base.F64_convert_i32_u(bI)
Y:
	if base.F64_le(bf, float64(1)) == 0 {
		goto o
	}
	l = F
	i = u
b:
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = i
	*(*float64)(unsafe.Add(b, uint32(a)+1168)) = l
	bg = l
	v = i
	R = 0
	goto y
o:
	at = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = at
	au = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = au
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = c7
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = au
	Fn9878(m, a+3344, a+720, a+704)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	eI = *(*float64)(unsafe.Add(b, uint32(a)+3344))
	l = eI
	i = c8
	goto b
Z:
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = c5
	bK = Fn10149(m, a+752, a+736)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if uint32(bK) < 2 {
		l = F
		i = u
		goto b
	}
	goto o
X:
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = c1
	Fn9872(m, a+3344, a+768)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	be = *(*float64)(unsafe.Add(b, uint32(a)+3344))
	ar = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = ar
	*(*float64)(unsafe.Add(b, uint32(a)+3344)) = be
	as = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = as
	if ar != as {
		goto Z
	}
	bf = be
	goto Y
B:
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = dl
	Fn9115(m, a+3344, a+592)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aA
	Fn10116(m, a+576)
	b = m.M
	dm = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = dn
	eL = *(*float64)(unsafe.Add(b, uint32(a)+1200))
	S = base.I32_trunc_sat_f64_u(eL)
	w = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	aC = w & 4294967295
	if aC != 0 {
		goto aa
	}
	if S == 0 {
		aD = w
		goto C
	}
aa:
	do = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = dp
	Fn9207(m, a+3344, a+560)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = dr
	T = 1
	aJ = w
	V = base.B2i32(aC == 0) | base.B2i32(S != 0)
	W = T
	X = T
	goto F
j:
	aH = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = aH
	aI = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = aI
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = dz
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aI
	Fn9878(m, a+3344, a+496, a+480)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	eN = *(*float64)(unsafe.Add(b, uint32(a)+3344))
	G = eN
	x = dA
	q = 1
	goto k
ab:
	du = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = dx
	bV = Fn10149(m, a+528, a+512)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if 2 <= uint32(bV) {
		goto j
	}
	G = float64(0)
	x = aF
	q = 0
	goto k
D:
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = dt
	Fn9872(m, a+3344, a+544)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bh = *(*float64)(unsafe.Add(b, uint32(a)+3344))
	aE = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	aF = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = aE
	*(*float64)(unsafe.Add(b, uint32(a)+3344)) = bh
	aG = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = aG
	if aE != aG {
		goto ab
	}
	bi = bh
	goto E
G:
	Fn10017(m, 42, 96824)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	H = float64(0)
	y = 0
	if W == 0 {
		n = H
		j = y
		goto c
	}
	if g != 72 {
		goto ac
	}
	eP = *(*float64)(unsafe.Add(b, uint32(a)+1136))
	b1 = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(eP))))
	bl = base.F64_convert_i32_u(b1)
ad:
	if base.F64_le(bl, float64(1)) == 0 {
		goto p
	}
	n = H
	j = y
c:
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = j
	*(*float64)(unsafe.Add(b, uint32(a)+1168)) = n
	bm = n
	z = j
	Y = 0
	goto I
p:
	aN = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = aN
	aO = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = aO
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = dP
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aO
	Fn9878(m, a+3344, a+384, a+368)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	eQ = *(*float64)(unsafe.Add(b, uint32(a)+3344))
	n = eQ
	j = dQ
	goto c
ae:
	dK = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = dN
	b3 = Fn10149(m, a+416, a+400)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if uint32(b3) < 2 {
		n = H
		j = y
		goto c
	}
	goto p
ac:
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = dJ
	Fn9872(m, a+3344, a+432)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	bk = *(*float64)(unsafe.Add(b, uint32(a)+3344))
	aL = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = aL
	*(*float64)(unsafe.Add(b, uint32(a)+3344)) = bk
	aM = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = aM
	if aL != aM {
		goto ae
	}
	bl = bk
	goto ad
L:
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = d3
	Fn9115(m, a+3344, a+256)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aU
	Fn10116(m, a+240)
	b = m.M
	d4 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = d5
	eT = *(*float64)(unsafe.Add(b, uint32(a)+1200))
	Z = base.I32_trunc_sat_f64_u(eT)
	A = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	aW = A & 4294967295
	if aW != 0 {
		goto af
	}
	if Z == 0 {
		aX = A
		goto M
	}
af:
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d7
	Fn9207(m, a+3344, a+224)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = d9
	aa = 1
	ac = base.B2i32(aW == 0) | base.B2i32(Z != 0)
	a3 = A
	ad = aa
	ae = aa
	goto P
m:
	a1 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = a1
	a2 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = a2
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = eh
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = a2
	Fn9878(m, a+3344, a+160, a+144)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	eV = *(*float64)(unsafe.Add(b, uint32(a)+3344))
	I = eV
	B = ei
	r = 1
	goto n
ag:
	ec = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ef
	ce = Fn10149(m, a+192, a+176)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if 2 <= uint32(ce) {
		goto m
	}
	I = float64(0)
	B = aZ
	r = 0
	goto n
N:
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = eb
	Fn9872(m, a+3344, a+208)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	bn = *(*float64)(unsafe.Add(b, uint32(a)+3344))
	aY = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	aZ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = aY
	*(*float64)(unsafe.Add(b, uint32(a)+3344)) = bn
	a0 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = a0
	if aY != a0 {
		goto ag
	}
	bo = bn
	goto O
Q:
	Fn10017(m, 42, 96824)
	b = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	J = float64(0)
	C = 0
	if ae == 0 {
		o = J
		k = C
		goto d
	}
	if h != 72 {
		goto ah
	}
	eX = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	ck = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(eX))))
	br = base.F64_convert_i32_u(ck)
ai:
	if base.F64_le(br, float64(1)) == 0 {
		goto q
	}
	o = J
	k = C
d:
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = k
	*(*float64)(unsafe.Add(b, uint32(a)+1168)) = o
	af = 0
	bs = o
	D = k
	goto S
q:
	a7 = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = a7
	a8 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = a8
	ew = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ex
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = a8
	Fn9878(m, a+3344, a+48, a+32)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	eY = *(*float64)(unsafe.Add(b, uint32(a)+3344))
	o = eY
	k = ey
	goto d
aj:
	es = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ev
	cm = Fn10149(m, a+80, a+64)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if uint32(cm) < 2 {
		o = J
		k = C
		goto d
	}
	goto q
ah:
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = er
	Fn9872(m, a+3344, a+96)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	bq = *(*float64)(unsafe.Add(b, uint32(a)+3344))
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = a5
	*(*float64)(unsafe.Add(b, uint32(a)+3344)) = bq
	a6 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = a6
	if a5 != a6 {
		goto aj
	}
	br = bq
	goto ai
}
func Fn1347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a6, b, a7, a8, X, c, g, a9, h, G, ba, Y, Z, aa, bb, bc int32
	var bd, ab, i, be, j, H, bf, ac, ad, ae, bg, af, k, bh, l, I int32
	var bi, ag, ah, ai, bj, bk, bl, bm, bn, J, bo, bp, bq, n, aj, o int32
	var br, p, K, bs, ak, al, am, bt, bu, an, q, bv, r, L, bw, ao int32
	var ap, aq, bx, by, ar, s, bz, t, N, bA, as, at, au, bB, bC, bD int32
	var bE, bF, u, v, av, bG, bH, bI, aw, w, bJ, x, O, bK, ax, ay int32
	var az, bL, aA, y, bM, z, P, bN, aB, aC, aD, bO, bP, bQ, bR, bS int32
	var Q, e, aE, R, bT, bU, bV, bW, bX, bY, f, bZ, A, S, b0, aF int32
	var aG, aH, aI, b1, b2 int32
	var d, b3, b4, b5, b6, T, U, aJ, aK, b7, b8, b9, ca, cb, cc, cd int64
	var ce, cf, cg, ch, ci, cj, ck, aL, cl, cm, cn, V, co, aM, cp, cq int64
	var aN, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF int64
	var aO, aP, B, cG, cH, cI, cJ, cK, cL, cM, aQ, aR, C, cN, cO, cP int64
	var cQ, cR, cS, cT, cU, aS, cV, aT, aU, cW, cX, cY, cZ, c0, c1, c2 int64
	var c3, c4, c5, aV, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh int64
	var di, dj, dk, dl, dm, dn, do, dp, dq, aW, aX, dr, ds, dt, du, aY int64
	var dv, dw, dx, W, dy, aZ, dz, dA, a0, dB, dC, dD, dE, dF, dG, dH int64
	var dI, D, dJ, dK, dL, dM, dN, dO, dP, dQ, E, a1, a2, a3, dR, dS int64
	var dT, dU, dV, dW, dX, dY, dZ, d0, d1, a4, F, d2, d3, d4, d5, d6 int64
	var d7, a5, d8, d9, ea, eb, ec, ed int64
	var ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et float64
	var eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF float64
	a6 = m.G0
	b = a6 - 3376
	m.G0 = b
	if 33030144 <= uint32(b+1312) {
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a7-(b+1312)) < 131073 {
		goto c
	}
	Fn8678(m, b+1312)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
c:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d
	X = 0
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	ee = *(*float64)(unsafe.Add(a, uint32(l2)))
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b3 == 7 {
		goto p
	}
	g = X
q:
	if g == 0 {
		h = X
		goto r
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = a9
r:
	if h == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[5])))
	if int32(uint32(G)>>16) != h {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	Y = c + ba
	Z = G & 65535
	aa = Z << 3
	b4 = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = b4
	ef = *(*float64)(unsafe.Add(a, uint32(Y+aa+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = ef
s:
	T = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = T
	Fn10157(m, b+1248, b+912, 433736, 4244568)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aK
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ca
	Fn9870(m, b+1296, b+896, b+880, b+864)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ab = 0
	eg = *(*float64)(unsafe.Add(a, uint32(l2)))
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cb == 7 {
		goto t
	}
	i = ab
u:
	if i == 0 {
		j = ab
		goto v
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = be
v:
	if j == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[6])))
	if int32(uint32(H)>>16) != j {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	ac = c + bf
	ad = H & 65535
	ae = ad << 3
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = cc
	eh = *(*float64)(unsafe.Add(a, uint32(ac+ae+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = eh
w:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cg
	af = 0
	ei = *(*float64)(unsafe.Add(a, uint32(l2)))
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ch == 7 {
		goto x
	}
	k = af
y:
	if k == 0 {
		l = af
		goto z
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bh
z:
	if l == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[7])))
	if int32(uint32(I)>>16) != l {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	ag = c + bi
	ah = I & 65535
	ai = ah << 3
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = ci
	ej = *(*float64)(unsafe.Add(a, uint32(ag+ai+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = ej
A:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aL
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cl
	if base.I32_wrap_i64(aL) != 72 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 1
	ek = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	bk = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ek))))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(bk)
	J = b + 1248
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 1
	el = *(*float64)(unsafe.Add(a, uint32(J)))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_add(el, float64(-1))
C:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cw
	Fn9878(m, b+1216, b+752, b+736)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cy
	Fn10157(m, b+1280, b+720, 97528, 4244784)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cA
	bq = Fn10129(m, b+704, 102696, 19)
	a = m.M
	if bq != 0 {
		goto h
	}
	n = c + l1
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(n)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cB
	em = *(*float64)(unsafe.Add(a, uint32(n)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = em
	aj = 0
	en = *(*float64)(unsafe.Add(a, uint32(l2)))
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cC == 7 {
		goto D
	}
	o = aj
E:
	if o == 0 {
		p = aj
		goto F
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = br
F:
	if p == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[8])))
	if int32(uint32(K)>>16) != p {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	ak = c + bs
	al = K & 65535
	am = al << 3
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = cD
	eo = *(*float64)(unsafe.Add(a, uint32(ak+am+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = eo
G:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aP
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = B
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aO
	Fn9870(m, b+3360, b+672, b+656, b+640)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(l1)
	cI = int64(*(*uint8)(unsafe.Add(a, uint32(n)+48)))
	ep = *(*float64)(unsafe.Add(a, uint32(n)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cI
	an = 0
	eq = *(*float64)(unsafe.Add(a, uint32(l2)))
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cJ == 7 {
		goto H
	}
	q = an
I:
	if q == 0 {
		r = an
		goto J
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bv
J:
	if r == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[9])))
	if int32(uint32(L)>>16) != r {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ao = c + bw
	ap = L & 65535
	aq = ap << 3
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = cK
	er = *(*float64)(unsafe.Add(a, uint32(ao+aq+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = er
K:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aR
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = C
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aQ
	Fn9870(m, b+3360, b+608, b+592, b+576)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cQ
	ar = 0
	es = *(*float64)(unsafe.Add(a, uint32(l2)))
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cR == 7 {
		goto L
	}
	s = ar
M:
	if s == 0 {
		t = ar
		goto N
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bz
N:
	if t == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[10])))
	if int32(uint32(N)>>16) != t {
		goto k
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	as = c + bA
	at = N & 65535
	au = at << 3
	cS = int64(*(*uint8)(unsafe.Add(a, uint32(as+at+au&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = cS
	et = *(*float64)(unsafe.Add(a, uint32(as+au+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = et
O:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aS
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cV
	if base.I32_wrap_i64(aS) != 72 {
		goto P
	}
	eu = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	bC = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(eu))+12))
	if bC == 0 {
		goto Q
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aT
	Fn10157(m, b+1184, b+480, 111680, 4245072)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c1
	Fn9870(m, b+3360, b+464, b+448, b+432)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c3
R:
	db = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dc
h:
	aw = 0
	ev = *(*float64)(unsafe.Add(a, uint32(l2)))
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dn == 7 {
		goto S
	}
	w = aw
T:
	if w == 0 {
		x = aw
		goto U
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = bJ
U:
	if x == 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[11])))
	if int32(uint32(O)>>16) != x {
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	ax = c + bK
	ay = O & 65535
	az = ay << 3
	do = int64(*(*uint8)(unsafe.Add(a, uint32(ax+ay+az&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = do
	ew = *(*float64)(unsafe.Add(a, uint32(ax+az+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = ew
V:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aW
	aA = 0
	ex = *(*float64)(unsafe.Add(a, uint32(l2)))
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dr == 7 {
		goto W
	}
	y = aA
X:
	if y == 0 {
		z = aA
		goto Y
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = bM
Y:
	if z == 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[12])))
	if int32(uint32(P)>>16) != z {
		goto m
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aB = c + bN
	aC = P & 65535
	aD = aC << 3
	ds = int64(*(*uint8)(unsafe.Add(a, uint32(aB+aC+aD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = ds
	ey = *(*float64)(unsafe.Add(a, uint32(aB+aD+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = ey
Z:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aY
	dv = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dv
	if base.I32_wrap_i64(aY) != 72 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 1
	ez = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	bP = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ez))))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(bP)
	Q = b + 1232
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 1
	eA = *(*float64)(unsafe.Add(a, uint32(Q)))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_add(eA, float64(-1))
ab:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dE
	e = c + l1
	dF = int64(*(*uint8)(unsafe.Add(a, uint32(e)+176)))
	eB = *(*float64)(unsafe.Add(a, uint32(e)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dF
	aE = 0
	R = Fn10106(m, aE, 2)
	a = m.M
	dG = int64(*(*uint8)(unsafe.Add(a, uint32(e)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dG
	eC = *(*float64)(unsafe.Add(a, uint32(e)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = eC
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dI
	Fn10157(m, b+1136, b+272, 133880, 4245288)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dO
	Fn9876(m, b+1008, b+256, b+240, b+224, b+208)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dQ
	Fn10112(m, R, 0, b+192)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+R))) = 1
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = E
	a1 = 4683242235163049984
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a1
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(R)
	a2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = a2
	a3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a3
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a2
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dT
	Fn9876(m, b+1104, b+176, b+160, b+144, b+128)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dZ
	Fn9873(m, b+3360, b+112, b+96, b+80)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = d1
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+128)))
	eD = *(*float64)(unsafe.Add(a, uint32(e)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = a4
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d4
	Fn9870(m, b+3360, b+64, b+48, b+32)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = d6
	bY = *(*int32)(unsafe.Add(a, uint32(b)+1288))
	if bY == 0 {
		goto ac
	}
	eE = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if d7 == 7 {
		goto ad
	}
	f = 0
ae:
	if f == 0 {
		A = aE
		goto af
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	A = bZ
af:
	if A == 0 {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[13])))
	if int32(uint32(S)>>16) != A {
		goto o
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	b0 = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	aF = c + b0
	aG = S & 65535
	aH = 3
	aI = aG << (uint(aH) % 32)
	eF = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	*(*float64)(unsafe.Add(a, uint32(aF+aI+S&65528)+8)) = eF
	*(*uint8)(unsafe.Add(a, uint32(aF+aG+aI&524224))) = uint8(a5)
	if uint32(base.I32_wrap_i64(a5)) < uint32(aH) {
		goto b
	}
	Fn10056(m, f)
	a = m.M
b:
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ed
	m.G0 = b + 3376
	return
a:
	return
p:
	g = base.I32_trunc_sat_f64_u(ee)
	goto q
d:
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = b6
	Fn9162(m, b+3360, b+928, 469808, 4244496)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto s
t:
	i = base.I32_trunc_sat_f64_u(eg)
	goto u
e:
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ce
	Fn9162(m, b+3360, b+848, 469752, 4244640)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto w
x:
	k = base.I32_trunc_sat_f64_u(ei)
	goto y
f:
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ck
	Fn9162(m, b+3360, b+832, 469752, 4244712)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto A
B:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cn
	Fn9872(m, b+3360, b+816)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = V
	co = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = co
	if base.I32_wrap_i64(V) != 4 {
		goto ag
	}
	aM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aM
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cq
	aN = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aM
	Fn9070(m, b+1232, 1, b+784, b+768)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto C
ag:
	if V == 1 {
		J = b + 1248
		goto g
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cs
	Fn9067(m, b+3360, b+800)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	J = b + 3360
	goto g
D:
	o = base.I32_trunc_sat_f64_u(en)
	goto E
i:
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cF
	Fn9162(m, b+3360, b+688, 469768, 4244856)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto G
H:
	q = base.I32_trunc_sat_f64_u(eq)
	goto I
j:
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cM
	Fn9162(m, b+3360, b+624, 469768, 4244928)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto K
L:
	s = base.I32_trunc_sat_f64_u(es)
	goto M
k:
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cU
	Fn9162(m, b+3360, b+560, 469752, 4245000)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto O
P:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = de
	Fn10157(m, b+1168, b+544, 111680, 6241560)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dk
	Fn9870(m, b+3360, b+528, b+512, b+496)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dm
	goto h
Q:
	bF = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	u = Fn10049(m, bF, 72)
	a = m.M
	v = c + u
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = u + 16
	av = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c5
	Fn10109(m, u, av, b+416)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(u)
	aV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aV
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c8
	Fn9301(m, b+3360, b+400, b+384)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = da
	goto R
S:
	w = base.I32_trunc_sat_f64_u(ev)
	goto T
l:
	dp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dq
	Fn9162(m, b+3360, b+368, 469752, 4245144)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto V
W:
	y = base.I32_trunc_sat_f64_u(ex)
	goto X
m:
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = du
	Fn9162(m, b+3360, b+352, 469752, 4245216)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto Z
aa:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dx
	Fn9872(m, b+3360, b+336)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = W
	dy = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dy
	if base.I32_wrap_i64(W) != 4 {
		goto ah
	}
	aZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aZ
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dA
	a0 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aZ
	Fn9070(m, b+1200, 1, b+304, b+288)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto ab
ah:
	if W == 1 {
		Q = b + 1232
		goto n
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dC
	Fn9067(m, b+3360, b+320)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Q = b + 3360
	goto n
ac:
	Fn10017(m, 42, 96824)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	f = base.I32_trunc_sat_f64_u(eE)
	goto ae
o:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b))) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eb
	Fn9166(m, b+3360, b+16, 469768, b, 4245360, 1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1658(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var a8, b, a9, ba, P, c, q, Q, s, bb, t, H, bc, R, S, T int32
	var bd, be, U, u, bf, v, I, bg, V, W, X, bh, bi, w, k, bj int32
	var bk, Y, x, bl, y, J, bm, Z, aa, ab, ac, z, bn, A, K, bo int32
	var ad, ae, af, bp, ag, B, bq, C, L, br, ah, ai, aj, bs, bt, bu int32
	var bv, bw, bx, by, ak, f, bz, al, bA, bB, am, D, bC, E, N, bD int32
	var an, ao, ap, bE, aq, F, bF, G, O, bG, ar, as, at, bH, bI, bJ int32
	var bK, bL, bM, bN, au, g, bO, av, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, aw, h, bY, ax, bZ, b0, ay, l, b1, az, b2, b3, aA, n, b4 int32
	var aB, b5, b6, aC, o, b7, aD, b8, b9, aE, p, ca, aF, cb, cc, e int32
	var d, aG, cd, ce, cf, cg, aH, aI, ch, i, ci, cj, ck, aJ, aK, aL int64
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int64
	var aM, aN, cB, cC, cD, cE, cF, cG, aO, cH, cI, cJ, cK, cL, cM, cN int64
	var cO, cP, cQ, cR, cS, aP, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2 int64
	var c3, c4, c5, c6, c7, aQ, aR, c8, c9, da, db, dc, dd, aS, de, df int64
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, aT, dq, dr, ds, dt, du int64
	var dv, dw, aU, aV, dx, dy, dz, dA, dB, dC, dD, dE, aW, dF, dG, dH int64
	var dI, dJ, dK, dL, dM, dN, dO, aX, dP, dQ, dR, aY, dS, dT, dU, aZ int64
	var dV, dW, dX, a0, dY, dZ, d0, a1, d1, d2, d3, d4, d5 int64
	var d6, d7, d8, d9, j, ea, r, eb, ec, ed, ee, ef, eg, a2, a3, eh float64
	var ei, ej, ek, el, em, en, a4, a5, eo, ep, eq, a6, a7, er, es, et float64
	var eu, ev, ew, ex float64
	_, _ = bj, bk
	a8 = m.G0
	b = a8 - 3040
	m.G0 = b
	if 33030144 <= uint32(b+976) {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a9-(b+976)) < 131073 {
		goto f
	}
	Fn8678(m, b+976)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	P = 0
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	q = Fn10114(m, P, 1)
	a = m.M
	Q = c + q
	d6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(Q)+8)) = d6
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(Q)+16)) = uint8(aG)
	if uint32(base.I32_wrap_i64(aG)) < 3 {
		goto v
	}
	Fn10056(m, q)
	a = m.M
v:
	d7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	cd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cd == 7 {
		goto w
	}
	s = 0
x:
	if s == 0 {
		t = P
		goto y
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bb
y:
	if t == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[15])))
	if int32(uint32(H)>>16) != t {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	R = c + bc
	S = H & 65535
	T = S << 3
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = ce
	d8 = *(*float64)(unsafe.Add(a, uint32(R+T+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = d8
z:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aH
	Fn10157(m, b+3024, b+688, 262944, 3234192)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	U = 0
	d9 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ch == 7 {
		goto A
	}
	u = U
B:
	if u == 0 {
		v = U
		goto C
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = bf
C:
	i = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	j = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	if v == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[16])))
	if int32(uint32(I)>>16) != v {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	V = c + bg
	W = I & 65535
	X = W << 3
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = ci
	ea = *(*float64)(unsafe.Add(a, uint32(V+X+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = ea
D:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aJ
	Fn10157(m, b+3024, b+656, 97528, 3234336)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	aL = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	if aL != 1 {
		goto E
	}
	if base.F64_eq(r, float64(136)) != 0 {
		goto i
	}
	if base.F64_eq(r, float64(135)) != 0 {
		goto j
	}
	if base.F64_eq(r, float64(85)) != 0 {
		goto c
	}
	if base.F64_eq(r, float64(86)) != 0 {
		goto c
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = j
	aE = 2
	Fn9120(m, b+912, aE)
	a = m.M
	ex = *(*float64)(unsafe.Add(a, uint32(b)+912))
	p = c + base.I32_trunc_sat_f64_u(ex)
	ca = 195
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(ca)
	*(*uint8)(unsafe.Add(a, uint32(p)+17)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(p)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = 4688584212406599680
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	if aF != 0 {
		goto F
	}
	cb = Fn10115(m, 281952)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(cb)
	a1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a1
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d3
	Fn9394(m, b+3024, b+640, 2216976, b+624)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	e = b + 912
b:
	d4 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d5
	m.G0 = b + 3040
	return
a:
	return
w:
	s = base.I32_trunc_sat_f64_u(d7)
	goto x
g:
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cg
	Fn9162(m, b+3024, b+704, 245536, 3234120)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto z
A:
	u = base.I32_trunc_sat_f64_u(d9)
	goto B
h:
	cj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ck
	Fn9162(m, b+3024, b+672, 245536, 3234264)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto D
d:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = j
	aC = 2
	Fn9120(m, b+912, aC)
	a = m.M
	ew = *(*float64)(unsafe.Add(a, uint32(b)+912))
	o = c + base.I32_trunc_sat_f64_u(ew)
	b7 = 195
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(b7)
	*(*uint8)(unsafe.Add(a, uint32(o)+17)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(o)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = 4688584212406599680
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	if aD != 0 {
		goto G
	}
	b8 = Fn10115(m, 281776)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(b8)
	a0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a0
	dY = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b))) = d0
	Fn9394(m, b+3024, b+16, 2216616, b)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	e = b + 912
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = j
	aA = 2
	Fn9120(m, b+912, aA)
	a = m.M
	ev = *(*float64)(unsafe.Add(a, uint32(b)+912))
	n = c + base.I32_trunc_sat_f64_u(ev)
	b4 = 195
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(b4)
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 4688584212406599680
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aA)
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	if aB != 0 {
		goto H
	}
	b5 = Fn10115(m, 281848)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(b5)
	aZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aZ
	dV = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dX
	Fn9394(m, b+3024, b+224, 2216760, b+208)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	e = b + 912
	goto b
l:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dw
	aU = 4635681760191971328
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aU
	aV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aV
	dx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aV
	Fn9906(m, b+896, b+592, b+576)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dC = *(*int64)(unsafe.Add(a, uint32(l1)))
	dD = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dB
	Fn9870(m, b+848, b+560, b+544, b+528)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Fn1659(m, b+3024, q)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	if 1 < uint64(aW+-1) {
		goto I
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	a7 = float64(0)
	if base.F64_gt(a6, a7)|base.F64_lt(a6, a7) == 1 {
		goto m
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = j
	ay = 2
	Fn9120(m, b+912, ay)
	a = m.M
	eu = *(*float64)(unsafe.Add(a, uint32(b)+912))
	l = c + base.I32_trunc_sat_f64_u(eu)
	b1 = 195
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(b1)
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4688584212406599680
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(ay)
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	if az != 0 {
		goto J
	}
	b2 = Fn10115(m, 281920)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(b2)
	aY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aY
	dS = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dU
	Fn9394(m, b+3024, b+432, 2216904, b+416)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	e = b + 912
	goto b
o:
	dt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = du
	Fn9162(m, b+3024, b+608, 244320, 3235128)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto l
j:
	cW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cX
	am = 0
	ek = *(*float64)(unsafe.Add(a, uint32(l1)))
	cY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cY == 7 {
		goto K
	}
	D = am
L:
	if D == 0 {
		E = am
		goto M
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = bC
M:
	if E == 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[21])))
	if int32(uint32(N)>>16) != E {
		goto p
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	an = c + bD
	ao = N & 65535
	ap = ao << 3
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = cZ
	el = *(*float64)(unsafe.Add(a, uint32(an+ap+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = el
N:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c3
	aq = 0
	em = *(*float64)(unsafe.Add(a, uint32(l1)))
	c4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c4 == 7 {
		goto O
	}
	F = aq
P:
	if F == 0 {
		G = aq
		goto Q
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = bF
Q:
	if G == 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[22])))
	if int32(uint32(O)>>16) != G {
		goto q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	ar = c + bG
	as = O & 65535
	at = as << 3
	c5 = int64(*(*uint8)(unsafe.Add(a, uint32(ar+as+at&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = c5
	en = *(*float64)(unsafe.Add(a, uint32(ar+at+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = en
R:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aQ
	Fn10157(m, b+880, b+368, 3152, 3234912)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	db = *(*int64)(unsafe.Add(a, uint32(l1)))
	dc = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = da
	Fn9870(m, b+864, b+352, b+336, b+320)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Fn1659(m, b+3024, q)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	if 1 < uint64(aS+-1) {
		goto S
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	a5 = float64(0)
	if base.F64_gt(a4, a5)|base.F64_lt(a4, a5) == 1 {
		goto r
	}
	goto e
i:
	cp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cq
	ac = 0
	ed = *(*float64)(unsafe.Add(a, uint32(l1)))
	cr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cr == 7 {
		goto T
	}
	z = ac
U:
	if z == 0 {
		A = ac
		goto V
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = bn
V:
	if A == 0 {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[23])))
	if int32(uint32(K)>>16) != A {
		goto s
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	ad = c + bo
	ae = K & 65535
	af = ae << 3
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = cs
	ee = *(*float64)(unsafe.Add(a, uint32(ad+af+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = ee
W:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cw
	ag = 0
	ef = *(*float64)(unsafe.Add(a, uint32(l1)))
	cx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cx == 7 {
		goto X
	}
	B = ag
Y:
	if B == 0 {
		C = ag
		goto Z
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = bq
Z:
	if C == 0 {
		goto t
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[24])))
	if int32(uint32(L)>>16) != C {
		goto t
	}
	br = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	ah = c + br
	ai = L & 65535
	aj = ai << 3
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = cy
	eg = *(*float64)(unsafe.Add(a, uint32(ah+aj+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = eg
aa:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aM
	Fn10157(m, b+880, b+160, 3152, 3234552)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cE = *(*int64)(unsafe.Add(a, uint32(l1)))
	cF = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cD
	Fn9870(m, b+944, b+144, b+128, b+112)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Fn1659(m, b+3024, q)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	if 1 < uint64(aO+-1) {
		goto ab
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	a3 = float64(0)
	if base.F64_gt(a2, a3)|base.F64_lt(a2, a3) == 1 {
		goto u
	}
	goto d
c:
	cl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cm
	Y = 0
	eb = *(*float64)(unsafe.Add(a, uint32(l1)))
	cn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cn == 7 {
		goto ac
	}
	x = Y
ad:
	if x == 0 {
		y = Y
		goto ae
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = bl
ae:
	if y == 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[25])))
	if int32(uint32(J)>>16) != y {
		goto o
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	Z = c + bm
	aa = J & 65535
	ab = aa << 3
	co = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = co
	ec = *(*float64)(unsafe.Add(a, uint32(Z+ab+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = ec
	goto l
E:
	w = base.I32_trunc_sat_f64_u(r)
	k = base.I32_wrap_i64(aL)
	bj = base.B2i32(k != 1)
	if k != 1 {
		goto af
	}
	if w == 136 {
		goto i
	}
af:
	if k != 1 {
		goto ag
	}
	if w == 135 {
		goto j
	}
ag:
	bk = base.B2i32(k != 1)
	if k != 1 {
		goto ah
	}
	if w == 85 {
		goto c
	}
ah:
	if k != 1 {
		goto k
	}
	if w != 86 {
		goto k
	}
	goto c
ac:
	x = base.I32_trunc_sat_f64_u(eb)
	goto ad
T:
	z = base.I32_trunc_sat_f64_u(ed)
	goto U
s:
	ct = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cu
	Fn9162(m, b+3024, b+192, 244272, 3234408)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto W
X:
	B = base.I32_trunc_sat_f64_u(ef)
	goto Y
t:
	cz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cA
	Fn9162(m, b+3024, b+176, 245536, 3234480)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto aa
u:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cK
	Fn10157(m, b+928, b+80, 128032, 3234624)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cM
	Fn10157(m, b+912, b+64, 128016, 3234696)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+920))
	eh = *(*float64)(unsafe.Add(a, uint32(b)+912))
	ak = 3
	Fn9120(m, b+3024, ak)
	a = m.M
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cR
	ei = *(*float64)(unsafe.Add(a, uint32(b)+880))
	f = c + base.I32_trunc_sat_f64_u(ei)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = eh
	bz = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bz)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4641803840935428096
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(cP)
	ej = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = ej
	cS = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(cS)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ak)
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	if al != 0 {
		goto ai
	}
	bA = Fn10115(m, 281720)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(bA)
	aP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	cT = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cV
	Fn9394(m, b+3024, b+48, 2216544, b+32)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	e = b + 880
	goto b
ab:
	if aO == 0 {
		goto d
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cI
	bw = Fn10003(m, b+96)
	a = m.M
	if bw == 0 {
		goto d
	}
	goto u
ai:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(al)
	e = b + 880
	goto b
K:
	D = base.I32_trunc_sat_f64_u(ek)
	goto L
p:
	c0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c1
	Fn9162(m, b+3024, b+400, 244248, 3234768)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto N
O:
	F = base.I32_trunc_sat_f64_u(em)
	goto P
q:
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c7
	Fn9162(m, b+3024, b+384, 245536, 3234840)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto R
r:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dh
	Fn10157(m, b+928, b+288, 128032, 3234984)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dj
	Fn10157(m, b+912, b+272, 128016, 3235056)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+920))
	eo = *(*float64)(unsafe.Add(a, uint32(b)+912))
	au = 3
	Fn9120(m, b+3024, au)
	a = m.M
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = do
	ep = *(*float64)(unsafe.Add(a, uint32(b)+880))
	g = c + base.I32_trunc_sat_f64_u(ep)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = eo
	bO = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bO)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4658498825491578880
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(dm)
	eq = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = eq
	dp = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(dp)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(au)
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	if av != 0 {
		goto aj
	}
	bP = Fn10115(m, 281808)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(bP)
	aT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aT
	dq = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ds
	Fn9394(m, b+3024, b+256, 2216688, b+240)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	e = b + 880
	goto b
S:
	if aS == 0 {
		goto e
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = df
	bL = Fn10003(m, b+304)
	a = m.M
	if bL == 0 {
		goto e
	}
	goto r
aj:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(av)
	e = b + 880
	goto b
m:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dI
	Fn10157(m, b+928, b+496, 128032, 3235200)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dK
	Fn10157(m, b+912, b+480, 128016, 3235272)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+920))
	er = *(*float64)(unsafe.Add(a, uint32(b)+912))
	aw = 3
	Fn9120(m, b+880, aw)
	a = m.M
	es = *(*float64)(unsafe.Add(a, uint32(b)+880))
	h = c + base.I32_trunc_sat_f64_u(es)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = er
	bY = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(bY)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4681373615151644672
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(dN)
	et = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = et
	dO = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(dO)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	if ax != 0 {
		goto ak
	}
	bZ = Fn10115(m, 281880)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(bZ)
	aX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aX
	dP = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dR
	Fn9394(m, b+3024, b+464, 2216832, b+448)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	e = b + 880
	goto b
I:
	if aW == 0 {
		goto n
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dG
	bV = Fn10003(m, b+512)
	a = m.M
	if bV == 0 {
		goto n
	}
	goto m
ak:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(ax)
	e = b + 880
	goto b
J:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(az)
	e = b + 912
	goto b
H:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(aB)
	e = b + 912
	goto b
G:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(aD)
	e = b + 912
	goto b
F:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(aF)
	e = b + 912
	goto b
}
func Fn1956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aR, b, aS, aT, d, N, aU, aV, aW, aX, aY, aZ, t, O, u, P int32
	var Q, v, w, R, S, f, T, x, a0, a1, a2, U, a3, a4, a5, a6 int32
	var V, g, a7, a8, a9, W, ba, bb, bc, bd, y, be, bf, bg, r, bh int32
	var bi, bj, bk, z, X, o, Y, Z, h, bl, bm, bn, aa, bo, bp, bq int32
	var br, bs, ab, i, bt, bu, bv, ac, bw, bx, by, bz, ad, A, bA, bB int32
	var p, bC, bD, bE, bF, bG int32
	var s, bH, bI, bJ, bK, bL, bM, bN, ae, bO, bP, af, ag, bQ, bR, ah int64
	var bS, bT, ai, j, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int64
	var b6, b7, b8, b9, ca, cb, aj, ak, cc, al, cd, ce, cf, cg, ch, ci int64
	var k, cj, B, am, ck, cl, C, cm, cn, co, cp, cq, cr, cs, ct, cu int64
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, D, cF, cG, cH, cI, cJ int64
	var cK, cL, cM, cN, cO, cP, cQ, cR, E, cS, an, ao, cT, cU, cV, cW int64
	var cX, cY, l, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db int64
	var dc, dd, de, df, dg, ap, aq, dh, ar, di, dj, dk, dl, dm, n, dn int64
	var F, as, do, dp, G, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA int64
	var dB, dC, dD, dE, dF, dG, dH, at, au, dI, dJ, dK, dL, dM, dN, dO int64
	var dP, dQ, dR, dS, dT, dU, dV, av, dW, dX, aw, ax, dY, dZ, ay, az int64
	var d0, d1, aA, aB, d2, d3 int64
	var d4, d5, d6, d7, aC, H, d8, aD, e, d9, q, ea, aE, eb, I, aF float64
	var ec, ed, ee, ef, aG, J, aH, eg, aI, c, eh, aJ, aK, ei, aL, ej float64
	var K, aM, aN, L, aO, aP, aQ float64
	aR = m.G0
	b = aR - 3200
	m.G0 = b
	if 33030144 <= uint32(b+1152) {
		goto q
	}
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aS-(b+1152)) < 131073 {
		goto q
	}
	Fn8678(m, b+1152)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
q:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = s
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	N = d + l1
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(N)+128)))
	d4 = *(*float64)(unsafe.Add(a, uint32(N)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bJ
	Fn10157(m, b+1088, b+896, 97528, 3983352)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bN
	Fn9878(m, b+1136, b+880, b+864)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1144)))
	if ae != 72 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 1
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	aW = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(d5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(aW)
	t = b + 1120
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 1
	d7 = *(*float64)(unsafe.Add(a, uint32(t)))
	aC = base.F64_add(d7, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = aC
	H = aC
J:
	if base.F64_ge(H, float64(0)) == 0 {
		goto s
	}
	d8 = *(*float64)(unsafe.Add(a, uint32(l4)))
	O = base.I32_trunc_sat_f64_u(d8)
	u = d + O
	aD = *(*float64)(unsafe.Add(a, uint32(l5)))
	P = base.I32_wrap_i64(ae)
	ai = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	Q = base.I32_wrap_i64(ai)
	v = -129
	w = 67
	R = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	e = H
K:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = e
	if P != 72 {
		goto L
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto t
	}
	f = base.I32_trunc_sat_f64_u(e)
M:
	if 2147483646 < uint32(f) {
		goto u
	}
	if base.F64_ne(e, base.F64_convert_i32_u(f)) != 0 {
		goto u
	}
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	T = base.I32_trunc_sat_f64_u(d9)
	x = d + T
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(a0) <= uint32(f) {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(a1) <= uint32(f) {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+a2+f<<3)))
	if j == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(j) {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = j
i:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ak
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cc
	if base.I32_wrap_i64(ak) != 0 {
		goto O
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(T)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = al
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cd
	Fn9424(m, b+1040, b+688, f)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cf
O:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ch
j:
	if R != 72 {
		goto P
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if ci != 1 {
		goto k
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	if base.F64_gt(q, float64(-1)) == 0 {
		goto v
	}
	if base.F64_lt(q, float64(4.294967296e+09)) == 0 {
		goto v
	}
	g = base.I32_trunc_sat_f64_u(q)
Q:
	if 2147483646 < uint32(g) {
		goto w
	}
	if base.F64_ne(q, base.F64_convert_i32_u(g)) != 0 {
		goto w
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(a7) <= uint32(g) {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(a8) <= uint32(g) {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+a9+g<<3)))
	if k == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(k) {
		goto R
	}
	C = 1
	I = base.F64_reinterpret_i64(k)
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = I
l:
	D = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = D
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cF
	aF = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	if D != 1 {
		goto S
	}
	if ai != 1 {
		goto c
	}
	if base.F64_eq(aF, aD) != 0 {
		goto e
	}
c:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cP
	Fn8719(m, b+1040, b+464)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ec = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.F64_eq(ec, float64(0)) != 0 {
		goto T
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	if r != 72 {
		goto U
	}
	ed = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	bh = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(ed))))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(bh)
	z = b + 1120
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 1
	ef = *(*float64)(unsafe.Add(a, uint32(z)))
	aG = base.F64_add(ef, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = aG
	J = aG
V:
	aH = float64(0)
	if base.F64_ge(J, aH) == 0 {
		L = aH
		goto z
	}
	eg = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	X = base.I32_trunc_sat_f64_u(eg)
	o = d + X
	aI = base.F64_convert_i32_u(X)
	Y = r & -129
	c = J
W:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = c
	if r != 72 {
		goto X
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto A
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto A
	}
	h = base.I32_trunc_sat_f64_u(c)
Y:
	if 2147483646 < uint32(h) {
		goto B
	}
	if base.F64_ne(c, base.F64_convert_i32_u(h)) != 0 {
		goto B
	}
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(bl) <= uint32(h) {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(bm) <= uint32(h) {
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+bn+h<<3)))
	if l == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(l) {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = l
n:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aq
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dh
	if base.I32_wrap_i64(aq) != 0 {
		goto aa
	}
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = aI
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ar
	di = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = di
	Fn9424(m, b+1040, b+240, h)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dk
aa:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dm
o:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if bs != 7 {
		goto C
	}
	eh = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	if base.I32_trunc_sat_f64_u(eh) != 0 {
		goto C
	}
	aJ = float64(0)
	aK = base.F64_add(c, float64(-1))
	if base.F64_ge(aK, aJ) != 0 {
		c = aK
		goto W
	}
	L = aJ
z:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = L
	bC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bC == 0 {
		goto ab
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dT
	Fn10004(m, l0, b+48, b+32)
	a = m.M
b:
	m.G0 = b + 3200
	return
a:
	return
I:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bP
	Fn9872(m, b+1120, b+848)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if base.I32_wrap_i64(af) != 4 {
		goto ac
	}
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ag
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bR
	ah = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ag
	Fn9070(m, b+1104, 1, b+816, b+800)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	H = d6
	goto J
ac:
	if af == 1 {
		t = b + 1120
		goto r
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bT
	Fn9067(m, b+1040, b+832)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	t = b + 1040
	goto r
e:
	bG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bG == 0 {
		goto ad
	}
	aA = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aA
	aB = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aA
	d2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d3
	Fn10004(m, l0, b+496, b+480)
	a = m.M
	goto b
s:
	bF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bF == 0 {
		goto ae
	}
	ay = 2
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ay
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ay
	d0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d1
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
h:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aj
	goto i
L:
	if P&v != w {
		goto af
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b3
	Fn9060(m, b+1040, b+752, b+736)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = b5
	goto j
t:
	if base.F64_gt(e, float64(0)) != 0 {
		goto ag
	}
	S = 0
ah:
	f = S
	goto M
ag:
	S = -1
	goto ah
u:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bX
	Fn9878(m, b+1040, b+720, b+704)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bZ
	goto j
N:
	if j&4398046511104 != 0 {
		U = b + 1040
		*(*int64)(unsafe.Add(a, uint32(U)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto i
af:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b9
	Fn9878(m, b+1040, b+784, b+768)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cb
	goto j
k:
	cz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cC
	Fn9878(m, b+1040, b+640, b+624)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cE
	goto l
P:
	if R&v != w {
		goto k
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if cs != 1 {
		goto k
	}
	ct = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cw
	Fn9060(m, b+1040, b+672, b+656)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cy
	goto l
v:
	if base.F64_gt(q, float64(0)) != 0 {
		goto ai
	}
	V = 0
aj:
	g = V
	goto Q
ai:
	V = -1
	goto aj
w:
	cm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cp
	Fn9878(m, b+1040, b+608, b+592)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cr
	goto l
d:
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(O)
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = am
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ck
	Fn9424(m, b+1040, b+576, g)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	eb = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	C = cl
	I = eb
	goto x
R:
	if k&4398046511104 == 0 {
		goto ak
	}
	W = b + 1040
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	ea = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	B = cj
	aE = ea
al:
	if base.I32_wrap_i64(B) != 0 {
		C = B
		I = aE
		goto x
	}
	goto d
ak:
	B = int64(uint64(k)>>43) & 255
	aE = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto al
S:
	y = base.I32_wrap_i64(D)
	if y&-129 != 67 {
		goto am
	}
	if Q&v == w {
		goto an
	}
am:
	if y != Q {
		goto c
	}
	if y != 4 {
		goto ao
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cJ
	be = Fn10146(m, b+560, b+544)
	a = m.M
	if be == 0 {
		goto e
	}
	goto c
ao:
	if base.I32_trunc_sat_f64_u(aF) == base.I32_trunc_sat_f64_u(aD) {
		goto e
	}
	goto c
an:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cN
	bf = Fn10130(m, b+528, b+512)
	a = m.M
	if bf == 0 {
		goto c
	}
	goto e
T:
	av = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 1 < uint64(av+-1) {
		goto ap
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) == 1 {
		goto D
	}
E:
	aQ = base.F64_add(e, float64(-1))
	if base.F64_ge(aQ, float64(0)) != 0 {
		e = aQ
		goto K
	}
	goto s
U:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cR
	Fn9872(m, b+1040, b+400)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = E
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cS
	if base.I32_wrap_i64(E) != 4 {
		goto aq
	}
	an = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = an
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ao
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ao
	Fn9070(m, b+1040, 1, b+368, b+352)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cW
	ee = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	J = ee
	goto V
aq:
	if E == 1 {
		z = b + 1120
		goto y
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cY
	Fn9067(m, b+1040, b+384)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	z = b + 1040
	goto y
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = c
	if r != 72 {
		goto as
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto F
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto F
	}
	i = base.I32_trunc_sat_f64_u(c)
at:
	if 2147483646 < uint32(i) {
		goto G
	}
	if base.F64_ne(c, base.F64_convert_i32_u(i)) != 0 {
		goto G
	}
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(bt) <= uint32(i) {
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(bu) <= uint32(i) {
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+bv+i<<3)))
	if n == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(n) {
		goto au
	}
	G = 1
	K = base.F64_reinterpret_i64(n)
H:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = K
p:
	at = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(l5)))
	aN = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	au = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if au != 1 {
		goto av
	}
	p = base.B2i32(at == 1) & base.F64_eq(aN, aM)
g:
	L = base.F64_convert_i32_s(p)
	goto z
m:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ap
	goto n
X:
	if Y != 67 {
		goto aw
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c8
	Fn9060(m, b+1040, b+304, b+288)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = da
	goto o
A:
	if base.F64_gt(c, float64(0)) != 0 {
		goto ax
	}
	Z = 0
ay:
	h = Z
	goto Y
ax:
	Z = -1
	goto ay
B:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c2
	Fn9878(m, b+1040, b+272, b+256)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c4
	goto o
Z:
	if l&4398046511104 != 0 {
		aa = b + 1040
		*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto n
aw:
	db = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = de
	Fn9878(m, b+1040, b+336, b+320)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dg
	goto o
C:
	goto ar
as:
	if Y != 67 {
		goto az
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dz
	Fn9060(m, b+1040, b+192, b+176)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dB
	goto p
F:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aA
	}
	ab = 0
aB:
	i = ab
	goto at
aA:
	ab = -1
	goto aB
G:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dt
	Fn9878(m, b+1040, b+160, b+144)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dv
	goto p
f:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = aI
	as = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = as
	do = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = do
	Fn9424(m, b+1040, b+128, i)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	ej = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	G = dp
	K = ej
	goto H
au:
	if n&4398046511104 == 0 {
		goto aC
	}
	ac = b + 1040
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ac))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	ei = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	F = dn
	aL = ei
aD:
	if base.I32_wrap_i64(F) != 0 {
		G = F
		K = aL
		goto H
	}
	goto f
aC:
	F = int64(uint64(n)>>43) & 255
	aL = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto aD
az:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dF
	Fn9878(m, b+1040, b+224, b+208)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dH
	goto p
av:
	ad = base.I32_wrap_i64(at)
	A = base.I32_wrap_i64(au)
	if A&-129 != 67 {
		goto aE
	}
	if ad&-129 == 67 {
		dI = *(*int64)(unsafe.Add(a, uint32(b)+1096))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = dI
		dJ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = dJ
		dK = *(*int64)(unsafe.Add(a, uint32(l5)))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = dK
		dL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = dL
		bA = Fn10130(m, b+80, b+64)
		a = m.M
		p = bA
		goto g
	}
aE:
	if A != ad {
		p = 0
		goto g
	}
	if A == 4 {
		dM = *(*int64)(unsafe.Add(a, uint32(b)+1096))
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = dM
		dN = *(*int64)(unsafe.Add(a, uint32(b)+1088))
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = dN
		dO = *(*int64)(unsafe.Add(a, uint32(l5)))
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = dO
		dP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = dP
		bB = Fn10146(m, b+112, b+96)
		a = m.M
		p = base.B2i32(bB == 0)
		goto g
	}
	p = base.B2i32(base.I32_trunc_sat_f64_u(aN) == base.I32_trunc_sat_f64_u(aM))
	goto g
ab:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dV
	goto b
D:
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bE == 0 {
		goto aF
	}
	aw = 2
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aw
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aw
	dY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dZ
	Fn10004(m, l0, b+432, b+416)
	a = m.M
	goto b
ap:
	if av == 0 {
		goto E
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dX
	bD = Fn10003(m, b+448)
	a = m.M
	if bD == 0 {
		goto E
	}
	goto D
aF:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
ae:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
ad:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
}
func Fn3090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aR, b, aS, aT, aU, aV, r, F, A, aW, G, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, p, H, u, I, e, q, a9, B, s int32
	var J, ba, bb, K, bc, bd, be, bf, bg, bh, bi, bj, bk, L, f, bl int32
	var bm, bn, N, bo, bp, bq, br, bs, bt, bu, O, g, bv, bw, bx, P int32
	var by, bz, bA, bB, bC, bD, bE, Q, R, bF int32
	var c, bG, bH, bI, bJ, S, T, U, v, bK, bL, bM, V, bN, bO, bP int64
	var bQ, W, X, Y, h, Z, aa, ab, bR, bS, bT, bU, bV, bW, bX, bY int64
	var C, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int64
	var ce, cf, i, ac, D, cg, ad, ch, ci, t, ae, w, cj, ck, cl, cm int64
	var af, cn, co, cp, cq, cr, ag, cs, ct, ah, x, cu, cv, cw, cx, cy int64
	var cz, cA, cB, ai, aj, ak, j, al, am, an, cC, cD, cE, cF, k, cG int64
	var cH, cI, cJ, cK, cL, cM, cN, cO, ao, ap, cP, aq, ar, cQ, cR, E int64
	var as, y, cS, cT, cU, at, cV, cW, cX, cY, au, av, aw, l, ax, ay int64
	var az, cZ, c0, c1, c2, n, c3, c4, c5, c6, c7, c8, c9, da, db, aA int64
	var aB, dc, aC, aD, dd, aE, de, aF, aG, aH, z, df, dg, dh, aI, di int64
	var dj, dk, dl, dm, aJ, dn, o, aK, aL, aM, do, dp, dq, dr, ds, dt int64
	var du, dv, dw, dx int64
	var dy, dz, dA, dB, dC, dD, aN, dE, d, dF, aO, aP, dG, dH, dI, dJ float64
	var dK, aQ, dL, dM float64
	_ = a9
	aR = m.G0
	b = aR - 3872
	m.G0 = b
	if 33030144 <= uint32(b+1808) {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aS-(b+1808)) < 131073 {
		goto k
	}
	Fn8678(m, b+1808)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
k:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = c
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
	bG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bH
	aU = *(*int32)(unsafe.Add(a, uint32(b)+1800))
	if aU != 0 {
		goto l
	}
	dy = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	if base.I32_trunc_sat_f64_u(dy) != 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aV == 0 {
		goto x
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bJ
b:
	m.G0 = b + 3872
	return
a:
	return
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 2
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	r = base.I32_wrap_i64(T)
	F = base.B2i32(uint32(r&-5) < 3) | base.B2i32(r&-129 == 67)
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(F)
	if F != 0 {
		goto y
	}
	dz = *(*float64)(unsafe.Add(a, uint32(l5)))
	A = base.I32_trunc_sat_f64_u(dz)
	if T&4294967295 != 7 {
		goto m
	}
	if A != 0 {
		goto m
	}
y:
	aW = *(*int32)(unsafe.Add(a, _consts[2]))
	G = aW + l1
	U = int64(*(*uint8)(unsafe.Add(a, uint32(G)+32)))
	dA = *(*float64)(unsafe.Add(a, uint32(G)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = U
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bM
	Fn9870(m, b+3856, b+128, b+112, b+96)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	dB = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	V = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = dB
	if V&4294967167 != 67 {
		goto z
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bO
A:
	W = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = Y
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = 4692463976624160768
	Fn10143(m, b+1744, 3, b+1568)
	a = m.M
	Z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = h
	aa = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = h
	ab = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bS
	Fn9118(m, b+1552, b+64, b+48, b+32, b+16)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b))) = bU
	Fn10015(m, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	goto b
m:
	bV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bW
B:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bY
	Fn10157(m, b+3856, b+1008, 317016, 4390296)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	dC = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = dC
	C = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = C
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bZ
	Fn10157(m, b+1792, b+992, 97528, 4390224)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = b1
	a3 = Fn10129(m, b+976, 481304, 4)
	a = m.M
	if a3 == 0 {
		goto B
	}
	if base.I32_wrap_i64(C) != 9 {
		goto C
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b3
	Fn8799(m, b+3856, b+944)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = b5
D:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cb
	a6 = Fn10129(m, b+928, 504448, 6)
	a = m.M
	cc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cd
	Fn9551(m, b+3856, b+912)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cf
	a8 = 0
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	dD = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	H = base.I32_trunc_sat_f64_u(dD)
	u = p + H
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if I < 1 {
		goto n
	}
	e = p + l1
	q = p + A
	aN = base.F64_convert_i32_u(A)
	a9 = base.B2i32(r != 72)
	B = p
	s = a8
	J = I
E:
	if uint32(J) <= uint32(s) {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(ba) <= uint32(s) {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(u)+4))
	i = *(*int64)(unsafe.Add(a, uint32(B+bb)))
	if i == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(i) {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = i
d:
	D = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = D
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cg
	if base.I32_wrap_i64(D) != 0 {
		t = D
		goto G
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(H)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ad
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ch
	Fn9424(m, b+1776, b+896, s)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	t = ci
G:
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	dE = *(*float64)(unsafe.Add(a, uint32(e)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = dE
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = t
	d = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = w
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = t
	Fn9876(m, b+1696, b+880, b+864, b+848, b+832)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	af = int64(*(*uint8)(unsafe.Add(a, uint32(e)+112)))
	dF = *(*float64)(unsafe.Add(a, uint32(e)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = af
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cn
	Fn10157(m, b+1744, b+816, 507632, 4390440)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cr
	Fn9886(m, b+1456, b+800, b+784)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if 1 < uint64(ag+-1) {
		goto H
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) != 1 {
		goto e
	}
I:
	if r != 72 {
		goto o
	}
	if t != 1 {
		goto o
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto p
	}
	f = base.I32_trunc_sat_f64_u(d)
J:
	if 2147483646 < uint32(f) {
		goto q
	}
	if base.F64_ne(d, base.F64_convert_i32_u(f)) != 0 {
		goto q
	}
	bl = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(bl) <= uint32(f) {
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(bm) <= uint32(f) {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(q)+4))
	k = *(*int64)(unsafe.Add(a, uint32(p+bn+f<<3)))
	if k == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(k) {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = k
g:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ap
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cP
	aq = ap & 4294967295
	if aq != 0 {
		E = aq
		goto r
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = aN
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ar
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cQ
	Fn9424(m, b+1760, b+688, f)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cR = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1768)))
	E = cR
r:
	if base.I32_wrap_i64(E) == 2 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(l1)
	as = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	dH = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = as
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = y
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cU
	Fn9870(m, b+3856, b+672, b+656, b+640)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	dI = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	at = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = at
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = dI
	if at&4294967167 != 67 {
		goto M
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cW
N:
	au = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = av
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aw
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = 4692465763330555904
	Fn10143(m, b+1664, 3, b+1232)
	a = m.M
	ax = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = l
	ay = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = l
	az = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = l
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c0
	Fn9118(m, b+1216, b+608, b+592, b+576, b+560)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c2
	Fn10015(m, b+544)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bQ
	Fn9072(m, b+1728, b+80)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto A
C:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b7
	Fn10157(m, b+3856, b+960, 46288, 4390368)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = b9
	goto D
n:
	bF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bF == 0 {
		goto O
	}
	ds = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dv
	Fn10004(m, l0, b+304, b+288)
	a = m.M
	goto b
c:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = ac
	goto d
F:
	if i&4398046511104 != 0 {
		K = b + 3856
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto d
e:
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	dG = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = dG
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = x
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cw
	Fn9870(m, b+1664, b+272, b+256, b+240)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if cx&4294967167 != 67 {
		goto P
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = cz
Q:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aj
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ak
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = 4692465076135788544
	Fn10143(m, b+1632, 3, b+1392)
	a = m.M
	al = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = j
	am = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = j
	an = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cD
	Fn9118(m, b+1376, b+208, b+192, b+176, b+160)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cF
	Fn10015(m, b+144)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if ag == 0 {
		goto e
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ct
	bg = Fn10003(m, b+768)
	a = m.M
	if bg != 0 {
		goto I
	}
	goto e
P:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cB
	Fn9072(m, b+3856, b+224)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto Q
f:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = ao
	goto g
s:
	cO = int64(*(*uint32)(unsafe.Add(a, uint32(b)+3864)))
	E = cO
	goto r
o:
	cK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cN
	Fn9878(m, b+3856, b+752, b+736)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto s
p:
	if base.F64_gt(d, float64(0)) != 0 {
		goto R
	}
	L = 0
S:
	f = L
	goto J
R:
	L = -1
	goto S
q:
	cG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cJ
	Fn9878(m, b+3856, b+720, b+704)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto s
K:
	if k&4398046511104 != 0 {
		N = b + 3856
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto g
L:
	if a6 == 0 {
		goto h
	}
	if r != 72 {
		goto t
	}
	if t != 1 {
		goto t
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto u
	}
	g = base.I32_trunc_sat_f64_u(d)
T:
	if 2147483646 < uint32(g) {
		goto v
	}
	if base.F64_ne(d, base.F64_convert_i32_u(g)) != 0 {
		goto v
	}
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(bv) <= uint32(g) {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(bw) <= uint32(g) {
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, uint32(q)+4))
	n = *(*int64)(unsafe.Add(a, uint32(p+bx+g<<3)))
	if n == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(n) {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = n
j:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aB
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dc
	aC = aB & 4294967295
	if aC != 0 {
		aF = aC
		goto V
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = aN
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aD
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dd
	Fn9424(m, b+3856, b+464, g)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aE
	de = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = de
	aF = aE & 4294967295
V:
	dK = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	aG = aF
	aQ = dK
W:
	if base.I32_wrap_i64(aG) != 2 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(aQ) != 0 {
		goto h
	}
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	dL = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aH
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = z
	df = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dh
	Fn9870(m, b+3856, b+448, b+432, b+416)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aI
	di = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = di
	if aI&4294967167 != 67 {
		goto X
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = dk
Y:
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = 4692466175647416320
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dn
	dM = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aJ
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = o
	Fn10143(m, b+1680, 3, b+1088)
	a = m.M
	aK = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = o
	aL = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = o
	aM = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = o
	do = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dp
	Fn9118(m, b+1072, b+384, b+368, b+352, b+336)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dr
	Fn10015(m, b+320)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cY
	Fn9072(m, b+1280, b+624)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto N
h:
	Q = s + 1
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if Q < R {
		B = B + 8
		s = Q
		J = R
		goto E
	}
	goto n
i:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = aA
	goto j
w:
	db = int64(*(*uint32)(unsafe.Add(a, uint32(b)+3864)))
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	aG = db
	aQ = dJ
	goto W
t:
	c7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = da
	Fn9878(m, b+3856, b+528, b+512)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto w
u:
	if base.F64_gt(d, float64(0)) != 0 {
		goto Z
	}
	O = 0
aa:
	g = O
	goto T
Z:
	O = -1
	goto aa
v:
	c3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c6
	Fn9878(m, b+3856, b+496, b+480)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto w
U:
	if n&4398046511104 != 0 {
		P = b + 3856
		*(*int64)(unsafe.Add(a, uint32(P)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto j
X:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dm
	Fn9072(m, b+3856, b+400)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto Y
O:
	dw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dx
	goto b
}
func Fn3148(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, bf, bg, bh, Q, bi, bj, bk, bl, bm, R, bn, bo, bp, bq, br int64
	var bs, bt, S, bu, bv, bw, bx, by, bz, A, T, bA, B, C, U, V int64
	var W, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, X, bM, bN, bO int64
	var bP, bQ, bR, bS, bT, bU, Y, bV, bW, bX, bY, bZ, b0, Z, b1, b2 int64
	var aa, b3, i, b4, b5, l, b6, b7, b8, n, b9, ab, ac, ca, cb, cc int64
	var cd, ce, cf, o, cg, ch, ci, cj, ck, cl, cm, cn, ad, co, cp, ae int64
	var af, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int64
	var cF, p, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, ag, cS int64
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, ah, ai, aj, ak, c4 int64
	var D, al, am, c5, c6, E, c7, c8, c9, an, ao, da, ap, aq, q, db int64
	var dc, dd, de, df, dg, dh, di, dj, dk, ar, as int64
	var dl, b, at, dm, au, F, d, g, av, aw, G, dn, ax, ay, az, r int32
	var do, aA, dp, dq, dr, s, ds, dt, du, t, u, aB, dv, v, dw, dx int32
	var dy, aC, w, dz, aD, dA, dB, aE, aF, dC, dD, aG, aH, dE, aI, H int32
	var aJ, h, dF, aK, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, j, dQ int32
	var aL, dR, aM, aN, dS, dT, dU, dV, dW, dX, dY, dZ, d0, f, aO, I int32
	var aP, aQ, J, d1, d2, aR, aS, d3, aT, d4, d5, aU, d6, d7, d8, d9 int32
	var ea, eb, ec, ed, ee, ef, eg, k, x, eh, e, aV, ei, ej, ek, el int32
	var em, en, y, eo, aW, K, ep, aX, aY, L, eq, er, es, et, eu int32
	var N, aZ, ev, ew, ex, ey, ez, eA, eB, a0, eC, a1, a2, eD, a3, eE float64
	var a4, a5, a6, a7, O, eF, P, eG, a8, a9, eH, ba, bb, z, eI, bc float64
	var bd, eJ, be float64
	_ = dt
	c = 0
	dl = m.G0
	b = dl - 1424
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
	at = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if at != 0 {
		goto w
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	au = 1
	F = Fn10114(m, dm, au)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 37
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	g = F + d
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(av)
	aw = d + av
	G = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+16)))
	N = *(*float64)(unsafe.Add(a, uint32(aw)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = base.I64_extend_i32_u(G) & 255
	if uint32(au) < uint32((G+-1)&255) {
		goto x
	}
	aZ = float64(0)
	if base.F64_gt(N, aZ)|base.F64_lt(N, aZ) == 1 {
		goto e
	}
f:
	aC = 2
	Fn9120(m, b+1344, aC)
	a = m.M
	ey = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	w = d + base.I32_trunc_sat_f64_u(ey)
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(aC)
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = 4607182418800017408
	dz = 1
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(dz)
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	if aD != 0 {
		goto y
	}
	dA = Fn10115(m, 742912)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(dA)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = S
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bw
	Fn9394(m, b+1408, b+856, 2490360, b+840)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
z:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = by
A:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	A = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bz
	ez = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = A
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto B
	}
	Fn10056(m, F)
	a = m.M
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 37
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(aE)
	aF = d + aE
	T = int64(*(*uint8)(unsafe.Add(a, uint32(aF)+32)))
	eA = *(*float64)(unsafe.Add(a, uint32(aF)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = T
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bA
	Fn10157(m, b+1408, b+824, 721928, 5519616)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = B
	Fn10157(m, b+1408, b+808, 455464, 5519688)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = V
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(aG)
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = U
	aH = d + aG
	eB = *(*float64)(unsafe.Add(a, uint32(aH)+40))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+48)))
	aI = 0
	H = 2
	aJ = Fn10106(m, aI, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+aJ))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 72
	a0 = base.F64_convert_i32_u(aJ)
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = a0
	Fn9120(m, b+1232, H)
	a = m.M
	eC = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	h = d + base.I32_trunc_sat_f64_u(eC)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(dE)
	dF = 72
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(dF)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = a0
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = eB
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(H)
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	if aK != 0 {
		goto C
	}
	dG = Fn10115(m, 742936)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(dG)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = W
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bD
	Fn9394(m, b+1408, b+792, 2490432, b+776)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
D:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bL
	Fn9876(m, b+1296, b+760, b+744, b+728, b+712)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	if dJ != 33 {
		goto E
	}
	dK = *(*int32)(unsafe.Add(a, _consts[32]))
	if dK != 0 {
		a1 = float64(87832)
		goto F
	}
	dL = Fn9365(m)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	a1 = base.F64_convert_i32_u(dL)
F:
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = a1
	X = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = X
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = X
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bO
	Fn9164(m, b+1408, b+680, b+664)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
G:
	a2 = base.F64_convert_i32_u(F)
	eD = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	if base.F64_eq(eD, float64(0)) != 0 {
		a3 = a2
		goto g
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = bS
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = 37
	*(*float64)(unsafe.Add(a, uint32(l1)+168)) = a2
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if j == 0 {
		goto b
	}
	dQ = 0
	aL = *(*int32)(unsafe.Add(a, _consts[33]))
	if aL == dQ {
		goto b
	}
	if uint32(j) < uint32(aL) {
		goto H
	}
	dR = *(*int32)(unsafe.Add(a, _consts[34]))
	aM = int32(uint32(j) >> 5)
	aN = dR + aM&134217472 + aM&224
	bT = *(*int64)(unsafe.Add(a, uint32(aN)))
	bU = *(*int64)(unsafe.Add(a, uint32(aN)+16))
	if bT&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(j)>>4)))%64))&(bU^-1) == 0 {
		goto b
	}
H:
	dS = *(*int32)(unsafe.Add(a, _consts[35]))
	dT = 1
	*(*uint8)(unsafe.Add(a, uint32(dS+int32(uint32(j)>>9)))) = uint8(dT)
b:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
I:
	m.G0 = b + 1424
	return
g:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bW
	Fn10157(m, b+1376, b+648, 710344, 5519760)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+1384))
	if dV != 72 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 1
	dW = *(*int32)(unsafe.Add(a, _consts[2]))
	eE = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	dX = *(*int32)(unsafe.Add(a, uint32(dW+base.I32_trunc_sat_f64_u(eE))))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(dX)
K:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if 1 < uint64(Z+-1) {
		goto L
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	a5 = float64(0)
	if base.F64_gt(a4, a5)|base.F64_lt(a4, a5) == 1 {
		goto h
	}
i:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dk
	Fn10157(m, b+1408, b+8, 3152, 5520264)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = as
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	goto I
M:
	ex = *(*float64)(unsafe.Add(a, uint32(l1)+168))
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 0
	v = l1 + 64
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if dw != 0 {
		goto N
	}
	dx = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = dx
	bq = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = br
	a3 = ex
	goto g
j:
	du = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	t = Fn10049(m, du, 72)
	a = m.M
	u = d + t
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = t + 16
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bm
	Fn10109(m, t, aB, b+904)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(t)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = R
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bp
	Fn9309(m, b+1360, b+888, b+872)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto A
O:
	*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(aA)
	goto j
w:
	if at == 1 {
		goto M
	}
	dr = m.G0
	s = dr - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(s))) = 33554836
	ds = *(*int32)(unsafe.Add(a, _consts[36]))
	dt = Fn9991(m, ds, 33554854, s)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 37
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(ax)
	ay = d + ax
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(ay)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bh
	ev = *(*float64)(unsafe.Add(a, uint32(ay)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = ev
	az = 2
	Fn9120(m, b+1312, az)
	a = m.M
	ew = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	r = d + base.I32_trunc_sat_f64_u(ew)
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(az)
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = 4607182418800017408
	do = 1
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(do)
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	if aA != 0 {
		goto O
	}
	dp = Fn10115(m, 742888)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(dp)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = Q
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bk
	Fn9394(m, b+1408, b+936, 2490288, b+920)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto j
x:
	if G&255 == 0 {
		goto f
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bg
	dn = Fn10003(m, b+952)
	a = m.M
	if dn == 0 {
		goto f
	}
	goto e
a:
	return
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	bs = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bt
	Fn10015(m, b+968)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*uint16)(unsafe.Add(a, uint32(w)+6)) = uint16(aD)
	goto z
C:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(aK)
	goto D
E:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bQ
	dO = *(*int32)(unsafe.Add(a, _consts[38]))
	Fn9034(m, b+1408, b+696, 32, dO)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto G
J:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bY
	Fn9872(m, b+1408, b+632)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = b0
	goto K
h:
	d0 = 0
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	aO = base.I32_trunc_sat_f64_u(a3)
	I = f + aO
	aP = *(*int32)(unsafe.Add(a, uint32(I)))
	a6 = base.F64_convert_i32_u(aP)
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 37
	aQ = f + aP
	J = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+64)))
	if J == d0 {
		goto c
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(aQ)+56))
	if J != 7 {
		goto P
	}
	if base.I32_trunc_sat_f64_u(a7) == 0 {
		goto c
	}
P:
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = a6
	aa = base.I64_extend_i32_u(J)
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aa
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b3
	Fn10157(m, b+1264, b+600, 742880, 5519832)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = i
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = b4
	if i == 0 {
		goto c
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if i != 7 {
		P = O
		l = i
		goto k
	}
	if base.I32_trunc_sat_f64_u(O) != 0 {
		P = O
		l = i
		goto k
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	d2 = *(*int32)(unsafe.Add(a, uint32(I)))
	aR = *(*int32)(unsafe.Add(a, uint32(f+d2)))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(aR)
	aS = f + aR
	b5 = int64(*(*uint8)(unsafe.Add(a, uint32(aS)+16)))
	eF = *(*float64)(unsafe.Add(a, uint32(aS)+8))
	P = eF
	l = b5
k:
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = l
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b8
	Fn10157(m, b+1408, b+584, 710344, 5519904)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = n
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = b9
	if n == 0 {
		goto l
	}
	eG = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	aT = base.I32_trunc_sat_f64_u(eG)
	if n != 7 {
		goto Q
	}
	if aT == 0 {
		goto l
	}
Q:
	d4 = *(*int32)(unsafe.Add(a, _consts[1]))
	d5 = Fn10113(m, d4+5988, aO)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(d5)
	aU = base.I32_wrap_i64(n)
	if aU == 81 {
		goto R
	}
	if aU != 72 {
		goto S
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(f+aT)+12))
	if d6 == 0 {
		goto T
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ab
	Fn10157(m, b+1168, b+424, 97256, 5519976)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cf
	Fn9870(m, b+1200, b+408, b+392, b+376)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
U:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cl
m:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cN
	k = b + 1008
	x = b + 248
	eh = m.G0
	e = eh - 48
	m.G0 = e
	aV = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if aV == 6 {
		goto V
	}
	if aV != 33 {
		goto W
	}
	cO = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cP
	Fn8721(m, e+32, e+16)
	a = m.M
	cQ = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = cR
	Fn8779(m, k, e)
	a = m.M
n:
	m.G0 = e + 48
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(ag+-1) {
		goto X
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	bb = float64(0)
	if base.F64_gt(ba, bb)|base.F64_lt(ba, bb) == 1 {
		goto o
	}
p:
	Fn10017(m, 42, 243456)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if Z == 0 {
		goto i
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b2
	dZ = Fn10003(m, b+616)
	a = m.M
	if dZ == 0 {
		goto i
	}
	goto h
q:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cL
	goto m
d:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = p
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = p
	Fn9106(m, b+1200, b+472, b+456, b+440)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	goto q
l:
	Fn10017(m, 42, 97192)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cx
	Fn10157(m, b+1152, b+312, 97256, 6293832)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cD
	Fn9870(m, b+1408, b+296, b+280, b+264)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cF
	goto m
R:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cn
	Fn8778(m, b+1040, b+568)
	a = m.M
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(ad+-1) {
		goto Y
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	a9 = float64(0)
	if base.F64_gt(a8, a9)|base.F64_lt(a8, a9) == 1 {
		goto r
	}
	goto d
T:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = o
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = o
	Fn8733(m, b+1200, b+360, b+344, b+328)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto U
r:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ae
	Fn10157(m, b+1168, b+536, 97256, 5520048)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cv
	Fn9870(m, b+1200, b+520, b+504, b+488)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto q
Y:
	if ad == 0 {
		goto d
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cp
	ea = Fn10003(m, b+552)
	a = m.M
	if ea == 0 {
		goto d
	}
	goto r
V:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	ei = *(*int32)(unsafe.Add(a, _consts[2]))
	eH = *(*float64)(unsafe.Add(a, uint32(x)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei+base.I32_trunc_sat_f64_u(eH))))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(ej)+uint32(_consts[39]))))
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(int32(uint32(ek)>>4) & 1)
	goto n
W:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	goto n
o:
	Fn9120(m, b+1408, 4)
	a = m.M
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cX
	Fn10157(m, b+1184, b+216, 376, 5520120)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c1
	Fn9306(m, b+1408, b+200, b+184)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c3
	y = b + 168
	ah = *(*int64)(unsafe.Add(a, uint32(y)+8))
	ai = ah + -1
	if 3 < uint64(ai) {
		goto s
	}
	switch base.I32_wrap_i64(ai) {
	default:
	case 1, 2:
		goto s
	case 3:
		goto Z
	}
	aj = *(*int64)(unsafe.Add(a, uint32(y)))
	if 18444492273895866367 < uint64(aj) {
		goto aa
	}
	ak = aj
ab:
	D = ak
t:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = D
	al = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = am
	Fn9895(m, b+1216, b+152, b+136, b+120, 1, b+1000)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(I)))
	bd = base.F64_convert_i32_u(aW)
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = bd
	K = f + aW
	ep = *(*int32)(unsafe.Add(a, uint32(K)))
	aX = *(*int32)(unsafe.Add(a, uint32(f+ep)))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_u(aX)
	E = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = E
	aY = f + aX
	eJ = *(*float64)(unsafe.Add(a, uint32(aY)+uint32(_consts[40])))
	c7 = int64(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[41]))))
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c7
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = eJ
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c9
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+64)))
	if L == 0 {
		goto ac
	}
	be = *(*float64)(unsafe.Add(a, uint32(K)+56))
	if L != 7 {
		goto u
	}
	if base.I32_trunc_sat_f64_u(be) != 0 {
		goto u
	}
ac:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = an
ad:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = q
	db = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dg
	Fn9876(m, b+1408, b+88, b+72, b+56, b+40)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = di
	Fn10015(m, b+24)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	if ag == 0 {
		goto p
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cT
	el = Fn10003(m, b+232)
	a = m.M
	if el == 0 {
		goto p
	}
	goto o
v:
	D = ah<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(bc)) | -2251799813685248
	goto t
s:
	eI = *(*float64)(unsafe.Add(a, uint32(y)))
	bc = eI
	goto v
Z:
	z = *(*float64)(unsafe.Add(a, uint32(y)))
	if base.F64_ge(z, float64(0)) == 0 {
		goto ae
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		bc = z
		goto v
	}
ae:
	c4 = Fn9997(m, z)
	a = m.M
	D = c4
	goto t
aa:
	ak = 9221120237041090560
	goto ab
u:
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = bd
	ao = base.I64_extend_i32_u(L)
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	da = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = da
	Fn10157(m, b+1408, b+104, 129200, 5520192)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ap
	goto ad
}
func Fn5879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var aF, a, aG, aH, h, k, g, aI, aJ, aK, aL, aM, E, l, p, aN int32
	var f, F, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, G, d, a4, H, a5, a6, a7, I, J, a8, K, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, L, bk, N, bl, bm, bn, bo, bp int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var c, O, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, P, Q, i, R int64
	var bL, bM, bN, bO, S, bP, bQ, bR, bS, bT, T, bU, bV, bW, bX, bY int64
	var bZ, b0, b1, U, V, b2, b3, b4, b5, b6, b7, b8, b9, W, ca, cb int64
	var X, j, Y, Z, aa, e, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int64
	var ab, cm, cn, co, cp, u, cq, cr, n, ac, ad, ae, v, w, cs, ct int64
	var cu, cv, q, cw, cx, cy, cz, cA, cB, af, cC, cD, ag, ah, x, y int64
	var cE, cF, cG, cH, ai, aj, ak, cI, cJ, cK, cL, cM, cN, r, cO, cP int64
	var cQ, cR, cS, o, al, am, z, A, cT, cU, cV, cW, cX, cY, s, cZ int64
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, an, c9, da, ao, ap, B, C int64
	var db, dc, dd, de, df, dg, aq, ar, as, dh, di, dj, dk, dl, dm, dn int64
	var t, do, dp, dq, dr, ds, dt, du, dv, at, au, av, aw, dw, dx, dy int64
	var dz, dA, dB, dC, dD, dE, dF int64
	var dG, dH, dI, ax, ay, az, aA, dJ, dK, dL, dM, dN, dO, dP, dQ, aB float64
	var aC, dR, dS, dT, D, aD, aE, dU float64
	aF = m.G0
	a = aF - 3856
	m.G0 = a
	if 33030144 <= uint32(a+1808) {
		goto f
	}
	aG = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aG-(a+1808)) < 131073 {
		goto f
	}
	Fn8678(m, a+1808)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
f:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = c
	h = *(*int32)(unsafe.Add(b, _consts[2]))
	k = Fn10114(m, l1, 2)
	b = m.M
	g = h + k
	dG = *(*float64)(unsafe.Add(b, uint32(l2)))
	*(*float64)(unsafe.Add(b, uint32(g)+8)) = dG
	O = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*uint8)(unsafe.Add(b, uint32(g)+16)) = uint8(O)
	if uint32(base.I32_wrap_i64(O)) < 3 {
		goto q
	}
	Fn10056(m, k)
	b = m.M
q:
	bB = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = bC
	Fn10157(m, a+1776, a+1208, 3152, 5227872)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = bE
	Fn10157(m, a+1760, a+1192, 597000, 5227944)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = bG
	Fn10157(m, a+1744, a+1176, 596928, 5228016)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = bK
	P = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = P
	Q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = Q
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = i
	R = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = i
	Fn8869(m, a+1536, a+1160, a+1144, a+1128)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = bO
	aM = *(*int32)(unsafe.Add(b, uint32(g)))
	E = h + aM
	S = int64(*(*uint8)(unsafe.Add(b, uint32(E)+uint32(_consts[42]))))
	dH = *(*float64)(unsafe.Add(b, uint32(E)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(b, uint32(a)+1712)) = dH
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = S
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = bP
	l = a + 1472
	p = a + 1112
	aN = m.G0
	f = aN - 48
	m.G0 = f
	F = *(*int32)(unsafe.Add(b, uint32(p)+8))
	if F == 6 {
		goto r
	}
	if F != 33 {
		goto s
	}
	bQ = *(*int64)(unsafe.Add(b, uint32(p)+8))
	*(*int64)(unsafe.Add(b, uint32(f)+24)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(p)))
	*(*int64)(unsafe.Add(b, uint32(f)+16)) = bR
	Fn8721(m, f+32, f+16)
	b = m.M
	bS = *(*int64)(unsafe.Add(b, uint32(f)+40))
	*(*int64)(unsafe.Add(b, uint32(f)+8)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(f)+32))
	*(*int64)(unsafe.Add(b, uint32(f))) = bT
	Fn8779(m, l, f)
	b = m.M
g:
	m.G0 = f + 48
	T = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	if 1 < uint64(T+-1) {
		goto t
	}
	ax = *(*float64)(unsafe.Add(b, uint32(a)+1472))
	ay = float64(0)
	if base.F64_gt(ax, ay)|base.F64_lt(ax, ay) == 1 {
		goto h
	}
i:
	Fn10017(m, 42, 243456)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
r:
	*(*int64)(unsafe.Add(b, uint32(l)+8)) = 2
	aO = *(*int32)(unsafe.Add(b, _consts[2]))
	dI = *(*float64)(unsafe.Add(b, uint32(p)))
	aP = *(*int32)(unsafe.Add(b, uint32(aO+base.I32_trunc_sat_f64_u(dI))))
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(aP)+uint32(_consts[39]))))
	*(*float64)(unsafe.Add(b, uint32(l))) = base.F64_convert_i32_u(int32(uint32(aQ)>>4) & 1)
	goto g
s:
	*(*int64)(unsafe.Add(b, uint32(l)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(l))) = 0
	goto g
h:
	Fn9120(m, a+1696, 4)
	b = m.M
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = bX
	Fn10157(m, a+1680, a+1080, 376, 5228088)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = b1
	Fn9306(m, a+1536, a+1064, a+1048)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = -2251799813685248
	U = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = V
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = V
	Fn9895(m, a+1664, a+1032, a+1016, a+1000, 0, a+1464)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = b5
	Fn10157(m, a+1648, a+984, 316048, 5228160)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = b7
	Fn10157(m, a+1632, a+968, 482320, 5228232)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = b9
	Fn10157(m, a+1616, a+952, 683184, 5228304)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	if 1 < uint64(W+-1) {
		goto u
	}
	az = *(*float64)(unsafe.Add(b, uint32(a)+1616))
	aA = float64(0)
	if base.F64_gt(az, aA)|base.F64_lt(az, aA) == 1 {
		goto j
	}
k:
	a0 = *(*int32)(unsafe.Add(b, _consts[1]))
	a1 = Fn10113(m, a0+8185, k)
	b = m.M
	aa = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = aa
	*(*float64)(unsafe.Add(b, uint32(a)+1584)) = base.F64_convert_i32_u(a1)
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = e
	a2 = *(*int32)(unsafe.Add(b, uint32(g)))
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = e
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = e
	Fn5877(m, a+1536, a+872, a2, a+856, a+840, a+824, a+808)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = cg
v:
	dJ = *(*float64)(unsafe.Add(b, uint32(a)+1600))
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	G = 6
	Fn9120(m, a+1568, G)
	b = m.M
	dK = *(*float64)(unsafe.Add(b, uint32(a)+1568))
	d = h + base.I32_trunc_sat_f64_u(dK)
	dL = *(*float64)(unsafe.Add(b, uint32(a)+1776))
	*(*float64)(unsafe.Add(b, uint32(d)+24)) = dL
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*uint8)(unsafe.Add(b, uint32(d)+16)) = uint8(ci)
	dM = *(*float64)(unsafe.Add(b, uint32(a)+1760))
	*(*float64)(unsafe.Add(b, uint32(d)+32)) = dM
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*uint8)(unsafe.Add(b, uint32(d)+17)) = uint8(cj)
	dN = *(*float64)(unsafe.Add(b, uint32(a)+1744))
	*(*float64)(unsafe.Add(b, uint32(d)+40)) = dN
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*uint8)(unsafe.Add(b, uint32(d)+18)) = uint8(ck)
	dO = *(*float64)(unsafe.Add(b, uint32(a)+1664))
	*(*float64)(unsafe.Add(b, uint32(d)+48)) = dO
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	a4 = 7
	*(*uint8)(unsafe.Add(b, uint32(d)+20)) = uint8(a4)
	*(*uint8)(unsafe.Add(b, uint32(d)+19)) = uint8(cl)
	*(*uint8)(unsafe.Add(b, uint32(d)+21)) = uint8(ch)
	*(*int64)(unsafe.Add(b, uint32(d)+56)) = 0
	*(*float64)(unsafe.Add(b, uint32(d)+64)) = dJ
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(G)
	H = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[44])))
	if H != 0 {
		goto w
	}
	a5 = Fn10115(m, 684248)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1352)) = base.F64_convert_i32_u(a5)
	ab = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = ab
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = co
	Fn9394(m, a+1536, a+792, 2441688, a+776)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
x:
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	u = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*uint8)(unsafe.Add(b, uint32(g)+32)) = uint8(u)
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = cp
	dP = *(*float64)(unsafe.Add(b, uint32(a)+1728))
	*(*float64)(unsafe.Add(b, uint32(g)+24)) = dP
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = u
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto y
	}
	Fn10056(m, k)
	b = m.M
y:
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cr
	Fn10157(m, a+1536, a+760, 263232, 5228376)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = n
	ac = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = ac
	if n == 0 {
		goto l
	}
	dQ = *(*float64)(unsafe.Add(b, uint32(a)+1760))
	I = base.I32_trunc_sat_f64_u(dQ)
	if n != 7 {
		goto z
	}
	if I == 0 {
		goto l
	}
z:
	J = *(*int32)(unsafe.Add(b, _consts[1]))
	a8 = Fn10113(m, J+8163, k)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1744)) = base.F64_convert_i32_u(a8)
	K = base.I32_wrap_i64(n)
	if K == 81 {
		goto A
	}
	if K != 72 {
		goto B
	}
	a9 = *(*int32)(unsafe.Add(b, uint32(h+I)+12))
	if a9 == 0 {
		goto C
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = ad
	Fn10157(m, a+1536, a+600, 129848, 5228592)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = v
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = cv
	Fn9870(m, a+1712, a+584, a+568, a+552)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
b:
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	dT = *(*float64)(unsafe.Add(b, uint32(a)+1712))
	o = cS
	D = dT
D:
	*(*float64)(unsafe.Add(b, uint32(a)+1712)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = o
	if o == 0 {
		goto m
	}
	L = base.I32_trunc_sat_f64_u(D)
	if o != 7 {
		goto E
	}
	if L == 0 {
		goto m
	}
E:
	bk = Fn10113(m, J+8164, 0)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1696)) = base.F64_convert_i32_u(bk)
	N = base.I32_wrap_i64(o)
	if N == 81 {
		goto F
	}
	if N != 72 {
		goto G
	}
	bl = *(*int32)(unsafe.Add(b, uint32(h+L)+12))
	if bl == 0 {
		goto H
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = al
	Fn10157(m, a+1536, a+280, 97256, 5228880)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = z
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cW
	Fn9870(m, a+1536, a+264, a+248, a+232)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = cY
I:
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = c6
n:
	at = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = at
	au = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = au
	av = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = av
	aw = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = av
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = dx
	Fn8869(m, a+1552, a+104, a+88, a+72)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = dB
	Fn9166(m, a+1536, a+56, 682440, a+40, 2441760, 1)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(b, uint32(g)))
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = dF
	Fn5878(m, l0, by, a+24, a+8)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	m.G0 = a + 3856
	return
t:
	if T == 0 {
		goto i
	}
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = bV
	aR = Fn10003(m, a+1096)
	b = m.M
	if aR == 0 {
		goto i
	}
	goto h
j:
	X = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = X
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = j
	Y = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = j
	Z = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = j
	Fn8869(m, a+1600, a+920, a+904, a+888)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto v
u:
	if W == 0 {
		goto k
	}
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = cb
	aY = Fn10003(m, a+936)
	b = m.M
	if aY == 0 {
		goto k
	}
	goto j
w:
	*(*uint16)(unsafe.Add(b, uint32(d)+6)) = uint16(H)
	goto x
c:
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = r
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = cR
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = r
	Fn9052(m, a+1712, a+648, a+632, a+616)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
l:
	Fn10017(m, 42, 97192)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ai = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ai
	Fn10157(m, a+1536, a+488, 129848, 6281736)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	dR = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = dR
	ak = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ak
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = cM
	Fn9870(m, a+1536, a+472, a+456, a+440)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	dS = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	o = cN
	D = dS
	goto D
A:
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = cB
	Fn8778(m, a+1320, a+744)
	b = m.M
	af = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	if 1 < uint64(af+-1) {
		goto J
	}
	aB = *(*float64)(unsafe.Add(b, uint32(a)+1320))
	aC = float64(0)
	if base.F64_gt(aB, aC)|base.F64_lt(aB, aC) == 1 {
		goto o
	}
	goto c
C:
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = q
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = q
	Fn8724(m, a+1712, a+536, a+520, a+504)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
o:
	ag = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = ag
	Fn10157(m, a+1536, a+712, 129848, 5228664)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = x
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = cH
	Fn9870(m, a+1712, a+696, a+680, a+664)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
J:
	if af == 0 {
		goto c
	}
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = cD
	bd = Fn10003(m, a+728)
	b = m.M
	if bd == 0 {
		goto c
	}
	goto o
p:
	du = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = dv
	goto n
d:
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = t
	do = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = dr
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = t
	Fn9106(m, a+1536, a+328, a+312, a+296)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = dt
	goto p
m:
	Fn10017(m, 42, 97192)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aq = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aq
	Fn10157(m, a+1536, a+168, 97256, 6281808)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	dU = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = dU
	as = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = as
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = dl
	Fn9870(m, a+1536, a+152, a+136, a+120)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = dn
	goto n
F:
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = c8
	Fn8778(m, a+1272, a+424)
	b = m.M
	an = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	if 1 < uint64(an+-1) {
		goto K
	}
	aD = *(*float64)(unsafe.Add(b, uint32(a)+1272))
	aE = float64(0)
	if base.F64_gt(aD, aE)|base.F64_lt(aD, aE) == 1 {
		goto e
	}
	goto d
H:
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = s
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c2
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = s
	Fn8733(m, a+1536, a+216, a+200, a+184)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = c4
	goto I
e:
	ao = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ao
	Fn10157(m, a+1536, a+392, 97256, 5228952)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = B
	db = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = de
	Fn9870(m, a+1536, a+376, a+360, a+344)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = dg
	goto p
K:
	if an == 0 {
		goto d
	}
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = da
	bp = Fn10003(m, a+408)
	b = m.M
	if bp == 0 {
		goto d
	}
	goto e
	goto e
}
func Fn6798(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ax, b, ay, az, aA, aB, Y, s, aC, aD, aE, aF, Z, t, aG, aH int32
	var aI, aJ, aa, u, aK, aL, aM, aN, ab, v, aO, aP, aQ, aR, ac, w int32
	var aS, aT, aU, aV, ad, x, aW, aX, e, aY, aZ, a0, a1, ae, y, a2 int32
	var a3, f, a4, a5, a6, a7, af, z, a8, a9, g int32
	var d, ba, bb, bc, bd, ag, ah, be, bf, bg, bh, bi, bj, bk, bl, bm int64
	var bn, A, bo, bp, B, bq, br, bs, bt, bu, bv, bw, bx, by, bz, C int64
	var bA, bB, D, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, E, bM, bN int64
	var F, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, G, bY, bZ, ai, b0 int64
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, H, aj, cd, ce int64
	var cf, cg, ch, ci, cj, ck, cl, cm, I, cn, q, co, cp, cq, h, cr int64
	var cs, J, ct, cu, cv, i, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF int64
	var K, L, cG, cH, cI, j, cJ, cK, N, cL, cM, cN, k, cO, cP, cQ int64
	var cR, cS, cT, cU, cV int64
	var ak, al, am, O, P, Q, an, R, S, ao, T, U, ap, V, aq, ar float64
	var cW, W, as, X, cX, cY, l, at, cZ, n, c, r, au, c0, o, av float64
	var aw, c1, p float64
	ax = m.G0
	b = ax - 2992
	m.G0 = b
	if 33030144 <= uint32(b+912) {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ay-(b+912)) < 131073 {
		goto l
	}
	Fn8678(m, b+912)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
l:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bb
	Fn10157(m, b+848, b+816, 368, 4384320)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bd
	ak = *(*float64)(unsafe.Add(a, uint32(b)+848))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+856))
	Fn10157(m, b+832, b+800, 368, 4384392)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+840))
	al = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if ag != 1 {
		goto q
	}
	am = float64(0)
	if ah != 1 {
		c = am
		goto c
	}
	if base.F64_eq(ak, al) != 0 {
		goto d
	}
	c = am
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	r = float64(0)
	if base.F64_gt(c, r)|base.F64_lt(c, r) != 1 {
		goto r
	}
	cE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cF
	Fn10157(m, b+2976, b+112, 182856, 4385472)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = K
	au = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = au
	L = 0
	if base.B2i32(K == L) == 0 {
		goto s
	}
	o = r
	j = 0
m:
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cK
	Fn10157(m, b+2976, b+80, 182856, 4385616)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = N
	av = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = av
	aw = float64(0)
	if N == 0 {
		k = L
		p = aw
		goto n
	}
	if N != 7 {
		goto t
	}
	if base.I32_trunc_sat_f64_u(av) == 0 {
		k = L
		p = aw
		goto n
	}
t:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cM
	Fn10157(m, b+2976, b+64, 457688, 4385688)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	k = cN
	p = c1
n:
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = j
	if j != 1 {
		goto u
	}
	g = base.B2i32(k == 1) & base.F64_eq(o, p)
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(g)
r:
	m.G0 = b + 2992
	return
a:
	return
b:
	c = float64(0)
	goto c
d:
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bn
	Fn10157(m, b+2976, b+720, 3152, 4384464)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	A = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bp
	Fn10157(m, b+2976, b+704, 3152, 4384536)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	B = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = Q
	if A != 1 {
		goto v
	}
	an = float64(0)
	if B != 1 {
		c = an
		goto c
	}
	if base.F64_eq(P, Q) != 0 {
		goto f
	}
	c = an
	goto c
q:
	Y = base.I32_wrap_i64(ah)
	s = base.I32_wrap_i64(ag)
	if s&-129 != 67 {
		goto w
	}
	if Y&-129 == 67 {
		goto x
	}
w:
	O = float64(0)
	if s != Y {
		c = O
		goto c
	}
	if s != 4 {
		goto y
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bh
	aC = Fn10146(m, b+784, b+768)
	a = m.M
	if aC == 0 {
		goto d
	}
	c = O
	goto c
y:
	if base.I32_trunc_sat_f64_u(ak) != base.I32_trunc_sat_f64_u(al) {
		c = O
		goto c
	}
	goto d
x:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bl
	aD = Fn10130(m, b+752, b+736)
	a = m.M
	if aD != 0 {
		goto d
	}
	goto b
f:
	by = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bz
	Fn10157(m, b+2976, b+624, 149184, 4384608)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	C = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bB
	Fn10157(m, b+2976, b+608, 149184, 4384680)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	D = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = S
	if C != 1 {
		goto z
	}
	ao = float64(0)
	if D != 1 {
		c = ao
		goto c
	}
	if base.F64_eq(R, S) != 0 {
		goto g
	}
	c = ao
	goto c
v:
	Z = base.I32_wrap_i64(B)
	t = base.I32_wrap_i64(A)
	if t&-129 != 67 {
		goto A
	}
	if Z&-129 == 67 {
		goto B
	}
A:
	if t != Z {
		goto b
	}
	if t != 4 {
		goto C
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bt
	aG = Fn10146(m, b+688, b+672)
	a = m.M
	if aG != 0 {
		goto b
	}
	goto f
B:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bx
	aH = Fn10130(m, b+656, b+640)
	a = m.M
	if aH == 0 {
		goto b
	}
	goto f
C:
	if base.I32_trunc_sat_f64_u(P) != base.I32_trunc_sat_f64_u(Q) {
		goto b
	}
	goto f
g:
	bK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bL
	Fn10157(m, b+2976, b+528, 504008, 4384752)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	E = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bN
	Fn10157(m, b+2976, b+512, 504008, 4384824)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	F = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = U
	if E != 1 {
		goto D
	}
	ap = float64(0)
	if F != 1 {
		c = ap
		goto c
	}
	if base.F64_eq(T, U) != 0 {
		goto h
	}
	c = ap
	goto c
z:
	aa = base.I32_wrap_i64(D)
	u = base.I32_wrap_i64(C)
	if u&-129 != 67 {
		goto E
	}
	if aa&-129 == 67 {
		goto F
	}
E:
	if u != aa {
		goto b
	}
	if u != 4 {
		goto G
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bF
	aK = Fn10146(m, b+592, b+576)
	a = m.M
	if aK != 0 {
		goto b
	}
	goto g
F:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bJ
	aL = Fn10130(m, b+560, b+544)
	a = m.M
	if aL == 0 {
		goto b
	}
	goto g
G:
	if base.I32_trunc_sat_f64_u(R) != base.I32_trunc_sat_f64_u(S) {
		goto b
	}
	goto g
h:
	bW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bX
	Fn10157(m, b+2976, b+432, 503584, 4384896)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	G = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bZ
	Fn10157(m, l0, b+416, 503584, 4384968)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = V
	ai = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aq = *(*float64)(unsafe.Add(a, uint32(l0)))
	if G != 1 {
		goto H
	}
	ar = float64(0)
	if ai != 1 {
		c = ar
		goto c
	}
	if base.F64_eq(V, aq) != 0 {
		goto i
	}
	c = ar
	goto c
D:
	ab = base.I32_wrap_i64(F)
	v = base.I32_wrap_i64(E)
	if v&-129 != 67 {
		goto I
	}
	if ab&-129 == 67 {
		goto J
	}
I:
	if v != ab {
		goto b
	}
	if v != 4 {
		goto K
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bR
	aO = Fn10146(m, b+496, b+480)
	a = m.M
	if aO != 0 {
		goto b
	}
	goto h
J:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bV
	aP = Fn10130(m, b+464, b+448)
	a = m.M
	if aP == 0 {
		goto b
	}
	goto h
K:
	if base.I32_trunc_sat_f64_u(T) != base.I32_trunc_sat_f64_u(U) {
		goto b
	}
	goto h
i:
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b9
	Fn10157(m, b+2976, b+336, 503600, 4385040)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ca
	*(*float64)(unsafe.Add(a, uint32(l0))) = cW
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cc
	Fn10157(m, b+2976, b+320, 503600, 4385112)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	H = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = W
	as = *(*float64)(unsafe.Add(a, uint32(l0)))
	aj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if aj != 1 {
		goto L
	}
	e = base.B2i32(H == 1) & base.F64_eq(as, W)
k:
	if e != 0 {
		goto M
	}
	c = base.F64_convert_i32_u(e)
	goto c
H:
	ac = base.I32_wrap_i64(ai)
	w = base.I32_wrap_i64(G)
	if w&-129 != 67 {
		goto N
	}
	if ac&-129 == 67 {
		goto O
	}
N:
	if w != ac {
		goto b
	}
	if w != 4 {
		goto P
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b3
	aS = Fn10146(m, b+400, b+384)
	a = m.M
	if aS != 0 {
		goto b
	}
	goto i
O:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b7
	aT = Fn10130(m, b+368, b+352)
	a = m.M
	if aT == 0 {
		goto b
	}
	goto i
P:
	if base.I32_trunc_sat_f64_u(V) != base.I32_trunc_sat_f64_u(aq) {
		goto b
	}
	goto i
L:
	ad = base.I32_wrap_i64(H)
	x = base.I32_wrap_i64(aj)
	if x&-129 != 67 {
		goto Q
	}
	if ad&-129 == 67 {
		cd = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = cd
		ce = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = ce
		cf = *(*int64)(unsafe.Add(a, uint32(b)+2976))
		*(*int64)(unsafe.Add(a, uint32(b)+256)) = cf
		cg = *(*int64)(unsafe.Add(a, uint32(b)+2984))
		*(*int64)(unsafe.Add(a, uint32(b)+264)) = cg
		aW = Fn10130(m, b+272, b+256)
		a = m.M
		e = aW
		goto k
	}
Q:
	if x != ad {
		goto b
	}
	if x == 4 {
		ch = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+312)) = ch
		ci = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(b)+304)) = ci
		cj = *(*int64)(unsafe.Add(a, uint32(b)+2976))
		*(*int64)(unsafe.Add(a, uint32(b)+288)) = cj
		ck = *(*int64)(unsafe.Add(a, uint32(b)+2984))
		*(*int64)(unsafe.Add(a, uint32(b)+296)) = ck
		aX = Fn10146(m, b+304, b+288)
		a = m.M
		e = base.B2i32(aX == 0)
		goto k
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(as) == base.I32_trunc_sat_f64_u(W))
	goto k
M:
	cl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cm
	Fn10157(m, b+2976, b+240, 182856, 4385184)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cn
	X = float64(0)
	q = 0
	if I == q {
		h = q
		l = X
		goto o
	}
	if I != 7 {
		goto R
	}
	cX = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(cX) == 0 {
		h = 0
		l = float64(0)
		goto o
	}
R:
	co = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cp
	Fn10157(m, b+2976, b+224, 503728, 4385256)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	cY = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	h = cq
	l = cY
o:
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cs
	Fn10157(m, b+2976, b+208, 182856, 4385328)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = J
	at = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = at
	if J == 0 {
		n = X
		i = q
		goto p
	}
	if J != 7 {
		goto S
	}
	if base.I32_trunc_sat_f64_u(at) == 0 {
		n = X
		i = q
		goto p
	}
S:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cu
	Fn10157(m, b+2976, b+192, 503728, 4385400)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	n = cZ
	i = cv
p:
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = h
	if h != 1 {
		goto T
	}
	f = base.B2i32(i == 1) & base.F64_eq(l, n)
j:
	c = base.F64_convert_i32_s(f)
	goto c
T:
	ae = base.I32_wrap_i64(i)
	y = base.I32_wrap_i64(h)
	if y&-129 != 67 {
		goto U
	}
	if ae&-129 == 67 {
		cw = *(*int64)(unsafe.Add(a, uint32(b)+2968))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = cw
		cx = *(*int64)(unsafe.Add(a, uint32(b)+2960))
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = cx
		cy = *(*int64)(unsafe.Add(a, uint32(b)+2976))
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = cy
		cz = *(*int64)(unsafe.Add(a, uint32(b)+2984))
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = cz
		a2 = Fn10130(m, b+144, b+128)
		a = m.M
		f = a2
		goto j
	}
U:
	if y != ae {
		f = 0
		goto j
	}
	if y == 4 {
		cA = *(*int64)(unsafe.Add(a, uint32(b)+2968))
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = cA
		cB = *(*int64)(unsafe.Add(a, uint32(b)+2960))
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = cB
		cC = *(*int64)(unsafe.Add(a, uint32(b)+2976))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = cC
		cD = *(*int64)(unsafe.Add(a, uint32(b)+2984))
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = cD
		a3 = Fn10146(m, b+176, b+160)
		a = m.M
		f = base.B2i32(a3 == 0)
		goto j
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(l) == base.I32_trunc_sat_f64_u(n))
	goto j
s:
	if K != 7 {
		goto V
	}
	if base.I32_trunc_sat_f64_u(au) == 0 {
		o = r
		j = 0
		goto m
	}
V:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cH
	Fn10157(m, b+2976, b+96, 457688, 4385544)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	o = c0
	j = cI
	goto m
u:
	af = base.I32_wrap_i64(k)
	z = base.I32_wrap_i64(j)
	if z&-129 != 67 {
		goto W
	}
	if af&-129 == 67 {
		cO = *(*int64)(unsafe.Add(a, uint32(b)+2968))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = cO
		cP = *(*int64)(unsafe.Add(a, uint32(b)+2960))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = cP
		cQ = *(*int64)(unsafe.Add(a, uint32(b)+2976))
		*(*int64)(unsafe.Add(a, uint32(b))) = cQ
		cR = *(*int64)(unsafe.Add(a, uint32(b)+2984))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = cR
		a8 = Fn10130(m, b+16, b)
		a = m.M
		g = a8
		goto e
	}
W:
	if z != af {
		g = 0
		goto e
	}
	if z == 4 {
		cS = *(*int64)(unsafe.Add(a, uint32(b)+2968))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = cS
		cT = *(*int64)(unsafe.Add(a, uint32(b)+2960))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = cT
		cU = *(*int64)(unsafe.Add(a, uint32(b)+2976))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = cU
		cV = *(*int64)(unsafe.Add(a, uint32(b)+2984))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = cV
		a9 = Fn10146(m, b+48, b+32)
		a = m.M
		g = base.B2i32(a9 == 0)
		goto e
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(o) == base.I32_trunc_sat_f64_u(p))
	goto e
}
func Fn7436(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aQ, b, aR, aS, aT, f, d, aU, J, v, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, K, w, a6, a7, a8, a9, ba, L, bb, bc, bd int32
	var be, bf, bg, bh, N, O, bi, bj, bk, bl, P, bm, bn, Q, R, x int32
	var k, bo, bp, bq, br, i, S, bs, l, y, bt, bu, z, bv, bw, A int32
	var T, g, bx, U, by, bz, bA, bB, bC, bD, V, W, h, bE, X, bF int32
	var bG, Y, e, bH, bI, Z, bJ, bK, bL, bM, bN int32
	var c, bO, bP, bQ, bR, aa, bS, ab, ac, bT, bU, bV, bW, bX, bY, bZ int64
	var b0, ad, b1, b2, b3, b4, b5, b6, b7, ae, b8, b9, ca, cb, af, ag int64
	var cc, cd, ce, cf, B, cg, ch, ci, cj, C, ck, cl, cm, cn, co, cp int64
	var cq, cr, cs, ah, ai, ct, cu, cv, cw, cx, D, cy, cz, cA, cB, cC int64
	var cD, aj, cE, cF, cG, cH, cI, cJ, ak, al, cK, cL, cM, cN, cO, cP int64
	var am, an, cQ, ao, ap, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int64
	var c2, c3, c4, c5, c6, c7, c8, c9, da, aq, ar, n, db, dc, dd, de int64
	var df, as, dg, dh, di, o, at, dj, au, av, aw, j, p, dk, dl, dm int64
	var dn, ax, do, dp, dq, dr, ds, dt, du, dv, dw, q, dx, dy, ay, az int64
	var E, r, aA, dz, dA, dB, dC, dD, aB, dE, dF, dG, dH, dI, dJ, dK int64
	var dL, dM, dN, dO, aC, aD, dP, dQ, aE int64
	var dR, aF, aG, s, dS, aH, aI, F, aJ, dT, dU, aK, aL, dV, dW, dX float64
	var aM, G, dY, aN, t, H, dZ, d0, I, aO, u, aP, d1, d2 float64
	aQ = m.G0
	b = aQ - 3584
	m.G0 = b
	if 33030144 <= uint32(b+1520) {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aR-(b+1520)) < 131073 {
		goto j
	}
	Fn8678(m, b+1520)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
j:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = c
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
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bP
	Fn10157(m, b+1504, b+928, 214592, 5400816)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bR
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	d = f + l1
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	dR = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aa
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bS
	Fn10157(m, b+1456, b+912, 214592, 5400888)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	aG = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	if ac != 1 {
		goto o
	}
	if ab != 1 {
		goto b
	}
	if base.F64_ne(aF, aG) != 0 {
		goto b
	}
c:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
	m.G0 = b + 3584
	return
a:
	return
b:
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 37
	s = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = s
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	dS = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ad
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b1
	Fn10157(m, b+1408, b+832, 705696, 5400960)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b3
	Fn10157(m, b+1392, b+816, 214592, 5401032)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b7
	Fn9886(m, b+1136, b+800, b+784)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if 1 < uint64(ae+-1) {
		goto p
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) != 1 {
		goto g
	}
	goto c
o:
	J = base.I32_wrap_i64(ab)
	v = base.I32_wrap_i64(ac)
	if v&-129 != 67 {
		goto q
	}
	if J&-129 == 67 {
		goto r
	}
q:
	if v != J {
		goto b
	}
	if v != 4 {
		goto s
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bW
	aV = Fn10146(m, b+896, b+880)
	a = m.M
	if aV != 0 {
		goto b
	}
	goto c
r:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b0
	aW = Fn10130(m, b+864, b+848)
	a = m.M
	if aW != 0 {
		goto c
	}
	goto b
s:
	if base.I32_trunc_sat_f64_u(aF) != base.I32_trunc_sat_f64_u(aG) {
		goto b
	}
	goto c
g:
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cb
	Fn10157(m, b+3568, b+752, 268120, 5401104)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = af
	Fn10157(m, b+1488, b+736, 433024, 5401176)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cf
	Fn9881(m, b+3568, b+720, b+704)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	B = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ch
	Fn10157(m, b+1472, b+688, 268120, 5401248)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cj
	Fn10157(m, b+3568, b+672, 317016, 5401320)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = C
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = F
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	if B != 1 {
		goto t
	}
	if C != 1 {
		goto d
	}
	if base.F64_ne(F, aJ) != 0 {
		goto d
	}
e:
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dO
	Fn10157(m, b+3568, b+32, 211104, 5402256)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	dP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dQ
	Fn9881(m, b+3568, b+16, b)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto c
p:
	if ae == 0 {
		goto g
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b9
	a0 = Fn10003(m, b+768)
	a = m.M
	if a0 != 0 {
		goto c
	}
	goto g
d:
	ah = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = s
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ai
	dT = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = dT
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cv
	Fn7432(m, b+1376, a8, b+592, b+576)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cx
	Fn7435(m, b+1360, b+560)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	dU = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	L = base.I32_trunc_sat_f64_u(dU)
	D = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if base.I32_wrap_i64(D) != 7 {
		goto u
	}
	if L == 0 {
		goto h
	}
u:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cz
	Fn10157(m, b+1440, b+544, 104176, 5401392)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cD
	Fn9881(m, b+1120, b+528, b+512)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if 1 < uint64(aj+-1) {
		goto v
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) == 1 {
		goto k
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = 4694053320682110976
w:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cN
	bg = Fn10129(m, b+448, 637464, 9)
	a = m.M
	if bg != 0 {
		goto x
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cP
	bh = Fn10129(m, b+432, 682288, 4)
	a = m.M
	if bh == 0 {
		goto e
	}
x:
	am = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = am
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(N)
	O = f + N
	an = int64(*(*uint8)(unsafe.Add(a, uint32(O)+1120)))
	dV = *(*float64)(unsafe.Add(a, uint32(O)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = an
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cQ
	Fn10157(m, b+3568, b+416, 605456, 5401608)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ao
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if cR&4294967167 != 67 {
		goto y
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = cT
z:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cZ
	Fn9919(m, b+1296, b+384)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if c0&4294967167 != 67 {
		goto A
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = c2
B:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c6
	dW = *(*float64)(unsafe.Add(a, uint32(d)+56))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = base.I64_extend_i32_u(P)
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = dW
	if P&127 != 67 {
		goto C
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c8
D:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ar
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = 4694309919208243200
	db = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = 4694310125366673408
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = 4694310400244580352
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = 4694310675122487296
	Fn10143(m, b+3568, 7, b+992)
	a = m.M
	df = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	dX = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	bn = 2
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[45]))))
	x = Q * 12
	k = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[46])))
	bo = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[47])))
	if uint32(bo) <= uint32(k) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[46]))) = k + R
	bp = *(*int32)(unsafe.Add(a, _consts[48]))
	bq = 72
	*(*uint8)(unsafe.Add(a, uint32(bp+int32(uint32(k)>>4)))) = uint8(bq)
	i = k
F:
	S = 0
	bs = *(*int32)(unsafe.Add(a, _consts[2]))
	l = bs + i
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	if y == 0 {
		goto i
	}
	aM = *(*float64)(unsafe.Add(a, uint32(d)+72))
	if y != 7 {
		goto G
	}
	if base.I32_trunc_sat_f64_u(aM) == 0 {
		goto i
	}
G:
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = aM
	as = base.I64_extend_i32_u(y)
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = as
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dg
	Fn10157(m, b+1232, b+336, 214592, 5401680)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = di
	Fn10157(m, b+1216, b+320, 128032, 5401752)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if o == 0 {
		goto i
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	z = base.I32_trunc_sat_f64_u(G)
	if o != 7 {
		j = o
		t = G
		A = z
		goto l
	}
	if z != 0 {
		j = o
		t = G
		A = z
		goto l
	}
i:
	at = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	dY = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = at
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dj
	Fn10157(m, b+3568, b+304, 214592, 5401824)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = au
	Fn10157(m, b+3568, b+288, 128032, 5401896)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	if aw == 0 {
		goto H
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	j = aw
	t = aN
	A = base.I32_trunc_sat_f64_u(aN)
l:
	if j != 7 {
		p = j
		H = t
		goto m
	}
	if A != 0 {
		p = j
		H = t
		goto m
	}
H:
	p = 7
	H = float64(0)
m:
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = p
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dk
	T = 3
	Fn9120(m, b+3568, T)
	a = m.M
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dm
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	g = f + base.I32_trunc_sat_f64_u(dZ)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4694311293597777920
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4688354277037441024
	bx = 50115
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(bx)
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = d0
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(dn)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(T)
	U = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	if U != 0 {
		goto I
	}
	by = Fn10115(m, 706008)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(by)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ax
	do = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dq
	Fn9394(m, b+3568, b+272, 2465664, b+256)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
J:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ds
	Fn10112(m, i, 0, b+240)
	a = m.M
	if D == 0 {
		goto f
	}
	if D != 7 {
		goto K
	}
	if L == 0 {
		goto f
	}
K:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = du
	Fn10157(m, b+1200, b+224, 214592, 5401968)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dw
	Fn10157(m, b+1184, b+208, 128032, 5402040)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if q == 0 {
		goto f
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	if q != 7 {
		goto L
	}
	if base.I32_trunc_sat_f64_u(I) == 0 {
		goto f
	}
L:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = I
	r = q
	u = I
M:
	if r != 7 {
		goto N
	}
	if base.I32_trunc_sat_f64_u(u) == 0 {
		goto n
	}
N:
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = r
	aP = u
	V = base.I32_wrap_i64(r)
O:
	W = 3
	Fn9120(m, b+1168, W)
	a = m.M
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	h = f + base.I32_trunc_sat_f64_u(d1)
	bE = 50115
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(bE)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4688354277037441024
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 4694312118231498752
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = aP
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(W)
	X = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50])))
	if X != 0 {
		goto P
	}
	bF = Fn10115(m, 706088)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(bF)
	aA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aA
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dB
	Fn9394(m, b+3568, b+160, 2465736, b+144)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
Q:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dD
	Fn10112(m, i, 1, b+128)
	a = m.M
	Y = 4
	Fn9120(m, b+1152, Y)
	a = m.M
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	e = f + base.I32_trunc_sat_f64_u(d2)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(df)
	bH = 50115
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(bH)
	bI = 72
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(bI)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4694309438171906048
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4694309300732952576
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = dX
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = base.F64_convert_i32_u(i)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
	if Z != 0 {
		goto R
	}
	bJ = Fn10115(m, 706128)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(bJ)
	aB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dG
	Fn9394(m, b+3568, b+112, 2465808, b+96)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
S:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dM
	Fn9870(m, b+3568, b+80, b+64, b+48)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto e
t:
	K = base.I32_wrap_i64(C)
	w = base.I32_wrap_i64(B)
	if w&-129 != 67 {
		goto T
	}
	if K&-129 == 67 {
		goto U
	}
T:
	if w != K {
		goto d
	}
	if w != 4 {
		goto V
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = co
	a6 = Fn10146(m, b+656, b+640)
	a = m.M
	if a6 != 0 {
		goto d
	}
	goto e
U:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cs
	a7 = Fn10130(m, b+624, b+608)
	a = m.M
	if a7 != 0 {
		goto e
	}
	goto d
V:
	if base.I32_trunc_sat_f64_u(F) != base.I32_trunc_sat_f64_u(aJ) {
		goto d
	}
	goto e
k:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cH
	Fn10157(m, b+1424, b+480, 214592, 5401464)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cJ
	Fn10157(m, b+3568, b+464, 368, 5401536)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ak
	goto w
v:
	if aj == 0 {
		goto h
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cF
	bd = Fn10003(m, b+496)
	a = m.M
	if bd == 0 {
		goto h
	}
	goto k
y:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cV
	Fn9072(m, b+3568, b+400)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto z
A:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c4
	Fn9072(m, b+3568, b+368)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto B
C:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = da
	Fn9072(m, b+1104, b+352)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto D
E:
	br = Fn10019(m, R, 72)
	a = m.M
	i = br
	goto F
I:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(U)
	goto J
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = 0
	aP = float64(0)
	V = 7
	goto O
f:
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dy
	Fn10157(m, b+3568, b+192, 214592, 5402112)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ay
	Fn10157(m, b+3568, b+176, 128032, 5402184)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = E
	aO = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = aO
	if E == 0 {
		goto n
	}
	r = E
	u = aO
	goto M
P:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(X)
	goto Q
R:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(Z)
	goto S
}
func Fn7762(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a6, a, a7, a8, a9, ba, f, g, bb, bc, bd, be, bf, S, h, T int32
	var E, bg, bh, bi, U, bj, bk, bl, bm, bn, bo, bp, V, bq, br, bs int32
	var bt, bu, W, i, F, G, bv, bw, bx, X, by, bz, bA, bB, H, bC int32
	var bD, bE, Y, bF, I, J, Z, bG, bH, p, bI, aa, bJ, bK, q, bL int32
	var ab, bM, bN, r, bO, ac, bP, bQ, s, bR, ad, bS, bT, bU, t, bV int32
	var ae int32
	var d, u, af, bW, bX, bY, bZ, b0, b1, b2, K, b3, b4, b5, b6, b7 int64
	var j, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm int64
	var cn, ag, ah, co, ai, cp, cq, cr, aj, v, ak, al, am, cs, ct, an int64
	var cu, cv, cw, cx, cy, L, cz, cA, cB, cC, cD, k, cE, cF, cG, cH int64
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int64
	var cY, cZ, N, c0, ao, ap, c1, c2, c3, c4, c5, c6, aq, ar, c7, as int64
	var c8, c9, da, db, dc, dd, de, at, w, au, av, aw, ax, df, dg, dh int64
	var di, ay, az, x, aA, aB, aC, aD, aE, dj, dk, dl, dm, aF, aG, y int64
	var aH, aI, aJ, aK, aL, dn, do, dp, dq, l, dr, ds, aM, aN, dt, du int64
	var dv, dw, aO, aP, dx, dy, dz, dA, dB, aQ, o, aR, dC, dD, dE, dF int64
	var dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, z, dQ, dR, O, dS, A int64
	var aS, B, e, dT, dU, P, dV, dW, aT, aU, aV, aW, c, dX, dY, Q float64
	var dZ, d0, d1, d2, d3, aX, aY, aZ, a0, n, a1, d4, C, d5, d6, a2 float64
	var a3, a4, a5, R, D float64
	_, _ = bb, bq
	a6 = m.G0
	a = a6 - 3424
	m.G0 = a
	if 33030144 <= uint32(a+1360) {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(a7-(a+1360)) < 131073 {
		goto j
	}
	Fn8678(m, a+1360)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
j:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = d
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = u
	af = 4686003108860395520
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = d
	Fn9329(m, a+1328, a+912, a+896)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bZ
	Fn9888(m, a+1344, a+880, a+864)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[2]))
	g = *(*int32)(unsafe.Add(b, uint32(a)+1352))
	bb = base.B2i32(g != 72)
	aS = float64(0)
	B = aS
	e = aS
w:
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1328)) = e
	if g != 72 {
		goto x
	}
	dT = *(*float64)(unsafe.Add(b, uint32(a)+1344))
	bc = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(dT))))
	P = base.F64_convert_i32_u(bc)
	K = 1
y:
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = K
	*(*float64)(unsafe.Add(b, uint32(a)+3408)) = P
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	if b3 != 1 {
		goto k
	}
	if K != 1 {
		goto k
	}
	dV = *(*float64)(unsafe.Add(b, uint32(a)+1328))
	if base.F64_lt(dV, P) != 0 {
		goto l
	}
z:
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = 0
	bq = base.B2i32(g != 72)
	c = float64(0)
A:
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1328)) = c
	if g != 72 {
		goto B
	}
	dX = *(*float64)(unsafe.Add(b, uint32(a)+1344))
	br = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(dX))))
	Q = base.F64_convert_i32_u(br)
	L = 1
C:
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = L
	*(*float64)(unsafe.Add(b, uint32(a)+3408)) = Q
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	if cz != 1 {
		goto m
	}
	if L != 1 {
		goto m
	}
	dZ = *(*float64)(unsafe.Add(b, uint32(a)+1328))
	if base.F64_lt(dZ, Q) != 0 {
		goto n
	}
D:
	z = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	if base.I32_wrap_i64(z) != 72 {
		goto E
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = 1
	d6 = *(*float64)(unsafe.Add(b, uint32(a)+1264))
	bT = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(d6))))
	a2 = base.F64_convert_i32_u(bT)
	*(*float64)(unsafe.Add(b, uint32(a)+1328)) = a2
	a4 = a2
F:
	a5 = float64(0)
	if base.F64_ne(a4, a5) != 0 {
		goto b
	}
	D = a5
	A = 7
c:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = A
	*(*float64)(unsafe.Add(b, uint32(l0))) = D
	m.G0 = a + 3424
	return
a:
	return
x:
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = b1
	Fn9872(m, a+3408, a+848)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	dU = *(*float64)(unsafe.Add(b, uint32(a)+3408))
	P = dU
	K = b2
	goto y
l:
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = e
	if g != 72 {
		goto G
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto o
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto o
	}
	h = base.I32_trunc_sat_f64_u(e)
H:
	if 2147483646 < uint32(h) {
		goto p
	}
	if base.F64_ne(e, base.F64_convert_i32_u(h)) != 0 {
		goto p
	}
	dW = *(*float64)(unsafe.Add(b, uint32(a)+1344))
	T = base.I32_trunc_sat_f64_u(dW)
	E = f + T
	bg = *(*int32)(unsafe.Add(b, uint32(E)))
	if uint32(bg) <= uint32(h) {
		goto d
	}
	bh = *(*int32)(unsafe.Add(b, uint32(E)+8))
	if uint32(bh) <= uint32(h) {
		goto d
	}
	bi = *(*int32)(unsafe.Add(b, uint32(E)+4))
	j = *(*int64)(unsafe.Add(b, uint32(f+bi+h<<3)))
	if j == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(j) {
		goto I
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = j
e:
	ah = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = ah
	co = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = co
	if base.I32_wrap_i64(ah) != 0 {
		goto J
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1184)) = base.F64_convert_i32_u(T)
	ai = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ai
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = cp
	Fn9424(m, a+1280, a+80, h)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
J:
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = cr
f:
	aj = 4686003658616209408
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = aj
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = v
	ak = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = v
	Fn9329(m, a+3408, a+64, a+48)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = am
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = al
	Fn9906(m, a+1136, a+32, a+16)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	if 1 < uint64(an+-1) {
		goto K
	}
	aT = *(*float64)(unsafe.Add(b, uint32(a)+1136))
	aU = float64(0)
	V = base.F64_gt(aT, aU) | base.F64_lt(aT, aU) ^ 1
L:
	if V != 0 {
		goto M
	}
	aV = e
N:
	aW = aV
O:
	B = aW
	e = base.F64_add(e, float64(1))
	goto w
k:
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = b7
	be = Fn10149(m, a+832, a+816)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != -1 {
		goto z
	}
	goto l
d:
	ag = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = ag
	goto e
G:
	if g&-129 != 67 {
		goto P
	}
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cf
	Fn9060(m, a+3408, a+144, a+128)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = ch
	goto f
o:
	if base.F64_gt(e, float64(0)) != 0 {
		goto Q
	}
	S = 0
R:
	h = S
	goto H
Q:
	S = -1
	goto R
p:
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cb
	Fn9878(m, a+1296, a+112, a+96)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto f
I:
	if j&4398046511104 != 0 {
		U = a + 3408
		*(*int64)(unsafe.Add(b, uint32(U)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3408)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto e
P:
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = cl
	Fn9878(m, a+3408, a+176, a+160)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = cn
	goto f
K:
	if an == 0 {
		aW = B
		goto O
	}
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a))) = cv
	bp = Fn10003(m, a)
	b = m.M
	V = base.B2i32(bp == 0)
	goto L
M:
	aV = B
	goto N
B:
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = cx
	Fn9872(m, a+3408, a+800)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	dY = *(*float64)(unsafe.Add(b, uint32(a)+3408))
	Q = dY
	L = cy
	goto C
n:
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = c
	if g != 72 {
		goto S
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto q
	}
	i = base.I32_trunc_sat_f64_u(c)
T:
	if 2147483646 < uint32(i) {
		goto r
	}
	if base.F64_ne(c, base.F64_convert_i32_u(i)) != 0 {
		goto r
	}
	d0 = *(*float64)(unsafe.Add(b, uint32(a)+1344))
	F = base.I32_trunc_sat_f64_u(d0)
	G = f + F
	bv = *(*int32)(unsafe.Add(b, uint32(G)))
	if uint32(bv) <= uint32(i) {
		goto g
	}
	bw = *(*int32)(unsafe.Add(b, uint32(G)+8))
	if uint32(bw) <= uint32(i) {
		goto g
	}
	bx = *(*int32)(unsafe.Add(b, uint32(G)+4))
	k = *(*int64)(unsafe.Add(b, uint32(f+bx+i<<3)))
	if k == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(k) {
		goto U
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = k
h:
	ar = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = ar
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = c7
	if base.I32_wrap_i64(ar) != 0 {
		goto V
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = base.F64_convert_i32_u(F)
	as = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = as
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = c8
	Fn9424(m, a+3408, a+576, i)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = da
V:
	db = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = dc
	Y = F
W:
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = de
	at = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = at
	bF = *(*int32)(unsafe.Add(b, uint32(f+Y)))
	*(*float64)(unsafe.Add(b, uint32(a)+1296)) = base.F64_convert_i32_u(bF)
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = c
	I = a + 1296
	J = base.F64_eq(c, float64(0))
s:
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = 1
	d3 = *(*float64)(unsafe.Add(b, uint32(I)))
	aX = base.F64_add(d3, float64(-1))
	*(*float64)(unsafe.Add(b, uint32(a)+1280)) = aX
	aY = aX
	Z = J
X:
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = w
	au = 4686004483249930240
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = w
	av = 4686004208372023296
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = w
	Fn9329(m, a+1312, a+560, a+544)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = aw
	ax = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aw
	df = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = di
	Fn9898(m, a+1232, a+528, a+512, a+496)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if Z != 0 {
		goto Y
	}
	aZ = *(*float64)(unsafe.Add(b, uint32(a)+1232))
	ay = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	if ay&-129 != 67 {
		goto Z
	}
	p = -32
aa:
	bI = *(*int32)(unsafe.Add(b, uint32(p)+uint32(_consts[52])))
	if bI != base.I32_trunc_sat_f64_u(aZ) {
		goto ab
	}
	*(*int32)(unsafe.Add(b, uint32(p)+uint32(_consts[53]))) = 0
ab:
	aa = p + 4
	if aa != 0 {
		p = aa
		goto aa
	}
Z:
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = ay
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = aZ
	az = 4693451612943810560
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = az
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = x
	aA = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = x
	Fn9329(m, a+3408, a+480, a+464)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = aC
	aD = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = aD
	aE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aE
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = dk
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aB
	Fn9898(m, a+3408, a+448, a+432, a+416)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = dm
Y:
	if base.F64_eq(c, aY) != 0 {
		goto ac
	}
	a0 = *(*float64)(unsafe.Add(b, uint32(a)+1232))
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	if aF&-129 != 67 {
		goto ad
	}
	q = -32
ae:
	bL = *(*int32)(unsafe.Add(b, uint32(q)+uint32(_consts[52])))
	if bL != base.I32_trunc_sat_f64_u(a0) {
		goto af
	}
	*(*int32)(unsafe.Add(b, uint32(q)+uint32(_consts[53]))) = 0
af:
	ab = q + 4
	if ab != 0 {
		q = ab
		goto ae
	}
ad:
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = aF
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = a0
	aG = 4693451750382764032
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = aG
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = y
	aH = 0
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = y
	Fn9329(m, a+3408, a+400, a+384)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = aJ
	aK = 0
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = aK
	aL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aL
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = do
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aI
	Fn9898(m, a+3408, a+368, a+352, a+336)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = dq
ac:
	n = *(*float64)(unsafe.Add(b, uint32(a)+1232))
	l = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	if l&-129 != 67 {
		goto ag
	}
	r = -32
ah:
	bO = *(*int32)(unsafe.Add(b, uint32(r)+uint32(_consts[52])))
	if bO != base.I32_trunc_sat_f64_u(n) {
		goto ai
	}
	*(*int32)(unsafe.Add(b, uint32(r)+uint32(_consts[53]))) = 0
ai:
	ac = r + 4
	if ac != 0 {
		r = ac
		goto ah
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = l
	*(*float64)(unsafe.Add(b, uint32(a)+3408)) = n
aj:
	dr = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ds
	bP = Fn10003(m, a+320)
	b = m.M
	if bP == 0 {
		goto i
	}
ak:
	if base.F64_eq(c, B) != 0 {
		C = n
		o = l
		goto al
	}
	if l&4294967167 != 67 {
		goto am
	}
	aM = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = aM
	aN = 195
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = aN
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = du
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aN
	Fn10122(m, a+3408, a+272, a+256)
	b = m.M
	dv = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = dw
an:
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = dB
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = aQ
	d4 = *(*float64)(unsafe.Add(b, uint32(a)+1232))
	C = d4
	o = aQ
al:
	if o&-129 != 67 {
		goto ao
	}
	s = -32
ap:
	bR = *(*int32)(unsafe.Add(b, uint32(s)+uint32(_consts[52])))
	if bR != base.I32_trunc_sat_f64_u(C) {
		goto aq
	}
	*(*int32)(unsafe.Add(b, uint32(s)+uint32(_consts[53]))) = 0
aq:
	ad = s + 4
	if ad != 0 {
		s = ad
		goto ap
	}
ao:
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = C
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = o
	if o&4294967167 != 67 {
		goto t
	}
	if aR&4294967167 != 67 {
		goto t
	}
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = dF
	Fn10122(m, a+3408, a+240, a+224)
	b = m.M
	dG = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = dH
u:
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = dP
i:
	c = base.F64_add(c, float64(1))
	goto A
m:
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = cD
	bt = Fn10149(m, a+784, a+768)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt != -1 {
		goto D
	}
	goto n
g:
	aq = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = aq
	goto h
v:
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = cX
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = 1
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = cZ
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = c
	Fn9872(m, a+3408, a+672)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = N
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = c0
	H = base.F64_eq(c, float64(0))
	if base.I32_wrap_i64(N) != 4 {
		goto ar
	}
	ao = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = ao
	ap = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = ap
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = c2
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = ap
	Fn9070(m, a+3408, 1, a+640, a+624)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = c4
	d2 = *(*float64)(unsafe.Add(b, uint32(a)+1280))
	aY = d2
	Z = H
	goto X
as:
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = cT
	Fn9878(m, a+3408, a+736, a+720)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = cV
	goto v
r:
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = cN
	Fn9878(m, a+3408, a+608, a+592)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = cP
	d1 = *(*float64)(unsafe.Add(b, uint32(a)+1344))
	Y = base.I32_trunc_sat_f64_u(d1)
	goto W
S:
	if g&-129 != 67 {
		goto as
	}
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = cH
	Fn9060(m, a+3408, a+704, a+688)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = cJ
	goto v
q:
	if base.F64_gt(c, float64(0)) != 0 {
		goto at
	}
	W = 0
au:
	i = W
	goto T
at:
	W = -1
	goto au
U:
	if k&4398046511104 != 0 {
		X = a + 3408
		*(*int64)(unsafe.Add(b, uint32(X)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3408)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto h
ar:
	if N == 1 {
		I = a + 1296
		J = H
		goto s
	}
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = c6
	Fn9067(m, a+3408, a+656)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	I = a + 3408
	J = H
	goto s
ag:
	*(*float64)(unsafe.Add(b, uint32(a)+3408)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = l
	if 1 < uint64(l+-1) {
		goto av
	}
	a1 = float64(0)
	if base.F64_gt(n, a1)|base.F64_lt(n, a1) == 1 {
		goto ak
	}
	goto i
av:
	if l == 0 {
		goto i
	}
	goto aj
am:
	aO = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = aO
	aP = 195
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = aP
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = dy
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aP
	Fn9559(m, a+3408, a+304, a+288)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = dA
	goto an
t:
	if o != 1 {
		goto aw
	}
	if aR == 1 {
		*(*int64)(unsafe.Add(b, uint32(a)+1304)) = 1
		d5 = *(*float64)(unsafe.Add(b, uint32(a)+1264))
		*(*float64)(unsafe.Add(b, uint32(a)+1296)) = base.F64_add(C, d5)
		goto u
	}
aw:
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = dL
	Fn9559(m, a+3408, a+208, a+192)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = dN
	goto u
b:
	R = *(*float64)(unsafe.Add(b, uint32(a)+1264))
	if z&-129 != 67 {
		D = R
		A = z
		goto c
	}
	t = -32
ax:
	bV = *(*int32)(unsafe.Add(b, uint32(t)+uint32(_consts[52])))
	if bV != base.I32_trunc_sat_f64_u(R) {
		goto ay
	}
	*(*int32)(unsafe.Add(b, uint32(t)+uint32(_consts[53]))) = 0
ay:
	ae = t + 4
	if ae != 0 {
		t = ae
		goto ax
	}
	D = R
	A = z
	goto c
az:
	if base.I32_wrap_i64(O) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(a3) != 0 {
		goto b
	}
	D = float64(0)
	A = 7
	goto c
E:
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = dR
	Fn9872(m, a+3408, a+752)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = O
	dS = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = dS
	a3 = *(*float64)(unsafe.Add(b, uint32(a)+1328))
	if O != 1 {
		goto az
	}
	a4 = a3
	goto F
}
func Fn7875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bp, b, bq, br, bs, Y, bt, bu, bv, c, Z, k, bw, l, G, bx int32
	var aa, ab, ac, by, ad, bz, ae, n, bA, o, H, bB, af, ag, ah, bC int32
	var bD, p, bE, bF, bG, bH, bI, ai, f, aj, I, bJ, bK, bL, ak, bM int32
	var bN, bO, bP, bQ, al, q, bR, r, J, bS, am, an, ao, bT, bU, ap int32
	var s, bV, t, K, bW, aq, ar, as, bX, at, bY, bZ, b0, au, av, u int32
	var b1, v, L, b2, aw, ax, ay, b3, b4, b5, az, w, b6, x, N, b7 int32
	var aA, aB, aC, b8, b9, aD, y, ca, z, O, cb, aE, aF, aG, cc, aH int32
	var cd, ce, aI, i, cf, A, P, cg, aJ, aK, aL, aM, ch, aN, B, ci int32
	var C, Q, cj, aO, aP, aQ, ck, aR, cl, cm, cn int32
	var e, co, cp, aS, cq, aT, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int64
	var cB, cC, cD, R, aU, aV, cE, cF, cG, cH, cI, cJ, cK, aW, aX, cL int64
	var cM, cN, cO, cP, S, cQ, cR, cS, cT, cU, g, cV, cW, cX, cY, cZ int64
	var c0, c1, c2, c3, c4, c5, c6, c7, aY, T, c8, aZ, c9, da, a0, h int64
	var db, dc, dd, de, df, dg, a1, a2, dh, di, dj, dk, dl, dm, dn, U int64
	var D, a3, a4, do, dp, dq, dr, a5, a6, a7, ds, dt, du, dv, dw, dx int64
	var dy, dz, dA, dB, a8, a9, ba, bb, dC, dD, bc, dE, dF, dG, dH, dI int64
	var dJ, dK, dL, bd, be, E, bf, dM, dN, dO, dP, dQ, dR, dS, dT, dU int64
	var dV, V, F, bg, dW, dX, dY, dZ, d0, bh, d1, d2, d3, d4, d5, d6 int64
	var d7, d8, d9, ea, eb, W, bi, bj, ec, ed, ee, ef, eg, bk int64
	var eh, ei, ej, ek, el, d, em, en, X, eo, ep, eq, er, j, bl, es float64
	var et, eu, ev, ew, ex, bm, ey, ez, bn, bo, eA, eB, eC, eD, eE, eF float64
	var eG, eH float64
	_ = bE
	bp = m.G0
	b = bp - 3200
	m.G0 = b
	if 33030144 <= uint32(b+1136) {
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bq-(b+1136)) < 131073 {
		goto g
	}
	Fn8678(m, b+1136)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
g:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = e
	co = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cp
	Fn10157(m, b+1104, b+832, 130952, 3906096)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aS
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cq
	aT = aS & 4294967295
	if aT != 72 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 1
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	eh = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	bt = *(*int32)(unsafe.Add(a, uint32(Y+base.I32_trunc_sat_f64_u(eh))))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(bt)
	c = Y
y:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cy
	Z = 0
	ei = *(*float64)(unsafe.Add(a, uint32(l2)))
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cz == 7 {
		goto z
	}
	k = Z
A:
	if k == 0 {
		l = Z
		goto B
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bw
B:
	if l == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[54])))
	if int32(uint32(G)>>16) != l {
		goto h
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	aa = c + bx
	ab = G & 65535
	ac = ab << 3
	cA = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	R = cA
	ad = aa + ac + G&65528 + 8
C:
	ej = *(*float64)(unsafe.Add(a, uint32(ad)))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = R
	aU = 4636103972657037312
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aU
	aV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = R
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cF
	Fn9870(m, b+3184, b+784, b+768, b+752)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ae = 0
	ek = *(*float64)(unsafe.Add(a, uint32(l2)))
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cH == 7 {
		goto D
	}
	n = ae
E:
	if n == 0 {
		o = ae
		goto F
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bA
F:
	if o == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[55])))
	if int32(uint32(H)>>16) != o {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	af = c + bB
	ag = H & 65535
	ah = ag << 3
	cI = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = cI
	el = *(*float64)(unsafe.Add(a, uint32(af+ah+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = el
G:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aW
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cM
	Fn9881(m, b+1056, b+720, b+704)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	p = base.I32_wrap_i64(aT)
	bE = base.B2i32(p != 72)
	d = float64(0)
H:
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = d
	if p != 72 {
		goto I
	}
	em = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	bF = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(em))))
	S = 1
	X = base.F64_convert_i32_u(bF)
J:
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = X
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if cQ != 1 {
		goto j
	}
	if S != 1 {
		goto j
	}
	eo = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	if base.F64_lt(eo, X) != 0 {
		goto k
	}
K:
	ce = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ce == 0 {
		goto L
	}
	aI = 0
	eE = *(*float64)(unsafe.Add(a, uint32(l2)))
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d0 == 7 {
		goto M
	}
	i = aI
N:
	if i == 0 {
		A = aI
		goto O
	}
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	A = cf
O:
	if A == 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[56])))
	if int32(uint32(P)>>16) != A {
		goto l
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	cg = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	aJ = c + cg
	aK = P & 65535
	aL = 3
	aM = aK << (uint(aL) % 32)
	eF = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	*(*float64)(unsafe.Add(a, uint32(aJ+aM+P&65528)+8)) = eF
	*(*uint8)(unsafe.Add(a, uint32(aJ+aK+aM&524224))) = uint8(bh)
	if uint32(base.I32_wrap_i64(bh)) < uint32(aL) {
		goto m
	}
	Fn10056(m, i)
	a = m.M
m:
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d6
	aN = 0
	eG = *(*float64)(unsafe.Add(a, uint32(l2)))
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d7 == 7 {
		goto P
	}
	B = aN
Q:
	if B == 0 {
		C = aN
		goto R
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = ci
R:
	if C == 0 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[57])))
	if int32(uint32(Q)>>16) != C {
		goto n
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	aO = c + cj
	aP = Q & 65535
	aQ = aP << 3
	d8 = int64(*(*uint8)(unsafe.Add(a, uint32(aO+aP+aQ&524224))))
	aR = aO + aQ + Q&65528 + 8
	W = d8
S:
	eH = *(*float64)(unsafe.Add(a, uint32(aR)))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = W
	bi = 4636244710145392640
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bi
	bj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = W
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ee = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ed
	Fn9870(m, b+3184, b+592, b+576, b+560)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cm == 0 {
		goto T
	}
	ef = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eg
U:
	m.G0 = b + 3200
	return
a:
	return
x:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cs
	Fn9872(m, b+3184, b+816)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cu
	bv = *(*int32)(unsafe.Add(a, _consts[2]))
	c = bv
	goto y
z:
	k = base.I32_trunc_sat_f64_u(ei)
	goto A
h:
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cC
	Fn9162(m, b+3184, b+800, 444056, 3906168)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	R = cD
	ad = b + 3184
	goto C
D:
	n = base.I32_trunc_sat_f64_u(ek)
	goto E
i:
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cK
	Fn9162(m, b+3184, b+736, 444096, 3906240)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto G
I:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cO
	Fn9872(m, b+3184, b+688)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	en = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	S = cP
	X = en
	goto J
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = d
	if p != 72 {
		goto V
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto o
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto o
	}
	f = base.I32_trunc_sat_f64_u(d)
W:
	if 2147483646 < uint32(f) {
		goto p
	}
	if base.F64_ne(d, base.F64_convert_i32_u(f)) != 0 {
		goto p
	}
	ep = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aj = base.I32_trunc_sat_f64_u(ep)
	I = c + aj
	bJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(bJ) <= uint32(f) {
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(bK) <= uint32(f) {
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(I)+4))
	g = *(*int64)(unsafe.Add(a, uint32(c+bL+f<<3)))
	if g == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(g) {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = g
d:
	T = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = T
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c8
	if base.I32_wrap_i64(T) != 0 {
		a0 = T
		goto Y
	}
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(aj)
	aZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aZ
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c9
	Fn9424(m, b+1040, b+448, f)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	a0 = da
Y:
	er = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	h = a0
	j = er
Z:
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = h
	if 1 < uint64(h+-1) {
		goto aa
	}
	bl = float64(0)
	if base.F64_gt(j, bl)|base.F64_lt(j, bl) == 1 {
		goto q
	}
r:
	dP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dQ
	aD = 0
	eC = *(*float64)(unsafe.Add(a, uint32(l2)))
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dR == 7 {
		goto ab
	}
	y = aD
ac:
	if y == 0 {
		z = aD
		goto ad
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = ca
ad:
	if z == 0 {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+3906600+z<<2&28)))
	if int32(uint32(O)>>16) != z {
		goto s
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aE = c + cb
	aF = O & 65535
	aG = aF << 3
	dS = int64(*(*uint8)(unsafe.Add(a, uint32(aE+aF+aG&524224))))
	V = dS
	aH = aE + aG + O&65528 + 8
ae:
	eD = *(*float64)(unsafe.Add(a, uint32(aH)))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = d
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = F
	bg = 4631389266797133824
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b))) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dX
	Fn9876(m, b+3184, b+48, b+32, b+16, b)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
b:
	d = base.F64_add(d, float64(1))
	goto H
j:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cU
	bH = Fn10149(m, b+672, b+656)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != -1 {
		goto K
	}
	goto k
c:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = aY
	goto d
e:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	eq = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	h = c7
	j = eq
	goto Z
V:
	if p&-129 != 67 {
		goto af
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c2
	Fn9060(m, b+3184, b+512, b+496)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto e
o:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ag
	}
	ai = 0
ah:
	f = ai
	goto W
ag:
	ai = -1
	goto ah
p:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cY
	Fn9878(m, b+3184, b+480, b+464)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto e
X:
	if g&4398046511104 != 0 {
		ak = b + 3184
		*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
af:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c6
	Fn9878(m, b+3184, b+544, b+528)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto e
q:
	if base.F64_gt(d, float64(0)) == 0 {
		goto ai
	}
	al = 0
	es = *(*float64)(unsafe.Add(a, uint32(l2)))
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dd == 7 {
		goto aj
	}
	q = al
ak:
	if q == 0 {
		r = al
		goto al
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bR
al:
	if r == 0 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+3906312+r<<2&28)))
	if int32(uint32(J)>>16) != r {
		goto t
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	am = c + bS
	an = J & 65535
	ao = an << 3
	de = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = de
	et = *(*float64)(unsafe.Add(a, uint32(am+ao+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = et
am:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a1
	dh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = di
	Fn9881(m, b+3184, b+400, b+384)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
ai:
	ap = 0
	eu = *(*float64)(unsafe.Add(a, uint32(l2)))
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dj == 7 {
		goto an
	}
	s = ap
ao:
	if s == 0 {
		t = ap
		goto ap
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bV
ap:
	if t == 0 {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+3906384+t<<2&28)))
	if int32(uint32(K)>>16) != t {
		goto u
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aq = c + bW
	ar = K & 65535
	as = ar << 3
	dk = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	U = dk
	at = aq + as + K&65528 + 8
aq:
	ev = *(*float64)(unsafe.Add(a, uint32(at)))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = h
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = D
	a3 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a3
	a4 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = U
	do = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dq = *(*int64)(unsafe.Add(a, uint32(l2)))
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a4
	Fn9933(m, b+3184, b+352, b+336, b+320, b+304, b+288)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = d
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if base.I32_wrap_i64(a5) != 4 {
		goto ar
	}
	a6 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a6
	a7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a7
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a7
	Fn9070(m, b+3184, 1, b+256, b+240)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	ew = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	bm = ew
as:
	if base.F64_lt(d, bm) != 0 {
		goto f
	}
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dx
	av = 0
	ey = *(*float64)(unsafe.Add(a, uint32(l2)))
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dy == 7 {
		goto at
	}
	u = av
au:
	if u == 0 {
		v = av
		goto av
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = b1
av:
	if v == 0 {
		goto v
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+3906456+v<<2&28)))
	if int32(uint32(L)>>16) != v {
		goto v
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aw = c + b2
	ax = L & 65535
	ay = ax << 3
	dz = int64(*(*uint8)(unsafe.Add(a, uint32(aw+ax+ay&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = dz
	ez = *(*float64)(unsafe.Add(a, uint32(aw+ay+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = ez
aw:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = a9
	ba = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ba
	bb = 4672774884466622464
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a8
	dC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dC
	Fn9870(m, b+912, b+208, b+192, b+176)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if 1 < uint64(bc+-1) {
		goto ax
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+912))
	bo = float64(0)
	if base.F64_gt(bn, bo)|base.F64_lt(bn, bo) == 1 {
		goto f
	}
	goto b
aa:
	if h == 0 {
		goto r
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dc
	bQ = Fn10003(m, b+432)
	a = m.M
	if bQ == 0 {
		goto r
	}
	goto q
aj:
	q = base.I32_trunc_sat_f64_u(es)
	goto ak
t:
	df = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dg
	Fn9162(m, b+3184, b+416, 444040, 3906312)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto am
an:
	s = base.I32_trunc_sat_f64_u(eu)
	goto ao
u:
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dm
	Fn9162(m, b+3184, b+368, 443768, 3906384)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	U = dn
	at = b + 3184
	goto aq
ar:
	if a5 == 1 {
		au = b + 1088
		goto ay
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dv
	Fn9067(m, b+3184, b+272)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	au = b + 3184
ay:
	ex = *(*float64)(unsafe.Add(a, uint32(au)))
	bm = base.F64_add(ex, float64(-1))
	goto as
f:
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dH
	az = 0
	eA = *(*float64)(unsafe.Add(a, uint32(l2)))
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dI == 7 {
		goto az
	}
	w = az
aA:
	if w == 0 {
		x = az
		goto aB
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = b6
aB:
	if x == 0 {
		goto w
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+3906528+x<<2&28)))
	if int32(uint32(N)>>16) != x {
		goto w
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aA = c + b7
	aB = N & 65535
	aC = aB << 3
	dJ = int64(*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = dJ
	eB = *(*float64)(unsafe.Add(a, uint32(aA+aC+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = eB
aC:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = be
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = d
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = E
	bf = 4631389266797133824
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bd
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dM
	Fn9876(m, b+3184, b+128, b+112, b+96, b+80)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto b
at:
	u = base.I32_trunc_sat_f64_u(ey)
	goto au
v:
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dB
	Fn9162(m, b+3184, b+224, 444136, 3906456)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto aw
ax:
	if bc == 0 {
		goto b
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dF
	b5 = Fn10003(m, b+160)
	a = m.M
	if b5 == 0 {
		goto b
	}
	goto f
az:
	w = base.I32_trunc_sat_f64_u(eA)
	goto aA
w:
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dL
	Fn9162(m, b+3184, b+144, 444056, 3906528)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto aC
ab:
	y = base.I32_trunc_sat_f64_u(eC)
	goto ac
s:
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dU
	Fn9162(m, b+3184, b+64, 444056, 3906600)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	V = dV
	aH = b + 3184
	goto ae
L:
	Fn10017(m, 42, 96824)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	i = base.I32_trunc_sat_f64_u(eE)
	goto N
l:
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d4
	Fn9166(m, b+3184, b+640, 444168, b+624, 3906672, 1)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto m
P:
	B = base.I32_trunc_sat_f64_u(eG)
	goto Q
n:
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ea
	Fn9162(m, b+3184, b+608, 444056, 3906744)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	aR = b + 3184
	W = eb
	goto S
T:
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(l0))) = bk
	goto U
}
func Fn8054(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var aE, a, aF, aG, aH, d, aI, w, x, y, z, aJ, aK, aL, A, B int32
	var aM, C, aN, D, aO, aP, E, F, aQ, n, aR, aS, o, aT, aU, aV int32
	var G, H, aW, I, aX, aY, aZ, J, a0, K, a1, a2, a3, p, a4, a5 int32
	var a6, a7, a8, L, a9, N, ba, bb, bc int32
	var c, O, bd, be, bf, j, q, bg, P, Q, R, S, l, T, U, V int64
	var bh, r, W, X, bi, s, Y, Z, bj, t, aa, ab, bk, u, ac, ad int64
	var bl, v, bm, bn, bo, bp, bq, br, ae, bs, bt, af, bu, ag, bv, bw int64
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, ah, bI, bJ, bK, bL int64
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, ai, aj, bV, bW, bX, bY, bZ int64
	var b0, ak, al, b1, b2, am, b3, b4, an, b5, b6, ao, ap, b7, b8, b9 int64
	var ca, aq, cb, ar, cc, cd, ce, cf, cg, ch, as, ci, cj, ck, cl, cm int64
	var cn, co, cp, at, cq, cr, cs, ct, cu, cv, cw, au, cx, cy, cz, cA int64
	var cB, cC, cD, cE, av, cF, cG, aw, cH, cI, ax, cJ, cK, ay, az, cL int64
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, aA int64
	var c1, c2, c3, c4, c5, c6, c7, c8 int64
	var e, c9, k, da, f, g, h, i, db, dc, aB, dd, de, df, dg, dh float64
	var di, aC, dj, dk, dl, dm, aD, dn, do, dp, dq, dr, ds, dt, du, dv float64
	var dw, dx, dy, dz, dA, dB, dC, dD, dE float64
	aE = m.G0
	a = aE - 3536
	m.G0 = a
	if 33030144 <= uint32(a+1488) {
		goto f
	}
	aF = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aF-(a+1488)) < 131073 {
		goto f
	}
	Fn8678(m, a+1488)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = c
	e = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = 37
	aH = *(*int32)(unsafe.Add(b, _consts[2]))
	d = aH + l1
	O = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	c9 = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = c9
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = O
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bf
	Fn9878(m, a+1424, a+824, a+808)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	j = 37
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = j
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = e
	k = *(*float64)(unsafe.Add(b, uint32(a)+1424))
	q = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	bg = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = bg
	da = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = da
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = e
	w = int32(*(*uint8)(unsafe.Add(b, uint32(d)+48)))
	f = *(*float64)(unsafe.Add(b, uint32(d)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+1408)) = f
	P = base.I64_extend_i32_u(w)
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = j
	*(*float64)(unsafe.Add(b, uint32(a)+1392)) = e
	x = int32(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	g = *(*float64)(unsafe.Add(b, uint32(d)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = g
	*(*float64)(unsafe.Add(b, uint32(a)+1360)) = e
	Q = base.I64_extend_i32_u(x)
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = j
	y = int32(*(*uint8)(unsafe.Add(b, uint32(d)+80)))
	h = *(*float64)(unsafe.Add(b, uint32(d)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+1344)) = h
	*(*float64)(unsafe.Add(b, uint32(a)+1328)) = e
	R = base.I64_extend_i32_u(y)
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = j
	z = int32(*(*uint8)(unsafe.Add(b, uint32(d)+96)))
	i = *(*float64)(unsafe.Add(b, uint32(d)+88))
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = i
	S = base.I64_extend_i32_u(z)
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = S
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = l
	T = q + -1
	if 3 < uint64(T) {
		goto b
	}
	switch base.I32_wrap_i64(T) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto y
	}
	U = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(U) {
		goto z
	}
	V = U
A:
	r = V
g:
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = r
	switch w + -1 {
	case 0:
		goto B
	default:
	case 3:
		goto C
	}
D:
	s = P<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
h:
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = s
	switch x + -1 {
	case 0:
		goto E
	default:
	case 3:
		goto F
	}
G:
	t = Q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
i:
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = t
	switch y + -1 {
	case 0:
		goto H
	default:
	case 3:
		goto I
	}
J:
	u = R<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
j:
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = u
	switch z + -1 {
	case 0:
		goto K
	default:
	case 3:
		goto L
	}
M:
	v = S<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
k:
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = v
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = br
	Fn9895(m, a+1440, a+792, a+776, a+760, 5, a+968)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if q&4294967167 == 67 {
		goto N
	}
	ae = 195
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ae
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bt
	af = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = ae
	Fn9879(m, a+1472, a+744, a+728)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	if bu != 1 {
		goto O
	}
	db = *(*float64)(unsafe.Add(b, uint32(a)+1472))
	if base.F64_eq(db, float64(-1)) != 0 {
		goto l
	}
O:
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = e
	ag = int64(*(*uint8)(unsafe.Add(b, uint32(d)+48)))
	dc = *(*float64)(unsafe.Add(b, uint32(d)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = dc
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = ag
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bv
	Fn10157(m, a+1408, a+712, 585360, 4514208)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1392)) = e
	A = int32(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	aB = *(*float64)(unsafe.Add(b, uint32(d)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = base.I64_extend_i32_u(A) & 255
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	if bw != 1 {
		goto m
	}
	B = 1
	if A&255 != B {
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = 1
	dd = *(*float64)(unsafe.Add(b, uint32(a)+1408))
	*(*float64)(unsafe.Add(b, uint32(a)+1360)) = base.F64_add(aB, dd)
	C = B
P:
	if C == 0 {
		goto n
	}
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	if bC != 1 {
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = 1
	de = *(*float64)(unsafe.Add(b, uint32(a)+1360))
	df = *(*float64)(unsafe.Add(b, uint32(a)+1440))
	*(*float64)(unsafe.Add(b, uint32(a)+1344)) = base.F64_add(de, df)
	D = 1
Q:
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1328)) = e
	ah = int64(*(*uint8)(unsafe.Add(b, uint32(d)+48)))
	dg = *(*float64)(unsafe.Add(b, uint32(d)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = dg
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = ah
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bI
	Fn10157(m, a+1296, a+632, 585360, 4514280)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1280)) = e
	if D == 0 {
		goto o
	}
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	if bJ != 1 {
		goto o
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = 1
	dh = *(*float64)(unsafe.Add(b, uint32(a)+1344))
	di = *(*float64)(unsafe.Add(b, uint32(a)+1296))
	*(*float64)(unsafe.Add(b, uint32(a)+1264)) = base.F64_add(dh, di)
	E = 1
R:
	aC = *(*float64)(unsafe.Add(b, uint32(d)+104))
	*(*float64)(unsafe.Add(b, uint32(a)+1248)) = aC
	F = int32(*(*uint8)(unsafe.Add(b, uint32(d)+112)))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = base.I64_extend_i32_u(F) & 255
	if E == 0 {
		goto p
	}
	if F&255 != 1 {
		goto p
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = 1
	dj = *(*float64)(unsafe.Add(b, uint32(a)+1264))
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = base.F64_add(aC, dj)
l:
	n = *(*int32)(unsafe.Add(b, uint32(a)+1448))
	if n < 6 {
		goto c
	}
	dk = *(*float64)(unsafe.Add(b, uint32(a)+1440))
	if base.B2i32(n == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dk) == 0) != 0 {
		goto c
	}
	if n|128 == 195 {
		goto c
	}
	ai = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = ai
	aj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = aj
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aj
	Fn9293(m, a+936, a+552, a+536)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = bY
S:
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = ak
	al = 4687689759697403904
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ak
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = b2
	Fn9233(m, a+1456, a+520, a+504)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(a)+1464))
	if o < 6 {
		goto d
	}
	dl = *(*float64)(unsafe.Add(b, uint32(a)+1456))
	if base.B2i32(o == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dl) == 0) != 0 {
		goto d
	}
	if o|128 == 195 {
		goto d
	}
	am = 195
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = am
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = b4
	an = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = am
	Fn9293(m, a+1424, a+488, a+472)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
T:
	ao = 4683344489744433152
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = ao
	ap = 195
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ap
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ap
	Fn9233(m, a+936, a+456, a+440)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = ca
N:
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = e
	aq = int64(*(*uint8)(unsafe.Add(b, uint32(d)+48)))
	dm = *(*float64)(unsafe.Add(b, uint32(d)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = dm
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aq
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = cb
	Fn10157(m, a+936, a+424, 585376, 4514352)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ar
	cc = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cc
	*(*float64)(unsafe.Add(b, uint32(a)+1408)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = 37
	aD = *(*float64)(unsafe.Add(b, uint32(d)+104))
	*(*float64)(unsafe.Add(b, uint32(a)+1392)) = aD
	G = int32(*(*uint8)(unsafe.Add(b, uint32(d)+112)))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = base.I64_extend_i32_u(G) & 255
	if ar != 1 {
		goto q
	}
	H = 1
	if G&255 != H {
		goto q
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = 1
	dn = *(*float64)(unsafe.Add(b, uint32(a)+1424))
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = base.F64_add(aD, dn)
	I = H
U:
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1360)) = e
	as = int64(*(*uint8)(unsafe.Add(b, uint32(d)+128)))
	do = *(*float64)(unsafe.Add(b, uint32(d)+120))
	*(*float64)(unsafe.Add(b, uint32(a)+1344)) = do
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = as
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ci
	Fn10157(m, a+1328, a+376, 287296, 4514424)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ck
	Fn10157(m, a+1312, a+360, 584912, 4514496)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if I == 0 {
		goto r
	}
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	if cl != 1 {
		goto r
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = 1
	dp = *(*float64)(unsafe.Add(b, uint32(a)+1376))
	dq = *(*float64)(unsafe.Add(b, uint32(a)+1312))
	*(*float64)(unsafe.Add(b, uint32(a)+1296)) = base.F64_add(dp, dq)
	J = 1
V:
	if J == 0 {
		goto s
	}
	cr = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if cr != 1 {
		goto s
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = 1
	dr = *(*float64)(unsafe.Add(b, uint32(a)+1296))
	ds = *(*float64)(unsafe.Add(b, uint32(l2)))
	*(*float64)(unsafe.Add(b, uint32(a)+1280)) = base.F64_add(dr, ds)
	K = 1
W:
	*(*float64)(unsafe.Add(b, uint32(a)+1264)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = 37
	dt = *(*float64)(unsafe.Add(b, uint32(d)+120))
	*(*float64)(unsafe.Add(b, uint32(a)+1248)) = dt
	au = int64(*(*uint8)(unsafe.Add(b, uint32(d)+128)))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = au
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cx
	Fn10157(m, a+1232, a+280, 287296, 4514568)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cz
	Fn10157(m, a+1216, a+264, 584920, 4514640)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if K == 0 {
		goto t
	}
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	if cA != 1 {
		goto t
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = 1
	du = *(*float64)(unsafe.Add(b, uint32(a)+1280))
	dv = *(*float64)(unsafe.Add(b, uint32(a)+1216))
	*(*float64)(unsafe.Add(b, uint32(a)+1200)) = base.F64_add(du, dv)
e:
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = cI
X:
	ax = 195
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = ax
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cK
	ay = 4683517662825807872
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ax
	Fn9233(m, a+1168, a+184, a+168)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	dx = *(*float64)(unsafe.Add(b, uint32(d)+120))
	*(*float64)(unsafe.Add(b, uint32(a)+1152)) = dx
	az = int64(*(*uint8)(unsafe.Add(b, uint32(d)+128)))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = az
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cL
	Fn10157(m, a+1136, a+152, 3152, 4514712)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cN
	Fn10157(m, a+1120, a+136, 584912, 4514784)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	if cO != 1 {
		goto u
	}
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	if cP != 1 {
		goto u
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = 1
	dy = *(*float64)(unsafe.Add(b, uint32(a)+1168))
	dz = *(*float64)(unsafe.Add(b, uint32(a)+1120))
	*(*float64)(unsafe.Add(b, uint32(a)+1104)) = base.F64_add(dy, dz)
	L = 1
Y:
	if L == 0 {
		goto v
	}
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	if cV != 1 {
		goto v
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = 1
	dA = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	dB = *(*float64)(unsafe.Add(b, uint32(a)+1440))
	*(*float64)(unsafe.Add(b, uint32(a)+1088)) = base.F64_add(dA, dB)
	N = 1
Z:
	dC = *(*float64)(unsafe.Add(b, uint32(d)+120))
	*(*float64)(unsafe.Add(b, uint32(a)+1072)) = dC
	aA = int64(*(*uint8)(unsafe.Add(b, uint32(d)+128)))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aA
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c1
	Fn10157(m, a+1056, a+56, 3152, 4514856)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c3
	Fn10157(m, a+1040, a+40, 584920, 4514928)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if N == 0 {
		goto w
	}
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	if c4 != 1 {
		goto w
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	dD = *(*float64)(unsafe.Add(b, uint32(a)+1088))
	dE = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_add(dD, dE)
x:
	m.G0 = a + 3536
	return
a:
	return
b:
	r = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto g
y:
	if base.F64_ge(k, float64(0)) == 0 {
		goto aa
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto b
	}
aa:
	bh = Fn9997(m, k)
	b = m.M
	r = bh
	goto g
z:
	V = 9221120237041090560
	goto A
C:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ab
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto D
	}
ab:
	bi = Fn9997(m, f)
	b = m.M
	s = bi
	goto h
B:
	W = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(W) {
		goto ac
	}
	X = W
ad:
	s = X
	goto h
ac:
	X = 9221120237041090560
	goto ad
F:
	if base.F64_ge(g, float64(0)) == 0 {
		goto ae
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto G
	}
ae:
	bj = Fn9997(m, g)
	b = m.M
	t = bj
	goto i
E:
	Y = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(Y) {
		goto af
	}
	Z = Y
ag:
	t = Z
	goto i
af:
	Z = 9221120237041090560
	goto ag
I:
	if base.F64_ge(h, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto J
	}
ah:
	bk = Fn9997(m, h)
	b = m.M
	u = bk
	goto j
H:
	aa = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aa) {
		goto ai
	}
	ab = aa
aj:
	u = ab
	goto j
ai:
	ab = 9221120237041090560
	goto aj
L:
	if base.F64_ge(i, float64(0)) == 0 {
		goto ak
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto M
	}
ak:
	bl = Fn9997(m, i)
	b = m.M
	v = bl
	goto k
K:
	ac = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(ac) {
		goto al
	}
	ad = ac
am:
	v = ad
	goto k
al:
	ad = 9221120237041090560
	goto am
m:
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bA
	Fn9558(m, a+1360, a+696, a+680)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	C = base.B2i32(bB == 1)
	goto P
n:
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bG
	Fn9558(m, a+1344, a+664, a+648)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	D = base.B2i32(bH == 1)
	goto Q
o:
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bN
	Fn9558(m, a+1264, a+616, a+600)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	E = base.B2i32(bO == 1)
	goto R
p:
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bS
	Fn9558(m, a+936, a+584, a+568)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = bU
	goto l
c:
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = b0
	goto S
d:
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = b6
	goto T
q:
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = cg
	Fn9558(m, a+1376, a+408, a+392)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	I = base.B2i32(ch == 1)
	goto U
r:
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = cp
	Fn9558(m, a+936, a+344, a+328)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = at
	cq = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = cq
	J = base.B2i32(at == 1)
	goto V
s:
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = cv
	Fn9558(m, a+1280, a+312, a+296)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	K = base.B2i32(cw == 1)
	goto W
t:
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cE
	Fn9558(m, a+1200, a+248, a+232)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(a)+1208))
	if p < 6 {
		goto e
	}
	dw = *(*float64)(unsafe.Add(b, uint32(a)+1200))
	if base.B2i32(p == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dw) == 0) != 0 {
		goto e
	}
	if p|128 == 195 {
		goto e
	}
	av = 195
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = av
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cG
	aw = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = av
	Fn9293(m, a+1184, a+216, a+200)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto X
u:
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cT
	Fn9558(m, a+1104, a+120, a+104)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	L = base.B2i32(cU == 1)
	goto Y
v:
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = cZ
	Fn9558(m, a+1088, a+88, a+72)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	N = base.B2i32(c0 == 1)
	goto Z
w:
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c8
	Fn9558(m, l0, a+24, a+8)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto x
	goto x
}
