package p18

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/engine/p17"
	"unsafe"
)

func Fn51(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var b7, a, b8, b9, y, d, z, ca, cb, cc, cd, ce, S, cf, cg, ch int32
	var ci, cj, ck, cl, cm, T, U, V, W, cn, co, cp, X, cq, cr, A int32
	var cs, ct, cu, B, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var cH, cI, cJ, Y, Z, aa, cK, cL, cM, ab, ac, ad, cN, ae, cO, cP int32
	var cQ, af, ag, ah, cR, C, ai, cS, aj, D, cT, cU, cV, cW, cX, cY int32
	var ak, al, am, cZ, c0, c1, an, ao, ap, c2, aq, ar, c3, as, c4, c5 int32
	var c6, c7, c8, c9, da, db, dc, dd, at, au, av, de, df, dg, dh, aw int32
	var di, ax, ay, dj, dk, dl, dm, dn, do, dp, az, dq, aA, aB, dr, aC int32
	var aD, ds, dt, du, dv int32
	var c, dw, dx, dy, dz, dA, dB, dC, dD, E, aE, dE, dF, dG, dH, dI int64
	var dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY int64
	var dZ, d0, aF, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed int64
	var ee, ef, aG, eg, eh, ei, aH, ej, ek, el, em, en, aI, eo, ep, eq int64
	var er, es, et, p, q, r, eu, ev, ew, ex, ey, ez, eA, eB, aJ, aK int64
	var aL, aM, eC, eD, aN, eE, eF, eG, eH, eI, eJ, aO, aP, eK, aQ, eL int64
	var eM, aR, eN, eO, eP, aS, eQ, eR, eS, eT, eU, aT, aU, eV, eW, aV int64
	var eX, eY, eZ, aW, e0, e1, e2, e3, e4, aX, e5, e6, aY, s, e7, e8 int64
	var e9, fa, fb, fc, fd, fe, t, ff, e, aZ, a0, a1, a2, fg, fh, fi int64
	var fj, fk, a3, fl, fm, fn, fo, fp, fq, fr, a4, a5, fs, ft, fu, a6 int64
	var fv, a7, a8, fw, fx, a9, ba, fy, fz, fA, fB, fC, fD, fE, fF, fG int64
	var fH, fI, fJ, bb, fK, fL, fM, fN, fO, fP, fQ, fR, bc, fS, fT, bd int64
	var u, be, fU, fV, bf, bg, fW, fX, bh, fY, fZ, bi, v, bj, f0, f1 int64
	var f2, f3, f4, f5, bk, f6, bl, f7, f8, f9, ga, gb, gc, gd, ge, gf int64
	var bm, bn, gg, gh, gi, gj, gk, bo, bp, bq, gl, gm, br, bs, gn, gp int64
	var bt, bu, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, bv int64
	var F, bw, G, gA, bx, by, h, bz, H, bA, i, gB, gC, bB, bC, I float64
	var gD, w, bD, bE, bF, j, bG, J, bH, k, bI, K, bJ, bK, bL, bM float64
	var gE, gF, l, bN, L, bO, gG, gH, n, bP, N, bQ, o, bR, O, bS float64
	var gI, f, bT, P, bU, bV, gJ, bW, bX, bY, bZ, gK, g, b0, Q, b1 float64
	var b2, gL, gM, gN, gO, b3, gP, b4, b5, x, R, b6 float64
	_, _ = cr, cv
	b7 = m.G0
	a = b7 - 6272
	m.G0 = a
	if 33030144 <= uint32(a+2112) {
		goto j
	}
	b8 = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(b8-(a+2112)) < 131073 {
		goto j
	}
	Fn935(m, a+2112)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
j:
	c = 0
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
	y = *(*int32)(unsafe.Add(b, _consts[1]))
	d = y + l1
	z = int32(*(*uint8)(unsafe.Add(b, uint32(d)+3920)))
	F = *(*float64)(unsafe.Add(b, uint32(d)+3912))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = F
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = base.I64_extend_i32_u(z) & 255
	if 1 < uint32((z+-1)&255) {
		goto H
	}
	bw = float64(0)
	if base.F64_gt(F, bw)|base.F64_lt(F, bw) == 1 {
		goto k
	}
c:
	dv = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if dv == 0 {
		goto I
	}
	gy = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = gz
J:
	m.G0 = a + 6272
	return
a:
	return
k:
	dy = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = dz
	if 33030144 <= uint32(a+4224) {
		goto l
	}
	cb = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(cb-(a+4224)) < 131073 {
		goto l
	}
	Fn935(m, a+4224)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
l:
	dA = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = dB
	Fn756(m, a+4208, a+1584)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = dD
	Fn774(m, a+2096, l1, a+1568)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(b, uint32(a)+2096))
	S = base.I32_trunc_sat_f64_u(G)
	E = int64(*(*uint32)(unsafe.Add(b, uint32(a)+2104)))
	if E != 7 {
		goto m
	}
	if S != 0 {
		goto m
	}
	aE = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[6]))))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = aE
	gA = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(b, uint32(a)+2064)) = gA
	dE = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = dJ
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aE
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = dM
	Fn386(m, a+4224, l1, a+96, a+80, a+64, a+48, a+32)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a))) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = dQ
	Fn389(m, a+4224, l1, a+16, a)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto c
H:
	if z&255 == 0 {
		goto c
	}
	dw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = dx
	ca = Fn2518(m, a+1600)
	b = m.M
	if ca == 0 {
		goto c
	}
	goto k
m:
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = d0
	Fn189(m, a+1840, l1, a+1552, a+1536, a+1520, a+1504, a+1488)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	if 1 < uint64(aF+-1) {
		goto K
	}
	bx = *(*float64)(unsafe.Add(b, uint32(a)+1840))
	by = float64(0)
	if base.F64_gt(bx, by)|base.F64_lt(bx, by) == 1 {
		goto n
	}
o:
	d9 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = ec
	Fn389(m, a+4224, l1, a+1408, a+1392)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	if ed == 1 {
		T = l5
		goto L
	}
	ee = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = ef
	Fn1032(m, a+4224, a+1376)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	T = a + 4224
L:
	h = *(*float64)(unsafe.Add(b, uint32(T)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto M
	}
	V = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
N:
	i = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = 1
	W = V & 4
	*(*float64)(unsafe.Add(b, uint32(a)+2080)) = base.F64_convert_i32_u(W)
	if W == 0 {
		goto O
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2064)) = i
	aG = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[8]))))
	gB = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(b, uint32(a)+2048)) = gB
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aG
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = ei
	Fn1727(m, a+1824, a+1360, a+1344)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = -4616189618054758400
	aH = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = aH
	ej = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	if ej != aH {
		goto P
	}
	gC = *(*float64)(unsafe.Add(b, uint32(a)+1824))
	X = base.F64_gt(gC, float64(-1))
Q:
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+2080)) = base.F64_convert_i32_u(X)
O:
	aI = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	if 1 < uint64(aI+-1) {
		goto R
	}
	bB = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	bC = float64(0)
	if base.F64_gt(bB, bC)|base.F64_lt(bB, bC) == 1 {
		goto p
	}
q:
	bt = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = bt
	bu = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = bu
	gq = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	gv = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = gv
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = gu
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bu
	gw = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = gx
	Fn386(m, a+4224, l1, a+176, a+160, a+144, a+128, a+112)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto c
n:
	d3 = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = d4
	Fn2643(m, a+2080, a+1456, 82496, 1180088)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = d8
	Fn1724(m, a+4224, a+1440, a+1424)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto c
K:
	if aF == 0 {
		goto o
	}
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = d2
	ci = Fn2518(m, a+1472)
	b = m.M
	if ci == 0 {
		goto o
	}
	goto n
M:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		U = 0
		goto S
	}
	bz = float64(4.294967296e+09)
	H = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), bz)), h)
	if base.F64_lt(H, float64(0)) != 0 {
		goto T
	}
	bA = H
U:
	U = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bA))
S:
	V = U
	goto N
T:
	bA = base.F64_add(H, bz)
	goto U
P:
	ek = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = en
	co = Fn2637(m, a+1328, a+1312)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	X = base.B2i32(co == -1)
	goto Q
p:
	if E != 7 {
		goto V
	}
	if S == 0 {
		R = G
		goto r
	}
V:
	cr = base.B2i32(33030144 <= uint32(a+4224))
	I = G
	A = base.B2i32(E == 7)
s:
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = er
	Fn164(m, a+2032, l1, a+1280)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(b, uint32(a)+2040))
	if ct != 7 {
		goto W
	}
	gD = *(*float64)(unsafe.Add(b, uint32(a)+2032))
	if base.I32_trunc_sat_f64_u(gD) == 0 {
		goto b
	}
W:
	es = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = et
	Fn2643(m, a+2064, a+1264, 87784, 1180160)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	p = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	if p != 1 {
		goto X
	}
	if base.F64_eq(w, float64(3)) != 0 {
		goto t
	}
	if base.F64_eq(w, float64(31)) != 0 {
		goto d
	}
	if base.F64_eq(w, float64(13)) != 0 {
		goto d
	}
b:
	f0 = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = f1
	if 33030144 <= uint32(a+4224) {
		goto u
	}
	dm = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(dm-(a+4224)) < 131073 {
		goto u
	}
	Fn935(m, a+4224)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
u:
	f2 = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = f3
	Fn756(m, a+4208, a+368)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = f5
	Fn774(m, a+4192, l1, a+352)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = bk
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = f6
	if base.I32_wrap_i64(bk) == 7 {
		goto Y
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = 0
v:
	b4 = *(*float64)(unsafe.Add(b, uint32(a)+2032))
	bm = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	b5 = *(*float64)(unsafe.Add(b, uint32(a)+2096))
	bn = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	if bn != 1 {
		goto Z
	}
	if bm != 1 {
		goto e
	}
	if base.F64_eq(b4, b5) != 0 {
		goto g
	}
e:
	gk = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = gk
	bo = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = bo
	bp = bo & 4294967295
	bq = 7
	aC = base.B2i32(bp == bq)
	x = *(*float64)(unsafe.Add(b, uint32(a)+2096))
	if bp != bq {
		I = x
		A = aC
		goto s
	}
	if base.I32_trunc_sat_f64_u(x) != 0 {
		I = x
		A = aC
		goto s
	}
	R = x
r:
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = 2
	aD = base.I32_trunc_sat_f64_u(R)
	if aD != 0 {
		goto aa
	}
	b6 = float64(0)
ab:
	*(*float64)(unsafe.Add(b, uint32(a)+2064)) = b6
	if aD == 0 {
		goto c
	}
ac:
	gl = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = gm
	Fn2643(m, a+4224, a+224, 82496, 1180808)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = br
	gn = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = gp
	Fn1724(m, a+4224, a+208, a+192)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto c
R:
	if aI == 0 {
		goto q
	}
	eo = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = ep
	cq = Fn2518(m, a+1296)
	b = m.M
	if cq == 0 {
		goto q
	}
	goto p
ad:
	if A&1 != 0 {
		R = I
		goto r
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = 4607182418800017408
	goto ac
h:
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = fR
	Fn720(m, a+4224, l1, a+496)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1968)) = i
	bc = int64(*(*uint8)(unsafe.Add(b, uint32(d)+2544)))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = bc
	bZ = *(*float64)(unsafe.Add(b, uint32(d)+2536))
	*(*float64)(unsafe.Add(b, uint32(a)+1936)) = bZ
	if bc == 1 {
		g = bZ
		goto ae
	}
	fS = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = fT
	Fn1032(m, a+4224, a+480)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	gK = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	g = gK
ae:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto af
	}
	au = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
ag:
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = 2
	av = au & 6
	if av != 0 {
		goto ah
	}
	b2 = float64(1)
ai:
	*(*float64)(unsafe.Add(b, uint32(a)+1920)) = b2
	if av != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1904)) = i
	bd = 37
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = bd
	gL = *(*float64)(unsafe.Add(b, uint32(d)+2328))
	*(*float64)(unsafe.Add(b, uint32(a)+1872)) = gL
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = bd
	*(*float64)(unsafe.Add(b, uint32(a)+1888)) = i
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = u
	be = int64(*(*uint8)(unsafe.Add(b, uint32(d)+2336)))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = be
	fU = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = fU
	Fn1724(m, a+1856, a+464, a+448)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	if fV != 1 {
		goto aj
	}
	gM = *(*float64)(unsafe.Add(b, uint32(a)+1856))
	df = 1
	*(*uint8)(unsafe.Add(b, uint32(d)+3552)) = uint8(df)
	*(*float64)(unsafe.Add(b, uint32(d)+3544)) = base.F64_add(gM, float64(500))
w:
	bi = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = bi
	v = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = v
	bj = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bj
	Fn99(m, a+4224, l1, a+400, a+384)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto b
x:
	Fn24(m, a+4224, l1)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = 4611686018427387904
	if 33030144 <= uint32(a+4224) {
		goto y
	}
	c6 = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(c6-(a+4224)) < 131073 {
		goto y
	}
	Fn935(m, a+4224)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
y:
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = fH
	Fn444(m, a+4208, a+1120, a+1104)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = fJ
	Fn2643(m, a+4208, a+1088, 87824, 1179656)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	if 1 < uint64(bb+-1) {
		goto ak
	}
	bX = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	bY = float64(0)
	if base.F64_gt(bX, bY)|base.F64_lt(bX, bY) == 1 {
		goto z
	}
	goto b
A:
	a9 = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = a9
	ba = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = ba
	fy = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = fB
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ba
	Fn717(m, a+4224, l1, a+1168, a+1152, a+1136)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = fD
	goto x
al:
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = 2
	gJ = *(*float64)(unsafe.Add(b, uint32(a)+1952))
	as = base.I32_trunc_sat_f64_u(gJ)
	if as != 0 {
		goto am
	}
	bW = float64(0)
an:
	*(*float64)(unsafe.Add(b, uint32(a)+2048)) = bW
	if as == 0 {
		goto x
	}
	goto A
t:
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = eB
	Fn2643(m, a+2048, a+1024, 87856, 1180232)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = aJ
	Fn2643(m, a+4224, a+1008, 69792, 1180304)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = aL
	Fn2643(m, a+2016, a+992, 87936, 1180376)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = eD
	Fn2643(m, a+2000, a+976, 94072, 1180448)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	if 1 < uint64(aN+-1) {
		goto ao
	}
	bD = *(*float64)(unsafe.Add(b, uint32(a)+2000))
	bE = float64(0)
	if base.F64_gt(bD, bE)|base.F64_lt(bD, bE) == 1 {
		goto B
	}
	goto b
d:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = 4611686018427387904
	if 33030144 <= uint32(a+4224) {
		goto C
	}
	cw = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(cw-(a+4224)) < 131073 {
		goto C
	}
	Fn935(m, a+4224)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
C:
	q = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = q
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = r
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = r
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = q
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = ev
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = q
	ew = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = ex
	Fn380(m, a+4176, l1, a+1248, a+1232, a+1216, a+1200)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = ez
	Fn701(m, a+1952, l1, a+1184)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(b, uint32(a)+1960))
	if cA == 7 {
		goto al
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = 4607182418800017408
	goto A
X:
	B = base.I32_trunc_sat_f64_u(w)
	cv = base.B2i32(base.I32_wrap_i64(p) != 1)
	if base.I32_wrap_i64(p) != 1 {
		goto ap
	}
	if B == 3 {
		goto t
	}
ap:
	if base.I32_wrap_i64(p) != 1 {
		goto aq
	}
	if B == 31 {
		goto d
	}
aq:
	if base.I32_wrap_i64(p) != 1 {
		goto b
	}
	if B != 13 {
		goto b
	}
	goto d
B:
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = eH
	Fn2643(m, a+1968, a+944, 87720, 1180520)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = eJ
	Fn424(m, a+1984, a+928)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	bF = *(*float64)(unsafe.Add(b, uint32(a)+1984))
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	if aO != 1 {
		goto ar
	}
	if base.F64_eq(bF, float64(0)) != 0 {
		goto b
	}
ar:
	aP = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = aP
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = eK
	if base.I32_wrap_i64(aP) == 0 {
		goto as
	}
	aQ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = aQ
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = eM
	aR = 4680764485709856768
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = aQ
	Fn1170(m, a+1936, a+912, a+896, 639743193)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	if eN == 1 {
		Y = a + 1936
		goto at
	}
	eO = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = eP
	Fn1032(m, a+4208, a+880)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	Y = a + 4208
at:
	j = *(*float64)(unsafe.Add(b, uint32(Y)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto au
	}
	aa = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
av:
	*(*float64)(unsafe.Add(b, uint32(a)+1792)) = base.F64_convert_i32_s(aa | 2)
	aS = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = aS
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = eR
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = aS
	eS = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = eS
	Fn1562(m, a+4224, a+864, 87720, a+848, 1180592, 1)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = eU
	aT = 4680962947558670336
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = aT
	aU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aU
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = eW
	Fn1170(m, a+4224, a+832, a+816, -30831259)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = aV
	eX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = eX
	if aV == 1 {
		ab = a + 1936
		goto aw
	}
	eY = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = eZ
	Fn1032(m, a+4208, a+800)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	ab = a + 4208
aw:
	k = *(*float64)(unsafe.Add(b, uint32(ab)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto ax
	}
	ad = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
ay:
	*(*float64)(unsafe.Add(b, uint32(a)+1760)) = base.F64_convert_i32_s(ad | 2)
	aW = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = aW
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = e1
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = aW
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = e2
	Fn1562(m, a+4224, a+784, 90608, a+768, 1180664, 1)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = e4
	bK = bF
	ae = base.B2i32(aO == 1)
az:
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	if 1 < uint64(aX+-1) {
		goto aA
	}
	bL = *(*float64)(unsafe.Add(b, uint32(a)+1984))
	bM = float64(0)
	if base.F64_gt(bL, bM)|base.F64_lt(bL, bM) == 1 {
		goto D
	}
	goto h
ao:
	if aN == 0 {
		goto b
	}
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = eF
	cF = Fn2518(m, a+960)
	b = m.M
	if cF == 0 {
		goto b
	}
	goto B
as:
	Fn2532(m, 42, 67560)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		Z = 0
		goto aB
	}
	bG = float64(4.294967296e+09)
	J = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), bG)), j)
	if base.F64_lt(J, float64(0)) != 0 {
		goto aC
	}
	bH = J
aD:
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bH))
aB:
	aa = Z
	goto av
aC:
	bH = base.F64_add(J, bG)
	goto aD
ax:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		ac = 0
		goto aE
	}
	bI = float64(4.294967296e+09)
	K = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), bI)), k)
	if base.F64_lt(K, float64(0)) != 0 {
		goto aF
	}
	bJ = K
aG:
	ac = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bJ))
aE:
	ad = ac
	goto ay
aF:
	bJ = base.F64_add(K, bI)
	goto aG
D:
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1968)) = i
	aY = int64(*(*uint8)(unsafe.Add(b, uint32(d)+640)))
	gE = *(*float64)(unsafe.Add(b, uint32(d)+632))
	*(*float64)(unsafe.Add(b, uint32(a)+1936)) = gE
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = s
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = e9
	Fn1713(m, a+1920, a+736, a+720, a+704)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	if fa == 1 {
		af = a + 1920
		goto aH
	}
	fb = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = fc
	Fn1032(m, a+4224, a+688)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	af = a + 4224
aH:
	gF = *(*float64)(unsafe.Add(b, uint32(af)))
	l = base.F64_sub(float64(31), gF)
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto aI
	}
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
aJ:
	fd = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = fe
	Fn2643(m, a+4224, a+672, 90632, 1180736)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = t
	ff = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = ff
	C = int32(1) << (uint(ah) % 32)
	ai = base.I32_wrap_i64(t)
	if ai == 72 {
		goto aK
	}
	if ai != 0 {
		goto aL
	}
	Fn2532(m, 42, 67560)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	if aX == 0 {
		goto h
	}
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = e6
	cO = Fn2518(m, a+752)
	b = m.M
	if cO == 0 {
		goto h
	}
	goto D
aI:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		ag = 0
		goto aM
	}
	bN = float64(4.294967296e+09)
	L = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), bN)), l)
	if base.F64_lt(L, float64(0)) != 0 {
		goto aN
	}
	bO = L
aO:
	ag = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bO))
aM:
	ah = ag
	goto aJ
aN:
	bO = base.F64_add(L, bN)
	goto aO
E:
	if ae&1 != 0 {
		f = bK
		goto aP
	}
	fw = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = fx
	Fn1032(m, a+4224, a+512)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	gI = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	f = gI
aP:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto aQ
	}
	ar = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
aR:
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = 1
	bV = base.F64_convert_i32_s(ar & int32(int64(C)^int64(int32(-1))))
	*(*float64)(unsafe.Add(b, uint32(a)+1984)) = bV
	bK = bV
	ae = 1
	goto az
f:
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = a5
	fs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = fs
	if a5 == 1 {
		an = a + 1904
		goto aS
	}
	ft = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = fu
	Fn1032(m, a+4224, a+656)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	an = a + 4224
aS:
	o = *(*float64)(unsafe.Add(b, uint32(an)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto aT
	}
	ap = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
aU:
	*(*float64)(unsafe.Add(b, uint32(a)+1888)) = base.F64_convert_i32_s(int32(int64(ap) | int64(C)))
	a6 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = a6
	fv = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = fv
	Fn2609(m, aj, 1, a+640)
	b = m.M
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = a7
	goto E
i:
	a4 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = a4
	goto f
aL:
	if t == 0 {
		goto F
	}
	if t != 7 {
		goto aV
	}
	gH = *(*float64)(unsafe.Add(b, uint32(a)+1968))
	if base.I32_trunc_sat_f64_u(gH) == 0 {
		goto F
	}
aV:
	aZ = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = aZ
	a0 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = a0
	Fn1072(m, a+4224, a+624)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = a2
	fg = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = fh
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = a1
	Fn1152(m, a+1904, a+608, a+592)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	if fi == 1 {
		ak = a + 1904
		goto aW
	}
	fj = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = fk
	Fn1032(m, a+4208, a+576)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	ak = a + 4208
aW:
	n = *(*float64)(unsafe.Add(b, uint32(ak)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto aX
	}
	am = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
aY:
	*(*float64)(unsafe.Add(b, uint32(a)+1712)) = base.F64_convert_i32_s(int32(int64(am) | int64(C)))
	a3 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = a3
	fl = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = fo
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = a3
	fp = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = fp
	Fn1157(m, a+4224, a+560, a+544, a+528)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = fr
	goto E
aK:
	gG = *(*float64)(unsafe.Add(b, uint32(a)+1968))
	aj = base.I32_trunc_sat_f64_u(gG)
	D = y + aj
	cT = *(*int32)(unsafe.Add(b, uint32(D)))
	if uint32(cT) < 2 {
		goto i
	}
	cU = *(*int32)(unsafe.Add(b, uint32(D)+8))
	if uint32(cU) <= 1 {
		goto i
	}
	cV = *(*int32)(unsafe.Add(b, uint32(D)+4))
	e = *(*int64)(unsafe.Add(b, uint32(y+cV)+8))
	if e == 0 {
		goto i
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = e
		goto f
	}
	if e&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto f
F:
	Fn2532(m, 42, 96544)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		al = 0
		goto aZ
	}
	bP = float64(4.294967296e+09)
	N = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), bP)), n)
	if base.F64_lt(N, float64(0)) != 0 {
		goto a0
	}
	bQ = N
a1:
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bQ))
aZ:
	am = al
	goto aY
a0:
	bQ = base.F64_add(N, bP)
	goto a1
aT:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		ao = 0
		goto a2
	}
	bR = float64(4.294967296e+09)
	O = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), bR)), o)
	if base.F64_lt(O, float64(0)) != 0 {
		goto a3
	}
	bS = O
a4:
	ao = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bS))
a2:
	ap = ao
	goto aU
a3:
	bS = base.F64_add(O, bR)
	goto a4
aQ:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		aq = 0
		goto a5
	}
	bT = float64(4.294967296e+09)
	P = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), bT)), f)
	if base.F64_lt(P, float64(0)) != 0 {
		goto a6
	}
	bU = P
a7:
	aq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bU))
a5:
	ar = aq
	goto aR
a6:
	bU = base.F64_add(P, bT)
	goto a7
am:
	bW = float64(1)
	goto an
z:
	fM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = fP
	Fn444(m, a+4192, a+1056, a+1040)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto b
ak:
	if bb == 0 {
		goto b
	}
	fK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = fL
	da = Fn2518(m, a+1072)
	b = m.M
	if da == 0 {
		goto b
	}
	goto z
af:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		at = 0
		goto a8
	}
	b0 = float64(4.294967296e+09)
	Q = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), b0)), g)
	if base.F64_lt(Q, float64(0)) != 0 {
		goto a9
	}
	b1 = Q
ba:
	at = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b1))
a8:
	au = at
	goto ag
a9:
	b1 = base.F64_add(Q, b0)
	goto ba
ah:
	b2 = float64(0)
	goto ai
aj:
	bf = 4647503709213818880
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = bf
	bg = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = bg
	fW = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = fX
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bg
	Fn1532(m, a+4224, a+432, a+416)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	gN = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	bh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*uint8)(unsafe.Add(b, uint32(d)+3552)) = uint8(bh)
	*(*float64)(unsafe.Add(b, uint32(d)+3544)) = gN
	if uint32(base.I32_wrap_i64(bh)) < 3 {
		goto w
	}
	dh = 0
	aw = *(*int32)(unsafe.Add(b, _consts[16]))
	if aw == dh {
		goto G
	}
	if uint32(l1) < uint32(aw) {
		goto bb
	}
	di = *(*int32)(unsafe.Add(b, _consts[17]))
	ax = int32(uint32(l1) >> 5)
	ay = di + ax&134217472 + ax&224
	fY = *(*int64)(unsafe.Add(b, uint32(ay)))
	fZ = *(*int64)(unsafe.Add(b, uint32(ay)+16))
	if fY&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(fZ^-1) == 0 {
		goto G
	}
bb:
	dj = *(*int32)(unsafe.Add(b, _consts[18]))
	dk = 1
	*(*uint8)(unsafe.Add(b, uint32(dj+int32(uint32(l1)>>9)))) = uint8(dk)
G:
	goto w
Y:
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = 2
	gO = *(*float64)(unsafe.Add(b, uint32(a)+2032))
	az = base.I32_trunc_sat_f64_u(gO)
	if az != 0 {
		goto bc
	}
	b3 = float64(1)
bd:
	*(*float64)(unsafe.Add(b, uint32(a)+2064)) = b3
	if az != 0 {
		goto v
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2048)) = i
	bl = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[6]))))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = bl
	gP = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(b, uint32(a)+2016)) = gP
	f7 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = gc
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bl
	gd = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = gf
	Fn386(m, a+4224, l1, a+336, a+320, a+304, a+288, a+272)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto v
bc:
	b3 = float64(0)
	goto bd
g:
	goto ad
Z:
	aA = base.I32_wrap_i64(bm)
	aB = base.I32_wrap_i64(bn)
	if aB&-129 != 67 {
		goto be
	}
	if aA&-129 == 67 {
		goto bf
	}
be:
	if aB != aA {
		goto e
	}
	if base.I32_trunc_sat_f64_u(b4) != base.I32_trunc_sat_f64_u(b5) {
		goto e
	}
	goto g
bf:
	gg = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = gj
	dr = Fn2625(m, a+256, a+240)
	b = m.M
	if dr != 0 {
		goto g
	}
	goto e
aa:
	b6 = float64(1)
	goto ab
I:
	bv = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bv
	*(*int64)(unsafe.Add(b, uint32(l0))) = bv
	goto J
}
func Fn167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cv, b, cw, cx, cy, cz, ak, cA, al, am, P, F, cB, cC, cD, cE int32
	var G, cF, cG, H, an, ao, ap, g, aq, I, cH, cI, cJ, cK, cL, h int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, Q, cV, cW, cX, ar, k, as int32
	var R, cY, cZ, c0, at, c1, c2, c3, c4, c5, au, av, aw, c6, ax, ay int32
	var l, az, S, c7, c8, c9, aA, da, db, dc, dd, de, df, dg, dh, aB int32
	var n, aC, T, di, dj, dk, aD, dl, dm, dn, do, dp, dq, dr, ds, aE int32
	var o, aF, U, dt, du, dv, aG, dw, dx, dy, dz, V, dA, dB, dC, dD int32
	var aH, J, dE, dF, dG, K, dH, dI, W, dJ, dK, i, f, dL, dM, dN int32
	var dO, dP, dQ, aI, p, aJ, X, dR, dS, dT, aK, dU, dV, dW, dX, dY int32
	var aL, aM, dZ, aN, q, aO, Y, d0, d1, d2, aP, d3, d4, d5, d6, d7 int32
	var d8, d9, aQ, r, j, aR, aS, Z, ea, eb, ec, ed, ee, ef, eg, eh int32
	var ei, ej, ek, el, aT, s, aU, aa, em, en, eo, aV, ep, eq, er, es int32
	var et, eu, aW, t, aX, ab, ev, ew, ex, aY, ey, ez, eA, eB, aZ, eC int32
	var eD int32
	var c, eE, eF, eG, eH, a0, eI, eJ, L, a1, a2, eK, eL, eM, eN, eO int64
	var eP, eQ, eR, a3, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3 int64
	var e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, a4, ff, fg, a5, fh int64
	var fi, a6, a7, fj, fk, fl, fm, fn, fo, fp, fq, a8, a9, u, fr, fs int64
	var ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI int64
	var ba, bb, fJ, bc, fK, fL, fM, fN, fO, fP, fQ, ac, fR, bd, fS, fT int64
	var fU, fV, v, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8 int64
	var f9, ga, gb, gc, gd, be, bf, ge, bg, gf, gg, gh, gi, gj, gk, gl int64
	var gm, gn, bh, bi, ad, gp, gq, gr, gs, gt, ae, gu, gv, gw, w, gx int64
	var gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN int64
	var gO, bj, bk, gP, bl, gQ, gR, gS, bm, bn, gT, gU, bo, bp, gV, gW int64
	var x, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb int64
	var hc, bq, br, hd, bs, he, hf, hg, bt, bu, hh, hi, hj, hk, hl, hm int64
	var bv, bw, hn, ho, af, ag, bx, by, hp, hq, hr, hs, ht, hu, bz, bA int64
	var hv, hw, hx, hy, bB, bC, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI int64
	var hJ, hK, bD, hL, bE, bF, hM, hN, hO, hP, hQ, hR, bG, bH, hS, hT int64
	var bI, bJ, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, y, h4, h5, h6 int64
	var h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, bK int64
	var bL, in, bM, io, ip, iq, ir, is, it, iu, ah, iv, bN, iw, ix, iy int64
	var iz, bO, z, bP, bQ, iA, bR, iB, iC, iD, iE, iF, iG, iH, iI, iJ int64
	var iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, bS, bT, iW, iX int64
	var iY, iZ, bU, i0, i1, bV, A, bW, bX, i2, bY, i3, i4, i5, i6, i7 int64
	var i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn int64
	var jo, jp, bZ, b0, jq, jr, B, js, jt, ju, jv, jw, jx, jy, jz, jA int64
	var jB, jC, jD, jE, jF, jG, jH, jI, jJ, b1, b2, jK, b3, jL, jM, jN int64
	var jO, jP, jQ, jR, b4, b5, ai, jS, jT, jU, C, jV, jW, jX, jY, jZ int64
	var j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, b6, b7, kd int64
	var b8, ke, kf, kg, kh, ki, kj, kk, b9, ca, cb, kl, km, cc int64
	var cd, ce, kn, D, ko, kp, e, kq, kr, ks, kt, ku, N, O, cf, cg float64
	var kv, ch, ci, cj, ck, kw, kx, ky, kz, E, kA, cl, kB, d, kC, kD float64
	var kE, cm, cn, kF, co, cp, kG, kH, aj, cq, kI, cr, cs, kJ, kK, ct float64
	var kL, cu float64
	_, _, _, _, _, _ = cH, cM, cN, c6, dL, dM
	cv = m.G0
	b = cv - 4672
	m.G0 = b
	if 33030144 <= uint32(b+2624) {
		goto L
	}
	cw = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cw-(b+2624)) < 131073 {
		goto L
	}
	Fn935(m, b+2624)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
L:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = c
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = eF
	Fn2643(m, b+2608, b+1984, 94336, 1166120)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(l2))) = eH
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(a0+-1) {
		goto as
	}
	cd = *(*float64)(unsafe.Add(a, uint32(l3)))
	ce = float64(0)
	if base.F64_gt(cd, ce)|base.F64_lt(cd, ce) == 1 {
		goto M
	}
N:
	hJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hK
	Fn746(m, b+2368, b+864)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bD
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = hL
	W = base.I32_wrap_i64(bD)
	if W < 6 {
		goto i
	}
	kB = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	if base.B2i32(W == 7)&base.B2i32(base.I32_trunc_sat_f64_u(kB) == 0) != 0 {
		goto i
	}
	if W|128 == 195 {
		goto i
	}
	bE = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bE
	bF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bF
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hN
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bF
	Fn1158(m, b+2368, b+848, b+832)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = hP
at:
	bG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bG
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bG
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hT
	Fn1199(m, l4, b+816, b+800)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 7
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bI
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dL = base.B2i32(f != 72)
	dM = base.B2i32(f&-129 != 67)
	d = float64(0)
au:
	bJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bJ
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bJ
	if f != 72 {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 1
	kC = *(*float64)(unsafe.Add(a, uint32(l2)))
	dN = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(kC))))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_u(dN)
aw:
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if hZ != 1 {
		goto ax
	}
	kD = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	if base.F64_lt(d, kD) != 0 {
		goto O
	}
ay:
	b9 = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if b9 != 7 {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 2
	kL = *(*float64)(unsafe.Add(a, uint32(l3)))
	aZ = base.I32_trunc_sat_f64_u(kL)
	if aZ != 0 {
		goto aA
	}
	cu = float64(0)
aB:
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = cu
	if aZ != 0 {
		goto P
	}
b:
	cc = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cc
	*(*int64)(unsafe.Add(a, uint32(l0))) = cc
	m.G0 = b + 4672
	return
a:
	return
aC:
	Fn2532(m, 42, 67560)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ak = b + 2368
	cA = 2
	al = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al<<1)+uint32(_consts[20]))))
	P = al * 12
	F = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[21])))
	cB = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[22])))
	if uint32(cB) <= uint32(F) {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[21]))) = F + am
	cC = *(*int32)(unsafe.Add(a, _consts[23]))
	cD = 7
	*(*uint8)(unsafe.Add(a, uint32(cC+int32(uint32(F)>>4)))) = uint8(cD)
	G = F
aE:
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_convert_i32_u(G)
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[1]))
	H = cG + G
	*(*uint16)(unsafe.Add(a, uint32(H)+2)) = uint16(cA)
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(cF)
	*(*int64)(unsafe.Add(a, uint32(H)+4)) = 65536
	an = G + 16
	ao = 2147483647
	if uint32(an) < uint32(ao) {
		goto aF
	}
	ap = ao
aG:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ap
	L = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = L
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = a1
	*(*int64)(unsafe.Add(a, uint32(l3))) = a1
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = base.I32_wrap_i64(L)
	kn = *(*float64)(unsafe.Add(a, uint32(l3)))
	I = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	cH = base.B2i32(I != 72)
	D = float64(0)
aH:
	a2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = a2
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = a2
	if I != 72 {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 1
	ko = *(*float64)(unsafe.Add(a, uint32(l4)))
	cI = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(ko))))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_u(cI)
aJ:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if eN != 1 {
		goto aK
	}
	kp = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	if base.F64_lt(D, kp) == 0 {
		goto Q
	}
aL:
	if I != 72 {
		goto aM
	}
	if base.F64_gt(D, float64(-1)) == 0 {
		goto R
	}
	if base.F64_lt(D, float64(4.294967296e+09)) == 0 {
		goto R
	}
	o = base.I32_trunc_sat_f64_u(D)
aN:
	if 2147483646 < uint32(o) {
		goto S
	}
	if base.F64_ne(D, base.F64_convert_i32_u(o)) != 0 {
		goto S
	}
	ky = *(*float64)(unsafe.Add(a, uint32(l4)))
	aF = base.I32_trunc_sat_f64_u(ky)
	U = g + aF
	dt = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(dt) <= uint32(o) {
		goto j
	}
	du = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if uint32(du) <= uint32(o) {
		goto j
	}
	dv = *(*int32)(unsafe.Add(a, uint32(U)+4))
	x = *(*int64)(unsafe.Add(a, uint32(g+dv+o<<3)))
	if x == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(x) {
		goto aO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = x
k:
	br = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = br
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = hd
	if base.I32_wrap_i64(br) != 0 {
		goto aP
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(aF)
	bs = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bs
	he = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = he
	Fn1614(m, b+2544, b+1104, o)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
aP:
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hg
l:
	V = *(*int32)(unsafe.Add(a, uint32(b)+2568))
	if V < 6 {
		goto m
	}
	kz = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	if base.B2i32(V == 7)&base.B2i32(base.I32_trunc_sat_f64_u(kz) == 0) != 0 {
		goto m
	}
	if V|128 == 195 {
		goto m
	}
	bt = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bt
	bu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bu
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = hi
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bu
	Fn1158(m, b+2368, b+1088, b+1072)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = hk
aQ:
	bv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bv
	bw = 4679434626396061696
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bv
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ho
	Fn1199(m, b+2528, b+1056, b+1040)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b)+2536))
	if dC != 1 {
		goto aR
	}
	if aq == 72 {
		goto aS
	}
	if aq != 0 {
		goto aT
	}
	Fn2532(m, 42, 67560)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	if a0 == 0 {
		goto N
	}
	eI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = eJ
	cz = Fn2518(m, b+1968)
	a = m.M
	if cz == 0 {
		goto N
	}
	goto M
aD:
	cE = Fn2534(m, am, 7)
	a = m.M
	G = cE
	goto aE
aF:
	ap = an
	goto aG
aU:
	Fn2532(m, 42, 67560)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	eL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = eM
	Fn1721(m, b+2576, b+1952)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto aJ
Q:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cM = base.B2i32(h != 72)
	cN = base.B2i32(h&-129 != 67)
	e = float64(0)
aV:
	*(*float64)(unsafe.Add(a, uint32(l4))) = e
	a3 = 1
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = a3
	eS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = eS
	if h != 72 {
		goto aW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 1
	kq = *(*float64)(unsafe.Add(a, uint32(l2)))
	cO = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(kq))))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_u(cO)
aX:
	eX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if eX != 1 {
		goto T
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if eY != 1 {
		goto T
	}
	kr = *(*float64)(unsafe.Add(a, uint32(l4)))
	ks = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	if base.F64_lt(kr, ks) != 0 {
		goto U
	}
	goto b
aK:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = eR
	cK = Fn2637(m, b+1936, b+1920)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK == -1 {
		goto aL
	}
	goto Q
aY:
	Fn2532(m, 42, 67560)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	eT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = eU
	Fn1721(m, b+2368, b+1904)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = eW
	goto aX
U:
	e3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = e6
	Fn2643(m, b+2464, b+1856, 67016, 1469672)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = fc
	Fn1714(m, b+2432, b+1840, b+1824)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fe
	Fn2643(m, b+2416, b+1808, 4392, 1469744)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+2424))
	if Q < 6 {
		goto n
	}
	kt = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	if base.B2i32(Q == 7)&base.B2i32(base.I32_trunc_sat_f64_u(kt) == 0) != 0 {
		goto n
	}
	if Q|128 == 195 {
		goto n
	}
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = a4
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fg
	a5 = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = a4
	Fn1158(m, b+2400, b+1792, b+1776)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
aZ:
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = a6
	a7 = 4679434626396061696
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = a6
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fk
	Fn1199(m, b+2384, b+1760, b+1744)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fo = *(*int64)(unsafe.Add(a, uint32(l3)))
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fn
	Fn1713(m, b+2368, b+1728, b+1712, b+1696)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = a8
	if h != 72 {
		goto a0
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto V
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto V
	}
	k = base.I32_trunc_sat_f64_u(e)
a1:
	if 2147483646 < uint32(k) {
		goto W
	}
	if base.F64_ne(e, base.F64_convert_i32_u(k)) != 0 {
		goto W
	}
	ku = *(*float64)(unsafe.Add(a, uint32(l2)))
	as = base.I32_trunc_sat_f64_u(ku)
	R = g + as
	cY = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(cY) <= uint32(k) {
		goto o
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(cZ) <= uint32(k) {
		goto o
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	u = *(*int64)(unsafe.Add(a, uint32(g+c0+k<<3)))
	if u == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(u) {
		goto a2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = u
p:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bb
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = fJ
	if base.I32_wrap_i64(bb) != 0 {
		goto a3
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(as)
	bc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bc
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fK
	Fn1614(m, b+2368, b+1584, k)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = fM
a3:
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = fO
q:
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fQ
	Fn2643(m, b+2368, b+1568, 94352, 1166192)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ac
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = fR
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	N = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	O = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	if ac != 1 {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 2
	au = base.B2i32(bd != 1) | base.F64_ne(O, N)
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_u(au)
	if au != 0 {
		goto d
	}
r:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ad
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gp
	if 1 < uint64(ad+-1) {
		goto a5
	}
	ch = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	ci = float64(0)
	if base.F64_gt(ch, ci)|base.F64_lt(ch, ci) == 1 {
		goto X
	}
s:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ae
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = gu
	if 1 < uint64(ae+-1) {
		goto a6
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	ck = float64(0)
	if base.F64_gt(cj, ck)|base.F64_lt(cj, ck) == 1 {
		goto Y
	}
t:
	gV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = gW
	kx = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	e = base.F64_add(kx, float64(1))
	goto aV
T:
	eZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = e2
	cQ = Fn2637(m, b+1888, b+1872)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ != -1 {
		goto b
	}
	goto U
n:
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = fi
	goto aZ
o:
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ba
	goto p
a0:
	if h&-129 != 67 {
		goto a7
	}
	fx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fA
	Fn1117(m, b+2368, b+1648, b+1632)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = fC
	goto q
V:
	if base.F64_gt(e, float64(0)) != 0 {
		goto a8
	}
	ar = 0
a9:
	k = ar
	goto a1
a8:
	ar = -1
	goto a9
W:
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fu
	Fn1714(m, b+2368, b+1616, b+1600)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = fw
	goto q
a2:
	if u&4398046511104 != 0 {
		at = b + 2368
		*(*int64)(unsafe.Add(a, uint32(at)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(at))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto p
a7:
	fD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fG
	Fn1714(m, b+2368, b+1680, b+1664)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = fI
	goto q
e:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+2472))
	if dq == 0 {
		goto aY
	}
	bm = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bm
	bn = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bn
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bn
	Fn1562(m, b+2368, b+1232, 94368, b+1216, 1166336, 1)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bo
	goto t
f:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bk
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = gP
	if base.I32_wrap_i64(bk) != 0 {
		goto ba
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u(aC)
	bl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bl
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gQ
	Fn1614(m, b+2448, b+1248, n)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
ba:
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = gS
	goto e
u:
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bj
	goto f
bb:
	Fn2532(m, 42, 67560)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if h != 72 {
		goto bc
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto Z
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto Z
	}
	l = base.I32_trunc_sat_f64_u(e)
bd:
	if 2147483646 < uint32(l) {
		goto aa
	}
	if base.F64_ne(e, base.F64_convert_i32_u(l)) != 0 {
		goto aa
	}
	kv = *(*float64)(unsafe.Add(a, uint32(l2)))
	az = base.I32_trunc_sat_f64_u(kv)
	S = g + az
	c7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(c7) <= uint32(l) {
		goto v
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if uint32(c8) <= uint32(l) {
		goto v
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	v = *(*int64)(unsafe.Add(a, uint32(g+c9+l<<3)))
	if v == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(v) {
		goto be
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = v
w:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bf
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = ge
	if base.I32_wrap_i64(bf) != 0 {
		goto bf
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(az)
	bg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bg
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gf
	Fn1614(m, b+2368, b+1424, l)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = gh
bf:
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gj
x:
	de = *(*int32)(unsafe.Add(a, uint32(b)+2504))
	if de == 0 {
		goto bb
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gn
	Fn1562(m, b+2368, b+1408, 94352, b+1392, 1166264, 1)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bh
	goto r
a4:
	av = base.I32_wrap_i64(bd)
	aw = base.I32_wrap_i64(ac)
	if aw&-129 != 67 {
		goto bg
	}
	if av&-129 == 67 {
		goto bh
	}
bg:
	if aw == av {
		goto bi
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4607182418800017408
	goto d
bh:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fV
	ax = Fn2625(m, b+1552, b+1536)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 2
	if ax != 0 {
		goto bj
	}
	cg = float64(1)
bk:
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = cg
	if ax != 0 {
		goto r
	}
	goto d
bi:
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 2
	c6 = base.B2i32(base.I32_trunc_sat_f64_u(O) != base.I32_trunc_sat_f64_u(N))
	if base.I32_trunc_sat_f64_u(O) != base.I32_trunc_sat_f64_u(N) {
		goto bl
	}
	cf = float64(0)
bm:
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = cf
	if base.I32_trunc_sat_f64_u(O) != base.I32_trunc_sat_f64_u(N) {
		goto d
	}
	goto r
bl:
	cf = float64(1)
	goto bm
bj:
	cg = float64(0)
	goto bk
v:
	be = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = be
	goto w
bc:
	if h&-129 != 67 {
		goto bn
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = f5
	Fn1117(m, b+2368, b+1488, b+1472)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = f7
	goto x
Z:
	if base.F64_gt(e, float64(0)) != 0 {
		goto bo
	}
	ay = 0
bp:
	l = ay
	goto bd
bo:
	ay = -1
	goto bp
aa:
	fW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fZ
	Fn1714(m, b+2368, b+1456, b+1440)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = f1
	goto x
be:
	if v&4398046511104 != 0 {
		aA = b + 2368
		*(*int64)(unsafe.Add(a, uint32(aA)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aA))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto w
bn:
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = gb
	Fn1714(m, b+2368, b+1520, b+1504)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gd
	goto x
X:
	gs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gt
	goto s
a5:
	if ad == 0 {
		goto s
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gr
	dg = Fn2518(m, b+1376)
	a = m.M
	if dg == 0 {
		goto s
	}
	goto X
Y:
	if h != 72 {
		goto bq
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto ab
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto ab
	}
	n = base.I32_trunc_sat_f64_u(e)
br:
	if 2147483646 < uint32(n) {
		goto ac
	}
	if base.F64_ne(e, base.F64_convert_i32_u(n)) != 0 {
		goto ac
	}
	kw = *(*float64)(unsafe.Add(a, uint32(l2)))
	aC = base.I32_trunc_sat_f64_u(kw)
	T = g + aC
	di = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(di) <= uint32(n) {
		goto u
	}
	dj = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(dj) <= uint32(n) {
		goto u
	}
	dk = *(*int32)(unsafe.Add(a, uint32(T)+4))
	w = *(*int64)(unsafe.Add(a, uint32(g+dk+n<<3)))
	if w == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(w) {
		goto bs
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = w
	goto f
a6:
	if ae == 0 {
		goto t
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gw
	dh = Fn2518(m, b+1360)
	a = m.M
	if dh == 0 {
		goto t
	}
	goto Y
bq:
	if h&-129 != 67 {
		goto bt
	}
	gD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gG
	Fn1117(m, b+2368, b+1312, b+1296)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = gI
	goto e
ab:
	if base.F64_gt(e, float64(0)) != 0 {
		goto bu
	}
	aB = 0
bv:
	n = aB
	goto br
bu:
	aB = -1
	goto bv
ac:
	gx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gA
	Fn1714(m, b+2368, b+1280, b+1264)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = gC
	goto e
bs:
	if w&4398046511104 != 0 {
		aD = b + 2368
		*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto f
bt:
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gM
	Fn1714(m, b+2368, b+1344, b+1328)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = gO
	goto e
j:
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bq
	goto k
aM:
	if I&-129 != 67 {
		goto bw
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = g4
	Fn1117(m, b+2368, b+1168, b+1152)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = g6
	goto l
R:
	if base.F64_gt(D, float64(0)) != 0 {
		goto bx
	}
	aE = 0
by:
	o = aE
	goto aN
bx:
	aE = -1
	goto by
S:
	gX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = g0
	Fn1714(m, b+2560, b+1136, b+1120)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto l
aO:
	if x&4398046511104 != 0 {
		aG = b + 2368
		*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto k
bw:
	g7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ha
	Fn1714(m, b+2368, b+1200, b+1184)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hc
	goto l
m:
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = hm
	goto aQ
y:
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = hI
	kA = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	cl = base.F64_add(kA, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = cl
	D = cl
	goto aH
aR:
	if L&4294967295 == 0 {
		goto aU
	}
	bB = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bB
	bC = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bC
	hz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hA = *(*int64)(unsafe.Add(a, uint32(l3)))
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = hA
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = hz
	Fn1157(m, b+2368, b+1024, b+1008, b+992)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = hE
	K = b + 2480
	goto y
aT:
	bz = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bz
	bA = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bA
	hv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bz
	Fn1157(m, b+2496, b+912, b+896, b+880)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	K = b + 2496
	goto y
aS:
	E = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	if base.F64_gt(E, float64(-1)) == 0 {
		goto ad
	}
	if base.F64_lt(E, float64(4.294967296e+09)) == 0 {
		goto ad
	}
	J = base.I32_trunc_sat_f64_u(E)
bz:
	if 2147483646 < uint32(J) {
		goto ae
	}
	if base.F64_ne(E, base.F64_convert_i32_u(J)) != 0 {
		goto ae
	}
	af = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = af
	ag = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = af
	Fn2609(m, base.I32_trunc_sat_f64_u(kn), J, b+928)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = ag
bA:
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = hu
	K = b + 2496
	goto y
ad:
	if base.F64_gt(E, float64(0)) != 0 {
		goto bB
	}
	aH = 0
bC:
	J = aH
	goto bz
bB:
	aH = -1
	goto bC
ae:
	bx = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bx
	by = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = by
	hp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bx
	Fn1157(m, b+2480, b+976, b+960, b+944)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto bA
i:
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = hR
	goto at
av:
	hV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hW
	Fn1721(m, b+2368, b+784)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = hY
	goto aw
O:
	if f != 72 {
		goto bD
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto af
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto af
	}
	p = base.I32_trunc_sat_f64_u(d)
bE:
	if 2147483646 < uint32(p) {
		goto ag
	}
	if base.F64_ne(d, base.F64_convert_i32_u(p)) != 0 {
		goto ag
	}
	kE = *(*float64)(unsafe.Add(a, uint32(l2)))
	aJ = base.I32_trunc_sat_f64_u(kE)
	X = i + aJ
	dR = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(dR) <= uint32(p) {
		goto z
	}
	dS = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if uint32(dS) <= uint32(p) {
		goto z
	}
	dT = *(*int32)(unsafe.Add(a, uint32(X)+4))
	y = *(*int64)(unsafe.Add(a, uint32(i+dT+p<<3)))
	if y == 0 {
		goto z
	}
	if 18444492273895866367 < uint64(y) {
		goto bF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = y
A:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bL
	in = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = in
	if base.I32_wrap_i64(bL) != 0 {
		goto bG
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = base.F64_convert_i32_u(aJ)
	bM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bM
	io = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = io
	Fn1614(m, b+2368, b+608, p)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = iq
bG:
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = is
B:
	it = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = iu
	Fn2643(m, b+2368, b+592, 4392, 1166408)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ah
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = iv
	bN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cm = *(*float64)(unsafe.Add(a, uint32(l4)))
	cn = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	if ah != 1 {
		goto bH
	}
	if bN != 1 {
		goto c
	}
	if base.F64_ne(cn, cm) != 0 {
		goto c
	}
ah:
	if f != 72 {
		goto bI
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto ai
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto ai
	}
	q = base.I32_trunc_sat_f64_u(d)
bJ:
	if 2147483646 < uint32(q) {
		goto aj
	}
	if base.F64_ne(d, base.F64_convert_i32_u(q)) != 0 {
		goto aj
	}
	kF = *(*float64)(unsafe.Add(a, uint32(l2)))
	aO = base.I32_trunc_sat_f64_u(kF)
	Y = i + aO
	d0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(d0) <= uint32(q) {
		goto bK
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(q) < uint32(d1) {
		goto bL
	}
bK:
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bO
g:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bQ
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = iA
	if base.I32_wrap_i64(bQ) != 0 {
		goto bM
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(aO)
	bR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bR
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = iB
	Fn1614(m, b+2512, b+448, q)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
bM:
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = iD
C:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+2536))
	if d7 == 0 {
		goto bN
	}
	bS = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bS
	bT = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bT
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = iX
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bT
	Fn1562(m, b+2368, b+432, 94352, b+416, 1166480, 1)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = iZ
	bU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(bU+-1) {
		goto bO
	}
	co = *(*float64)(unsafe.Add(a, uint32(l5)))
	cp = float64(0)
	if base.F64_gt(co, cp)|base.F64_lt(co, cp) == 1 {
		goto ak
	}
	goto b
ax:
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = h3
	dP = Fn2637(m, b+768, b+752)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if dP != -1 {
		goto ay
	}
	goto O
z:
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bK
	goto A
bD:
	if f&-129 != 67 {
		goto bP
	}
	ia = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = id
	Fn1117(m, b+2368, b+672, b+656)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = ig
	goto B
af:
	if base.F64_gt(d, float64(0)) != 0 {
		goto bQ
	}
	aI = 0
bR:
	p = aI
	goto bE
bQ:
	aI = -1
	goto bR
ag:
	h4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = h7
	Fn1714(m, b+2368, b+640, b+624)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = h9
	goto B
bF:
	if y&4398046511104 != 0 {
		aK = b + 2368
		*(*int64)(unsafe.Add(a, uint32(aK)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto A
bP:
	ih = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ik
	Fn1714(m, b+2368, b+704, b+688)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = im
	goto B
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 2
	el = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	kH = *(*float64)(unsafe.Add(a, uint32(l3)))
	aj = base.F64_convert_i32_u(base.B2i32(el != 7) | base.B2i32(base.I32_trunc_sat_f64_u(kH) != 0))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = aj
	cq = float64(0)
	if base.F64_gt(aj, cq)|base.F64_lt(aj, cq) != 0 {
		goto bS
	}
	if f != 72 {
		goto bT
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto al
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto al
	}
	s = base.I32_trunc_sat_f64_u(d)
bU:
	if 2147483646 < uint32(s) {
		goto am
	}
	if base.F64_ne(d, base.F64_convert_i32_u(s)) != 0 {
		goto am
	}
	kI = *(*float64)(unsafe.Add(a, uint32(l2)))
	aU = base.I32_trunc_sat_f64_u(kI)
	aa = i + aU
	em = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(em) <= uint32(s) {
		goto D
	}
	en = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if uint32(en) <= uint32(s) {
		goto D
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	B = *(*int64)(unsafe.Add(a, uint32(i+eo+s<<3)))
	if B == 0 {
		goto D
	}
	if 18444492273895866367 < uint64(B) {
		goto bV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = B
E:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = b2
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = jK
	if base.I32_wrap_i64(b2) != 0 {
		goto bW
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(aU)
	b3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b3
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jL
	Fn1614(m, b+2368, b+144, s)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = jN
bW:
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = jP
F:
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jR
	Fn2643(m, b+2368, b+128, 88216, 1166624)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = b4
bS:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ai
	jS = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = jS
	if 1 < uint64(ai+-1) {
		goto bX
	}
	cr = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	cs = float64(0)
	if base.F64_gt(cr, cs)|base.F64_lt(cr, cs) != 1 {
		goto G
	}
an:
	kj = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = kk
	kK = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	ct = base.F64_add(kK, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = ct
	d = ct
	goto au
bH:
	aL = base.I32_wrap_i64(bN)
	aM = base.I32_wrap_i64(ah)
	if aM&-129 != 67 {
		goto bY
	}
	if aL&-129 == 67 {
		goto bZ
	}
bY:
	if aM != aL {
		goto c
	}
	if base.I32_trunc_sat_f64_u(cn) == base.I32_trunc_sat_f64_u(cm) {
		goto ah
	}
	goto c
bZ:
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = iz
	dZ = Fn2625(m, b+576, b+560)
	a = m.M
	if dZ == 0 {
		goto c
	}
	goto ah
bI:
	if f&-129 != 67 {
		goto b0
	}
	iK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iN
	Fn1117(m, b+2368, b+512, b+496)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = iP
	goto C
ai:
	if base.F64_gt(d, float64(0)) != 0 {
		goto b1
	}
	aN = 0
b2:
	q = aN
	goto bJ
b1:
	aN = -1
	goto b2
aj:
	iE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = iH
	Fn1714(m, b+2368, b+480, b+464)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = iJ
	goto C
bL:
	d2 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	z = *(*int64)(unsafe.Add(a, uint32(i+d2+q<<3)))
	if z == 0 {
		bP = 0
		*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bP
		*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bP
		goto g
	}
	if !(18444492273895866367 < uint64(z)) {
		*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+2368)) = z
		goto g
	}
	if z&4398046511104 != 0 {
		aP = b + 2368
		*(*int64)(unsafe.Add(a, uint32(aP)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aP))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto g
b0:
	iQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = iT
	Fn1714(m, b+2368, b+544, b+528)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = iV
	goto C
b3:
	Fn2532(m, 42, 67560)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	Fn2532(m, 42, 67560)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	if f != 72 {
		goto b4
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto ao
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto ao
	}
	r = base.I32_trunc_sat_f64_u(d)
b5:
	if 2147483646 < uint32(r) {
		goto ap
	}
	if base.F64_ne(d, base.F64_convert_i32_u(r)) != 0 {
		goto ap
	}
	j = b + 2368
	kG = *(*float64)(unsafe.Add(a, uint32(l2)))
	aR = base.I32_trunc_sat_f64_u(kG)
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = aS + aR
	ea = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(ea) <= uint32(r) {
		goto b6
	}
	eb = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if uint32(r) < uint32(eb) {
		goto b7
	}
b6:
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bV
	*(*int64)(unsafe.Add(a, uint32(j))) = bV
h:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bX
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = i2
	if base.I32_wrap_i64(bX) != 0 {
		goto b8
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(aR)
	bY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bY
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i3
	Fn1614(m, b+2368, b+288, r)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = i5
b8:
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = i7
H:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+2520))
	if eh == 0 {
		goto b3
	}
	bZ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bZ
	b0 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = b0
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jr
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b0
	Fn1562(m, b+2368, b+272, 94368, b+256, 1166552, 1)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto b
bO:
	if bU == 0 {
		goto b
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i1
	d9 = Fn2518(m, b+400)
	a = m.M
	if d9 == 0 {
		goto b
	}
	goto ak
b4:
	if f&-129 != 67 {
		goto b9
	}
	je = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = jh
	Fn1117(m, b+2368, b+352, b+336)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = jj
	goto H
ao:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ca
	}
	aQ = 0
cb:
	r = aQ
	goto b5
ca:
	aQ = -1
	goto cb
ap:
	i8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jb
	Fn1714(m, b+2368, b+320, b+304)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = jd
	goto H
b7:
	ec = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	A = *(*int64)(unsafe.Add(a, uint32(aS+ec+r<<3)))
	if A == 0 {
		bW = 0
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = bW
		*(*int64)(unsafe.Add(a, uint32(j))) = bW
		goto h
	}
	if !(18444492273895866367 < uint64(A)) {
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(j))) = A
		goto h
	}
	if A&4398046511104 != 0 {
		Fn2513(m, j, A)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto h
b9:
	jk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jn
	Fn1714(m, b+2368, b+384, b+368)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = jp
	goto H
D:
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = b1
	goto E
bT:
	if f&-129 != 67 {
		goto cc
	}
	jy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = jB
	Fn1117(m, b+2368, b+208, b+192)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = jD
	goto F
al:
	if base.F64_gt(d, float64(0)) != 0 {
		goto cd
	}
	aT = 0
ce:
	s = aT
	goto bU
cd:
	aT = -1
	goto ce
am:
	js = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jv
	Fn1714(m, b+2368, b+176, b+160)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = jx
	goto F
bV:
	if B&4398046511104 != 0 {
		aV = b + 2368
		*(*int64)(unsafe.Add(a, uint32(aV)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aV))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto E
cc:
	jE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jH
	Fn1714(m, b+2368, b+240, b+224)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = jJ
	goto F
G:
	if f != 72 {
		goto cf
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto aq
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto aq
	}
	t = base.I32_trunc_sat_f64_u(d)
cg:
	if 2147483646 < uint32(t) {
		goto ar
	}
	if base.F64_ne(d, base.F64_convert_i32_u(t)) != 0 {
		goto ar
	}
	kJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	aX = base.I32_trunc_sat_f64_u(kJ)
	ab = i + aX
	ev = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(ev) <= uint32(t) {
		goto I
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if uint32(ew) <= uint32(t) {
		goto I
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	C = *(*int64)(unsafe.Add(a, uint32(i+ex+t<<3)))
	if C == 0 {
		goto I
	}
	if 18444492273895866367 < uint64(C) {
		goto ch
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = C
J:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = b7
	kd = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = kd
	if base.I32_wrap_i64(b7) != 0 {
		goto ci
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(aX)
	b8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b8
	ke = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b))) = ke
	Fn1614(m, b+2512, b, t)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
ci:
	kf = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = kg
K:
	kh = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ki
	goto an
bX:
	if ai == 0 {
		goto G
	}
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jU
	eu = Fn2518(m, b+112)
	a = m.M
	if eu != 0 {
		goto an
	}
	goto G
I:
	b6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = b6
	goto J
cf:
	if f&-129 != 67 {
		goto cj
	}
	j1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j4
	Fn1117(m, b+2368, b+64, b+48)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = j6
	goto K
aq:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ck
	}
	aW = 0
cl:
	t = aW
	goto cg
ck:
	aW = -1
	goto cl
ar:
	jV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jY
	Fn1714(m, b+2368, b+32, b+16)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = j0
	goto K
ch:
	if C&4398046511104 != 0 {
		aY = b + 2368
		*(*int64)(unsafe.Add(a, uint32(aY)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aY))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto J
cj:
	j7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ka
	Fn1714(m, b+2368, b+96, b+80)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	kb = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = kc
	goto K
P:
	ca = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ca
	cb = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = cb
	kl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	km = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = km
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = kl
	Fn1562(m, b+2368, b+736, 94352, b+720, 1166696, 1)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto b
az:
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = 4607182418800017408
	if b9 == 0 {
		goto aC
	}
	goto P
aA:
	cu = float64(1)
	goto aB
}
func Fn334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var eR, b, eS, eT, eU, eV, ba, bb, bc, aj, N, eW, eX, eY, H, O int32
	var bd, eZ, be, e0, ak, bf, bg, e1, e2, bh, e3, e4, e5, e6, e7, e8 int32
	var e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, al, fj, fk, fl, s, d int32
	var fm, fn, bi, bj, bk, I, fo, bl, bm, fp, fq, bn, bo, bp, bq, fr int32
	var br, bs, bt, bu, fs, ft, fu, fv, fw, fx, fy, bv, fz, bw, bx, am int32
	var P, fA, fB, fC, fD, Q, fE, fF, R, by, bz, bA, h, fG, fH, bB int32
	var bC, fI, fJ, n, fK, J, an, bD, ao, fL, fM, fN, ap, aq, ar, fO int32
	var fP, bE, bF, fQ, fR, fS, S, bG, fT, T, fU, bH, bI, fV, fW, bJ int32
	var bK, fX, U, bL, fY, fZ, f0, f1, f2, bM, f3, bN, bO, as, V, f4 int32
	var f5, f6, f7, W, f8, f9, X, bP, bQ, bR, f, ga, at, bS, gb, gc int32
	var o, gd, K, au, bT, av, ge, gf, gg, aw, ax, ay, gh, gi, bU, bV int32
	var gj, gk, gl, gm, az, gn, gp, bW, bX, bY, gq, bZ, b0, gr, gs, b1 int32
	var b2, gt, b3, b4, gu, gv, aA, gw, gx, gy, gz, gA, gB, gC, gD, gE int32
	var gF, gG, gH, gI, b5, gJ, b6, b7, aB, Y, gK, gL, gM, gN, Z, gO int32
	var gP, aa, b8, b9, ca, g, gQ, cb, cc, gR, gS, p, gT, L, aC, cd int32
	var aD, gU, gV, gW, aE, aF, aG, gX, gY, ce, cf, gZ, g0, g1, g2, g3 int32
	var g4, cg, ch, ci, cj, ck, cl, g5, g6, cm, cn, co, cp, g7, g8, g9 int32
	var cq, cr, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn int32
	var ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, cs, ct, aH, ab, hy, hz int32
	var hA, hB, C, cu, hC, ac, hD, hE, hF int32
	var c, hG, hH, aI, hI, cv, cw, cx, cy, cz, cA, cB, ad, cC, q, cD int64
	var cE, cF, hJ, cG, cH, j, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT int64
	var cI, cJ, hU, hV, aJ, cK, cL, hW, hX, cM, cN, hY, hZ, h0, h1, h2 int64
	var h3, h4, h5, h6, h7, h8, h9, ia, ib, cO, ic, id, ie, ig, ih, ii int64
	var ij, cP, cQ, ik, il, im, in, io, ip, cR, cS, cT, iq, ir, is, it int64
	var iu, iv, aK, aL, aM, aN, iw, ix, aO, cU, iy, iz, cV, iA, iB, iC int64
	var aP, iD, cW, iE, iF, iG, iH, cX, iI, iJ, cY, iK, iL, cZ, iM, iN int64
	var iO, iP, r, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, ae, c0 int64
	var c1, i1, c2, i2, i3, i4, i5, i6, i7, i8, i9, c3, ja, jb, jc, jd int64
	var c4, je, jf, jg, jh, ji, jj, c5, c6, c7, jk, jl, jm, jn, jo, jp int64
	var c8, jq, jr, js, jt, ju, jv, jw, jx, jy, c9, jz, aQ, da, db, jA int64
	var dc, jB, jC, jD, jE, jF, dd, de, jG, jH, jI, jJ, jK, jL, jM, jN int64
	var jO, df, dg, jP, jQ, dh, jR, jS, jT, jU, jV, di, jW, jX, jY, dj int64
	var jZ, j0, j1, j2, j3, j4, j5, j6, j7, af, j8, j9, ka, kb, kc, kd int64
	var ke, kf, kg, kh, aR, ki, kj, kk, kl, dk, dl, ag, km, kn, ko, kp int64
	var kq, kr, ks, kt, ku, kv, kw, kx, dm, dn, ky, kz, kA, kB, kC, kD int64
	var kE, kF, do, kG, kH, dp, kI, dq, dr, kJ, ds, kK, kL, kM, kN, kO int64
	var dt, du, kP, kQ, kR, kS, kT, kU, kV, kW, dv, dw, kX, kY, dx, kZ int64
	var k0, k1, dy, k2, k3, k4, k5, k6, dz, k7, k8, k9, la, dA, dB, dC int64
	var dD, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp int64
	var dE, dF, ah, lq, lr, ls, lt, dG, lu, lv, dH, dI, lw, lx, ly, lz int64
	var lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP int64
	var dJ, lQ, lR, lS, lT, lU, lV, lW, lX, dK, dL, dM, lY, lZ, l5, l6 int64
	var l7, l8, dN, dO, l9, ma, dP, dQ int64
	var mb, l, mc, md, me, t, i, D, dR, aS, dS, e, dT, dU, dV, mf float64
	var u, dW, aT, dX, dY, aU, dZ, d0, d1, mg, v, d2, aV, d3, d4, aW float64
	var d5, d6, d7, d8, E, mh, mi, mj, mk, ml, mm, aX, d9, ea, mn, w float64
	var eb, aY, ec, mo, x, ed, aZ, ee, a0, ef, eg, eh, ei, mp, mq, mr float64
	var ms, mt, mu, mv, mw, F, ej, a1, ek, mx, y, el, a2, em, en, my float64
	var z, eo, a3, ep, mz, A, eq, a4, er, es, ai, mA, mB, et, eu, a5 float64
	var ev, mC, mD, ew, ex, mE, mF, mG, mH, G, ey, a6, ez, eA, a7, eB float64
	var eC, mI, B, eD, a8, eE, eF, a9, eG, eH, k, mJ, eI, eJ, mK, mL float64
	var eK, eL, eM, eN, eO, eP, eQ float64
	_, _ = fu, fV
	eR = m.G0
	b = eR - 4752
	m.G0 = b
	if 33030144 <= uint32(b+2688) {
		goto l
	}
	eS = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(eS-(b+2688)) < 131073 {
		goto l
	}
	Fn935(m, b+2688)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
l:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = c
	hG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = hH
	Fn2643(m, b+2656, b+1952, 88816, 1273832)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = aI
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = hI
	switch base.I32_wrap_i64(aI) {
	case 0:
		goto A
	default:
	case 7:
		goto B
	}
C:
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = hP
	Fn1562(m, b+4736, b+1776, 89168, b+1760, 1273904, 1)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = hT
	Fn2643(m, b+4736, b+1744, 88800, 1273976)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = cI
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = hV
	Fn2643(m, b+4736, b+1728, 68600, 1274048)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = aJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = cK
	cL = aJ & 4294967295
	if cL != 7 {
		goto D
	}
	mc = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	if base.I32_trunc_sat_f64_u(mc) == 0 {
		goto E
	}
D:
	fa = *(*int32)(unsafe.Add(a, uint32(b)+2648))
	if fa != 7 {
		goto F
	}
	md = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	if base.I32_trunc_sat_f64_u(md) == 0 {
		goto G
	}
F:
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = hX
	Fn2643(m, b+4736, b+1712, 4208, 1274120)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = cN
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = h1
	Fn2643(m, b+2592, b+1696, 4208, 1274192)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(b)+2664))
	if fd == 0 {
		goto H
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = h5
	Fn1562(m, b+2576, b+1680, 4208, b+1664, 1274264, 1)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	if cL == 0 {
		goto I
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = h9
	Fn1562(m, b+4736, b+1648, 4208, b+1632, 1274336, 1)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
G:
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ib
	cO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = cO
	ic = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = ic
	if base.I32_wrap_i64(cO) == 0 {
		goto J
	}
	id = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ih
	Fn1562(m, b+4736, b+1616, 88800, b+1600, 1274408, 1)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = ij
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = cP
	cQ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cQ
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = il
	Fn1562(m, b+4736, b+1584, 68600, b+1568, 1274480, 1)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = in
E:
	io = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ip
	Fn2643(m, b+4736, b+1552, 88784, 1274552)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = cR
	me = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	al = base.I32_trunc_sat_f64_u(me)
	cT = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2648)))
	if cT != 7 {
		goto m
	}
	if al != 0 {
		goto m
	}
	fj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fj == 0 {
		goto K
	}
	iq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = it
	Fn1562(m, b+4736, b+112, 87936, b+96, 1274624, 1)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	dK = aI & 4294967295
L:
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 2
	if al != 0 {
		goto M
	}
	eQ = float64(1)
N:
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = eQ
	if al != 0 {
		goto n
	}
	if base.I32_wrap_i64(dK) == 0 {
		goto O
	}
	dL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = dL
	dM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = dM
	lY = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = lZ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dM
	Fn1562(m, b+4736, b+80, 88040, b+64, 1277000, 1)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = l6
n:
	hx = 2
	cs = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(cs<<1)+uint32(_consts[20]))))
	aH = cs * 12
	ab = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[21])))
	hy = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[22])))
	if uint32(hy) <= uint32(ab) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[21]))) = ab + ct
	hz = *(*int32)(unsafe.Add(a, _consts[23]))
	hA = 72
	*(*uint8)(unsafe.Add(a, uint32(hz+int32(uint32(ab)>>4)))) = uint8(hA)
	C = ab
Q:
	cu = 0
	hC = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = hC + C
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = cu
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = hx
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = C + 16
	*(*int32)(unsafe.Add(a, uint32(ac))) = cu
	l7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l8
	Fn2643(m, b+4736, b+48, 87936, 1277072)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dN
	Fn2609(m, C, 0, b+32)
	a = m.M
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ma
	Fn2643(m, b+4736, b+16, 89152, 1277144)
	a = m.M
	hE = m.ExcPending
	if hE == 0 {
		dP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
		*(*int64)(unsafe.Add(a, uint32(b)+2600)) = dP
		dQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
		*(*int64)(unsafe.Add(a, uint32(b)+2592)) = dQ
		*(*int64)(unsafe.Add(a, uint32(b))) = dQ
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = dP
		Fn2609(m, C, 1, b)
		a = m.M
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(C)
		m.G0 = b + 4752
		return
	}
a:
	return
A:
	Fn2532(m, 42, 67560)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	mb = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	if base.I32_trunc_sat_f64_u(mb) != 0 {
		goto C
	}
	eV = *(*int32)(unsafe.Add(a, _consts[1]))
	ba = 72
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<1)+uint32(_consts[20]))))
	aj = bb * 12
	N = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[21])))
	eW = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[22])))
	if uint32(eW) <= uint32(N) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[21]))) = N + bc
	eX = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*uint8)(unsafe.Add(a, uint32(eX+int32(uint32(N)>>4)))) = uint8(ba)
	H = N
S:
	O = eV + H
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = H + 16
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	cv = 4644178786051424256
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = cv
	cw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cv
	bd = b + 1936
	l = *(*float64)(unsafe.Add(a, uint32(bd)))
	cx = *(*int64)(unsafe.Add(a, uint32(bd)+8))
	cy = cx + -1
	if 3 < uint64(cy) {
		goto f
	}
	switch base.I32_wrap_i64(cy) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto T
	}
	cz = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(cz) {
		goto U
	}
	cA = cz
V:
	ad = cA
o:
	e1 = 0
	e2 = *(*int32)(unsafe.Add(a, _consts[1]))
	bh = e2 + H
	*(*int32)(unsafe.Add(a, uint32(bh))) = 1
	if ad == 0 {
		goto W
	}
	cC = ad
X:
	*(*int64)(unsafe.Add(a, uint32(bh+e1)+16)) = cC
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = q
	cD = 4644178786051424256
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = cD
	cE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = cE
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = base.F64_convert_i32_u(H)
	cF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cF
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = hJ
	Fn798(m, b+4736, b+1920, b+1904, b+1888, b+1872)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = cH
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = j
	Fn1015(m, b+2240, b+1856, b+1840, b+1824, b+1808)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = hL
	Fn2530(m, b+1792)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	eY = Fn2534(m, bc, ba)
	a = m.M
	H = eY
	goto S
f:
	ad = cx<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto o
T:
	if base.F64_ge(l, float64(0)) == 0 {
		goto Y
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto f
	}
Y:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto p
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto p
	}
	bg = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
Z:
	ad = base.I64_extend_i32_u(bg) | -2212217395085312
	goto o
U:
	cA = 9221120237041090560
	goto V
p:
	eZ = 0
	be = Fn2512(m, eZ, 4)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = be + e0
	cB = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(ak))) = base.F64_lt(l, float64(0))
	if uint64(cB) < 4294967296 {
		goto aa
	}
	bf = 2
ab:
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = bf
	bg = be
	goto Z
aa:
	bf = 1
	goto ab
W:
	cC = -2243003720663040
	goto X
O:
	Fn2532(m, 42, 67560)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	lW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = lX
	Fn2530(m, b+256)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn2532(m, 42, 67560)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn2532(m, 42, 67560)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn2532(m, 42, 67560)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn2532(m, 42, 67560)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = iv
	Fn2643(m, b+4736, b+1536, 4208, 1274696)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = aL
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(l3))) = aL
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = aM
	aN = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = aL
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	d = s + l1
	t = base.F64_convert_i32_u(l1)
	i = float64(0)
b:
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ix
	Fn2643(m, b+4736, b+1520, 90368, 1274768)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = aO
	cU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aO
	if aO == 1 {
		bi = b + 2592
		goto ac
	}
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = iz
	Fn1032(m, b+4736, b+1504)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	bi = b + 4736
ac:
	D = *(*float64)(unsafe.Add(a, uint32(bi)))
	if base.F64_lt(base.F64_abs(D), float64(9.223372036854776e+18)) == 0 {
		goto ad
	}
	bk = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
ae:
	I = bk & -536870913
	e = base.F64_convert_i32_s(I)
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = e
	cV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = cV
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = iC
	Fn2643(m, b+4736, b+1488, 90368, 1274840)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aP
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = iD
	dT = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	dU = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	if cW != 1 {
		goto af
	}
	if aP != 1 {
		goto c
	}
	if base.F64_eq(dT, dU) != 0 {
		goto g
	}
c:
	cX = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2592)))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cX
	dV = *(*float64)(unsafe.Add(a, uint32(d)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = dV
	if cX == 1 {
		u = dV
		goto ag
	}
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = iJ
	Fn1032(m, b+4736, b+1424)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	mf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	u = mf
ag:
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto ah
	}
	bo = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
ai:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) != 0 {
		bq = I
		goto aj
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		bp = 0
		goto ak
	}
	dY = float64(4.294967296e+09)
	aU = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), dY)), e)
	if base.F64_lt(aU, float64(0)) != 0 {
		goto al
	}
	dZ = aU
am:
	bp = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dZ))
ak:
	bq = bp
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 2
	if base.F64_eq(e, base.F64_convert_i32_s(bq&bo)) != 0 {
		goto an
	}
	d0 = float64(0)
ao:
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = d0
ap:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if 1 < uint64(cZ+-1) {
		goto aq
	}
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	d8 = float64(0)
	if base.F64_gt(d7, d8)|base.F64_lt(d7, d8) == 1 {
		goto r
	}
s:
	kw = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = kx
	Fn2643(m, b+4736, b+688, 90376, 1275992)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = dm
	ky = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = kz
	Fn2643(m, b+4736, b+672, 90392, 1276064)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	kA = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = kB
	mC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	kC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	Fn2643(m, b+4736, b+656, 73920, 1276136)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	kD = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = kE
	mD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	kF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	Fn2643(m, b+4736, b+640, 90408, 1276208)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = do
	ew = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = ew
	kG = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = kH
	Fn2643(m, b+4736, b+624, 90432, 1276280)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = dp
	ex = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = ex
	b5 = b + 2416
	gJ = 7
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(b6<<1)+uint32(_consts[20]))))
	aB = b6 * 12
	Y = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[21])))
	gK = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[22])))
	if uint32(gK) <= uint32(Y) {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[21]))) = Y + b7
	gL = *(*int32)(unsafe.Add(a, _consts[23]))
	gM = 7
	*(*uint8)(unsafe.Add(a, uint32(gL+int32(uint32(Y)>>4)))) = uint8(gM)
	Z = Y
as:
	*(*int64)(unsafe.Add(a, uint32(b5)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(b5))) = base.F64_convert_i32_u(Z)
	gO = 0
	gP = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = gP + Z
	*(*uint16)(unsafe.Add(a, uint32(aa)+2)) = uint16(gJ)
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(gO)
	*(*int64)(unsafe.Add(a, uint32(aa)+4)) = 65536
	b8 = Z + 16
	b9 = 2147483647
	if uint32(b8) < uint32(b9) {
		goto at
	}
	ca = b9
au:
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = ca
	mE = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	g = s + base.I32_trunc_sat_f64_u(mE)
	gQ = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(gQ)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = e
	mF = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = mF
	kI = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*uint8)(unsafe.Add(a, uint32(g)+21)) = uint8(dp)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(kI)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(kC)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(kF)
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(do)
	cb = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+22)) = uint8(cb)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = mC
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = mD
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = ew
	*(*float64)(unsafe.Add(a, uint32(g)+64)) = ex
	*(*int64)(unsafe.Add(a, uint32(g)+72)) = 0
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(cb)
	cc = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[28])))
	if cc != 0 {
		goto av
	}
	gR = 0
	gS = m.G0
	p = gS - 32
	m.G0 = p
	gT = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[29])))
	aC = Fn2603(m, L, L)
	a = m.M
	cd = L << 3
	if cd == gR {
		goto aw
	}
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	gU = *(*int32)(unsafe.Add(a, uint32(aD+aC)+4))
	base.MemoryCopy(m, aD+gU, aD+101104, cd)
aw:
	if L < 1 {
		goto ax
	}
	gV = 0
	gW = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = 101104
	aF = gV
	aG = gW
ay:
	dq = *(*int64)(unsafe.Add(a, uint32(aG+aE)))
	if dq&-8796093022208 != -1618481116086272 {
		ce = aG
		goto az
	}
	gX = Fn2612(m, base.I32_wrap_i64(dq))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(p)+16)) = base.F64_convert_i32_u(gX)
	dr = 72
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = dr
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = dr
	kJ = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(p))) = kJ
	Fn2609(m, aC, aF, p)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, _consts[1]))
	ce = gY
az:
	cf = aF + 1
	if L != cf {
		aE = aE + 8
		aF = cf
		aG = ce
		goto ay
	}
ax:
	m.G0 = p + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_u(aC)
	ds = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ds
	kK = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = kM
	Fn1487(m, b+4736, b+608, 1065896, b+592)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
aA:
	kN = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = kO
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+2552))
	switch g0 {
	case 0:
		goto aB
	default:
	case 7:
		goto aC
	}
aD:
	kR = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = kU
	Fn1562(m, b+2400, b+576, 4208, b+560, 1276352, 1)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	kV = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = kW
aE:
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = t
	dv = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = dv
	mH = *(*float64)(unsafe.Add(a, uint32(d)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = mH
	if dv == 0 {
		goto aF
	}
	dw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = dw
	kX = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = kY
	dx = 4680786475942412288
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dw
	Fn1170(m, b+2352, b+544, b+528, -1595575382)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if kZ == 1 {
		cg = b + 2352
		goto aG
	}
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = k1
	Fn1032(m, b+2144, b+512)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	cg = b + 2144
aG:
	G = *(*float64)(unsafe.Add(a, uint32(cg)))
	if base.F64_lt(base.F64_abs(G), float64(9.223372036854776e+18)) == 0 {
		goto aH
	}
	ci = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(G))
aI:
	cj = base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18))
	if cj != 0 {
		cl = I
		goto aJ
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		ck = 0
		goto aK
	}
	eA = float64(4.294967296e+09)
	a7 = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), eA)), e)
	if base.F64_lt(a7, float64(0)) != 0 {
		goto aL
	}
	eB = a7
aM:
	ck = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eB))
aK:
	cl = ck
aJ:
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_s(cl | ci)
	dy = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = dy
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = k3
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dy
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = k4
	Fn1562(m, b+4736, b+496, 88040, b+480, 1276424, 1)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = k6
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = t
	dz = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2608)))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = dz
	eC = *(*float64)(unsafe.Add(a, uint32(d)+2600))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = eC
	if dz == 1 {
		B = eC
		goto aN
	}
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k8
	Fn1032(m, b+4736, b+464)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	mI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	B = mI
aN:
	if base.F64_lt(base.F64_abs(B), float64(9.223372036854776e+18)) == 0 {
		goto aO
	}
	cn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B))
aP:
	if cj != 0 {
		cp = I
		goto aQ
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		co = 0
		goto aR
	}
	eF = float64(4.294967296e+09)
	a9 = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), eF)), e)
	if base.F64_lt(a9, float64(0)) != 0 {
		goto aS
	}
	eG = a9
aT:
	co = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eG))
aR:
	cp = co
aQ:
	g7 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2608)) = uint8(g7)
	*(*float64)(unsafe.Add(a, uint32(d)+2600)) = base.F64_convert_i32_s(cp | cn)
	eH = i
aU:
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = la
	Fn2643(m, b+4736, b+448, 4208, 1276496)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = dA
	k = eH
d:
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+2536))
	if g9 != 7 {
		goto aV
	}
	mJ = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	if base.I32_trunc_sat_f64_u(mJ) == 0 {
		goto h
	}
aV:
	dC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eI = *(*float64)(unsafe.Add(a, uint32(l3)))
	eJ = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	if dD != 1 {
		goto aW
	}
	if dC != 1 {
		i = k
		goto b
	}
	if base.F64_ne(eJ, eI) != 0 {
		i = k
		goto b
	}
h:
	hb = *(*int32)(unsafe.Add(a, uint32(b)+2552))
	switch hb {
	case 0:
		goto aX
	default:
	case 7:
		goto aY
	}
aZ:
	lh = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = lk
	Fn1562(m, b+4736, b+400, 4208, b+384, 1276568, 1)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = lm
a0:
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = t
	ln = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1456)))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ln
	mL = *(*float64)(unsafe.Add(a, uint32(d)+1448))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = mL
	lo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = lp
	Fn2643(m, b+4736, b+368, 87936, 1276640)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = dF
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ah
	lq = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = lt
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dE
	Fn1720(m, b+2000, b+352, b+336, b+320, b+304)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	if 1 < uint64(dG+-1) {
		goto a1
	}
	eK = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	eL = float64(0)
	if base.F64_gt(eK, eL)|base.F64_lt(eK, eL) != 1 {
		goto i
	}
e:
	hj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if hj == 0 {
		goto a2
	}
	ly = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = lB
	Fn1562(m, b+4736, b+240, 87936, b+224, 1276712, 1)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	lC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lH
	Fn1562(m, b+4736, b+208, 88784, b+192, 1276784, 1)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lN
	Fn1562(m, b+4736, b+176, 88800, b+160, 1276856, 1)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	lO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = lP
	dJ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2680)))
	if dJ == 0 {
		goto a3
	}
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = lT
	Fn1562(m, b+4736, b+144, 89192, b+128, 1276928, 1)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	lU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = lV
	if cT == 7 {
		dK = dJ
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 0
	goto n
a3:
	Fn2532(m, 42, 67560)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	Fn2532(m, 42, 67560)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	Fn2532(m, 42, 67560)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	if 9218868437227405311 < base.I64_reinterpret_f64(D)&9223372036854775807 {
		bj = 0
		goto a4
	}
	dR = float64(4.294967296e+09)
	aS = base.F64_copysign(base.F64_sub(D, base.F64_mul(base.F64_trunc(base.F64_mul(D, float64(2.3283064365386963e-10))), dR)), D)
	if base.F64_lt(aS, float64(0)) != 0 {
		goto a5
	}
	dS = aS
a6:
	bj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dS))
a4:
	bk = bj
	goto ae
a5:
	dS = base.F64_add(aS, dR)
	goto a6
g:
	cY = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2720)))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cY
	d1 = *(*float64)(unsafe.Add(a, uint32(d)+2712))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = d1
	if cY == 1 {
		v = d1
		goto a7
	}
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = iL
	Fn1032(m, b+4736, b+1440)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	mg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	v = mg
a7:
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto a8
	}
	bs = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
a9:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) != 0 {
		bu = I
		goto ba
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		bt = 0
		goto bb
	}
	d4 = float64(4.294967296e+09)
	aW = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), d4)), e)
	if base.F64_lt(aW, float64(0)) != 0 {
		goto bc
	}
	d5 = aW
bd:
	bt = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d5))
bb:
	bu = bt
ba:
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 2
	if base.F64_eq(e, base.F64_convert_i32_s(bu&bs)) != 0 {
		goto be
	}
	d6 = float64(0)
bf:
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = d6
	goto ap
af:
	bl = base.I32_wrap_i64(aP)
	bm = base.I32_wrap_i64(cW)
	if bm&-129 != 67 {
		goto bg
	}
	if bl&-129 == 67 {
		goto bh
	}
bg:
	if bm != bl {
		goto c
	}
	if base.I32_trunc_sat_f64_u(dT) != base.I32_trunc_sat_f64_u(dU) {
		goto c
	}
	goto g
bh:
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = iH
	fp = Fn2625(m, b+1472, b+1456)
	a = m.M
	if fp != 0 {
		goto g
	}
	goto c
ah:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		bn = 0
		goto bi
	}
	dW = float64(4.294967296e+09)
	aT = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), dW)), u)
	if base.F64_lt(aT, float64(0)) != 0 {
		goto bj
	}
	dX = aT
bk:
	bn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dX))
bi:
	bo = bn
	goto ai
bj:
	dX = base.F64_add(aT, dW)
	goto bk
al:
	dZ = base.F64_add(aU, dY)
	goto am
an:
	d0 = float64(1)
	goto ao
a8:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		br = 0
		goto bl
	}
	d2 = float64(4.294967296e+09)
	aV = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), d2)), v)
	if base.F64_lt(aV, float64(0)) != 0 {
		goto bm
	}
	d3 = aV
bn:
	br = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d3))
bl:
	bs = br
	goto a9
bm:
	d3 = base.F64_add(aV, d2)
	goto bn
bc:
	d5 = base.F64_add(aW, d4)
	goto bd
be:
	d6 = float64(1)
	goto bf
r:
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = iP
	Fn2643(m, b+4736, b+1392, 90376, 1274912)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = r
	E = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = E
	fu = base.B2i32(r != 1)
	if r != 1 {
		goto t
	}
	if base.F64_ne(E, float64(0)) != 0 {
		goto t
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b)+2552))
	if fv != 7 {
		goto bo
	}
	mh = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	if base.I32_trunc_sat_f64_u(mh) == 0 {
		goto bp
	}
bo:
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = iT
	Fn2643(m, b+2464, b+1376, 73920, 1274984)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = iV
	mi = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	Fn2643(m, b+4736, b+1360, 90408, 1275056)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = iY
	mj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	Fn2643(m, b+4736, b+1344, 90432, 1275128)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	mk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	bv = b + 2448
	fz = 7
	bw = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(bw<<1)+uint32(_consts[20]))))
	am = bw * 12
	P = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[21])))
	fA = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[22])))
	if uint32(fA) <= uint32(P) {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[21]))) = P + bx
	fB = *(*int32)(unsafe.Add(a, _consts[23]))
	fC = 7
	*(*uint8)(unsafe.Add(a, uint32(fB+int32(uint32(P)>>4)))) = uint8(fC)
	Q = P
br:
	*(*int64)(unsafe.Add(a, uint32(bv)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bv))) = base.F64_convert_i32_u(Q)
	fE = 0
	fF = *(*int32)(unsafe.Add(a, _consts[1]))
	R = fF + Q
	*(*uint16)(unsafe.Add(a, uint32(R)+2)) = uint16(fz)
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(fE)
	*(*int64)(unsafe.Add(a, uint32(R)+4)) = 65536
	by = Q + 16
	bz = 2147483647
	if uint32(by) < uint32(bz) {
		goto bs
	}
	bA = bz
bt:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bA
	ml = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	h = s + base.I32_trunc_sat_f64_u(ml)
	*(*uint8)(unsafe.Add(a, uint32(h)+21)) = uint8(i0)
	fG = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(fG)
	fH = 1793
	*(*uint16)(unsafe.Add(a, uint32(h)+17)) = uint16(fH)
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(iW)
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(iZ)
	bB = 7
	*(*uint8)(unsafe.Add(a, uint32(h)+22)) = uint8(bB)
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = ae
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ae
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = ae
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = mi
	*(*float64)(unsafe.Add(a, uint32(h)+56)) = mj
	*(*float64)(unsafe.Add(a, uint32(h)+64)) = mk
	*(*int64)(unsafe.Add(a, uint32(h)+72)) = ae
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(bB)
	bC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[30])))
	if bC != 0 {
		goto bu
	}
	fI = 0
	fJ = m.G0
	n = fJ - 32
	m.G0 = n
	fK = *(*int32)(unsafe.Add(a, _consts[1]))
	J = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[31])))
	an = Fn2603(m, J, J)
	a = m.M
	bD = J << 3
	if bD == fI {
		goto bv
	}
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	fL = *(*int32)(unsafe.Add(a, uint32(ao+an)+4))
	base.MemoryCopy(m, ao+fL, ao+100960, bD)
bv:
	if J < 1 {
		goto bw
	}
	fM = 0
	fN = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = 100960
	aq = fM
	ar = fN
bx:
	c0 = *(*int64)(unsafe.Add(a, uint32(ar+ap)))
	if c0&-8796093022208 != -1618481116086272 {
		bE = ar
		goto by
	}
	fO = Fn2612(m, base.I32_wrap_i64(c0))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(n)+16)) = base.F64_convert_i32_u(fO)
	c1 = 72
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = c1
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = c1
	i1 = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(n))) = i1
	Fn2609(m, an, aq, n)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, _consts[1]))
	bE = fP
by:
	bF = aq + 1
	if J != bF {
		ap = ap + 8
		aq = bF
		ar = bE
		goto bx
	}
bw:
	m.G0 = n + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(an)
	c2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c2
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = i4
	Fn1487(m, b+4736, b+1328, 1065752, b+1312)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
bz:
	fR = *(*int32)(unsafe.Add(a, uint32(b)+2504))
	if fR == 0 {
		goto bA
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = i8
	Fn1562(m, b+4736, b+1296, 4208, b+1280, 1275200, 1)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = i9
	mm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = mm
bp:
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 37
	aX = *(*float64)(unsafe.Add(a, uint32(d)+2248))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2256)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.I64_extend_i32_u(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aX
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	if c3 != 1 {
		goto bB
	}
	T = base.B2i32(S == 1) & base.F64_eq(d9, aX)
u:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_convert_i32_s(T)
	if T == 0 {
		ai = i
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = 4607182418800017408
	ai = float64(1)
j:
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = j4
	Fn2643(m, b+4736, b+896, 73920, 1275776)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = j5
	mA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = mA
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2800)))
	mB = *(*float64)(unsafe.Add(a, uint32(d)+2792))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = mB
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = base.I64_extend_i32_u(aA) & 255
	if 1 < uint32((aA+-1)&255) {
		goto bC
	}
	et = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	eu = float64(0)
	if base.F64_gt(et, eu)|base.F64_lt(et, eu) == 1 {
		goto v
	}
k:
	kg = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = kh
	Fn2643(m, b+4736, b+800, 90408, 1275848)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a5
	if 1 < uint64(aR+-1) {
		goto bD
	}
	ev = float64(0)
	if base.F64_gt(a5, ev)|base.F64_lt(a5, ev) == 1 {
		goto w
	}
x:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ag
	km = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = kp
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ag
	kq = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = kt
	Fn1720(m, b+2496, b+752, b+736, b+720, b+704)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
bE:
	ku = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = kv
	eH = ai
	goto aU
aq:
	if cZ == 0 {
		goto s
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = iN
	fs = Fn2518(m, b+1408)
	a = m.M
	if fs == 0 {
		goto s
	}
	goto r
bF:
	Fn2532(m, 42, 67560)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	Fn2532(m, 42, 67560)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	c4 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2720)))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = c4
	ea = *(*float64)(unsafe.Add(a, uint32(d)+2712))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = ea
	if c4 == 1 {
		w = ea
		goto bG
	}
	je = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = jf
	Fn1032(m, b+4736, b+1232)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	mn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	w = mn
bG:
	if base.F64_lt(base.F64_abs(w), float64(9.223372036854776e+18)) == 0 {
		goto bH
	}
	bI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
bI:
	fV = base.B2i32(r == 1)
	if r == 1 {
		x = E
		goto bJ
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = jh
	Fn1032(m, b+2144, b+1216)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	mo = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	x = mo
bJ:
	if base.F64_lt(base.F64_abs(x), float64(9.223372036854776e+18)) == 0 {
		goto bK
	}
	bK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
bL:
	if r != 1 {
		goto y
	}
	if base.F64_ne(E, base.F64_convert_i32_s(bK&bI)) != 0 {
		goto y
	}
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = jj
	Fn2643(m, b+4736, b+1200, 4208, 1275272)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = c6
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = c6
	a0 = *(*float64)(unsafe.Add(a, uint32(d)+2248))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2256)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.I64_extend_i32_u(U)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a0
	ef = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	if c7 != 1 {
		goto bM
	}
	if base.B2i32(U != 1)|base.F64_ne(ef, a0) != 0 {
		goto bN
	}
	eg = float64(1)
bO:
	k = eg
	goto d
bq:
	fD = Fn2534(m, bx, 7)
	a = m.M
	Q = fD
	goto br
bs:
	bA = by
	goto bt
bu:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(bC)
	goto bz
bB:
	bG = base.I32_wrap_i64(c3)
	if bG&-129 != 67 {
		goto bP
	}
	if S&127 == 67 {
		ja = *(*int64)(unsafe.Add(a, uint32(b)+2520))
		*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ja
		jb = *(*int64)(unsafe.Add(a, uint32(b)+2512))
		*(*int64)(unsafe.Add(a, uint32(b)+1264)) = jb
		jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
		*(*int64)(unsafe.Add(a, uint32(b)+1248)) = jc
		jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
		*(*int64)(unsafe.Add(a, uint32(b)+1256)) = jd
		fT = Fn2625(m, b+1264, b+1248)
		a = m.M
		T = fT
		goto u
	}
bP:
	if bG != S {
		*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 2
		*(*int64)(unsafe.Add(a, uint32(b)+2464)) = 0
		ai = i
		goto j
	}
	T = base.B2i32(base.I32_trunc_sat_f64_u(d9) == base.I32_trunc_sat_f64_u(aX))
	goto u
bH:
	if 9218868437227405311 < base.I64_reinterpret_f64(w)&9223372036854775807 {
		bH = 0
		goto bQ
	}
	eb = float64(4.294967296e+09)
	aY = base.F64_copysign(base.F64_sub(w, base.F64_mul(base.F64_trunc(base.F64_mul(w, float64(2.3283064365386963e-10))), eb)), w)
	if base.F64_lt(aY, float64(0)) != 0 {
		goto bR
	}
	ec = aY
bS:
	bH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ec))
bQ:
	bI = bH
	goto bI
bR:
	ec = base.F64_add(aY, eb)
	goto bS
bK:
	if 9218868437227405311 < base.I64_reinterpret_f64(x)&9223372036854775807 {
		bJ = 0
		goto bT
	}
	ed = float64(4.294967296e+09)
	aZ = base.F64_copysign(base.F64_sub(x, base.F64_mul(base.F64_trunc(base.F64_mul(x, float64(2.3283064365386963e-10))), ed)), x)
	if base.F64_lt(aZ, float64(0)) != 0 {
		goto bU
	}
	ee = aZ
bV:
	bJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ee))
bT:
	bK = bJ
	goto bL
bU:
	ee = base.F64_add(aZ, ed)
	goto bV
y:
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = jp
	Fn2643(m, b+4736, b+1152, 90376, 1275344)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = c8
	jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = js
	mp = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	Fn2643(m, b+4736, b+1136, 73920, 1275416)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ju
	mq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	Fn2643(m, b+4736, b+1120, 90408, 1275488)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = jx
	mr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	Fn2643(m, b+4736, b+1104, 90432, 1275560)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = c9
	jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = jz
	ms = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	bM = b + 2432
	f3 = 7
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(bN<<1)+uint32(_consts[20]))))
	as = bN * 12
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[21])))
	f4 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[22])))
	if uint32(f4) <= uint32(V) {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[21]))) = V + bO
	f5 = *(*int32)(unsafe.Add(a, _consts[23]))
	f6 = 7
	*(*uint8)(unsafe.Add(a, uint32(f5+int32(uint32(V)>>4)))) = uint8(f6)
	W = V
bX:
	*(*int64)(unsafe.Add(a, uint32(bM)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bM))) = base.F64_convert_i32_u(W)
	f8 = 0
	f9 = *(*int32)(unsafe.Add(a, _consts[1]))
	X = f9 + W
	*(*uint16)(unsafe.Add(a, uint32(X)+2)) = uint16(f3)
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(f8)
	*(*int64)(unsafe.Add(a, uint32(X)+4)) = 65536
	bP = W + 16
	bQ = 2147483647
	if uint32(bP) < uint32(bQ) {
		goto bY
	}
	bR = bQ
bZ:
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bR
	mt = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	f = s + base.I32_trunc_sat_f64_u(mt)
	*(*uint8)(unsafe.Add(a, uint32(f)+21)) = uint8(c9)
	ga = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ga)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(c8)
	at = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(jv)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(jy)
	*(*uint8)(unsafe.Add(a, uint32(f)+22)) = uint8(at)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = mp
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aQ
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = aQ
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = mq
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = mr
	*(*float64)(unsafe.Add(a, uint32(f)+64)) = ms
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = aQ
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(at)
	bS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[32])))
	if bS != 0 {
		goto b0
	}
	gb = 0
	gc = m.G0
	o = gc - 32
	m.G0 = o
	gd = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[33])))
	au = Fn2603(m, K, K)
	a = m.M
	bT = K << 3
	if bT == gb {
		goto b1
	}
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	ge = *(*int32)(unsafe.Add(a, uint32(av+au)+4))
	base.MemoryCopy(m, av+ge, av+101032, bT)
b1:
	if K < 1 {
		goto b2
	}
	gf = 0
	gg = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = 101032
	ax = gf
	ay = gg
b3:
	da = *(*int64)(unsafe.Add(a, uint32(ay+aw)))
	if da&-8796093022208 != -1618481116086272 {
		bU = ay
		goto b4
	}
	gh = Fn2612(m, base.I32_wrap_i64(da))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(o)+16)) = base.F64_convert_i32_u(gh)
	db = 72
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = db
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = db
	jA = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(o))) = jA
	Fn2609(m, au, ax, o)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, _consts[1]))
	bU = gi
b4:
	bV = ax + 1
	if K != bV {
		aw = aw + 8
		ax = bV
		ay = bU
		goto b3
	}
b2:
	m.G0 = o + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(au)
	dc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dc
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = jD
	Fn1487(m, b+4736, b+1088, 1065824, b+1072)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
b5:
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = jF
	gk = *(*int32)(unsafe.Add(a, uint32(b)+2552))
	switch gk {
	case 0:
		goto b6
	default:
	case 7:
		goto b7
	}
b8:
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = jL
	Fn1562(m, b+4736, b+1056, 4208, b+1040, 1275632, 1)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	jM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = jM
	mv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = mv
	az = b + 2544
b9:
	jN = *(*int64)(unsafe.Add(a, uint32(az)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = jO
	df = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2736)))
	mw = *(*float64)(unsafe.Add(a, uint32(d)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = mw
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = df
	if df == 0 {
		goto bF
	}
	dg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = dg
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = jQ
	dh = 4680786475942412288
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dg
	Fn1170(m, b+2368, b+1024, b+1008, -1595575382)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if jR == 1 {
		bW = b + 2368
		goto ca
	}
	jS = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = jT
	Fn1032(m, b+4736, b+992)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	bW = b + 4736
ca:
	F = *(*float64)(unsafe.Add(a, uint32(bW)))
	if base.F64_lt(base.F64_abs(F), float64(9.223372036854776e+18)) == 0 {
		goto cb
	}
	bY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(F))
cc:
	if r == 1 {
		y = E
		goto cd
	}
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = jV
	Fn1032(m, b+2144, b+976)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	mx = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	y = mx
cd:
	if base.F64_lt(base.F64_abs(y), float64(9.223372036854776e+18)) == 0 {
		goto ce
	}
	b0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
cf:
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_s(b0 | bY)
	di = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = di
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = jX
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = di
	jY = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = jY
	Fn1562(m, b+2384, b+960, 88040, b+944, 1275704, 1)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = t
	dj = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2608)))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = dj
	en = *(*float64)(unsafe.Add(a, uint32(d)+2600))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = en
	if dj == 1 {
		z = en
		goto cg
	}
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = j0
	Fn1032(m, b+4736, b+928)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	my = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	z = my
cg:
	if base.F64_lt(base.F64_abs(z), float64(9.223372036854776e+18)) == 0 {
		goto ch
	}
	b2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z))
ci:
	if r == 1 {
		A = E
		goto cj
	}
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = j2
	Fn1032(m, b+2144, b+912)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	mz = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	A = mz
cj:
	if base.F64_lt(base.F64_abs(A), float64(9.223372036854776e+18)) == 0 {
		goto ck
	}
	b4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
cl:
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 1
	es = base.F64_convert_i32_s(b4 | b2)
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = es
	gu = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2608)) = uint8(gu)
	*(*float64)(unsafe.Add(a, uint32(d)+2600)) = es
	ai = i
	goto j
bM:
	bL = base.I32_wrap_i64(c7)
	if bL&-129 != 67 {
		goto z
	}
	if U&127 != 67 {
		goto z
	}
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = jn
	fY = Fn2625(m, b+1184, b+1168)
	a = m.M
	if fY == 0 {
		goto cm
	}
	eh = float64(1)
cn:
	k = eh
	goto d
bN:
	eg = i
	goto bO
z:
	if bL != U {
		k = i
		goto d
	}
	if base.I32_trunc_sat_f64_u(ef) != base.I32_trunc_sat_f64_u(a0) {
		goto co
	}
	ei = float64(1)
cp:
	k = ei
	goto d
cm:
	eh = i
	goto cn
co:
	ei = i
	goto cp
bW:
	f7 = Fn2534(m, bO, 7)
	a = m.M
	W = f7
	goto bX
bY:
	bR = bP
	goto bZ
b0:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(bS)
	goto b5
b6:
	Fn2532(m, 42, 67560)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	mu = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	if base.I32_trunc_sat_f64_u(mu) != 0 {
		goto b8
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = dd
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = jH
	az = b + 2624
	goto b9
cb:
	if 9218868437227405311 < base.I64_reinterpret_f64(F)&9223372036854775807 {
		bX = 0
		goto cq
	}
	ej = float64(4.294967296e+09)
	a1 = base.F64_copysign(base.F64_sub(F, base.F64_mul(base.F64_trunc(base.F64_mul(F, float64(2.3283064365386963e-10))), ej)), F)
	if base.F64_lt(a1, float64(0)) != 0 {
		goto cr
	}
	ek = a1
cs:
	bX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ek))
cq:
	bY = bX
	goto cc
cr:
	ek = base.F64_add(a1, ej)
	goto cs
ce:
	if 9218868437227405311 < base.I64_reinterpret_f64(y)&9223372036854775807 {
		bZ = 0
		goto ct
	}
	el = float64(4.294967296e+09)
	a2 = base.F64_copysign(base.F64_sub(y, base.F64_mul(base.F64_trunc(base.F64_mul(y, float64(2.3283064365386963e-10))), el)), y)
	if base.F64_lt(a2, float64(0)) != 0 {
		goto cu
	}
	em = a2
cv:
	bZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(em))
ct:
	b0 = bZ
	goto cf
cu:
	em = base.F64_add(a2, el)
	goto cv
ch:
	if 9218868437227405311 < base.I64_reinterpret_f64(z)&9223372036854775807 {
		b1 = 0
		goto cw
	}
	eo = float64(4.294967296e+09)
	a3 = base.F64_copysign(base.F64_sub(z, base.F64_mul(base.F64_trunc(base.F64_mul(z, float64(2.3283064365386963e-10))), eo)), z)
	if base.F64_lt(a3, float64(0)) != 0 {
		goto cx
	}
	ep = a3
cy:
	b1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ep))
cw:
	b2 = b1
	goto ci
cx:
	ep = base.F64_add(a3, eo)
	goto cy
ck:
	if 9218868437227405311 < base.I64_reinterpret_f64(A)&9223372036854775807 {
		b3 = 0
		goto cz
	}
	eq = float64(4.294967296e+09)
	a4 = base.F64_copysign(base.F64_sub(A, base.F64_mul(base.F64_trunc(base.F64_mul(A, float64(2.3283064365386963e-10))), eq)), A)
	if base.F64_lt(a4, float64(0)) != 0 {
		goto cA
	}
	er = a4
cB:
	b3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(er))
cz:
	b4 = b3
	goto cl
cA:
	er = base.F64_add(a4, eq)
	goto cB
v:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = af
	j8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = kb
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = af
	kc = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = kf
	Fn1720(m, b+4736, b+864, b+848, b+832, b+816)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	goto k
bC:
	if aA&255 == 0 {
		goto k
	}
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = j7
	gw = Fn2518(m, b+880)
	a = m.M
	if gw == 0 {
		goto k
	}
	goto v
w:
	kk = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = kl
	Fn2643(m, b+4736, b+768, 90432, 1275920)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = dk
	goto bE
bD:
	if aR == 0 {
		goto x
	}
	ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = kj
	gz = Fn2518(m, b+784)
	a = m.M
	if gz == 0 {
		goto x
	}
	goto w
ar:
	gN = Fn2534(m, b7, 7)
	a = m.M
	Z = gN
	goto as
at:
	ca = b8
	goto au
av:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(cc)
	goto aA
aB:
	Fn2532(m, 42, 67560)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	mG = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	if base.I32_trunc_sat_f64_u(mG) != 0 {
		goto aD
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = dt
	kP = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = kQ
	goto aE
aH:
	if 9218868437227405311 < base.I64_reinterpret_f64(G)&9223372036854775807 {
		ch = 0
		goto cC
	}
	ey = float64(4.294967296e+09)
	a6 = base.F64_copysign(base.F64_sub(G, base.F64_mul(base.F64_trunc(base.F64_mul(G, float64(2.3283064365386963e-10))), ey)), G)
	if base.F64_lt(a6, float64(0)) != 0 {
		goto cD
	}
	ez = a6
cE:
	ch = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ez))
cC:
	ci = ch
	goto aI
cD:
	ez = base.F64_add(a6, ey)
	goto cE
aL:
	eB = base.F64_add(a7, eA)
	goto aM
aO:
	if 9218868437227405311 < base.I64_reinterpret_f64(B)&9223372036854775807 {
		cm = 0
		goto cF
	}
	eD = float64(4.294967296e+09)
	a8 = base.F64_copysign(base.F64_sub(B, base.F64_mul(base.F64_trunc(base.F64_mul(B, float64(2.3283064365386963e-10))), eD)), B)
	if base.F64_lt(a8, float64(0)) != 0 {
		goto cG
	}
	eE = a8
cH:
	cm = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eE))
cF:
	cn = cm
	goto aP
cG:
	eE = base.F64_add(a8, eD)
	goto cH
aS:
	eG = base.F64_add(a9, eF)
	goto aT
aW:
	cq = base.I32_wrap_i64(dC)
	cr = base.I32_wrap_i64(dD)
	if cr&-129 != 67 {
		goto cI
	}
	if cq&-129 == 67 {
		goto cJ
	}
cI:
	if cr != cq {
		i = k
		goto b
	}
	if base.I32_trunc_sat_f64_u(eJ) != base.I32_trunc_sat_f64_u(eI) {
		i = k
		goto b
	}
	goto h
cJ:
	lb = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = le
	ha = Fn2625(m, b+432, b+416)
	a = m.M
	if ha == 0 {
		i = k
		goto b
	}
	goto h
aX:
	Fn2532(m, 42, 67560)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	mK = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	if base.I32_trunc_sat_f64_u(mK) != 0 {
		goto aZ
	}
	lf = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = lg
	goto a0
i:
	hh = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+2928)) = uint8(hh)
	*(*int64)(unsafe.Add(a, uint32(d)+2920)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = k
	eM = float64(0)
	if base.F64_gt(k, eM)|base.F64_lt(k, eM) != 1 {
		goto cK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = t
	dH = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2272)))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = dH
	eN = *(*float64)(unsafe.Add(a, uint32(d)+2264))
	*(*float64)(unsafe.Add(a, uint32(l4))) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(base.B2i32(dH != 7) | base.B2i32(base.I32_trunc_sat_f64_u(eN) != 0))
cK:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	if 1 < uint64(dI+-1) {
		goto cL
	}
	eO = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	eP = float64(0)
	if base.F64_gt(eO, eP)|base.F64_lt(eO, eP) != 1 {
		goto e
	}
	goto q
a1:
	if dG == 0 {
		goto i
	}
	lu = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = lv
	hg = Fn2518(m, b+288)
	a = m.M
	if hg != 0 {
		goto e
	}
	goto i
cL:
	if dI == 0 {
		goto e
	}
	lw = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = lx
	hi = Fn2518(m, b+272)
	a = m.M
	if hi != 0 {
		goto q
	}
	goto e
M:
	eQ = float64(0)
	goto N
P:
	hB = Fn2534(m, ct, 72)
	a = m.M
	C = hB
	goto Q
}
func Fn400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var dq, b, dr, ds, an, ao, C, u, dt, du, dv, dw, f, dx, ap, dy int32
	var aq, dz, e, d, ar, as, dA, dB, at, au, D, dC, dD, dE, dF, av int32
	var aw, ax, p, ay, dG, az, dH, E, dI, dJ, F, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, aA, aB, aC, dS, aD, dT, G, dU, dV, H, dW, dX, dY int32
	var g, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed int32
	var ee, ef, eg, eh, aE, aF, aG, ei, aH, ej, I, ek, el, J, em, en int32
	var eo, h, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC int32
	var eD, eE, eF, aI, aJ, aK, eG, aL, eH, K, eI, eJ, L, eK, eL, eM int32
	var i, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1 int32
	var e2, e3, e4, e5, e6, e7, e8, aM, aN, aO, e9, aP, fa, N, fb, fc int32
	var O, fd, fe, ff, j, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq int32
	var fr, fs, ft, fu, fv, k, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF int32
	var fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, aQ, aR, fS, fT int32
	var aS, aT, fU, fV, fW, fX, fY, aU, aV, P, v, fZ, f0, f1, f2, w int32
	var f3, f4, x, aW, aX, aY, l, f5, f6, aZ, f7, f8, n, f9, q, Q int32
	var a0, R, ga, gb, gc, S, T, U, gd, ge, a1, a2, gf, gg, a3, a4 int32
	var gh, gi, o, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw int32
	var gx, gy, gz, gA, gB, a5, gC, gD, gE, gF, a6, gG, gH, gI, V, gJ int32
	var gK, gL, gM, gN, gO, gP, a7, gQ, a8, a9, gR, gS, gT, gU, ba, bb int32
	var bc, gV, gW, bd, gX, be, gY, gZ, g0, g1, g2, g3, g4, bf, g5, g6 int32
	var g7, g8, g9, ha, hb int32
	var c, bg, hc, bh, bi, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, bj int64
	var hn, ho, bk, hp, hq, bl, hr, bm, hs, ht, hu, hv, hw, bn, hx, hy int64
	var bo, hz, hA, bp, bq, hB, hC, br, hD, bs, hE, hF, bt, hG, hH, bu int64
	var hI, hJ, bv, hK, hL, bw, hM, hN, hO, hP, W, hQ, hR, hS, hT, hU int64
	var X, hV, hW, bx, hX, hY, hZ, h0, h1, by, h2, bz, h3, h4, bA, h5 int64
	var h6, bB, bC, h7, h8, bD, h9, ia, bE, ib, ic, bF, id, ie, bG, bH int64
	var bI, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, r, ir, is, it int64
	var bJ, iu, iv, bK, iw, bL, ix, iy, iz, iA, iB, bM, iC, iD, bN, iE int64
	var iF, bO, bP, iG, iH, bQ, iI, iJ, bR, iK, iL, bS, iM, iN, bT, bU int64
	var iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, y, bV, bW, bX, iZ int64
	var bY, i0, i1, i2, i3, i4, bZ, i5, b0, b1, i6, i7, i8, i9, ja, jb int64
	var b2, b3, jc, jd, b4, je, b5, b6, jf, jg, jh, ji, jj, jk, b7, b8 int64
	var jl, jm, Y, jn, b9, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy int64
	var jz, jA, z, ca, jB, cb, jC, jD, jE, jF, jG, cc, jH, cd, ce, jI int64
	var jJ, jK, jL, jM, jN, cf, cg, jO, jP, ch, jQ, ci, cj, jR, jS, jT int64
	var jU, jV, jW, ck, cl, jX, jY, Z, jZ, cm, j0, j1, j2, j3, j4, j5 int64
	var j6, j7, j8, j9, ka, kb, kc, A, cn, kd, ke, s, co, kf, kg, kh int64
	var ki, kj, kk, kl, km, kn, ko, cp, kp, kq, kr, cq, ks, kt, ku, kv int64
	var kw, cr, kx, ky, kz, kA, aa, kB, kC, kD, cs, kE, kF, kG, kH, kI int64
	var kJ, kK, kL, kM, kN, ct, cu, kO, cv, kP, kQ, kR, kS, B, kT, kU int64
	var kV, kW, kX, cw, kY, kZ, k0, k1, k2, k3, k4, cx, cy, k5, k6, k7 int64
	var k8, k9, la, lb, cz, cA, cB, cC, lc, ld, le, lf, lg, lh, li, lj int64
	var lk, ll, lm, ln, ab, lo, lp, lq, lr, ls, cD, cE, lt, lu, lv, cF int64
	var cG, lw, lx, cH, ly, lz, cI, cJ, lA, lB, lC, lD, lE, lF, lG, lH int64
	var lI, lJ, lK, lL, cK, lM, lN, cL, cM, ac, ad, cN, cO, lO, lP, cP int64
	var lQ, lR, cQ, cR, lS, lT, lU, lV, lW, lX, cS, cT, cU, lY, lZ, l7 int64
	var cV, cW, l8, l9, ma, mb, mc, md, me, mf, mg, mh, mi, mj, cX, cY int64
	var cZ, mk, ml, mm, mn, mo, ae, af, ag, ah, mp, mq, mr, ms, mt, mu int64
	var c0 int64
	var mv, mw, c1, c2, c3, c4, c5, c6, mx, my, mz, mA, c7, c8, c9, da float64
	var mB, mC, mD, mE, mF, mG, ai, db, mH, mI, mJ, mK, mL, aj, dc, dd float64
	var mM, mN, mO, mP, mQ, mR, ak, mS, mT, mU, mV, mW, mX, al, de, t float64
	var mY, df, dg, mZ, dh, di, dj, dk, m0, m1, m2, m3, m4, am, dl, dm float64
	var dn, m5, do, dp, m6, m7, m8 float64
	dq = m.G0
	b = dq - 7376
	m.G0 = b
	if 33030144 <= uint32(b+3232) {
		goto x
	}
	dr = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dr-(b+3232)) < 131073 {
		goto x
	}
	Fn935(m, b+3232)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
x:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = c
	an = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an<<1)+uint32(_consts[20]))))
	C = an * 12
	u = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[21])))
	dt = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[22])))
	if uint32(dt) <= uint32(u) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[21]))) = u + ao
	du = *(*int32)(unsafe.Add(a, _consts[23]))
	dv = 37
	*(*uint8)(unsafe.Add(a, uint32(du+int32(uint32(u)>>4)))) = uint8(dv)
	f = u
Z:
	dx = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(dx+f))) = l1
	ap = 0
	dy = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = dy + f + ap
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aq)+16)) = uint8(ap)
	dz = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(dz+f)+4)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = 37
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	d = f + e
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = base.F64_convert_i32_u(ar)
	as = e + ar
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[35]))))
	mv = *(*float64)(unsafe.Add(a, uint32(as)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = mv
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bg
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = hc
	Fn2643(m, b+3184, b+2400, 72288, 1302416)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = bi
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = he
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bh
	hf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = hk
	Fn2470(m, b+5328, b+2384, b+2368, b+2352, b+2336, b+2320)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = base.F64_convert_i32_u(at)
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = 37
	au = e + at
	mw = *(*float64)(unsafe.Add(a, uint32(au)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = mw
	D = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[38]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = base.I64_extend_i32_u(D) & 255
	if 1 < uint32((D+-1)&255) {
		goto aa
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	c2 = float64(0)
	if base.F64_gt(c1, c2)|base.F64_lt(c1, c2) == 1 {
		goto y
	}
b:
	g9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g9 == 0 {
		goto ab
	}
	mt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mu
ac:
	m.G0 = b + 7376
	return
a:
	return
Y:
	dw = Fn2534(m, ao, 37)
	a = m.M
	f = dw
	goto Z
ad:
	Fn2532(m, 42, 67560)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Fn2532(m, 42, 67560)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(bj+-1) {
		goto af
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(l4)))
	c4 = float64(0)
	if base.F64_gt(c3, c4)|base.F64_lt(c3, c4) == 1 {
		goto z
	}
	goto b
aa:
	if D&255 == 0 {
		goto b
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = hm
	dC = Fn2518(m, b+2304)
	a = m.M
	if dC == 0 {
		goto b
	}
	goto y
z:
	bk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(bk+-1) {
		goto ag
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(l5)))
	c6 = float64(0)
	if base.F64_gt(c5, c6)|base.F64_lt(c5, c6) == 1 {
		goto A
	}
	goto b
af:
	if bj == 0 {
		goto b
	}
	hn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = ho
	dD = Fn2518(m, b+2288)
	a = m.M
	if dD == 0 {
		goto b
	}
	goto z
A:
	bl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if bl == 0 {
		goto B
	}
	dF = *(*int32)(unsafe.Add(a, uint32(d)))
	if bl != 7 {
		goto ah
	}
	mx = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(mx) == 0 {
		goto B
	}
ah:
	av = e + dF
	hr = int64(*(*uint8)(unsafe.Add(a, uint32(av)+928)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = hr
	my = *(*float64)(unsafe.Add(a, uint32(av)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = my
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[41]))
	p = ax + 207
	ay = Fn2512(m, aw, 6)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, _consts[1]))
	az = ay + dG
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(az))) = p
	bm = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bm
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = base.F64_convert_i32_u(ay)
	hs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = hw
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bm
	Fn1725(m, b+3216, b+2256, b+2240, b+2224)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+3224))
	if E < 6 {
		goto e
	}
	mz = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	if base.B2i32(E == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mz) == 0) != 0 {
		goto e
	}
	if E|128 == 195 {
		goto e
	}
	bn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bn
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = hy
	bo = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bn
	Fn1158(m, b+3200, b+2208, b+2192)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
ai:
	bp = 4681892584639954944
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = bp
	bq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bq
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = hC
	Fn1199(m, b+5328, b+2176, b+2160)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = br
	hD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = hD
	F = base.I32_wrap_i64(br)
	if F < 6 {
		goto f
	}
	mA = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	if base.B2i32(F == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mA) == 0) != 0 {
		goto f
	}
	if F|128 == 195 {
		goto f
	}
	bs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bs
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = hF
	bt = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bs
	Fn1158(m, b+3168, b+2144, b+2128)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
aj:
	bu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bu
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = hJ
	bv = 4681472571198144512
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bu
	Fn1199(m, b+3136, b+2112, b+2096)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = hL
	dM = Fn2624(m, b+2080, 97496, 5)
	a = m.M
	if dM == 0 {
		goto ak
	}
	bw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(bw+-1) {
		goto al
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(l6)))
	c8 = float64(0)
	if base.F64_gt(c7, c8)|base.F64_lt(c7, c8) == 1 {
		goto C
	}
d:
	ca = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if ca == 0 {
		goto am
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if ca != 7 {
		goto D
	}
	mS = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(mS) != 0 {
		goto D
	}
am:
	Fn2532(m, 42, 68376)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	if bk == 0 {
		goto b
	}
	hp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = hq
	dE = Fn2518(m, b+2272)
	a = m.M
	if dE == 0 {
		goto b
	}
	goto A
E:
	co = s & -129
	if co != 67 {
		goto F
	}
	k = base.I32_trunc_sat_f64_u(t)
	fw = *(*int32)(unsafe.Add(a, _consts[44]))
	if fw != k {
		goto an
	}
	fx = 0
	*(*int32)(unsafe.Add(a, _consts[45])) = fx
an:
	fy = *(*int32)(unsafe.Add(a, _consts[46]))
	if fy != k {
		goto ao
	}
	fz = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = fz
ao:
	fA = *(*int32)(unsafe.Add(a, _consts[48]))
	if fA != k {
		goto ap
	}
	fB = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = fB
ap:
	fC = *(*int32)(unsafe.Add(a, _consts[50]))
	if fC != k {
		goto aq
	}
	fD = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = fD
aq:
	fE = *(*int32)(unsafe.Add(a, _consts[52]))
	if fE != k {
		goto ar
	}
	fF = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = fF
ar:
	fG = *(*int32)(unsafe.Add(a, _consts[54]))
	if fG != k {
		goto as
	}
	fH = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = fH
as:
	fI = *(*int32)(unsafe.Add(a, _consts[56]))
	if fI != k {
		goto at
	}
	fJ = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = fJ
at:
	fK = *(*int32)(unsafe.Add(a, _consts[58]))
	if fK != k {
		goto F
	}
	fL = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = fL
F:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = t
	kf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = kg
	fM = Fn2624(m, b+1008, 72952, 5)
	a = m.M
	if fM != 0 {
		goto au
	}
	kh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ki
	fN = Fn2624(m, b+976, 73024, 6)
	a = m.M
	if fN == 0 {
		goto G
	}
	fO = *(*int32)(unsafe.Add(a, uint32(d)))
	kj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = kk
	Fn187(m, b+5328, fO, b+960)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = km
G:
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = 37
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = base.F64_convert_i32_u(aQ)
	aR = e + aQ
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[60]))))
	mY = *(*float64)(unsafe.Add(a, uint32(aR)+uint32(_consts[61])))
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = mY
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cp
	kp = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = kr
	Fn1717(m, b+2512, b+944, b+928)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	if 1 < uint64(cq+-1) {
		goto av
	}
	df = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	dg = float64(0)
	if base.F64_gt(df, dg)|base.F64_lt(df, dg) != 1 {
		goto g
	}
	goto b
H:
	kd = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = ke
	s = cn
	t = de
	goto E
I:
	Fn2532(m, 42, 68376)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn2532(m, 42, 68376)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn2532(m, 42, 68376)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn2532(m, 42, 68376)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = hA
	goto ai
f:
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = hH
	goto aj
ak:
	bX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if bX == 0 {
		goto I
	}
	eF = *(*int32)(unsafe.Add(a, uint32(d)))
	if bX != 7 {
		goto aw
	}
	mM = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(mM) == 0 {
		goto I
	}
aw:
	aI = e + eF
	iZ = int64(*(*uint8)(unsafe.Add(a, uint32(aI)+928)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = iZ
	mN = *(*float64)(unsafe.Add(a, uint32(aI)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = mN
	aJ = 0
	aK = Fn2512(m, aJ, 6)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = aK + eG
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aL))) = p
	bY = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bY
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = base.F64_convert_i32_u(aK)
	i0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = i4
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bY
	Fn1725(m, b+5296, b+1248, b+1232, b+1216)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = bZ
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = i5
	K = base.I32_wrap_i64(bZ)
	if K < 6 {
		goto h
	}
	mO = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	if base.B2i32(K == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mO) == 0) != 0 {
		goto h
	}
	if K|128 == 195 {
		goto h
	}
	b0 = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = b0
	b1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = b1
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = i7
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = b1
	Fn1158(m, b+5328, b+1200, b+1184)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = i9
ax:
	b2 = 4681898082198093824
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = b2
	b3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = b3
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = jd
	Fn1199(m, b+5328, b+1168, b+1152)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = b4
	je = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = je
	L = base.I32_wrap_i64(b4)
	if L < 6 {
		goto i
	}
	mP = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	if base.B2i32(L == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mP) == 0) != 0 {
		goto i
	}
	if L|128 == 195 {
		goto i
	}
	b5 = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = b5
	b6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = b6
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = jg
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = b6
	Fn1158(m, b+5328, b+1136, b+1120)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = ji
ay:
	b7 = 4681472571198144512
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = b7
	b8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = b8
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = jm
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b8
	Fn1199(m, b+5328, b+1104, b+1088)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = Y
	jn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = jn
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	if b9&4294967167 != 67 {
		goto az
	}
	if Y&4294967167 != 67 {
		goto j
	}
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = jr
	Fn2618(m, b+5328, b+1040, b+1024)
	a = m.M
	js = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = jt
L:
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = jA
	z = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = z
	ak = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	if z&-129 != 67 {
		goto M
	}
	i = base.I32_trunc_sat_f64_u(ak)
	eN = *(*int32)(unsafe.Add(a, _consts[44]))
	if eN != i {
		goto aA
	}
	eO = 0
	*(*int32)(unsafe.Add(a, _consts[45])) = eO
aA:
	eP = *(*int32)(unsafe.Add(a, _consts[46]))
	if eP != i {
		goto aB
	}
	eQ = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = eQ
aB:
	eR = *(*int32)(unsafe.Add(a, _consts[48]))
	if eR != i {
		goto aC
	}
	eS = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = eS
aC:
	eT = *(*int32)(unsafe.Add(a, _consts[50]))
	if eT != i {
		goto aD
	}
	eU = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = eU
aD:
	eV = *(*int32)(unsafe.Add(a, _consts[52]))
	if eV != i {
		goto aE
	}
	eW = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = eW
aE:
	eX = *(*int32)(unsafe.Add(a, _consts[54]))
	if eX != i {
		goto aF
	}
	eY = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = eY
aF:
	eZ = *(*int32)(unsafe.Add(a, _consts[56]))
	if eZ != i {
		goto aG
	}
	e0 = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = e0
aG:
	e1 = *(*int32)(unsafe.Add(a, _consts[58]))
	if e1 != i {
		goto M
	}
	e2 = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = e2
M:
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = ak
	s = z
	t = ak
	goto E
C:
	hO = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = hP
	Fn2643(m, b+5328, b+2048, 73216, 1302488)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = W
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = hQ
	if 1 < uint64(W+-1) {
		goto aH
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	da = float64(0)
	if base.F64_gt(c9, da)|base.F64_lt(c9, da) != 1 {
		goto d
	}
aI:
	hT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = hU
	Fn2643(m, b+5328, b+2016, 73216, 1302560)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = X
	hV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = hV
	if X == 0 {
		goto K
	}
	dR = *(*int32)(unsafe.Add(a, uint32(d)))
	if X != 7 {
		goto aJ
	}
	mB = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	if base.I32_trunc_sat_f64_u(mB) == 0 {
		goto K
	}
aJ:
	aA = e + dR
	hW = int64(*(*uint8)(unsafe.Add(a, uint32(aA)+928)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = hW
	mC = *(*float64)(unsafe.Add(a, uint32(aA)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = mC
	aB = 0
	aC = Fn2512(m, aB, 6)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = aC + dS
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aD))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = base.F64_convert_i32_u(aC)
	bx = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bx
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = h1
	Fn1725(m, b+5296, b+2000, b+1984, b+1968)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = by
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = h2
	G = base.I32_wrap_i64(by)
	if G < 6 {
		goto k
	}
	mD = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	if base.B2i32(G == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mD) == 0) != 0 {
		goto k
	}
	if G|128 == 195 {
		goto k
	}
	bz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bz
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = h4
	bA = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bz
	Fn1158(m, b+3120, b+1952, b+1936)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
aK:
	bB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bB
	bC = 4681894783663210496
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bB
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = h8
	Fn1199(m, b+3104, b+1920, b+1904)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+3112))
	if H < 6 {
		goto l
	}
	mE = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	if base.B2i32(H == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mE) == 0) != 0 {
		goto l
	}
	if H|128 == 195 {
		goto l
	}
	bD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bD
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ia
	bE = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bD
	Fn1158(m, b+3088, b+1888, b+1872)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
aL:
	bF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bF
	id = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ie
	bG = 4681472571198144512
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bF
	Fn1199(m, b+3072, b+1856, b+1840)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	bI = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	if bI&4294967167 != 67 {
		goto aM
	}
	if bH&4294967167 != 67 {
		goto m
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ij
	Fn2618(m, b+3056, b+1792, b+1776)
	a = m.M
N:
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = iq
	r = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = r
	ai = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	if r&-129 != 67 {
		goto O
	}
	g = base.I32_trunc_sat_f64_u(ai)
	dZ = *(*int32)(unsafe.Add(a, _consts[44]))
	if dZ != g {
		goto aN
	}
	d0 = 0
	*(*int32)(unsafe.Add(a, _consts[45])) = d0
aN:
	d1 = *(*int32)(unsafe.Add(a, _consts[46]))
	if d1 != g {
		goto aO
	}
	d2 = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = d2
aO:
	d3 = *(*int32)(unsafe.Add(a, _consts[48]))
	if d3 != g {
		goto aP
	}
	d4 = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = d4
aP:
	d5 = *(*int32)(unsafe.Add(a, _consts[50]))
	if d5 != g {
		goto aQ
	}
	d6 = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = d6
aQ:
	d7 = *(*int32)(unsafe.Add(a, _consts[52]))
	if d7 != g {
		goto aR
	}
	d8 = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = d8
aR:
	d9 = *(*int32)(unsafe.Add(a, _consts[54]))
	if d9 != g {
		goto aS
	}
	ea = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = ea
aS:
	eb = *(*int32)(unsafe.Add(a, _consts[56]))
	if eb != g {
		goto aT
	}
	ec = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = ec
aT:
	ed = *(*int32)(unsafe.Add(a, _consts[58]))
	if ed != g {
		goto O
	}
	ee = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = ee
O:
	ir = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = is
	Fn2643(m, b+3040, b+1760, 73232, 1302632)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	bJ = it & 4294967167
	if bJ == 67 {
		goto aU
	}
	if bJ == 67 {
		goto aV
	}
	db = float64(0)
aW:
	bV = r
	bW = 2
	dc = ai
	dd = db
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = bW
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = dd
	cn = bV
	de = dc
	goto H
al:
	if bw == 0 {
		goto d
	}
	hM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = hN
	dN = Fn2518(m, b+2064)
	a = m.M
	if dN == 0 {
		goto d
	}
	goto C
aH:
	if W == 0 {
		goto d
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = hS
	dP = Fn2518(m, b+2032)
	a = m.M
	if dP == 0 {
		goto d
	}
	goto aI
k:
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = h6
	goto aK
l:
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = ic
	goto aL
m:
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = in
	Fn1035(m, b+5328, b+1824, b+1808)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = ip
	goto N
aM:
	if bI != 1 {
		goto m
	}
	if bH != 1 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 1
	mF = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	mG = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_add(mF, mG)
	goto N
aU:
	iu = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = iv
	Fn2643(m, b+3024, b+1744, 73232, 1302704)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	if bK == 0 {
		goto J
	}
	eh = *(*int32)(unsafe.Add(a, uint32(d)))
	if bK != 7 {
		goto aY
	}
	mH = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	if base.I32_trunc_sat_f64_u(mH) == 0 {
		goto J
	}
aY:
	aE = e + eh
	iw = int64(*(*uint8)(unsafe.Add(a, uint32(aE)+928)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = iw
	mI = *(*float64)(unsafe.Add(a, uint32(aE)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = mI
	aF = 0
	aG = Fn2512(m, aF, 6)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, _consts[1]))
	aH = aG + ei
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(aH))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = base.F64_convert_i32_u(aG)
	bL = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bL
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = iB
	Fn1725(m, b+3008, b+1728, b+1712, b+1696)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+3016))
	if I < 6 {
		goto n
	}
	mJ = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	if base.B2i32(I == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mJ) == 0) != 0 {
		goto n
	}
	if I|128 == 195 {
		goto n
	}
	bM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bM
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = iD
	bN = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bM
	Fn1158(m, b+2992, b+1680, b+1664)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
aZ:
	bO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bO
	bP = 4681896432930652160
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bO
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = iH
	Fn1199(m, b+2976, b+1648, b+1632)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+2984))
	if J < 6 {
		goto o
	}
	mK = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	if base.B2i32(J == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mK) == 0) != 0 {
		goto o
	}
	if J|128 == 195 {
		goto o
	}
	bQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bQ
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = iJ
	bR = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bQ
	Fn1158(m, b+2960, b+1616, b+1600)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
a0:
	bS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bS
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = iN
	bT = 4681472571198144512
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bS
	Fn1199(m, b+2944, b+1584, b+1568)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	if r&4294967167 != 67 {
		goto a1
	}
	if bU&4294967167 != 67 {
		goto p
	}
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = iR
	Fn2618(m, b+2928, b+1520, b+1504)
	a = m.M
P:
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = iY
	y = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = y
	aj = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	if y&-129 != 67 {
		goto Q
	}
	h = base.I32_trunc_sat_f64_u(aj)
	ep = *(*int32)(unsafe.Add(a, _consts[44]))
	if ep != h {
		goto a2
	}
	eq = 0
	*(*int32)(unsafe.Add(a, _consts[45])) = eq
a2:
	er = *(*int32)(unsafe.Add(a, _consts[46]))
	if er != h {
		goto a3
	}
	es = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = es
a3:
	et = *(*int32)(unsafe.Add(a, _consts[48]))
	if et != h {
		goto a4
	}
	eu = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = eu
a4:
	ev = *(*int32)(unsafe.Add(a, _consts[50]))
	if ev != h {
		goto a5
	}
	ew = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = ew
a5:
	ex = *(*int32)(unsafe.Add(a, _consts[52]))
	if ex != h {
		goto a6
	}
	ey = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = ey
a6:
	ez = *(*int32)(unsafe.Add(a, _consts[54]))
	if ez != h {
		goto a7
	}
	eA = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = eA
a7:
	eB = *(*int32)(unsafe.Add(a, _consts[56]))
	if eB != h {
		goto a8
	}
	eC = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = eC
a8:
	eD = *(*int32)(unsafe.Add(a, _consts[58]))
	if eD != h {
		goto Q
	}
	eE = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = eE
Q:
	bV = y
	bW = y
	dc = aj
	dd = aj
	goto aX
aV:
	db = float64(1)
	goto aW
n:
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = iF
	goto aZ
o:
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = iL
	goto a0
p:
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = iV
	Fn1035(m, b+5328, b+1552, b+1536)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = iX
	goto P
a1:
	if r != 1 {
		goto p
	}
	if bU != 1 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 1
	mL = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_add(ai, mL)
	goto P
h:
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = jb
	goto ax
i:
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = jk
	goto ay
j:
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = jx
	Fn1035(m, b+5328, b+1072, b+1056)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = jz
	goto L
az:
	if b9 != 1 {
		goto j
	}
	if Y != 1 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 1
	mQ = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	mR = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_add(mQ, mR)
	goto L
D:
	aM = e + e7
	jB = int64(*(*uint8)(unsafe.Add(a, uint32(aM)+928)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = jB
	mT = *(*float64)(unsafe.Add(a, uint32(aM)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = mT
	aN = 0
	aO = Fn2512(m, aN, 6)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, _consts[1]))
	aP = aO + e9
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(aP))) = p
	cb = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cb
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = base.F64_convert_i32_u(aO)
	jC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = jG
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cb
	Fn1725(m, b+5296, b+1488, b+1472, b+1456)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = cc
	jH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = jH
	N = base.I32_wrap_i64(cc)
	if N < 6 {
		goto q
	}
	mU = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	if base.B2i32(N == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mU) == 0) != 0 {
		goto q
	}
	if N|128 == 195 {
		goto q
	}
	cd = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = cd
	ce = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ce
	jI = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = jJ
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ce
	Fn1158(m, b+5328, b+1440, b+1424)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	jK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = jL
a9:
	cf = 4681898082198093824
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = cf
	cg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cg
	jO = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = jP
	Fn1199(m, b+5328, b+1408, b+1392)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ch
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = jQ
	O = base.I32_wrap_i64(ch)
	if O < 6 {
		goto r
	}
	mV = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	if base.B2i32(O == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mV) == 0) != 0 {
		goto r
	}
	if O|128 == 195 {
		goto r
	}
	ci = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = ci
	cj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = cj
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = jS
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cj
	Fn1158(m, b+5328, b+1376, b+1360)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	jT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = jU
ba:
	ck = 4681472571198144512
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = ck
	cl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = cl
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = jY
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cl
	Fn1199(m, b+5328, b+1344, b+1328)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = Z
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = jZ
	cm = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	if cm&4294967167 != 67 {
		goto bb
	}
	if Z&4294967167 != 67 {
		goto s
	}
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = j3
	Fn2618(m, b+5328, b+1280, b+1264)
	a = m.M
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = j5
R:
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = kc
	A = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = A
	al = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	if A&-129 != 67 {
		goto S
	}
	j = base.I32_trunc_sat_f64_u(al)
	fg = *(*int32)(unsafe.Add(a, _consts[44]))
	if fg != j {
		goto bc
	}
	fh = 0
	*(*int32)(unsafe.Add(a, _consts[45])) = fh
bc:
	fi = *(*int32)(unsafe.Add(a, _consts[46]))
	if fi != j {
		goto bd
	}
	fj = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = fj
bd:
	fk = *(*int32)(unsafe.Add(a, _consts[48]))
	if fk != j {
		goto be
	}
	fl = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = fl
be:
	fm = *(*int32)(unsafe.Add(a, _consts[50]))
	if fm != j {
		goto bf
	}
	fn = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = fn
bf:
	fo = *(*int32)(unsafe.Add(a, _consts[52]))
	if fo != j {
		goto bg
	}
	fp = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = fp
bg:
	fq = *(*int32)(unsafe.Add(a, _consts[54]))
	if fq != j {
		goto bh
	}
	fr = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = fr
bh:
	fs = *(*int32)(unsafe.Add(a, _consts[56]))
	if fs != j {
		goto bi
	}
	ft = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = ft
bi:
	fu = *(*int32)(unsafe.Add(a, _consts[58]))
	if fu != j {
		goto S
	}
	fv = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = fv
S:
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = al
	cn = A
	de = al
	goto H
q:
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = jN
	goto a9
r:
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = jW
	goto ba
s:
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = j9
	Fn1035(m, b+5328, b+1312, b+1296)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = kb
	goto R
bb:
	if cm != 1 {
		goto s
	}
	if Z != 1 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 1
	mW = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	mX = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_add(mW, mX)
	goto R
au:
	fQ = *(*int32)(unsafe.Add(a, uint32(d)))
	kn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ko
	Fn178(m, b+2912, fQ, b+992)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	goto G
g:
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = 37
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = base.F64_convert_i32_u(aS)
	aT = e + aS
	ku = int64(*(*uint8)(unsafe.Add(a, uint32(aT)+1136)))
	mZ = *(*float64)(unsafe.Add(a, uint32(aT)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = mZ
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = kw
	fU = Fn2624(m, b+896, 97496, 5)
	a = m.M
	if fU == 0 {
		goto c
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(cr+-1) {
		goto bj
	}
	dh = *(*float64)(unsafe.Add(a, uint32(l6)))
	di = float64(0)
	if base.F64_gt(dh, di)|base.F64_lt(dh, di) == 1 {
		goto T
	}
c:
	kE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = kF
bk:
	kG = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = kJ
	fY = 3
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(aU<<1)+uint32(_consts[20]))))
	P = aU * 12
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[21])))
	fZ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[22])))
	if uint32(fZ) <= uint32(v) {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[21]))) = v + aV
	f0 = *(*int32)(unsafe.Add(a, _consts[23]))
	f1 = 7
	*(*uint8)(unsafe.Add(a, uint32(f0+int32(uint32(v)>>4)))) = uint8(f1)
	w = v
bm:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = base.F64_convert_i32_u(w)
	f3 = 0
	f4 = *(*int32)(unsafe.Add(a, _consts[1]))
	x = f4 + w
	*(*uint16)(unsafe.Add(a, uint32(x)+2)) = uint16(fY)
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(f3)
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = 65536
	aW = w + 16
	aX = 2147483647
	if uint32(aW) < uint32(aX) {
		goto bn
	}
	aY = aX
bo:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aY
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = kL
	m0 = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	l = e + base.I32_trunc_sat_f64_u(m0)
	f5 = 195
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(f5)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4679765029640208384
	m1 = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = m1
	kM = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(kM)
	m2 = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	*(*float64)(unsafe.Add(a, uint32(l)+40)) = m2
	kN = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*uint8)(unsafe.Add(a, uint32(l)+18)) = uint8(kN)
	f6 = 3
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(f6)
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	if aZ != 0 {
		goto bp
	}
	f7 = 0
	f8 = m.G0
	n = f8 - 32
	m.G0 = n
	f9 = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[66])))
	Q = Fn2603(m, q, q)
	a = m.M
	a0 = q << 3
	if a0 == f7 {
		goto bq
	}
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	ga = *(*int32)(unsafe.Add(a, uint32(R+Q)+4))
	base.MemoryCopy(m, R+ga, R+104248, a0)
bq:
	if q < 1 {
		goto br
	}
	gb = 0
	gc = *(*int32)(unsafe.Add(a, _consts[1]))
	S = 104248
	T = gb
	U = gc
bs:
	ct = *(*int64)(unsafe.Add(a, uint32(U+S)))
	if ct&-8796093022208 != -1618481116086272 {
		a1 = U
		goto bt
	}
	gd = Fn2612(m, base.I32_wrap_i64(ct))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(n)+16)) = base.F64_convert_i32_u(gd)
	cu = 72
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = cu
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cu
	kO = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(n))) = kO
	Fn2609(m, Q, T, n)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, _consts[1]))
	a1 = ge
bt:
	a2 = T + 1
	if q != a2 {
		S = S + 8
		T = a2
		U = a1
		goto bs
	}
br:
	m.G0 = n + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(Q)
	cv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cv
	kP = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = kR
	Fn1487(m, b+5328, b+832, 1067192, b+816)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
bu:
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = kS
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = B
	kT = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = kT
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = B
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = kX
	Fn1720(m, l4, b+800, b+784, b+768, b+752)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 37
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_convert_i32_u(a3)
	a4 = e + a3
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[60]))))
	m3 = *(*float64)(unsafe.Add(a, uint32(a4)+uint32(_consts[61])))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = m3
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cw
	kY = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = k2
	Fn1718(m, b+5328, b+736, b+720, b+704)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = k4
	Fn2643(m, b+5328, b+688, 97888, 1302848)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = cx
	if co != 67 {
		goto U
	}
	o = base.I32_trunc_sat_f64_u(t)
	gj = *(*int32)(unsafe.Add(a, _consts[44]))
	if gj != o {
		goto bv
	}
	gk = 0
	*(*int32)(unsafe.Add(a, _consts[45])) = gk
bv:
	gl = *(*int32)(unsafe.Add(a, _consts[46]))
	if gl != o {
		goto bw
	}
	gm = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = gm
bw:
	gn = *(*int32)(unsafe.Add(a, _consts[48]))
	if gn != o {
		goto bx
	}
	gp = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = gp
bx:
	gq = *(*int32)(unsafe.Add(a, _consts[50]))
	if gq != o {
		goto by
	}
	gr = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = gr
by:
	gs = *(*int32)(unsafe.Add(a, _consts[52]))
	if gs != o {
		goto bz
	}
	gt = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = gt
bz:
	gu = *(*int32)(unsafe.Add(a, _consts[54]))
	if gu != o {
		goto bA
	}
	gv = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = gv
bA:
	gw = *(*int32)(unsafe.Add(a, _consts[56]))
	if gw != o {
		goto bB
	}
	gx = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = gx
bB:
	gy = *(*int32)(unsafe.Add(a, _consts[58]))
	if gy != o {
		goto U
	}
	gz = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = gz
U:
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = s
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = k8
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = s
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = k9
	Fn1713(m, b+2464, b+672, b+656, b+640)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 2
	gB = *(*int32)(unsafe.Add(a, uint32(b)+2472))
	m4 = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	am = base.F64_convert_i32_u(base.B2i32(gB != 7) | base.B2i32(base.I32_trunc_sat_f64_u(m4) != 0))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = am
	dl = float64(0)
	if base.F64_gt(am, dl)|base.F64_lt(am, dl) != 0 {
		goto bC
	}
	la = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = lb
	a5 = Fn2624(m, b+624, 72952, 5)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_s(a5)
	if a5 == 0 {
		goto bD
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cz
	Fn2643(m, b+5328, b+608, 97888, 1302920)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = cB
	lc = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ld
	Fn179(m, b+2880, b+592)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	le = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = lj
	Fn1713(m, b+5328, b+576, b+560, b+544)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = ll
bD:
	lm = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = ln
bC:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = ab
	lo = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = lo
	if 1 < uint64(ab+-1) {
		goto bE
	}
	dm = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	dn = float64(0)
	if base.F64_gt(dm, dn)|base.F64_lt(dm, dn) != 1 {
		goto t
	}
V:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	if 1 < uint64(cK+-1) {
		goto bF
	}
	do = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	dp = float64(0)
	if base.F64_gt(do, dp)|base.F64_lt(do, dp) != 1 {
		goto u
	}
	goto b
av:
	if cq == 0 {
		goto g
	}
	ks = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = kt
	fT = Fn2518(m, b+912)
	a = m.M
	if fT != 0 {
		goto b
	}
	goto g
T:
	kz = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = kA
	Fn2643(m, b+5328, b+864, 73216, 1302776)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = aa
	kB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = kB
	if 1 < uint64(aa+-1) {
		goto bG
	}
	dj = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	dk = float64(0)
	if base.F64_gt(dj, dk)|base.F64_lt(dj, dk) != 1 {
		goto c
	}
bH:
	cs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = cs
	goto bk
bj:
	if cr == 0 {
		goto c
	}
	kx = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ky
	fV = Fn2518(m, b+880)
	a = m.M
	if fV == 0 {
		goto c
	}
	goto T
bG:
	if aa == 0 {
		goto c
	}
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = kD
	fX = Fn2518(m, b+848)
	a = m.M
	if fX == 0 {
		goto c
	}
	goto bH
bl:
	f2 = Fn2534(m, aV, 7)
	a = m.M
	w = f2
	goto bm
bn:
	aY = aW
	goto bo
bp:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(aZ)
	goto bu
t:
	lr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ls
	a6 = Fn2624(m, b+512, 73024, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = base.F64_convert_i32_s(a6)
	if a6 == 0 {
		goto bI
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cD
	Fn2643(m, b+2896, b+496, 97888, 1302992)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	lt = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = lu
	m5 = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	lv = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	if 33030144 <= uint32(b+5328) {
		goto W
	}
	gH = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(gH-(b+5328)) < 131073 {
		goto W
	}
	Fn935(m, b+5328)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
W:
	cF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = cF
	V = base.I32_wrap_i64(lv)
	if V < 6 {
		goto v
	}
	if base.B2i32(V == 7)&base.B2i32(base.I32_trunc_sat_f64_u(m5) == 0) != 0 {
		goto v
	}
	if V|128 == 195 {
		goto v
	}
	cG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = cG
	lw = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = lx
	cH = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cG
	Fn1158(m, b+5312, b+480, b+464)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
bJ:
	cI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = cI
	cJ = 4681496210698141696
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cI
	lA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = lB
	Fn1199(m, b+2864, b+448, b+432)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	lC = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = lH
	Fn1713(m, b+5328, b+416, b+400, b+384)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = lJ
bI:
	lK = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = lL
	goto V
bE:
	if ab == 0 {
		goto t
	}
	lp = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = lq
	gF = Fn2518(m, b+528)
	a = m.M
	if gF != 0 {
		goto V
	}
	goto t
v:
	ly = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = lz
	goto bJ
u:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cL
	Fn2643(m, b+5328, b+352, 69736, 1303064)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = ad
	cN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cN
	cO = 4680792523256365056
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ac
	lO = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = lP
	Fn1713(m, b+2848, b+336, b+320, b+304)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	m6 = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = m6
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(cP)
	if uint32(base.I32_wrap_i64(cP)) < 3 {
		goto w
	}
	gP = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[16]))
	if a7 == gP {
		goto w
	}
	if uint32(f) < uint32(a7) {
		goto bK
	}
	gQ = *(*int32)(unsafe.Add(a, _consts[17]))
	a8 = int32(uint32(f) >> 5)
	a9 = gQ + a8&134217472 + a8&224
	lQ = *(*int64)(unsafe.Add(a, uint32(a9)))
	lR = *(*int64)(unsafe.Add(a, uint32(a9)+16))
	if lQ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(lR^-1) == 0 {
		goto w
	}
bK:
	gR = *(*int32)(unsafe.Add(a, _consts[18]))
	gS = 1
	*(*uint8)(unsafe.Add(a, uint32(gR+int32(uint32(f)>>9)))) = uint8(gS)
w:
	cQ = 4680792523256365056
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cQ
	cR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cR
	gT = *(*int32)(unsafe.Add(a, uint32(d)))
	lS = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = lT
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cR
	lU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = lV
	Fn294(m, b+5328, gT, b+288, b+272, b+256)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	lW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = lX
	ba = Fn2624(m, b+240, 72952, 5)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = base.F64_convert_i32_s(ba)
	if ba == 0 {
		goto bL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = 37
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = base.F64_convert_i32_u(bb)
	bc = e + bb
	cS = int64(*(*uint8)(unsafe.Add(a, uint32(bc)+800)))
	m7 = *(*float64)(unsafe.Add(a, uint32(bc)+792))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = m7
	cT = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = cT
	cU = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = cS
	lY = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = lZ
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cU
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l7
	Fn1716(m, b+5328, b+224, b+208, b+192)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = cW
	gW = 0
	bd = Fn2512(m, gW, 6)
	a = m.M
	gX = *(*int32)(unsafe.Add(a, _consts[1]))
	be = bd + gX
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(be))) = ax + 798
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_convert_i32_u(bd)
	gY = *(*int32)(unsafe.Add(a, uint32(b)+3096))
	if gY == 0 {
		goto ae
	}
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = mb
	Fn1562(m, b+5328, b+176, 98336, b+160, 1303136, 1)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = md
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+3112))
	if g0 == 0 {
		goto ad
	}
	me = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mh
	Fn1562(m, b+5328, b+144, 98320, b+128, 1303208, 1)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = mj
bL:
	g2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 33030144 <= uint32(b+5328) {
		goto X
	}
	g3 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g3-(b+5328)) < 131073 {
		goto X
	}
	Fn935(m, b+5328)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
X:
	bf = e + g2
	m8 = *(*float64)(unsafe.Add(a, uint32(bf)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = m8
	cX = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = cX
	cY = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = cY
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(bf)+784)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cZ
	mk = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ml
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cY
	mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mm
	Fn1716(m, b+5280, b+112, b+96, b+80)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	mn = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = mo
	Fn2643(m, b+5328, b+64, 88264, 1303280)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	Fn2643(m, b+5328, b+48, 97288, 1303352)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	mp = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b))) = ms
	Fn1713(m, b+5328, b+32, b+16, b)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	goto b
bF:
	if cK == 0 {
		goto u
	}
	lM = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = lN
	gM = Fn2518(m, b+368)
	a = m.M
	if gM != 0 {
		goto b
	}
	goto u
ab:
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c0
	goto ac
}
func Fn644(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var dw, b, dx, dy, d, aS, aT, ak, R, dz, dA, dB, dC, h, dD, aU int32
	var dE, aV, dF, g, dG, aW, dH, aX, aY, dI, dJ, S, al, dK, dL, T int32
	var U, dM, dN, dO, L, V, dP, dQ, dR, aZ, a0, dS, dT, dU, a1, dV int32
	var a2, dW, dX, a3, dY, dZ, d0, a4, d1, a5, d2, d3, a6, d4, d5, d6 int32
	var d7, a7, a8, am, a9, s, ba, an, d8, d9, ea, eb, ec, ed, ee, ef int32
	var k, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu int32
	var ev, ew, bb, bc, ex, W, l, ey, ez, eA, eB, eC, eD, eE, eF, eG int32
	var eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, bd, eR, eS, eT, eU, be int32
	var bf, ao, bg, ap, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, bh, bi int32
	var bj, e5, e6, e7, e8, e9, fa, X, F, fb, fc, fd, fe, ff, bk, t int32
	var bl, aq, fg, fh, fi, fj, fk, fl, fm, bm, u, bn, ar, fn, fo, fp int32
	var fq, fr, fs, ft, bo, bp, as, bq, br, v, bs, at, fu, fv, fw, fx int32
	var fy, fz, fA, fB, Y, G, fC, fD, e, bt, au, fE, fF, fG, bu, fH int32
	var fI, fJ, fK, fL, fM, fN, fO, fP, bv, bw, av, bx, w, by, aw, fQ int32
	var fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, ax, bz, H int32
	var f4, f5, f, bA, ay, f6, f7, f8, bB, f9, n, ga, gb, gc, gd, ge int32
	var gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, o, gs, gt, gu int32
	var gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, bC, bD, az int32
	var Z, gI, gJ, gK, aa, aA, bE, bF, aB, ab, gL, gM, gN, N, O, bG int32
	var gO, bH, gP, aC, bI, bJ, gQ, gR, bK, gS, gT, p, gU, gV, gW, gX int32
	var gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd int32
	var he, bL, hf, bM, ac, hg, hh, ad, aD, hi, hj, hk int32
	var c, bN, hl, hm, aE, hn, ho, hp, bO, hq, hr, hs, bP, ht, hu, hv int64
	var hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, bQ, hG, hH, bR, hI, hJ int64
	var hK, hL, hM, x, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY int64
	var hZ, h0, h1, h2, bS, bT, h3, bU, h4, h5, h6, h7, q, h8, bV, bW int64
	var h9, ia, ib, ic, bX, id, ie, bY, ig, ih, bZ, ii, ij, b0, ik, il int64
	var im, in, io, b1, y, b2, b3, ip, b4, iq, ir, is, it, iu, b5, b6 int64
	var iv, iw, ix, iy, b7, b8, iz, iA, iB, iC, b9, ca, cb, iD, iE, iF int64
	var iG, iH, cc, iI, cd, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT int64
	var iU, iV, iW, iX, iY, aF, iZ, i0, i1, i2, i3, i4, P, ce, cf, i5 int64
	var i6, cg, i7, i8, i9, ja, jb, z, jc, jd, je, jf, jg, jh, ji, jj int64
	var jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ch, ci, ju, cj, jv, jw int64
	var jx, jy, jz, ck, A, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK int64
	var jL, jM, jN, jO, jP, jQ, jR, cl, cm, jS, cn, jT, jU, jV, jW, jX int64
	var jY, jZ, B, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc int64
	var kd, ke, kf, kg, kh, co, cp, ki, cq, kj, kk, kl, km, kn, aG, ko int64
	var kp, kq, kr, ks, kt, ku, cr, C, cs, ct, kv, kw, kx, ky, kz, aH int64
	var kA, kB, kC, kD, kE, cu, kF, kG, cv, kH, kI, cw, cx, aI, aJ, cy int64
	var cz, kJ, kK, cA, kL, kM, kN, kO, D, kP, kQ, kR, kS, kT, kU, kV int64
	var kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, cB, cC, k7, cD, k8 int64
	var k9, la, lb, lc, aK, ld, le, lf, aL, lg, lh, li, lj, lk, ll, lm int64
	var ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, cE, E, cF, cG, lx, ly int64
	var lz, lA, lB, ae, aM, lC, lD, cH, cI, cJ, cK, cL, af, cM, aN, ag int64
	var cN, lE, lF, lG, lH, lI, lJ, lK, lL, cO, cP, ah, cQ, cR, lM, lN int64
	var lO, lP, lQ, lR, lS, cS, lT, lU, cT, cU, lV, lW, cV, lX, lY, lZ int64
	var l3, l4, l5, l6, l7, l8, l9, ma, mb, mc, md, me, mf, mg, mh, mi int64
	var mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my int64
	var mz, mA, mB, cW int64
	var mC, mD, cX, cY, mE, cZ, c0, mF, c1, c2, mG, mH, r, c3, mI, c4 float64
	var ai, c5, c6, mJ, c7, c8, mK, c9, mL, mM, da, mN, mO, db, dc, mP float64
	var i, mQ, mR, mS, I, mT, J, mU, dd, de, mV, mW, df, aO, dg, dh float64
	var di, dj, dk, dl, dm, dn, K, mX, do, dp, dq, dr, mY, mZ, m0, ds float64
	var aP, aj, aQ, j, aR, dt, m1, du, m2, Q, m3, dv float64
	_, _ = ef, fb
	dw = m.G0
	b = dw - 4544
	m.G0 = b
	if 33030144 <= uint32(b+2480) {
		goto G
	}
	dx = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dx-(b+2480)) < 131073 {
		goto G
	}
	Fn935(m, b+2480)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
G:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = c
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
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aS<<1)+uint32(_consts[20]))))
	ak = aS * 12
	R = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[21])))
	dz = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[22])))
	if uint32(dz) <= uint32(R) {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[21]))) = R + aT
	dA = *(*int32)(unsafe.Add(a, _consts[23]))
	dB = 37
	*(*uint8)(unsafe.Add(a, uint32(dA+int32(uint32(R)>>4)))) = uint8(dB)
	h = R
ar:
	dD = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(dD+h))) = l1
	aU = 0
	dE = *(*int32)(unsafe.Add(a, _consts[1]))
	aV = dE + h + aU
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aV)+16)) = uint8(aU)
	dF = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(dF+h)+4)) = 1
	g = d + h
	mC = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = mC
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bN)
	if uint32(base.I32_wrap_i64(bN)) < 3 {
		goto h
	}
	dG = 0
	aW = *(*int32)(unsafe.Add(a, _consts[16]))
	if aW == dG {
		goto h
	}
	if uint32(h) < uint32(aW) {
		goto as
	}
	dH = *(*int32)(unsafe.Add(a, _consts[17]))
	aX = int32(uint32(h) >> 5)
	aY = dH + aX&134217472 + aX&224
	hl = *(*int64)(unsafe.Add(a, uint32(aY)))
	hm = *(*int64)(unsafe.Add(a, uint32(aY)+16))
	if hl&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(h)>>4)))%64))&(hm^-1) == 0 {
		goto h
	}
as:
	dI = *(*int32)(unsafe.Add(a, _consts[18]))
	dJ = 1
	*(*uint8)(unsafe.Add(a, uint32(dI+int32(uint32(h)>>9)))) = uint8(dJ)
h:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	al = d + S
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[69]))))
	if aE == 7 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 2
	mD = *(*float64)(unsafe.Add(a, uint32(al)+uint32(_consts[70])))
	cY = mD
au:
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aE
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_convert_i32_u(S)
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aE
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = hp
	Fn642(m, b+4528, S, b+1872, b+1856)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(g)))
	T = dL
av:
	U = d + T
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[71]))))
	if dM == 7 {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 2
	mE = *(*float64)(unsafe.Add(a, uint32(U)+uint32(_consts[72])))
	c0 = mE
ax:
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[71]))))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bO
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = hs
	Fn642(m, b+4528, T, b+1840, b+1824)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(g)))
	L = dO
ay:
	V = d + L
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[73]))))
	if dP == 7 {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 2
	mF = *(*float64)(unsafe.Add(a, uint32(V)+uint32(_consts[74])))
	c2 = mF
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_convert_i32_u(L)
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[73]))))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bP
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = hv
	Fn642(m, b+4528, L, b+1808, b+1792)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(g)))
	aZ = dR
aB:
	a0 = d + aZ
	hw = int64(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[75]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = hw
	mG = *(*float64)(unsafe.Add(a, uint32(a0)+uint32(_consts[76])))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = mG
	dS = *(*int32)(unsafe.Add(a, uint32(b)+2424))
	if dS == 6 {
		goto aC
	}
	dT = 0
	dU = *(*int32)(unsafe.Add(a, _consts[41]))
	a1 = Fn2512(m, dT, 6)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, _consts[1]))
	a2 = a1 + dV
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(a2))) = dU + 866
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(a1)
aC:
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = hA
	Fn1731(m, b+4528, b+1776, b+1760)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(g)))
	a3 = d + dX
	hB = int64(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[77]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = hB
	mH = *(*float64)(unsafe.Add(a, uint32(a3)+uint32(_consts[78])))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = mH
	dY = *(*int32)(unsafe.Add(a, uint32(b)+2424))
	if dY == 6 {
		goto aD
	}
	dZ = 0
	d0 = *(*int32)(unsafe.Add(a, _consts[41]))
	a4 = Fn2512(m, dZ, 6)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, _consts[1]))
	a5 = a4 + d1
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(a5))) = d0 + 866
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(a4)
aD:
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = hF
	Fn1731(m, b+4528, b+1744, b+1728)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = 0
	r = float64(0)
aE:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 1
	d3 = *(*int32)(unsafe.Add(a, uint32(g)))
	a6 = d + d3
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[79]))))
	c3 = *(*float64)(unsafe.Add(a, uint32(a6)+uint32(_consts[80])))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bQ
	if bQ != 72 {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 1
	d4 = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(c3))))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(d4)
aG:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = r
	bR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = bR
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if hI != bR {
		goto aH
	}
	mI = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	if base.F64_lt(r, mI) != 0 {
		goto H
	}
d:
	eQ = *(*int32)(unsafe.Add(a, uint32(g)))
	bd = d + eQ
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(bd)+uint32(_consts[79]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bZ
	c8 = *(*float64)(unsafe.Add(a, uint32(bd)+uint32(_consts[80])))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = c8
	if bZ != 72 {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 1
	eR = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(c8))))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_convert_i32_u(eR)
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = 0
	b0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = b0
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	if ik != b0 {
		goto aK
	}
	mK = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	if base.F64_gt(mK, float64(0)) != 0 {
		goto I
	}
i:
	iX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = iY
	Fn2643(m, b+4528, b+1520, 94816, 1188224)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aF
	mO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = mO
	if 1 < uint64(aF+-1) {
		goto aL
	}
	db = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	dc = float64(0)
	if base.F64_gt(db, dc)|base.F64_lt(db, dc) != 1 {
		goto j
	}
J:
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = i4
	Fn2643(m, b+4528, b+1488, 97040, 1188296)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = P
	ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = ce
	if P == 0 {
		goto k
	}
	if P != 7 {
		goto aM
	}
	mP = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	if base.I32_trunc_sat_f64_u(mP) == 0 {
		goto k
	}
aM:
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = 0
	X = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	cf = P
	i = float64(0)
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	F = base.I32_wrap_i64(cf)
	fb = base.B2i32(F != 72)
	if F != 72 {
		goto aO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 1
	mQ = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	fc = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(mQ))))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_convert_i32_u(fc)
aP:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = i
	cg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = cg
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	if i7 != cg {
		goto aQ
	}
	mR = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	if base.F64_lt(i, mR) != 0 {
		goto K
	}
k:
	cW = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cW
	*(*int64)(unsafe.Add(a, uint32(l0))) = cW
	m.G0 = b + 4544
	return
a:
	return
aq:
	dC = Fn2534(m, aT, 37)
	a = m.M
	h = dC
	goto ar
at:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 2
	cX = *(*float64)(unsafe.Add(a, uint32(al)+uint32(_consts[70])))
	if base.I32_trunc_sat_f64_u(cX) == 0 {
		T = S
		goto av
	}
	cY = cX
	goto au
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 2
	cZ = *(*float64)(unsafe.Add(a, uint32(U)+uint32(_consts[72])))
	if base.I32_trunc_sat_f64_u(cZ) == 0 {
		L = T
		goto ay
	}
	c0 = cZ
	goto ax
az:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 2
	c1 = *(*float64)(unsafe.Add(a, uint32(V)+uint32(_consts[74])))
	if base.I32_trunc_sat_f64_u(c1) == 0 {
		aZ = L
		goto aB
	}
	c2 = c1
	goto aA
aR:
	Fn2532(m, 42, 67560)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = hH
	Fn1721(m, b+2432, b+1712)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto aG
H:
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 37
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = base.F64_convert_i32_u(a7)
	a8 = d + a7
	am = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[79]))))
	c4 = *(*float64)(unsafe.Add(a, uint32(a8)+uint32(_consts[80])))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = base.I64_extend_i32_u(am)
	if am != 72 {
		goto aS
	}
	if base.F64_gt(r, float64(-1)) == 0 {
		goto L
	}
	if base.F64_lt(r, float64(4.294967296e+09)) == 0 {
		goto L
	}
	s = base.I32_trunc_sat_f64_u(r)
aT:
	if 2147483646 < uint32(s) {
		goto M
	}
	if base.F64_ne(r, base.F64_convert_i32_u(s)) != 0 {
		goto M
	}
	ba = base.I32_trunc_sat_f64_u(c4)
	an = d + ba
	d8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if uint32(d8) <= uint32(s) {
		goto l
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if uint32(d9) <= uint32(s) {
		goto l
	}
	ea = *(*int32)(unsafe.Add(a, uint32(an)+4))
	x = *(*int64)(unsafe.Add(a, uint32(d+ea+s<<3)))
	if x == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(x) {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
m:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bT
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = h3
	if base.I32_wrap_i64(bT) != 0 {
		goto aV
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u(ba)
	bU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bU
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h4
	Fn1614(m, b+2320, b+80, s)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
aV:
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = h6
n:
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = h7
	q = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = q
	ai = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	ef = base.B2i32(q&-129 != 67)
	if q&-129 != 67 {
		goto N
	}
	k = base.I32_trunc_sat_f64_u(ai)
	eg = *(*int32)(unsafe.Add(a, _consts[44]))
	if eg != k {
		goto aW
	}
	eh = 0
	*(*int32)(unsafe.Add(a, _consts[45])) = eh
aW:
	ei = *(*int32)(unsafe.Add(a, _consts[46]))
	if ei != k {
		goto aX
	}
	ej = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = ej
aX:
	ek = *(*int32)(unsafe.Add(a, _consts[48]))
	if ek != k {
		goto aY
	}
	el = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = el
aY:
	em = *(*int32)(unsafe.Add(a, _consts[50]))
	if em != k {
		goto aZ
	}
	en = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = en
aZ:
	eo = *(*int32)(unsafe.Add(a, _consts[52]))
	if eo != k {
		goto a0
	}
	ep = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = ep
a0:
	eq = *(*int32)(unsafe.Add(a, _consts[54]))
	if eq != k {
		goto a1
	}
	er = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = er
a1:
	es = *(*int32)(unsafe.Add(a, _consts[56]))
	if es != k {
		goto a2
	}
	et = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = et
a2:
	eu = *(*int32)(unsafe.Add(a, _consts[58]))
	if eu != k {
		goto N
	}
	ev = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = ev
N:
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h8
	Fn2643(m, b+2352, b+64, 96392, 1186496)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if bW != 1 {
		goto a3
	}
	W = base.B2i32(bV == 1) & base.F64_eq(c6, c5)
O:
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_convert_i32_s(W)
	if W == 0 {
		goto P
	}
	if q&-129 != 67 {
		goto Q
	}
	l = base.I32_trunc_sat_f64_u(ai)
	ey = *(*int32)(unsafe.Add(a, _consts[44]))
	if ey != l {
		goto a4
	}
	ez = 0
	*(*int32)(unsafe.Add(a, _consts[45])) = ez
a4:
	eA = *(*int32)(unsafe.Add(a, _consts[46]))
	if eA != l {
		goto a5
	}
	eB = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = eB
a5:
	eC = *(*int32)(unsafe.Add(a, _consts[48]))
	if eC != l {
		goto a6
	}
	eD = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = eD
a6:
	eE = *(*int32)(unsafe.Add(a, _consts[50]))
	if eE != l {
		goto a7
	}
	eF = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = eF
a7:
	eG = *(*int32)(unsafe.Add(a, _consts[52]))
	if eG != l {
		goto a8
	}
	eH = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = eH
a8:
	eI = *(*int32)(unsafe.Add(a, _consts[54]))
	if eI != l {
		goto a9
	}
	eJ = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = eJ
a9:
	eK = *(*int32)(unsafe.Add(a, _consts[56]))
	if eK != l {
		goto ba
	}
	eL = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = eL
ba:
	eM = *(*int32)(unsafe.Add(a, _consts[58]))
	if eM != l {
		goto Q
	}
	eN = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = eN
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = q
	if base.I32_wrap_i64(q) == 0 {
		goto aR
	}
	bX = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bX
	id = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ie
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bY
	*(*int64)(unsafe.Add(a, uint32(b))) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bX
	Fn1562(m, b+2304, b+16, 96392, b, 1186568, 1)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
P:
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ih
	mJ = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	c7 = base.F64_add(mJ, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = c7
	r = c7
	goto aE
aH:
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = hM
	d6 = Fn2637(m, b+1696, b+1680)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if d6 != -1 {
		goto d
	}
	goto H
l:
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = bS
	goto m
aS:
	if am&127 != 67 {
		goto bb
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hU
	Fn1117(m, b+4528, b+144, b+128)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = hW
	goto n
L:
	if base.F64_gt(r, float64(0)) != 0 {
		goto bc
	}
	a9 = 0
bd:
	s = a9
	goto aT
bc:
	a9 = -1
	goto bd
M:
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hQ
	Fn1714(m, b+2336, b+112, b+96)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto n
aU:
	if x&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto m
bb:
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h0
	Fn1714(m, b+4528, b+176, b+160)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = h2
	goto n
a3:
	bb = base.I32_wrap_i64(bV)
	bc = base.I32_wrap_i64(bW)
	if bc&-129 != 67 {
		goto be
	}
	if bb&-129 == 67 {
		h9 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = h9
		ia = *(*int64)(unsafe.Add(a, uint32(b)+2352))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = ia
		ib = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = ib
		ic = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = ic
		ex = Fn2625(m, b+48, b+32)
		a = m.M
		W = ex
		goto O
	}
be:
	if bc != bb {
		*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 2
		*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 0
		goto P
	}
	W = base.B2i32(base.I32_trunc_sat_f64_u(c6) == base.I32_trunc_sat_f64_u(c5))
	goto O
aI:
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ij
	Fn1721(m, b+2448, b+1664)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	goto aJ
I:
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 37
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(be)
	bf = d + be
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[79]))))
	c9 = *(*float64)(unsafe.Add(a, uint32(bf)+uint32(_consts[80])))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = base.I64_extend_i32_u(ao)
	if ao != 72 {
		goto bf
	}
	bg = base.I32_trunc_sat_f64_u(c9)
	ap = d + bg
	eV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if eV == 0 {
		goto bg
	}
	eW = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if eW != 0 {
		goto bh
	}
bg:
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = b1
e:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = b3
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = ip
	if base.I32_wrap_i64(b3) != 0 {
		goto bi
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(bg)
	b4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = b4
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = iq
	Fn1614(m, b+4528, b+1552, 0)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = is
bi:
	it = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = iu
R:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = b9
	Fn2643(m, b+4528, b+1536, 96392, 1186640)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cb
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = iD
	if base.I32_wrap_i64(cb) != 7 {
		goto i
	}
	mL = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	if base.I32_trunc_sat_f64_u(mL) != 0 {
		goto i
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(g)))
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = iF
	Fn775(m, b+4528, e2, b+272)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = iH
	Fn2643(m, b+4528, b+256, 96392, 1188152)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cc
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = iI
	if base.I32_wrap_i64(cc) == 7 {
		goto bj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 0
	goto d
aK:
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = io
	eT = Fn2637(m, b+1648, b+1632)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	if eT != -1 {
		goto i
	}
	goto I
bf:
	if ao&127 != 67 {
		goto bk
	}
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = b5
	b6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = b6
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = iw
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = b6
	Fn1117(m, b+4528, b+1584, b+1568)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = iy
	goto R
bh:
	eX = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	y = *(*int64)(unsafe.Add(a, uint32(d+eX)))
	if y == 0 {
		b2 = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = b2
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = b2
		goto e
	}
	if !(18444492273895866367 < uint64(y)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = y
		goto e
	}
	if y&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto e
bk:
	b7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = b7
	b8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = b8
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = iA
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = b8
	Fn1714(m, b+4528, b+1616, b+1600)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	iB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = iC
	goto R
bj:
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 2
	mM = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	bh = base.I32_trunc_sat_f64_u(mM)
	if bh != 0 {
		goto bl
	}
	da = float64(1)
bm:
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = da
	if bh != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(bi)
	bj = d + bi
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[79]))))
	mN = *(*float64)(unsafe.Add(a, uint32(bj)+uint32(_consts[80])))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = mN
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cd
	if cd != 72 {
		goto bn
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = iK
	Fn1262(m, b+4528, b+192)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = iM
bo:
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = iW
	goto d
bl:
	da = float64(0)
	goto bm
bn:
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = iO
	Fn2643(m, b+2224, b+240, 112184, 1471184)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = iS
	Fn1724(m, b+4528, b+224, b+208)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	iT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = iU
	goto bo
j:
	i1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = i2
	goto J
aL:
	if aF == 0 {
		goto j
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = i0
	e9 = Fn2518(m, b+1504)
	a = m.M
	if e9 != 0 {
		goto J
	}
	goto j
bp:
	Fn2532(m, 42, 67560)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = i6
	Fn1721(m, b+2464, b+1472)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	goto aP
K:
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = i
	if F != 72 {
		goto bq
	}
	if base.F64_gt(i, float64(-1)) == 0 {
		goto S
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto S
	}
	t = base.I32_trunc_sat_f64_u(i)
br:
	if 2147483646 < uint32(t) {
		goto T
	}
	if base.F64_ne(i, base.F64_convert_i32_u(t)) != 0 {
		goto T
	}
	mS = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	bl = base.I32_trunc_sat_f64_u(mS)
	aq = d + bl
	fg = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(fg) <= uint32(t) {
		goto o
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if uint32(fh) <= uint32(t) {
		goto o
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	z = *(*int64)(unsafe.Add(a, uint32(d+fi+t<<3)))
	if z == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(z) {
		goto bs
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = z
p:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ci
	ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ju
	if base.I32_wrap_i64(ci) != 0 {
		goto bt
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(bl)
	cj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cj
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = jv
	Fn1614(m, b+2384, b+1328, t)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
bt:
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = jx
q:
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = jz
	ck = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ck
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = i
	I = base.F64_add(i, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = I
	if F != 72 {
		goto bu
	}
	if base.F64_gt(I, float64(-1)) == 0 {
		goto U
	}
	if base.F64_lt(I, float64(4.294967296e+09)) == 0 {
		goto U
	}
	u = base.I32_trunc_sat_f64_u(I)
bv:
	if 2147483646 < uint32(u) {
		goto V
	}
	if base.F64_ne(I, base.F64_convert_i32_u(u)) != 0 {
		goto V
	}
	mT = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	bn = base.I32_trunc_sat_f64_u(mT)
	ar = d + bn
	fn = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(fn) <= uint32(u) {
		goto r
	}
	fo = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if uint32(fo) <= uint32(u) {
		goto r
	}
	fp = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	A = *(*int64)(unsafe.Add(a, uint32(d+fp+u<<3)))
	if A == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(A) {
		goto bw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = A
s:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = cm
	jS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = jS
	if base.I32_wrap_i64(cm) != 0 {
		goto bx
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(bn)
	cn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cn
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = jT
	Fn1614(m, b+4528, b+1216, u)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	jU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = jV
bx:
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = jX
t:
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 37
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_convert_i32_u(bo)
	jY = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = jZ
	bp = d + bo
	as = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+704)))
	J = *(*float64)(unsafe.Add(a, uint32(bp)+696))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = base.I64_extend_i32_u(as) & 255
	bq = *(*int32)(unsafe.Add(a, uint32(b)+2296))
	if bq != 72 {
		goto by
	}
	if as&255 != 1 {
		goto u
	}
	if base.F64_gt(J, float64(-1)) == 0 {
		goto W
	}
	if base.F64_lt(J, float64(4.294967296e+09)) == 0 {
		goto W
	}
	v = base.I32_trunc_sat_f64_u(J)
bz:
	if 2147483646 < uint32(v) {
		goto X
	}
	if base.F64_ne(J, base.F64_convert_i32_u(v)) != 0 {
		goto X
	}
	mU = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	bs = base.I32_trunc_sat_f64_u(mU)
	at = d + bs
	fu = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(fu) <= uint32(v) {
		goto v
	}
	fv = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if uint32(fv) <= uint32(v) {
		goto v
	}
	fw = *(*int32)(unsafe.Add(a, uint32(at)+4))
	B = *(*int64)(unsafe.Add(a, uint32(d+fw+v<<3)))
	if B == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(B) {
		goto bA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = B
w:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = cp
	ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ki
	if base.I32_wrap_i64(cp) != 0 {
		goto bB
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(bs)
	cq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cq
	kj = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = kj
	Fn1614(m, b+4528, b+1104, v)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = kl
bB:
	km = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = kn
x:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aG
	ko = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ko
	if 1 < uint64(aG+-1) {
		goto bC
	}
	dd = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	de = float64(0)
	if base.F64_gt(dd, de)|base.F64_lt(dd, de) != 1 {
		goto y
	}
Y:
	kr = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = ks
	Y = *(*int32)(unsafe.Add(a, uint32(b)+2280))
	if Y != 33 {
		goto bD
	}
	kt = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ku
	G = b + 2048
	fC = 0
	fD = m.G0
	e = fD - 48
	m.G0 = e
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	mV = *(*float64)(unsafe.Add(a, uint32(b+1072)))
	au = bt + base.I32_trunc_sat_f64_u(mV)
	fE = *(*int32)(unsafe.Add(a, uint32(au)))
	if fE == fC {
		goto bE
	}
	fF = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if fF != 0 {
		goto bF
	}
bE:
	cr = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = cr
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = cr
f:
	ct = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ct
	kv = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = kv
	bu = base.I32_wrap_i64(ct)
	if bu == 33 {
		goto bG
	}
	if bu != 6 {
		goto bH
	}
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(G))) = 4665034322607079424
Z:
	m.G0 = e + 48
	ky = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = kz
	fH = Fn2624(m, b+1056, 7560, 8)
	a = m.M
	aO = base.F64_convert_i32_s(fH)
bI:
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = aO
	if base.F64_eq(aO, float64(0)) != 0 {
		goto bJ
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aH
	kA = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = kA
	if 1 < uint64(aH+-1) {
		goto bK
	}
	dg = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	dh = float64(0)
	if base.F64_gt(dg, dh)|base.F64_lt(dg, dh) != 1 {
		goto z
	}
b:
	m3 = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	dv = base.F64_add(m3, float64(3))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = dv
	mB = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	cf = mB
	i = dv
	goto aN
aQ:
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = jb
	fe = Fn2637(m, b+1456, b+1440)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	if fe != -1 {
		goto k
	}
	goto K
o:
	ch = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = ch
	goto p
bq:
	if F&-129 != 67 {
		goto bL
	}
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = jl
	Fn1117(m, b+4528, b+1392, b+1376)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = jn
	goto q
S:
	if base.F64_gt(i, float64(0)) != 0 {
		goto bM
	}
	bk = 0
bN:
	t = bk
	goto br
bM:
	bk = -1
	goto bN
T:
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = jf
	Fn1714(m, b+4528, b+1360, b+1344)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = jh
	goto q
bs:
	if z&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto p
bL:
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = jr
	Fn1714(m, b+4528, b+1424, b+1408)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	js = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = jt
	goto q
r:
	cl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = cl
	goto s
bu:
	if F&-129 != 67 {
		goto bO
	}
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = jJ
	Fn1117(m, b+4528, b+1280, b+1264)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	jK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = jL
	goto t
U:
	if base.F64_gt(I, float64(0)) != 0 {
		goto bP
	}
	bm = 0
bQ:
	u = bm
	goto bv
bP:
	bm = -1
	goto bQ
V:
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = jD
	Fn1714(m, b+4528, b+1248, b+1232)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	jE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = jF
	goto t
bw:
	if A&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto s
bO:
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = jP
	Fn1714(m, b+4528, b+1312, b+1296)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = jR
	goto t
v:
	co = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = co
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = co
	goto w
u:
	kc = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = kf
	Fn1714(m, b+4528, b+1168, b+1152)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = kh
	goto x
by:
	if bq&-129 != 67 {
		goto u
	}
	if as&255 != 1 {
		goto u
	}
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = j9
	Fn1117(m, b+4528, b+1200, b+1184)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = kb
	goto x
W:
	if base.F64_gt(J, float64(0)) != 0 {
		goto bR
	}
	br = 0
bS:
	v = br
	goto bz
bR:
	br = -1
	goto bS
X:
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = j3
	Fn1714(m, b+4528, b+1136, b+1120)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = j5
	goto x
bA:
	if B&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto w
y:
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = 0
	goto Y
bC:
	if aG == 0 {
		goto y
	}
	kp = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = kq
	fB = Fn2518(m, b+1088)
	a = m.M
	if fB != 0 {
		goto Y
	}
	goto y
bD:
	if Y == 6 {
		goto bT
	}
	df = float64(0)
bU:
	aO = df
	goto bI
bF:
	fG = *(*int32)(unsafe.Add(a, uint32(au)+4))
	C = *(*int64)(unsafe.Add(a, uint32(bt+fG)))
	if C == 0 {
		cs = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = cs
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = cs
		goto f
	}
	if !(18444492273895866367 < uint64(C)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = C
		goto f
	}
	if C&4398046511104 != 0 {
		Fn2513(m, e+32, C)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto f
bH:
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(G))) = 4665051914793123840
	goto Z
bG:
	kw = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = kx
	Fn1314(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 195
	mW = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(mW))
	goto Z
bT:
	df = float64(1)
	goto bU
bJ:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if 1 < uint64(cu+-1) {
		goto bV
	}
	di = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	dj = float64(0)
	if base.F64_gt(di, dj)|base.F64_lt(di, dj) == 1 {
		goto aa
	}
	goto b
z:
	fJ = *(*int32)(unsafe.Add(a, uint32(g)))
	kD = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = kE
	Fn643(m, b+4528, fJ, b+288)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	goto b
bK:
	if aH == 0 {
		goto z
	}
	kB = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kC
	fI = Fn2518(m, b+304)
	a = m.M
	if fI != 0 {
		goto b
	}
	goto z
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 0
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if 1 < uint64(cv+-1) {
		goto bW
	}
	dk = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	dl = float64(0)
	if base.F64_gt(dk, dl)|base.F64_lt(dk, dl) == 1 {
		goto ab
	}
c:
	lp = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = lq
	Fn2643(m, b+4528, b+752, 73920, 1188728)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = ls
	ax = b + 2432
bX:
	lt = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = lu
bY:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+2248))
	if bz != 33 {
		goto bZ
	}
	lv = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = lw
	H = b + 1968
	f4 = 0
	f5 = m.G0
	f = f5 - 48
	m.G0 = f
	bA = *(*int32)(unsafe.Add(a, _consts[1]))
	mZ = *(*float64)(unsafe.Add(a, uint32(b+736)))
	ay = bA + base.I32_trunc_sat_f64_u(mZ)
	f6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if f6 == f4 {
		goto b0
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if f7 != 0 {
		goto b1
	}
b0:
	cE = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = cE
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cE
g:
	cG = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cG
	lx = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = lx
	bB = base.I32_wrap_i64(cG)
	if bB == 33 {
		goto b2
	}
	if bB != 6 {
		goto b3
	}
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(H))) = 4665034322607079424
ac:
	m.G0 = f + 48
	lA = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = lB
	f9 = Fn2624(m, b+720, 7560, 8)
	a = m.M
	aP = base.F64_convert_i32_s(f9)
b4:
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = aP
	if base.F64_eq(aP, float64(0)) != 0 {
		goto b5
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if ae&-129 != 67 {
		goto b6
	}
	n = base.I32_trunc_sat_f64_u(aj)
	ga = *(*int32)(unsafe.Add(a, _consts[44]))
	if ga != n {
		goto b7
	}
	gb = 0
	*(*int32)(unsafe.Add(a, _consts[45])) = gb
b7:
	gc = *(*int32)(unsafe.Add(a, _consts[46]))
	if gc != n {
		goto b8
	}
	gd = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = gd
b8:
	ge = *(*int32)(unsafe.Add(a, _consts[48]))
	if ge != n {
		goto b9
	}
	gf = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = gf
b9:
	gg = *(*int32)(unsafe.Add(a, _consts[50]))
	if gg != n {
		goto ca
	}
	gh = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = gh
ca:
	gi = *(*int32)(unsafe.Add(a, _consts[52]))
	if gi != n {
		goto cb
	}
	gj = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = gj
cb:
	gk = *(*int32)(unsafe.Add(a, _consts[54]))
	if gk != n {
		goto cc
	}
	gl = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = gl
cc:
	gm = *(*int32)(unsafe.Add(a, _consts[56]))
	if gm != n {
		goto cd
	}
	gn = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = gn
cd:
	gp = *(*int32)(unsafe.Add(a, _consts[58]))
	if gp != n {
		goto ce
	}
	gq = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = gq
ce:
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = aj
cf:
	cT = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cT
	cU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = lW
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cU
	Fn1532(m, b+4528, b+512, b+496)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cV
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = lX
	if base.I32_wrap_i64(cV) == 1 {
		goto ad
	}
	hd = *(*int32)(unsafe.Add(a, uint32(b)+2408))
	if hd == 0 {
		goto bp
	}
	lY = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = lZ
	l3 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = l3
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = l4
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = l6
	Fn1157(m, b+4528, b+480, b+464, b+448)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = l8
	ad = b + 2224
ae:
	mv = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = mw
	aD = b + 2320
cg:
	mx = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = my
	hi = *(*int32)(unsafe.Add(a, uint32(g)))
	mz = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = mA
	Fn643(m, b+4528, hi, b+320)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	goto b
bV:
	if cu == 0 {
		goto b
	}
	kF = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = kG
	fL = Fn2518(m, b+1040)
	a = m.M
	if fL == 0 {
		goto b
	}
	goto aa
ab:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cw
	Fn2643(m, b+4528, b+1008, 97112, 1188584)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = aJ
	cy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cy
	cz = 4681110831872606208
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = kK
	Fn1713(m, b+2032, b+992, b+976, b+960)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	if 1 < uint64(cA+-1) {
		goto ch
	}
	dm = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	dn = float64(0)
	if base.F64_gt(dm, dn)|base.F64_lt(dm, dn) != 1 {
		goto c
	}
ci:
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 37
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(bv)
	kN = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = kO
	bw = d + bv
	av = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+704)))
	K = *(*float64)(unsafe.Add(a, uint32(bw)+696))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = base.I64_extend_i32_u(av) & 255
	if Y != 72 {
		goto cj
	}
	if av&255 != 1 {
		goto A
	}
	if base.F64_gt(K, float64(-1)) == 0 {
		goto af
	}
	if base.F64_lt(K, float64(4.294967296e+09)) == 0 {
		goto af
	}
	w = base.I32_trunc_sat_f64_u(K)
ck:
	if 2147483646 < uint32(w) {
		goto ag
	}
	if base.F64_ne(K, base.F64_convert_i32_u(w)) != 0 {
		goto ag
	}
	mX = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	by = base.I32_trunc_sat_f64_u(mX)
	aw = d + by
	fQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if uint32(fQ) <= uint32(w) {
		goto B
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if uint32(fR) <= uint32(w) {
		goto B
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	D = *(*int64)(unsafe.Add(a, uint32(d+fS+w<<3)))
	if D == 0 {
		goto B
	}
	if 18444492273895866367 < uint64(D) {
		goto cl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = D
C:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cC
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = k7
	if base.I32_wrap_i64(cC) != 0 {
		goto cm
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(by)
	cD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cD
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = k8
	Fn1614(m, b+4528, b+832, w)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = la
cm:
	lb = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = lc
D:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aK
	ld = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = ld
	if 1 < uint64(aK+-1) {
		goto cn
	}
	do = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	dp = float64(0)
	if base.F64_gt(do, dp)|base.F64_lt(do, dp) != 1 {
		goto E
	}
ah:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aL
	lg = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = lg
	if 1 < uint64(aL+-1) {
		goto co
	}
	dq = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	dr = float64(0)
	if base.F64_gt(dq, dr)|base.F64_lt(dq, dr) == 1 {
		goto ai
	}
aj:
	f0 = *(*int32)(unsafe.Add(a, uint32(g)))
	ln = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = lo
	Fn774(m, b+1984, f0, b+768)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+1992))
	if f2 != 7 {
		goto b
	}
	mY = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	if base.I32_trunc_sat_f64_u(mY) == 0 {
		goto bY
	}
	goto b
bW:
	if cv == 0 {
		goto c
	}
	kH = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = kI
	fM = Fn2518(m, b+1024)
	a = m.M
	if fM == 0 {
		goto c
	}
	goto ab
ch:
	if cA == 0 {
		goto c
	}
	kL = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = kM
	fP = Fn2518(m, b+944)
	a = m.M
	if fP == 0 {
		goto c
	}
	goto ci
B:
	cB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = cB
	goto C
A:
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = k4
	Fn1714(m, b+4528, b+896, b+880)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = k6
	goto D
cj:
	if Y&-129 != 67 {
		goto A
	}
	if av&255 != 1 {
		goto A
	}
	kV = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = kY
	Fn1117(m, b+4528, b+928, b+912)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = k0
	goto D
af:
	if base.F64_gt(K, float64(0)) != 0 {
		goto cp
	}
	bx = 0
cq:
	w = bx
	goto ck
cp:
	bx = -1
	goto cq
ag:
	kP = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = kS
	Fn1714(m, b+4528, b+864, b+848)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	kT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = kU
	goto D
cl:
	if D&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto C
E:
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 0
	goto ah
cn:
	if aK == 0 {
		goto E
	}
	le = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = lf
	fX = Fn2518(m, b+816)
	a = m.M
	if fX != 0 {
		goto ah
	}
	goto E
ai:
	lj = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = lk
	Fn2643(m, b+4528, b+784, 92760, 1188656)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = lm
	ax = b + 2320
	goto bX
co:
	if aL == 0 {
		goto aj
	}
	lh = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = li
	fY = Fn2518(m, b+800)
	a = m.M
	if fY == 0 {
		goto aj
	}
	goto ai
bZ:
	if bz == 6 {
		goto cr
	}
	ds = float64(0)
cs:
	aP = ds
	goto b4
b1:
	f8 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	E = *(*int64)(unsafe.Add(a, uint32(bA+f8)))
	if E == 0 {
		cF = 0
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = cF
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = cF
		goto g
	}
	if !(18444492273895866367 < uint64(E)) {
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = E
		goto g
	}
	if E&4398046511104 != 0 {
		Fn2513(m, f+32, E)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto g
b3:
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(H))) = 4665051914793123840
	goto ac
b2:
	ly = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = lz
	Fn1314(m, f+32, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 195
	m0 = *(*float64)(unsafe.Add(a, uint32(f)+32))
	*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(m0))
	goto ac
cr:
	ds = float64(1)
	goto cs
ad:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+2408))
	if bL == 72 {
		goto ct
	}
	if bL != 0 {
		goto cu
	}
	Fn2532(m, 42, 67560)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	gr = *(*int32)(unsafe.Add(a, uint32(b)+2408))
	if gr != 72 {
		goto cv
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if aM&-129 != 67 {
		goto ak
	}
	o = base.I32_trunc_sat_f64_u(aQ)
	gs = *(*int32)(unsafe.Add(a, _consts[44]))
	if gs != o {
		goto cw
	}
	gt = 0
	*(*int32)(unsafe.Add(a, _consts[45])) = gt
cw:
	gu = *(*int32)(unsafe.Add(a, _consts[46]))
	if gu != o {
		goto cx
	}
	gv = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = gv
cx:
	gw = *(*int32)(unsafe.Add(a, _consts[48]))
	if gw != o {
		goto cy
	}
	gx = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = gx
cy:
	gy = *(*int32)(unsafe.Add(a, _consts[50]))
	if gy != o {
		goto cz
	}
	gz = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = gz
cz:
	gA = *(*int32)(unsafe.Add(a, _consts[52]))
	if gA != o {
		goto cA
	}
	gB = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = gB
cA:
	gC = *(*int32)(unsafe.Add(a, _consts[54]))
	if gC != o {
		goto cB
	}
	gD = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = gD
cB:
	gE = *(*int32)(unsafe.Add(a, _consts[56]))
	if gE != o {
		goto cC
	}
	gF = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = gF
cC:
	gG = *(*int32)(unsafe.Add(a, _consts[58]))
	if gG != o {
		goto ak
	}
	gH = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = gH
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aM
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = aQ
	bC = 72
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[20]))))
	az = X * 12
	Z = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[21])))
	gI = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[22])))
	if uint32(gI) <= uint32(Z) {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[21]))) = Z + bD
	gJ = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*uint8)(unsafe.Add(a, uint32(gJ+int32(uint32(Z)>>4)))) = uint8(bC)
	aa = Z
cE:
	aA = d + aa
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = aa + 16
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	bE = 72
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[20]))))
	aB = X * 12
	ab = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[21])))
	gL = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[22])))
	if uint32(gL) <= uint32(ab) {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[21]))) = ab + bF
	gM = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*uint8)(unsafe.Add(a, uint32(gM+int32(uint32(ab)>>4)))) = uint8(bE)
	N = ab
cG:
	O = d + N
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = N + 16
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	lC = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = lD
	bG = b + 624
	j = *(*float64)(unsafe.Add(a, uint32(bG)))
	cH = *(*int64)(unsafe.Add(a, uint32(bG)+8))
	cI = cH + -1
	if 3 < uint64(cI) {
		goto F
	}
	switch base.I32_wrap_i64(cI) {
	default:
	case 1, 2:
		goto F
	case 3:
		goto cH
	}
	cJ = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(cJ) {
		goto cI
	}
	cK = cJ
cJ:
	af = cK
al:
	gQ = 0
	gR = *(*int32)(unsafe.Add(a, _consts[1]))
	bK = gR + N
	*(*int32)(unsafe.Add(a, uint32(bK))) = 1
	if af == 0 {
		goto cK
	}
	cM = af
cL:
	*(*int64)(unsafe.Add(a, uint32(bK+gQ)+16)) = cM
	*(*int32)(unsafe.Add(a, uint32(O))) = 2
	aN = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = aN
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(aa)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ag
	cN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(N)
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ag
	lE = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = lH
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aN
	lI = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = lI
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ag
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = lJ
	Fn1265(m, b+4528, b+608, b+592, b+576, b+560, b+544)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	lK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = lL
	cS = aM
	dt = aQ
cM:
	if cS == 1 {
		du = dt
		goto cN
	}
	lT = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = lU
	Fn1032(m, b+4528, b+528)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	m1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	du = m1
cN:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_add(du, float64(-3))
	aD = b + 2368
	goto cg
b6:
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ae
	if ae != 1 {
		goto cf
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_add(aj, float64(1))
	goto ad
cv:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cO
	Fn2643(m, b+2208, b+704, 112200, 1471328)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if ah&-129 != 67 {
		goto am
	}
	p = base.I32_trunc_sat_f64_u(aR)
	gU = *(*int32)(unsafe.Add(a, _consts[44]))
	if gU != p {
		goto cO
	}
	gV = 0
	*(*int32)(unsafe.Add(a, _consts[45])) = gV
cO:
	gW = *(*int32)(unsafe.Add(a, _consts[46]))
	if gW != p {
		goto cP
	}
	gX = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = gX
cP:
	gY = *(*int32)(unsafe.Add(a, _consts[48]))
	if gY != p {
		goto cQ
	}
	gZ = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = gZ
cQ:
	g0 = *(*int32)(unsafe.Add(a, _consts[50]))
	if g0 != p {
		goto cR
	}
	g1 = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = g1
cR:
	g2 = *(*int32)(unsafe.Add(a, _consts[52]))
	if g2 != p {
		goto cS
	}
	g3 = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = g3
cS:
	g4 = *(*int32)(unsafe.Add(a, _consts[54]))
	if g4 != p {
		goto cT
	}
	g5 = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = g5
cT:
	g6 = *(*int32)(unsafe.Add(a, _consts[56]))
	if g6 != p {
		goto cU
	}
	g7 = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = g7
cU:
	g8 = *(*int32)(unsafe.Add(a, _consts[58]))
	if g8 != p {
		goto am
	}
	g9 = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = g9
am:
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ah
	cQ = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cQ
	cR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cR
	lM = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = lP
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cR
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = lQ
	Fn1720(m, b+4528, b+688, b+672, b+656, b+640)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	lR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = lS
	cS = ah
	dt = aR
	goto cM
cD:
	gK = Fn2534(m, bD, bC)
	a = m.M
	aa = gK
	goto cE
cF:
	gN = Fn2534(m, bF, bE)
	a = m.M
	N = gN
	goto cG
F:
	af = cH<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto al
cH:
	if base.F64_ge(j, float64(0)) == 0 {
		goto cV
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto F
	}
cV:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto an
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto an
	}
	bJ = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
cW:
	af = base.I64_extend_i32_u(bJ) | -2212217395085312
	goto al
cI:
	cK = 9221120237041090560
	goto cJ
an:
	gO = 0
	bH = Fn2512(m, gO, 4)
	a = m.M
	gP = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = bH + gP
	cL = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = cL
	*(*int32)(unsafe.Add(a, uint32(aC))) = base.F64_lt(j, float64(0))
	if uint64(cL) < 4294967296 {
		goto cX
	}
	bI = 2
cY:
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = bI
	bJ = bH
	goto cW
cX:
	bI = 1
	goto cY
cK:
	cM = -2243003720663040
	goto cL
cu:
	mn = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ms
	Fn1157(m, b+4528, b+368, b+352, b+336)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = mu
	ad = b + 2304
	goto ae
ct:
	m2 = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	Q = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	if base.F64_gt(Q, float64(-1)) == 0 {
		goto ao
	}
	if base.F64_lt(Q, float64(4.294967296e+09)) == 0 {
		goto ao
	}
	ac = base.I32_trunc_sat_f64_u(Q)
cZ:
	if 2147483646 < uint32(ac) {
		goto ap
	}
	if base.F64_ne(Q, base.F64_convert_i32_u(ac)) != 0 {
		goto ap
	}
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ma
	Fn2609(m, base.I32_trunc_sat_f64_u(m2), ac, b+384)
	a = m.M
	mb = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = mc
c0:
	ml = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = mm
	ad = b + 2304
	goto ae
ao:
	if base.F64_gt(Q, float64(0)) != 0 {
		goto c1
	}
	bM = 0
c2:
	ac = bM
	goto cZ
c1:
	bM = -1
	goto c2
ap:
	md = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = mi
	Fn1157(m, b+4528, b+432, b+416, b+400)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = mk
	goto c0
}
func Fn912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var gy, ax, gz, cb, cc, gA, ef, cd, eg, eh, ei, ej, gB, ek, el, em int32
	var en, eo, ep, eq, gC, gD, er, ce, gE, b, k, c, e, L, n, cf int32
	var p, d, i, g, H, I, J, ay, aj, ak, h, a1, gF, cg, es, gG int32
	var gH, gI, gJ, ch, et, oI, gK, ci, gL, gM, gN, gO, oJ, cj, a2, oK int32
	var a3, oL, gP, gQ, oM, gR, oN, gS, gT, oO, gU, oP, gV, gW, oQ, gX int32
	var oR, eu, ev, ck, cl, gY, oS, oT, gZ, g0, g1, g2, g3, g4, ew, g5 int32
	var oU, g6, g7, oV, g8, g9, ha, cm, oW, cn, a4, oX, a5, oY, hb, hc int32
	var oZ, hd, o0, he, hf, o1, hg, o2, hh, hi, o3, hj, o4, ex, hk, co int32
	var hl, hm, o5, hn, o6, ho, cp, hp, hq, hr, hs, cq, ey, o7, ht, cr int32
	var hu, hv, hw, hx, o8, cs, a6, o9, a7, pa, hy, hz, pb, hA, pc, hB int32
	var hC, pd, hD, pe, hE, hF, pf, hG, pg, ez, eA, ct, cu, hH, ph, pi int32
	var hI, hJ, hK, hL, pj, cv, a8, hM, eB, eC, al, hN, hO, eD, cw, hP int32
	var hQ, hR, hS, cx, a9, pk, ba, pl, hT, hU, pm, hV, pn, hW, hX, po int32
	var hY, pp, hZ, h0, pq, h1, pr, eE, h2, cy, h3, h4, ps, h5, pt, h6 int32
	var am, eF, cz, cA, h7, az, V, W, eG, aA, h8, h9, cB, bb, pu, bc int32
	var pv, ia, ib, pw, ic, px, id, ie, py, ig, pz, ih, ii, pA, ij, pB int32
	var eH, eI, cC, cD, ik, pC, pD, eJ, il, X, im, in, pE, pF, io, cE int32
	var bd, pG, be, pH, ip, iq, pI, ir, pJ, is, it, pK, iu, pL, iv, iw int32
	var pM, ix, pN, eK, iy, eL, cF, cG, iz, pO, pP, iA, iB, pQ, eM, cH int32
	var bf, pR, bg, pS, iC, iD, pT, iE, pU, iF, iG, pV, iH, pW, iI, iJ int32
	var pX, iK, pY, eN, eO, cI, cJ, iL, pZ, p0, iM, iN, p1, iO, an, Y int32
	var Z, eP, aB, p2, eQ, cK, bh, p3, bi, p4, iP, iQ, p5, iR, p6, iS int32
	var iT, p7, iU, p8, iV, iW, p9, iX, qa, eR, eS, cL, cM, iY, qb, qc int32
	var iZ, i0, aa, i1, i2, qd, qe, i3, cN, bj, qf, bk, qg, i4, i5, qh int32
	var i6, qi, i7, i8, qj, i9, qk, ja, jb, ql, jc, qm, eT, jd, eU, cO int32
	var cP, je, qn, qo, jf, jg, qp, eV, cQ, bl, qq, bm, qr, jh, ji, qs int32
	var jj, qt, jk, jl, qu, jm, qv, jn, jo, qw, jp, qx, eW, eX, cR, cS int32
	var jq, qy, qz, jr, js, qA, jt, ao, cT, ab, eY, aC, qB, eZ, cU, bn int32
	var qC, bo, qD, ju, jv, qE, jw, qF, jx, jy, qG, jz, qH, jA, jB, qI int32
	var jC, qJ, e0, e1, cV, cW, jD, qK, qL, jE, jF, ac, jG, jH, qM, qN int32
	var jI, jJ, jK, cX, bp, qO, bq, qP, jL, jM, qQ, jN, qR, jO, jP, qS int32
	var jQ, qT, jR, jS, qU, jT, qV, e2, e3, cY, cZ, jU, qW, qX, jV, jW int32
	var qY, e4, c0, br, qZ, bs, q0, jX, jY, q1, jZ, q2, j0, j1, q3, j2 int32
	var q4, j3, j4, q5, j5, q6, e5, j6, q7, j7, e6, c1, c2, j8, q8, q9 int32
	var j9, ka, ad, K, N, ae, aD, ra, e7, c3, bt, rb, bu, rc, kb, kc int32
	var rd, kd, re, ke, kf, rf, kg, rg, kh, ki, rh, kj, ri, e8, e9, c4 int32
	var c5, kk, rj, rk, kl, km, af, kn, ko, rl, rm, kp, c6, bv, rn, bw int32
	var ro, kq, kr, rp, ks, rq, kt, ku, rr, kv, rs, kw, kx, rt, ky, ru int32
	var fa, kz, fb, c7, c8, kA, rv, rw, kB, kC, rx, fc, c9, bx, ry, by int32
	var rz, kD, kE, rA, kF, rB, kG, kH, rC, kI, rD, kJ, kK, rE, kL, rF int32
	var fd, fe, da, db, kM, rG, rH, kN, kO, rI, kP, aE, ff, kQ, kR, dc int32
	var dd, de, bz, rJ, bA, rK, kS, kT, rL, kU, rM, kV, kW, rN, kX, rO int32
	var kY, kZ, rP, k0, rQ, fg, k1, df, k2, k3, rR, k4, rS, k5, k6, k7 int32
	var fh, rT, dg, fi, k8, rU, k9, bB, la, dh, di, fj, dj, dk, rV, lb int32
	var fk, rW, lc, rX, dl, bC, rY, bD, rZ, ld, le, r0, lf, r1, lg, lh int32
	var r2, li, r3, lj, lk, r4, ll, r5, fl, fm, dm, dn, lm, r6, r7, ln int32
	var lo, ap, fn, bE, lp, lq, fo, bF, fp, fq, lr, r8, ls, bG, do, r9 int32
	var lt, dp, bH, sa, bI, sb, lu, lv, sc, lw, sd, lx, ly, se, lz, sf int32
	var lA, lB, sg, lC, sh, fr, fs, dq, dr, lD, si, sj, lE, lF, ft, bJ int32
	var u, ds, bK, sk, bL, sl, lG, lH, sm, lI, sn, lJ, lK, so, lL, sp int32
	var lM, lN, sq, lO, sr, fu, fv, dt, du, lP, ss, st, lQ, lR, bM, lS int32
	var lT, fw, fx, dv, dw, lU, su, fy, fz, fA, sv, fB, aF, bN, lV, lW int32
	var dx, bO, sw, bP, sx, lX, lY, sy, lZ, sz, l4, l5, sA, l6, sB, l7 int32
	var l8, sC, l9, sD, fC, fD, dy, dz, ma, sE, sF, fE, mb, mc, dA, bQ int32
	var sG, bR, sH, md, me, sI, mf, sJ, mg, mh, sK, mi, sL, mj, mk, sM int32
	var ml, sN, fF, fG, dB, dC, mm, sO, sP, mn, mo, dD, dE, dF, ag, fH int32
	var aq, fI, ar, fJ, fK, dG, mp, mq, mr, fL, dH, ms, aG, mt, mu, mv int32
	var dI, mw, mx, my, dJ, dK, fM, mz, sQ, mA, mB, mC, sR, sS, fN, fO int32
	var fP, fQ, sT, dL, aH, O, fR, dM, dN, fS, mD, sU, mE, mF, sV, sW int32
	var fT, fU, fV, fW, sX, aI, aJ, as, bS, aK, at, dO, sY, mG, sZ, mH int32
	var dP, bT, s0, bU, s1, mI, mJ, s2, mK, s3, mL, mM, s4, mN, s5, mO int32
	var mP, s6, mQ, s7, fX, fY, dQ, dR, mR, s8, s9, mS, mT, mU, mV, bV int32
	var mW, mX, aL, mY, fZ, f0, dS, mZ, m0, f1, ta, m1, dT, bW, tb, bX int32
	var tc, m2, m3, td, m4, te, m5, m6, tf, m7, tg, m8, m9, th, na, ti int32
	var f2, nb, dU, nc, nd, tj, ne, tk, nf, ng, f3, f4, nh, dV, ni, f5 int32
	var f6, tl, nj, dW, bY, tm, bZ, tn, nk, nl, to, nm, tp, nn, no, tq int32
	var np, tr, nq, nr, ts, ns, tt, f7, nt, dX, nu, nv, tu, nw, tv, nx int32
	var dY, ny, dZ, b0, tw, b1, tx, nz, nA, ty, nB, tz, nC, nD, tA, nE int32
	var tB, nF, nG, tC, nH, tD, f8, f9, d0, d1, nI, tE, tF, nJ, nK, b2 int32
	var au, aM, nL, ah, ga, ai, tG, tH, nM, nN, nO, nP, nQ, nR, d2, nS int32
	var nT, nU, gb, nV, tI, nW, nX, tJ, nY, aN, av, aO, aP, aQ, aR, b3 int32
	var aS, aT, aU, aV, aW, aX, aY, b4, b5, aZ, aw, nZ, f, P, j, l int32
	var Q, R, v, q, w, x, S, T, U, n0, o, d3, gc, gd, d4, ge int32
	var d5, d6, n1, gf, tK, d7, b6, tL, b7, tM, n2, n3, tN, n4, tO, n5 int32
	var n6, tP, n7, tQ, n8, n9, tR, oa, tS, gg, ob, d8, oc, od, tT, oe int32
	var tU, of, og, oh, gh, tV, gi, b8, gj, gk, tW, gl, tX, oi, oj, d9 int32
	var ea, gm, gn, gp, gq, gr, gs, gt, tY, gu, eb, ec, ed, b9, tZ, ca int32
	var t0, ok, ol, t1, om, t2, on, oo, t3, op, t4, oq, or, t5, os, t6 int32
	var gv, ot, ee, ou, ov, t7, ow, t8, ox, oy, t9, oz, oA, ua, ub, oB int32
	var oC, uc, ud, ue, uf, oD, y, z, A, r, s, B, C, D, E, F int32
	var G, t, gw, a0, ug, uh, ui, uj, uk, ul int32
	var oE, um, gx, oF, oG, oH int64
	_, _ = oW, rX
	gy = m.G0
	ax = (gy - 704) & -64
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+60)) = l3
	*(*int32)(unsafe.Add(a, uint32(ax)+56)) = 2
	*(*int32)(unsafe.Add(a, uint32(ax)+48)) = l0
	*(*int32)(unsafe.Add(a, uint32(ax)+52)) = l2
	if l1 != 0 {
		goto U
	}
	gz = 0
V:
	cb = 0
	cc = 1
	gA = l2 << (uint(cc) % 32)
	ef = l0
	cd = l1
	eg = l2
	eh = l3
	ei = gy
	ej = ax
	gB = gz
	ek = cb - l2
	el = l2 & 3
	em = l2 & -4
	en = l2 + -1
	eo = gA
	ep = cb - gA
	eq = cb
	gC = cc
	gD = cc
	er = cc
	ce = cb
W:
	gE = cd - ce
	if uint32(gE) < 25 {
		f = ef
		P = cd
		j = eg
		l = eh
		Q = ei
		R = ej
		v = ek
		q = el
		w = em
		x = en
		S = eo
		T = ep
		U = eq
		n0 = er
		o = ce
		goto p
	}
	b = ef
	k = cd
	c = eg
	e = eh
	L = ei
	n = ej
	cf = gB
	p = ek
	d = el
	i = em
	g = en
	H = eo
	I = ep
	J = eq
	ay = gC
	aj = gD
	ak = er
	h = ce
	a1 = gE
X:
	if cf != 0 {
		goto Y
	}
	gF = int32(uint32(a1)>>1) + h
Z:
	cg = gF + -1
	es = cg - h
	if es < 0 {
		goto b
	}
	if c == 0 {
		goto aa
	}
	gG = es
	gH = cg
ab:
	gI = 1
	gJ = gG<<(uint(gI)%32) + h
	ch = gJ + gI
	if uint32(k) <= uint32(ch) {
		goto b
	}
	et = gJ + 2
	if uint32(k) <= uint32(et) {
		ci = ch
		goto ac
	}
	oI = m.T0[e].(func(*base.Module, int32, int32) int32)(m, b+ch*c, b+et*c)
	a = m.M
	if oI < 0 {
		goto ad
	}
	gK = ch
ae:
	ci = gK
ac:
	gL = ci * c
	gM = b + gL
	gN = gH * c
	gO = b + gN
	oJ = m.T0[e].(func(*base.Module, int32, int32) int32)(m, gM, gO)
	a = m.M
	if oJ < 0 {
		goto b
	}
	if uint32(g) < 3 {
		ev = 0
		goto af
	}
	cj = 0
ag:
	a2 = gM + cj
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	a3 = gO + cj
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(oL)
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(oK)
	gP = 1
	gQ = a2 + gP
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(gQ))))
	gR = a3 + gP
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(gR))))
	*(*uint8)(unsafe.Add(a, uint32(gQ))) = uint8(oN)
	*(*uint8)(unsafe.Add(a, uint32(gR))) = uint8(oM)
	gS = 2
	gT = a2 + gS
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(gT))))
	gU = a3 + gS
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(gU))))
	*(*uint8)(unsafe.Add(a, uint32(gT))) = uint8(oP)
	*(*uint8)(unsafe.Add(a, uint32(gU))) = uint8(oO)
	gV = 3
	gW = a2 + gV
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(gW))))
	gX = a3 + gV
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(gX))))
	*(*uint8)(unsafe.Add(a, uint32(gW))) = uint8(oR)
	*(*uint8)(unsafe.Add(a, uint32(gX))) = uint8(oQ)
	eu = cj + 4
	if i != eu {
		cj = eu
		goto ag
	}
	if d == 0 {
		goto ah
	}
	ev = eu
af:
	ck = b + (ev + gL)
	cl = b + (ev + gN)
	gY = d
ai:
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(oT)
	*(*uint8)(unsafe.Add(a, uint32(cl))) = uint8(oS)
	gZ = 1
	g0 = gY + -1
	if g0 != 0 {
		ck = ck + gZ
		cl = cl + gZ
		gY = g0
		goto ai
	}
ah:
	g1 = ci - h
	if -1 < g1 {
		gG = g1
		gH = ci
		goto ab
	}
b:
	if uint32(h) < uint32(cg) {
		gF = cg
		goto Z
	}
	if c == 0 {
		goto aj
	}
	g9 = b + h*c
	ha = k
	cm = b + c*(k+-1)
ak:
	oW = base.B2i32(uint32(g) < 3)
	if uint32(g) < 3 {
		hk = 0
		goto al
	}
	cn = 0
am:
	a4 = g9 + cn
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	a5 = cm + cn
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(oY)
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(oX)
	hb = 1
	hc = a4 + hb
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(hc))))
	hd = a5 + hb
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(hd))))
	*(*uint8)(unsafe.Add(a, uint32(hc))) = uint8(o0)
	*(*uint8)(unsafe.Add(a, uint32(hd))) = uint8(oZ)
	he = 2
	hf = a4 + he
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(hf))))
	hg = a5 + he
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(hg))))
	*(*uint8)(unsafe.Add(a, uint32(hf))) = uint8(o2)
	*(*uint8)(unsafe.Add(a, uint32(hg))) = uint8(o1)
	hh = 3
	hi = a4 + hh
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(hi))))
	hj = a5 + hh
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(hj))))
	*(*uint8)(unsafe.Add(a, uint32(hi))) = uint8(o4)
	*(*uint8)(unsafe.Add(a, uint32(hj))) = uint8(o3)
	ex = cn + 4
	if i != ex {
		cn = ex
		goto am
	}
	if d == 0 {
		goto an
	}
	hk = ex
al:
	co = hk
	hl = d
ao:
	hm = g9 + co
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(hm))))
	hn = cm + co
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(hn))))
	*(*uint8)(unsafe.Add(a, uint32(hm))) = uint8(o6)
	*(*uint8)(unsafe.Add(a, uint32(hn))) = uint8(o5)
	ho = hl + -1
	if ho != 0 {
		co = co + 1
		hl = ho
		goto ao
	}
an:
	cp = ha + -1
	hp = 0
	hq = h
ap:
	hr = 1
	hs = hp<<(uint(hr)%32) + h
	cq = hs + hr
	if uint32(cp) <= uint32(cq) {
		goto q
	}
	ey = hs + 2
	if uint32(cp) <= uint32(ey) {
		cr = cq
		goto aq
	}
	o7 = m.T0[e].(func(*base.Module, int32, int32) int32)(m, b+cq*c, b+ey*c)
	a = m.M
	if o7 < 0 {
		goto ar
	}
	ht = cq
as:
	cr = ht
aq:
	hu = cr * c
	hv = b + hu
	hw = hq * c
	hx = b + hw
	o8 = m.T0[e].(func(*base.Module, int32, int32) int32)(m, hv, hx)
	a = m.M
	if o8 < 0 {
		goto q
	}
	if uint32(g) < 3 {
		eA = 0
		goto at
	}
	cs = 0
au:
	a6 = hv + cs
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	a7 = hx + cs
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(pa)
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(o9)
	hy = 1
	hz = a6 + hy
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(hz))))
	hA = a7 + hy
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(hA))))
	*(*uint8)(unsafe.Add(a, uint32(hz))) = uint8(pc)
	*(*uint8)(unsafe.Add(a, uint32(hA))) = uint8(pb)
	hB = 2
	hC = a6 + hB
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(hC))))
	hD = a7 + hB
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(hD))))
	*(*uint8)(unsafe.Add(a, uint32(hC))) = uint8(pe)
	*(*uint8)(unsafe.Add(a, uint32(hD))) = uint8(pd)
	hE = 3
	hF = a6 + hE
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(hF))))
	hG = a7 + hE
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(hG))))
	*(*uint8)(unsafe.Add(a, uint32(hF))) = uint8(pg)
	*(*uint8)(unsafe.Add(a, uint32(hG))) = uint8(pf)
	ez = cs + 4
	if i != ez {
		cs = ez
		goto au
	}
	if d == 0 {
		goto av
	}
	eA = ez
at:
	ct = b + (eA + hu)
	cu = b + (eA + hw)
	hH = d
aw:
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	*(*uint8)(unsafe.Add(a, uint32(ct))) = uint8(pi)
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(ph)
	hI = 1
	hJ = hH + -1
	if hJ != 0 {
		ct = ct + hI
		cu = cu + hI
		hH = hJ
		goto aw
	}
av:
	hK = cr - h
	if -1 < hK {
		hp = hK
		hq = cr
		goto ap
	}
q:
	if uint32(h) < uint32(cp) {
		ha = cp
		cm = cm + p
		goto ak
	}
	y = b
	z = c
	A = e
	r = L
	s = n
	B = p
	C = d
	D = i
	E = g
	F = H
	G = I
	t = J
a:
	gw = t + -1
	if uint32(t) < uint32(gw) {
		goto r
	}
	a0 = s + 64 + gw<<4
	ug = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+12)))
	uh = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+13)))
	ui = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+14)))
	uj = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	uk = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	ul = *(*int32)(unsafe.Add(a, uint32(a0)))
	ef = y
	cd = uk
	eg = z
	eh = A
	ei = r
	ej = s
	gB = uj
	ek = B
	el = C
	em = D
	en = E
	eo = F
	ep = G
	eq = gw
	gC = ui
	gD = uh
	er = ug
	ce = ul
	goto W
U:
	gz = base.I32_clz(l1) ^ 31
	goto V
r:
	m.G0 = r
	return
p:
	if n0&1 == 0 {
		goto ax
	}
	d3 = o + 1
	if uint32(P) <= uint32(d3) {
		y = f
		z = j
		A = l
		r = Q
		s = R
		B = v
		C = q
		D = w
		E = x
		F = S
		G = T
		t = U
		goto a
	}
	if j == 0 {
		goto ay
	}
	gc = f + j*o
	gd = f + j*d3
	d4 = d3
az:
	if uint32(d4) <= uint32(o) {
		goto s
	}
	ge = d4
	d5 = gd
	d6 = gc
aA:
	n1 = -1
	gf = ge + n1
	tK = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f+ge*j, f+gf*j)
	a = m.M
	if n1 < tK {
		goto s
	}
	if uint32(x) < 3 {
		ob = 0
		goto aB
	}
	d7 = 0
aC:
	b6 = d5 + d7
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	b7 = d6 + d7
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	*(*uint8)(unsafe.Add(a, uint32(b6))) = uint8(tM)
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(tL)
	n2 = 1
	n3 = b6 + n2
	tN = int32(*(*uint8)(unsafe.Add(a, uint32(n3))))
	n4 = b7 + n2
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(n4))))
	*(*uint8)(unsafe.Add(a, uint32(n3))) = uint8(tO)
	*(*uint8)(unsafe.Add(a, uint32(n4))) = uint8(tN)
	n5 = 2
	n6 = b6 + n5
	tP = int32(*(*uint8)(unsafe.Add(a, uint32(n6))))
	n7 = b7 + n5
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(n7))))
	*(*uint8)(unsafe.Add(a, uint32(n6))) = uint8(tQ)
	*(*uint8)(unsafe.Add(a, uint32(n7))) = uint8(tP)
	n8 = 3
	n9 = b6 + n8
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(n9))))
	oa = b7 + n8
	tS = int32(*(*uint8)(unsafe.Add(a, uint32(oa))))
	*(*uint8)(unsafe.Add(a, uint32(n9))) = uint8(tS)
	*(*uint8)(unsafe.Add(a, uint32(oa))) = uint8(tR)
	gg = d7 + 4
	if w != gg {
		d7 = gg
		goto aC
	}
	if q == 0 {
		goto aD
	}
	ob = gg
aB:
	d8 = ob
	oc = q
aE:
	od = d5 + d8
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(od))))
	oe = d6 + d8
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(oe))))
	*(*uint8)(unsafe.Add(a, uint32(od))) = uint8(tU)
	*(*uint8)(unsafe.Add(a, uint32(oe))) = uint8(tT)
	of = oc + -1
	if of != 0 {
		d8 = d8 + 1
		oc = of
		goto aE
	}
aD:
	if uint32(o) < uint32(gf) {
		ge = gf
		d5 = d5 + v
		d6 = d6 + v
		goto aA
	}
s:
	og = d4 + 1
	if og != P {
		gc = gc + j
		gd = gd + j
		d4 = og
		goto az
	}
	y = f
	z = j
	A = l
	r = Q
	s = R
	B = v
	C = q
	D = w
	E = x
	F = S
	G = T
	t = U
	goto a
aF:
	f = aN
	P = av
	j = aO
	l = aP
	Q = aQ
	R = aR
	v = aS
	q = aT
	w = aU
	x = aV
	S = aW
	T = aX
	U = aY
	n0 = aZ
	o = aw
	goto p
d:
	nZ = av - aw
	if 24 < uint32(nZ) {
		b = aN
		k = av
		c = aO
		e = aP
		L = aQ
		n = aR
		cf = b3
		p = aS
		d = aT
		i = aU
		g = aV
		H = aW
		I = aX
		J = aY
		ay = b4
		aj = b5
		ak = aZ
		h = aw
		a1 = nZ
		goto X
	}
	goto aF
aG:
	aN = b
	av = k
	aO = c
	aP = e
	aQ = L
	aR = n
	b3 = am
	aS = p
	aT = d
	aU = i
	aV = g
	aW = H
	aX = I
	aY = J
	b4 = ay
	b5 = aj
	aZ = ak
	aw = fj + 1
	goto d
aj:
	nR = k
aH:
	d2 = nR + -1
	nS = 0
aI:
	nT = 1
	nU = nS<<(uint(nT)%32) + h
	gb = nU + nT
	if uint32(d2) <= uint32(gb) {
		goto t
	}
	nV = nU + 2
	if uint32(d2) <= uint32(nV) {
		nX = gb
		goto aJ
	}
	tI = m.T0[e].(func(*base.Module, int32, int32) int32)(m, b, b)
	a = m.M
	if tI < 0 {
		goto aK
	}
	nW = gb
aL:
	nX = nW
aJ:
	tJ = m.T0[e].(func(*base.Module, int32, int32) int32)(m, b, b)
	a = m.M
	if tJ < 0 {
		goto t
	}
	nY = nX - h
	if -1 < nY {
		nS = nY
		goto aI
	}
t:
	if uint32(h) < uint32(d2) {
		nR = d2
		goto aH
	}
	y = b
	z = c
	A = e
	r = L
	s = n
	B = p
	C = d
	D = i
	E = g
	F = H
	G = I
	t = J
	goto a
Y:
	if aj&1 != 0 {
		am = cf
		goto aM
	}
	hL = n + 48
	pj = m.G0
	cv = pj - 16
	m.G0 = cv
	a8 = k - h
	if uint32(a8) <= 7 {
		goto i
	}
	hM = 1
	eB = int32(uint32(a8)>>(uint(hM)%32))&2147483646 + h
	eC = eB + -1
	if uint32(eB+hM) < uint32(eC) {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(hL)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(hL)))
	oE = base.I64_extend_i32_u(a8)
	Fn2701(m, cv, 1, 0, (64-base.I32_wrap_i64(base.I64_clz(oE+-1)))&65535)
	a = m.M
	if al == 0 {
		goto i
	}
	um = *(*int64)(unsafe.Add(a, uint32(cv)))
	hO = al & 3
	eD = eC
	gx = oE
	cw = hN + al*eC
aN:
	hP = 0
	oF = gx<<13 ^ gx
	oG = int64(uint64(oF)>>7) ^ oF
	oH = oG<<17 ^ oG
	hQ = base.I32_wrap_i64(oH & (um + 4294967295))
	if uint32(hQ) < uint32(a8) {
		goto aO
	}
	hR = a8
aP:
	hS = hN + (h+hQ-hR)*al
	if uint32(al) < 4 {
		h2 = hP
		goto aQ
	}
	cx = 0
aR:
	a9 = cw + cx
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	ba = hS + cx
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(pl)
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(pk)
	hT = 1
	hU = a9 + hT
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(hU))))
	hV = ba + hT
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(hV))))
	*(*uint8)(unsafe.Add(a, uint32(hU))) = uint8(pn)
	*(*uint8)(unsafe.Add(a, uint32(hV))) = uint8(pm)
	hW = 2
	hX = a9 + hW
	po = int32(*(*uint8)(unsafe.Add(a, uint32(hX))))
	hY = ba + hW
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(hY))))
	*(*uint8)(unsafe.Add(a, uint32(hX))) = uint8(pp)
	*(*uint8)(unsafe.Add(a, uint32(hY))) = uint8(po)
	hZ = 3
	h0 = a9 + hZ
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(h0))))
	h1 = ba + hZ
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(h1))))
	*(*uint8)(unsafe.Add(a, uint32(h0))) = uint8(pr)
	*(*uint8)(unsafe.Add(a, uint32(h1))) = uint8(pq)
	eE = cx + 4
	if al&-4 != eE {
		cx = eE
		goto aR
	}
	if hO == 0 {
		goto aS
	}
	h2 = eE
aQ:
	cy = h2
	h3 = hO
aT:
	h4 = cw + cy
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(h4))))
	h5 = hS + cy
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(h5))))
	*(*uint8)(unsafe.Add(a, uint32(h4))) = uint8(pt)
	*(*uint8)(unsafe.Add(a, uint32(h5))) = uint8(ps)
	h6 = h3 + -1
	if h6 != 0 {
		cy = cy + 1
		h3 = h6
		goto aT
	}
aS:
	if base.B2i32(uint32(eB) < uint32(eD)) == 0 {
		eD = eD + 1
		gx = oH
		cw = cw + al
		goto aN
	}
i:
	m.G0 = cv + 16
	am = cf + -1
aM:
	eF = int32(uint32(a1) >> 2)
	cz = eF + h
	cA = eF*3 + h
	h7 = eF << 1
	az = h7 + h
	if 49 < uint32(a1) {
		goto aU
	}
	ad = 0
	K = az * c
	N = cz * c
c:
	ae = b + K
	aD = b + N
	ra = m.T0[e].(func(*base.Module, int32, int32) int32)(m, ae, aD)
	a = m.M
	if 0 <= ra {
		af = ad
		goto j
	}
	e7 = ad + 1
	if c == 0 {
		af = e7
		goto j
	}
	if uint32(g) < 3 {
		e9 = 0
		goto aV
	}
	c3 = 0
aW:
	bt = ae + c3
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	bu = aD + c3
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(rc)
	*(*uint8)(unsafe.Add(a, uint32(bu))) = uint8(rb)
	kb = 1
	kc = bt + kb
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(kc))))
	kd = bu + kb
	re = int32(*(*uint8)(unsafe.Add(a, uint32(kd))))
	*(*uint8)(unsafe.Add(a, uint32(kc))) = uint8(re)
	*(*uint8)(unsafe.Add(a, uint32(kd))) = uint8(rd)
	ke = 2
	kf = bt + ke
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(kf))))
	kg = bu + ke
	rg = int32(*(*uint8)(unsafe.Add(a, uint32(kg))))
	*(*uint8)(unsafe.Add(a, uint32(kf))) = uint8(rg)
	*(*uint8)(unsafe.Add(a, uint32(kg))) = uint8(rf)
	kh = 3
	ki = bt + kh
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(ki))))
	kj = bu + kh
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(kj))))
	*(*uint8)(unsafe.Add(a, uint32(ki))) = uint8(ri)
	*(*uint8)(unsafe.Add(a, uint32(kj))) = uint8(rh)
	e8 = c3 + 4
	if i != e8 {
		c3 = e8
		goto aW
	}
	if d == 0 {
		af = e7
		goto j
	}
	e9 = e8
aV:
	c4 = b + (K + e9)
	c5 = b + (N + e9)
	kk = d
aX:
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	*(*uint8)(unsafe.Add(a, uint32(c4))) = uint8(rk)
	*(*uint8)(unsafe.Add(a, uint32(c5))) = uint8(rj)
	kl = 1
	km = kk + -1
	if km != 0 {
		c4 = c4 + kl
		c5 = c5 + kl
		kk = km
		goto aX
	}
	af = e7
j:
	kn = cA * c
	ko = b + kn
	rl = m.T0[e].(func(*base.Module, int32, int32) int32)(m, ko, ae)
	a = m.M
	if rl < 0 {
		goto aY
	}
	rm = m.T0[e].(func(*base.Module, int32, int32) int32)(m, ae, aD)
	a = m.M
	if rm < 0 {
		goto aZ
	}
	aE = af
e:
	switch aE {
	case 0:
		fh = az
		goto u
	default:
		dg = az
	case 12:
		goto a0
	}
v:
	if h != 0 {
		goto a1
	}
	ft = dg * c
a2:
	bJ = h * c
	u = b + bJ
	if c == 0 {
		goto w
	}
	if uint32(g) < 3 {
		fv = 0
		goto a3
	}
	ds = 0
a4:
	bK = u + ds
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	bL = b + ft + ds
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	*(*uint8)(unsafe.Add(a, uint32(bK))) = uint8(sl)
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(sk)
	lG = 1
	lH = bK + lG
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(lH))))
	lI = bL + lG
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(lI))))
	*(*uint8)(unsafe.Add(a, uint32(lH))) = uint8(sn)
	*(*uint8)(unsafe.Add(a, uint32(lI))) = uint8(sm)
	lJ = 2
	lK = bK + lJ
	so = int32(*(*uint8)(unsafe.Add(a, uint32(lK))))
	lL = bL + lJ
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(lL))))
	*(*uint8)(unsafe.Add(a, uint32(lK))) = uint8(sp)
	*(*uint8)(unsafe.Add(a, uint32(lL))) = uint8(so)
	lM = 3
	lN = bK + lM
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(lN))))
	lO = bL + lM
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(lO))))
	*(*uint8)(unsafe.Add(a, uint32(lN))) = uint8(sr)
	*(*uint8)(unsafe.Add(a, uint32(lO))) = uint8(sq)
	fu = ds + 4
	if i != fu {
		ds = fu
		goto a4
	}
	if d == 0 {
		goto w
	}
	fv = fu
a3:
	dt = b + (fv + bJ)
	du = b + (fv + ft)
	lP = d
a5:
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	st = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	*(*uint8)(unsafe.Add(a, uint32(dt))) = uint8(st)
	*(*uint8)(unsafe.Add(a, uint32(du))) = uint8(ss)
	lQ = 1
	lR = lP + -1
	if lR != 0 {
		dt = dt + lQ
		du = du + lQ
		lP = lR
		goto a5
	}
w:
	bM = k + -1
	lS = h + 1
	lT = c * lS
	fw = b
	fx = b + lT
	dv = lS
a6:
	if k == dv {
		bN = bM
		goto a7
	}
	dw = dv + 1
	lU = fw + c
	su = m.T0[e].(func(*base.Module, int32, int32) int32)(m, fw+lT, u)
	a = m.M
	if su < 0 {
		fw = lU
		fx = fx + c
		dv = dw
		goto a6
	}
	fy = dv + -1
	if uint32(bM) <= uint32(fy) {
		aF = bM
		goto x
	}
	fz = b + c*bM
	fA = bM
a8:
	sv = m.T0[e].(func(*base.Module, int32, int32) int32)(m, fz, u)
	a = m.M
	if sv < 0 {
		aF = fA
		goto x
	}
	fB = fA + -1
	if uint32(fy) < uint32(fB) {
		fz = fz + p
		fA = fB
		goto a8
	}
	aF = fB
x:
	if uint32(fy) < uint32(aF) {
		goto a9
	}
	bN = aF
a7:
	lV = 1
	if c == 0 {
		b2 = lV
		au = bN
		goto k
	}
	lW = bN * c
	if uint32(g) < 3 {
		fD = 0
		goto ba
	}
	dx = 0
bb:
	bO = b + lW + dx
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	bP = u + dx
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(sx)
	*(*uint8)(unsafe.Add(a, uint32(bP))) = uint8(sw)
	lX = 1
	lY = bO + lX
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(lY))))
	lZ = bP + lX
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(lZ))))
	*(*uint8)(unsafe.Add(a, uint32(lY))) = uint8(sz)
	*(*uint8)(unsafe.Add(a, uint32(lZ))) = uint8(sy)
	l4 = 2
	l5 = bO + l4
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	l6 = bP + l4
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(l6))))
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(sB)
	*(*uint8)(unsafe.Add(a, uint32(l6))) = uint8(sA)
	l7 = 3
	l8 = bO + l7
	sC = int32(*(*uint8)(unsafe.Add(a, uint32(l8))))
	l9 = bP + l7
	sD = int32(*(*uint8)(unsafe.Add(a, uint32(l9))))
	*(*uint8)(unsafe.Add(a, uint32(l8))) = uint8(sD)
	*(*uint8)(unsafe.Add(a, uint32(l9))) = uint8(sC)
	fC = dx + 4
	if i != fC {
		dx = fC
		goto bb
	}
	if d == 0 {
		b2 = lV
		au = bN
		goto k
	}
	fD = fC
ba:
	dy = b + (fD + lW)
	dz = b + (fD + bJ)
	ma = d
bc:
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	*(*uint8)(unsafe.Add(a, uint32(dy))) = uint8(sF)
	*(*uint8)(unsafe.Add(a, uint32(dz))) = uint8(sE)
	fE = 1
	mb = ma + -1
	if mb != 0 {
		dy = dy + fE
		dz = dz + fE
		ma = mb
		goto bc
	}
	b2 = fE
	au = bN
k:
	aM = n + 64 + J<<4
	*(*uint8)(unsafe.Add(a, uint32(aM)+14)) = uint8(b2)
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = am
	nL = 1
	ah = au - h
	ga = au + nL
	ai = k - ga
	tG = base.B2i32(uint32(ai) <= uint32(ah)) & ak
	*(*uint8)(unsafe.Add(a, uint32(aM)+12)) = uint8(tG)
	tH = base.B2i32(uint32(ah) < uint32(ai))
	if uint32(ah) < uint32(ai) {
		goto bd
	}
	nM = au
be:
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = nM
	if uint32(ah) < uint32(ai) {
		goto bf
	}
	nN = h
bg:
	*(*int32)(unsafe.Add(a, uint32(aM))) = nN
	if uint32(ah) < uint32(ai) {
		goto bh
	}
	nO = ai
bi:
	*(*uint8)(unsafe.Add(a, uint32(aM)+13)) = uint8(base.B2i32(uint32(int32(uint32(a1)>>3)) <= uint32(nO)))
	if uint32(ah) < uint32(ai) {
		goto bj
	}
	nP = k
bk:
	if uint32(ah) < uint32(ai) {
		goto bl
	}
	nQ = ga
bm:
	aN = b
	av = nP
	aO = c
	aP = e
	aQ = L
	aR = n
	b3 = am
	aS = p
	aT = d
	aU = i
	aV = g
	aW = H
	aX = I
	aY = J + 1
	b4 = b2
	b5 = nL
	aZ = tH & ak
	aw = nQ
	goto d
aa:
	g2 = es
bn:
	g3 = 1
	g4 = g2<<(uint(g3)%32) + h
	ew = g4 + g3
	if uint32(k) <= uint32(ew) {
		goto b
	}
	g5 = g4 + 2
	if uint32(k) <= uint32(g5) {
		g7 = ew
		goto bo
	}
	oU = m.T0[e].(func(*base.Module, int32, int32) int32)(m, b, b)
	a = m.M
	if oU < 0 {
		goto bp
	}
	g6 = ew
bq:
	g7 = g6
bo:
	oV = m.T0[e].(func(*base.Module, int32, int32) int32)(m, b, b)
	a = m.M
	if oV < 0 {
		goto b
	}
	g8 = g7 - h
	if 0 <= g8 {
		g2 = g8
		goto bn
	}
	goto b
ad:
	gK = et
	goto ae
bp:
	g6 = g5
	goto bq
ar:
	ht = ey
	goto as
aO:
	hR = hP
	goto aP
aU:
	V = cz * c
	W = b + V
	eG = (cz + -1) * c
	aA = b + eG
	h8 = m.T0[e].(func(*base.Module, int32, int32) int32)(m, W, aA)
	a = m.M
	h9 = int32(uint32(h8) >> 31)
	if c == 0 {
		X = h9
		goto l
	}
	if -1 < h8 {
		X = h9
		goto l
	}
	if uint32(g) < 3 {
		eI = 0
		goto y
	}
	cB = 0
br:
	bb = W + cB
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	bc = aA + cB
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(pv)
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(pu)
	ia = 1
	ib = bb + ia
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(ib))))
	ic = bc + ia
	px = int32(*(*uint8)(unsafe.Add(a, uint32(ic))))
	*(*uint8)(unsafe.Add(a, uint32(ib))) = uint8(px)
	*(*uint8)(unsafe.Add(a, uint32(ic))) = uint8(pw)
	id = 2
	ie = bb + id
	py = int32(*(*uint8)(unsafe.Add(a, uint32(ie))))
	ig = bc + id
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(ig))))
	*(*uint8)(unsafe.Add(a, uint32(ie))) = uint8(pz)
	*(*uint8)(unsafe.Add(a, uint32(ig))) = uint8(py)
	ih = 3
	ii = bb + ih
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(ii))))
	ij = bc + ih
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(ij))))
	*(*uint8)(unsafe.Add(a, uint32(ii))) = uint8(pB)
	*(*uint8)(unsafe.Add(a, uint32(ij))) = uint8(pA)
	eH = cB + 4
	if i != eH {
		cB = eH
		goto br
	}
	if d != 0 {
		eI = eH
		goto y
	}
	X = 1
l:
	im = (cz + 1) * c
	in = b + im
	pE = m.T0[e].(func(*base.Module, int32, int32) int32)(m, in, W)
	a = m.M
	if pE < 0 {
		goto bs
	}
	pF = m.T0[e].(func(*base.Module, int32, int32) int32)(m, W, aA)
	a = m.M
	if pF < 0 {
		goto bt
	}
	an = X
f:
	Y = az * c
	Z = b + Y
	eP = (az + -1) * c
	aB = b + eP
	p2 = m.T0[e].(func(*base.Module, int32, int32) int32)(m, Z, aB)
	a = m.M
	if 0 <= p2 {
		aa = an
		goto m
	}
	eQ = an + 1
	if c == 0 {
		aa = eQ
		goto m
	}
	if uint32(g) < 3 {
		eS = 0
		goto bu
	}
	cK = 0
bv:
	bh = Z + cK
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	bi = aB + cK
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(p4)
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(p3)
	iP = 1
	iQ = bh + iP
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(iQ))))
	iR = bi + iP
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(iR))))
	*(*uint8)(unsafe.Add(a, uint32(iQ))) = uint8(p6)
	*(*uint8)(unsafe.Add(a, uint32(iR))) = uint8(p5)
	iS = 2
	iT = bh + iS
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(iT))))
	iU = bi + iS
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(iU))))
	*(*uint8)(unsafe.Add(a, uint32(iT))) = uint8(p8)
	*(*uint8)(unsafe.Add(a, uint32(iU))) = uint8(p7)
	iV = 3
	iW = bh + iV
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(iW))))
	iX = bi + iV
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(iX))))
	*(*uint8)(unsafe.Add(a, uint32(iW))) = uint8(qa)
	*(*uint8)(unsafe.Add(a, uint32(iX))) = uint8(p9)
	eR = cK + 4
	if i != eR {
		cK = eR
		goto bv
	}
	if d == 0 {
		aa = eQ
		goto m
	}
	eS = eR
bu:
	cL = b + (eS + Y)
	cM = b + (eS + eP)
	iY = d
bw:
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	*(*uint8)(unsafe.Add(a, uint32(cL))) = uint8(qc)
	*(*uint8)(unsafe.Add(a, uint32(cM))) = uint8(qb)
	iZ = 1
	i0 = iY + -1
	if i0 != 0 {
		cL = cL + iZ
		cM = cM + iZ
		iY = i0
		goto bw
	}
	aa = eQ
m:
	i1 = (az + 1) * c
	i2 = b + i1
	qd = m.T0[e].(func(*base.Module, int32, int32) int32)(m, i2, Z)
	a = m.M
	if qd < 0 {
		goto bx
	}
	qe = m.T0[e].(func(*base.Module, int32, int32) int32)(m, Z, aB)
	a = m.M
	if qe < 0 {
		goto by
	}
	ao = aa
g:
	cT = cA * c
	ab = b + cT
	eY = (cA + -1) * c
	aC = b + eY
	qB = m.T0[e].(func(*base.Module, int32, int32) int32)(m, ab, aC)
	a = m.M
	if 0 <= qB {
		ac = ao
		goto n
	}
	eZ = ao + 1
	if c == 0 {
		ac = eZ
		goto n
	}
	if uint32(g) < 3 {
		e1 = 0
		goto bz
	}
	cU = 0
bA:
	bn = ab + cU
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	bo = aC + cU
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	*(*uint8)(unsafe.Add(a, uint32(bn))) = uint8(qD)
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(qC)
	ju = 1
	jv = bn + ju
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(jv))))
	jw = bo + ju
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(jw))))
	*(*uint8)(unsafe.Add(a, uint32(jv))) = uint8(qF)
	*(*uint8)(unsafe.Add(a, uint32(jw))) = uint8(qE)
	jx = 2
	jy = bn + jx
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(jy))))
	jz = bo + jx
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(jz))))
	*(*uint8)(unsafe.Add(a, uint32(jy))) = uint8(qH)
	*(*uint8)(unsafe.Add(a, uint32(jz))) = uint8(qG)
	jA = 3
	jB = bn + jA
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(jB))))
	jC = bo + jA
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(jC))))
	*(*uint8)(unsafe.Add(a, uint32(jB))) = uint8(qJ)
	*(*uint8)(unsafe.Add(a, uint32(jC))) = uint8(qI)
	e0 = cU + 4
	if i != e0 {
		cU = e0
		goto bA
	}
	if d == 0 {
		ac = eZ
		goto n
	}
	e1 = e0
bz:
	cV = b + (e1 + cT)
	cW = b + (e1 + eY)
	jD = d
bB:
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	*(*uint8)(unsafe.Add(a, uint32(cV))) = uint8(qL)
	*(*uint8)(unsafe.Add(a, uint32(cW))) = uint8(qK)
	jE = 1
	jF = jD + -1
	if jF != 0 {
		cV = cV + jE
		cW = cW + jE
		jD = jF
		goto bB
	}
	ac = eZ
n:
	jG = (cA + 1) * c
	jH = b + jG
	qM = m.T0[e].(func(*base.Module, int32, int32) int32)(m, jH, ab)
	a = m.M
	if qM < 0 {
		goto bC
	}
	qN = m.T0[e].(func(*base.Module, int32, int32) int32)(m, ab, aC)
	a = m.M
	if 0 <= qN {
		ad = ac
		K = Y
		N = V
		goto c
	}
	jI = ac + 1
	if c != 0 {
		e4 = jI
		goto z
	}
	jJ = 0
	ad = jI
	K = jJ
	N = jJ
	goto c
y:
	cC = b + (eI + V)
	cD = b + (eI + eG)
	ik = d
bD:
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	*(*uint8)(unsafe.Add(a, uint32(cC))) = uint8(pD)
	*(*uint8)(unsafe.Add(a, uint32(cD))) = uint8(pC)
	eJ = 1
	il = ik + -1
	if il != 0 {
		cC = cC + eJ
		cD = cD + eJ
		ik = il
		goto bD
	}
	X = eJ
	goto l
bE:
	p1 = m.T0[e].(func(*base.Module, int32, int32) int32)(m, W, aA)
	a = m.M
	if p1 < 0 {
		goto bF
	}
	iO = io
bG:
	an = iO
	goto f
A:
	if uint32(g) < 3 {
		eO = 0
		goto bH
	}
	cH = 0
bI:
	bf = W + cH
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	bg = aA + cH
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(pS)
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(pR)
	iC = 1
	iD = bf + iC
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(iD))))
	iE = bg + iC
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(iE))))
	*(*uint8)(unsafe.Add(a, uint32(iD))) = uint8(pU)
	*(*uint8)(unsafe.Add(a, uint32(iE))) = uint8(pT)
	iF = 2
	iG = bf + iF
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(iG))))
	iH = bg + iF
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(iH))))
	*(*uint8)(unsafe.Add(a, uint32(iG))) = uint8(pW)
	*(*uint8)(unsafe.Add(a, uint32(iH))) = uint8(pV)
	iI = 3
	iJ = bf + iI
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(iJ))))
	iK = bg + iI
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(iK))))
	*(*uint8)(unsafe.Add(a, uint32(iJ))) = uint8(pY)
	*(*uint8)(unsafe.Add(a, uint32(iK))) = uint8(pX)
	eN = cH + 4
	if i != eN {
		cH = eN
		goto bI
	}
	if d == 0 {
		an = eM
		goto f
	}
	eO = eN
bH:
	cI = b + (eO + V)
	cJ = b + (eO + eG)
	iL = d
bJ:
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	*(*uint8)(unsafe.Add(a, uint32(cI))) = uint8(p0)
	*(*uint8)(unsafe.Add(a, uint32(cJ))) = uint8(pZ)
	iM = 1
	iN = iL + -1
	if iN != 0 {
		cI = cI + iM
		cJ = cJ + iM
		iL = iN
		goto bJ
	}
	an = eM
	goto f
B:
	pQ = m.T0[e].(func(*base.Module, int32, int32) int32)(m, W, aA)
	a = m.M
	if -1 < pQ {
		an = io
		goto f
	}
	eM = X | 2
	goto A
C:
	cF = b + (eL + im)
	cG = b + (eL + V)
	iz = d
bK:
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	*(*uint8)(unsafe.Add(a, uint32(cF))) = uint8(pP)
	*(*uint8)(unsafe.Add(a, uint32(cG))) = uint8(pO)
	iA = 1
	iB = iz + -1
	if iB != 0 {
		cF = cF + iA
		cG = cG + iA
		iz = iB
		goto bK
	}
	goto B
bL:
	if d == 0 {
		goto B
	}
	eL = eK
	goto C
bt:
	iy = X + 1
	if c == 0 {
		an = iy
		goto f
	}
	eM = iy
	goto A
bs:
	io = X + 1
	if c == 0 {
		goto bE
	}
	if uint32(g) < 3 {
		eL = 0
		goto C
	}
	cE = 0
bM:
	bd = in + cE
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	be = W + cE
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(pH)
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(pG)
	ip = 1
	iq = bd + ip
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(iq))))
	ir = be + ip
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(ir))))
	*(*uint8)(unsafe.Add(a, uint32(iq))) = uint8(pJ)
	*(*uint8)(unsafe.Add(a, uint32(ir))) = uint8(pI)
	is = 2
	it = bd + is
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(it))))
	iu = be + is
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(iu))))
	*(*uint8)(unsafe.Add(a, uint32(it))) = uint8(pL)
	*(*uint8)(unsafe.Add(a, uint32(iu))) = uint8(pK)
	iv = 3
	iw = bd + iv
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(iw))))
	ix = be + iv
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(ix))))
	*(*uint8)(unsafe.Add(a, uint32(iw))) = uint8(pN)
	*(*uint8)(unsafe.Add(a, uint32(ix))) = uint8(pM)
	eK = cE + 4
	if i != eK {
		cE = eK
		goto bM
	}
	goto bL
bF:
	iO = X | 2
	goto bG
bN:
	qA = m.T0[e].(func(*base.Module, int32, int32) int32)(m, Z, aB)
	a = m.M
	if qA < 0 {
		goto bO
	}
	jt = i3
bP:
	ao = jt
	goto g
D:
	if uint32(g) < 3 {
		eX = 0
		goto bQ
	}
	cQ = 0
bR:
	bl = Z + cQ
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	bm = aB + cQ
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(qr)
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(qq)
	jh = 1
	ji = bl + jh
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(ji))))
	jj = bm + jh
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(jj))))
	*(*uint8)(unsafe.Add(a, uint32(ji))) = uint8(qt)
	*(*uint8)(unsafe.Add(a, uint32(jj))) = uint8(qs)
	jk = 2
	jl = bl + jk
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(jl))))
	jm = bm + jk
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(jm))))
	*(*uint8)(unsafe.Add(a, uint32(jl))) = uint8(qv)
	*(*uint8)(unsafe.Add(a, uint32(jm))) = uint8(qu)
	jn = 3
	jo = bl + jn
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(jo))))
	jp = bm + jn
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(jp))))
	*(*uint8)(unsafe.Add(a, uint32(jo))) = uint8(qx)
	*(*uint8)(unsafe.Add(a, uint32(jp))) = uint8(qw)
	eW = cQ + 4
	if i != eW {
		cQ = eW
		goto bR
	}
	if d == 0 {
		ao = eV
		goto g
	}
	eX = eW
bQ:
	cR = b + (eX + Y)
	cS = b + (eX + eP)
	jq = d
bS:
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	*(*uint8)(unsafe.Add(a, uint32(cR))) = uint8(qz)
	*(*uint8)(unsafe.Add(a, uint32(cS))) = uint8(qy)
	jr = 1
	js = jq + -1
	if js != 0 {
		cR = cR + jr
		cS = cS + jr
		jq = js
		goto bS
	}
	ao = eV
	goto g
E:
	qp = m.T0[e].(func(*base.Module, int32, int32) int32)(m, Z, aB)
	a = m.M
	if -1 < qp {
		ao = i3
		goto g
	}
	eV = aa + 2
	goto D
F:
	cO = b + (eU + i1)
	cP = b + (eU + Y)
	je = d
bT:
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	*(*uint8)(unsafe.Add(a, uint32(cO))) = uint8(qo)
	*(*uint8)(unsafe.Add(a, uint32(cP))) = uint8(qn)
	jf = 1
	jg = je + -1
	if jg != 0 {
		cO = cO + jf
		cP = cP + jf
		je = jg
		goto bT
	}
	goto E
bU:
	if d == 0 {
		goto E
	}
	eU = eT
	goto F
by:
	jd = aa + 1
	if c == 0 {
		ao = jd
		goto g
	}
	eV = jd
	goto D
bx:
	i3 = aa + 1
	if c == 0 {
		goto bN
	}
	if uint32(g) < 3 {
		eU = 0
		goto F
	}
	cN = 0
bV:
	bj = i2 + cN
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	bk = Z + cN
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(qg)
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(qf)
	i4 = 1
	i5 = bj + i4
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(i5))))
	i6 = bk + i4
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(i6))))
	*(*uint8)(unsafe.Add(a, uint32(i5))) = uint8(qi)
	*(*uint8)(unsafe.Add(a, uint32(i6))) = uint8(qh)
	i7 = 2
	i8 = bj + i7
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(i8))))
	i9 = bk + i7
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(i9))))
	*(*uint8)(unsafe.Add(a, uint32(i8))) = uint8(qk)
	*(*uint8)(unsafe.Add(a, uint32(i9))) = uint8(qj)
	ja = 3
	jb = bj + ja
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(jb))))
	jc = bk + ja
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(jc))))
	*(*uint8)(unsafe.Add(a, uint32(jb))) = uint8(qm)
	*(*uint8)(unsafe.Add(a, uint32(jc))) = uint8(ql)
	eT = cN + 4
	if i != eT {
		cN = eT
		goto bV
	}
	goto bU
bO:
	jt = aa + 2
	goto bP
G:
	c1 = b + (e6 + cT)
	c2 = b + (e6 + eY)
	j8 = d
bW:
	q8 = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	q9 = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	*(*uint8)(unsafe.Add(a, uint32(c1))) = uint8(q9)
	*(*uint8)(unsafe.Add(a, uint32(c2))) = uint8(q8)
	j9 = 1
	ka = j8 + -1
	if ka != 0 {
		c1 = c1 + j9
		c2 = c2 + j9
		j8 = ka
		goto bW
	}
	ad = e4
	K = Y
	N = V
	goto c
bX:
	if d == 0 {
		ad = e4
		K = Y
		N = V
		goto c
	}
	e6 = e5
	goto G
bY:
	j6 = 0
	q7 = m.T0[e].(func(*base.Module, int32, int32) int32)(m, ab, aC)
	a = m.M
	if q7 < j6 {
		goto bZ
	}
	j7 = jK
b0:
	ad = j7
	K = 0
	N = j6
	goto c
z:
	if uint32(g) < 3 {
		e6 = 0
		goto G
	}
	c0 = 0
b1:
	br = ab + c0
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	bs = aC + c0
	q0 = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(q0)
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(qZ)
	jX = 1
	jY = br + jX
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(jY))))
	jZ = bs + jX
	q2 = int32(*(*uint8)(unsafe.Add(a, uint32(jZ))))
	*(*uint8)(unsafe.Add(a, uint32(jY))) = uint8(q2)
	*(*uint8)(unsafe.Add(a, uint32(jZ))) = uint8(q1)
	j0 = 2
	j1 = br + j0
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(j1))))
	j2 = bs + j0
	q4 = int32(*(*uint8)(unsafe.Add(a, uint32(j2))))
	*(*uint8)(unsafe.Add(a, uint32(j1))) = uint8(q4)
	*(*uint8)(unsafe.Add(a, uint32(j2))) = uint8(q3)
	j3 = 3
	j4 = br + j3
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(j4))))
	j5 = bs + j3
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(j5))))
	*(*uint8)(unsafe.Add(a, uint32(j4))) = uint8(q6)
	*(*uint8)(unsafe.Add(a, uint32(j5))) = uint8(q5)
	e5 = c0 + 4
	if i != e5 {
		c0 = e5
		goto b1
	}
	goto bX
bC:
	jK = ac + 1
	if c == 0 {
		goto bY
	}
	if uint32(g) < 3 {
		e3 = 0
		goto b2
	}
	cX = 0
b3:
	bp = jH + cX
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	bq = ab + cX
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(qP)
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(qO)
	jL = 1
	jM = bp + jL
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(jM))))
	jN = bq + jL
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(jN))))
	*(*uint8)(unsafe.Add(a, uint32(jM))) = uint8(qR)
	*(*uint8)(unsafe.Add(a, uint32(jN))) = uint8(qQ)
	jO = 2
	jP = bp + jO
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(jP))))
	jQ = bq + jO
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(jQ))))
	*(*uint8)(unsafe.Add(a, uint32(jP))) = uint8(qT)
	*(*uint8)(unsafe.Add(a, uint32(jQ))) = uint8(qS)
	jR = 3
	jS = bp + jR
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(jS))))
	jT = bq + jR
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(jT))))
	*(*uint8)(unsafe.Add(a, uint32(jS))) = uint8(qV)
	*(*uint8)(unsafe.Add(a, uint32(jT))) = uint8(qU)
	e2 = cX + 4
	if i != e2 {
		cX = e2
		goto b3
	}
	if d == 0 {
		goto b4
	}
	e3 = e2
b2:
	cY = b + (e3 + jG)
	cZ = b + (e3 + cT)
	jU = d
b5:
	qW = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	*(*uint8)(unsafe.Add(a, uint32(cY))) = uint8(qX)
	*(*uint8)(unsafe.Add(a, uint32(cZ))) = uint8(qW)
	jV = 1
	jW = jU + -1
	if jW != 0 {
		cY = cY + jV
		cZ = cZ + jV
		jU = jW
		goto b5
	}
b4:
	qY = m.T0[e].(func(*base.Module, int32, int32) int32)(m, ab, aC)
	a = m.M
	if !(qY <= -1) {
		ad = jK
		K = Y
		N = V
		goto c
	}
	e4 = ac + 2
	goto z
bZ:
	j7 = ac + 2
	goto b0
b6:
	rI = m.T0[e].(func(*base.Module, int32, int32) int32)(m, ae, aD)
	a = m.M
	if rI < 0 {
		goto b7
	}
	kP = kp
b8:
	aE = kP
	goto e
H:
	if uint32(g) < 3 {
		fe = 0
		goto b9
	}
	c9 = 0
ca:
	bx = ae + c9
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	by = aD + c9
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(rz)
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(ry)
	kD = 1
	kE = bx + kD
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(kE))))
	kF = by + kD
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(kF))))
	*(*uint8)(unsafe.Add(a, uint32(kE))) = uint8(rB)
	*(*uint8)(unsafe.Add(a, uint32(kF))) = uint8(rA)
	kG = 2
	kH = bx + kG
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(kH))))
	kI = by + kG
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(kI))))
	*(*uint8)(unsafe.Add(a, uint32(kH))) = uint8(rD)
	*(*uint8)(unsafe.Add(a, uint32(kI))) = uint8(rC)
	kJ = 3
	kK = bx + kJ
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(kK))))
	kL = by + kJ
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(kL))))
	*(*uint8)(unsafe.Add(a, uint32(kK))) = uint8(rF)
	*(*uint8)(unsafe.Add(a, uint32(kL))) = uint8(rE)
	fd = c9 + 4
	if i != fd {
		c9 = fd
		goto ca
	}
	if d == 0 {
		aE = fc
		goto e
	}
	fe = fd
b9:
	da = b + (K + fe)
	db = b + (N + fe)
	kM = d
cb:
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	*(*uint8)(unsafe.Add(a, uint32(da))) = uint8(rH)
	*(*uint8)(unsafe.Add(a, uint32(db))) = uint8(rG)
	kN = 1
	kO = kM + -1
	if kO != 0 {
		da = da + kN
		db = db + kN
		kM = kO
		goto cb
	}
	aE = fc
	goto e
I:
	rx = m.T0[e].(func(*base.Module, int32, int32) int32)(m, ae, aD)
	a = m.M
	if -1 < rx {
		aE = kp
		goto e
	}
	fc = af + 2
	goto H
J:
	c7 = b + (fb + kn)
	c8 = b + (K + fb)
	kA = d
cc:
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	rw = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	*(*uint8)(unsafe.Add(a, uint32(c7))) = uint8(rw)
	*(*uint8)(unsafe.Add(a, uint32(c8))) = uint8(rv)
	kB = 1
	kC = kA + -1
	if kC != 0 {
		c7 = c7 + kB
		c8 = c8 + kB
		kA = kC
		goto cc
	}
	goto I
cd:
	if d == 0 {
		goto I
	}
	fb = fa
	goto J
aZ:
	kz = af + 1
	if c == 0 {
		aE = kz
		goto e
	}
	fc = kz
	goto H
aY:
	kp = af + 1
	if c == 0 {
		goto b6
	}
	if uint32(g) < 3 {
		fb = 0
		goto J
	}
	c6 = 0
ce:
	bv = ko + c6
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	bw = ae + c6
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(ro)
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(rn)
	kq = 1
	kr = bv + kq
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(kr))))
	ks = bw + kq
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(ks))))
	*(*uint8)(unsafe.Add(a, uint32(kr))) = uint8(rq)
	*(*uint8)(unsafe.Add(a, uint32(ks))) = uint8(rp)
	kt = 2
	ku = bv + kt
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(ku))))
	kv = bw + kt
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(kv))))
	*(*uint8)(unsafe.Add(a, uint32(ku))) = uint8(rs)
	*(*uint8)(unsafe.Add(a, uint32(kv))) = uint8(rr)
	kw = 3
	kx = bv + kw
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(kx))))
	ky = bw + kw
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(ky))))
	*(*uint8)(unsafe.Add(a, uint32(kx))) = uint8(ru)
	*(*uint8)(unsafe.Add(a, uint32(ky))) = uint8(rt)
	fa = c6 + 4
	if i != fa {
		c6 = fa
		goto ce
	}
	goto cd
b7:
	kP = af + 2
	goto b8
u:
	if aj&ay&1 == 0 {
		dg = fh
		goto v
	}
	rT = Fn915(m, h, k, n+48)
	a = m.M
	if rT&1 != 0 {
		y = b
		z = c
		A = e
		r = L
		s = n
		B = p
		C = d
		D = i
		E = g
		F = H
		G = I
		t = J
		goto a
	}
	dg = fh
	goto v
a0:
	ff = k + -1
	if c == 0 {
		goto cf
	}
	kQ = ff
	kR = h
	dc = b + c*h
	dd = b + c*ff
cg:
	if uint32(g) < 3 {
		k1 = 0
		goto ch
	}
	de = 0
ci:
	bz = dc + de
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	bA = dd + de
	rK = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(rK)
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(rJ)
	kS = 1
	kT = bz + kS
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(kT))))
	kU = bA + kS
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(kU))))
	*(*uint8)(unsafe.Add(a, uint32(kT))) = uint8(rM)
	*(*uint8)(unsafe.Add(a, uint32(kU))) = uint8(rL)
	kV = 2
	kW = bz + kV
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(kW))))
	kX = bA + kV
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(kX))))
	*(*uint8)(unsafe.Add(a, uint32(kW))) = uint8(rO)
	*(*uint8)(unsafe.Add(a, uint32(kX))) = uint8(rN)
	kY = 3
	kZ = bz + kY
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(kZ))))
	k0 = bA + kY
	rQ = int32(*(*uint8)(unsafe.Add(a, uint32(k0))))
	*(*uint8)(unsafe.Add(a, uint32(kZ))) = uint8(rQ)
	*(*uint8)(unsafe.Add(a, uint32(k0))) = uint8(rP)
	fg = de + 4
	if i != fg {
		de = fg
		goto ci
	}
	if d == 0 {
		goto cj
	}
	k1 = fg
ch:
	df = k1
	k2 = d
ck:
	k3 = dc + df
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(k3))))
	k4 = dd + df
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(k4))))
	*(*uint8)(unsafe.Add(a, uint32(k3))) = uint8(rS)
	*(*uint8)(unsafe.Add(a, uint32(k4))) = uint8(rR)
	k5 = k2 + -1
	if k5 != 0 {
		df = df + 1
		k2 = k5
		goto ck
	}
cj:
	k6 = kR + 1
	k7 = kQ + -1
	if uint32(k6) < uint32(k7) {
		kQ = k7
		kR = k6
		dc = dc + c
		dd = dd + p
		goto cg
	}
cf:
	fh = ff - h7
	goto u
a1:
	fi = dg * c
	k8 = b + fi
	rU = m.T0[e].(func(*base.Module, int32, int32) int32)(m, b+(h+-1)*c, k8)
	a = m.M
	if rU < 0 {
		ft = fi
		goto a2
	}
	k9 = h * c
	bB = b + k9
	if c != 0 {
		goto cl
	}
	la = k
	dh = h
cm:
	di = la + -1
	if uint32(di) < uint32(dh) {
		goto cn
	}
	fj = di
co:
	dj = dh
cp:
	if fj == dj {
		goto aG
	}
	dk = dj + 1
	rV = m.T0[e].(func(*base.Module, int32, int32) int32)(m, bB, b)
	a = m.M
	if -1 < rV {
		dj = dk
		goto cp
	}
	lb = dj + 0
	if uint32(di) <= uint32(lb) {
		aN = b
		av = k
		aO = c
		aP = e
		aQ = L
		aR = n
		b3 = am
		aS = p
		aT = d
		aU = i
		aV = g
		aW = H
		aX = I
		aY = J
		b4 = ay
		b5 = aj
		aZ = ak
		aw = dk
		goto d
	}
	fk = di
cq:
	rW = m.T0[e].(func(*base.Module, int32, int32) int32)(m, bB, b)
	a = m.M
	if -1 < rW {
		la = fk
		dh = dk
		goto cm
	}
	lc = fk + -1
	if uint32(lc) <= uint32(lb) {
		aN = b
		av = k
		aO = c
		aP = e
		aQ = L
		aR = n
		b3 = am
		aS = p
		aT = d
		aU = i
		aV = g
		aW = H
		aX = I
		aY = J
		b4 = ay
		b5 = aj
		aZ = ak
		aw = dk
		goto d
	}
	fk = lc
	goto cq
cl:
	rX = base.B2i32(uint32(g) < 3)
	if uint32(g) < 3 {
		fm = 0
		goto K
	}
	dl = 0
cr:
	bC = bB + dl
	rY = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	bD = k8 + dl
	rZ = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(rZ)
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(rY)
	ld = 1
	le = bC + ld
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(le))))
	lf = bD + ld
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(lf))))
	*(*uint8)(unsafe.Add(a, uint32(le))) = uint8(r1)
	*(*uint8)(unsafe.Add(a, uint32(lf))) = uint8(r0)
	lg = 2
	lh = bC + lg
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(lh))))
	li = bD + lg
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(li))))
	*(*uint8)(unsafe.Add(a, uint32(lh))) = uint8(r3)
	*(*uint8)(unsafe.Add(a, uint32(li))) = uint8(r2)
	lj = 3
	lk = bC + lj
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(lk))))
	ll = bD + lj
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(ll))))
	*(*uint8)(unsafe.Add(a, uint32(lk))) = uint8(r5)
	*(*uint8)(unsafe.Add(a, uint32(ll))) = uint8(r4)
	fl = dl + 4
	if i != fl {
		dl = fl
		goto cr
	}
	if d != 0 {
		fm = fl
		goto K
	}
cs:
	ap = h
	fn = k
L:
	bE = fn + -1
	if uint32(bE) < uint32(ap) {
		goto ct
	}
	lp = bE
cu:
	lq = c * (ap + 1)
	fo = b
	bF = ap
	fp = b + lq
cv:
	if lp == bF {
		goto M
	}
	fq = bF + 1
	lr = fo + c
	r8 = m.T0[e].(func(*base.Module, int32, int32) int32)(m, bB, fo+lq)
	a = m.M
	if -1 < r8 {
		fo = lr
		bF = fq
		fp = fp + c
		goto cv
	}
	ls = bF + 0
	if uint32(bE) <= uint32(ls) {
		goto M
	}
	bG = b + c*bE
	do = bE
cw:
	r9 = m.T0[e].(func(*base.Module, int32, int32) int32)(m, bB, bG)
	a = m.M
	if 0 <= r9 {
		goto cx
	}
	lt = do + -1
	if uint32(ls) < uint32(lt) {
		bG = bG + p
		do = lt
		goto cw
	}
M:
	aN = b
	av = k
	aO = c
	aP = e
	aQ = L
	aR = n
	b3 = am
	aS = p
	aT = d
	aU = i
	aV = g
	aW = H
	aX = I
	aY = J
	b4 = ay
	b5 = aj
	aZ = ak
	aw = bF + 1
	goto d
cn:
	fj = dh
	goto co
K:
	dm = b + (fm + k9)
	dn = b + (fm + fi)
	lm = d
cy:
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	*(*uint8)(unsafe.Add(a, uint32(dm))) = uint8(r7)
	*(*uint8)(unsafe.Add(a, uint32(dn))) = uint8(r6)
	ln = 1
	lo = lm + -1
	if lo != 0 {
		dm = dm + ln
		dn = dn + ln
		lm = lo
		goto cy
	}
	goto cs
ct:
	lp = ap
	goto cu
cx:
	if uint32(g) < 3 {
		fs = 0
		goto cz
	}
	dp = 0
cA:
	bH = lr + c*ap + dp
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	bI = bG + dp
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	*(*uint8)(unsafe.Add(a, uint32(bH))) = uint8(sb)
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(sa)
	lu = 1
	lv = bH + lu
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(lv))))
	lw = bI + lu
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(lw))))
	*(*uint8)(unsafe.Add(a, uint32(lv))) = uint8(sd)
	*(*uint8)(unsafe.Add(a, uint32(lw))) = uint8(sc)
	lx = 2
	ly = bH + lx
	se = int32(*(*uint8)(unsafe.Add(a, uint32(ly))))
	lz = bI + lx
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(lz))))
	*(*uint8)(unsafe.Add(a, uint32(ly))) = uint8(sf)
	*(*uint8)(unsafe.Add(a, uint32(lz))) = uint8(se)
	lA = 3
	lB = bH + lA
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(lB))))
	lC = bI + lA
	sh = int32(*(*uint8)(unsafe.Add(a, uint32(lC))))
	*(*uint8)(unsafe.Add(a, uint32(lB))) = uint8(sh)
	*(*uint8)(unsafe.Add(a, uint32(lC))) = uint8(sg)
	fr = dp + 4
	if i != fr {
		dp = fr
		goto cA
	}
	if d == 0 {
		ap = fq
		fn = do
		goto L
	}
	fs = fr
cz:
	dq = bG + fs
	dr = fp + fs
	lD = d
cB:
	si = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	*(*uint8)(unsafe.Add(a, uint32(dr))) = uint8(sj)
	*(*uint8)(unsafe.Add(a, uint32(dq))) = uint8(si)
	lE = 1
	lF = lD + -1
	if lF != 0 {
		dq = dq + lE
		dr = dr + lE
		lD = lF
		goto cB
	}
	ap = fq
	fn = do
	goto L
a9:
	if c == 0 {
		goto N
	}
	mc = aF * c
	if uint32(g) < 3 {
		fG = 0
		goto cC
	}
	dA = 0
cD:
	bQ = lU + bJ + dA
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	bR = b + mc + dA
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(sH)
	*(*uint8)(unsafe.Add(a, uint32(bR))) = uint8(sG)
	md = 1
	me = bQ + md
	sI = int32(*(*uint8)(unsafe.Add(a, uint32(me))))
	mf = bR + md
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(mf))))
	*(*uint8)(unsafe.Add(a, uint32(me))) = uint8(sJ)
	*(*uint8)(unsafe.Add(a, uint32(mf))) = uint8(sI)
	mg = 2
	mh = bQ + mg
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(mh))))
	mi = bR + mg
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(mi))))
	*(*uint8)(unsafe.Add(a, uint32(mh))) = uint8(sL)
	*(*uint8)(unsafe.Add(a, uint32(mi))) = uint8(sK)
	mj = 3
	mk = bQ + mj
	sM = int32(*(*uint8)(unsafe.Add(a, uint32(mk))))
	ml = bR + mj
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(ml))))
	*(*uint8)(unsafe.Add(a, uint32(mk))) = uint8(sN)
	*(*uint8)(unsafe.Add(a, uint32(ml))) = uint8(sM)
	fF = dA + 4
	if i != fF {
		dA = fF
		goto cD
	}
	if d == 0 {
		goto N
	}
	fG = fF
cC:
	dB = fx + fG
	dC = b + (fG + mc)
	mm = d
cE:
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	*(*uint8)(unsafe.Add(a, uint32(dB))) = uint8(sP)
	*(*uint8)(unsafe.Add(a, uint32(dC))) = uint8(sO)
	mn = 1
	mo = mm + -1
	if mo != 0 {
		dB = dB + mn
		dC = dC + mn
		mm = mo
		goto cE
	}
N:
	dD = aF + -1
	if uint32(dD) < uint32(dw) {
		dY = dD
		goto O
	}
	dE = 0
	dF = dE
	ag = dE
	fH = dD
	aq = dw
	fI = dw
	ar = dD
	fJ = dE
	fK = dE
cF:
	dG = ar - aq + 1
	if dF == 0 {
		goto cG
	}
	mp = 0
	if ag == mp {
		goto cH
	}
	aI = dF
	aJ = ag
	as = aq
	bS = 0
o:
	aK = ar - bS
	if uint32(aI) < uint32(aJ) {
		goto cI
	}
	at = aJ
cJ:
	if at == 0 {
		goto P
	}
	if c == 0 {
		goto P
	}
	dO = 0
cK:
	sY = int32(*(*uint8)(unsafe.Add(a, uint32(n+640+fK+dO))))
	mG = (fH - sY) * c
	sZ = int32(*(*uint8)(unsafe.Add(a, uint32(n+576+fJ+dO))))
	mH = (fI + sZ) * c
	if uint32(g) < 3 {
		fY = 0
		goto cL
	}
	dP = 0
cM:
	bT = b + mH + dP
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	bU = b + mG + dP
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	*(*uint8)(unsafe.Add(a, uint32(bT))) = uint8(s1)
	*(*uint8)(unsafe.Add(a, uint32(bU))) = uint8(s0)
	mI = 1
	mJ = bT + mI
	s2 = int32(*(*uint8)(unsafe.Add(a, uint32(mJ))))
	mK = bU + mI
	s3 = int32(*(*uint8)(unsafe.Add(a, uint32(mK))))
	*(*uint8)(unsafe.Add(a, uint32(mJ))) = uint8(s3)
	*(*uint8)(unsafe.Add(a, uint32(mK))) = uint8(s2)
	mL = 2
	mM = bT + mL
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(mM))))
	mN = bU + mL
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(mN))))
	*(*uint8)(unsafe.Add(a, uint32(mM))) = uint8(s5)
	*(*uint8)(unsafe.Add(a, uint32(mN))) = uint8(s4)
	mO = 3
	mP = bT + mO
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(mP))))
	mQ = bU + mO
	s7 = int32(*(*uint8)(unsafe.Add(a, uint32(mQ))))
	*(*uint8)(unsafe.Add(a, uint32(mP))) = uint8(s7)
	*(*uint8)(unsafe.Add(a, uint32(mQ))) = uint8(s6)
	fX = dP + 4
	if i != fX {
		dP = fX
		goto cM
	}
	if d == 0 {
		goto cN
	}
	fY = fX
cL:
	dQ = b + (fY + mH)
	dR = b + (fY + mG)
	mR = d
cO:
	s8 = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	*(*uint8)(unsafe.Add(a, uint32(dQ))) = uint8(s9)
	*(*uint8)(unsafe.Add(a, uint32(dR))) = uint8(s8)
	mS = 1
	mT = mR + -1
	if mT != 0 {
		dQ = dQ + mS
		dR = dR + mS
		mR = mT
		goto cO
	}
cN:
	mU = dO + 1
	if mU != at {
		dO = mU
		goto cK
	}
P:
	mV = at + fK
	bV = aJ - at
	if bV != 0 {
		goto cP
	}
	mW = 0
cQ:
	mX = at + fJ
	aL = aI - at
	if aL != 0 {
		goto cR
	}
	mY = 0
cS:
	if bV != 0 {
		goto cT
	}
	fZ = aK
cU:
	if aL != 0 {
		goto cV
	}
	f0 = as
cW:
	if uint32(as) <= uint32(aK) {
		dF = aL
		ag = bV
		fH = fZ
		aq = as
		fI = f0
		ar = aK
		fJ = mY
		fK = mW
		goto cF
	}
	if aL == 0 {
		f4 = as
		nh = aK
		goto cX
	}
	if c == 0 {
		goto cY
	}
	dS = b + c*(ar-bS)
	mZ = aL
	m0 = aK
cZ:
	f1 = mZ + -1
	ta = int32(*(*uint8)(unsafe.Add(a, uint32(n+576+mX+f1))))
	m1 = b + (f0+ta)*c
	if uint32(g) < 3 {
		nb = 0
		goto c0
	}
	dT = 0
c1:
	bW = m1 + dT
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	bX = dS + dT
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	*(*uint8)(unsafe.Add(a, uint32(bW))) = uint8(tc)
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(tb)
	m2 = 1
	m3 = bW + m2
	td = int32(*(*uint8)(unsafe.Add(a, uint32(m3))))
	m4 = bX + m2
	te = int32(*(*uint8)(unsafe.Add(a, uint32(m4))))
	*(*uint8)(unsafe.Add(a, uint32(m3))) = uint8(te)
	*(*uint8)(unsafe.Add(a, uint32(m4))) = uint8(td)
	m5 = 2
	m6 = bW + m5
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(m6))))
	m7 = bX + m5
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(m7))))
	*(*uint8)(unsafe.Add(a, uint32(m6))) = uint8(tg)
	*(*uint8)(unsafe.Add(a, uint32(m7))) = uint8(tf)
	m8 = 3
	m9 = bW + m8
	th = int32(*(*uint8)(unsafe.Add(a, uint32(m9))))
	na = bX + m8
	ti = int32(*(*uint8)(unsafe.Add(a, uint32(na))))
	*(*uint8)(unsafe.Add(a, uint32(m9))) = uint8(ti)
	*(*uint8)(unsafe.Add(a, uint32(na))) = uint8(th)
	f2 = dT + 4
	if i != f2 {
		dT = f2
		goto c1
	}
	if d == 0 {
		goto c2
	}
	nb = f2
c0:
	dU = nb
	nc = d
c3:
	nd = m1 + dU
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(nd))))
	ne = dS + dU
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(ne))))
	*(*uint8)(unsafe.Add(a, uint32(nd))) = uint8(tk)
	*(*uint8)(unsafe.Add(a, uint32(ne))) = uint8(tj)
	nf = nc + -1
	if nf != 0 {
		dU = dU + 1
		nc = nf
		goto c3
	}
c2:
	ng = m0 + -1
	if f1 != 0 {
		dS = dS + p
		mZ = f1
		m0 = ng
		goto cZ
	}
	f3 = ng
c4:
	f4 = f3 + 1
	nh = f3
cX:
	if bV == 0 {
		dY = nh
		goto O
	}
	dV = b + c*f4
	ni = bV
	f5 = f4
c5:
	f6 = ni + -1
	if c == 0 {
		goto Q
	}
	tl = int32(*(*uint8)(unsafe.Add(a, uint32(n+640+mV+f6))))
	nj = b + (fZ-tl)*c
	if uint32(g) < 3 {
		nt = 0
		goto c6
	}
	dW = 0
c7:
	bY = nj + dW
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	bZ = dV + dW
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(tn)
	*(*uint8)(unsafe.Add(a, uint32(bZ))) = uint8(tm)
	nk = 1
	nl = bY + nk
	to = int32(*(*uint8)(unsafe.Add(a, uint32(nl))))
	nm = bZ + nk
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(nm))))
	*(*uint8)(unsafe.Add(a, uint32(nl))) = uint8(tp)
	*(*uint8)(unsafe.Add(a, uint32(nm))) = uint8(to)
	nn = 2
	no = bY + nn
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(no))))
	np = bZ + nn
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(np))))
	*(*uint8)(unsafe.Add(a, uint32(no))) = uint8(tr)
	*(*uint8)(unsafe.Add(a, uint32(np))) = uint8(tq)
	nq = 3
	nr = bY + nq
	ts = int32(*(*uint8)(unsafe.Add(a, uint32(nr))))
	ns = bZ + nq
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(ns))))
	*(*uint8)(unsafe.Add(a, uint32(nr))) = uint8(tt)
	*(*uint8)(unsafe.Add(a, uint32(ns))) = uint8(ts)
	f7 = dW + 4
	if i != f7 {
		dW = f7
		goto c7
	}
	if d == 0 {
		goto Q
	}
	nt = f7
c6:
	dX = nt
	nu = d
c8:
	nv = nj + dX
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(nv))))
	nw = dV + dX
	tv = int32(*(*uint8)(unsafe.Add(a, uint32(nw))))
	*(*uint8)(unsafe.Add(a, uint32(nv))) = uint8(tv)
	*(*uint8)(unsafe.Add(a, uint32(nw))) = uint8(tu)
	nx = nu + -1
	if nx != 0 {
		dX = dX + 1
		nu = nx
		goto c8
	}
Q:
	if f6 != 0 {
		dV = dV + c
		ni = f6
		f5 = f5 + 1
		goto c5
	}
	dY = f5
O:
	ny = dY * c
	if c == 0 {
		goto R
	}
	if uint32(g) < 3 {
		f9 = 0
		goto c9
	}
	dZ = 0
da:
	b0 = b + ny + dZ
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	b1 = u + dZ
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	*(*uint8)(unsafe.Add(a, uint32(b0))) = uint8(tx)
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(tw)
	nz = 1
	nA = b0 + nz
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(nA))))
	nB = b1 + nz
	tz = int32(*(*uint8)(unsafe.Add(a, uint32(nB))))
	*(*uint8)(unsafe.Add(a, uint32(nA))) = uint8(tz)
	*(*uint8)(unsafe.Add(a, uint32(nB))) = uint8(ty)
	nC = 2
	nD = b0 + nC
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(nD))))
	nE = b1 + nC
	tB = int32(*(*uint8)(unsafe.Add(a, uint32(nE))))
	*(*uint8)(unsafe.Add(a, uint32(nD))) = uint8(tB)
	*(*uint8)(unsafe.Add(a, uint32(nE))) = uint8(tA)
	nF = 3
	nG = b0 + nF
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(nG))))
	nH = b1 + nF
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(nH))))
	*(*uint8)(unsafe.Add(a, uint32(nG))) = uint8(tD)
	*(*uint8)(unsafe.Add(a, uint32(nH))) = uint8(tC)
	f8 = dZ + 4
	if i != f8 {
		dZ = f8
		goto da
	}
	if d == 0 {
		goto R
	}
	f9 = f8
c9:
	d0 = b + (ny + f9)
	d1 = b + (f9 + bJ)
	nI = d
db:
	tE = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	*(*uint8)(unsafe.Add(a, uint32(d0))) = uint8(tF)
	*(*uint8)(unsafe.Add(a, uint32(d1))) = uint8(tE)
	nJ = 1
	nK = nI + -1
	if nK != 0 {
		d0 = d0 + nJ
		d1 = d1 + nJ
		nI = nK
		goto db
	}
R:
	b2 = 0
	au = dY
	goto k
h:
	fR = dL + aq
	if O != 0 {
		goto dc
	}
	aI = aH
	aJ = ag
	as = fR
	bS = 0
	goto o
cG:
	fL = 0
	dH = int32(uint32(dG) >> (uint(base.B2i32(ag == fL)) % 32))
	ms = 64
	if uint32(dH) < uint32(ms) {
		goto dd
	}
	aG = ms
de:
	mt = dG - aG
	mu = 64
	if uint32(mt) < uint32(mu) {
		goto df
	}
	mv = mu
dg:
	if ag != 0 {
		goto dh
	}
	dI = mv
di:
	if dH != 0 {
		goto dj
	}
	dL = 0
	aH = fL
	O = dI
	goto h
cH:
	mq = 64
	if uint32(dG) < uint32(mq) {
		goto dk
	}
	mr = mq
dl:
	dL = mp
	aH = dF
	O = mr
	goto h
dk:
	mr = dG
	goto dl
dd:
	aG = dH
	goto de
df:
	mv = mt
	goto dg
dh:
	dI = fL
	goto di
dj:
	mw = 0
	if dH == 1 {
		fP = mw
		fQ = mw
		goto dm
	}
	mx = 1
	my = 0
	dJ = my
	dK = b
	fM = my
dn:
	mz = n + 576
	*(*uint8)(unsafe.Add(a, uint32(mz+fM))) = uint8(dJ)
	sQ = m.T0[e].(func(*base.Module, int32, int32) int32)(m, dK+c*aq, u)
	a = m.M
	mA = -1
	mB = 31
	mC = fM + int32(uint32(sQ^mA)>>(uint(mB)%32))
	sR = dJ + 1
	*(*uint8)(unsafe.Add(a, uint32(mz+mC))) = uint8(sR)
	sS = m.T0[e].(func(*base.Module, int32, int32) int32)(m, dK+c*(aq+mx), u)
	a = m.M
	fN = mC + int32(uint32(sS^mA)>>(uint(mB)%32))
	fO = dJ + 2
	if aG&126 != fO {
		dJ = fO
		dK = dK + H
		fM = fN
		goto dn
	}
	if aG&mx == 0 {
		dL = aG
		aH = fN
		O = dI
		goto h
	}
	fP = fO
	fQ = fN
dm:
	*(*uint8)(unsafe.Add(a, uint32(n+576+fQ))) = uint8(fP)
	sT = m.T0[e].(func(*base.Module, int32, int32) int32)(m, b+(fP+aq)*c, u)
	a = m.M
	dL = aG
	aH = fQ + int32(uint32(sT^-1)>>31)
	O = dI
	goto h
dc:
	if O == 1 {
		fV = 0
		fW = ag
		goto do
	}
	dM = 0
	dN = b
	fS = ag
dp:
	mD = n + 640
	*(*uint8)(unsafe.Add(a, uint32(mD+fS))) = uint8(dM)
	sU = m.T0[e].(func(*base.Module, int32, int32) int32)(m, dN+c*ar, u)
	a = m.M
	mE = 31
	mF = int32(uint32(sU)>>(uint(mE)%32)) + fS
	sV = dM + 1
	*(*uint8)(unsafe.Add(a, uint32(mD+mF))) = uint8(sV)
	sW = m.T0[e].(func(*base.Module, int32, int32) int32)(m, dN+c*(ar+-1), u)
	a = m.M
	fT = int32(uint32(sW)>>(uint(mE)%32)) + mF
	fU = dM + 2
	if O&-2 != fU {
		dM = fU
		dN = dN + I
		fS = fT
		goto dp
	}
	if O&1 == 0 {
		aI = aH
		aJ = fT
		as = fR
		bS = O
		goto o
	}
	fV = fU
	fW = fT
do:
	*(*uint8)(unsafe.Add(a, uint32(n+640+fW))) = uint8(fV)
	sX = m.T0[e].(func(*base.Module, int32, int32) int32)(m, b+(ar-fV)*c, u)
	a = m.M
	aI = aH
	aJ = int32(uint32(sX)>>31) + fW
	as = fR
	bS = O
	goto o
cI:
	at = aI
	goto cJ
cP:
	mW = mV
	goto cQ
cR:
	mY = mX
	goto cS
cT:
	fZ = fH
	goto cU
cV:
	f0 = fI
	goto cW
cY:
	f3 = aK - aL
	goto c4
bd:
	nM = k
	goto be
bf:
	nN = ga
	goto bg
bh:
	nO = ah
	goto bi
bj:
	nP = au
	goto bk
bl:
	nQ = h
	goto bm
aK:
	nW = nV
	goto aL
ax:
	d9 = o + 1
	if uint32(P) <= uint32(d9) {
		y = f
		z = j
		A = l
		r = Q
		s = R
		B = v
		C = q
		D = w
		E = x
		F = S
		G = T
		t = U
		goto a
	}
	if j == 0 {
		goto dq
	}
	gm = d9
	gp = o
	gr = j * o
	gt = j * d9
	ea = gm
	gn = gp
	gq = gr
	gs = gt
dr:
	tY = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f+ea*j, f+gn*j)
	a = m.M
	if -1 < tY {
		goto ds
	}
	gu = gn
	eb = gq
	ec = gs
dt:
	if uint32(x) < 3 {
		ot = 0
		goto du
	}
	ed = 0
dv:
	b9 = f + ec + ed
	tZ = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	ca = f + eb + ed
	t0 = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(t0)
	*(*uint8)(unsafe.Add(a, uint32(ca))) = uint8(tZ)
	ok = 1
	ol = b9 + ok
	t1 = int32(*(*uint8)(unsafe.Add(a, uint32(ol))))
	om = ca + ok
	t2 = int32(*(*uint8)(unsafe.Add(a, uint32(om))))
	*(*uint8)(unsafe.Add(a, uint32(ol))) = uint8(t2)
	*(*uint8)(unsafe.Add(a, uint32(om))) = uint8(t1)
	on = 2
	oo = b9 + on
	t3 = int32(*(*uint8)(unsafe.Add(a, uint32(oo))))
	op = ca + on
	t4 = int32(*(*uint8)(unsafe.Add(a, uint32(op))))
	*(*uint8)(unsafe.Add(a, uint32(oo))) = uint8(t4)
	*(*uint8)(unsafe.Add(a, uint32(op))) = uint8(t3)
	oq = 3
	or = b9 + oq
	t5 = int32(*(*uint8)(unsafe.Add(a, uint32(or))))
	os = ca + oq
	t6 = int32(*(*uint8)(unsafe.Add(a, uint32(os))))
	*(*uint8)(unsafe.Add(a, uint32(or))) = uint8(t6)
	*(*uint8)(unsafe.Add(a, uint32(os))) = uint8(t5)
	gv = ed + 4
	if w != gv {
		ed = gv
		goto dv
	}
	if q == 0 {
		goto dw
	}
	ot = gv
du:
	ee = ot
	ou = q
dx:
	ov = f + ec + ee
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(ov))))
	ow = f + eb + ee
	t8 = int32(*(*uint8)(unsafe.Add(a, uint32(ow))))
	*(*uint8)(unsafe.Add(a, uint32(ov))) = uint8(t8)
	*(*uint8)(unsafe.Add(a, uint32(ow))) = uint8(t7)
	ox = ou + -1
	if ox != 0 {
		ee = ee + 1
		ou = ox
		goto dx
	}
dw:
	oy = gu + -1
	t9 = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f+gu*j, f+oy*j)
	a = m.M
	if t9 < 0 {
		gu = oy
		eb = eb - j
		ec = ec - j
		goto dt
	}
ds:
	oz = ea + 1
	if oz != P {
		gm = oz
		gp = ea
		gr = gq + j
		gt = gs + j
		ea = gm
		gn = gp
		gq = gr
		gs = gt
		goto dr
	}
	y = f
	z = j
	A = l
	r = Q
	s = R
	B = v
	C = q
	D = w
	E = x
	F = S
	G = T
	t = U
	goto a
ay:
	oh = P + (o ^ -1)
	if oh&1 == 0 {
		gi = d3
		goto dy
	}
	gh = o
dz:
	tV = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f, f)
	a = m.M
	if -1 < tV {
		goto dA
	}
	if uint32(o) < uint32(gh) {
		gh = gh + -1
		goto dz
	}
dA:
	gi = o + 2
dy:
	if oh == 1 {
		y = f
		z = j
		A = l
		r = Q
		s = R
		B = v
		C = q
		D = w
		E = x
		F = S
		G = T
		t = U
		goto a
	}
	b8 = gi
	gj = gi + -1
dB:
	if uint32(b8) <= uint32(o) {
		goto S
	}
	gk = gj
dC:
	tW = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f, f)
	a = m.M
	if -1 < tW {
		goto S
	}
	if uint32(o) < uint32(gk) {
		gk = gk + -1
		goto dC
	}
S:
	if uint32(b8) < uint32(o) {
		goto T
	}
	gl = b8
dD:
	tX = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f, f)
	a = m.M
	if -1 < tX {
		goto T
	}
	if uint32(o) < uint32(gl) {
		gl = gl + -1
		goto dD
	}
T:
	oi = 2
	oj = b8 + oi
	if oj != P {
		b8 = oj
		gj = gj + oi
		goto dB
	}
	y = f
	z = j
	A = l
	r = Q
	s = R
	B = v
	C = q
	D = w
	E = x
	F = S
	G = T
	t = U
	goto a
dq:
	oA = P + (o ^ -1)
	if oA&1 == 0 {
		oB = d9
		goto dE
	}
	ua = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f, f)
	a = m.M
	if -1 < ua {
		goto dF
	}
dG:
	ub = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f, f)
	a = m.M
	if ub < 0 {
		goto dG
	}
dF:
	oB = o + 2
dE:
	if oA == 1 {
		y = f
		z = j
		A = l
		r = Q
		s = R
		B = v
		C = q
		D = w
		E = x
		F = S
		G = T
		t = U
		goto a
	}
	oC = oB
dH:
	uc = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f, f)
	a = m.M
	if -1 < uc {
		goto dI
	}
dJ:
	ud = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f, f)
	a = m.M
	if ud < 0 {
		goto dJ
	}
dI:
	ue = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f, f)
	a = m.M
	if -1 < ue {
		goto dK
	}
dL:
	uf = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f, f)
	a = m.M
	if uf < 0 {
		goto dL
	}
dK:
	oD = oC + 2
	if oD != P {
		oC = oD
		goto dH
	}
	y = f
	z = j
	A = l
	r = Q
	s = R
	B = v
	C = q
	D = w
	E = x
	F = S
	G = T
	t = U
	goto a
	goto r
}
func Fn1614(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, d, c, g, h, i, j int32
	var k float64
	var l, e, n, o int64
	f = m.G0
	b = f - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = d + base.I32_trunc_sat_f64_u(k)
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(g) <= uint32(l2) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(h) <= uint32(l2) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+i+l2<<3)))
	if l == 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
b:
	m.G0 = b + 16
	return
a:
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn1187(m, l0, b, l2)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto b
	}
	return
}
