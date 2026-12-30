package p28

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/engine/p27"
	"math"
	"unsafe"
)

func Fn33(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var br, b, bs, bt, w, aj, ak, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, C, D, E, bE, p, bF, bG, c, al, F, bH, bI, bJ, am, bK int32
	var bL, q, f, G, an, x, ao, bM, ap, H, aq, y, ar, bN, as, at int32
	var au, u, r, bO, g, av, aw, bP, z, bQ, bR, bS, bT, bU, bV, ax int32
	var bW, bX, I, J, K, bY, ay, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, L, N, O, ca, cb, az, s, cc, cd, d, aA, P, ce, cf int32
	var cg, aB, ch, ci, cj, ck, cl, cm, cn, aC, co, cp, Q, R, S, cq int32
	var aD, aE, v, t, cr, h, aF, aG, cs, A, ct, cu, cv, cw, cx, cy int32
	var aH, cz, cA, T, U, V, cB, cC, cD, W, X, Y, cE, cF, cG, cH int32
	var cI, cJ, Z, aa, ab, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, cX, cY, ac, ad, ae, cZ, c0 int32
	var e, aI, aJ, c1, c2, aK, aL, c3, c4, c5, c6, aM, aN, c7, c8, c9 int64
	var da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp int64
	var dq, dr, ds, dt, du, aO, n, aP, aQ, dv, dw, dx, dy, dz, dA, dB int64
	var af, dC, dD, dE, dF, dG, aR, aS, dH, dI, dJ, dK, aT, aU, dL, dM int64
	var dN, aV, dO, dP, dQ, dR, dS, dT, dU, dV, dW, i, dX, dY, dZ, d0 int64
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, aW, B, ed, ee int64
	var ef, aX, eg, eh, ei, ej, aY, ek, el, em, en, eo, ep, aZ, a0, eq int64
	var er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG int64
	var eH, eI, eJ, eK, eL, a1, eM, eN, eO, a2, o, a3, a4, eP, eQ, eR int64
	var eS, eT, eU, eV, eW, eX, j, eY, eZ, e0, e1, e2, e3, e4, e5, e6 int64
	var e7, e8, e9, fa, fb, fc, fd, fe, ff, a5, a6, a7, fg, a8, fh, fi int64
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, k, fs, ft, fu, fv, fw, fx int64
	var fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, a9, ba int64
	var fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1 int64
	var f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh int64
	var gi, gj, gk, gl, gm, gn, bb, bc, gp, gq, gr, gs, gt, gu, gv, gw int64
	var gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM int64
	var gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW int64
	var bd, be, bf, gX, gY, gZ, bg, g0, bh, ag, bi, ah, l, ai, bj, bk float64
	var g1, g2, g3, g4, g5, g6, g7, bl, bm, bn, bo, g8, g9, ha, bp, bq float64
	var hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl float64
	br = m.G0
	b = br - 4160
	m.G0 = b
	if 33030144 <= uint32(b+2064) {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bs-(b+2064)) < 131073 {
		goto p
	}
	Fn935(m, b+2064)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
p:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = e
	aI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	aJ = aI & 4294967295
	w = base.I32_wrap_i64(aI)
	aj = w & -129
	if aj != 67 {
		goto D
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = c2
	ak = 0
	bu = Fn2624(m, b+1568, ak, ak)
	a = m.M
	if bu != 0 {
		goto e
	}
	bd = base.F64_convert_i32_u(l2)
	if (base.I32_wrap_i64(aJ)|128)&255 == 195 {
		be = bd
		goto q
	}
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aK
	aL = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = aL
	c3 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aK
	Fn1158(m, b+2048, b+176, b+160)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bf = bd
E:
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aM
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aM
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c8
	Fn1199(m, b+2032, b+144, b+128)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = da
	Fn2643(m, b+2016, b+112, 88000, 1130120)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, _consts[1]))
	bz = *(*int32)(unsafe.Add(a, uint32(by+base.I32_trunc_sat_f64_u(bf))))
	db = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dg
	Fn27(m, l6, bz, b+96, b+80, b+64)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if bB == 0 {
		goto F
	}
	dh = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dk
	Fn1562(m, b+2000, b+48, 4488, b+32, 1130192, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bD == 0 {
		goto G
	}
	dl = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = do
	C = b + 16
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if D < 6 {
		goto r
	}
	if D&2147483519 == 67 {
		goto r
	}
	gX = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.B2i32(D != 7)|base.B2i32(base.I32_trunc_sat_f64_u(gX) != 0) != 0 {
		E = C
		goto H
	}
r:
	E = b
H:
	dp = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dq
b:
	m.G0 = b + 4160
	return
a:
	return
I:
	Fn2532(m, 42, 67560)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn2532(m, 42, 67560)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if base.F64_eq(bg, float64(0)) != 0 {
		goto f
	}
	if aJ != 7 {
		goto K
	}
	g0 = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(g0) == 0 {
		goto f
	}
K:
	dA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dB
	Fn2643(m, b+2048, b+1552, 68240, 1130264)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	f = q + l2
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	bh = base.F64_convert_i32_u(G)
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 37
	af = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = af
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dC
	an = q + G
	ag = *(*float64)(unsafe.Add(a, uint32(an)+2520))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(an)+2528)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.I64_extend_i32_u(x)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ag
	bi = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	if af != 1 {
		goto L
	}
	if x != 1 {
		goto g
	}
	if base.F64_eq(bi, ag) != 0 {
		goto h
	}
g:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	H = ap
	ah = base.F64_convert_i32_u(ap)
M:
	l = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = ah
	aR = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aR
	aq = q + H
	ai = *(*float64)(unsafe.Add(a, uint32(aq)+248))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.I64_extend_i32_u(y)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ai
	bj = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if aS != 1 {
		goto N
	}
	if y != 1 {
		goto i
	}
	if base.F64_eq(bj, ai) != 0 {
		goto j
	}
i:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	at = as
	bk = base.F64_convert_i32_u(as)
O:
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = bk
	aT = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aT
	au = q + at
	g1 = *(*float64)(unsafe.Add(a, uint32(au)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = g1
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(au)+352)))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aU
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aU
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dN
	u = b + 1056
	r = b + 1040
	bO = m.G0
	g = bO - 32
	m.G0 = g
	aV = *(*int64)(unsafe.Add(a, uint32(u)+8))
	if aV != 1 {
		goto P
	}
	dO = *(*int64)(unsafe.Add(a, uint32(r)+8))
	g2 = *(*float64)(unsafe.Add(a, uint32(u)))
	g3 = *(*float64)(unsafe.Add(a, uint32(r)))
	z = base.B2i32(dO == 1) & base.F64_eq(g2, g3)
k:
	m.G0 = g + 32
	if z == 0 {
		goto Q
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	dT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dU
	Fn113(m, b+4144, bQ, b+1024)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = dW
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[4]))
	bU = Fn2512(m, bS, 6)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = bU + bV
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(ax))) = bT + 359
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = i
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d4
	Fn33(m, b+2016, b+1008, l2, b+992, b+976, b+960, b+944, b+928)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bX == 0 {
		goto R
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d8
	I = b + 912
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J < 6 {
		goto t
	}
	if J&2147483519 == 67 {
		goto t
	}
	g6 = *(*float64)(unsafe.Add(a, uint32(I)))
	if base.B2i32(J != 7)|base.B2i32(base.I32_trunc_sat_f64_u(g6) != 0) != 0 {
		K = I
		goto S
	}
t:
	K = b + 896
S:
	d9 = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ea
	goto b
T:
	dt = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = du
	p = b + 1856
	bF = 0
	bG = m.G0
	c = bG - 48
	m.G0 = c
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	gY = *(*float64)(unsafe.Add(a, uint32(b+1600)))
	F = al + base.I32_trunc_sat_f64_u(gY)
	bH = *(*int32)(unsafe.Add(a, uint32(F)))
	if bH == bF {
		goto U
	}
	bI = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if bI != 0 {
		goto V
	}
U:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aO
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aO
c:
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aQ
	dv = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dv
	am = base.I32_wrap_i64(aQ)
	if am == 33 {
		goto W
	}
	if am != 6 {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(p))) = 4665034322607079424
u:
	m.G0 = c + 48
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dz
	bK = Fn2624(m, b+1584, 7576, 6)
	a = m.M
	bg = base.F64_convert_i32_s(bK)
	goto s
F:
	Fn2532(m, 42, 67560)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bg = base.F64_convert_i32_u(base.B2i32(2 < uint32(w&-5)) & base.B2i32(aj != 67))
	goto s
Y:
	if w == 33 {
		goto T
	}
	goto e
q:
	c5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = c6
	bf = be
	goto E
D:
	switch w + -1 {
	case 0, 3:
	case 1, 2:
		goto e
	default:
		goto Y
	}
	be = base.F64_convert_i32_u(l2)
	goto q
G:
	dr = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ds
	goto b
V:
	bJ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	n = *(*int64)(unsafe.Add(a, uint32(al+bJ)))
	if n == 0 {
		aP = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = aP
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = aP
		goto c
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
		goto c
	}
	if n&4398046511104 != 0 {
		Fn2513(m, c+32, n)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto c
X:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(p))) = 4665051914793123840
	goto u
W:
	dw = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dx
	Fn1314(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 195
	gZ = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gZ))
	goto u
h:
	ge = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = gf
	Fn2643(m, b+2016, b+1504, 68448, 1130336)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gj
	Fn2643(m, b+1968, b+1488, 68296, 1130408)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	gk = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = gl
	Fn2643(m, b+1936, b+1472, 67544, 1130480)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gn
	Fn2643(m, b+1920, b+1456, 88000, 1130552)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bb
	bc = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bc
	cP = *(*int32)(unsafe.Add(a, uint32(f)))
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = gw
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bc
	gx = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gy
	Fn778(m, b+4144, cP, b+1440, b+1424, b+1408, b+1392, b+1376, b+1360)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(l7))) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = gC
	Fn2643(m, b+4144, b+1344, 67544, 1118384)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gE
	Fn2643(m, b+4128, b+1328, 68440, 1118456)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gG
	cT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if cT != 0 {
		goto v
	}
	hk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if base.I32_trunc_sat_f64_u(hk) != 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 0
v:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if cU == 0 {
		goto J
	}
	gH = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gK
	Fn1562(m, b+4112, b+1312, 68440, b+1296, 1118528, 1)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if cW == 0 {
		goto I
	}
	gL = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gO
	Fn1562(m, b+4144, b+1280, 4488, b+1264, 1130624, 1)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cY == 0 {
		goto Z
	}
	gP = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gS
	ac = b + 1248
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if ad < 6 {
		goto w
	}
	if ad&2147483519 == 67 {
		goto w
	}
	hl = *(*float64)(unsafe.Add(a, uint32(ac)))
	if base.B2i32(ad != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hl) != 0) != 0 {
		ae = ac
		goto aa
	}
w:
	ae = b + 1232
aa:
	gT = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gU
	goto b
j:
	fQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fT
	Fn2643(m, b+2000, b+1184, 88000, 1130696)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(f)))
	fU = *(*int64)(unsafe.Add(a, uint32(l6)))
	fV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fU
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fZ
	Fn779(m, b+4144, cF, b+1168, b+1152, b+1136)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = f1
	cH = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if cH == 0 {
		goto ab
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = f5
	Fn1562(m, b+1968, b+1120, 4488, b+1104, 1130768, 1)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cJ == 0 {
		goto ac
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = f9
	Z = b + 1088
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if aa < 6 {
		goto x
	}
	if aa&2147483519 == 67 {
		goto x
	}
	hj = *(*float64)(unsafe.Add(a, uint32(Z)))
	if base.B2i32(aa != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hj) != 0) != 0 {
		ab = Z
		goto ad
	}
x:
	ab = b + 1072
ad:
	ga = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gb
	goto b
f:
	cD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cD == 0 {
		goto ae
	}
	a9 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = a9
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a9
	fM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fN
	W = b + 208
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if X < 6 {
		goto y
	}
	if X&2147483519 == 67 {
		goto y
	}
	hi = *(*float64)(unsafe.Add(a, uint32(W)))
	if base.B2i32(X != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hi) != 0) != 0 {
		Y = W
		goto af
	}
y:
	Y = b + 192
af:
	fO = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fP
	goto b
L:
	ao = base.I32_wrap_i64(af)
	if ao&-129 != 67 {
		goto ag
	}
	if x&127 == 67 {
		goto ah
	}
ag:
	if ao != x {
		H = G
		ah = bh
		goto M
	}
	if base.I32_trunc_sat_f64_u(bi) != base.I32_trunc_sat_f64_u(ag) {
		goto g
	}
	goto h
ah:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dG
	bM = Fn2625(m, b+1536, b+1520)
	a = m.M
	if bM != 0 {
		goto h
	}
	goto g
N:
	ar = base.I32_wrap_i64(aS)
	if ar&-129 != 67 {
		goto ai
	}
	if y&127 == 67 {
		goto aj
	}
ai:
	if ar != y {
		at = H
		bk = ah
		goto O
	}
	if base.I32_trunc_sat_f64_u(bj) != base.I32_trunc_sat_f64_u(ai) {
		goto i
	}
	goto j
aj:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dK
	bN = Fn2625(m, b+1216, b+1200)
	a = m.M
	if bN != 0 {
		goto j
	}
	goto i
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = l
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	ay = q + bY
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(ay)+944)))
	g7 = *(*float64)(unsafe.Add(a, uint32(ay)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = g7
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = B
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ef
	Fn1713(m, b+1776, b+880, b+864, b+848)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	if 1 < uint64(aX+-1) {
		goto ak
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	bm = float64(0)
	if base.F64_gt(bl, bm)|base.F64_lt(bl, bm) != 1 {
		goto l
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = l
	em = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ep
	Fn2643(m, b+1952, b+784, 88000, 1130840)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aZ
	a0 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = a0
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	eq = *(*int64)(unsafe.Add(a, uint32(l6)))
	er = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	es = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eq
	et = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	ev = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eu
	Fn26(m, b+4144, b5, b+768, b+752, b+736, b+720)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = ex
	b7 = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if b7 == 0 {
		goto al
	}
	ey = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eB
	Fn1562(m, b+1936, b+704, 4488, b+688, 1130912, 1)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b9 == 0 {
		goto am
	}
	eC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eF
	L = b + 672
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if N < 6 {
		goto z
	}
	if N&2147483519 == 67 {
		goto z
	}
	g8 = *(*float64)(unsafe.Add(a, uint32(L)))
	if base.B2i32(N != 7)|base.B2i32(base.I32_trunc_sat_f64_u(g8) != 0) != 0 {
		O = L
		goto an
	}
z:
	O = b + 656
an:
	eG = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eH
	goto b
P:
	av = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aw = base.I32_wrap_i64(aV)
	if aw&-129 != 67 {
		goto ao
	}
	if av&-129 == 67 {
		dP = *(*int64)(unsafe.Add(a, uint32(u)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = dP
		dQ = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = dQ
		dR = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(g))) = dR
		dS = *(*int64)(unsafe.Add(a, uint32(r)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = dS
		bP = Fn2625(m, g+16, g)
		a = m.M
		z = bP
		goto k
	}
ao:
	if aw != av {
		z = 0
		goto k
	}
	g4 = *(*float64)(unsafe.Add(a, uint32(u)))
	g5 = *(*float64)(unsafe.Add(a, uint32(r)))
	z = base.B2i32(base.I32_trunc_sat_f64_u(g4) == base.I32_trunc_sat_f64_u(g5))
	goto k
R:
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ec
	goto b
n:
	eK = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eL
	Fn2643(m, b+4144, b+640, 31232, 1130984)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = a1
	eM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = eM
	az = base.I32_wrap_i64(a1)
	if az != 33 {
		goto ap
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eO
	s = b + 1712
	cc = 0
	cd = m.G0
	d = cd - 48
	m.G0 = d
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	g9 = *(*float64)(unsafe.Add(a, uint32(b+624)))
	P = aA + base.I32_trunc_sat_f64_u(g9)
	ce = *(*int32)(unsafe.Add(a, uint32(P)))
	if ce == cc {
		goto aq
	}
	cf = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if cf != 0 {
		goto ar
	}
aq:
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = a2
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = a2
d:
	a4 = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a4
	eP = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = eP
	aB = base.I32_wrap_i64(a4)
	if aB == 33 {
		goto as
	}
	if aB != 6 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(s))) = 4665034322607079424
A:
	m.G0 = d + 48
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eT
	ch = Fn2624(m, b+608, 7560, 8)
	a = m.M
	bq = base.F64_convert_i32_s(ch)
au:
	if base.F64_eq(bq, float64(0)) != 0 {
		goto av
	}
	eU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = l
	ci = *(*int32)(unsafe.Add(a, uint32(f)))
	eW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eX
	Fn325(m, b+1968, ci, b+352)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[4]))
	cm = Fn2512(m, ck, 6)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = cm + cn
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(aC))) = cl + 359
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = j
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	e1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e0
	e4 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e5
	Fn33(m, b+1952, b+336, l2, b+320, b+304, b+288, b+272, b+256)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cp == 0 {
		goto aw
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e9
	Q = b + 240
	R = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if R < 6 {
		goto B
	}
	if R&2147483519 == 67 {
		goto B
	}
	hb = *(*float64)(unsafe.Add(a, uint32(Q)))
	if base.B2i32(R != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hb) != 0) != 0 {
		S = Q
		goto ax
	}
B:
	S = b + 224
ax:
	fa = *(*int64)(unsafe.Add(a, uint32(S)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fb
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = l
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	ei = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ej
	Fn372(m, b+1744, b1, b+816)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	if 1 < uint64(aY+-1) {
		goto ay
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	bo = float64(0)
	if base.F64_gt(bn, bo)|base.F64_lt(bn, bo) == 1 {
		goto m
	}
	goto n
ak:
	if aX == 0 {
		goto l
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eh
	b0 = Fn2518(m, b+832)
	a = m.M
	if b0 != 0 {
		goto m
	}
	goto l
ay:
	if aY == 0 {
		goto n
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = el
	b3 = Fn2518(m, b+800)
	a = m.M
	if b3 == 0 {
		goto n
	}
	goto m
al:
	Fn2532(m, 42, 67560)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	eI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eJ
	goto b
ap:
	if az == 6 {
		goto az
	}
	bp = float64(0)
aA:
	bq = bp
	goto au
ar:
	cg = *(*int32)(unsafe.Add(a, uint32(P)+4))
	o = *(*int64)(unsafe.Add(a, uint32(aA+cg)))
	if o == 0 {
		a3 = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = a3
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = a3
		goto d
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = o
		goto d
	}
	if o&4398046511104 != 0 {
		Fn2513(m, d+32, o)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto d
at:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(s))) = 4665051914793123840
	goto A
as:
	eQ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eR
	Fn1314(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 195
	ha = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ha))
	goto A
az:
	bp = float64(1)
	goto aA
av:
	fe = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ff
	Fn2643(m, b+4144, b+592, 68240, 1131056)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = a6
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(aD)
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 37
	aE = q + aD
	hc = *(*float64)(unsafe.Add(a, uint32(aE)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = hc
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(aE)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a7
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fg
	v = b + 576
	t = b + 560
	cr = m.G0
	h = cr - 32
	m.G0 = h
	a8 = *(*int64)(unsafe.Add(a, uint32(v)+8))
	if a8 != 1 {
		goto aB
	}
	fh = *(*int64)(unsafe.Add(a, uint32(t)+8))
	hd = *(*float64)(unsafe.Add(a, uint32(v)))
	he = *(*float64)(unsafe.Add(a, uint32(t)))
	A = base.B2i32(fh == 1) & base.F64_eq(hd, he)
o:
	m.G0 = h + 32
	if A == 0 {
		goto aC
	}
	fm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = l
	ct = *(*int32)(unsafe.Add(a, uint32(f)))
	fo = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fr
	Fn29(m, b+1952, ct, b+544, b+528)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = 0
	cw = *(*int32)(unsafe.Add(a, _consts[4]))
	cx = Fn2512(m, cv, 6)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, _consts[1]))
	aH = cx + cy
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(aH))) = cw + 359
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = k
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	fv = *(*int64)(unsafe.Add(a, uint32(l5)))
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fu
	fy = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fz
	Fn33(m, b+1936, b+512, l2, b+496, b+480, b+464, b+448, b+432)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cA == 0 {
		goto aD
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fD
	T = b + 416
	U = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if U < 6 {
		goto C
	}
	if U&2147483519 == 67 {
		goto C
	}
	hh = *(*float64)(unsafe.Add(a, uint32(T)))
	if base.B2i32(U != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hh) != 0) != 0 {
		V = T
		goto aE
	}
C:
	V = b + 400
aE:
	fE = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fF
	goto b
aw:
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fd
	goto b
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = l
	cB = *(*int32)(unsafe.Add(a, uint32(f)))
	fI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fL
	Fn326(m, b+4144, cB, b+384, b+368)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto f
aB:
	aF = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aG = base.I32_wrap_i64(a8)
	if aG&-129 != 67 {
		goto aF
	}
	if aF&-129 == 67 {
		fi = *(*int64)(unsafe.Add(a, uint32(v)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = fi
		fj = *(*int64)(unsafe.Add(a, uint32(v)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = fj
		fk = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(h))) = fk
		fl = *(*int64)(unsafe.Add(a, uint32(t)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = fl
		cs = Fn2625(m, h+16, h)
		a = m.M
		A = cs
		goto o
	}
aF:
	if aG != aF {
		A = 0
		goto o
	}
	hf = *(*float64)(unsafe.Add(a, uint32(v)))
	hg = *(*float64)(unsafe.Add(a, uint32(t)))
	A = base.B2i32(base.I32_trunc_sat_f64_u(hf) == base.I32_trunc_sat_f64_u(hg))
	goto o
aD:
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fH
	goto b
ae:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
ab:
	Fn2532(m, 42, 67560)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	gc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gd
	goto b
Z:
	gV = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gW
	goto b
}
func Fn35(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var bR, b, bS, bT, n, aw, ax, bU, r, bV, bW, c, ay, J, bX, bY int32
	var bZ, az, b0, b1, s, f, K, aA, C, aB, b2, aC, L, aD, D, aE int32
	var b3, aF, aG, aH, x, t, b4, g, aI, aJ, b5, E, b6, b7, b8, b9 int32
	var ca, cb, aK, cc, cd, N, O, P, aL, aM, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, Q, R, S, cn, aN, u, co, cp, d, aO, T, cq, cr int32
	var cs, aP, ct, cu, cv, cw, cx, cy, cz, aQ, cA, cB, U, V, W, cC int32
	var aR, aS, y, v, cD, h, aT, aU, cE, F, cF, cG, cH, cI, cJ, cK int32
	var aV, cL, cM, X, Y, Z, cN, cO, cP, aa, ab, ac, cQ, z, w, cR int32
	var i, aW, aX, cS, G, cT, ad, cU, cV, cW, cX, ae, af, ag, cY, cZ int32
	var c0, ah, c1, c2, c3, c4, ai, aj, ak, c5, c6, c7, c8, c9, da, al int32
	var am, an int32
	var e, aY, db, dc, dd, de, aZ, o, a0, a1, df, dg, dh, di, dj, dk int64
	var dl, a2, ao, dm, dn, do, dp, dq, a3, a4, dr, ds, dt, du, a5, dv int64
	var dw, dx, a6, dy, dz, dA, dB, dC, dD, dE, dF, dG, j, dH, dI, dJ int64
	var dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ int64
	var d0, a7, a8, H, d1, d2, d3, a9, d4, d5, d6, d7, ba, d8, d9, ea int64
	var eb, ec, ed, bb, ee, ef, bc, bd, eg, eh, ei, ej, ek, el, em, en int64
	var eo, ep, eq, er, es, et, eu, ev, ew, ex, be, ey, ez, eA, bf, p int64
	var bg, bh, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, k int64
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3 int64
	var e4, e5, e6, e7, e8, e9, bi, bj, bk, bl, fa, bm, fb, fc, fd, fe int64
	var ff, fg, fh, fi, fj, fk, fl, fm, fn, l, fo, fp, fq, fr, fs, ft int64
	var fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ int64
	var fK, fL, bn, bo, fM, fN, fO, fP, fQ, fR, bp, bq, fS, fT, br, fU int64
	var fV, fW, fX, fY, fZ, f0, bs, bt, f1, f2, ap, f3, f4, f5, f6, f7 int64
	var f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn int64
	var gp, gq, bu, bv, gr, gs, aq, gt, gu, gv, gw, gx, gy, gz, gA, gB int64
	var gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, A, gQ int64
	var gR, I, gS, gT, gU, bw, bx, gV, gW, gX, gY, by, bz, gZ, g0, g1 int64
	var g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg int64
	var hh, hi, bA, hj, q, bB, ar, bC, as, at, bD, bE, hk, hl, hm, hn float64
	var ho, hp, hq, bF, bG, bH, bI, bJ, bK, hr, hs, ht, bL, au, hu, hv float64
	var hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, bM, bN, hG, hH, bO, bP float64
	var hI, B, bQ, av, hJ, hK float64
	bR = m.G0
	b = bR - 4224
	m.G0 = b
	if 33030144 <= uint32(b+2160) {
		goto v
	}
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bS-(b+2160)) < 131073 {
		goto v
	}
	Fn935(m, b+2160)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
v:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = e
	aY = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	n = base.I32_wrap_i64(aY)
	aw = n & -129
	if aw != 67 {
		goto L
	}
	db = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dc
	ax = 0
	bU = Fn2624(m, b+1664, ax, ax)
	a = m.M
	if bU != 0 {
		goto e
	}
M:
	gM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gP
	Fn1711(m, b+4208, b+192, b+176)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	A = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B
	if 1 < uint64(A+-1) {
		goto N
	}
	bQ = float64(0)
	if base.F64_gt(B, bQ)|base.F64_lt(B, bQ) != 1 {
		goto f
	}
	I = A
	av = B
w:
	*(*float64)(unsafe.Add(a, uint32(l5))) = av
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = I
	gS = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gU
	if uint32(n) < 6 {
		goto g
	}
	hJ = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.B2i32(n == 7)&base.B2i32(base.I32_trunc_sat_f64_u(hJ) == 0) != 0 {
		goto g
	}
	if n|128 == 195 {
		goto g
	}
	bw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bw
	bx = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bx
	gV = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bw
	Fn1158(m, b+2112, b+144, b+128)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
O:
	by = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = by
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = by
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g0
	Fn1199(m, b+2096, b+112, b+96)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g8
	Fn31(m, b+2080, l2, b+80, b+64, b+48, b+32)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if da == 0 {
		goto P
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hc
	al = b + 16
	am = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if am < 6 {
		goto x
	}
	if am&2147483519 == 67 {
		goto x
	}
	hK = *(*float64)(unsafe.Add(a, uint32(al)))
	if base.B2i32(am != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hK) != 0) != 0 {
		an = al
		goto Q
	}
x:
	an = b
Q:
	hd = *(*int64)(unsafe.Add(a, uint32(an)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = he
b:
	m.G0 = b + 4224
	return
a:
	return
y:
	if base.F64_eq(bA, float64(0)) != 0 {
		goto h
	}
	if aY&4294967295 != 7 {
		goto R
	}
	hj = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.I32_trunc_sat_f64_u(hj) == 0 {
		goto h
	}
R:
	dk = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dl
	Fn2643(m, b+2144, b+1648, 68240, 1131488)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	q = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = q
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	f = s + l2
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	bB = base.F64_convert_i32_u(K)
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = bB
	a2 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = a2
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ao
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = dm
	aA = s + K
	ar = *(*float64)(unsafe.Add(a, uint32(aA)+2520))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+2528)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = base.I64_extend_i32_u(C)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ar
	bC = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if ao != 1 {
		goto S
	}
	if C != 1 {
		goto i
	}
	if base.F64_eq(bC, ar) != 0 {
		goto j
	}
i:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	L = aC
	as = base.F64_convert_i32_u(aC)
T:
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = as
	a3 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = a3
	aD = s + L
	at = *(*float64)(unsafe.Add(a, uint32(aD)+248))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = base.I64_extend_i32_u(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = at
	bD = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if a4 != 1 {
		goto U
	}
	if D != 1 {
		goto k
	}
	if base.F64_eq(bD, at) != 0 {
		goto l
	}
k:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	aG = aF
	bE = base.F64_convert_i32_u(aF)
V:
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 37
	aH = s + aG
	hk = *(*float64)(unsafe.Add(a, uint32(aH)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = hk
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(aH)+352)))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = a5
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = a5
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dx
	x = b + 1184
	t = b + 1168
	b4 = m.G0
	g = b4 - 32
	m.G0 = g
	a6 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	if a6 != 1 {
		goto W
	}
	dy = *(*int64)(unsafe.Add(a, uint32(t)+8))
	hl = *(*float64)(unsafe.Add(a, uint32(x)))
	hm = *(*float64)(unsafe.Add(a, uint32(t)))
	E = base.B2i32(dy == 1) & base.F64_eq(hl, hm)
m:
	m.G0 = g + 32
	if E == 0 {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = q
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	dD = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dE
	Fn113(m, b+4208, b6, b+1152)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(l8))) = dG
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[4]))
	ca = Fn2512(m, b8, 6)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, _consts[1]))
	aK = ca + cb
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(aK))) = b9 + 361
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = j
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dS
	Fn35(m, b+2112, b+1136, l2, b+1120, b+1104, b+1088, b+1072, b+1056, b+1040, b+1024)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cd == 0 {
		goto Y
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dW
	N = b + 1008
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if O < 6 {
		goto z
	}
	if O&2147483519 == 67 {
		goto z
	}
	hp = *(*float64)(unsafe.Add(a, uint32(N)))
	if base.B2i32(O != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hp) != 0) != 0 {
		P = N
		goto Z
	}
z:
	P = b + 992
Z:
	dX = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dY
	goto b
aa:
	dd = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = de
	r = b + 1952
	bV = 0
	bW = m.G0
	c = bW - 48
	m.G0 = c
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	hh = *(*float64)(unsafe.Add(a, uint32(b+1696)))
	J = ay + base.I32_trunc_sat_f64_u(hh)
	bX = *(*int32)(unsafe.Add(a, uint32(J)))
	if bX == bV {
		goto ab
	}
	bY = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if bY != 0 {
		goto ac
	}
ab:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aZ
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aZ
c:
	a1 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a1
	df = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = df
	az = base.I32_wrap_i64(a1)
	if az == 33 {
		goto ad
	}
	if az != 6 {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(r))) = 4665034322607079424
A:
	m.G0 = c + 48
	di = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dj
	b0 = Fn2624(m, b+1680, 7576, 6)
	a = m.M
	bA = base.F64_convert_i32_s(b0)
	goto y
e:
	bA = base.F64_convert_i32_u(base.B2i32(2 < uint32(n&-5)) & base.B2i32(aw != 67))
	goto y
L:
	switch n + -1 {
	case 0, 3:
		goto M
	case 1, 2:
		goto e
	default:
	}
	if n == 33 {
		goto aa
	}
	goto e
ac:
	bZ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	o = *(*int64)(unsafe.Add(a, uint32(ay+bZ)))
	if o == 0 {
		a0 = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = a0
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = a0
		goto c
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = o
		goto c
	}
	if o&4398046511104 != 0 {
		Fn2513(m, c+32, o)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto c
ae:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(r))) = 4665051914793123840
	goto A
ad:
	dg = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dh
	Fn1314(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 195
	hi = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(hi))
	goto A
j:
	gm = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gn
	Fn2643(m, b+2128, b+1600, 68296, 1131560)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+2136))
	if cZ != 7 {
		goto af
	}
	hH = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	if base.I32_trunc_sat_f64_u(hH) == 0 {
		ah = l7
		goto ag
	}
af:
	gp = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = gq
	Fn2643(m, b+2096, b+1584, 68296, 1131632)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	ah = b + 2096
ag:
	bu = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bv
	gr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bu
	Fn1711(m, b+4208, b+1568, b+1552)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = aq
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = gt
	if 1 < uint64(aq+-1) {
		goto ah
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	bP = float64(0)
	if base.F64_gt(bO, bP)|base.F64_lt(bO, bP) != 1 {
		goto n
	}
B:
	gw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gD
	Fn116(m, b+2080, l2, b+1520, b+1504, b+1488, b+1472)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c4 == 0 {
		goto ai
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gH
	ai = b + 1456
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if aj < 6 {
		goto C
	}
	if aj&2147483519 == 67 {
		goto C
	}
	hI = *(*float64)(unsafe.Add(a, uint32(ai)))
	if base.B2i32(aj != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hI) != 0) != 0 {
		ak = ai
		goto aj
	}
C:
	ak = b + 1440
aj:
	gI = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gJ
	goto b
l:
	fQ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fR
	Fn2643(m, b+2128, b+1392, 68296, 1131704)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	bp = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bp
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bp
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fT
	z = b + 1376
	w = b + 1360
	cR = m.G0
	i = cR - 32
	m.G0 = i
	br = *(*int64)(unsafe.Add(a, uint32(z)+8))
	if br != 1 {
		goto ak
	}
	fU = *(*int64)(unsafe.Add(a, uint32(w)+8))
	hC = *(*float64)(unsafe.Add(a, uint32(z)))
	hD = *(*float64)(unsafe.Add(a, uint32(w)))
	G = base.B2i32(fU == 1) & base.F64_eq(hC, hD)
o:
	m.G0 = i + 32
	if G != 0 {
		ad = l7
		goto al
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = f0
	Fn2643(m, b+2096, b+1344, 68296, 1131776)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	ad = b + 2096
al:
	bs = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bt
	f1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bs
	Fn1711(m, b+4208, b+1328, b+1312)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ap
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = f3
	if 1 < uint64(ap+-1) {
		goto am
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	bN = float64(0)
	if base.F64_gt(bM, bN)|base.F64_lt(bM, bN) != 1 {
		goto p
	}
D:
	f6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gd
	Fn117(m, b+2080, l2, b+1280, b+1264, b+1248, b+1232)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cX == 0 {
		goto an
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gh
	ae = b + 1216
	af = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if af < 6 {
		goto E
	}
	if af&2147483519 == 67 {
		goto E
	}
	hG = *(*float64)(unsafe.Add(a, uint32(ae)))
	if base.B2i32(af != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hG) != 0) != 0 {
		ag = ae
		goto ao
	}
E:
	ag = b + 1200
ao:
	gi = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gj
	goto b
h:
	cP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cP == 0 {
		goto ap
	}
	bn = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bn
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bn
	fM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fN
	aa = b + 224
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if ab < 6 {
		goto F
	}
	if ab&2147483519 == 67 {
		goto F
	}
	hB = *(*float64)(unsafe.Add(a, uint32(aa)))
	if base.B2i32(ab != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hB) != 0) != 0 {
		ac = aa
		goto aq
	}
F:
	ac = b + 208
aq:
	fO = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fP
	goto b
S:
	aB = base.I32_wrap_i64(ao)
	if aB&-129 != 67 {
		goto ar
	}
	if C&127 == 67 {
		goto as
	}
ar:
	if aB != C {
		L = K
		as = bB
		goto T
	}
	if base.I32_trunc_sat_f64_u(bC) != base.I32_trunc_sat_f64_u(ar) {
		goto i
	}
	goto j
as:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dq
	b2 = Fn2625(m, b+1632, b+1616)
	a = m.M
	if b2 != 0 {
		goto j
	}
	goto i
U:
	aE = base.I32_wrap_i64(a4)
	if aE&-129 != 67 {
		goto at
	}
	if D&127 == 67 {
		goto au
	}
at:
	if aE != D {
		aG = L
		bE = as
		goto V
	}
	if base.I32_trunc_sat_f64_u(bD) != base.I32_trunc_sat_f64_u(at) {
		goto k
	}
	goto l
au:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = du
	b3 = Fn2625(m, b+1424, b+1408)
	a = m.M
	if b3 != 0 {
		goto l
	}
	goto k
X:
	a7 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = a7
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = a7
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(aL)
	aM = s + aL
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(aM)+944)))
	hq = *(*float64)(unsafe.Add(a, uint32(aM)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = hq
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = H
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d3
	Fn1713(m, b+1872, b+976, b+960, b+944)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	if 1 < uint64(a9+-1) {
		goto av
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	bG = float64(0)
	if base.F64_gt(bF, bG)|base.F64_lt(bF, bG) != 1 {
		goto q
	}
r:
	ea = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ed
	Fn1711(m, b+2096, b+880, b+864)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	if 1 < uint64(bb+-1) {
		goto aw
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	bK = float64(0)
	if base.F64_gt(bJ, bK)|base.F64_lt(bJ, bK) != 1 {
		goto s
	}
G:
	bc = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bc
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bd
	eg = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	eh = *(*int64)(unsafe.Add(a, uint32(l6)))
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eg
	ek = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bd
	Fn32(m, b+2080, l2, b+832, b+816, b+800, b+784, b+768)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cm == 0 {
		goto ax
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = er
	Q = b + 752
	R = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if R < 6 {
		goto H
	}
	if R&2147483519 == 67 {
		goto H
	}
	hr = *(*float64)(unsafe.Add(a, uint32(Q)))
	if base.B2i32(R != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hr) != 0) != 0 {
		S = Q
		goto ay
	}
H:
	S = b + 736
ay:
	es = *(*int64)(unsafe.Add(a, uint32(S)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = es
	et = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = et
	goto b
W:
	aI = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aJ = base.I32_wrap_i64(a6)
	if aJ&-129 != 67 {
		goto az
	}
	if aI&-129 == 67 {
		dz = *(*int64)(unsafe.Add(a, uint32(x)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = dz
		dA = *(*int64)(unsafe.Add(a, uint32(x)))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = dA
		dB = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(g))) = dB
		dC = *(*int64)(unsafe.Add(a, uint32(t)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = dC
		b5 = Fn2625(m, g+16, g)
		a = m.M
		E = b5
		goto m
	}
az:
	if aJ != aI {
		E = 0
		goto m
	}
	hn = *(*float64)(unsafe.Add(a, uint32(x)))
	ho = *(*float64)(unsafe.Add(a, uint32(t)))
	E = base.B2i32(base.I32_trunc_sat_f64_u(hn) == base.I32_trunc_sat_f64_u(ho))
	goto m
Y:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d0
	goto b
t:
	ew = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ex
	Fn2643(m, b+4208, b+720, 31232, 1131848)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = be
	ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = ey
	aN = base.I32_wrap_i64(be)
	if aN != 33 {
		goto aA
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eA
	u = b + 1808
	co = 0
	cp = m.G0
	d = cp - 48
	m.G0 = d
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	hs = *(*float64)(unsafe.Add(a, uint32(b+704)))
	T = aO + base.I32_trunc_sat_f64_u(hs)
	cq = *(*int32)(unsafe.Add(a, uint32(T)))
	if cq == co {
		goto aB
	}
	cr = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if cr != 0 {
		goto aC
	}
aB:
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bf
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bf
d:
	bh = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bh
	eB = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = eB
	aP = base.I32_wrap_i64(bh)
	if aP == 33 {
		goto aD
	}
	if aP != 6 {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(u))) = 4665034322607079424
I:
	m.G0 = d + 48
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eF
	ct = Fn2624(m, b+688, 7560, 8)
	a = m.M
	au = base.F64_convert_i32_s(ct)
aF:
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = au
	if base.F64_eq(au, float64(0)) != 0 {
		goto aG
	}
	eG = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = eL
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	eM = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eN
	Fn325(m, b+2048, cu, b+400)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[4]))
	cy = Fn2512(m, cw, 6)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = cy + cz
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cx + 361
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = k
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eZ
	Fn35(m, b+2016, b+384, l2, b+368, b+352, b+336, b+320, b+304, b+288, b+272)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cB == 0 {
		goto aH
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e3
	U = b + 256
	V = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if V < 6 {
		goto J
	}
	if V&2147483519 == 67 {
		goto J
	}
	hu = *(*float64)(unsafe.Add(a, uint32(U)))
	if base.B2i32(V != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hu) != 0) != 0 {
		W = U
		goto aI
	}
J:
	W = b + 240
aI:
	e4 = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e5
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = q
	cg = *(*int32)(unsafe.Add(a, uint32(f)))
	d6 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d7
	Fn372(m, b+1840, cg, b+912)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if 1 < uint64(ba+-1) {
		goto aJ
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	bI = float64(0)
	if base.F64_gt(bH, bI)|base.F64_lt(bH, bI) == 1 {
		goto r
	}
	goto t
av:
	if a9 == 0 {
		goto q
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d5
	cf = Fn2518(m, b+928)
	a = m.M
	if cf != 0 {
		goto r
	}
	goto q
aJ:
	if ba == 0 {
		goto t
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d9
	ci = Fn2518(m, b+896)
	a = m.M
	if ci == 0 {
		goto t
	}
	goto r
s:
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = 0
	goto G
aw:
	if bb == 0 {
		goto s
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ef
	ck = Fn2518(m, b+848)
	a = m.M
	if ck != 0 {
		goto G
	}
	goto s
ax:
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ev
	goto b
aA:
	if aN == 6 {
		goto aK
	}
	bL = float64(0)
aL:
	au = bL
	goto aF
aC:
	cs = *(*int32)(unsafe.Add(a, uint32(T)+4))
	p = *(*int64)(unsafe.Add(a, uint32(aO+cs)))
	if p == 0 {
		bg = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = bg
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = bg
		goto d
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = p
		goto d
	}
	if p&4398046511104 != 0 {
		Fn2513(m, d+32, p)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto d
aE:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(u))) = 4665051914793123840
	goto I
aD:
	eC = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eD
	Fn1314(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 195
	ht = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ht))
	goto I
aK:
	bL = float64(1)
	goto aL
aG:
	e8 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e9
	Fn2643(m, b+4208, b+672, 68240, 1131920)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bj
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = q
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = base.F64_convert_i32_u(aR)
	bk = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bk
	aS = s + aR
	hv = *(*float64)(unsafe.Add(a, uint32(aS)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = hv
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(aS)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bl
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fa
	y = b + 656
	v = b + 640
	cD = m.G0
	h = cD - 32
	m.G0 = h
	bm = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if bm != 1 {
		goto aM
	}
	fb = *(*int64)(unsafe.Add(a, uint32(v)+8))
	hw = *(*float64)(unsafe.Add(a, uint32(y)))
	hx = *(*float64)(unsafe.Add(a, uint32(v)))
	F = base.B2i32(fb == 1) & base.F64_eq(hw, hx)
u:
	m.G0 = h + 32
	if F == 0 {
		goto aN
	}
	fg = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = fj
	cF = *(*int32)(unsafe.Add(a, uint32(f)))
	fk = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fn
	Fn29(m, b+2016, cF, b+624, b+608)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = 0
	cI = *(*int32)(unsafe.Add(a, _consts[4]))
	cJ = Fn2512(m, cH, 6)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, _consts[1]))
	aV = cJ + cK
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(aV))) = cI + 361
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = l
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fz
	Fn35(m, b+2000, b+592, l2, b+576, b+560, b+544, b+528, b+512, b+496, b+480)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cM == 0 {
		goto aO
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fD
	X = b + 464
	Y = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if Y < 6 {
		goto K
	}
	if Y&2147483519 == 67 {
		goto K
	}
	hA = *(*float64)(unsafe.Add(a, uint32(X)))
	if base.B2i32(Y != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hA) != 0) != 0 {
		Z = X
		goto aP
	}
K:
	Z = b + 448
aP:
	fE = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fF
	goto b
aH:
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e7
	goto b
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = q
	cN = *(*int32)(unsafe.Add(a, uint32(f)))
	fI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fL
	Fn326(m, b+4208, cN, b+432, b+416)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto h
aM:
	aT = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aU = base.I32_wrap_i64(bm)
	if aU&-129 != 67 {
		goto aQ
	}
	if aT&-129 == 67 {
		fc = *(*int64)(unsafe.Add(a, uint32(y)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = fc
		fd = *(*int64)(unsafe.Add(a, uint32(y)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = fd
		fe = *(*int64)(unsafe.Add(a, uint32(v)))
		*(*int64)(unsafe.Add(a, uint32(h))) = fe
		ff = *(*int64)(unsafe.Add(a, uint32(v)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = ff
		cE = Fn2625(m, h+16, h)
		a = m.M
		F = cE
		goto u
	}
aQ:
	if aU != aT {
		F = 0
		goto u
	}
	hy = *(*float64)(unsafe.Add(a, uint32(y)))
	hz = *(*float64)(unsafe.Add(a, uint32(v)))
	F = base.B2i32(base.I32_trunc_sat_f64_u(hy) == base.I32_trunc_sat_f64_u(hz))
	goto u
aO:
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fH
	goto b
ap:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
ak:
	aW = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aX = base.I32_wrap_i64(br)
	if aX&-129 != 67 {
		goto aR
	}
	if aW&-129 == 67 {
		fV = *(*int64)(unsafe.Add(a, uint32(z)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = fV
		fW = *(*int64)(unsafe.Add(a, uint32(z)))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = fW
		fX = *(*int64)(unsafe.Add(a, uint32(w)))
		*(*int64)(unsafe.Add(a, uint32(i))) = fX
		fY = *(*int64)(unsafe.Add(a, uint32(w)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = fY
		cS = Fn2625(m, i+16, i)
		a = m.M
		G = cS
		goto o
	}
aR:
	if aX != aW {
		G = 0
		goto o
	}
	hE = *(*float64)(unsafe.Add(a, uint32(z)))
	hF = *(*float64)(unsafe.Add(a, uint32(w)))
	G = base.B2i32(base.I32_trunc_sat_f64_u(hE) == base.I32_trunc_sat_f64_u(hF))
	goto o
p:
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = 0
	goto D
am:
	if ap == 0 {
		goto p
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = f5
	cV = Fn2518(m, b+1296)
	a = m.M
	if cV != 0 {
		goto D
	}
	goto p
an:
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gl
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = 0
	goto B
ah:
	if aq == 0 {
		goto n
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = gv
	c2 = Fn2518(m, b+1536)
	a = m.M
	if c2 != 0 {
		goto B
	}
	goto n
ai:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gL
	goto b
f:
	I = 7
	av = float64(0)
	goto w
N:
	if A == 0 {
		goto f
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gR
	c6 = Fn2518(m, b+160)
	a = m.M
	if c6 != 0 {
		I = A
		av = B
		goto w
	}
	goto f
g:
	gX = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = gY
	goto O
P:
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hg
	goto b
}
func Fn109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c9, b, da, db, k, h, E, dc, dd, aw, de, ax, ay, az, df, dg int32
	var dh, aA, aB, aC, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt int32
	var aD, aE, aa, F, du, dv, dw, A, G, aF, dx, aG, dy, ab, aH, aI int32
	var dz, dA, aJ, dB, dC, dD, aK, aL, ac, H, dE, dF, dG, dH, v, dI int32
	var aM, I, aN, aO, dJ, aP, dK, ad, aQ, aR, dL, dM, aS, dN, aT, aU int32
	var dO, dP, dQ, dR, dS, dT, aV, aW, dU, dV, dW, dX, aX, aY, ae, J int32
	var dY, dZ, d0, B, K, aZ, d1, a0, d2, af, a1, a2, d3, d4, a3, d5 int32
	var d6, d7, a4, a5, ag, L, d8, d9, ea, eb, w, ec, a6, N, a7, a8 int32
	var ed, a9, ee, ah, ba, bb, ef, eg, bc, eh, bd, ei, ej, ek, el, be int32
	var bf, bg, em, bh, bi, bj, ai, O, en, eo, ep, C, P, bk, eq, bl int32
	var er, aj, bm, bn, es, et, bo, eu, ev, ew, bp, bq, br, ak, Q, ex int32
	var ey, ez, D, R, bs, eA, bt, eB, al, bu, bv, eC, eD, bw, eE, eF int32
	var eG, eH int32
	var c, bx, eI, eJ, d, by, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT int64
	var eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, bz, e4, e5, e6, am, bA int64
	var e7, e8, an, bB, e9, fa, bC, bD, fb, fc, fd, fe, ff, fg, fh, fi int64
	var fj, S, fk, fl, fm, fn, fo, fp, bE, fq, fr, fs, ft, bF, fu, fv int64
	var fw, fx, fy, fz, fA, bG, bH, bI, bJ, bK, T, bL, bM, fB, fC, fD int64
	var fE, fF, fG, fH, bN, bO, fI, fJ, fK, fL, fM, fN, fO, bP, bQ, bR int64
	var bS, bT, U, bU, ao, fP, fQ, fR, bV, fS, ap, fT, bW, fU, fV, fW int64
	var fX, fY, fZ, bX, f0, f1, f2, bY, bZ, b0, b1, f3, f4, f5, f6, aq int64
	var b2, f7, f8, f9, ga, gb, gc, gd, ge, b3, b4, b5, gf, gg, gh, gi int64
	var gj, gk, b6, b7, b8, b9, ca, V, cb, cc, gl, gm, gn, gp, gq, gr int64
	var gs, gt, gu, cd, ce, gv, gw, gx, gy, cf, gz, cg, ch, ci, cj, ck int64
	var W, cl, cm, f, gA, gB, cn, co, gC, gD, gE, gF, gG, gH, gI, gJ int64
	var cp, cq, gK, gL, gM, gN, gO, cr, gP, gQ, gR, cs, ct, cu, cv, cw int64
	var cx, cy, X, cz, s, cA, cB, cC, gS, cD, cE, i, gT, gU, cF, cG int64
	var cH, cI, cJ, cK, cL, Y, cM, t, cN, cO, cP, gV, cQ, cR, j, gW int64
	var gX int64
	var ar, cS, e, u, gY, cT, cU, x, cV, as, cW, y, cX, at, cY, Z float64
	var gZ, g0, g1, g2, cZ, c0, g3, l, g4, n, c1, g5, c2, c3, g6, au float64
	var c4, g7, g8, o, g9, ha, hb, p, c5, g, c6, z, c7, av, c8, q float64
	var r float64
	c9 = m.G0
	b = c9 - 4064
	m.G0 = b
	if 33030144 <= uint32(b+2000) {
		goto m
	}
	da = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(da-(b+2000)) < 131073 {
		goto m
	}
	Fn935(m, b+2000)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
m:
	c = 0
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
	bx = 7
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(l2))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = c
	eI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = eJ
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	h = k + l1
	E = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	ar = base.F64_convert_i32_u(l1)
	cS = float64(0)
	e = cS
	d = bx
	u = cS
E:
	by = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1992)))
	if by != 7 {
		goto F
	}
	gY = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	if base.I32_trunc_sat_f64_u(gY) == 0 {
		goto n
	}
	cT = float64(0)
	if base.F64_gt(u, cT)|base.F64_lt(u, cT) != 1 {
		goto o
	}
	Z = u
d:
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = e3
	Fn2643(m, b+4048, b+1200, 87784, 1360016)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bz
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = e4
	if bz != 1 {
		goto p
	}
	gZ = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if base.F64_ne(gZ, float64(10)) != 0 {
		goto p
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = e6
	Fn2643(m, b+4048, b+1184, 87824, 1360088)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = am
	bA = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bA
	if base.I32_wrap_i64(am) != 7 {
		goto G
	}
	g0 = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	if base.I32_trunc_sat_f64_u(g0) == 0 {
		goto H
	}
G:
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = e8
	Fn2643(m, b+4048, b+1168, 87976, 1360160)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = an
	bB = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bB
	if base.I32_wrap_i64(an) != 7 {
		goto I
	}
	g1 = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	if base.I32_trunc_sat_f64_u(g1) == 0 {
		g = e
		f = d
		goto b
	}
I:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fa
	Fn2643(m, b+4048, b+1152, 68448, 1360232)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bD
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bD
	g2 = *(*float64)(unsafe.Add(a, uint32(h)+1448))
	fb = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1456)))
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fb
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = g2
	Fn2643(m, b+1888, b+1136, 87904, 1360304)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ff
	Fn2643(m, b+1872, b+1120, 4392, 1360376)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fj
	Fn2643(m, b+1840, b+1104, 4392, 1360448)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = S
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fp
	Fn1720(m, b+1824, b+1088, b+1072, b+1056, b+1040)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	if 1 < uint64(bE+-1) {
		goto J
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	c0 = float64(0)
	if base.F64_gt(cZ, c0)|base.F64_lt(cZ, c0) != 1 {
		goto e
	}
	g = e
	f = d
b:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gB
	Fn2643(m, b+4048, b+144, 4488, 1361096)
	a = m.M
	eh = m.ExcPending
	if eh == 0 {
		cn = *(*int64)(unsafe.Add(a, uint32(b)+4056))
		*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cn
		co = *(*int64)(unsafe.Add(a, uint32(b)+4048))
		*(*int64)(unsafe.Add(a, uint32(b)+1968)) = co
		*(*int64)(unsafe.Add(a, uint32(b)+1984)) = co
		*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cn
		e = g
		d = f
		u = Z
		goto E
	}
a:
	return
K:
	Fn2532(m, 42, 67560)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bp = 72
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	br = int32(*(*uint16)(unsafe.Add(a, uint32(bq<<1)+uint32(_consts[10]))))
	ak = bq * 12
	Q = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[11])))
	ex = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[12])))
	if uint32(ex) <= uint32(Q) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[11]))) = Q + br
	ey = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*uint8)(unsafe.Add(a, uint32(ey+int32(uint32(Q)>>4)))) = uint8(bp)
	D = Q
N:
	R = k + D
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = D + 16
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	cF = 4645515792190799872
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cF
	cG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cF
	bs = b + 304
	r = *(*float64)(unsafe.Add(a, uint32(bs)))
	cH = *(*int64)(unsafe.Add(a, uint32(bs)+8))
	cI = cH + -1
	if 3 < uint64(cI) {
		goto f
	}
	switch base.I32_wrap_i64(cI) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto O
	}
	cJ = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(cJ) {
		goto P
	}
	cK = cJ
Q:
	Y = cK
q:
	eC = 0
	eD = *(*int32)(unsafe.Add(a, _consts[1]))
	bw = eD + D
	*(*int32)(unsafe.Add(a, uint32(bw))) = 1
	if Y == 0 {
		goto R
	}
	cM = Y
S:
	*(*int64)(unsafe.Add(a, uint32(bw+eC)+16)) = cM
	*(*int32)(unsafe.Add(a, uint32(R))) = 1
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = t
	cN = 4645515792190799872
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cN
	cO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cO
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(D)
	cP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cP
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gV
	Fn798(m, b+4048, b+288, b+272, b+256, b+240)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = cR
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	Fn1015(m, b+1440, b+224, b+208, b+192, b+176)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gX
	Fn2530(m, b+160)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bh = 72
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(bi<<1)+uint32(_consts[10]))))
	ai = bi * 12
	O = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[11])))
	en = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[12])))
	if uint32(en) <= uint32(O) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[11]))) = O + bj
	eo = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*uint8)(unsafe.Add(a, uint32(eo+int32(uint32(O)>>4)))) = uint8(bh)
	C = O
U:
	P = k + C
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = C + 16
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	cs = 4645515792190799872
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cs
	ct = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cs
	bk = b + 816
	q = *(*float64)(unsafe.Add(a, uint32(bk)))
	cu = *(*int64)(unsafe.Add(a, uint32(bk)+8))
	cv = cu + -1
	if 3 < uint64(cv) {
		goto g
	}
	switch base.I32_wrap_i64(cv) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto V
	}
	cw = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(cw) {
		goto W
	}
	cx = cw
X:
	X = cx
r:
	es = 0
	et = *(*int32)(unsafe.Add(a, _consts[1]))
	bo = et + C
	*(*int32)(unsafe.Add(a, uint32(bo))) = 1
	if X == 0 {
		goto Y
	}
	cz = X
Z:
	*(*int64)(unsafe.Add(a, uint32(bo+es)+16)) = cz
	*(*int32)(unsafe.Add(a, uint32(P))) = 1
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = s
	cA = 4645515792190799872
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cA
	cB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cB
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(C)
	cC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cC
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gS
	Fn798(m, b+4048, b+800, b+784, b+768, b+752)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cE
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = i
	Fn1015(m, b+1616, b+736, b+720, b+704, b+688)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gU
	Fn2530(m, b+672)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if d == 7 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 4607182418800017408
ab:
	gC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gJ
	Fn465(m, b+4048, l1, b+128, b+112, b+96, b+80)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
ac:
	ej = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ej == 0 {
		goto K
	}
	cp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cp
	cq = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cq
	gK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cp
	Fn1170(m, b+1744, b+64, b+48, -1554927784)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	if gM == 1 {
		be = b + 1744
		goto ad
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gO
	Fn1032(m, b+1312, b+32)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	be = b + 1312
ad:
	z = *(*float64)(unsafe.Add(a, uint32(be)))
	if base.F64_lt(base.F64_abs(z), float64(9.223372036854776e+18)) == 0 {
		goto ae
	}
	bg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z))
af:
	cr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cr
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_s(bg | 262144)
	gP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b))) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cr
	Fn1562(m, b+4048, b+16, 32800, b, 1363976, 1)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.B2i32(d != 7) | base.B2i32(base.I32_trunc_sat_f64_u(e) != 0))
	m.G0 = b + 4064
	return
s:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	if eQ == 1 {
		ax = b + 1968
		goto ag
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eS
	Fn1032(m, b+4048, b+1264)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	ax = b + 4048
ag:
	x = *(*float64)(unsafe.Add(a, uint32(ax)))
	if base.F64_lt(base.F64_abs(x), float64(9.223372036854776e+18)) == 0 {
		goto ah
	}
	az = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
ai:
	if az&524288 != 0 {
		Z = float64(1)
		goto d
	}
	if aw == 0 {
		goto aj
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eU
	Fn1130(m, b+1952, b+1232)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
ak:
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	if eZ == 1 {
		aA = b + 1952
		goto al
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = e1
	Fn1032(m, b+4048, b+1216)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	aA = b + 4048
al:
	y = *(*float64)(unsafe.Add(a, uint32(aA)))
	if base.F64_lt(base.F64_abs(y), float64(9.223372036854776e+18)) == 0 {
		goto am
	}
	aC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
an:
	if aC&262144 != 0 {
		goto n
	}
	Z = u
	goto d
o:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eN
	Fn2643(m, b+4048, b+1280, 32800, 1359872)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = eP
	aw = 0
	goto s
F:
	cU = float64(0)
	if base.F64_gt(u, cU)|base.F64_lt(u, cU) == 1 {
		Z = u
		goto d
	}
	if by != 9 {
		goto o
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eL
	Fn1130(m, b+1968, b+1296)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	aw = 1
	goto s
ah:
	if 9218868437227405311 < base.I64_reinterpret_f64(x)&9223372036854775807 {
		ay = 0
		goto ao
	}
	cV = float64(4.294967296e+09)
	as = base.F64_copysign(base.F64_sub(x, base.F64_mul(base.F64_trunc(base.F64_mul(x, float64(2.3283064365386963e-10))), cV)), x)
	if base.F64_lt(as, float64(0)) != 0 {
		goto ap
	}
	cW = as
aq:
	ay = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cW))
ao:
	az = ay
	goto ai
ap:
	cW = base.F64_add(as, cV)
	goto aq
aj:
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eW
	Fn2643(m, b+4048, b+1248, 32800, 1359944)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = eY
	goto ak
am:
	if 9218868437227405311 < base.I64_reinterpret_f64(y)&9223372036854775807 {
		aB = 0
		goto ar
	}
	cX = float64(4.294967296e+09)
	at = base.F64_copysign(base.F64_sub(y, base.F64_mul(base.F64_trunc(base.F64_mul(y, float64(2.3283064365386963e-10))), cX)), y)
	if base.F64_lt(at, float64(0)) != 0 {
		goto as
	}
	cY = at
at:
	aB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cY))
ar:
	aC = aB
	goto an
as:
	cY = base.F64_add(at, cX)
	goto at
p:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = fR
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(h)+464)))
	g5 = *(*float64)(unsafe.Add(a, uint32(h)+456))
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bV
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fS
	Fn2643(m, b+4048, b+656, 69792, 1360592)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ap
	fT = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fT
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if bW != 1 {
		goto au
	}
	if ap != 1 {
		g = e
		f = d
		goto b
	}
	if base.F64_eq(c2, c3) != 0 {
		goto h
	}
	g = e
	f = d
	goto b
e:
	if d != 7 {
		goto av
	}
	if base.I32_trunc_sat_f64_u(e) == 0 {
		goto aw
	}
av:
	if d != 72 {
		goto ax
	}
	dr = *(*int32)(unsafe.Add(a, uint32(k+base.I32_trunc_sat_f64_u(e))+12))
	if dr == 0 {
		goto ay
	}
	fs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ft
	Fn2643(m, b+4048, b+944, 68512, 1360520)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	g3 = *(*float64)(unsafe.Add(a, uint32(b)+4048))
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = g3
	bF = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bF
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fw = *(*int64)(unsafe.Add(a, uint32(l2)))
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fv
	Fn1713(m, b+4048, b+928, b+912, b+896)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
t:
	g4 = *(*float64)(unsafe.Add(a, uint32(b)+4048))
	fM = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fM
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = g4
	g = e
	f = d
	goto b
J:
	if bE == 0 {
		goto e
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fr
	dq = Fn2518(m, b+1024)
	a = m.M
	if dq != 0 {
		g = e
		f = d
		goto b
	}
	goto e
aw:
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<1)+uint32(_consts[10]))))
	ac = aK * 12
	H = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[11])))
	dE = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[12])))
	if uint32(dE) <= uint32(H) {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[11]))) = H + aL
	dF = *(*int32)(unsafe.Add(a, _consts[13]))
	dG = 72
	*(*uint8)(unsafe.Add(a, uint32(dF+int32(uint32(H)>>4)))) = uint8(dG)
	v = H
aA:
	dI = 0
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	I = aM + v
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = dI
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 4
	aN = v + 16
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	base.MemoryFill(m, aM+aN, int32(0), int32(32))
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fO
	aO = b + 832
	n = *(*float64)(unsafe.Add(a, uint32(aO)))
	bP = *(*int64)(unsafe.Add(a, uint32(aO)+8))
	bQ = bP + -1
	if 3 < uint64(bQ) {
		goto i
	}
	switch base.I32_wrap_i64(bQ) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aB
	}
	bR = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(bR) {
		goto aC
	}
	bS = bR
aD:
	U = bS
u:
	dL = 0
	dM = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = dM + v
	*(*int32)(unsafe.Add(a, uint32(aS))) = 1
	if U == 0 {
		goto aE
	}
	bU = U
aF:
	*(*int64)(unsafe.Add(a, uint32(aS+dL)+16)) = bU
	*(*int32)(unsafe.Add(a, uint32(k+v))) = 1
	c1 = base.F64_convert_i32_u(v)
	*(*float64)(unsafe.Add(a, uint32(l2))) = c1
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ao
	fP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fP
	g = c1
	f = ao
	goto b
ax:
	fE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fH
	Fn2643(m, b+1776, b+1008, 68512, 1480112)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bN
	fI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fI
	Fn1713(m, b+4048, b+992, b+976, b+960)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto t
ay:
	aD = 72
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[10]))))
	aa = E * 12
	F = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[11])))
	du = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[12])))
	if uint32(du) <= uint32(F) {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[11]))) = F + aE
	dv = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*uint8)(unsafe.Add(a, uint32(dv+int32(uint32(F)>>4)))) = uint8(aD)
	A = F
aH:
	G = k + A
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = A + 16
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fA
	aF = b + 880
	l = *(*float64)(unsafe.Add(a, uint32(aF)))
	bG = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	bH = bG + -1
	if 3 < uint64(bH) {
		goto j
	}
	switch base.I32_wrap_i64(bH) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto aI
	}
	bI = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(bI) {
		goto aJ
	}
	bJ = bI
aK:
	T = bJ
v:
	dz = 0
	dA = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = dA + A
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 1
	if T == 0 {
		goto aL
	}
	bL = T
aM:
	*(*int64)(unsafe.Add(a, uint32(aJ+dz)+16)) = bL
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	bM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bM
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(A)
	fB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fC = *(*int64)(unsafe.Add(a, uint32(l2)))
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fB
	Fn1167(m, b+4048, b+864, b+848)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto t
aG:
	dw = Fn2534(m, aE, aD)
	a = m.M
	A = dw
	goto aH
j:
	T = bG<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto v
aI:
	if base.F64_ge(l, float64(0)) == 0 {
		goto aN
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto j
	}
aN:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto w
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto w
	}
	aI = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
aO:
	T = base.I64_extend_i32_u(aI) | -2212217395085312
	goto v
aJ:
	bJ = 9221120237041090560
	goto aK
w:
	dx = 0
	aG = Fn2512(m, dx, 4)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = aG + dy
	bK = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(ab))) = base.F64_lt(l, float64(0))
	if uint64(bK) < 4294967296 {
		goto aP
	}
	aH = 2
aQ:
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aH
	aI = aG
	goto aO
aP:
	aH = 1
	goto aQ
aL:
	bL = -2243003720663040
	goto aM
az:
	dH = Fn2534(m, aL, 72)
	a = m.M
	v = dH
	goto aA
i:
	U = bP<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto u
aB:
	if base.F64_ge(n, float64(0)) == 0 {
		goto aR
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto i
	}
aR:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto x
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto x
	}
	aR = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
aS:
	U = base.I64_extend_i32_u(aR) | -2212217395085312
	goto u
aC:
	bS = 9221120237041090560
	goto aD
x:
	dJ = 0
	aP = Fn2512(m, dJ, 4)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = aP + dK
	bT = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = bT
	*(*int32)(unsafe.Add(a, uint32(ad))) = base.F64_lt(n, float64(0))
	if uint64(bT) < 4294967296 {
		goto aT
	}
	aQ = 2
aU:
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = aQ
	aR = aP
	goto aS
aT:
	aQ = 1
	goto aU
aE:
	bU = -2243003720663040
	goto aF
h:
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fZ
	Fn2643(m, b+1856, b+608, 87824, 1360664)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bX
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = f0
	if base.I32_wrap_i64(bX) != 7 {
		goto aV
	}
	g6 = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	if base.I32_trunc_sat_f64_u(g6) == 0 {
		goto L
	}
aV:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f2
	Fn2643(m, b+4048, b+592, 87936, 1360736)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bY
	Fn2643(m, b+4048, b+576, 87936, 1360808)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = b0
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f4
	Fn2643(m, b+1808, b+560, 87936, 1360880)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f6
	Fn2643(m, b+4048, b+544, 87936, 1360952)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+4048))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+4048)) = au
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if b2 != 1 {
		goto aW
	}
	if aq != 1 {
		goto c
	}
	if base.F64_ne(c4, au) != 0 {
		goto c
	}
	g = e
	f = d
	goto b
au:
	aT = base.I32_wrap_i64(ap)
	aU = base.I32_wrap_i64(bW)
	if aU&-129 != 67 {
		goto aX
	}
	if aT&-129 == 67 {
		goto aY
	}
aX:
	if aU != aT {
		g = e
		f = d
		goto b
	}
	if base.I32_trunc_sat_f64_u(c2) == base.I32_trunc_sat_f64_u(c3) {
		goto h
	}
	g = e
	f = d
	goto b
aY:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fX
	dO = Fn2625(m, b+640, b+624)
	a = m.M
	if dO == 0 {
		g = e
		f = d
		goto b
	}
	goto h
c:
	if d != 7 {
		goto aZ
	}
	if base.I32_trunc_sat_f64_u(e) == 0 {
		goto a0
	}
aZ:
	if d != 72 {
		goto a1
	}
	dV = *(*int32)(unsafe.Add(a, uint32(k+base.I32_trunc_sat_f64_u(e))+12))
	if dV == 0 {
		goto a2
	}
	gb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ge
	Fn2643(m, b+1760, b+432, 68512, 1361024)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = b4
	g7 = *(*float64)(unsafe.Add(a, uint32(h)+440))
	b5 = int64(*(*uint8)(unsafe.Add(a, uint32(h)+448)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = b5
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = g7
	gf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b5
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gh
	Fn1713(m, b+1792, b+416, b+400, b+384)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	g = e
	f = d
	goto b
aW:
	aV = base.I32_wrap_i64(aq)
	aW = base.I32_wrap_i64(b2)
	if aW&-129 != 67 {
		goto a3
	}
	if aV&-129 == 67 {
		goto a4
	}
a3:
	if aW != aV {
		goto c
	}
	if base.I32_trunc_sat_f64_u(c4) != base.I32_trunc_sat_f64_u(au) {
		goto c
	}
	g = e
	f = d
	goto b
a4:
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ga
	dU = Fn2625(m, b+528, b+512)
	a = m.M
	if dU != 0 {
		g = e
		f = d
		goto b
	}
	goto c
a0:
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(a4<<1)+uint32(_consts[10]))))
	ag = a4 * 12
	L = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[11])))
	d8 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[12])))
	if uint32(d8) <= uint32(L) {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[11]))) = L + a5
	d9 = *(*int32)(unsafe.Add(a, _consts[13]))
	ea = 72
	*(*uint8)(unsafe.Add(a, uint32(d9+int32(uint32(L)>>4)))) = uint8(ea)
	w = L
a6:
	ec = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	N = a6 + w
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ec
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 4
	a7 = w + 16
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	base.MemoryFill(m, a6+a7, int32(0), int32(32))
	hb = *(*float64)(unsafe.Add(a, uint32(h)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = hb
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(h)+448)))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cf
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gz
	a8 = b + 320
	p = *(*float64)(unsafe.Add(a, uint32(a8)))
	cg = *(*int64)(unsafe.Add(a, uint32(a8)+8))
	ch = cg + -1
	if 3 < uint64(ch) {
		goto k
	}
	switch base.I32_wrap_i64(ch) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto a7
	}
	ci = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(ci) {
		goto a8
	}
	cj = ci
a9:
	W = cj
y:
	ef = 0
	eg = *(*int32)(unsafe.Add(a, _consts[1]))
	bc = eg + w
	*(*int32)(unsafe.Add(a, uint32(bc))) = 1
	if W == 0 {
		goto ba
	}
	cl = W
bb:
	*(*int64)(unsafe.Add(a, uint32(bc+ef)+16)) = cl
	cm = 72
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = cm
	c5 = base.F64_convert_i32_u(w)
	*(*float64)(unsafe.Add(a, uint32(l2))) = c5
	*(*int32)(unsafe.Add(a, uint32(k+w))) = 1
	g = c5
	f = cm
	goto b
a1:
	gr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gu
	Fn2643(m, b+4048, b+496, 68512, 1480184)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	g9 = *(*float64)(unsafe.Add(a, uint32(b)+4048))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = g9
	cd = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cd
	ha = *(*float64)(unsafe.Add(a, uint32(h)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = ha
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(h)+448)))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ce
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cd
	gw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ce
	Fn1713(m, b+4048, b+480, b+464, b+448)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	g = e
	f = d
	goto b
a2:
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = ar
	gi = int64(*(*uint8)(unsafe.Add(a, uint32(h)+448)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gi
	g8 = *(*float64)(unsafe.Add(a, uint32(h)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = g8
	aX = 72
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[10]))))
	ae = E * 12
	J = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[11])))
	dY = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[12])))
	if uint32(dY) <= uint32(J) {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[11]))) = J + aY
	dZ = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*uint8)(unsafe.Add(a, uint32(dZ+int32(uint32(J)>>4)))) = uint8(aX)
	B = J
bd:
	K = k + B
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = B + 16
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gk
	aZ = b + 368
	o = *(*float64)(unsafe.Add(a, uint32(aZ)))
	b6 = *(*int64)(unsafe.Add(a, uint32(aZ)+8))
	b7 = b6 + -1
	if 3 < uint64(b7) {
		goto l
	}
	switch base.I32_wrap_i64(b7) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto be
	}
	b8 = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(b8) {
		goto bf
	}
	b9 = b8
bg:
	V = b9
z:
	d3 = 0
	d4 = *(*int32)(unsafe.Add(a, _consts[1]))
	a3 = d4 + B
	*(*int32)(unsafe.Add(a, uint32(a3))) = 1
	if V == 0 {
		goto bh
	}
	cb = V
bi:
	*(*int64)(unsafe.Add(a, uint32(a3+d3)+16)) = cb
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	cc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cc
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(B)
	gl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gm = *(*int64)(unsafe.Add(a, uint32(l2)))
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gl
	Fn1167(m, b+4048, b+352, b+336)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gq
	g = e
	f = d
	goto b
bc:
	d0 = Fn2534(m, aY, aX)
	a = m.M
	B = d0
	goto bd
l:
	V = b6<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto z
be:
	if base.F64_ge(o, float64(0)) == 0 {
		goto bj
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto l
	}
bj:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto A
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto A
	}
	a2 = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
bk:
	V = base.I64_extend_i32_u(a2) | -2212217395085312
	goto z
bf:
	b9 = 9221120237041090560
	goto bg
A:
	d1 = 0
	a0 = Fn2512(m, d1, 4)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, _consts[1]))
	af = a0 + d2
	ca = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = ca
	*(*int32)(unsafe.Add(a, uint32(af))) = base.F64_lt(o, float64(0))
	if uint64(ca) < 4294967296 {
		goto bl
	}
	a1 = 2
bm:
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = a1
	a2 = a0
	goto bk
bl:
	a1 = 1
	goto bm
bh:
	cb = -2243003720663040
	goto bi
a5:
	eb = Fn2534(m, a5, 72)
	a = m.M
	w = eb
	goto a6
k:
	W = cg<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto y
a7:
	if base.F64_ge(p, float64(0)) == 0 {
		goto bn
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto k
	}
bn:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto B
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto B
	}
	bb = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
bo:
	W = base.I64_extend_i32_u(bb) | -2212217395085312
	goto y
a8:
	cj = 9221120237041090560
	goto a9
B:
	ed = 0
	a9 = Fn2512(m, ed, 4)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = a9 + ee
	ck = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(ah))) = base.F64_lt(p, float64(0))
	if uint64(ck) < 4294967296 {
		goto bp
	}
	ba = 2
bq:
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ba
	bb = a9
	goto bo
bp:
	ba = 1
	goto bq
ba:
	cl = -2243003720663040
	goto bb
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 2
	bd = base.I32_trunc_sat_f64_u(e)
	if bd != 0 {
		goto br
	}
	c6 = float64(0)
bs:
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = c6
	if bd == 0 {
		goto ac
	}
	goto ab
br:
	c6 = float64(1)
	goto bs
ae:
	if 9218868437227405311 < base.I64_reinterpret_f64(z)&9223372036854775807 {
		bf = 0
		goto bt
	}
	c7 = float64(4.294967296e+09)
	av = base.F64_copysign(base.F64_sub(z, base.F64_mul(base.F64_trunc(base.F64_mul(z, float64(2.3283064365386963e-10))), c7)), z)
	if base.F64_lt(av, float64(0)) != 0 {
		goto bu
	}
	c8 = av
bv:
	bf = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c8))
bt:
	bg = bf
	goto af
bu:
	c8 = base.F64_add(av, c7)
	goto bv
T:
	ep = Fn2534(m, bj, bh)
	a = m.M
	C = ep
	goto U
g:
	X = cu<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto r
V:
	if base.F64_ge(q, float64(0)) == 0 {
		goto bw
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto g
	}
bw:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto C
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto C
	}
	bn = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
bx:
	X = base.I64_extend_i32_u(bn) | -2212217395085312
	goto r
W:
	cx = 9221120237041090560
	goto X
C:
	eq = 0
	bl = Fn2512(m, eq, 4)
	a = m.M
	er = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = bl + er
	cy = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(aj))) = base.F64_lt(q, float64(0))
	if uint64(cy) < 4294967296 {
		goto by
	}
	bm = 2
bz:
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = bm
	bn = bl
	goto bx
by:
	bm = 1
	goto bz
Y:
	cz = -2243003720663040
	goto Z
M:
	ez = Fn2534(m, br, bp)
	a = m.M
	D = ez
	goto N
f:
	Y = cH<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto q
O:
	if base.F64_ge(r, float64(0)) == 0 {
		goto bA
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto f
	}
bA:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto D
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto D
	}
	bv = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
bB:
	Y = base.I64_extend_i32_u(bv) | -2212217395085312
	goto q
P:
	cK = 9221120237041090560
	goto Q
D:
	eA = 0
	bt = Fn2512(m, eA, 4)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, _consts[1]))
	al = bt + eB
	cL = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = cL
	*(*int32)(unsafe.Add(a, uint32(al))) = base.F64_lt(r, float64(0))
	if uint64(cL) < 4294967296 {
		goto bC
	}
	bu = 2
bD:
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bu
	bv = bt
	goto bB
bC:
	bu = 1
	goto bD
R:
	cM = -2243003720663040
	goto S
}
func Fn223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var B, bU, b, aH, R, S, T, U, V, O, W, ap, bV, aI, bW, bX int32
	var bY, bZ, p, aJ, E, aK, C, w, x, D, b0, aL, b1, aM, aN, aq int32
	var X, b2, b3, b4, b5, Y, b6, b7, Z, aO, aP, aQ, I, b8, b9, ca int32
	var cb, cc, aR, aS, cd, ce, aT, ar, as, P, aU, cf, cg, aV, ch, aW int32
	var ci, aX, aY, aa, ab, ac, ad, ae, af, at, cj, au, av, ck, aZ, cl int32
	var cm, cn, a0, aw, ax, Q, a1, co, cp, a2, cq, a3, cr, a4, a5, g int32
	var i, j, c, f, ag, ah, a6, a7, n, o, cs, ct, a8, cu, ai, J int32
	var cv, cw, d, a9, ay, cx, cy, cz, ba, cA, cB, cC, bb, K, cD, cE int32
	var e, bc, az, cF, cG, cH, bd, cI, cJ, cK, cL, cM, cN, cO, cP, be int32
	var cQ, cR, cS, cT, bf, cU, y, r, s, z, q, bg, L, A, bh, cV int32
	var cW, cX, cY, cZ, aA, c0, c1, c2, c3, c4, c5, bi, aB, c6, c7, c8 int32
	var bj, bk, aC, bl, bm, c9, aD, da, db, dc, dd, de, df, dg, dh, di int32
	var bn, N, aj, t, dj, F, dk, ak, al, k, h, dl, bo, bp, dm, dn float64
	var bq, do, dp, br, bs, dq, dr, bt, bu, bv, bw, ds, dt, du, dv, dw float64
	var u, v, bx, dx, by, bz, dy, dz, dA float64
	var l, bA, dB, dC, dD, dE, dF, bB, bC, dG, dH, bD, bE, dI, dJ, dK int64
	var dL, bF, dM, dN, dO, dP, dQ, dR, am, dS, dT, dU, dV, dW, aE, dX int64
	var an, dY, dZ, d0, d1, d2, d3, bG, d4, d5, bH, G, bI, bJ, d6, d7 int64
	var d8, d9, ea, eb, ec, aF, ed, ee, ef, eg, eh, ei, ej, bK, H, bL int64
	var bM, ek, el, em, en, eo, aG, ep, eq, er, bN, bO, es, et, eu, ev int64
	var ew, ex, bP, bQ, ey, ez, eA, eB, eC, eD, eE, ao, eF, eG, eH, eI int64
	var eJ, eK, eL, eM, bR, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX int64
	var eY, bS, eZ, e0, e1, e2, e3, e4, e5, e6, e7, bT int64
	_, _, _, _, _, _, _, _ = cc, ce, cf, ck, cn, co, cO, cU
	B = 0
	bn = float64(0)
	bU = m.G0
	b = bU - 3200
	m.G0 = b
	aH = -1
	N = bn
	R = B
	S = B
	T = B
	U = B
	V = B
	aj = bn
	O = B
	W = B
	ap = B
t:
	switch aH + -1 {
	case 0:
		ak = N
		aa = R
		ab = S
		ac = T
		ad = U
		ae = V
		al = aj
		af = O
		at = ap
		goto h
	case 1:
		k = N
		g = R
		i = S
		j = T
		c = U
		f = V
		h = aj
		ag = O
		ah = W
		a6 = ap
		goto i
	default:
	}
	if 33030144 <= uint32(b+1104) {
		goto j
	}
	bV = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bV-(b+1104)) < 131073 {
		goto j
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = aj
	aI = 1
	bW = O & aI
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(bW)
	bX = W & aI
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(bX)
	Fn935(m, b+1104)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
j:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = l
	t = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 37
	bZ = *(*int32)(unsafe.Add(a, _consts[1]))
	p = bZ + l1
	dj = *(*float64)(unsafe.Add(a, uint32(p)+184))
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(p)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bA
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = dj
	aJ = 1
	E = W & aJ
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(E)
	aK = O & aJ
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(aK)
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = N
	C = b + 1064
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = C
	w = p + 192
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = w
	x = p + 184
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = p
	D = b + 1080
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dB
	Fn2643(m, b+1040, b+616, 67848, 1080800)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dD
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(aK)
	aL = b + 1072
	b1 = 2
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(aM<<1)+uint32(_consts[10]))))
	aq = aM * 12
	X = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[11])))
	b2 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[12])))
	if uint32(b2) <= uint32(X) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[11]))) = X + aN
	b3 = *(*int32)(unsafe.Add(a, _consts[13]))
	b4 = 7
	*(*uint8)(unsafe.Add(a, uint32(b3+int32(uint32(X)>>4)))) = uint8(b4)
	Y = X
v:
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aL))) = base.F64_convert_i32_u(Y)
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = b7 + Y
	*(*uint16)(unsafe.Add(a, uint32(Z)+2)) = uint16(b1)
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(b6)
	*(*int64)(unsafe.Add(a, uint32(Z)+4)) = 65536
	aO = Y + 16
	aP = 2147483647
	if uint32(aO) < uint32(aP) {
		goto w
	}
	aQ = aP
x:
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aQ
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dF
	bB = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1096)))
	bC = 7
	I = base.B2i32(bB == bC)
	F = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	if bB != bC {
		goto y
	}
	if base.I32_trunc_sat_f64_u(F) == 0 {
		goto z
	}
y:
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(E)
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dH
	Fn2643(m, b+896, b+600, 69320, 1080872)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bD
A:
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(E)
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dL
	Fn1562(m, b+880, b+584, 69320, b+568, 1053080, 1)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = t
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bF
	dk = *(*float64)(unsafe.Add(a, uint32(x)))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = dk
	if bF != 0 {
		goto B
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(E)
	Fn2532(m, 42, 67560)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	di = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if di == 0 {
		goto D
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e7
E:
	m.G0 = b + 3200
	return
a:
	c8 = int32(m.ExcTag)
	e5 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if c8 == 0 {
		goto F
	}
	m.ExcPending = 1
G:
	return
k:
	A = bg & 1
	if A != 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(q))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = 4607182418800017408
I:
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(A)
	cV = L & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(cV)
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eM
	Fn2643(m, b+688, b+120, 69320, 1053152)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	dx = *(*float64)(unsafe.Add(a, uint32(b)+688))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(q))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(base.B2i32(cX != 7) | base.B2i32(base.I32_trunc_sat_f64_u(dx) != 0))
J:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(bR+-1) {
		goto K
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	bz = float64(0)
	if base.F64_gt(by, bz)|base.F64_lt(by, bz) == 1 {
		goto l
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = v
	bS = int64(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bS
	dy = *(*float64)(unsafe.Add(a, uint32(s)))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = dy
	if bS != 0 {
		goto L
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(A)
	c4 = L & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(c4)
	Fn2532(m, 42, 67560)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto e
M:
	cU = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = au + -1
	eJ = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eJ
	eK = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eK
	u = ak
	y = aa
	r = ab
	s = ac
	z = ad
	q = ae
	v = al
	bg = af
	L = av
	goto k
i:
	if a6 != 0 {
		goto N
	}
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = h
	a7 = 1
	n = ah & a7
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(n)
	o = ag & a7
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(o)
	dS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = am
	Fn1724(m, b+992, b+472, b+456)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = h
	dU = int64(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int64)(unsafe.Add(a, uint32(g))) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = j
	dl = *(*float64)(unsafe.Add(a, uint32(j)))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = dl
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = k
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dW
	Fn2643(m, b+832, b+440, 67856, 1081016)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aE
	dX = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dX
	bo = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.I32_wrap_i64(aE) == 7 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = 4607182418800017408
P:
	*(*int64)(unsafe.Add(a, uint32(g))) = aE
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = bo
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(o)
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = an
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d3
	Fn1720(m, b+800, b+424, b+408, b+392, b+376)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
Q:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	ai = base.I32_wrap_i64(bG)
	if ai != 33 {
		goto R
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(n)
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d5
	J = b + 784
	cv = 0
	cw = m.G0
	d = cw - 48
	m.G0 = d
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
	dm = *(*float64)(unsafe.Add(a, uint32(b+360)))
	ay = a9 + base.I32_trunc_sat_f64_u(dm)
	cx = *(*int32)(unsafe.Add(a, uint32(ay)))
	if cx == cv {
		goto S
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if cy != 0 {
		goto T
	}
S:
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bH
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bH
b:
	bJ = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bJ
	d6 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = d6
	ba = base.I32_wrap_i64(bJ)
	if ba == 33 {
		goto U
	}
	if ba != 6 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(J))) = 4665034322607079424
m:
	m.G0 = d + 48
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(n)
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ea
	cA = Fn2624(m, b+344, 7576, 6)
	a = m.M
	bq = base.F64_convert_i32_s(cA)
W:
	*(*int64)(unsafe.Add(a, uint32(f))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = bq
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ec
	do = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	if base.F64_eq(do, float64(0)) != 0 {
		goto X
	}
	dp = *(*float64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(g))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(base.B2i32(bG&4294967295 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(dp) != 0))
X:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aF
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ed
	if 1 < uint64(aF+-1) {
		goto Y
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	bs = float64(0)
	if base.F64_gt(br, bs)|base.F64_lt(br, bs) == 1 {
		goto n
	}
g:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aG
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ep
	if 1 < uint64(aG+-1) {
		goto Z
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	bw = float64(0)
	if base.F64_gt(bv, bw)|base.F64_lt(bv, bw) == 1 {
		goto o
	}
c:
	cN = *(*int32)(unsafe.Add(a, _consts[16]))
	bf = cN + -1
aa:
	*(*int32)(unsafe.Add(a, _consts[16])) = bf + -1
	u = k
	y = g
	r = i
	s = j
	z = c
	q = f
	v = h
	bg = ag
	L = ah
	goto k
h:
	cj = 0
	au = *(*int32)(unsafe.Add(a, _consts[16]))
	av = base.B2i32(at == cj)
	if at != 0 {
		goto M
	}
	ck = 0
	aZ = au + 1
	*(*int32)(unsafe.Add(a, _consts[16])) = aZ
	cl = *(*int32)(unsafe.Add(a, _consts[19]))
	if au < cl {
		a3 = aZ
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(av)
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = al
	cm = af & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(cm)
	cn = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[16]))
	aw = *(*int32)(unsafe.Add(a, _consts[19]))
	if a0 <= aw {
		a1 = aw
		goto ab
	}
	ax = aw
ac:
	if ax != 0 {
		goto ad
	}
	Q = 8
ae:
	if Q < a0 {
		ax = Q
		goto ac
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = Q
	a1 = Q
ab:
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[20]))
	a2 = Fn931(m, cp, a1*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[20])) = a2
	if a2 != 0 {
		goto af
	}
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	b5 = Fn2534(m, aN, 7)
	a = m.M
	Y = b5
	goto v
w:
	aQ = aO
	goto x
z:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = 0
	goto A
B:
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(E)
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dP
	Fn1562(m, b+864, b+552, 67848, b+536, 1080944, 1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = 0
	aR = *(*int32)(unsafe.Add(a, _consts[16]))
	aS = aR + 1
	*(*int32)(unsafe.Add(a, _consts[16])) = aS
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dR
	cd = *(*int32)(unsafe.Add(a, _consts[19]))
	if aR < cd {
		aW = aS
		goto q
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(E)
	ce = 0
	aT = *(*int32)(unsafe.Add(a, _consts[16]))
	ar = *(*int32)(unsafe.Add(a, _consts[19]))
	if aT <= ar {
		aU = ar
		goto ag
	}
	as = ar
ah:
	if as != 0 {
		goto ai
	}
	P = 8
aj:
	if P < aT {
		as = P
		goto ah
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = P
	aU = P
ag:
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[20]))
	aV = Fn931(m, cg, aU*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[20])) = aV
	if aV != 0 {
		goto ak
	}
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ci = *(*int32)(unsafe.Add(a, _consts[20]))
	aX = ci + aW*164 + -164
	aY = b + 636
	if aY == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	ak = F
	aa = C
	ab = w
	ac = x
	ad = p
	ae = D
	al = t
	af = I
	at = 0
	goto h
ak:
	ch = *(*int32)(unsafe.Add(a, _consts[16]))
	aW = ch
	goto q
ai:
	P = as << 1
	goto aj
al:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cr = *(*int32)(unsafe.Add(a, _consts[20]))
	a4 = cr + a3*164 + -164
	a5 = b + 636
	if a5 == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	k = ak
	g = aa
	i = ab
	j = ac
	c = ad
	f = ae
	h = al
	ag = af
	ah = av
	a6 = 0
	goto i
af:
	cq = *(*int32)(unsafe.Add(a, _consts[16]))
	a3 = cq
	goto p
ad:
	Q = ax << 1
	goto ae
am:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int64)(unsafe.Add(a, uint32(f))) = 37
	eE = int64(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	*(*int64)(unsafe.Add(a, uint32(g))) = eE
	cO = 0
	cP = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = cP + -1
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = h
	dw = *(*float64)(unsafe.Add(a, uint32(c)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = dw
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = j
	be = 1
	cQ = ah & be
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(cQ)
	cR = ag & be
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(cR)
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = f
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ao
	eH = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eH
	eI = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eI
	Fn1713(m, b+704, b+520, b+504, b+488)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, _consts[16]))
	bf = cT
	goto aa
O:
	*(*int64)(unsafe.Add(a, uint32(f))) = 2
	a8 = base.I32_trunc_sat_f64_u(bo)
	if a8 != 0 {
		goto an
	}
	bp = float64(0)
ao:
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = bp
	if a8 == 0 {
		goto Q
	}
	goto P
an:
	bp = float64(1)
	goto ao
R:
	bq = base.F64_convert_i32_u(base.B2i32(2 < uint32(ai&-5)) & base.B2i32(ai&-129 != 67))
	goto W
T:
	cz = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	G = *(*int64)(unsafe.Add(a, uint32(a9+cz)))
	if G == 0 {
		bI = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = bI
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = bI
		goto b
	}
	if !(18444492273895866367 < uint64(G)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = G
		goto b
	}
	if G&4398046511104 != 0 {
		Fn2513(m, d+32, G)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto b
V:
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(J))) = 4665051914793123840
	goto m
U:
	d7 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = d8
	Fn1314(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 195
	dn = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dn))
	goto m
n:
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(n)
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eh
	Fn2643(m, b+976, b+312, 31232, 1081088)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+984))
	if bb != 33 {
		goto ap
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(n)
	ei = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ej
	K = b + 768
	cD = 0
	cE = m.G0
	e = cE - 48
	m.G0 = e
	bc = *(*int32)(unsafe.Add(a, _consts[1]))
	dq = *(*float64)(unsafe.Add(a, uint32(b+296)))
	az = bc + base.I32_trunc_sat_f64_u(dq)
	cF = *(*int32)(unsafe.Add(a, uint32(az)))
	if cF == cD {
		goto aq
	}
	cG = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if cG != 0 {
		goto ar
	}
aq:
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bK
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bK
d:
	bM = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bM
	ek = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ek
	bd = base.I32_wrap_i64(bM)
	if bd == 33 {
		goto as
	}
	if bd != 6 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(K))) = 4665034322607079424
r:
	m.G0 = e + 48
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(n)
	en = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eo
	cI = Fn2624(m, b+280, 7560, 8)
	a = m.M
	bu = base.F64_convert_i32_s(cI)
au:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = bu
	goto g
Y:
	if aF == 0 {
		goto g
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(n)
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ef
	cB = Fn2518(m, b+328)
	a = m.M
	if cB == 0 {
		goto g
	}
	goto n
ap:
	if bb == 6 {
		goto av
	}
	bt = float64(0)
aw:
	bu = bt
	goto au
ar:
	cH = *(*int32)(unsafe.Add(a, uint32(az)+4))
	H = *(*int64)(unsafe.Add(a, uint32(bc+cH)))
	if H == 0 {
		bL = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = bL
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = bL
		goto d
	}
	if !(18444492273895866367 < uint64(H)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = H
		goto d
	}
	if H&4398046511104 != 0 {
		Fn2513(m, e+32, H)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(H)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	goto d
at:
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(K))) = 4665051914793123840
	goto r
as:
	el = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = el
	em = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = em
	Fn1314(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 195
	dr = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dr))
	goto r
av:
	bt = float64(1)
	goto aw
o:
	if ai != 32 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = c
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bN
	ds = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = ds
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bO
	dt = *(*float64)(unsafe.Add(a, uint32(c)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = dt
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = h
	es = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bN
	ev = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bO
	Fn1452(m, b+752, b+168, b+152, b+136)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto c
Z:
	if aG == 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(n)
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = er
	cJ = Fn2518(m, b+264)
	a = m.M
	if cJ == 0 {
		goto c
	}
	goto o
ax:
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(n)
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ex
	Fn2643(m, b+960, b+248, 31232, 1467152)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = c
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bP
	du = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = du
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bQ
	dv = *(*float64)(unsafe.Add(a, uint32(c)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = dv
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = h
	ey = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bP
	eD = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bQ
	Fn1720(m, b+736, b+232, b+216, b+200, b+184)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto c
H:
	*(*int64)(unsafe.Add(a, uint32(q))) = 2
	bh = base.I32_trunc_sat_f64_u(u)
	if bh != 0 {
		goto ay
	}
	bx = float64(0)
az:
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = bx
	if bh == 0 {
		goto J
	}
	goto I
ay:
	bx = float64(1)
	goto az
l:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eQ
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = v
	aA = L & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(A)
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eS
	Fn2643(m, b+672, b+88, 69320, 1053224)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eU
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	if c1 != 0 {
		goto aA
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(aA)
	Fn2532(m, 42, 67560)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto e
K:
	if bR == 0 {
		goto f
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(A)
	cY = L & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(cY)
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eO
	cZ = Fn2518(m, b+104)
	a = m.M
	if cZ == 0 {
		goto f
	}
	goto l
aA:
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(A)
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eY
	Fn1562(m, b+656, b+72, 69320, b+56, 1081160, 1)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto f
L:
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = v
	bi = 1
	aB = L & bi
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(A)
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e2
	Fn1562(m, b+640, b+40, 67848, b+24, 1081232, bi)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if aB != 0 {
		goto C
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(aB)
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e4
	Fn2530(m, b+8)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto e
F:
	bj = int32(e5)
	m.G0 = b
	bk = *(*int32)(unsafe.Add(a, uint32(bj+4)))
	aC = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = b + 636
	bm = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if bm == 0 {
		goto s
	}
	if bl == 0 {
		goto s
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if c9 == bl {
		goto aB
	}
	aD = 0
aC:
	if aD != 0 {
		dz = *(*float64)(unsafe.Add(a, uint32(b)+3192))
		da = *(*int32)(unsafe.Add(a, uint32(b)+3188))
		db = *(*int32)(unsafe.Add(a, uint32(b)+3184))
		dc = *(*int32)(unsafe.Add(a, uint32(b)+3180))
		dd = *(*int32)(unsafe.Add(a, uint32(b)+3176))
		de = *(*int32)(unsafe.Add(a, uint32(b)+3172))
		dA = *(*float64)(unsafe.Add(a, uint32(b)+3160))
		df = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3159)))
		dg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3158)))
		aH = aD
		N = dA
		R = de
		S = dd
		T = dc
		U = db
		V = da
		aj = dz
		O = df
		W = dg
		ap = bk
		goto t
	}
	Fn21(m, aC, bk)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	aD = bm
	goto aC
D:
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bT
	*(*int64)(unsafe.Add(a, uint32(l0))) = bT
	goto E
}
func Fn532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, bh, b, ar, e, f, i, j, k, p, q, x, y, z, s, R int32
	var ac, ad, as, bi, bj, bk, c, bl, g, h, bm, bn, bo, bp, at, ae int32
	var au, o, av, bq, br, aw, af, ax, t, u, v, A, bs, bt, bu, S int32
	var T, bv, bw, bx, V, Z, aa, by, ag, ah, ay, az, bz, aA, aB, aC int32
	var bA, bB, aD, ai, aj, ab, aE, bC, bD, aF, bE, aG, bF, aH, aI, O int32
	var B, w, C, D, E, F, G, H, I, P, Q, J, K, ak, bG, bH int32
	var bI, bJ, bK, aJ, bL, aK, aL, bM, bN, bO, bP, bQ, bR, bS, bT, aM int32
	var aN, al, aO, aP, bU, am, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, aQ, aR, ca, cb int32
	var aS, l, an, cc, d, cd, ce, W, aT, ao, aU, aV, X, aW, ap, aX float64
	var cf, cg, ch, ci, Y, cj, U, aY, aq, aZ, a0, L, N, ck, cl, cm float64
	var cn float64
	var r, a1, co, a2, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, a3 int64
	var cA, cB, cC, a4, cD, cE, cF, a5, a6, a7, cG, cH, cI, cJ, a8, cK int64
	var a9, ba, bb, bc, bd, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV int64
	var cW, cX, cY, cZ, c0, c1, c2, be, c3, c4, c5, c6, bf, c7, c8, c9 int64
	var da, db, dc, dd, de, df, bg int64
	_, _, _, _ = bz, bB, bC, bI
	n = 0
	aS = float64(0)
	bh = m.G0
	b = bh - 2848
	m.G0 = b
	ar = -1
	e = n
	f = n
	i = n
	j = n
	l = aS
	k = n
	p = n
	q = n
	x = n
	y = n
	z = n
	s = n
	R = n
	ac = n
	ad = n
	an = aS
	as = n
j:
	if ar == 1 {
		O = e
		B = f
		w = i
		C = j
		L = l
		D = k
		E = p
		F = q
		G = x
		H = y
		I = z
		P = s
		Q = R
		J = ac
		K = ad
		N = an
		ak = as
		goto e
	}
	if 33030144 <= uint32(b+720) {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bi-(b+720)) < 131073 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2787)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2800)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2804)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2808)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2816)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2820)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+2840)) = an
	Fn935(m, b+720)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
f:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = r
	bk = *(*int32)(unsafe.Add(a, _consts[1]))
	c = bk + l1
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))))
	if bl != 1 {
		goto c
	}
	cc = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	if base.F64_ne(cc, float64(2)) != 0 {
		goto c
	}
	g = c + 4704
	h = c + 4696
	bm = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = uint8(bm)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = 0
	a1 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a1
	d = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = d
	co = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1632)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a1
	cd = *(*float64)(unsafe.Add(a, uint32(c)+1624))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = co
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = cd
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a2
	ce = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = ce
	if a2 != 9 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2787)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2800)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2804)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2808)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2816)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2820)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2840)) = d
	cp = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cq
	Fn1130(m, b+704, b+312)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
l:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if cv != 1 {
		goto m
	}
	at = b + 704
n:
	W = *(*float64)(unsafe.Add(a, uint32(at)))
	if base.F64_lt(base.F64_abs(W), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	au = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(W))
	o = R
p:
	av = au & 8772
	if av != 0 {
		goto q
	}
	aV = float64(0)
r:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+2787)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2800)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2804)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2808)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2816)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2820)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2840)) = d
	cy = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cz
	Fn2643(m, b+512, b+280, 88008, 1231640)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a3
	cA = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cA
	if a3 != 1 {
		goto s
	}
	aw = b + 704
t:
	X = *(*float64)(unsafe.Add(a, uint32(aw)))
	if base.F64_lt(base.F64_abs(X), float64(9.223372036854776e+18)) == 0 {
		goto u
	}
	ax = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(X))
	t = s
v:
	if ax&8772|av == 0 {
		aQ = g
		aR = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+2787)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2800)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2804)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2808)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = g
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a4
	cf = *(*float64)(unsafe.Add(a, uint32(c)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = cf
	u = c + 2752
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = u
	v = c + 2744
	*(*int32)(unsafe.Add(a, uint32(b)+2816)) = v
	A = b + 648
	*(*int32)(unsafe.Add(a, uint32(b)+2820)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+2840)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a4
	cD = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cD
	Fn2643(m, b+608, b+248, 67848, 1231712)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = d
	cE = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cF
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a5
	cg = *(*float64)(unsafe.Add(a, uint32(v)))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = cg
	if a5 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2787)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2800)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2804)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2808)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2816)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2820)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2840)) = d
	Fn2532(m, 42, 67560)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cb = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cb == 0 {
		goto x
	}
	de = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = df
y:
	m.G0 = b + 2848
	return
z:
	*(*int64)(unsafe.Add(a, uint32(aR))) = 4613937818241073152
	ca = 1
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(ca)
	goto c
g:
	goto z
a:
	bT = int32(m.ExcTag)
	dd = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bT == 0 {
		goto A
	}
	m.ExcPending = 1
B:
	return
e:
	if ak != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+2787)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+2800)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+2804)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2808)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2816)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2820)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+2840)) = N
	cR = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cS
	Fn2643(m, b+640, b+136, 87824, 1243520)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+2787)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+2800)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+2804)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2808)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2816)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2820)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+2840)) = N
	cT = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cY
	Fn858(m, b+384, l1, b+120, b+104, b+88)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
D:
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(I))) = 37
	*(*int32)(unsafe.Add(a, _consts[16])) = bJ + -1
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = N
	*(*float64)(unsafe.Add(a, uint32(D))) = L
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(w)
	if uint32(w&255) < 3 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+2787)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+2800)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+2804)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2808)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2816)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2820)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+2840)) = N
	bK = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[25]))
	if aJ == bK {
		goto d
	}
	if uint32(l1) < uint32(aJ) {
		goto E
	}
	bL = *(*int32)(unsafe.Add(a, _consts[26]))
	aK = int32(uint32(l1) >> 5)
	aL = bL + aK&134217472 + aK&224
	c1 = *(*int64)(unsafe.Add(a, uint32(aL)))
	c2 = *(*int64)(unsafe.Add(a, uint32(aL)+16))
	if c1&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(c2^-1) == 0 {
		goto d
	}
E:
	bM = *(*int32)(unsafe.Add(a, _consts[27]))
	bN = 1
	*(*uint8)(unsafe.Add(a, uint32(bM+int32(uint32(l1)>>9)))) = uint8(bN)
d:
	be = int64(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*int64)(unsafe.Add(a, uint32(B))) = be
	ck = *(*float64)(unsafe.Add(a, uint32(F)))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = ck
	if be != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+2787)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+2800)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+2804)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2808)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2816)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2820)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+2840)) = N
	Fn2532(m, 42, 67560)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+2787)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2800)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2804)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2808)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2816)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2820)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2840)) = d
	cr = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cs
	Fn2643(m, b+544, b+328, 32800, 1231568)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cu
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2787)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2800)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2804)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2808)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2816)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2820)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2840)) = d
	cw = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cx
	Fn1032(m, b+528, b+296)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	at = b + 528
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2787)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2800)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2804)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2808)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2816)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2820)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2840)) = d
	if 9218868437227405311 < base.I64_reinterpret_f64(W)&9223372036854775807 {
		ae = 0
		goto G
	}
	aT = float64(4.294967296e+09)
	ao = base.F64_copysign(base.F64_sub(W, base.F64_mul(base.F64_trunc(base.F64_mul(W, float64(2.3283064365386963e-10))), aT)), W)
	if base.F64_lt(ao, float64(0)) != 0 {
		goto H
	}
	aU = ao
I:
	ae = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aU))
G:
	au = ae
	o = ae
	goto p
H:
	aU = base.F64_add(ao, aT)
	goto I
q:
	aV = float64(1)
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2787)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2800)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2804)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2808)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2816)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2820)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2840)) = d
	cB = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cC
	Fn1032(m, b+496, b+264)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aw = b + 496
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2787)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2800)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2804)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2808)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2816)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2820)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2840)) = d
	if 9218868437227405311 < base.I64_reinterpret_f64(X)&9223372036854775807 {
		af = 0
		goto J
	}
	aW = float64(4.294967296e+09)
	ap = base.F64_copysign(base.F64_sub(X, base.F64_mul(base.F64_trunc(base.F64_mul(X, float64(2.3283064365386963e-10))), aW)), X)
	if base.F64_lt(ap, float64(0)) != 0 {
		goto K
	}
	aX = ap
L:
	af = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aX))
J:
	ax = af
	t = af
	goto v
K:
	aX = base.F64_add(ap, aW)
	goto L
w:
	a6 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a6
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+2787)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2800)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2804)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2808)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2816)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2820)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2840)) = d
	cG = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a6
	Fn1562(m, b+480, b+232, 67848, b+216, 1231784, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cJ
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+672)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a8
	ch = *(*float64)(unsafe.Add(a, uint32(c)+664))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+2787)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2800)) = k
	S = c + 672
	*(*int32)(unsafe.Add(a, uint32(b)+2804)) = S
	T = c + 664
	*(*int32)(unsafe.Add(a, uint32(b)+2808)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2816)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2820)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a8
	cK = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cK
	Fn2643(m, b+448, b+200, 72416, 1231856)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a9
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(S))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bb
	ci = *(*float64)(unsafe.Add(a, uint32(T)))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = ci
	if bb != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2787)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2800)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2804)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+2808)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2816)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2820)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2840)) = d
	Fn2532(m, 42, 67560)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
M:
	bc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bc
	bd = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+2787)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2800)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2804)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+2808)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2816)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2820)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2840)) = d
	cL = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bc
	Fn1562(m, b+432, b+184, 72416, b+168, 1231928, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cO
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2544)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	Y = *(*float64)(unsafe.Add(a, uint32(c)+2536))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = base.I64_extend_i32_u(V)
	Z = c + 2544
	aa = c + 2536
	if V == 1 {
		U = Y
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2787)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+2800)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+2804)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+2808)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2816)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2820)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2840)) = d
	cP = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cQ
	Fn1032(m, b+400, b+152)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+400))
	U = cj
N:
	if base.F64_lt(base.F64_abs(U), float64(9.223372036854776e+18)) == 0 {
		goto O
	}
	ah = e
	ay = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(U))
P:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	a0 = base.F64_convert_i32_s(ay | 4)
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = a0
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(az)
	*(*float64)(unsafe.Add(a, uint32(aa))) = a0
	bz = 0
	aA = *(*int32)(unsafe.Add(a, _consts[16]))
	aB = aA + az
	*(*int32)(unsafe.Add(a, _consts[16])) = aB
	aC = b + 616
	bA = *(*int32)(unsafe.Add(a, _consts[19]))
	if aA < bA {
		aG = aB
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = aC
	*(*uint8)(unsafe.Add(a, uint32(b)+2787)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+2800)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+2804)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+2808)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2816)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2820)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2840)) = d
	bB = 0
	aD = *(*int32)(unsafe.Add(a, _consts[16]))
	ai = *(*int32)(unsafe.Add(a, _consts[19]))
	if aD <= ai {
		aE = ai
		goto Q
	}
	aj = ai
R:
	if aj != 0 {
		goto S
	}
	ab = 8
T:
	if ab < aD {
		aj = ab
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = ab
	aE = ab
Q:
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[20]))
	aF = Fn931(m, bD, aE*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[20])) = aF
	if aF != 0 {
		goto U
	}
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2787)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+2800)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+2804)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+2808)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2816)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2820)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2840)) = d
	if 9218868437227405311 < base.I64_reinterpret_f64(U)&9223372036854775807 {
		ag = 0
		goto V
	}
	aY = float64(4.294967296e+09)
	aq = base.F64_copysign(base.F64_sub(U, base.F64_mul(base.F64_trunc(base.F64_mul(U, float64(2.3283064365386963e-10))), aY)), U)
	if base.F64_lt(aq, float64(0)) != 0 {
		goto W
	}
	aZ = aq
X:
	ag = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aZ))
V:
	ah = ag
	ay = ag
	goto P
W:
	aZ = base.F64_add(aq, aY)
	goto X
h:
	bF = *(*int32)(unsafe.Add(a, _consts[20]))
	aH = bF + aG*164 + -164
	aI = b + 348
	if aI == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	O = ah
	B = aC
	w = V
	C = Z
	L = Y
	D = aa
	E = S
	F = T
	G = u
	H = v
	I = A
	P = t
	Q = o
	J = g
	K = h
	N = d
	ak = 0
	goto e
U:
	bE = *(*int32)(unsafe.Add(a, _consts[16]))
	aG = bE
	goto h
S:
	ab = aj << 1
	goto T
Y:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	cZ = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cZ
	c0 = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c0
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+2787)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+2800)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+2804)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2808)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2816)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2820)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+2840)) = N
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c6
	Fn1562(m, b+368, b+72, 72416, b+56, 1243592, 1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bf
	cl = *(*float64)(unsafe.Add(a, uint32(H)))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = cl
	if bf != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+2787)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+2800)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+2804)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2808)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2816)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2820)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+2840)) = N
	Fn2532(m, 42, 67560)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto b
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+2787)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+2800)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+2804)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2808)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2816)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2820)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+2840)) = N
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = da
	Fn1562(m, b+352, b+40, 67848, b+24, 1243664, 1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if ak == 0 {
		aQ = J
		aR = K
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+2787)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+2800)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+2804)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2808)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2812)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2816)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2820)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+2824)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+2828)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+2840)) = N
	db = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dc
	Fn2530(m, b+8)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
A:
	aM = int32(dd)
	m.G0 = b
	aN = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	al = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = b + 348
	aP = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if aP == 0 {
		goto i
	}
	if aO == 0 {
		goto i
	}
	bU = *(*int32)(unsafe.Add(a, uint32(al)))
	if bU == aO {
		goto aa
	}
	am = 0
ab:
	if am != 0 {
		cm = *(*float64)(unsafe.Add(a, uint32(b)+2840))
		bV = *(*int32)(unsafe.Add(a, uint32(b)+2836))
		bW = *(*int32)(unsafe.Add(a, uint32(b)+2832))
		bX = *(*int32)(unsafe.Add(a, uint32(b)+2828))
		bY = *(*int32)(unsafe.Add(a, uint32(b)+2824))
		bZ = *(*int32)(unsafe.Add(a, uint32(b)+2820))
		b0 = *(*int32)(unsafe.Add(a, uint32(b)+2816))
		b1 = *(*int32)(unsafe.Add(a, uint32(b)+2812))
		b2 = *(*int32)(unsafe.Add(a, uint32(b)+2808))
		b3 = *(*int32)(unsafe.Add(a, uint32(b)+2804))
		b4 = *(*int32)(unsafe.Add(a, uint32(b)+2800))
		cn = *(*float64)(unsafe.Add(a, uint32(b)+2792))
		b5 = *(*int32)(unsafe.Add(a, uint32(b)+2788))
		b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2787)))
		b7 = *(*int32)(unsafe.Add(a, uint32(b)+2780))
		b8 = *(*int32)(unsafe.Add(a, uint32(b)+2776))
		ar = am
		e = b7
		f = b8
		i = b6
		j = b5
		l = cn
		k = b4
		p = b3
		q = b2
		x = b1
		y = b0
		z = bZ
		s = bY
		R = bX
		ac = bW
		ad = bV
		an = cm
		as = aN
		goto j
	}
	Fn21(m, al, aN)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	am = aP
	goto ab
x:
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	*(*int64)(unsafe.Add(a, uint32(l0))) = bg
	goto y
}
func Fn866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var db, b, dc, dd, de, df, dg, B, dh, aM, di, dj, k, dk, S, G int32
	var dl, l, aN, aO, dm, ac, T, H, dn, n, aP, aQ, do, ad, U, I int32
	var dp, o, aR, aS, dq, ae, V, J, dr, p, aT, aU, ds, af, dt, du int32
	var dv, aV, dw, aW, dx, dy, dz, dA, aX, dB, aY, dC, dD, dE, dF, dG int32
	var aZ, K, dH, dI, c, a0, am, dJ, dK, dL, a1, dM, dN, dO, dP, a2 int32
	var dQ, a3, dR, dS, a4, a5, a6, a7, a8, dT, dU, dV, dW, dX, dY, dZ int32
	var d0, d1, d2, a9, d3, ba, d4, d5, d6, d7, d8, W, L, d9, q, bb int32
	var bc, ea, X, Y, N, eb, r, bd, be, ec, ag, ed, ee, ef, eg, eh int32
	var bf, ei, bg, ej, ek, Z, O, el, s, bh, bi, em, ah, en, bj, eo int32
	var bk, ep, eq, er, es, bl, et, bm, eu, ev, ew, ex int32
	var d, ey, ez, eA, eB, eC, C, e, h, i, t, D, P, aa, ai, eD int64
	var eE, eF, eG, eH, eI, f, eJ, an, eK, eL, bn, bo, eM, eN, eO, eP int64
	var eQ, ao, eR, eS, bp, bq, eT, eU, eV, eW, eX, ap, eY, eZ, br, bs int64
	var e0, e1, e2, e3, e4, aq, e5, e6, bt, bu, e7, e8, e9, fa, fb, fc int64
	var fd, bv, bw, fe, ff, aj, bx, by, bz, bA, u, fg, fh, fi, fj, fk int64
	var fl, fm, fn, fo, fp, fq, fr, bB, v, fs, ft, fu, fv, fw, fx, fy int64
	var fz, bC, bD, fA, fB, fC, fD, ar, as, bE, fE, fF, fG, bF, E, bG int64
	var bH, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, bI, bJ int64
	var bK, w, fU, fV, fW, fX, fY, fZ, bL, bM, f0, f1, f2, f3, f4, f5 int64
	var f6, f7, bN, bO, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, bP, bQ int64
	var gi, gj, gk, gl, bR, gm, gn, gp, gq, gr, gs, at, bS, bT, bU, x int64
	var gt, gu, gv, gw, gx, gy, gz, gA, bV, bW, gB, gC, gD, gE, bX, bY int64
	var gF, gG, bZ, b0, b1, b2, b3, gH, gI, gJ, gK, gL, b4, b5, gM, gN int64
	var b6, gO, gP, gQ, gR, gS, gT, au, gU, gV, gW, gX, gY, b7, b8, gZ int64
	var g0, g1, g2, g3, g4, F, b9, ca, cb, cc, cd, ce, cf, y, g5, g6 int64
	var g7, g8, g9, ha, hb, hc, cg, ch, ci, cj, ck, hd, he, hf, hg, hh int64
	var Q, cl, cm, cn, co, cp, cq, z, hi, hj, hk, hl, hm, hn, ho, hp int64
	var cr, cs, hq, hr, ab, ct, cu, cv, cw, cx, A, hs, ht, hu, hv, hw int64
	var hx, hy, hz, cy, cz, cA, cB, cC, av, aw, ax, ay, az, cD, cE, cF int64
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, hA, hB, aA, aB, aC, aD int64
	var aE, aF, aG, aH, hC, hD, cQ, cR int64
	var hE, g, hF, j, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR float64
	var hS, hT, hU, hV, cS, cT, hW, hX, cU, aI, cV, cW, R, cX, aJ, cY float64
	var hY, hZ, h0, ak, cZ, c0, h1, h2, h3, h4, c1, h5, h6, h7, h8, al float64
	var c2, h9, c3, c4, c5, ia, ib, ic, id, c6, c7, c8, aK, c9, da, aL float64
	_, _ = df, dk
	db = m.G0
	b = db - 4160
	m.G0 = b
	if 33030144 <= uint32(b+2112) {
		goto o
	}
	dc = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dc-(b+2112)) < 131073 {
		goto o
	}
	Fn935(m, b+2112)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
o:
	d = 0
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
	ey = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ez
	Fn2643(m, b+2096, b+1552, 87840, 1219256)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(l5))) = eB
	df = 0
	dg = *(*int32)(unsafe.Add(a, _consts[4]))
	B = dg + 612
	dh = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = dh + l2
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	hE = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	C = 0
	e = eC
	g = hE
	h = C
	i = C
	t = C
	D = C
	P = C
	aa = C
	ai = C
y:
	di = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if di != 7 {
		goto z
	}
	hF = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(hF) == 0 {
		goto A
	}
z:
	eD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eI
	Fn2643(m, b+1920, b+1536, 87784, 1219328)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = f
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = eJ
	j = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	if f != 1 {
		goto B
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto b
	}
	if base.F64_eq(j, float64(11)) != 0 {
		goto b
	}
	if base.F64_eq(j, float64(14)) != 0 {
		goto b
	}
	if base.F64_eq(j, float64(15)) != 0 {
		goto b
	}
	if base.F64_eq(j, float64(1)) != 0 {
		goto p
	}
	if base.F64_eq(j, float64(27)) != 0 {
		goto q
	}
	if base.F64_eq(j, float64(5)) != 0 {
		goto c
	}
	if base.F64_ne(j, float64(6)) != 0 {
		goto e
	}
C:
	hA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hB
	Fn856(m, b+1920, l2, b+688)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	aA = e
	aL = g
	aB = h
	aC = i
	aD = t
	aE = D
	aF = P
	aG = aa
	aH = ai
r:
	hC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hD
	Fn2643(m, b+1920, b, 87808, 1220768)
	a = m.M
	ex = m.ExcPending
	if ex == 0 {
		cQ = *(*int64)(unsafe.Add(a, uint32(b)+1928))
		*(*int64)(unsafe.Add(a, uint32(b)+2104)) = cQ
		cR = *(*int64)(unsafe.Add(a, uint32(b)+1920))
		*(*int64)(unsafe.Add(a, uint32(b)+2096)) = cR
		*(*int64)(unsafe.Add(a, uint32(l5)+8)) = cQ
		*(*int64)(unsafe.Add(a, uint32(l5))) = cR
		e = aA
		g = aL
		h = aB
		i = aC
		t = aD
		D = aE
		P = aF
		aa = aG
		ai = aH
		goto y
	}
a:
	return
s:
	aA = cJ
	aL = da
	aB = cK
	aC = cL
	aD = cM
	aE = cN
	aF = cO
	aG = cP
	aH = 6
	goto r
t:
	cJ = cD
	da = c9
	cK = cE
	cL = cF
	cM = cG
	cN = cH
	cO = cI
	cP = 6
	goto s
f:
	cD = av
	c9 = aK
	cE = aw
	cF = ax
	cG = ay
	cH = az
	cI = 6
	goto t
u:
	cC = 6
	av = cz
	aK = c8
	aw = cA
	ax = cB
	ay = cC
	az = cC
	goto f
A:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = g
	ev = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ev == 0 {
		goto D
	}
	hy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hz
E:
	m.G0 = b + 4160
	return
F:
	ho = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = hp
	Fn2643(m, b+1920, b+976, 4488, 1220624)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = cs
	hq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cr
	Fn207(m, b+1920, l2, b+960, b+944)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if P == 6 {
		ct = e
		c7 = g
		cu = h
		cv = i
		cw = t
		cx = D
		goto G
	}
	es = 0
	bl = Fn2512(m, es, 6)
	a = m.M
	et = *(*int32)(unsafe.Add(a, _consts[1]))
	bm = bl + et
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(bm))) = B
	ab = 6
	ct = ab
	c7 = base.F64_convert_i32_u(bl)
	cu = ab
	cv = ab
	cw = ab
	cx = ab
G:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = A
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = A
	hu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hx
	Fn866(m, b+1920, b+928, l2, b+912, b+896, b+880, b+864)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	av = ct
	aK = c7
	aw = cu
	ax = cv
	ay = cw
	az = cx
	goto f
H:
	hb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = hc
	Fn2643(m, b+1920, b+1136, 87936, 1220552)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ch
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ci
	cj = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cg
	Z = b + 1120
	O = b + 1104
	el = m.G0
	s = el - 32
	m.G0 = s
	ck = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	if ck != 1 {
		goto I
	}
	hd = *(*int64)(unsafe.Add(a, uint32(O)+8))
	ia = *(*float64)(unsafe.Add(a, uint32(Z)))
	ib = *(*float64)(unsafe.Add(a, uint32(O)))
	ah = base.B2i32(hd == 1) & base.F64_eq(ia, ib)
g:
	m.G0 = s + 32
	if ah == 0 {
		aA = e
		aL = g
		aB = h
		aC = i
		aD = t
		aE = D
		aF = P
		aG = aa
		aH = ai
		goto r
	}
	if aa == 6 {
		cl = e
		c6 = g
		cm = h
		cn = i
		co = t
		cp = D
		cq = P
		goto J
	}
	en = 0
	bj = Fn2512(m, en, 6)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, _consts[1]))
	bk = bj + eo
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(bk))) = B
	Q = 6
	cl = Q
	c6 = base.F64_convert_i32_u(bj)
	cm = Q
	cn = Q
	co = Q
	cp = Q
	cq = Q
J:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = z
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = z
	hk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = hn
	Fn866(m, b+1920, b+1088, l2, b+1072, b+1056, b+1040, b+1024)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	cD = cl
	c9 = c6
	cE = cm
	cF = cn
	cG = co
	cH = cp
	cI = cq
	goto t
K:
	gz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gA
	Fn2643(m, b+1920, b+1488, 4488, 1220192)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bW
	gB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bV
	Fn207(m, b+1920, l2, b+1472, b+1456)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gE
	Fn2643(m, b+1920, b+1440, 87856, 1220264)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bX
	gF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gG
	Fn2643(m, b+1920, b+1424, 87936, 1220336)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = b0
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = b1
	b2 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bZ
	W = b + 1408
	L = b + 1392
	d9 = m.G0
	q = d9 - 32
	m.G0 = q
	b3 = *(*int64)(unsafe.Add(a, uint32(W)+8))
	if b3 != 1 {
		goto L
	}
	gH = *(*int64)(unsafe.Add(a, uint32(L)+8))
	h1 = *(*float64)(unsafe.Add(a, uint32(W)))
	h2 = *(*float64)(unsafe.Add(a, uint32(L)))
	X = base.B2i32(gH == 1) & base.F64_eq(h1, h2)
h:
	m.G0 = q + 32
	if X != 0 {
		goto M
	}
	if X != 0 {
		goto N
	}
	c1 = float64(1)
O:
	al = c1
P:
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = al
	c2 = float64(0)
	if base.F64_gt(al, c2)|base.F64_lt(al, c2) != 0 {
		goto Q
	}
	gT = int64(*(*uint8)(unsafe.Add(a, uint32(aM)+4016)))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gT
	h9 = *(*float64)(unsafe.Add(a, uint32(aM)+4008))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = h9
Q:
	au = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = au
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = gU
	if 1 < uint64(au+-1) {
		goto R
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	c4 = float64(0)
	if base.F64_gt(c3, c4)|base.F64_lt(c3, c4) != 1 {
		goto i
	}
v:
	if ai == 6 {
		b9 = e
		c5 = g
		ca = h
		cb = i
		cc = t
		cd = D
		ce = P
		cf = aa
		goto S
	}
	eh = 0
	bf = Fn2512(m, eh, 6)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, _consts[1]))
	bg = bf + ei
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(bg))) = B
	F = 6
	b9 = F
	c5 = base.F64_convert_i32_u(bf)
	ca = F
	cb = F
	cc = F
	cd = F
	ce = F
	cf = F
S:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = y
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = y
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ha
	Fn866(m, b+1920, b+1248, l2, b+1232, b+1216, b+1200, b+1184)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	cJ = b9
	da = c5
	cK = ca
	cL = cb
	cM = cc
	cN = cd
	cO = ce
	cP = cf
	goto s
c:
	gg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gh
	Fn2643(m, b+1920, b+560, 4488, 1219976)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bQ
	gi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bP
	Fn207(m, b+1920, l2, b+544, b+528)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	gk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gl
	Fn2643(m, b+1920, b+512, 87784, 1220048)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bR
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gm
	if bR != 1 {
		goto T
	}
	hZ = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	if base.F64_eq(hZ, float64(5)) != 0 {
		ak = float64(0)
		goto U
	}
T:
	gn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gp
	Fn2643(m, b+2000, b+496, 87784, 1220120)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	h0 = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	ak = base.F64_convert_i32_u(base.B2i32(gq != 1) | base.F64_ne(h0, float64(27)))
U:
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = ak
	cZ = float64(0)
	if base.F64_gt(ak, cZ)|base.F64_lt(ak, cZ) != 0 {
		goto V
	}
	gr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gs
	Fn856(m, b+1920, l2, b+480)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
V:
	if t == 6 {
		bS = e
		c0 = g
		bT = h
		bU = i
		goto W
	}
	d2 = 0
	a9 = Fn2512(m, d2, 6)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, _consts[1]))
	ba = a9 + d3
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(ba))) = B
	at = 6
	bS = at
	c0 = base.F64_convert_i32_u(a9)
	bT = at
	bU = at
W:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = x
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = x
	gv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gy
	Fn866(m, b+1920, b+464, l2, b+448, b+432, b+416, b+400)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	cz = bS
	c8 = c0
	cA = bT
	cB = bU
	goto u
q:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if f0 == 1 {
		a4 = b + 2064
		goto X
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f2
	Fn1032(m, b+1920, b+672)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	a4 = b + 1920
X:
	R = *(*float64)(unsafe.Add(a, uint32(a4)))
	if base.F64_lt(base.F64_abs(R), float64(9.223372036854776e+18)) == 0 {
		goto Y
	}
	a6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(R))
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 2
	a7 = 1
	a8 = int32(uint32(a6)>>(uint(a7)%32)) & a7
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_u(a8)
	if a8 == 0 {
		goto c
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f4
	Fn2643(m, b+1920, b+656, 87856, 1219760)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = f5
	hY = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = hY
	f6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f7
	Fn2643(m, b+1920, b+640, 68448, 1219832)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bN
	f8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f9
	Fn2643(m, b+1952, b+624, 87976, 1219904)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gf
	Fn901(m, b+1920, l2, b+608, b+592, b+576)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto c
w:
	cz = bL
	c8 = cW
	cA = bM
	cB = 6
	goto u
p:
	fy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fz
	Fn2643(m, b+1920, b+384, 4488, 1219472)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bD
	fA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bC
	Fn207(m, b+1920, l2, b+368, b+352)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fD
	Fn2643(m, b+1920, b+336, 87856, 1219544)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ar
	Fn2643(m, b+1920, b+320, 97232, 1219616)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bE
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = fE
	aZ = base.I32_wrap_i64(bE)
	if aZ != 33 {
		goto aa
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fG
	K = b + 1808
	dH = 0
	dI = m.G0
	c = dI - 48
	m.G0 = c
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	hW = *(*float64)(unsafe.Add(a, uint32(b+304)))
	am = a0 + base.I32_trunc_sat_f64_u(hW)
	dJ = *(*int32)(unsafe.Add(a, uint32(am)))
	if dJ == dH {
		goto ab
	}
	dK = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if dK != 0 {
		goto ac
	}
ab:
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bF
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bF
d:
	bH = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bH
	fH = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fH
	a1 = base.I32_wrap_i64(bH)
	if a1 == 33 {
		goto ad
	}
	if a1 != 6 {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(K))) = 4665034322607079424
x:
	m.G0 = c + 48
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fL
	dM = Fn2624(m, b+288, 7560, 8)
	a = m.M
	aI = base.F64_convert_i32_s(dM)
af:
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = aI
	if base.F64_eq(aI, float64(0)) != 0 {
		goto ag
	}
	fM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fN
	Fn2643(m, b+1984, b+272, 4488, 1219688)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fT
	Fn852(m, b+1920, l2, b+256, b+240, b+224)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
ag:
	if i == 6 {
		bJ = e
		cV = g
		bK = h
		goto ah
	}
	dP = 0
	a2 = Fn2512(m, dP, 6)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, _consts[1]))
	a3 = a2 + dQ
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(a3))) = B
	bI = 6
	bJ = bI
	cV = base.F64_convert_i32_u(a2)
	bK = bI
ah:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = w
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	fW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fZ
	Fn866(m, b+1920, b+208, l2, b+192, b+176, b+160, b+144)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	bL = bJ
	cW = cV
	bM = bK
	goto w
b:
	fm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fn
	Fn2643(m, b+2048, b+128, 4488, 1219400)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fr
	Fn525(m, b+1920, l2, float64(4), b+112, b+96)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if h == 6 {
		bB = e
		cT = g
		goto ai
	}
	dA = 0
	aX = Fn2512(m, dA, 6)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = aX + dB
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(aY))) = B
	bB = 6
	cT = base.F64_convert_i32_u(aX)
ai:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = v
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	fu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fx
	Fn866(m, b+1920, b+80, l2, b+64, b+48, b+32, b+16)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bL = bB
	cW = cT
	bM = 6
	goto w
e:
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = an
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eL
	bn = 4628011567076605952
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = an
	S = b + 1520
	G = b + 1504
	dl = m.G0
	l = dl - 32
	m.G0 = l
	bo = *(*int64)(unsafe.Add(a, uint32(S)+8))
	if bo != an {
		goto aj
	}
	eM = *(*int64)(unsafe.Add(a, uint32(G)+8))
	hG = *(*float64)(unsafe.Add(a, uint32(S)))
	hH = *(*float64)(unsafe.Add(a, uint32(G)))
	ac = base.B2i32(eM == 1) & base.F64_eq(hG, hH)
j:
	m.G0 = l + 32
	if ac != 0 {
		goto K
	}
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ao
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eS
	bp = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ao
	T = b + 1168
	H = b + 1152
	dn = m.G0
	n = dn - 32
	m.G0 = n
	bq = *(*int64)(unsafe.Add(a, uint32(T)+8))
	if bq != ao {
		goto ak
	}
	eT = *(*int64)(unsafe.Add(a, uint32(H)+8))
	hK = *(*float64)(unsafe.Add(a, uint32(T)))
	hL = *(*float64)(unsafe.Add(a, uint32(H)))
	ad = base.B2i32(eT == 1) & base.F64_eq(hK, hL)
k:
	m.G0 = n + 32
	if ad != 0 {
		goto H
	}
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ap
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eZ
	br = 4629137466983448576
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ap
	U = b + 1008
	I = b + 992
	dp = m.G0
	o = dp - 32
	m.G0 = o
	bs = *(*int64)(unsafe.Add(a, uint32(U)+8))
	if bs != ap {
		goto al
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(I)+8))
	hO = *(*float64)(unsafe.Add(a, uint32(U)))
	hP = *(*float64)(unsafe.Add(a, uint32(I)))
	ae = base.B2i32(e0 == 1) & base.F64_eq(hO, hP)
l:
	m.G0 = o + 32
	if ae != 0 {
		goto F
	}
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aq
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = e6
	bt = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aq
	V = b + 848
	J = b + 832
	dr = m.G0
	p = dr - 32
	m.G0 = p
	bu = *(*int64)(unsafe.Add(a, uint32(V)+8))
	if bu != aq {
		goto am
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(J)+8))
	hS = *(*float64)(unsafe.Add(a, uint32(V)))
	hT = *(*float64)(unsafe.Add(a, uint32(J)))
	af = base.B2i32(e7 == 1) & base.F64_eq(hS, hT)
m:
	m.G0 = p + 32
	if af == 0 {
		goto an
	}
	fc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fd
	Fn2643(m, b+1920, b+816, 4488, 1220696)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bw
	fe = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bv
	Fn207(m, b+1920, l2, b+800, b+784)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
an:
	if D == 6 {
		bx = e
		cS = g
		by = h
		bz = i
		bA = t
		goto ao
	}
	dv = 0
	aV = Fn2512(m, dv, 6)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = aV + dw
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(aW))) = B
	aj = 6
	bx = aj
	cS = base.F64_convert_i32_u(aV)
	by = aj
	bz = aj
	bA = aj
ao:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = u
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = u
	fi = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fl
	Fn866(m, b+1920, b+768, l2, b+752, b+736, b+720, b+704)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	av = bx
	aK = cS
	aw = by
	ax = bz
	ay = bA
	az = 6
	goto f
B:
	k = base.I32_trunc_sat_f64_u(j)
	dk = base.B2i32(base.I32_wrap_i64(f) != 1)
	if base.I32_wrap_i64(f) != 1 {
		goto ap
	}
	if k == 0 {
		goto b
	}
ap:
	if base.I32_wrap_i64(f) != 1 {
		goto aq
	}
	if k == 11 {
		goto b
	}
aq:
	if base.I32_wrap_i64(f) != 1 {
		goto ar
	}
	if k == 14 {
		goto b
	}
ar:
	if base.I32_wrap_i64(f) != 1 {
		goto as
	}
	if k == 15 {
		goto b
	}
as:
	if base.I32_wrap_i64(f) != 1 {
		goto at
	}
	if k == 1 {
		goto p
	}
at:
	if base.I32_wrap_i64(f) != 1 {
		goto au
	}
	if k == 27 {
		goto q
	}
au:
	if base.I32_wrap_i64(f) != 1 {
		goto av
	}
	if k == 5 {
		goto c
	}
av:
	if base.I32_wrap_i64(f) != 1 {
		goto e
	}
	if k == 6 {
		goto C
	}
	goto e
aj:
	aN = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aO = base.I32_wrap_i64(bo)
	if aO&-129 != 67 {
		goto aw
	}
	if aN&-129 == 67 {
		eN = *(*int64)(unsafe.Add(a, uint32(S)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+24)) = eN
		eO = *(*int64)(unsafe.Add(a, uint32(S)))
		*(*int64)(unsafe.Add(a, uint32(l)+16)) = eO
		eP = *(*int64)(unsafe.Add(a, uint32(G)))
		*(*int64)(unsafe.Add(a, uint32(l))) = eP
		eQ = *(*int64)(unsafe.Add(a, uint32(G)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = eQ
		dm = Fn2625(m, l+16, l)
		a = m.M
		ac = dm
		goto j
	}
aw:
	if aO != aN {
		ac = 0
		goto j
	}
	hI = *(*float64)(unsafe.Add(a, uint32(S)))
	hJ = *(*float64)(unsafe.Add(a, uint32(G)))
	ac = base.B2i32(base.I32_trunc_sat_f64_u(hI) == base.I32_trunc_sat_f64_u(hJ))
	goto j
ak:
	aP = *(*int32)(unsafe.Add(a, uint32(H)+8))
	aQ = base.I32_wrap_i64(bq)
	if aQ&-129 != 67 {
		goto ax
	}
	if aP&-129 == 67 {
		eU = *(*int64)(unsafe.Add(a, uint32(T)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+24)) = eU
		eV = *(*int64)(unsafe.Add(a, uint32(T)))
		*(*int64)(unsafe.Add(a, uint32(n)+16)) = eV
		eW = *(*int64)(unsafe.Add(a, uint32(H)))
		*(*int64)(unsafe.Add(a, uint32(n))) = eW
		eX = *(*int64)(unsafe.Add(a, uint32(H)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = eX
		do = Fn2625(m, n+16, n)
		a = m.M
		ad = do
		goto k
	}
ax:
	if aQ != aP {
		ad = 0
		goto k
	}
	hM = *(*float64)(unsafe.Add(a, uint32(T)))
	hN = *(*float64)(unsafe.Add(a, uint32(H)))
	ad = base.B2i32(base.I32_trunc_sat_f64_u(hM) == base.I32_trunc_sat_f64_u(hN))
	goto k
al:
	aR = *(*int32)(unsafe.Add(a, uint32(I)+8))
	aS = base.I32_wrap_i64(bs)
	if aS&-129 != 67 {
		goto ay
	}
	if aR&-129 == 67 {
		e1 = *(*int64)(unsafe.Add(a, uint32(U)+8))
		*(*int64)(unsafe.Add(a, uint32(o)+24)) = e1
		e2 = *(*int64)(unsafe.Add(a, uint32(U)))
		*(*int64)(unsafe.Add(a, uint32(o)+16)) = e2
		e3 = *(*int64)(unsafe.Add(a, uint32(I)))
		*(*int64)(unsafe.Add(a, uint32(o))) = e3
		e4 = *(*int64)(unsafe.Add(a, uint32(I)+8))
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = e4
		dq = Fn2625(m, o+16, o)
		a = m.M
		ae = dq
		goto l
	}
ay:
	if aS != aR {
		ae = 0
		goto l
	}
	hQ = *(*float64)(unsafe.Add(a, uint32(U)))
	hR = *(*float64)(unsafe.Add(a, uint32(I)))
	ae = base.B2i32(base.I32_trunc_sat_f64_u(hQ) == base.I32_trunc_sat_f64_u(hR))
	goto l
am:
	aT = *(*int32)(unsafe.Add(a, uint32(J)+8))
	aU = base.I32_wrap_i64(bu)
	if aU&-129 != 67 {
		goto az
	}
	if aT&-129 == 67 {
		e8 = *(*int64)(unsafe.Add(a, uint32(V)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+24)) = e8
		e9 = *(*int64)(unsafe.Add(a, uint32(V)))
		*(*int64)(unsafe.Add(a, uint32(p)+16)) = e9
		fa = *(*int64)(unsafe.Add(a, uint32(J)))
		*(*int64)(unsafe.Add(a, uint32(p))) = fa
		fb = *(*int64)(unsafe.Add(a, uint32(J)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = fb
		ds = Fn2625(m, p+16, p)
		a = m.M
		af = ds
		goto m
	}
az:
	if aU != aT {
		af = 0
		goto m
	}
	hU = *(*float64)(unsafe.Add(a, uint32(V)))
	hV = *(*float64)(unsafe.Add(a, uint32(J)))
	af = base.B2i32(base.I32_trunc_sat_f64_u(hU) == base.I32_trunc_sat_f64_u(hV))
	goto m
aa:
	if aZ == 6 {
		goto aA
	}
	cU = float64(0)
aB:
	aI = cU
	goto af
ac:
	dL = *(*int32)(unsafe.Add(a, uint32(am)+4))
	E = *(*int64)(unsafe.Add(a, uint32(a0+dL)))
	if E == 0 {
		bG = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = bG
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = bG
		goto d
	}
	if !(18444492273895866367 < uint64(E)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = E
		goto d
	}
	if E&4398046511104 != 0 {
		Fn2513(m, c+32, E)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto d
ae:
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(K))) = 4665051914793123840
	goto x
ad:
	fI = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fJ
	Fn1314(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 195
	hX = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(hX))
	goto x
aA:
	cU = float64(1)
	goto aB
Y:
	if 9218868437227405311 < base.I64_reinterpret_f64(R)&9223372036854775807 {
		a5 = 0
		goto aC
	}
	cX = float64(4.294967296e+09)
	aJ = base.F64_copysign(base.F64_sub(R, base.F64_mul(base.F64_trunc(base.F64_mul(R, float64(2.3283064365386963e-10))), cX)), R)
	if base.F64_lt(aJ, float64(0)) != 0 {
		goto aD
	}
	cY = aJ
aE:
	a5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cY))
aC:
	a6 = a5
	goto Z
aD:
	cY = base.F64_add(aJ, cX)
	goto aE
M:
	b4 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = b4
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = b4
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gN
	Y = b + 1376
	N = b + 1360
	eb = m.G0
	r = eb - 32
	m.G0 = r
	b6 = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if b6 != 1 {
		goto aF
	}
	gO = *(*int64)(unsafe.Add(a, uint32(N)+8))
	h5 = *(*float64)(unsafe.Add(a, uint32(Y)))
	h6 = *(*float64)(unsafe.Add(a, uint32(N)))
	ag = base.B2i32(gO == 1) & base.F64_eq(h5, h6)
n:
	m.G0 = r + 32
	al = base.F64_convert_i32_s(ag)
	goto P
L:
	bb = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bc = base.I32_wrap_i64(b3)
	if bc&-129 != 67 {
		goto aG
	}
	if bb&-129 == 67 {
		gI = *(*int64)(unsafe.Add(a, uint32(W)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+24)) = gI
		gJ = *(*int64)(unsafe.Add(a, uint32(W)))
		*(*int64)(unsafe.Add(a, uint32(q)+16)) = gJ
		gK = *(*int64)(unsafe.Add(a, uint32(L)))
		*(*int64)(unsafe.Add(a, uint32(q))) = gK
		gL = *(*int64)(unsafe.Add(a, uint32(L)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = gL
		ea = Fn2625(m, q+16, q)
		a = m.M
		X = ea
		goto h
	}
aG:
	if bc != bb {
		X = 0
		goto h
	}
	h3 = *(*float64)(unsafe.Add(a, uint32(W)))
	h4 = *(*float64)(unsafe.Add(a, uint32(L)))
	X = base.B2i32(base.I32_trunc_sat_f64_u(h3) == base.I32_trunc_sat_f64_u(h4))
	goto h
N:
	c1 = float64(0)
	goto O
aF:
	bd = *(*int32)(unsafe.Add(a, uint32(N)+8))
	be = base.I32_wrap_i64(b6)
	if be&-129 != 67 {
		goto aH
	}
	if bd&-129 == 67 {
		gP = *(*int64)(unsafe.Add(a, uint32(Y)+8))
		*(*int64)(unsafe.Add(a, uint32(r)+24)) = gP
		gQ = *(*int64)(unsafe.Add(a, uint32(Y)))
		*(*int64)(unsafe.Add(a, uint32(r)+16)) = gQ
		gR = *(*int64)(unsafe.Add(a, uint32(N)))
		*(*int64)(unsafe.Add(a, uint32(r))) = gR
		gS = *(*int64)(unsafe.Add(a, uint32(N)+8))
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = gS
		ec = Fn2625(m, r+16, r)
		a = m.M
		ag = ec
		goto n
	}
aH:
	if be != bd {
		ag = 0
		goto n
	}
	h7 = *(*float64)(unsafe.Add(a, uint32(Y)))
	h8 = *(*float64)(unsafe.Add(a, uint32(N)))
	ag = base.B2i32(base.I32_trunc_sat_f64_u(h7) == base.I32_trunc_sat_f64_u(h8))
	goto n
i:
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gY
	Fn2643(m, b+1968, b+1328, 91752, 1220408)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = b7
	Fn2643(m, b+1936, b+1312, 91768, 1220480)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = g4
	Fn1713(m, b+1920, b+1296, b+1280, b+1264)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	goto v
R:
	if au == 0 {
		goto i
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gW
	ed = Fn2518(m, b+1344)
	a = m.M
	if ed != 0 {
		goto v
	}
	goto i
I:
	bh = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bi = base.I32_wrap_i64(ck)
	if bi&-129 != 67 {
		goto aI
	}
	if bh&-129 == 67 {
		he = *(*int64)(unsafe.Add(a, uint32(Z)+8))
		*(*int64)(unsafe.Add(a, uint32(s)+24)) = he
		hf = *(*int64)(unsafe.Add(a, uint32(Z)))
		*(*int64)(unsafe.Add(a, uint32(s)+16)) = hf
		hg = *(*int64)(unsafe.Add(a, uint32(O)))
		*(*int64)(unsafe.Add(a, uint32(s))) = hg
		hh = *(*int64)(unsafe.Add(a, uint32(O)+8))
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = hh
		em = Fn2625(m, s+16, s)
		a = m.M
		ah = em
		goto g
	}
aI:
	if bi != bh {
		ah = 0
		goto g
	}
	ic = *(*float64)(unsafe.Add(a, uint32(Z)))
	id = *(*float64)(unsafe.Add(a, uint32(O)))
	ah = base.B2i32(base.I32_trunc_sat_f64_u(ic) == base.I32_trunc_sat_f64_u(id))
	goto g
D:
	cy = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cy
	*(*int64)(unsafe.Add(a, uint32(l0))) = cy
	goto E
}
func Fn1066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bz, bA, dq, dr, ds, dt, du, ap, dv, dw, dx, bB, aq, dy, dz, bC int64
	var bD, ar, bE, as, bF, bG, H, bH, bI, bJ, dA, dB, dC, bK, at, dD int64
	var dE, bL, bM, au, bN, av, bO, bP, I, bQ, bR, bS, dF, bT, J, dG int64
	var dH, dI, dJ, k, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int64
	var dW, aw, bU, dX, dY, dZ, d0, bV, d1, d2, d3, bW, bX, bY, ax, d4 int64
	var d5, d6, d7, K, d8, d9, ea, eb, bZ, ec, ed, ee, ef, eg, eh, ei int64
	var ej, ek, b0, el, em, en, L, eo, ep, eq, er, b1, es, N, et, eu int64
	var ev, ew, b2, ex, ey, ez, b3, b4, eA, eB, eC, eD, l, b5, eE, eF int64
	var b6, eG, eH, eI, O, eJ, eK, eL, eM, b7, eN, P, eO, eP, eQ, eR int64
	var b8, eS int64
	var eT, b, b9, eU, eV, eW, n, ay, o, ca, cb, cc, eX, p, y, eY int32
	var eZ, e0, az, e1, cd, aA, Q, e2, e3, ce, e4, e5, e6, e7, cf, cg int32
	var aB, R, e8, e9, fa, ch, fb, q, z, fc, fd, fe, aC, ff, ci, aD int32
	var S, fg, fh, cj, fi, fj, fk, fl, r, ck, cl, aE, aF, T, U, V int32
	var fm, cm, fn, cn, fo, fp, aG, aH, co, aI, aJ, cp, fq, cq, s, cr int32
	var fr, cs, fs, ct, ft, cu, cv, aK, W, fu, fv, fw, fx, c, fy, cw int32
	var X, cx, cy, fz, Y, Z, aL, aM, aN, cz, cA, fA, cB, fB, aO, aa int32
	var ab, aP, aQ, aR, cC, cD, fC, fD, aS, fE, cE, fF, aT, cF, cG, cH int32
	var fG, fH, ac, ad, aU, aV, aW, cI, cJ, fI, cK, fJ, aX, ae, aY, h int32
	var i, cL, fK, af, ag, A, cM, cN, B, aZ, cO, cP, a0, cQ, cR, cS int32
	var e, cT, cU, a1, a2, a3, fL, cV, a4, cW, fM, fN, fO, fP, fQ, cX int32
	var cY, cZ, a5, a6, C, ah, a7, fR, fS, c0, t, ai, a8, a9, ba, c1 int32
	var c2, fT, fU, bb, fV, bc, bd, c3, be, fW, bf, bg, c4, c5, c6, c7 int32
	var c8, D, E, F, G, bh, fX, fY, fZ, f0, c9, da, db, f1, dc, dd int32
	var bi, f2, de, u, aj, bj, bk, bl, df, dg, f3, f4, bm, f5, dh, bn int32
	var di, bo, ak, bp, f6, f, dj, v, al, bq, br, bs, dk, dl, f7, f8 int32
	var bt, f9 int32
	var ga, gb, gc, bu, bv, bw, dm, bx, dn, by, do, am, g, w, gd, ge float64
	var an, x, d, gf, gg, gh, j, gi, gj, dp, gk, gl, gm, gn, ao, gp float64
	var gq, gr, gs float64
	_, _, _, _, _, _ = eZ, e4, e7, fd, fi, fl
	bz = 0
	eT = m.G0
	b = eT - 976
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b9 = base.I32_wrap_i64(bA)
	switch b9 {
	case 0:
		goto N
	case 1, 2, 3, 4, 5, 6:
		goto p
	case 7:
		goto O
	default:
	}
	if b9 == 67 {
		J = bA
		goto g
	}
p:
	dq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dq&4294967167 != 67 {
		goto P
	}
	dr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ds
Q:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ap
	dv = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(l1))) = dv
	if base.I32_wrap_i64(ap) != 195 {
		J = ap
		goto g
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	gb = *(*float64)(unsafe.Add(a, uint32(l1)))
	ay = base.I32_trunc_sat_f64_u(gb)
	o = *(*int32)(unsafe.Add(a, uint32(n+ay)))
	ca = o << 1
	cb = ca + 6
	if uint32(cb) < 8193 {
		goto R
	}
	cc = 67
	eX = m.G0
	p = eX - 32
	m.G0 = p
	y = cb
q:
	eY = *(*int32)(unsafe.Add(a, _consts[25]))
	if eY != 0 {
		goto S
	}
	Fn2536(m)
	a = m.M
	goto q
g:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s&-129 == 67 {
		goto c
	}
	if s < 6 {
		goto c
	}
	gc = *(*float64)(unsafe.Add(a, uint32(l2)))
	cr = 0
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(gc) != cr) == cr {
		goto c
	}
	dG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dH
	dI = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dI
	dJ = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dJ
	Fn1195(m, b+960, b+688, b+672)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+960))
	k = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if k == 1 {
		goto h
	}
	if base.I32_wrap_i64(k) != 6 {
		goto T
	}
	cs = base.I32_trunc_sat_f64_u(bu)
	if cs != 62856 {
		ct = cs
		goto r
	}
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dP
	Fn1243(m, l0, b+96, b+80, b+64)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
i:
	m.G0 = b + 976
	return
O:
	ga = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ga) != 0 {
		goto p
	}
	Fn2532(m, 42, 38160)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn2532(m, 42, 38160)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
P:
	dt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = du
	Fn1013(m, b+960, b+704)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto Q
j:
	*(*int32)(unsafe.Add(a, uint32(n+r))) = o
	if o == 0 {
		goto s
	}
	ck = o & 3
	if uint32(o) < 4 {
		aH = 0
		goto U
	}
	cl = 0
	aE = r
	aF = ay
V:
	T = n + aE
	U = 4
	V = n + aF
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(V+U))))
	*(*uint16)(unsafe.Add(a, uint32(T+U))) = uint16(fm)
	cm = 6
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(V+5))))
	*(*uint16)(unsafe.Add(a, uint32(T+cm))) = uint16(fn)
	cn = 8
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(V+cm))))
	*(*uint16)(unsafe.Add(a, uint32(T+cn))) = uint16(fo)
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(V+7))))
	*(*uint16)(unsafe.Add(a, uint32(T+10))) = uint16(fp)
	aG = cl + U
	if o&-4 != aG {
		cl = aG
		aE = aE + cn
		aF = aF + U
		goto V
	}
	if ck == 0 {
		goto s
	}
	aH = aG
U:
	co = 4
	aI = aH + ay + n + co
	aJ = r + aH<<1 + n + co
	cp = ck
W:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(fq)
	cq = cp + -1
	if cq != 0 {
		aI = aI + 1
		aJ = aJ + 2
		cp = cq
		goto W
	}
s:
	bT = 67
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bT
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(r)
	J = bT
	goto g
R:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ca+13)>>3))+uint32(_consts[30]))))
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(cf<<1)+uint32(_consts[10]))))
	aB = cf * 12
	R = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[11])))
	e8 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[12])))
	if uint32(e8) <= uint32(R) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[11]))) = R + cg
	e9 = *(*int32)(unsafe.Add(a, _consts[13]))
	fa = 67
	*(*uint8)(unsafe.Add(a, uint32(e9+int32(uint32(R)>>4)))) = uint8(fa)
	r = R
	goto j
Y:
	r = ce
	goto j
Z:
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(p+16))) = e5
	*(*int32)(unsafe.Add(a, uint32(p))) = y
	dA = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = int64(uint64(dA) >> 20)
	e6 = *(*int32)(unsafe.Add(a, _consts[33]))
	e7 = Fn2506(m, e6, 33561962, p)
	a = m.M
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = p + 32
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[11]))) = Q + cd
	e3 = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*uint8)(unsafe.Add(a, uint32(e3+int32(uint32(Q)>>4)))) = uint8(cc)
	ce = Q
	goto t
S:
	eZ = 0
	dw = *(*int64)(unsafe.Add(a, _consts[34]))
	dx = *(*int64)(unsafe.Add(a, _consts[35]))
	bB = dw + dx
	aq = int64(*(*uint32)(unsafe.Add(a, _consts[36])))
	dy = *(*int64)(unsafe.Add(a, _consts[37]))
	if dy < 51 {
		as = aq
		goto ab
	}
	dz = *(*int64)(unsafe.Add(a, _consts[38]))
	bC = dz << 1
	bD = 134217728
	if bC < bD {
		goto ac
	}
	ar = bD
ad:
	if aq < ar {
		goto ae
	}
	bE = aq
af:
	as = bE
ab:
	bF = 134217728
	bG = int64(*(*uint32)(unsafe.Add(a, _consts[31])))
	if uint64(bG) < uint64(bF) {
		goto ag
	}
	H = 0
ah:
	bH = 1048576
	if uint64(bH) < uint64(H) {
		goto ai
	}
	bI = bH
aj:
	if uint64(H) < uint64(as) {
		goto ak
	}
	bJ = as
al:
	if bB < bJ {
		goto am
	}
	*(*int64)(unsafe.Add(a, _consts[34])) = 0
	Fn2555(m, bB)
	a = m.M
am:
	if uint32(y) < 8193 {
		goto an
	}
	e0 = Fn2556(m, y, cc)
	a = m.M
	ce = e0
	goto t
ac:
	ar = bC
	goto ad
ae:
	bE = ar
	goto af
ag:
	H = int64(uint64(bF-bG) >> 2)
	goto ah
ai:
	bI = H
	goto aj
ak:
	bJ = bI
	goto al
an:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y+7)>>3))+uint32(_consts[30]))))
	e1 = Fn2554(m, az)
	a = m.M
	if e1 == 0 {
		goto Z
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(az<<1)+uint32(_consts[10]))))
	aA = az * 12
	Q = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[11])))
	e2 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[12])))
	if uint32(e2) <= uint32(Q) {
		y = cd
		goto q
	}
	goto aa
X:
	ch = 67
	fb = m.G0
	q = fb - 32
	m.G0 = q
	z = cg
u:
	fc = *(*int32)(unsafe.Add(a, _consts[25]))
	if fc != 0 {
		goto ao
	}
	Fn2536(m)
	a = m.M
	goto u
ap:
	r = cj
	goto j
aq:
	fi = 0
	fj = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(q+16))) = fj
	*(*int32)(unsafe.Add(a, uint32(q))) = z
	dF = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = int64(uint64(dF) >> 20)
	fk = *(*int32)(unsafe.Add(a, _consts[33]))
	fl = Fn2506(m, fk, 33561962, q)
	a = m.M
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.G0 = q + 32
	goto ap
ar:
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[11]))) = S + ci
	fh = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*uint8)(unsafe.Add(a, uint32(fh+int32(uint32(S)>>4)))) = uint8(ch)
	cj = S
	goto v
ao:
	fd = 0
	dB = *(*int64)(unsafe.Add(a, _consts[34]))
	dC = *(*int64)(unsafe.Add(a, _consts[35]))
	bK = dB + dC
	at = int64(*(*uint32)(unsafe.Add(a, _consts[36])))
	dD = *(*int64)(unsafe.Add(a, _consts[37]))
	if dD < 51 {
		av = at
		goto as
	}
	dE = *(*int64)(unsafe.Add(a, _consts[38]))
	bL = dE << 1
	bM = 134217728
	if bL < bM {
		goto at
	}
	au = bM
au:
	if at < au {
		goto av
	}
	bN = at
aw:
	av = bN
as:
	bO = 134217728
	bP = int64(*(*uint32)(unsafe.Add(a, _consts[31])))
	if uint64(bP) < uint64(bO) {
		goto ax
	}
	I = 0
ay:
	bQ = 1048576
	if uint64(bQ) < uint64(I) {
		goto az
	}
	bR = bQ
aA:
	if uint64(I) < uint64(av) {
		goto aB
	}
	bS = av
aC:
	if bK < bS {
		goto aD
	}
	*(*int64)(unsafe.Add(a, _consts[34])) = 0
	Fn2555(m, bK)
	a = m.M
aD:
	if uint32(z) < 8193 {
		goto aE
	}
	fe = Fn2556(m, z, ch)
	a = m.M
	cj = fe
	goto v
at:
	au = bL
	goto au
av:
	bN = au
	goto aw
ax:
	I = int64(uint64(bO-bP) >> 2)
	goto ay
az:
	bR = I
	goto aA
aB:
	bS = bR
	goto aC
aE:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z+7)>>3))+uint32(_consts[30]))))
	ff = Fn2554(m, aC)
	a = m.M
	if ff == 0 {
		goto aq
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<1)+uint32(_consts[10]))))
	aD = aC * 12
	S = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[11])))
	fg = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[12])))
	if uint32(fg) <= uint32(S) {
		z = ci
		goto u
	}
	goto ar
aF:
	Fn2532(m, 42, 38224)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cu = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(cu<<1)+uint32(_consts[10]))))
	aK = cu * 12
	W = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[11])))
	fu = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[12])))
	if uint32(fu) <= uint32(W) {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[11]))) = W + cv
	fv = *(*int32)(unsafe.Add(a, _consts[13]))
	fw = 72
	*(*uint8)(unsafe.Add(a, uint32(fv+int32(uint32(W)>>4)))) = uint8(fw)
	c = W
aH:
	fy = 0
	cw = *(*int32)(unsafe.Add(a, _consts[1]))
	X = cw + c
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = fy
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = 4
	cx = c + 16
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	base.MemoryFill(m, cw+cx, int32(0), int32(32))
	bv = base.F64_convert_i32_u(c)
	bw = *(*float64)(unsafe.Add(a, uint32(l3)))
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bU = aw & 4294967295
	if bU != 0 {
		goto aI
	}
	cy = base.I32_trunc_sat_f64_u(bw)
	if cy == 0 {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = bw
	if cy == 0 {
		goto aK
	}
aL:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d0
	Fn1020(m, b+960, b+656)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
aM:
	dm = *(*float64)(unsafe.Add(a, uint32(b)+960))
	if 9218868437227405311 < base.I64_reinterpret_f64(dm)&9223372036854775807 {
		am = float64(0)
		goto aN
	}
	bx = base.F64_trunc(dm)
	dn = float64(4.294967296e+09)
	by = base.F64_copysign(base.F64_sub(bx, base.F64_mul(base.F64_trunc(base.F64_mul(bx, float64(2.3283064365386963e-10))), dn)), bx)
	if base.F64_lt(by, float64(0)) != 0 {
		goto aO
	}
	do = by
aP:
	am = do
aN:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = am
	if s != 0 {
		w = am
		goto w
	}
	if base.F64_ne(am, float64(0)) != 0 {
		goto k
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = Z + c
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if uint32(aM) <= uint32(Y) {
		aO = Z
		goto x
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if uint32(aN) <= uint32(Y) {
		aO = Z
		goto x
	}
	if uint32(aM) < uint32(aN) {
		goto aQ
	}
	cz = aN
aR:
	cA = (cz - Y) << 3
	if cA == 0 {
		goto aS
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	cB = 0
	base.MemoryFill(m, Z+fA+cB, cB, cA)
aS:
	fB = *(*int32)(unsafe.Add(a, _consts[1]))
	aO = fB
x:
	*(*int32)(unsafe.Add(a, uint32(aO+c))) = Y
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
d:
	*(*float64)(unsafe.Add(a, uint32(l0))) = bv
	goto i
h:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = k
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dW
	Fn1720(m, l0, b+48, b+32, b+16, b)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	goto i
r:
	if k != 7 {
		goto h
	}
	if ct == 0 {
		goto c
	}
	goto h
T:
	if k == 0 {
		goto c
	}
	ct = base.I32_trunc_sat_f64_u(bu)
	goto r
aG:
	fx = Fn2534(m, cv, 72)
	a = m.M
	c = fx
	goto aH
y:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(l2))) = d7
	if base.F64_ne(w, float64(0)) != 0 {
		goto aT
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	aU = ad + c
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if uint32(aV) <= uint32(ac) {
		aX = ad
		goto z
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if uint32(aW) <= uint32(ac) {
		aX = ad
		goto z
	}
	if uint32(aV) < uint32(aW) {
		goto aU
	}
	cI = aW
aV:
	cJ = (cI - ac) << 3
	if cJ == 0 {
		goto aW
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	cK = 0
	base.MemoryFill(m, ad+fI+cK, cK, cJ)
aW:
	fJ = *(*int32)(unsafe.Add(a, _consts[1]))
	aX = fJ
z:
	*(*int32)(unsafe.Add(a, uint32(aX+c))) = ac
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
aX:
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d5
	Fn1013(m, b+960, b+640)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	goto y
l:
	cH = *(*int32)(unsafe.Add(a, _consts[1]))
	fG = *(*int32)(unsafe.Add(a, uint32(cH+c)+4))
	*(*int64)(unsafe.Add(a, uint32(cH+fG))) = ax
	*(*float64)(unsafe.Add(a, uint32(l0))) = bv
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto i
m:
	ax = J<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto l
aY:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aZ
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto m
	}
aZ:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto A
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto A
	}
	cG = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
a0:
	ax = base.I64_extend_i32_u(cG) | -2212217395085312
	goto l
a1:
	bW = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(bW) {
		goto a2
	}
	bX = bW
a3:
	ax = bX
	goto l
w:
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d1&4294967167 != 67 {
		goto aX
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d3
	goto y
k:
	aa = 1
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	aP = ab + c
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if uint32(aQ) <= uint32(aa) {
		aS = ab
		goto B
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if uint32(aR) <= uint32(aa) {
		aS = ab
		goto B
	}
	if uint32(aQ) < uint32(aR) {
		goto a4
	}
	cC = aR
a5:
	cD = (cC - aa) << 3
	if cD == 0 {
		goto a6
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	base.MemoryFill(m, ab+fC+8, int32(0), cD)
a6:
	fD = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = fD
B:
	*(*int32)(unsafe.Add(a, uint32(aS+c))) = aa
	g = *(*float64)(unsafe.Add(a, uint32(l1)))
	bV = J + -1
	if 3 < uint64(bV) {
		goto m
	}
	switch base.I32_wrap_i64(bV) {
	default:
		goto a1
	case 1, 2:
		goto m
	case 3:
		goto aY
	}
C:
	w = float64(4.294967295e+09)
	goto w
aJ:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4751297606873776128
	if s == 0 {
		goto k
	}
	goto C
aK:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4751297606873776128
	if s != 0 {
		goto C
	}
	goto k
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = bw
	if bU != 1 {
		goto aL
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dY
	goto aM
aO:
	do = base.F64_add(by, dn)
	goto aP
aQ:
	cz = aM
	goto aR
a4:
	cC = aQ
	goto a5
a2:
	bX = 9221120237041090560
	goto a3
A:
	fE = 0
	cE = Fn2512(m, fE, 4)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, _consts[1]))
	aT = cE + fF
	bY = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(aT))) = base.F64_lt(g, float64(0))
	if uint64(bY) < 4294967296 {
		goto a7
	}
	cF = 2
a8:
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = cF
	cG = cE
	goto a0
a7:
	cF = 1
	goto a8
aT:
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	gd = *(*float64)(unsafe.Add(a, uint32(l1)))
	aY = ae + base.I32_trunc_sat_f64_u(gd)
	h = *(*int32)(unsafe.Add(a, uint32(aY)))
	ge = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = ae + base.I32_trunc_sat_f64_u(ge)
	cL = *(*int32)(unsafe.Add(a, uint32(i)))
	if cL != -1 {
		e = cL
		goto D
	}
	an = float64(0)
	fK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(ae+(fK-af)+-4)))
	if ag < 0 {
		d = an
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 83 <= A {
		goto a9
	}
	B = 1
n:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if -1 < aZ {
		goto ba
	}
	if ag < af {
		d = an
		goto e
	}
	x = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ag-af), base.F64_convert_i32_u(B)))
	if base.F64_gt(x, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(x, float64(2.147483648e+09)) == 0 {
		goto E
	}
	a0 = base.I32_trunc_sat_f64_s(x)
bb:
	if a0 < 0 {
		d = an
		goto e
	}
	cQ = a0
bc:
	d = base.F64_convert_i32_u(cQ)
e:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto F
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto F
	}
	e = base.I32_trunc_sat_f64_s(d)
D:
	switch e {
	case 0:
		goto bd
	case 1:
		goto be
	default:
	}
	if e <= h {
		goto bf
	}
	ey = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ez
	Fn2617(m, b+960, c, b+112)
	a = m.M
	gm = *(*float64)(unsafe.Add(a, uint32(b)+960))
	f = base.I32_trunc_sat_f64_s(gm)
b:
	dj = 0
	if dj < f {
		goto bg
	}
	v = dj
bh:
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = al + c
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if uint32(br) <= uint32(v) {
		bt = al
		goto G
	}
	bs = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if uint32(bs) <= uint32(v) {
		bt = al
		goto G
	}
	if uint32(br) < uint32(bs) {
		goto bi
	}
	dk = bs
bj:
	dl = (dk - v) << 3
	if dl == 0 {
		goto bk
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	base.MemoryFill(m, al+f7+v<<3, int32(0), dl)
bk:
	f8 = *(*int32)(unsafe.Add(a, _consts[1]))
	bt = f8
G:
	*(*int32)(unsafe.Add(a, uint32(bt+c))) = v
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
aU:
	cI = aV
	goto aV
a9:
	if !(85 <= uint32(A)) {
		B = 2
		goto n
	}
	if !(87 <= uint32(A)) {
		B = 4
		goto n
	}
	if A == 90 {
		goto bl
	}
	cM = 8
bm:
	if A == 89 {
		goto bn
	}
	cN = cM
bo:
	B = cN
	goto n
bl:
	cM = 4
	goto bm
bn:
	cN = 2
	goto bo
E:
	if base.F64_lt(x, float64(0)) != 0 {
		goto bp
	}
	cO = 2147483647
bq:
	if base.F64_ne(x, x) != 0 {
		goto br
	}
	cP = cO
bs:
	a0 = cP
	goto bb
ba:
	if aZ*B+af <= ag {
		cQ = aZ
		goto bc
	}
	d = an
	goto e
bp:
	cO = -2147483648
	goto bq
br:
	cP = 0
	goto bs
F:
	if base.F64_lt(d, float64(0)) != 0 {
		goto bt
	}
	cR = 2147483647
bu:
	if base.F64_ne(d, d) != 0 {
		goto bv
	}
	cS = cR
bw:
	e = cS
	goto D
bt:
	cR = -2147483648
	goto bu
bv:
	cS = 0
	goto bw
be:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = 0
	cW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cW == 67 {
		goto bx
	}
	if cW != 195 {
		goto by
	}
	fM = *(*int32)(unsafe.Add(a, uint32(i)))
	if fM < 1 {
		goto bz
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	j = base.F64_convert_i32_u(fN)
bA:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto H
	}
	cZ = base.I32_trunc_sat_f64_s(j)
bB:
	if 1 <= h {
		goto bC
	}
	be = 0
	dp = float64(0)
bD:
	if base.F64_gt(w, base.F64_convert_i32_s(be)) == 0 {
		f = be
		goto b
	}
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_s(h)
	et = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	eu = *(*int64)(unsafe.Add(a, uint32(l1)))
	ev = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = N
	ew = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = et
	Fn1142(m, b+960, b+400, b+384, b+368)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	gk = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b2
	ex = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ex
	Fn2617(m, b+960, c, b+352)
	a = m.M
	gl = *(*float64)(unsafe.Add(a, uint32(b)+960))
	f = base.I32_trunc_sat_f64_s(gl)
	goto b
bd:
	cT = 0
	if h < 1 {
		f = cT
		goto b
	}
	if base.F64_gt(w, float64(0)) == 0 {
		f = cT
		goto b
	}
	cU = 0
	a1 = cU
	a2 = cU
bE:
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(a1)
	a3 = a1 + 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(a3)
	d8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = K
	eb = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = K
	Fn1142(m, b+960, b+624, b+608, b+592)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+968))
	gf = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bZ
	ec = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ec
	Fn2617(m, b+960, c, b+576)
	a = m.M
	if h <= a3 {
		goto bF
	}
	cV = a2 + 1
	if cV < a2 {
		goto bG
	}
	a4 = cV
bH:
	if base.F64_gt(w, base.F64_convert_i32_s(a4)) != 0 {
		a1 = a3
		a2 = a4
		goto bE
	}
bF:
	gg = *(*float64)(unsafe.Add(a, uint32(b)+960))
	f = base.I32_trunc_sat_f64_s(gg)
	goto b
bG:
	a4 = 2147483647
	goto bH
I:
	gh = *(*float64)(unsafe.Add(a, uint32(b)+960))
	j = gh
	goto bA
bx:
	eh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ek
	Fn1094(m, b+960, b+560, b+544)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	goto I
by:
	Fn2532(m, 42, 38224)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eg
	Fn1590(m, b+960, b+528, b+512)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	goto I
H:
	if base.F64_lt(j, float64(0)) != 0 {
		goto bI
	}
	cX = 2147483647
bJ:
	if base.F64_ne(j, j) != 0 {
		goto bK
	}
	cY = cX
bL:
	cZ = cY
	goto bB
bI:
	cX = -2147483648
	goto bJ
bK:
	cY = 0
	goto bL
bC:
	a5 = 0
	a6 = aY + 4
	C = a5
	ah = a5
	a7 = a5
bM:
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(a6))))
	if cZ != fR {
		bc = C
		bd = a7
		goto J
	}
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_s(C)
	b0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b0
	el = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = en
	fS = Fn2636(m, b+496, b+480)
	a = m.M
	if 1 < uint32(fS) {
		goto bN
	}
	c0 = 0
	if c0 < C {
		goto bO
	}
	t = c0
bP:
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	a8 = ai + c
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if uint32(a9) <= uint32(t) {
		bb = ai
		goto K
	}
	ba = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if uint32(ba) <= uint32(t) {
		bb = ai
		goto K
	}
	if uint32(a9) < uint32(ba) {
		goto bQ
	}
	c1 = ba
bR:
	c2 = (c1 - t) << 3
	if c2 == 0 {
		goto bS
	}
	fT = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	base.MemoryFill(m, ai+fT+t<<3, int32(0), c2)
bS:
	fU = *(*int32)(unsafe.Add(a, _consts[1]))
	bb = fU
K:
	*(*int32)(unsafe.Add(a, uint32(bb+c))) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
bT:
	be = bc
	dp = base.F64_convert_i32_s(bd)
	goto bD
J:
	c3 = ah + 1
	if c3 < h {
		a6 = a6 + 2
		C = bc
		ah = c3
		a7 = bd
		goto bM
	}
	goto bT
bN:
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_s(a7)
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(ah)
	eo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ep = *(*int64)(unsafe.Add(a, uint32(l1)))
	eq = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = L
	er = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eo
	Fn1142(m, b+960, b+464, b+448, b+432)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	gi = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b1
	es = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = es
	Fn2617(m, b+960, c, b+416)
	a = m.M
	gj = *(*float64)(unsafe.Add(a, uint32(b)+960))
	bc = base.I32_trunc_sat_f64_s(gj)
	bd = ah + 1
	goto J
bO:
	t = C
	goto bP
bQ:
	c1 = a9
	goto bR
bf:
	bf = 0
	bg = h - e
	if bg < bf {
		ak = bf
		bp = bf
		goto o
	}
	c4 = 1
	if c4 < e {
		goto bU
	}
	c5 = c4
bV:
	c6 = 4
	c7 = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	D = c7
	E = c7
bW:
	F = E
bX:
	if 1 <= e {
		goto bY
	}
	bi = E
bZ:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(D)
	b6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b6
	eG = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eI
	f2 = Fn2636(m, b+272, b+256)
	a = m.M
	if 1 < uint32(f2) {
		goto b0
	}
	de = 0
	if de < D {
		goto b1
	}
	u = de
b2:
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	bj = aj + c
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if uint32(bk) <= uint32(u) {
		bm = aj
		goto L
	}
	bl = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	if uint32(bl) <= uint32(u) {
		bm = aj
		goto L
	}
	if uint32(bk) < uint32(bl) {
		goto b3
	}
	df = bl
b4:
	dg = (df - u) << 3
	if dg == 0 {
		goto b5
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	base.MemoryFill(m, aj+f3+u<<3, int32(0), dg)
b5:
	f4 = *(*int32)(unsafe.Add(a, _consts[1]))
	bm = f4
L:
	*(*int32)(unsafe.Add(a, uint32(bm+c))) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
o:
	if base.F64_gt(w, base.F64_convert_i32_s(ak)) == 0 {
		f = ak
		goto b
	}
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_s(bp)
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_s(h)
	eO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	eP = *(*int64)(unsafe.Add(a, uint32(l1)))
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	eR = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eO
	Fn1142(m, b+960, b+176, b+160, b+144)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	gr = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b8
	eS = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eS
	Fn2617(m, b+960, c, b+128)
	a = m.M
	gs = *(*float64)(unsafe.Add(a, uint32(b)+960))
	f = base.I32_trunc_sat_f64_s(gs)
	goto b
bU:
	c5 = e
	goto bV
b6:
	ak = D
	bp = E
	goto o
f:
	di = F + 1
	if di < F {
		goto b7
	}
	bo = di
b8:
	if bo <= bg {
		F = bo
		goto bX
	}
	goto b6
bY:
	if base.B2i32(c8|128 == 195) == 0 {
		goto aF
	}
	G = 0
	bh = aY + c6 + F<<1
b9:
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(bh))))
	if c8 != 195 {
		goto ca
	}
	b3 = 1
	fY = *(*int32)(unsafe.Add(a, uint32(i)))
	if fY <= G {
		l = b3
		ao = math.Float64frombits(uint64(0x7ff8000000000000))
		goto M
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(i+c6+G))))
	l = b3
	ao = base.F64_convert_i32_u(fZ)
M:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = ao
	c9 = fX & 65535
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(c9)
	b5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b5
	eE = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eF
	da = Fn2638(m, b+304, b+288)
	a = m.M
	if da != 2 {
		dc = da
		goto cb
	}
	if base.I32_wrap_i64(l) == 2 {
		goto f
	}
	if l&4294967167 != 67 {
		goto f
	}
	if c9 != 0 {
		goto f
	}
	db = base.I32_trunc_sat_f64_u(ao)
	if db == 0 {
		goto cc
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ae+db)))
	dc = base.B2i32(f1 == 0)
cb:
	if dc == 0 {
		goto f
	}
cc:
	dd = G + 1
	if c5 != dd {
		G = dd
		bh = bh + 2
		goto b9
	}
	bi = F
	goto bZ
ca:
	b4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b4
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(G)
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eB = *(*int64)(unsafe.Add(a, uint32(l2)))
	eC = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eA
	Fn1094(m, b+960, b+336, b+320)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+968))
	gn = *(*float64)(unsafe.Add(a, uint32(b)+960))
	l = eD
	ao = gn
	goto M
b0:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bv
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(E)
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(bi)
	eJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	eM = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = O
	Fn1142(m, b+960, b+240, b+224, b+208)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	gp = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b7
	eN = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eN
	Fn2617(m, b+960, c, b+192)
	a = m.M
	gq = *(*float64)(unsafe.Add(a, uint32(b)+960))
	dh = base.I32_trunc_sat_f64_s(gq)
	bn = bi + e
	if bn <= bg {
		D = dh
		E = bn
		goto bW
	}
	ak = dh
	bp = bn
	goto o
b1:
	u = D
	goto b2
b3:
	df = bk
	goto b4
b7:
	bo = 2147483647
	goto b8
bg:
	v = f
	goto bh
bi:
	dk = br
	goto bj
}
func Fn1170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var dd, b, l, de, df, dg, dh, a2, di, dj, dk, dl, dm, aj, a3, d int32
	var t, P, dn, ak, B, a4, a5, a6, a7, Q, a8, do, dp, a9, ba, C int32
	var al, dq, bb, dr, bc, bd, ds, be, R, dt, am, an, S, bf, bg, du int32
	var T, ao, U, dv, bh, D, bi, bj, dw, bk, bl, dx, bm, ap, dy, dz int32
	var bn, aq, bo, bp, E, bq, dA, dB, ar, as, at, dC, br, dD, u, dE int32
	var bs, dF, dG, dH, V, au, dI, dJ, bt, bu, bv, bw, bx, W, dK, av int32
	var aw, dL, by, bz, dM, X, bA, dN, bB, bC, dO, bD, bE, ax, bF, dP int32
	var dQ, dR, dS, bG, dT, dU, dV, dW, bH, dX, dY, dZ, d0, bI, d1, d2 int32
	var d3, n, bJ, bK, c, F, o, d4, ay, az, d5, d6, d7, bL, v, f int32
	var bM, aA, d8, d9, ea, eb, ec, ed, ee, bN, bO, aB, ef, eg, eh, ei int32
	var ej, ek, aC, g, Y, aD, aE, w, bP, Z, bQ, el, em, bR, bS, G int32
	var aF, en, bT, eo, bU, aG, aH, aa, bV, bW, bX, ab, aI, ac, ep, bY int32
	var H, bZ, b0, eq, b1, b2, er, b3, aJ, es, et, b4, aK, b5, b6, I int32
	var b7, eu, ev, aL, aM, aN, ew, b8, ex, x, ey, b9, ez, eA, eB, ad int32
	var aO, eC, eD, ca, cb, cc, cd, ce, ae, eE, aP, aQ, eF, cf, cg, eG int32
	var af, ch, eH, ci, cj, eI, ck, cl, aR, cm, eJ, eK, eL, cn, eM, eN int32
	var co, eO, eP, eQ, cp, h, e, p, ag, cq, cr, cs, aS, eR, eS, eT int32
	var eU, eV, eW, ct, cu, cv, eX, eY, cw, cx int32
	var J, eZ, K, i, e0, L, y, e1, e2, e3, cy, N, e4, q, aT, cz float64
	var cA, cB, e5, cC, r, z, e6, e7, e8, cD, aU, e9, cE, fa float64
	var ah, fb, fc, fd, fe, ff, fg, fh, cF, cG, fi, fj, fk, fl, fm, fn int64
	var fo, fp, fq, fr, fs, A, ft, fu, fv, fw, ai, j, cH, fx, fy, fz int64
	var fA, cI, cJ, fB, fC, cK, fD, fE, cL, fF, fG, fH, fI, fJ, cM, fK int64
	var fL, cN, cO, fM, fN, fO, fP, fQ, fR, fS, aV, fT, fU, cP, fV, fW int64
	var fX, fY, fZ, f0, k, aW, aX, f1, f2, f3, cQ, s, cR, cS, f4, f5 int64
	var f6, f7, f8, cT, f9, ga, cU, aY, gb, cV, cW, gc, gd, cX, cY, ge int64
	var gf, cZ, gg, gh, c0, c1, c2, gi, gj, aZ, gk, c3, c4, gl, gm, c5 int64
	var gn, gp, c6, gq, gr, c7, gs, gt, gu, gv, gw, c8, gx, gy, a0, gz int64
	var gA, gB, a1, gC, gD, gE, gF, gG, gH, c9, da, gI, gJ, db, gK, gL int64
	var gM, gN, O, dc, gO, gP, gQ int64
	dd = m.G0
	b = dd - 928
	m.G0 = b
	J = *(*float64)(unsafe.Add(a, uint32(l1)))
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	l = base.I32_wrap_i64(ah)
	switch l {
	case 0:
		goto O
	default:
	case 7:
		goto P
	case 9:
		goto Q
	case 33:
		goto R
	}
	if 4294967283 < uint32(l+-92) {
		goto k
	}
	switch l + -67 {
	case 0, 5:
		goto k
	case 1, 2, 3, 4:
		goto q
	default:
	}
	if l == 195 {
		goto k
	}
	if l != 36 {
		goto q
	}
k:
	fk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fn
	Fn1152(m, l0, b+704, b+688)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
d:
	m.G0 = b + 928
	return
r:
	ft = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fw
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = A
	aj = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if base.I32_wrap_i64(A) != 7 {
		goto b
	}
	a3 = base.I32_trunc_sat_f64_u(K)
	if a3 == 0 {
		goto b
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+824))
	i = *(*float64)(unsafe.Add(a, uint32(b)+816))
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	t = d + a3
	P = int32(*(*uint16)(unsafe.Add(a, uint32(t)+6)))
	if P != 0 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = K
	dn = *(*int32)(unsafe.Add(a, uint32(t)))
	ak = dn * 20
	B = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a4 = ak + B
	if base.I32_wrap_i64(j) != 5 {
		goto T
	}
	if ak < 1 {
		goto b
	}
	a5 = base.I32_trunc_sat_f64_u(i)
	a6 = 2147483647
	if uint32(a5) < uint32(a6) {
		goto U
	}
	a7 = a6
V:
	Q = B
W:
	a8 = d + Q
	do = *(*int32)(unsafe.Add(a, uint32(a8+4)))
	if do != a7 {
		goto X
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(a8+18))))
	if dp&255 == 5 {
		u = Q
		goto g
	}
X:
	a9 = Q + 20
	if a9 < a4 {
		Q = a9
		goto W
	}
b:
	if aj != 7 {
		goto Y
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cL
	fF = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fF
	bF = base.I32_wrap_i64(cL)
	if bF == 7 {
		goto s
	}
	if bF != 33 {
		goto Z
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fH
	Fn1162(m, b+896, b+496)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
t:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fL
	cN = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cN
	if base.I32_wrap_i64(cN) != 0 {
		goto l
	}
	dU = Fn1359(m)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(dU)
l:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if base.I32_wrap_i64(cP) != 33 {
		goto aa
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b))) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f0
	Fn1159(m, l0, b+32, b+16, b)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto d
u:
	eZ = *(*float64)(unsafe.Add(a, uint32(b)+896))
	fs = *(*int64)(unsafe.Add(a, uint32(b)+904))
	K = eZ
	A = fs
	goto r
ab:
	fq = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fr
	Fn1538(m, b+896, b+672)
	a = m.M
	goto u
m:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fp
	Fn1160(m, b+896, b+656)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto u
n:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = J
	goto m
Q:
	dh = *(*int32)(unsafe.Add(a, _consts[1]))
	a2 = dh + base.I32_trunc_sat_f64_u(J)
	di = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+20)))
	if di != 0 {
		goto n
	}
	fh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fh&4294967167 != 67 {
		goto n
	}
	cF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cF
	cG = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cG
	fi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cF
	dj = Fn2625(m, b+784, b+768)
	a = m.M
	if dj == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	dk = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(dk)
	goto d
O:
	Fn2532(m, 42, 256)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if base.I32_trunc_sat_f64_u(J) != 0 {
		K = J
		A = ah
		goto r
	}
	Fn2532(m, 42, 256)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	fb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fg
	Fn1159(m, l0, b+752, b+736, b+720)
	a = m.M
	de = m.ExcPending
	if de == 0 {
		goto d
	}
a:
	return
q:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = J
	if uint32(l+-38) < 11 {
		goto m
	}
	switch l + -6 {
	case 0, 3:
		goto m
	default:
		goto ab
	}
e:
	gI = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gJ
	p = h + -1
	e9 = *(*float64)(unsafe.Add(a, uint32(b)+848))
	ag = e + base.I32_trunc_sat_f64_u(e9)
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+6)))
	if cq != 0 {
		goto ac
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	cs = p * 20
	aS = e + cr + cs
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(aS+16))))
	if eR&1 == 0 {
		goto ad
	}
	ct = cs + 8
	cu = cr
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 6
	cv = *(*int32)(unsafe.Add(a, uint32(e+ct+cu)))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(cv)
	if cv != 0 {
		goto af
	}
	db = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = db
	*(*int64)(unsafe.Add(a, uint32(l0))) = db
	goto d
ag:
	h = au + 1
	e = d
	goto e
v:
	if ax != 0 {
		h = ax
		e = d
		goto e
	}
	goto b
w:
	if base.F64_lt(y, float64(0)) != 0 {
		goto ah
	}
	bD = 2147483647
ai:
	if base.F64_ne(y, y) != 0 {
		goto aj
	}
	bE = bD
ak:
	ax = bE
	goto v
S:
	if base.I32_wrap_i64(j) != 5 {
		goto al
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if bs == 0 {
		goto b
	}
	dF = 0
	dG = *(*int32)(unsafe.Add(a, _consts[39]))
	dH = *(*int32)(unsafe.Add(a, uint32(d+dG+P*24)+8))
	V = dH + d + 17
	au = dF
am:
	dI = *(*int32)(unsafe.Add(a, uint32(V+-5)))
	if dI != base.I32_trunc_sat_f64_u(i) {
		goto an
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if dJ&255 == 5 {
		goto ag
	}
an:
	bt = au + 1
	if bs != bt {
		V = V + 12
		au = bt
		goto am
	}
	goto b
g:
	if u == 0 {
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	y = base.F64_add(base.F64_div(base.F64_convert_i32_s(u-dE), float64(20)), float64(1))
	if base.F64_gt(y, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(y, float64(2.147483648e+09)) == 0 {
		goto w
	}
	ax = base.I32_trunc_sat_f64_s(y)
	goto v
T:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if ba&8 != 0 {
		goto ao
	}
	if ak < 1 {
		goto b
	}
	C = B
ap:
	al = d + C
	dq = *(*int32)(unsafe.Add(a, uint32(al)))
	if dq != l3 {
		goto aq
	}
	bb = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if bb == base.I32_trunc_sat_f64_u(i) {
		u = C
		goto g
	}
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(al+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_s(bb)
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cH
	fx = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fy
	dr = Fn2625(m, b+560, b+544)
	a = m.M
	if dr != 0 {
		u = C
		goto g
	}
aq:
	bc = C + 20
	if bc < a4 {
		C = bc
		goto ap
	}
	goto b
U:
	a7 = a5
	goto V
ao:
	if ba&32 == 0 {
		goto ar
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fA
	bd = b + 912
	ds = 0
	be = *(*int32)(unsafe.Add(a, _consts[1]))
	e0 = *(*float64)(unsafe.Add(a, uint32(b+608)))
	R = be + base.I32_trunc_sat_f64_u(e0)
	dt = *(*int32)(unsafe.Add(a, uint32(R)+12))
	am = be + dt
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am)+19)))
	S = an & 31
	bf = *(*int32)(unsafe.Add(a, uint32(R)))
	bg = int32(1) << (uint(an) % 32)
	if bg < 16 {
		T = ds
		goto x
	}
	if 15 < uint32(S) {
		goto as
	}
	L = base.F64_convert_i32_u(int32(5) << (uint(S) % 32))
at:
	if base.F64_gt(L, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(L, float64(2.147483648e+09)) == 0 {
		goto y
	}
	T = base.I32_trunc_sat_f64_s(L)
x:
	ao = int32(int64(am) + int64(int32(20)<<(uint(an)%32)))
	if T == 0 {
		goto au
	}
	base.MemoryFill(m, ao, int32(0), T)
au:
	if bf < 1 {
		goto av
	}
	U = 0
aw:
	dv = *(*int32)(unsafe.Add(a, uint32(am+U*20)))
	bh = dv
ax:
	D = bh & int32(int64(int32(2)<<(uint(S)%32))+int64(int32(-1)))
	if bg < 32769 {
		goto ay
	}
	bi = 2
	bj = ao + int32(uint32(D)>>(uint(bi)%32))*20 + D<<(uint(bi)%32)&12
	dw = *(*int32)(unsafe.Add(a, uint32(bj)))
	if dw != 0 {
		goto z
	}
	bk = U + 1
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	ap = bk
az:
	if ap != bf {
		U = ap
		goto aw
	}
av:
	cI = 0
	*(*int64)(unsafe.Add(a, uint32(bd))) = cI
	*(*int64)(unsafe.Add(a, uint32(bd)+8)) = cI
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	dz = dy & 223
	*(*uint8)(unsafe.Add(a, uint32(R)+4)) = uint8(dz)
ar:
	bn = d + B
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+19)))
	bo = int32(int64(bn) + int64(int32(20)<<(uint(aq)%32)))
	bp = l3
aA:
	E = bp & int32(int64(int32(2)<<(uint(aq)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aq)%32) < 32769 {
		goto aB
	}
	bq = 2
	dA = *(*int32)(unsafe.Add(a, uint32(bo+int32(uint32(E)>>(uint(bq)%32))*20+E<<(uint(bq)%32)&12)))
	ar = dA
aC:
	if ar == 0 {
		goto b
	}
	as = B + -20 + ar*20
	at = d + as
	dC = *(*int32)(unsafe.Add(a, uint32(at)))
	if dC != l3 {
		goto aD
	}
	br = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if br == base.I32_trunc_sat_f64_u(i) {
		u = as
		goto g
	}
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(at)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_s(br)
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cJ
	fB = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fC
	dD = Fn2625(m, b+592, b+576)
	a = m.M
	if dD != 0 {
		u = as
		goto g
	}
aD:
	bp = E + 1
	goto aA
y:
	du = Fn2521(m, L)
	a = m.M
	T = du
	goto x
as:
	L = base.F64_convert_i32_s(int32(10) << (uint(S) % 32))
	goto at
aE:
	bm = U + 1
	*(*uint16)(unsafe.Add(a, uint32(bl))) = uint16(bm)
	ap = bm
	goto az
z:
	bh = D + 1
	goto ax
ay:
	bl = ao + D>>3*20 + D<<1&14
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	if dx == 0 {
		goto aE
	}
	goto z
aB:
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(bo+E>>3*20+E<<1&14))))
	ar = dB
	goto aC
al:
	if P == 1 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, _consts[39]))
	bv = P * 24
	bw = bu + bv
	bx = d + bw
	W = int32(*(*uint16)(unsafe.Add(a, uint32(bx)+6)))
	if 11 < uint32(W) {
		goto aF
	}
	if W == 0 {
		goto b
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	av = d + dK + 8
	aw = 0
aG:
	dL = *(*int32)(unsafe.Add(a, uint32(av)))
	if dL == l3 {
		goto aH
	}
	by = aw + 1
	if W != by {
		av = av + 12
		aw = by
		goto aG
	}
	goto b
A:
	dN = *(*int32)(unsafe.Add(a, uint32(d+bA+bv)+8))
	bB = d + dN + X*12
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if bC == base.I32_trunc_sat_f64_u(i) {
		h = X
		e = d
		goto e
	}
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(bB+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_s(bC)
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cK
	fD = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fE
	dO = Fn2625(m, b+640, b+624)
	a = m.M
	if dO == 0 {
		goto b
	}
	h = X
	e = d
	goto e
aH:
	X = aw + 1
	bA = bu
	goto A
aF:
	bz = Fn1616(m, bw, W, l3)
	a = m.M
	if bz == 0 {
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, _consts[39]))
	X = bz
	bA = dM
	goto A
ah:
	bD = -2147483648
	goto ai
aj:
	bE = 0
	goto ak
Y:
	if A == 0 {
		goto aI
	}
	if A != 7 {
		goto B
	}
	if base.I32_trunc_sat_f64_u(K) != 0 {
		goto B
	}
aI:
	Fn1443(m, b+864, aj)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto l
s:
	dS = *(*int32)(unsafe.Add(a, _consts[1]))
	e1 = *(*float64)(unsafe.Add(a, uint32(b)+912))
	bG = dS + base.I32_trunc_sat_f64_u(e1)
	fK = int64(*(*uint8)(unsafe.Add(a, uint32(bG)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fK
	dT = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_s(dT)
	goto t
Z:
	fI = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fJ
	Fn1160(m, b+912, b+480)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if dR == 7 {
		goto s
	}
	cM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cM
	goto t
B:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cO
	fM = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fM
	bH = base.I32_wrap_i64(cO)
	if bH == 7 {
		goto C
	}
	if bH != 33 {
		goto aJ
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fO
	Fn1162(m, b+896, b+528)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+904))
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+896))
	cy = e2
	aV = fP
aK:
	if base.I32_wrap_i64(aV) == 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aV
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = cy
aL:
	fT = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fU
	goto l
D:
	Fn1443(m, b+912, aj)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto aL
C:
	d0 = *(*int32)(unsafe.Add(a, _consts[1]))
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+912))
	bI = d0 + base.I32_trunc_sat_f64_u(e3)
	fS = int64(*(*uint8)(unsafe.Add(a, uint32(bI)+5)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	cy = base.F64_convert_i32_s(d1)
	aV = fS
	goto aK
aJ:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fR
	Fn1160(m, b+912, b+512)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if dZ != 7 {
		goto D
	}
	goto C
aa:
	N = *(*float64)(unsafe.Add(a, uint32(b)+816))
	n = base.I32_trunc_sat_f64_u(N)
	bJ = 2147483647
	if uint32(n) < uint32(bJ) {
		goto aM
	}
	bK = bJ
aN:
	k = *(*int64)(unsafe.Add(a, uint32(b)+824))
	aW = k & 4294967295
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	e4 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	q = e4
	aX = cP
aO:
	F = base.I32_wrap_i64(aX)
	if F == 7 {
		c3 = aX
		cC = q
		goto E
	}
	if F == 36 {
		goto aP
	}
	if F != 72 {
		goto f
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f2
	o = Fn1114(m, b+352)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if o == -1 {
		goto aQ
	}
	ay = base.I32_trunc_sat_f64_u(q)
	az = c + ay
	d5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if uint32(d5) <= uint32(o) {
		goto f
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if uint32(d6) <= uint32(o) {
		goto f
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	f3 = *(*int64)(unsafe.Add(a, uint32(c+d7+o<<3)))
	if f3 == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(ay)
	aT = base.F64_convert_i32_s(o)
	if -1 < o {
		v = o
		goto aR
	}
	if base.F64_gt(aT, float64(0)) != 0 {
		goto aS
	}
	bL = 0
aT:
	v = bL
aR:
	if 2147483646 < uint32(v) {
		goto F
	}
	if base.F64_ne(aT, base.F64_convert_i32_u(v)) != 0 {
		goto F
	}
	f = b + 832
	bM = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = bM + ay
	d8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if uint32(d8) <= uint32(v) {
		goto aU
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if uint32(v) < uint32(d9) {
		goto aV
	}
aU:
	cQ = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cQ
	*(*int64)(unsafe.Add(a, uint32(f))) = cQ
h:
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f8
	goto d
aM:
	bK = n
	goto aN
aW:
	h = aO + 1
	e = c
	goto e
o:
	da = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = da
	*(*int64)(unsafe.Add(a, uint32(l0))) = da
	goto d
E:
	aC = base.I32_trunc_sat_f64_u(cC)
	if c3 != 7 {
		goto aX
	}
	if aC == 0 {
		goto o
	}
aX:
	if aC == 0 {
		goto c
	}
	g = c + aC
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	if Y != 0 {
		goto aY
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	aE = aD * 20
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bP = aE + w
	if aW != 5 {
		goto aZ
	}
	if aE < 1 {
		goto c
	}
	Z = w
a0:
	bQ = c + Z
	el = *(*int32)(unsafe.Add(a, uint32(bQ+4)))
	if el != bK {
		goto a1
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+18))))
	if em&255 == 5 {
		x = Z
		goto i
	}
a1:
	bR = Z + 20
	if bR < bP {
		Z = bR
		goto a0
	}
c:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c7
	gs = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gs
	cm = base.I32_wrap_i64(c7)
	if cm == 7 {
		goto G
	}
	if cm != 33 {
		goto a2
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gu
	Fn1162(m, b+896, b+112)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
H:
	gy = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gy
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a0
	if base.I32_wrap_i64(a0) != 0 {
		a1 = a0
		goto a3
	}
	Fn1443(m, b+912, F)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gA
	e7 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	co = base.I32_trunc_sat_f64_u(q)
	if base.I32_trunc_sat_f64_u(e7) == co {
		goto a4
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+872))
	a1 = gB
a3:
	if base.I32_wrap_i64(a1) == 33 {
		goto a5
	}
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	cp = base.I32_trunc_sat_f64_u(q)
	aU = e8
	c9 = a1
a6:
	if cp != base.I32_trunc_sat_f64_u(aU) {
		q = aU
		aX = c9
		goto aO
	}
	goto o
f:
	gi = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gj
	Fn1160(m, b+912, b+272)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aZ
	gk = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gk
	if aZ == 0 {
		goto o
	}
	e5 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	c3 = aZ
	cC = e5
	goto E
aP:
	cz = *(*float64)(unsafe.Add(a, uint32(b)+816))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 0
	bN = base.I32_trunc_sat_f64_u(q)
	bO = *(*int32)(unsafe.Add(a, uint32(c+bN)))
	gb = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aY
	aB = Fn1114(m, b+464)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	if aB == -1 {
		goto a7
	}
	if bO <= aB {
		goto j
	}
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(bN)
	cA = base.F64_convert_i32_s(aB)
	if F != 195 {
		goto a8
	}
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = cA
	cV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cV
	cW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cW
	gc = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cW
	gd = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gd
	Fn1117(m, b+896, b+416, b+400)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
p:
	cB = *(*float64)(unsafe.Add(a, uint32(b)+896))
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if base.I32_wrap_i64(c2) != 0 {
		goto a9
	}
	if base.I32_trunc_sat_f64_u(cB) == 0 {
		goto f
	}
a9:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c2
	*(*float64)(unsafe.Add(a, uint32(l0))) = cB
	goto d
aQ:
	if aW != 195 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = N
	ec = *(*int32)(unsafe.Add(a, uint32(c+n)))
	if ec != 6 {
		goto f
	}
	cT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cT
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ga
	cU = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cT
	ed = Fn2625(m, b+304, b+288)
	a = m.M
	if ed == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	ee = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(q))))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ee)
	goto d
aS:
	bL = -1
	goto aT
F:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = aT
	cS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cS
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cS
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f6
	Fn1152(m, b+832, b+336, b+320)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto h
aV:
	ea = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	s = *(*int64)(unsafe.Add(a, uint32(bM+ea+v<<3)))
	if s == 0 {
		cR = 0
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = cR
		*(*int64)(unsafe.Add(a, uint32(f))) = cR
		goto h
	}
	if !(18444492273895866367 < uint64(s)) {
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(f))) = s
		goto h
	}
	if s&4398046511104 != 0 {
		Fn2513(m, f, s)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto h
j:
	c1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c1
	goto p
a7:
	if base.I32_wrap_i64(aY) != 195 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = cz
	ei = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cz))))
	if ei != 6 {
		goto j
	}
	cZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cZ
	gg = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gh
	c0 = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cZ
	ej = Fn2625(m, b+384, b+368)
	a = m.M
	if ej == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_s(bO)
	goto p
a8:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = cA
	cX = 67
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cX
	cY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cY
	ge = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cY
	gf = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gf
	Fn1117(m, b+896, b+448, b+432)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto p
I:
	if aR != 0 {
		h = aR
		e = c
		goto e
	}
	goto c
J:
	if base.F64_lt(z, float64(0)) != 0 {
		goto ba
	}
	ck = 2147483647
bb:
	if base.F64_ne(z, z) != 0 {
		goto bc
	}
	cl = ck
bd:
	aR = cl
	goto I
aY:
	if aW != 5 {
		goto be
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if b9 == 0 {
		goto c
	}
	ez = 0
	eA = *(*int32)(unsafe.Add(a, _consts[39]))
	eB = *(*int32)(unsafe.Add(a, uint32(c+eA+Y*24)+8))
	ad = c + 17 + eB
	aO = ez
bf:
	eC = *(*int32)(unsafe.Add(a, uint32(ad+-5)))
	if eC != n {
		goto bg
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if eD&255 == 5 {
		goto aW
	}
bg:
	ca = aO + 1
	if b9 != ca {
		ad = ad + 12
		aO = ca
		goto bf
	}
	goto c
i:
	if x == 0 {
		goto c
	}
	ey = *(*int32)(unsafe.Add(a, uint32(g)+12))
	z = base.F64_add(base.F64_div(base.F64_convert_i32_s(x-ey), float64(20)), float64(1))
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto J
	}
	aR = base.I32_trunc_sat_f64_s(z)
	goto I
aZ:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bS&8 != 0 {
		goto bh
	}
	if aE < 1 {
		goto c
	}
	G = w
bi:
	aF = c + G
	en = *(*int32)(unsafe.Add(a, uint32(aF)))
	if en != l3 {
		goto bj
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	if bT == n {
		x = G
		goto i
	}
	c4 = int64(*(*uint8)(unsafe.Add(a, uint32(aF+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_s(bT)
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c4
	gl = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gm
	eo = Fn2625(m, b+192, b+176)
	a = m.M
	if eo != 0 {
		x = G
		goto i
	}
bj:
	bU = G + 20
	if bU < bP {
		G = bU
		goto bi
	}
	goto c
bh:
	if bS&32 == 0 {
		goto bk
	}
	aG = c + w
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+19)))
	aa = aH & 31
	bV = int32(1) << (uint(aH) % 32)
	if bV < 16 {
		ab = 0
		goto K
	}
	if 15 < uint32(aa) {
		goto bl
	}
	r = base.F64_convert_i32_u(int32(5) << (uint(aa) % 32))
bm:
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto L
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto L
	}
	ab = base.I32_trunc_sat_f64_s(r)
K:
	aI = int32(int64(aG) + int64(int32(20)<<(uint(aH)%32)))
	if ab == 0 {
		goto bn
	}
	base.MemoryFill(m, aI, int32(0), ab)
bn:
	if aD < 1 {
		goto bo
	}
	ac = 0
bp:
	ep = *(*int32)(unsafe.Add(a, uint32(aG+ac*20)))
	bY = ep
bq:
	H = bY & int32(int64(int32(2)<<(uint(aa)%32))+int64(int32(-1)))
	if bV < 32769 {
		goto br
	}
	bZ = 2
	b0 = aI + int32(uint32(H)>>(uint(bZ)%32))*20 + H<<(uint(bZ)%32)&12
	eq = *(*int32)(unsafe.Add(a, uint32(b0)))
	if eq != 0 {
		goto M
	}
	b1 = ac + 1
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1
	aJ = b1
bs:
	if aJ != aD {
		ac = aJ
		goto bp
	}
bo:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	et = es & 223
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(et)
bk:
	b4 = c + w
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+19)))
	b5 = int32(int64(b4) + int64(int32(20)<<(uint(aK)%32)))
	b6 = l3
bt:
	I = b6 & int32(int64(int32(2)<<(uint(aK)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aK)%32) < 32769 {
		goto bu
	}
	b7 = 2
	eu = *(*int32)(unsafe.Add(a, uint32(b5+int32(uint32(I)>>(uint(b7)%32))*20+I<<(uint(b7)%32)&12)))
	aL = eu
bv:
	if aL == 0 {
		goto c
	}
	aM = w + -20 + aL*20
	aN = c + aM
	ew = *(*int32)(unsafe.Add(a, uint32(aN)))
	if ew != l3 {
		goto bw
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if b8 == n {
		x = aM
		goto i
	}
	c5 = int64(*(*uint8)(unsafe.Add(a, uint32(aN)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_s(b8)
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c5
	gn = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gp
	ex = Fn2625(m, b+224, b+208)
	a = m.M
	if ex != 0 {
		x = aM
		goto i
	}
bw:
	b6 = I + 1
	goto bt
L:
	if base.F64_lt(r, float64(0)) != 0 {
		goto bx
	}
	bW = 2147483647
by:
	if base.F64_ne(r, r) != 0 {
		goto bz
	}
	bX = bW
bA:
	ab = bX
	goto K
bl:
	r = base.F64_convert_i32_s(int32(10) << (uint(aa) % 32))
	goto bm
bx:
	bW = -2147483648
	goto by
bz:
	bX = 0
	goto bA
bB:
	b3 = ac + 1
	*(*uint16)(unsafe.Add(a, uint32(b2))) = uint16(b3)
	aJ = b3
	goto bs
M:
	bY = H + 1
	goto bq
br:
	b2 = aI + H>>3*20 + H<<1&14
	er = int32(*(*uint16)(unsafe.Add(a, uint32(b2))))
	if er == 0 {
		goto bB
	}
	goto M
bu:
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(b5+I>>3*20+I<<1&14))))
	aL = ev
	goto bv
be:
	if Y == 1 {
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, _consts[39]))
	cc = Y * 24
	cd = cb + cc
	ce = c + cd
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ce)+6)))
	if 11 < uint32(ae) {
		goto bC
	}
	if ae == 0 {
		goto c
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	aP = c + eE + 8
	aQ = 0
bD:
	eF = *(*int32)(unsafe.Add(a, uint32(aP)))
	if eF == l3 {
		goto bE
	}
	cf = aQ + 1
	if ae != cf {
		aP = aP + 12
		aQ = cf
		goto bD
	}
	goto c
N:
	eH = *(*int32)(unsafe.Add(a, uint32(c+ch+cc)+8))
	ci = c + eH + af*12
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	if cj == n {
		h = af
		e = c
		goto e
	}
	c6 = int64(*(*uint8)(unsafe.Add(a, uint32(ci+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_s(cj)
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c6
	gq = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gr
	eI = Fn2625(m, b+256, b+240)
	a = m.M
	if eI == 0 {
		goto c
	}
	h = af
	e = c
	goto e
bE:
	af = aQ + 1
	ch = cb
	goto N
bC:
	cg = Fn1616(m, cd, ae, l3)
	a = m.M
	if cg == 0 {
		goto c
	}
	eG = *(*int32)(unsafe.Add(a, _consts[39]))
	af = cg
	ch = eG
	goto N
ba:
	ck = -2147483648
	goto bb
bc:
	cl = 0
	goto bd
G:
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+912))
	cn = c + base.I32_trunc_sat_f64_u(e6)
	gx = int64(*(*uint8)(unsafe.Add(a, uint32(cn)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gx
	eM = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_s(eM)
	goto H
a2:
	gv = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gw
	Fn1160(m, b+912, b+96)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if eL == 7 {
		goto G
	}
	c8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c8
	goto H
a4:
	eP = Fn1359(m)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 7
	cD = base.F64_convert_i32_u(eP)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cD
	cp = co
	aU = cD
	c9 = 7
	goto a6
a5:
	gC = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gH
	Fn1159(m, l0, b+80, b+64, b+48)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto d
bF:
	eY = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	cw = e + eY
	cx = p << 3
	gQ = int64(*(*uint8)(unsafe.Add(a, uint32(cw+p+cx&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gQ
	fa = *(*float64)(unsafe.Add(a, uint32(cw+cx+p&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = fa
	goto d
ad:
	cE = *(*float64)(unsafe.Add(a, uint32(aS)+8))
	O = int64(*(*uint8)(unsafe.Add(a, uint32(aS)+17)))
	if O != 58 {
		goto bG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = O
	dc = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dc
	Fn2622(m, b+912, b+128)
	a = m.M
	gO = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gP
	goto d
ac:
	eS = 0
	eT = *(*int32)(unsafe.Add(a, _consts[39]))
	eU = *(*int32)(unsafe.Add(a, uint32(e+eT+cq*24)+8))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(e+eU+p*12+16))))
	if eV&1 == eS {
		goto bF
	}
	eW = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ct = p<<3 + p&-8 + 8
	cu = eW
	goto ae
af:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gN
	Fn1724(m, l0, b+160, b+144)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto d
bG:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*float64)(unsafe.Add(a, uint32(l0))) = cE
	goto d
}
func Fn1223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var z, cM, a1, cN, cO, cP, cQ, cR, a2, cS, cT, a3, cU, a4, cV, cW int64
	var cX, cY, cZ, c0, c1, a5, c2, c3, a6, R, c4, c5, c6, a7, S, c7 int64
	var c8, c9, da, db, dc, a8, dd, de, df, dg, dh, di, dj, t, a9, dk int64
	var dl, dm, ba, bb, dn, do, dp, dq, dr, ds, dt, bc, du, dv, bd, dw int64
	var dx, be, T, dy, dz, dA, bf, U, dB, dC, dD, dE, bg, bh, u, bi int64
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU int64
	var as, dV, dW, dX, dY, dZ, d0, d1, d2, bj, d3, d4, bk, d5, bl, bm int64
	var V, d6, d7, bn, bo, W, d8, d9, ea, eb, bp, X, ec, ed, ee, bq int64
	var Y, ef, eg, eh, br, bs, ei, ej, ek, el, em, en, eo, ep, bt, Z int64
	var eq, er, es, bu, aa, et, eu, ev, bv, bw, ew, ex int64
	var ey, b, v, h, ab, bx, ez, ac, ad, by, bz, G, at, bA, bB, au int32
	var bC, bD, bE, H, bF, e, bG, eA, ae, af, I, bH, bI, J, av, bJ int32
	var bK, aw, bL, bM, bN, j, ag, bO, d, eB, eC, ah, c, eD, eE, eF int32
	var eG, eH, bP, eI, bQ, f, eJ, eK, eL, eM, bR, eN, bS, bT, K, ai int32
	var bU, eO, aj, ak, L, bV, bW, N, ax, bX, bY, ay, bZ, b0, b1, az int32
	var b2, b3, aA, b4, eP, eQ, O, aB, b5, P, eR, eS, eT, eU, b6, eV int32
	var b7, b8, aC, al, aD, aE, b9, am, an, eW, eX, eY, ca, eZ, cb, aF int32
	var g, e0, e1, e2, e3, cc, e4, e5, e6, e7, cd, aG, e8, e9, ce, cf int32
	var A, o, cg, aH, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, ch int32
	var i, ci, fl, fm, aI, fn, fo, aJ, aK, fp, fq int32
	var cj, ao, B, k, fr, ap, C, l, fs, D, ck, aL, w, p, cl, cm float64
	var aM, cn, co, aN, aO, cp, q, cq, cr, aP, cs, ct, aQ, aR, ft, x float64
	var fu, aq, E, n, F, cu, cv, cw, r, cx, cy, aS, cz, cA, aT, aU float64
	var fv, y, aV, fw, cB, aW, s, cC, aX, cD, cE, aY, aZ, fx, cF, cG float64
	var Q, cH, fy, ar, a0, cI, cJ, cK, cL float64
	_, _, _, _, _, _ = eB, eC, eD, eJ, eR, e0
	z = 0
	ey = m.G0
	b = ey - 1152
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = z
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	cj = *(*float64)(unsafe.Add(a, uint32(l2)))
	ab = h + base.I32_trunc_sat_f64_u(cj)
	bx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bx != -1 {
		H = bx
		goto o
	}
	ao = float64(0)
	ez = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(h+(ez-ac)+-4)))
	if ad < 0 {
		k = ao
		goto d
	}
	if 83 <= v {
		goto ag
	}
	G = 1
j:
	at = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if -1 < at {
		goto ah
	}
	if ad < ac {
		k = ao
		goto d
	}
	B = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ad-ac), base.F64_convert_i32_u(G)))
	if base.F64_gt(B, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(B, float64(2.147483648e+09)) == 0 {
		goto p
	}
	au = base.I32_trunc_sat_f64_s(B)
ai:
	if au < 0 {
		k = ao
		goto d
	}
	bC = au
aj:
	k = base.F64_convert_i32_u(bC)
d:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto q
	}
	H = base.I32_trunc_sat_f64_s(k)
o:
	fr = *(*float64)(unsafe.Add(a, uint32(l6)))
	bF = base.I32_trunc_sat_f64_u(fr)
	e = h + bF
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if bG != -1 {
		j = bG
		goto r
	}
	ap = float64(0)
	eA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = *(*int32)(unsafe.Add(a, uint32(h+(eA-ae)+-4)))
	if af < 0 {
		l = ap
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if 83 <= I {
		goto ak
	}
	J = 1
k:
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if -1 < av {
		goto al
	}
	if af < ae {
		l = ap
		goto e
	}
	C = base.F64_floor(base.F64_div(base.F64_convert_i32_s(af-ae), base.F64_convert_i32_u(J)))
	if base.F64_gt(C, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(C, float64(2.147483648e+09)) == 0 {
		goto s
	}
	aw = base.I32_trunc_sat_f64_s(C)
am:
	if aw < 0 {
		l = ap
		goto e
	}
	bL = aw
an:
	l = base.F64_convert_i32_u(bL)
e:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto t
	}
	j = base.I32_trunc_sat_f64_s(l)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = 0
	if j < 1 {
		goto ao
	}
	fs = *(*float64)(unsafe.Add(a, uint32(l4)))
	ag = h + base.I32_trunc_sat_f64_u(fs)
	bO = *(*int32)(unsafe.Add(a, uint32(ag)))
	D = base.F64_convert_i32_u(bF)
	ck = base.F64_convert_i32_s(H)
	aL = base.F64_convert_i32_s(l3)
	cM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	d = base.I32_wrap_i64(cM)
	eB = base.B2i32(d != 195)
	eC = base.B2i32(d != 67)
	w = cj
	ah = 0
ap:
	c = ah
aq:
	eD = base.B2i32(c < 0)
	if c < 0 {
		goto u
	}
	if d != 195 {
		goto u
	}
	eE = *(*int32)(unsafe.Add(a, uint32(e)))
	if eE <= c {
		goto v
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(e+c)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(eF)
ar:
	a2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = a2
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cT
	a3 = 4630263366890291200
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a2
	bQ = Fn2638(m, b+896, b+880)
	a = m.M
	if bQ != 2 {
		goto as
	}
	i = c + 1
b:
	if i < j {
		c = i
		goto aq
	}
	aK = ah
at:
	if aK != 0 {
		goto au
	}
ao:
	eo = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ep
av:
	m.G0 = b + 1152
	return
ag:
	if !(85 <= uint32(v)) {
		G = 2
		goto j
	}
	if !(87 <= uint32(v)) {
		G = 4
		goto j
	}
	if v == 90 {
		goto aw
	}
	by = 8
ax:
	if v == 89 {
		goto ay
	}
	bz = by
az:
	G = bz
	goto j
aw:
	by = 4
	goto ax
ay:
	bz = 2
	goto az
p:
	if base.F64_lt(B, float64(0)) != 0 {
		goto aA
	}
	bA = 2147483647
aB:
	if base.F64_ne(B, B) != 0 {
		goto aC
	}
	bB = bA
aD:
	au = bB
	goto ai
ah:
	if at*G+ac <= ad {
		bC = at
		goto aj
	}
	k = ao
	goto d
aA:
	bA = -2147483648
	goto aB
aC:
	bB = 0
	goto aD
q:
	if base.F64_lt(k, float64(0)) != 0 {
		goto aE
	}
	bD = 2147483647
aF:
	if base.F64_ne(k, k) != 0 {
		goto aG
	}
	bE = bD
aH:
	H = bE
	goto o
aE:
	bD = -2147483648
	goto aF
aG:
	bE = 0
	goto aH
ak:
	if !(85 <= uint32(I)) {
		J = 2
		goto k
	}
	if !(87 <= uint32(I)) {
		J = 4
		goto k
	}
	if I == 90 {
		goto aI
	}
	bH = 8
aJ:
	if I == 89 {
		goto aK
	}
	bI = bH
aL:
	J = bI
	goto k
aI:
	bH = 4
	goto aJ
aK:
	bI = 2
	goto aL
s:
	if base.F64_lt(C, float64(0)) != 0 {
		goto aM
	}
	bJ = 2147483647
aN:
	if base.F64_ne(C, C) != 0 {
		goto aO
	}
	bK = bJ
aP:
	aw = bK
	goto am
al:
	if av*J+ae <= af {
		bL = av
		goto an
	}
	l = ap
	goto e
aM:
	bJ = -2147483648
	goto aN
aO:
	bK = 0
	goto aP
t:
	if base.F64_lt(l, float64(0)) != 0 {
		goto aQ
	}
	bM = 2147483647
aR:
	if base.F64_ne(l, l) != 0 {
		goto aS
	}
	bN = bM
aT:
	j = bN
	goto r
aQ:
	bM = -2147483648
	goto aR
aS:
	bN = 0
	goto aT
au:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 0
	cK = base.F64_convert_i32_s(j)
	cL = base.F64_convert_i32_s(aK)
	if d != 195 {
		goto aU
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cL
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = cK
	bt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bt
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = Z
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	er = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = es
	Fn1593(m, b+992, b+64, b+48, b+32)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
w:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bw
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ex
	*(*int64)(unsafe.Add(a, uint32(b))) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bw
	Fn1198(m, l0, b+16, b)
	a = m.M
	goto av
l:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 0
	cI = base.F64_convert_i32_s(c)
	cJ = base.F64_convert_i32_s(ah)
	if d != 195 {
		goto aV
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cJ
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = cI
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bp
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = X
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ee
	Fn1593(m, b+992, b+224, b+208, b+192)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
aW:
	br = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bs
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bs
	Fn1198(m, b+1056, b+176, b+160)
	a = m.M
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = en
	Fn1198(m, b+1088, b+144, b+128)
	a = m.M
	aJ = aI + c
	if aJ < j {
		w = a0
		ah = aJ
		goto ap
	}
	aK = aJ
	goto at
f:
	a0 = ar
	aI = 2
	goto l
aX:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(w))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 0
	if v != 195 {
		goto aY
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = aL
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bl
	bm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bm
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = V
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = V
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d7
	Fn1593(m, b+992, b+688, b+672, b+656)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
aZ:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eb
	ar = w
	goto f
x:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bk
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d5
	if base.I32_wrap_i64(bk) != 0 {
		goto y
	}
	fy = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.I32_trunc_sat_f64_u(fy) != 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = 0
y:
	if b9 != 0 {
		goto a0
	}
	ci = 2
a1:
	a0 = w
	aI = ci
	goto l
g:
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d4
	goto x
m:
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bj
	goto g
c:
	cH = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	as = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if base.I32_wrap_i64(as) != 0 {
		goto z
	}
	if base.I32_trunc_sat_f64_u(cH) != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = 0
a2:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d2
	ch = g - c + 1
	if ch != 0 {
		a0 = w
		aI = ch
		goto l
	}
	i = f
	goto b
A:
	dR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dU
	Fn1117(m, b+1136, b+448, b+432)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	goto c
a3:
	Fn2532(m, 42, 31992)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	Fn2532(m, 42, 31992)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	Fn2532(m, 42, 31992)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cR
	goto ar
v:
	p = base.F64_convert_i32_s(c)
	eH = *(*int32)(unsafe.Add(a, uint32(e)))
	cl = base.F64_convert_i32_s(eH)
	if c < 0 {
		goto C
	}
	if base.F64_lt(p, cl) == 0 {
		goto C
	}
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) != 0 {
		aN = p
		goto D
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		bP = 0
		goto a6
	}
	cm = float64(4.294967296e+09)
	aM = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), cm)), p)
	if base.F64_lt(aM, float64(0)) != 0 {
		goto a7
	}
	cn = aM
a8:
	bP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cn))
a6:
	aN = base.F64_convert_i32_s(bP)
D:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(base.F64_add(aN, D)))+4)))
	aO = base.F64_convert_i32_u(eI)
E:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = aO
	goto B
u:
	if d == 195 {
		goto v
	}
	if d != 67 {
		goto a5
	}
	a1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a1
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_s(c)
	cN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a1
	Fn1094(m, b+1056, b+928, b+912)
	a = m.M
	eG = m.ExcPending
	if eG == 0 {
		goto B
	}
a:
	return
C:
	co = math.Float64frombits(uint64(0x7ff8000000000000))
	if c < 0 {
		aO = co
		goto E
	}
	if base.F64_ge(p, cl) != 0 {
		aO = co
		goto E
	}
	aN = p
	goto D
a7:
	cn = base.F64_add(aM, cm)
	goto a8
as:
	f = c + 1
	if bQ == 0 {
		i = f
		goto b
	}
	if j <= f {
		i = f
		goto b
	}
	eJ = base.B2i32(c < -1)
	if c < -1 {
		goto F
	}
	if d != 195 {
		goto F
	}
	cU = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	if cU <= base.I64_extend_i32_u(f) {
		goto G
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(e+f)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	cp = base.F64_convert_i32_u(eK)
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = cp
	x = cp
a9:
	if base.F64_gt(x, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(x, float64(2.147483648e+09)) == 0 {
		goto H
	}
	K = base.I32_trunc_sat_f64_s(x)
ba:
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = a5
	switch K + -36 {
	case 0:
		goto bb
	case 1:
		goto bc
	case 2:
		goto bd
	case 3:
		goto be
	default:
	}
	if K == 96 {
		goto aX
	}
bc:
	O = K + -48
	if 9 < uint32(O) {
		goto bf
	}
	aB = 2
	b5 = 1
	P = c + aB
	if P < j {
		goto bg
	}
	al = O
	aD = b5
	aE = aB
I:
	b9 = aD | base.B2i32(al <= bO)
	if b9 != 0 {
		goto bh
	}
	am = O
bi:
	if am == 0 {
		i = f
		goto b
	}
	if bO < am {
		i = f
		goto b
	}
	an = am + -1
	aV = base.F64_convert_i32_u(an)
	if base.F64_ne(aV, aV) != 0 {
		goto bj
	}
	eW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(eW) <= uint32(an) {
		goto m
	}
	eX = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if uint32(eX) <= uint32(an) {
		goto m
	}
	eY = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	t = *(*int64)(unsafe.Add(a, uint32(h+eY+an<<3)))
	if t == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(t) {
		goto bk
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = t
	goto g
J:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c1
	ft = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	x = ft
	goto a9
G:
	q = base.F64_convert_i32_s(f)
	eM = *(*int32)(unsafe.Add(a, uint32(e)))
	cq = base.F64_convert_i32_s(eM)
	if c < -1 {
		goto K
	}
	if base.F64_lt(q, cq) == 0 {
		goto K
	}
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) != 0 {
		aQ = q
		goto L
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		bR = 0
		goto bl
	}
	cr = float64(4.294967296e+09)
	aP = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), cr)), q)
	if base.F64_lt(aP, float64(0)) != 0 {
		goto bm
	}
	cs = aP
bn:
	bR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cs))
bl:
	aQ = base.F64_convert_i32_s(bR)
L:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(base.F64_add(aQ, D)))+4)))
	aR = base.F64_convert_i32_u(eN)
M:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = aR
	goto J
F:
	if d == 195 {
		goto G
	}
	if d != 67 {
		goto a4
	}
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a4
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_s(f)
	cV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	cW = *(*int64)(unsafe.Add(a, uint32(l6)))
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cV
	Fn1094(m, b+1136, b+864, b+848)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cZ
	goto J
K:
	ct = math.Float64frombits(uint64(0x7ff8000000000000))
	if c < -1 {
		aR = ct
		goto M
	}
	if base.F64_ge(q, cq) != 0 {
		aR = ct
		goto M
	}
	aQ = q
	goto L
bm:
	cs = base.F64_add(aP, cr)
	goto bn
H:
	if base.F64_lt(x, float64(0)) != 0 {
		goto bo
	}
	bS = 2147483647
bp:
	if base.F64_ne(x, x) != 0 {
		goto bq
	}
	bT = bS
br:
	K = bT
	goto ba
bo:
	bS = -2147483648
	goto bp
bq:
	bT = 0
	goto br
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = 4674542899164086272
	ar = w
	goto f
be:
	fu = *(*float64)(unsafe.Add(a, uint32(l1)))
	ai = h + base.I32_trunc_sat_f64_u(fu)
	bU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bU != -1 {
		az = bU
		goto N
	}
	aq = float64(0)
	eO = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(h+(eO-aj)+-4)))
	if ak < 0 {
		n = aq
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 83 <= L {
		goto bs
	}
	N = 1
n:
	ax = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if -1 < ax {
		goto bt
	}
	if ak < aj {
		n = aq
		goto h
	}
	E = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ak-aj), base.F64_convert_i32_u(N)))
	if base.F64_gt(E, float64(-2.147483649e+09)) == 0 {
		goto O
	}
	if base.F64_lt(E, float64(2.147483648e+09)) == 0 {
		goto O
	}
	ay = base.I32_trunc_sat_f64_s(E)
bu:
	if ay < 0 {
		n = aq
		goto h
	}
	bZ = ay
bv:
	n = base.F64_convert_i32_u(bZ)
h:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto P
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto P
	}
	az = base.I32_trunc_sat_f64_s(n)
N:
	F = base.F64_add(aL, base.F64_convert_i32_s(az))
	if base.F64_gt(F, float64(-2.147483649e+09)) == 0 {
		goto Q
	}
	if base.F64_lt(F, float64(2.147483648e+09)) == 0 {
		goto Q
	}
	aA = base.I32_trunc_sat_f64_s(F)
bw:
	cu = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cu))
	if aA < H {
		goto bx
	}
	b4 = H
by:
	cv = base.F64_convert_i32_s(b4)
	if v != 195 {
		goto bz
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cv
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = ck
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = a6
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = R
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = R
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c6
	Fn1593(m, b+992, b+784, b+768, b+752)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
bA:
	da = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = db
	ar = cu
	goto f
bd:
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c3
	ar = w
	goto f
bs:
	if !(85 <= uint32(L)) {
		N = 2
		goto n
	}
	if !(87 <= uint32(L)) {
		N = 4
		goto n
	}
	if L == 90 {
		goto bB
	}
	bV = 8
bC:
	if L == 89 {
		goto bD
	}
	bW = bV
bE:
	N = bW
	goto n
bB:
	bV = 4
	goto bC
bD:
	bW = 2
	goto bE
O:
	if base.F64_lt(E, float64(0)) != 0 {
		goto bF
	}
	bX = 2147483647
bG:
	if base.F64_ne(E, E) != 0 {
		goto bH
	}
	bY = bX
bI:
	ay = bY
	goto bu
bt:
	if ax*N+aj <= ak {
		bZ = ax
		goto bv
	}
	n = aq
	goto h
bF:
	bX = -2147483648
	goto bG
bH:
	bY = 0
	goto bI
P:
	if base.F64_lt(n, float64(0)) != 0 {
		goto bJ
	}
	b0 = 2147483647
bK:
	if base.F64_ne(n, n) != 0 {
		goto bL
	}
	b1 = b0
bM:
	az = b1
	goto N
bJ:
	b0 = -2147483648
	goto bK
bL:
	b1 = 0
	goto bM
Q:
	if base.F64_lt(F, float64(0)) != 0 {
		goto bN
	}
	b2 = 2147483647
bO:
	if base.F64_ne(F, F) != 0 {
		goto bP
	}
	b3 = b2
bQ:
	aA = b3
	goto bw
bN:
	b2 = -2147483648
	goto bO
bP:
	b3 = 0
	goto bQ
bx:
	b4 = aA
	goto by
bz:
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cv
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = ck
	a7 = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = a7
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = S
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = S
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c9
	Fn1142(m, b+992, b+832, b+816, b+800)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	goto bA
bf:
	if K != 60 {
		i = f
		goto b
	}
	fw = *(*float64)(unsafe.Add(a, uint32(l5)))
	cb = base.I32_trunc_sat_f64_u(fw)
	ba = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if ba != 0 {
		goto bR
	}
	if cb == 0 {
		i = f
		goto b
	}
bR:
	aF = c + 2
	if j <= aF {
		i = f
		goto b
	}
	g = aF
bS:
	e0 = base.B2i32(g < 0)
	if g < 0 {
		goto R
	}
	if d != 195 {
		goto R
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(e)))
	cB = base.F64_convert_i32_s(e1)
	if base.F64_lt(base.F64_convert_i32_u(g), cB) == 0 {
		aW = cB
		goto S
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(e+g)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(e2)
bT:
	bc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bc
	du = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dv
	bd = 4633922541587529728
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bc
	e7 = Fn2638(m, b+608, b+592)
	a = m.M
	switch e7 {
	case 0, 2:
		goto bU
	default:
	}
	if g == -1 {
		i = f
		goto b
	}
	dw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dx
	fx = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(fx))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 0
	cF = base.F64_convert_i32_s(g)
	cG = base.F64_convert_i32_s(aF)
	if d != 195 {
		goto bV
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cG
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = cF
	be = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = be
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = T
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = T
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dA
	Fn1593(m, b+992, b+528, b+512, b+496)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
bW:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dE
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bg
	if base.I32_wrap_i64(bg) != 1 {
		goto bX
	}
	ce = base.I32_wrap_i64(ba)
	switch ce + -67 {
	case 0:
		goto A
	case 1, 2, 3, 4:
		goto bY
	case 5:
		goto bZ
	default:
	}
	if ce == 195 {
		goto A
	}
bY:
	dJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dM
	Fn1152(m, b+1136, b+384, b+368)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	goto c
bg:
	eR = base.B2i32(c < -2)
	if c < -2 {
		goto T
	}
	if d != 195 {
		goto T
	}
	dc = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	if dc <= base.I64_extend_i32_u(P) {
		goto U
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(e+P)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	cw = base.F64_convert_i32_u(eS)
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = cw
	y = cw
b0:
	if base.F64_gt(y, float64(-2.147483649e+09)) == 0 {
		goto V
	}
	if base.F64_lt(y, float64(2.147483648e+09)) == 0 {
		goto V
	}
	aC = base.I32_trunc_sat_f64_s(y)
b1:
	if 9 < uint32(aC+-48) {
		al = O
		aD = b5
		aE = aB
		goto I
	}
	al = O*10 + aC + -48
	aD = 0
	aE = 3
	goto I
W:
	di = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dj
	fv = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	y = fv
	goto b0
U:
	r = base.F64_convert_i32_s(P)
	eU = *(*int32)(unsafe.Add(a, uint32(e)))
	cx = base.F64_convert_i32_s(eU)
	if c < -2 {
		goto X
	}
	if base.F64_lt(r, cx) == 0 {
		goto X
	}
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) != 0 {
		aT = r
		goto Y
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		b6 = 0
		goto b2
	}
	cy = float64(4.294967296e+09)
	aS = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), cy)), r)
	if base.F64_lt(aS, float64(0)) != 0 {
		goto b3
	}
	cz = aS
b4:
	b6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cz))
b2:
	aT = base.F64_convert_i32_s(b6)
Y:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(base.F64_add(aT, D)))+4)))
	aU = base.F64_convert_i32_u(eV)
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = aU
	goto W
T:
	if d == 195 {
		goto U
	}
	if d != 67 {
		goto a3
	}
	a8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = a8
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_s(P)
	dd = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	de = *(*int64)(unsafe.Add(a, uint32(l6)))
	df = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dd
	Fn1094(m, b+1136, b+336, b+320)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dh
	goto W
X:
	cA = math.Float64frombits(uint64(0x7ff8000000000000))
	if c < -2 {
		aU = cA
		goto Z
	}
	if base.F64_ge(r, cx) != 0 {
		aU = cA
		goto Z
	}
	aT = r
	goto Y
b3:
	cz = base.F64_add(aS, cy)
	goto b4
V:
	if base.F64_lt(y, float64(0)) != 0 {
		goto b5
	}
	b7 = 2147483647
b6:
	if base.F64_ne(y, y) != 0 {
		goto b7
	}
	b8 = b7
b8:
	aC = b8
	goto b1
b5:
	b7 = -2147483648
	goto b6
b7:
	b8 = 0
	goto b8
bh:
	am = al
	goto bi
bj:
	a9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = aV
	dk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a9
	Fn1152(m, b+1072, b+304, b+288)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto x
bk:
	if t&4398046511104 != 0 {
		ca = b + 1136
		*(*int64)(unsafe.Add(a, uint32(ca)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ca))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto g
aa:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dt
	goto bT
b9:
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bb
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_s(g)
	dn = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	do = *(*int64)(unsafe.Add(a, uint32(l6)))
	dp = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dn
	Fn1094(m, b+1136, b+640, b+624)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dr
	goto aa
ca:
	Fn2532(m, 42, 31992)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	s = base.F64_convert_i32_s(g)
	if g < 0 {
		goto ab
	}
	if base.F64_gt(aW, s) == 0 {
		goto ab
	}
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) != 0 {
		aY = s
		goto ac
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		cc = 0
		goto cb
	}
	cC = float64(4.294967296e+09)
	aX = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), cC)), s)
	if base.F64_lt(aX, float64(0)) != 0 {
		goto cc
	}
	cD = aX
cd:
	cc = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cD))
cb:
	aY = base.F64_convert_i32_s(cc)
ac:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(base.F64_add(aY, D)))+4)))
	aZ = base.F64_convert_i32_u(e4)
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = aZ
	goto aa
R:
	if d == 67 {
		goto b9
	}
	if d != 195 {
		goto ca
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(e)))
	aW = base.F64_convert_i32_s(e3)
	goto S
ab:
	cE = math.Float64frombits(uint64(0x7ff8000000000000))
	if g < 0 {
		aZ = cE
		goto ad
	}
	if base.F64_le(aW, s) != 0 {
		aZ = cE
		goto ad
	}
	aY = s
	goto ac
cc:
	cD = base.F64_add(aX, cC)
	goto cd
bU:
	cd = g + 1
	if cd < g {
		goto ce
	}
	aG = cd
cf:
	if aG < j {
		g = aG
		goto bS
	}
	i = f
	goto b
ce:
	aG = 2147483647
	goto cf
bV:
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cG
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = cF
	bf = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bf
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = U
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = U
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dD
	Fn1142(m, b+992, b+576, b+560, b+544)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto bW
bX:
	dN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dQ
	Fn1152(m, b+1136, b+480, b+464)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	goto c
bZ:
	Q = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	if base.F64_gt(Q, float64(-1)) == 0 {
		goto ae
	}
	if base.F64_lt(Q, float64(4.294967296e+09)) == 0 {
		goto ae
	}
	A = base.I32_trunc_sat_f64_u(Q)
cg:
	if 2147483646 < uint32(A) {
		goto af
	}
	if base.F64_ne(Q, base.F64_convert_i32_u(A)) != 0 {
		goto af
	}
	o = b + 1136
	cg = *(*int32)(unsafe.Add(a, _consts[1]))
	aH = cg + cb
	fa = *(*int32)(unsafe.Add(a, uint32(aH)))
	if uint32(fa) <= uint32(A) {
		goto ch
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if uint32(A) < uint32(fb) {
		goto ci
	}
ch:
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bh
	*(*int64)(unsafe.Add(a, uint32(o))) = bh
i:
	goto c
ae:
	if base.F64_gt(Q, float64(0)) != 0 {
		goto cj
	}
	cf = 0
ck:
	A = cf
	goto cg
cj:
	cf = -1
	goto ck
af:
	dF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dI
	Fn1152(m, b+1136, b+416, b+400)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	goto c
ci:
	fc = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	u = *(*int64)(unsafe.Add(a, uint32(cg+fc+A<<3)))
	if u == 0 {
		bi = 0
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = bi
		*(*int64)(unsafe.Add(a, uint32(o))) = bi
		goto i
	}
	if !(18444492273895866367 < uint64(u)) {
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(o))) = u
		goto i
	}
	if u&4398046511104 != 0 {
		Fn2513(m, o, u)
		a = m.M
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto i
z:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = as
	if as&4294967167 != 67 {
		goto cl
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dW
cm:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d0
	goto a2
cl:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dY
	Fn1013(m, b+1120, b+352)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto cm
a0:
	ci = aE
	goto a1
aY:
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = aL
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bn
	bo = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bo
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = W
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = W
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d9
	Fn1142(m, b+992, b+736, b+720, b+704)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto aZ
aV:
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cJ
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = cI
	bq = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bq
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = Y
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Y
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eh
	Fn1142(m, b+992, b+272, b+256, b+240)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	goto aW
aU:
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cL
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = cK
	bu = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bu
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aa
	et = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ev
	Fn1142(m, b+992, b+112, b+96, b+80)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto w
	goto w
}
func Fn1235(m *base.Module) int32 {
	a := m.M
	var bI, bJ, b, f, Q, bK, ai, bL, bM, aj, bN, c, ak, bO, bP, R int32
	var bQ, al, bR, bS, am, S, bT, an, g, bU, ao, x, T, j, bV, bW int32
	var bX, bY, bZ, b0, b1, r, ap, U, b2, b3, aq, ar, b4, b5, b6, as int32
	var at, au, b7, b8, b9, av, V, ca, cb, aw, W, cc, ax, h, cd, ay int32
	var y, X, k, ce, cf, cg, ch, ci, cj, ck, s, az, Y, cl, cm, aA int32
	var aB, cn, aC, co, aD, cp, aE, cq, cr, z, A, cs, ct, Z, B, cu int32
	var cv, aF, cw, aG, aH, aa, C, cx, cy, cz, cA, D, cB, aI, E, aJ int32
	var cC, aK, cD, aL, F, G, cE, aM, cF, cG, ab, aN, l, cH, cI, cJ int32
	var aO, cK, cL, cM, aP, aQ, aR, aS, aT, aU, aV, aW, cN, cO, aX, ac int32
	var cP, aY, i, cQ, aZ, H, ad, n, cR, cS, cT, cU, cV, cW, cX, t int32
	var a0, ae, cY, cZ, a1, a2, c0, c1, c2, a3, a4, a5, a6, c3, c4, c5 int32
	var c6, a7, a8, c7, a9, c8, ba, bb, af, I, c9, da, db, dc, J, dd int32
	var bc, K, bd, be, bf, ag, L, de, df, dg, dh, N, di, bg, O, bh int32
	var dj, bi, dk, dl, dm, dn, bj, do, dp, bk, dq, dr, ds, dt, du, dv int32
	var dw, dx, o, dy int32
	var ah, bl, bm, bn, dz, u, bo, dA, v, bp, dB, bq, dC, dD, P, dE float64
	var e, dF, d, w, br, dG, dH, dI, bs, bt, bu float64
	var bv, bw, p, q, bx, by, bz, bA, bB, bC, dJ, dK, dL, dM, dN, dO int64
	var bD, dP, bE, bF, bG, bH int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bI, bK, bM, bR, b4, b5, b7, ca, cn, co, cq, cC, cE, cN, c0, c1
	_, _, _, _, _, _ = c3, c5, c6, dj, dn, ds
	bI = 0
	bJ = m.G0
	b = bJ - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, _consts[40])) = 1
	*(*int64)(unsafe.Add(a, _consts[41])) = 0
	f = *(*int32)(unsafe.Add(a, _consts[42]))
	Q = *(*int32)(unsafe.Add(a, _consts[43]))
	if Q <= f {
		goto v
	}
	ah = *(*float64)(unsafe.Add(a, _consts[44]))
	if base.F64_eq(ah, float64(0)) != 0 {
		goto w
	}
	bK = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	bl = *(*float64)(unsafe.Add(a, _consts[45]))
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(ai+base.I32_trunc_sat_f64_u(bl)+f<<1)+4)))
	c = ai
	bn = bl
	ak = bL
x:
	switch ak&65535 + -91 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
v:
	dw = Fn1234(m)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	o = dw
b:
	m.G0 = b + 224
	return o
i:
	bG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bG
	bH = 4677968977396236288
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bG
	Fn1205(m, b, b+112)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bM = 0
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	bm = *(*float64)(unsafe.Add(a, _consts[45]))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aj+base.I32_trunc_sat_f64_u(bm)+f)+4)))
	c = aj
	bn = bm
	ak = bN
	goto x
z:
	z = f + 1
	if Q <= z {
		bk = -1
		goto j
	}
	A = c + base.I32_trunc_sat_f64_u(bn)
	if base.F64_eq(ah, float64(0)) != 0 {
		goto A
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(A+z<<1)+4)))
	Z = cs
B:
	if Z != 113 {
		bk = Z
		goto j
	}
	B = f + 2
	*(*int32)(unsafe.Add(a, _consts[42])) = B
	if Q <= B {
		goto i
	}
	if base.F64_eq(ah, float64(0)) != 0 {
		goto C
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(A+B<<1)+4)))
	aF = cu
D:
	if aF != 123 {
		goto i
	}
	cw = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = f + 3
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[10]))))
	aa = aG * 12
	C = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[11])))
	cx = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[12])))
	if uint32(cx) <= uint32(C) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[11]))) = C + aH
	cy = *(*int32)(unsafe.Add(a, _consts[13]))
	cz = 72
	*(*uint8)(unsafe.Add(a, uint32(cy+int32(uint32(C)>>4)))) = uint8(cz)
	D = C
F:
	cB = 0
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	E = aI + D
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = cB
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 4
	aJ = D + 16
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(E))) = cw
	base.MemoryFill(m, aI+aJ, int32(0), int32(32))
	cC = 0
	aK = *(*int32)(unsafe.Add(a, _consts[42]))
	cD = *(*int32)(unsafe.Add(a, _consts[43]))
	if cD <= aK {
		goto e
	}
	aL = aK
	F = D
G:
	bq = base.F64_convert_i32_u(F)
	G = aL
H:
	cE = 0
	dC = *(*float64)(unsafe.Add(a, _consts[45]))
	aM = c + base.I32_trunc_sat_f64_u(dC)
	dD = *(*float64)(unsafe.Add(a, _consts[44]))
	if base.F64_eq(dD, float64(0)) != 0 {
		goto I
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(aM+G<<1)+4)))
	ab = cF
J:
	if ab&65534 != 124 {
		goto K
	}
	aN = 1
	*(*int32)(unsafe.Add(a, _consts[42])) = G + aN
	l = c + F
	cH = *(*int32)(unsafe.Add(a, uint32(l)))
	if cH != aN {
		goto L
	}
	P = float64(0)
	cI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if cI == 0 {
		e = P
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	p = *(*int64)(unsafe.Add(a, uint32(c+cJ)))
	if p == 0 {
		e = float64(0)
		goto d
	}
	if 18444492273895866367 < uint64(p) {
		goto M
	}
	e = base.F64_reinterpret_i64(p)
d:
	cK = *(*int32)(unsafe.Add(a, uint32(l)))
	if cK == 0 {
		d = P
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if cL == 0 {
		d = P
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	q = *(*int64)(unsafe.Add(a, uint32(c+cM)))
	if q == 0 {
		d = P
		goto c
	}
	if 18444492273895866367 < uint64(q) {
		goto N
	}
	d = base.F64_reinterpret_i64(q)
c:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto k
	}
	aS = base.I32_trunc_sat_f64_s(e)
O:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto l
	}
	aV = base.I32_trunc_sat_f64_s(d)
P:
	aW = b + 208
	cN = 0
	cO = *(*int32)(unsafe.Add(a, _consts[46]))
	aX = (cO + 1) << 3
	ac = *(*int32)(unsafe.Add(a, _consts[47]))
	if aX <= ac {
		goto Q
	}
	if ac != 0 {
		goto R
	}
	w = float64(4096)
S:
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto m
	}
	aY = base.I32_trunc_sat_f64_s(w)
T:
	i = aY
U:
	if i < aX {
		i = i << 1
		goto U
	}
	if uint32(i) < 8193 {
		goto V
	}
	cQ = Fn2534(m, i, 0)
	a = m.M
	t = cQ
f:
	a0 = 2147483647
	if uint32(t) < uint32(a0) {
		goto W
	}
	ae = a0
X:
	br = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(br, float64(0)) != 0 {
		goto n
	}
	cY = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[46]))
	a1 = cZ << 3
	if a1 == cY {
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, a2+ae, a2+base.I32_trunc_sat_f64_u(br), a1)
n:
	*(*int64)(unsafe.Add(a, _consts[49])) = 195
	c0 = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(ae)
	*(*int32)(unsafe.Add(a, _consts[47])) = i
Q:
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(aW))) = bx
	c1 = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[46]))
	dG = *(*float64)(unsafe.Add(a, _consts[48]))
	a3 = c2<<3 + base.I32_trunc_sat_f64_u(dG)
	a4 = 2147483647
	if uint32(a3) < uint32(a4) {
		goto Y
	}
	a5 = a4
Z:
	a6 = c + a5
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(a6))) = aS
	c3 = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, _consts[46])) = c4 + 1
o:
	if ab != 125 {
		goto aa
	}
	o = -2
	goto b
y:
	*(*int32)(unsafe.Add(a, _consts[42])) = f + 1
	bO = Fn1236(m)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dz = *(*float64)(unsafe.Add(a, _consts[50]))
	R = c + bO*24 + base.I32_trunc_sat_f64_u(dz)
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bQ != 3 {
		goto ab
	}
	al = b + 208
	bR = 0
	bS = *(*int32)(unsafe.Add(a, _consts[46]))
	am = (bS + 1) << 3
	S = *(*int32)(unsafe.Add(a, _consts[47]))
	if am <= S {
		goto ac
	}
	if S != 0 {
		goto ad
	}
	u = float64(4096)
ae:
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto p
	}
	an = base.I32_trunc_sat_f64_s(u)
af:
	g = an
ag:
	if g < am {
		g = g << 1
		goto ag
	}
	if uint32(g) < 8193 {
		goto ah
	}
	bU = Fn2534(m, g, 0)
	a = m.M
	r = bU
g:
	ap = 2147483647
	if uint32(r) < uint32(ap) {
		goto ai
	}
	U = ap
aj:
	bo = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(bo, float64(0)) != 0 {
		goto q
	}
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[46]))
	aq = b3 << 3
	if aq == b2 {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, ar+U, ar+base.I32_trunc_sat_f64_u(bo), aq)
q:
	*(*int64)(unsafe.Add(a, _consts[49])) = 195
	b4 = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(U)
	*(*int32)(unsafe.Add(a, _consts[47])) = g
ac:
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(al))) = bv
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[46]))
	dA = *(*float64)(unsafe.Add(a, _consts[48]))
	as = b6<<3 + base.I32_trunc_sat_f64_u(dA)
	at = 2147483647
	if uint32(as) < uint32(at) {
		goto ak
	}
	au = at
al:
	*(*int64)(unsafe.Add(a, uint32(c+au))) = 4785070309113856
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, _consts[46])) = b8 + 1
	o = -2
	goto b
ab:
	b9 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	av = b + 208
	V = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[46]))
	aw = (cb + V) << 3
	W = *(*int32)(unsafe.Add(a, _consts[47]))
	if aw <= W {
		goto am
	}
	if W != 0 {
		goto an
	}
	v = float64(4096)
ao:
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto r
	}
	ax = base.I32_trunc_sat_f64_s(v)
ap:
	h = ax
aq:
	if h < aw {
		h = h << 1
		goto aq
	}
	if uint32(h) < 8193 {
		goto ar
	}
	cd = Fn2534(m, h, 0)
	a = m.M
	s = cd
h:
	az = 2147483647
	if uint32(s) < uint32(az) {
		goto as
	}
	Y = az
at:
	bp = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(bp, float64(0)) != 0 {
		goto s
	}
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[46]))
	aA = cm << 3
	if aA == cl {
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, aB+Y, aB+base.I32_trunc_sat_f64_u(bp), aA)
s:
	*(*int64)(unsafe.Add(a, _consts[49])) = 195
	cn = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(Y)
	*(*int32)(unsafe.Add(a, _consts[47])) = h
am:
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = bw
	*(*int64)(unsafe.Add(a, uint32(av))) = bw
	aC = V << 3
	if aC == 0 {
		goto au
	}
	co = 0
	dB = *(*float64)(unsafe.Add(a, _consts[48]))
	aD = c + base.I32_trunc_sat_f64_u(dB)
	cp = *(*int32)(unsafe.Add(a, _consts[46]))
	aE = 3
	base.MemoryCopy(m, aD+cp<<(uint(aE)%32), aD+b9<<(uint(aE)%32), aC)
au:
	cq = 0
	cr = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, _consts[46])) = cr + V
	o = -2
	goto b
a:
	return 0
p:
	bT = Fn2521(m, u)
	a = m.M
	an = bT
	goto af
ad:
	u = base.F64_convert_i32_s(S)
	goto ae
ah:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[30]))))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[10]))))
	T = ao * 12
	j = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[11])))
	bV = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[12])))
	if uint32(bV) <= uint32(j) {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[11]))) = j + x
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[13]))
	bY = 254
	*(*uint8)(unsafe.Add(a, uint32(bX+int32(uint32(j)>>4)))) = uint8(bY)
	if x == bW {
		r = j
		goto g
	}
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, b0+j, bZ, x)
	r = j
	goto g
av:
	b1 = Fn2534(m, x, 0)
	a = m.M
	r = b1
	goto g
ai:
	U = r
	goto aj
ak:
	au = as
	goto al
r:
	cc = Fn2521(m, v)
	a = m.M
	ax = cc
	goto ap
an:
	v = base.F64_convert_i32_s(W)
	goto ao
ar:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[30]))))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(ay<<1)+uint32(_consts[10]))))
	X = ay * 12
	k = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[11])))
	ce = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[12])))
	if uint32(ce) <= uint32(k) {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[11]))) = k + y
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[13]))
	ch = 254
	*(*uint8)(unsafe.Add(a, uint32(cg+int32(uint32(k)>>4)))) = uint8(ch)
	if y == cf {
		s = k
		goto h
	}
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, cj+k, ci, y)
	s = k
	goto h
aw:
	ck = Fn2534(m, y, 0)
	a = m.M
	s = ck
	goto h
as:
	Y = s
	goto at
j:
	*(*int32)(unsafe.Add(a, _consts[42])) = z
	dq = Fn1631(m, bk)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if dq <= -1 {
		goto ax
	}
	o = -2
	goto b
A:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(A+z)+4)))
	Z = ct
	goto B
C:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(A+B)+4)))
	aF = cv
	goto D
E:
	cA = Fn2534(m, aH, 72)
	a = m.M
	D = cA
	goto F
e:
	bE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bE
	bF = 4677974474954375168
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bF
	*(*int64)(unsafe.Add(a, uint32(b))) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bE
	Fn1205(m, b, b)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	goto e
I:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(aM+G)+4)))
	ab = cG
	goto J
K:
	dl = Fn1234(m)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_s(dl)
	bD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bD
	dP = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dP
	Fn2617(m, b+208, F, b+96)
	a = m.M
	dn = 0
	bj = *(*int32)(unsafe.Add(a, _consts[42]))
	do = *(*int32)(unsafe.Add(a, _consts[43]))
	if bj < do {
		G = bj
		goto H
	}
	goto ay
L:
	c5 = 0
	by = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = by
	c6 = 8
	bz = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bz
	dH = *(*float64)(unsafe.Add(a, _consts[41]))
	bA = int64(*(*uint32)(unsafe.Add(a, _consts[40])))
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	bC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bB
	a7 = Fn2638(m, b+80, b+64)
	a = m.M
	if a7 != 2 {
		a9 = a7
		goto az
	}
	if bA == 2 {
		goto t
	}
	if bA&4294967167 != 67 {
		goto t
	}
	a8 = base.I32_trunc_sat_f64_u(dH)
	if a8 == 0 {
		goto u
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c+a8)))
	a9 = base.B2i32(c7 == 0)
az:
	if a9 != 0 {
		goto u
	}
t:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dM
	Fn1632(m, b+128, b+48, b+32)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	dI = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_ne(dI, float64(0)) != 0 {
		goto o
	}
u:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = bq
	bs = *(*float64)(unsafe.Add(a, _consts[41]))
	if base.F64_ne(bs, float64(0)) != 0 {
		bu = bs
		goto aA
	}
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(ba<<1)+uint32(_consts[10]))))
	af = ba * 12
	I = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[11])))
	c9 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[12])))
	if uint32(c9) <= uint32(I) {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[11]))) = I + bb
	da = *(*int32)(unsafe.Add(a, _consts[13]))
	db = 72
	*(*uint8)(unsafe.Add(a, uint32(da+int32(uint32(I)>>4)))) = uint8(db)
	J = I
aC:
	dd = 0
	bc = *(*int32)(unsafe.Add(a, _consts[1]))
	K = bc + J
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = dd
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 4
	bd = J + 16
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	base.MemoryFill(m, bc+bd, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, _consts[40])) = 72
	bt = base.F64_convert_i32_u(J)
	*(*float64)(unsafe.Add(a, _consts[41])) = bt
	bu = bt
aA:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dO
	Fn2617(m, b+208, base.I32_trunc_sat_f64_u(bu), b+16)
	a = m.M
	goto o
M:
	if p&4398046511104 != 0 {
		aO = b + 208
		*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aO))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		dE = *(*float64)(unsafe.Add(a, uint32(b)+208))
		e = dE
		goto d
	}
	e = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto d
N:
	if q&4398046511104 != 0 {
		aP = b + 208
		*(*int64)(unsafe.Add(a, uint32(aP)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aP))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		dF = *(*float64)(unsafe.Add(a, uint32(b)+208))
		d = dF
		goto c
	}
	d = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto c
k:
	if base.F64_lt(e, float64(0)) != 0 {
		goto aD
	}
	aQ = 2147483647
aE:
	if base.F64_ne(e, e) != 0 {
		goto aF
	}
	aR = aQ
aG:
	aS = aR
	goto O
aD:
	aQ = -2147483648
	goto aE
aF:
	aR = 0
	goto aG
l:
	if base.F64_lt(d, float64(0)) != 0 {
		goto aH
	}
	aT = 2147483647
aI:
	if base.F64_ne(d, d) != 0 {
		goto aJ
	}
	aU = aT
aK:
	aV = aU
	goto P
aH:
	aT = -2147483648
	goto aI
aJ:
	aU = 0
	goto aK
m:
	cP = Fn2521(m, w)
	a = m.M
	aY = cP
	goto T
R:
	w = base.F64_convert_i32_s(ac)
	goto S
V:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[30]))))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<1)+uint32(_consts[10]))))
	ad = aZ * 12
	n = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[11])))
	cR = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[12])))
	if uint32(cR) <= uint32(n) {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[11]))) = n + H
	cS = 0
	cT = *(*int32)(unsafe.Add(a, _consts[13]))
	cU = 254
	*(*uint8)(unsafe.Add(a, uint32(cT+int32(uint32(n)>>4)))) = uint8(cU)
	if H == cS {
		t = n
		goto f
	}
	cV = 0
	cW = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, cW+n, cV, H)
	t = n
	goto f
aL:
	cX = Fn2534(m, H, 0)
	a = m.M
	t = cX
	goto f
W:
	ae = t
	goto X
Y:
	a5 = a3
	goto Z
aB:
	dc = Fn2534(m, bb, 72)
	a = m.M
	J = dc
	goto aC
aa:
	be = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(be<<1)+uint32(_consts[10]))))
	ag = be * 12
	L = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[11])))
	de = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[12])))
	if uint32(de) <= uint32(L) {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[11]))) = L + bf
	df = *(*int32)(unsafe.Add(a, _consts[13]))
	dg = 72
	*(*uint8)(unsafe.Add(a, uint32(df+int32(uint32(L)>>4)))) = uint8(dg)
	N = L
aN:
	di = 0
	bg = *(*int32)(unsafe.Add(a, _consts[1]))
	O = bg + N
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = di
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 4
	bh = N + 16
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	base.MemoryFill(m, bg+bh, int32(0), int32(32))
	dj = 0
	bi = *(*int32)(unsafe.Add(a, _consts[42]))
	dk = *(*int32)(unsafe.Add(a, _consts[43]))
	if bi < dk {
		aL = bi
		F = N
		goto G
	}
	goto e
aM:
	dh = Fn2534(m, bf, 72)
	a = m.M
	N = dh
	goto aN
ax:
	ds = 0
	dt = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, _consts[42])) = dt + -1
	du = Fn1233(m)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	o = du
	goto b
}
func Fn1236(m *base.Module) int32 {
	a := m.M
	var gK, gL, b, r, bZ, gM, gN, gO, gP, gQ, gR, b0, b1, b2, s, aJ int32
	var c, gS, gT, gU, gV, gW, gX, b3, b4, S, b5, gY, T, gZ, g0, b6 int32
	var b7, aK, b8, b9, ca, aL, aM, cb, g1, g2, g3, g4, g5, cc, cd, ce int32
	var F, g6, g7, f, h, g8, g9, ha, hb, hc, hd, he, U, aN, hf, hg int32
	var hh, hi, hj, hk, aO, V, k, n, t, hl, u, aP, hm, hn, cf, aQ int32
	var ho, hp, cg, W, hq, hr, ch, ci, hs, aR, aS, cj, v, aT, ck, ht int32
	var cl, G, cm, cn, co, cp, cq, cr, cs, hu, ct, cu, aU, cv, cw, cx int32
	var cy, cz, aV, hv, X, Y, cA, Z, w, cB, aW, aX, cC, cD, cE, hw int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, aa, cN, aY, cO, g, aZ, hx, cP int32
	var hy, hz, cQ, a0, hA, cR, o, hB, cS, ab, a1, x, hC, hD, hE, hF int32
	var hG, hH, hI, H, cT, a2, hJ, hK, cU, cV, hL, hM, hN, cW, cX, cY int32
	var cZ, hO, hP, c0, c1, hQ, c2, hR, hS, a3, c3, hT, a4, a5, c4, y int32
	var a6, c5, hU, c6, I, c7, c8, c9, da, db, dc, dd, hV, de, df, a7 int32
	var dg, dh, di, dj, dk, a8, hW, ac, ad, dl, ae, z, dm, a9, ba, dn int32
	var do, dp, hX, dq, dr, ds, dt, du, dv, dw, dx, af, dy, bb, dz, J int32
	var hY, bc, dA, dB, dC, bd, be, dD, dE, dF, dG, dH, dI, bf, ag, ah int32
	var hZ, bg, h0, h1, dJ, dK, dL, dM, h2, h3, dN, ai, dO, dP, aj, ak int32
	var dQ, dR, h4, bh, bi, dS, al, bj, dT, h5, dU, h6, h7, dV, h8, h9 int32
	var dW, dX, ia, dY, ib, ic, dZ, d0, id, ie, am, l, p, K, ig, an int32
	var d1, ih, ii, d2, bk, ij, ik, d3, d4, d5, il, bl, bm, d6, A, bn int32
	var d7, im, d8, L, d9, ea, eb, ec, ed, ee, ef, in, eg, eh, bo, ei int32
	var ej, ek, el, em, bp, io, ao, ap, en, aq, B, eo, bq, br, ep, eq int32
	var er, ip, es, et, eu, ev, ew, ex, ey, ez, ar, eA, bs, eB, d, bt int32
	var iq, eC, ir, is, eD, bu, it, eE, q, iu, eF, as, bv, C, iv, iw int32
	var ix, iy, iz, iA, iB, N, eG, bw, iC, iD, eH, eI, iE, iF, iG, eJ int32
	var eK, eL, eM, iH, iI, eN, eO, iJ, eP, iK, iL, bx, eQ, iM, by, bz int32
	var eR, D, bA, eS, iN, eT, O, eU, eV, eW, eX, eY, eZ, e0, iO, e1 int32
	var e2, bB, e3, e4, e5, e6, e7, bC, iP, at, au, e8, av, E, e9, bD int32
	var bE, fa, fb, fc, iQ, fd, fe, ff, fg, fh, fi, fj, fk, aw, fl, bF int32
	var fm, iR, ax, bG, iS, ay, iT, fn, az, bH, bI, fo, fp, fq, iU, iV int32
	var fr, fs, ft, fu, fv, iW, iX, fw, aA, fx, fy, bJ, aB, bK, iY, iZ int32
	var i0, fz, fA, fB, fC, i1, i2, fD, fE, fF, P, i3, bL, fG, fH, fI int32
	var bM, bN, fJ, fK, fL, fM, fN, fO, bO, aC, aD, i4, bP, i5, i6, fP int32
	var fQ, fR, fS, i7, i8, fT, aE, fU, fV, aF, aG, fW, fX, i9, bQ, bR int32
	var e, i, j, ja, fY, jb, jc, fZ, jd, f0, f1, je, f2, f3, jf, f4 int32
	var jg, aH, f5, jh, aI, ji, jj, f6, f7, bS, f8, f9, ga, bT, bU, gb int32
	var jk, jl, jm, jn, jo, gc, gd, ge, gf, jp, jq int32
	var jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG float64
	var jH, jI, jJ, jK, Q, gg, jL, jM, jN, jO, jP, bV, gh, gi, jQ, jR float64
	var jS, jT, jU, jV, jW, jX, R, gj, jY, jZ, j0, j1, j2, bW, gk, gl float64
	var j3, j4, bX, gm, gn, j5, j6, j7, j8, j9, ka, kb, kc, kd float64
	var ke, kf, kg, kh, gp, ki, kj, kk, kl, gq, gr, gs, km, kn, ko, kp int64
	var kq, kr, ks, kt, ku, kv, gt, gu, kw, kx, gv, ky, kz, kA, kB, kC int64
	var kD, kE, kF, gw, gx, gy, gz, gA, kG, kH, bY, kI, kJ, gB, gC, kK int64
	var kL, kM, kN, kO, kP, kQ, kR, gD, kS, kT, gE, gF, kU, kV, kW, kX int64
	var gG, gH, gI, gJ int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gK, gM, gP, gS, gV, g7, g8, g9, hc, hf, hi, hl, hs, hv, hy, hL
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hM, hO, hT, hW, h0, h2, h4, h5, ic, ig, il, io, ir, iE, iF, iH
	_, _, _, _, _, _, _, _, _, _, _ = iM, iP, iU, iW, iY, i1, i5, i7, i9, ja, jc
	gK = 0
	gL = m.G0
	b = gL - 496
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 0
	r = *(*int32)(unsafe.Add(a, _consts[42]))
	bZ = *(*int32)(unsafe.Add(a, _consts[43]))
	if r < bZ {
		goto M
	}
	s = r
	aJ = 0
n:
	c = *(*int32)(unsafe.Add(a, _consts[46]))
	if bZ <= s {
		goto o
	}
	ju = *(*float64)(unsafe.Add(a, _consts[44]))
	if base.F64_eq(ju, float64(0)) != 0 {
		goto N
	}
	gS = 0
	gT = *(*int32)(unsafe.Add(a, _consts[1]))
	jv = *(*float64)(unsafe.Add(a, _consts[45]))
	gU = int32(*(*uint16)(unsafe.Add(a, uint32(gT+base.I32_trunc_sat_f64_u(jv)+s<<1)+4)))
	b3 = gU
O:
	if b3 != 93 {
		goto o
	}
	*(*int64)(unsafe.Add(a, _consts[40])) = 1
	b4 = 0
	*(*int64)(unsafe.Add(a, _consts[41])) = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = s + 1
	ke = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kf
	S = Fn1210(m, c, b4)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, _consts[51]))
	if b5&2 == b4 {
		T = S
		goto p
	}
	if S < 1 {
		T = S
		goto p
	}
	gY = Fn1209(m, c, S, base.B2i32(b5&144 == 0))
	a = m.M
	T = gY
p:
	jx = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(jx, float64(0)) != 0 {
		goto P
	}
	gZ = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = T
	aM = gZ
Q:
	if aL != 1 {
		goto c
	}
	jz = *(*float64)(unsafe.Add(a, _consts[48]))
	cb = aM + base.I32_trunc_sat_f64_u(jz) + c<<3
	g1 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if g1 != 0 {
		goto c
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	if g2 < 1114111 {
		goto c
	}
	g3 = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = c
	g4 = Fn1049(m, 3, g3)
	a = m.M
	ce = g4
R:
	gf = ce
S:
	m.G0 = b + 496
	return gf
M:
	jr = *(*float64)(unsafe.Add(a, _consts[44]))
	if base.F64_eq(jr, float64(0)) != 0 {
		goto T
	}
	gM = 0
	gN = *(*int32)(unsafe.Add(a, _consts[1]))
	js = *(*float64)(unsafe.Add(a, _consts[45]))
	gO = int32(*(*uint16)(unsafe.Add(a, uint32(gN+base.I32_trunc_sat_f64_u(js)+r<<1)+4)))
	b0 = gO
U:
	if b0 != 94 {
		s = r
		aJ = 0
		goto n
	}
	b1 = 1
	b2 = r + b1
	*(*int32)(unsafe.Add(a, _consts[42])) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 4607182418800017408
	s = b2
	aJ = b1
	goto n
T:
	gP = 0
	gQ = *(*int32)(unsafe.Add(a, _consts[1]))
	jt = *(*float64)(unsafe.Add(a, _consts[45]))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(gQ+base.I32_trunc_sat_f64_u(jt)+r)+4)))
	b0 = gR
	goto U
q:
	gI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gI
	gJ = 4673804027350220800
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gI
	Fn1205(m, b, b+96)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	gG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gG
	gH = 4678003062256697344
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gG
	Fn1205(m, b, b+48)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	F = Fn1237(m)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	kg = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kg
	g7 = 0
	kh = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kh
	f = *(*int32)(unsafe.Add(a, _consts[42]))
	h = *(*int32)(unsafe.Add(a, _consts[43]))
	g8 = base.B2i32(h <= f)
	if h <= f {
		U = -1
		goto r
	}
	jB = *(*float64)(unsafe.Add(a, _consts[44]))
	if base.F64_eq(jB, float64(0)) != 0 {
		goto V
	}
	g9 = 0
	ha = *(*int32)(unsafe.Add(a, _consts[1]))
	jC = *(*float64)(unsafe.Add(a, _consts[45]))
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(ha+base.I32_trunc_sat_f64_u(jC)+f<<1)+4)))
	U = hb
r:
	aN = f + 1
	if h <= aN {
		goto e
	}
	jE = *(*float64)(unsafe.Add(a, _consts[44]))
	if base.F64_eq(jE, float64(0)) != 0 {
		goto W
	}
	hf = 0
	hg = *(*int32)(unsafe.Add(a, _consts[1]))
	jF = *(*float64)(unsafe.Add(a, _consts[45]))
	hh = int32(*(*uint16)(unsafe.Add(a, uint32(hg+base.I32_trunc_sat_f64_u(jF)+aN<<1)+4)))
	aO = hh
X:
	if U != 38 {
		goto s
	}
	if aO != 38 {
		goto s
	}
	if h <= f {
		e = f
		i = F
		j = h
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	k = f
	n = F
	t = h
Y:
	hl = 0
	jH = *(*float64)(unsafe.Add(a, _consts[45]))
	u = V + base.I32_trunc_sat_f64_u(jH)
	jI = *(*float64)(unsafe.Add(a, _consts[44]))
	aP = base.F64_eq(jI, float64(0))
	if aP != 0 {
		goto Z
	}
	hm = int32(*(*uint16)(unsafe.Add(a, uint32(u+k<<1)+4)))
	cf = hm
aa:
	if cf != 38 {
		e = k
		i = n
		j = t
		goto b
	}
	aQ = k + 1
	if t <= aQ {
		e = k
		i = n
		j = t
		goto b
	}
	if aP != 0 {
		goto ab
	}
	ho = int32(*(*uint16)(unsafe.Add(a, uint32(u+aQ<<1)+4)))
	cg = ho
ac:
	if cg != 38 {
		e = k
		i = n
		j = t
		goto b
	}
	W = k + 2
	*(*int32)(unsafe.Add(a, _consts[42])) = W
	if t <= W {
		goto ad
	}
	if aP != 0 {
		goto ae
	}
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(u+W<<1)+4)))
	ch = hq
af:
	if ch == 38 {
		goto ag
	}
ad:
	ci = n + c
	if n < 2 {
		goto ah
	}
	hs = 0
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	jJ = *(*float64)(unsafe.Add(a, _consts[48]))
	aS = base.I32_trunc_sat_f64_u(jJ)
	cj = aR + aS
	v = c + 1
ai:
	aT = v << 3
	ck = cj + aT
	ht = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	if v <= c {
		aU = aT
		goto t
	}
	G = aT
	cm = v + -1
aj:
	cn = cj + G
	co = *(*int32)(unsafe.Add(a, uint32(cn+-8)))
	if co <= cl {
		aU = G
		goto t
	}
	cp = aS + G
	cq = 2147483647
	if uint32(cp) < uint32(cq) {
		goto ak
	}
	cr = cq
al:
	cs = aR + cr
	hu = *(*int32)(unsafe.Add(a, uint32(cn+-4)))
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = hu
	*(*int32)(unsafe.Add(a, uint32(cs))) = co
	ct = G + -8
	cu = cm + -1
	if c <= cu {
		G = ct
		cm = cu
		goto aj
	}
	aU = ct
t:
	cv = aU + aS
	cw = 2147483647
	if uint32(cv) < uint32(cw) {
		goto am
	}
	cx = cw
an:
	cy = aR + cx
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = ht
	*(*int32)(unsafe.Add(a, uint32(cy))) = cl
	cz = v + 1
	if cz < v {
		goto ao
	}
	aV = cz
ap:
	if aV < ci {
		v = aV
		goto ai
	}
ah:
	if n < 1 {
		aY = c
		goto aq
	}
	hv = 0
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	jK = *(*float64)(unsafe.Add(a, _consts[48]))
	Y = base.I32_trunc_sat_f64_u(jK)
	cA = X + Y
	Z = X + (Y + c<<3)
	w = c
	cB = c
ar:
	aW = w << 3
	aX = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	cC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if w <= c {
		goto u
	}
	cD = *(*int32)(unsafe.Add(a, uint32(cA+aW+-4)))
	if cD+1 < cC {
		goto u
	}
	if aX <= cD {
		aa = w
		goto v
	}
	cE = aW + -8
	hw = *(*int32)(unsafe.Add(a, uint32(cA+cE)))
	cF = cE + Y
	cG = 2147483647
	if uint32(cF) < uint32(cG) {
		goto as
	}
	cH = cG
at:
	cI = X + cH
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(cI))) = hw
	aa = w
v:
	cN = cB + 1
	if cN < ci {
		Z = Z + 8
		w = aa
		cB = cN
		goto ar
	}
	aY = aa
aq:
	*(*int32)(unsafe.Add(a, _consts[46])) = aY
	cO = aY - c
	g = *(*int32)(unsafe.Add(a, _consts[46]))
	aZ = Fn1235(m)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	if aZ < 0 {
		goto au
	}
	cP = b + 480
	hy = 0
	hz = *(*int32)(unsafe.Add(a, _consts[46]))
	cQ = (hz + 1) << 3
	a0 = *(*int32)(unsafe.Add(a, _consts[47]))
	if cQ <= a0 {
		goto av
	}
	if a0 != 0 {
		goto aw
	}
	Q = float64(4096)
ax:
	if base.F64_gt(Q, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(Q, float64(2.147483648e+09)) == 0 {
		goto w
	}
	cR = base.I32_trunc_sat_f64_s(Q)
ay:
	o = cR
az:
	if o < cQ {
		o = o << 1
		goto az
	}
	if uint32(o) < 8193 {
		goto aA
	}
	hB = Fn2534(m, o, 0)
	a = m.M
	H = hB
f:
	cT = 2147483647
	if uint32(H) < uint32(cT) {
		goto aB
	}
	a2 = cT
aC:
	gg = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(gg, float64(0)) != 0 {
		goto x
	}
	hJ = 0
	hK = *(*int32)(unsafe.Add(a, _consts[46]))
	cU = hK << 3
	if cU == hJ {
		goto x
	}
	cV = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, cV+a2, cV+base.I32_trunc_sat_f64_u(gg), cU)
x:
	*(*int64)(unsafe.Add(a, _consts[49])) = 195
	hL = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(a2)
	*(*int32)(unsafe.Add(a, _consts[47])) = o
av:
	gp = 0
	*(*int64)(unsafe.Add(a, uint32(cP)+8)) = gp
	*(*int64)(unsafe.Add(a, uint32(cP))) = gp
	hM = 0
	hN = *(*int32)(unsafe.Add(a, _consts[46]))
	jL = *(*float64)(unsafe.Add(a, _consts[48]))
	cW = hN<<3 + base.I32_trunc_sat_f64_u(jL)
	cX = 2147483647
	if uint32(cW) < uint32(cX) {
		goto aD
	}
	cY = cX
aE:
	cZ = V + cY
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(cZ))) = aZ
	hO = 0
	hP = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, _consts[46])) = hP + 1
au:
	ki = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ki
	kj = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = kj
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 4607182418800017408
	kk = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = kl
	gq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gq
	gr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gq
	jM = *(*float64)(unsafe.Add(a, uint32(b)+416))
	gs = int64(*(*uint32)(unsafe.Add(a, uint32(b)+424)))
	c0 = Fn2638(m, b+176, b+160)
	a = m.M
	if c0 != 2 {
		c2 = c0
		goto aF
	}
	if gs == 2 {
		goto g
	}
	if gs&4294967167 != 67 {
		goto g
	}
	c1 = base.I32_trunc_sat_f64_u(jM)
	if c1 == 0 {
		goto aG
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(V+c1)))
	c2 = base.B2i32(hQ == 0)
aF:
	if c2 == 0 {
		goto g
	}
aG:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 0
aH:
	ks = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kt
	hS = *(*int32)(unsafe.Add(a, _consts[46]))
	a3 = hS - g
	c3 = a3 + g
	if a3 < 2 {
		goto aI
	}
	hT = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	jN = *(*float64)(unsafe.Add(a, _consts[48]))
	a5 = base.I32_trunc_sat_f64_u(jN)
	c4 = a4 + a5
	y = g + 1
aJ:
	a6 = y << 3
	c5 = c4 + a6
	hU = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if y <= g {
		a7 = a6
		goto y
	}
	I = a6
	c7 = y + -1
aK:
	c8 = c4 + I
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+-8)))
	if c9 <= c6 {
		a7 = I
		goto y
	}
	da = a5 + I
	db = 2147483647
	if uint32(da) < uint32(db) {
		goto aL
	}
	dc = db
aM:
	dd = a4 + dc
	hV = *(*int32)(unsafe.Add(a, uint32(c8+-4)))
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = hV
	*(*int32)(unsafe.Add(a, uint32(dd))) = c9
	de = I + -8
	df = c7 + -1
	if g <= df {
		I = de
		c7 = df
		goto aK
	}
	a7 = de
y:
	dg = a7 + a5
	dh = 2147483647
	if uint32(dg) < uint32(dh) {
		goto aN
	}
	di = dh
aO:
	dj = a4 + di
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = hU
	*(*int32)(unsafe.Add(a, uint32(dj))) = c6
	dk = y + 1
	if dk < y {
		goto aP
	}
	a8 = dk
aQ:
	if a8 < c3 {
		y = a8
		goto aJ
	}
aI:
	if a3 < 1 {
		bb = g
		goto aR
	}
	hW = 0
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	jO = *(*float64)(unsafe.Add(a, _consts[48]))
	ad = base.I32_trunc_sat_f64_u(jO)
	dl = ac + ad
	ae = ac + (ad + g<<3)
	z = g
	dm = g
aS:
	a9 = z << 3
	ba = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	dn = *(*int32)(unsafe.Add(a, uint32(ae)))
	if z <= g {
		goto z
	}
	do = *(*int32)(unsafe.Add(a, uint32(dl+a9+-4)))
	if do+1 < dn {
		goto z
	}
	if ba <= do {
		af = z
		goto A
	}
	dp = a9 + -8
	hX = *(*int32)(unsafe.Add(a, uint32(dl+dp)))
	dq = dp + ad
	dr = 2147483647
	if uint32(dq) < uint32(dr) {
		goto aT
	}
	ds = dr
aU:
	dt = ac + ds
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(dt))) = hX
	af = z
A:
	dy = dm + 1
	if dy < c3 {
		ae = ae + 8
		z = af
		dm = dy
		goto aS
	}
	bb = af
aR:
	*(*int32)(unsafe.Add(a, _consts[46])) = bb
	dz = bb - g
	J = *(*int32)(unsafe.Add(a, _consts[46]))
	hY = m.G0
	bc = hY - 16
	m.G0 = bc
	if cO < 1 {
		aj = J
		goto h
	}
	if dz < 1 {
		aj = J
		goto h
	}
	dA = 0
	jP = *(*float64)(unsafe.Add(a, _consts[48]))
	dB = *(*int32)(unsafe.Add(a, _consts[1]))
	dC = J
	bV = jP
	bd = dA
	be = dA
aV:
	dD = dB + base.I32_trunc_sat_f64_u(bV)
	dE = 3
	dF = dD + (be+c)<<(uint(dE)%32)
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = dD + (bd+g)<<(uint(dE)%32)
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	if dI < dG {
		goto aW
	}
	bf = dI
aX:
	ag = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	hZ = base.B2i32(ag < ah)
	if ag < ah {
		goto aY
	}
	bg = ah
aZ:
	if bg < bf {
		ai = dC
		gi = bV
		goto a0
	}
	Fn1051(m, bc, 1)
	a = m.M
	h0 = 0
	h1 = *(*int32)(unsafe.Add(a, _consts[46]))
	gh = *(*float64)(unsafe.Add(a, _consts[48]))
	dJ = h1<<3 + base.I32_trunc_sat_f64_u(gh)
	dK = 2147483647
	if uint32(dJ) < uint32(dK) {
		goto a1
	}
	dL = dK
a2:
	dM = dB + dL
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(dM))) = bf
	h2 = 0
	h3 = *(*int32)(unsafe.Add(a, _consts[46]))
	dN = h3 + 1
	*(*int32)(unsafe.Add(a, _consts[46])) = dN
	ai = dN
	gi = gh
a0:
	dO = be + hZ
	if cO <= dO {
		aj = ai
		goto h
	}
	dP = bd + base.B2i32(ah <= ag)
	if dP < dz {
		dC = ai
		bV = gi
		bd = dP
		be = dO
		goto aV
	}
	aj = ai
h:
	m.G0 = bc + 16
	ak = aj - J
	dQ = ak << 3
	if dQ == 0 {
		goto a3
	}
	jQ = *(*float64)(unsafe.Add(a, _consts[48]))
	dR = V + base.I32_trunc_sat_f64_u(jQ)
	base.MemoryCopy(m, dR+c<<3, dR+J<<3, dQ)
a3:
	h4 = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = ak + c
	bh = *(*int32)(unsafe.Add(a, _consts[42]))
	bi = *(*int32)(unsafe.Add(a, _consts[43]))
	if bh < bi {
		k = bh
		n = ak
		t = bi
		goto Y
	}
	e = bh
	i = ak
	j = bi
b:
	if j <= e {
		goto q
	}
	j6 = *(*float64)(unsafe.Add(a, _consts[44]))
	if base.F64_eq(j6, float64(0)) != 0 {
		goto a4
	}
	ja = 0
	fY = *(*int32)(unsafe.Add(a, _consts[1]))
	j7 = *(*float64)(unsafe.Add(a, _consts[45]))
	jb = int32(*(*uint16)(unsafe.Add(a, uint32(fY+base.I32_trunc_sat_f64_u(j7)+e<<1)+4)))
	f0 = jb
	f1 = fY
a5:
	if f0 != 93 {
		goto q
	}
	je = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = e + 1
	if aJ == je {
		goto B
	}
	gD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gD
	kS = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kT
	gE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gD
	j9 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	gF = int64(*(*uint32)(unsafe.Add(a, uint32(b)+424)))
	f2 = Fn2638(m, b+80, b+64)
	a = m.M
	if f2 != 2 {
		f4 = f2
		goto a6
	}
	if gF == 2 {
		goto d
	}
	if gF&4294967167 != 67 {
		goto d
	}
	f3 = base.I32_trunc_sat_f64_u(j9)
	if f3 == 0 {
		goto B
	}
	jf = *(*int32)(unsafe.Add(a, uint32(f1+f3)))
	f4 = base.B2i32(jf == 0)
a6:
	if f4 == 0 {
		goto d
	}
B:
	kU = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kV
	jg = 0
	aH = Fn1210(m, c, i)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, _consts[51]))
	if f5&2 == jg {
		aI = aH
		goto C
	}
	if aH < 1 {
		aI = aH
		goto C
	}
	jh = Fn1209(m, c, aH, base.B2i32(f5&144 == 0))
	a = m.M
	aI = jh
C:
	ka = *(*float64)(unsafe.Add(a, uint32(b+32)))
	if base.F64_ne(ka, float64(0)) != 0 {
		goto a7
	}
	ji = *(*int32)(unsafe.Add(a, _consts[1]))
	bT = aI
	bU = ji
a8:
	if bT != 1 {
		goto i
	}
	kc = *(*float64)(unsafe.Add(a, _consts[48]))
	gb = bU + base.I32_trunc_sat_f64_u(kc) + c<<3
	jk = *(*int32)(unsafe.Add(a, uint32(gb)))
	if jk != 0 {
		goto i
	}
	jl = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	if jl < 1114111 {
		goto i
	}
	jm = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = c
	jn = Fn1049(m, 3, jm)
	a = m.M
	ge = jn
a9:
	kW = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, _consts[40])) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, _consts[41])) = kX
	gf = ge
	goto S
N:
	gV = 0
	gW = *(*int32)(unsafe.Add(a, _consts[1]))
	jw = *(*float64)(unsafe.Add(a, _consts[45]))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(gW+base.I32_trunc_sat_f64_u(jw)+s)+4)))
	b3 = gX
	goto O
P:
	g0 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[1]))
	b7 = Fn1210(m, c, T)
	a = m.M
	aK = Fn1212(m, c, b7, 1114111)
	a = m.M
	b8 = aK << 3
	if b8 == g0 {
		goto ba
	}
	jy = *(*float64)(unsafe.Add(a, _consts[48]))
	b9 = b6 + base.I32_trunc_sat_f64_u(jy)
	ca = 3
	base.MemoryCopy(m, b9+c<<(uint(ca)%32), b9+(b7+c)<<(uint(ca)%32), b8)
ba:
	*(*int32)(unsafe.Add(a, _consts[46])) = aK + c
	aL = aK
	aM = b6
	goto Q
c:
	g5 = 0
	cc = Fn1049(m, 2, g5)
	a = m.M
	jA = *(*float64)(unsafe.Add(a, _consts[50]))
	cd = aM + cc*24 + base.I32_trunc_sat_f64_u(jA)
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = c
	ce = cc
	goto R
a:
	return 0
V:
	hc = 0
	hd = *(*int32)(unsafe.Add(a, _consts[1]))
	jD = *(*float64)(unsafe.Add(a, _consts[45]))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(hd+base.I32_trunc_sat_f64_u(jD)+f)+4)))
	U = he
	goto r
bb:
	if h <= f {
		e = f
		i = F
		j = h
		goto b
	}
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	l = f
	p = F
	K = h
bc:
	ig = 0
	jU = *(*float64)(unsafe.Add(a, _consts[45]))
	an = am + base.I32_trunc_sat_f64_u(jU)
	jV = *(*float64)(unsafe.Add(a, _consts[44]))
	d1 = base.F64_eq(jV, float64(0))
	if d1 != 0 {
		goto bd
	}
	ih = int32(*(*uint16)(unsafe.Add(a, uint32(an+l<<1)+4)))
	d2 = ih
be:
	if d2 != 45 {
		e = l
		i = p
		j = K
		goto b
	}
	bk = l + 1
	if K <= bk {
		e = l
		i = p
		j = K
		goto b
	}
	if d1 != 0 {
		goto bf
	}
	ij = int32(*(*uint16)(unsafe.Add(a, uint32(an+bk<<1)+4)))
	d3 = ij
bg:
	if d3 != 45 {
		e = l
		i = p
		j = K
		goto b
	}
	d4 = 2
	*(*int32)(unsafe.Add(a, _consts[42])) = l + d4
	d5 = p + c
	if p < d4 {
		goto bh
	}
	il = 0
	bl = *(*int32)(unsafe.Add(a, _consts[1]))
	jW = *(*float64)(unsafe.Add(a, _consts[48]))
	bm = base.I32_trunc_sat_f64_u(jW)
	d6 = bl + bm
	A = c + 1
bi:
	bn = A << 3
	d7 = d6 + bn
	im = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if A <= c {
		bo = bn
		goto D
	}
	L = bn
	d9 = A + -1
bj:
	ea = d6 + L
	eb = *(*int32)(unsafe.Add(a, uint32(ea+-8)))
	if eb <= d8 {
		bo = L
		goto D
	}
	ec = bm + L
	ed = 2147483647
	if uint32(ec) < uint32(ed) {
		goto bk
	}
	ee = ed
bl:
	ef = bl + ee
	in = *(*int32)(unsafe.Add(a, uint32(ea+-4)))
	*(*int32)(unsafe.Add(a, uint32(ef)+4)) = in
	*(*int32)(unsafe.Add(a, uint32(ef))) = eb
	eg = L + -8
	eh = d9 + -1
	if c <= eh {
		L = eg
		d9 = eh
		goto bj
	}
	bo = eg
D:
	ei = bo + bm
	ej = 2147483647
	if uint32(ei) < uint32(ej) {
		goto bm
	}
	ek = ej
bn:
	el = bl + ek
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = im
	*(*int32)(unsafe.Add(a, uint32(el))) = d8
	em = A + 1
	if em < A {
		goto bo
	}
	bp = em
bp:
	if bp < d5 {
		A = bp
		goto bi
	}
bh:
	if p < 1 {
		bs = c
		goto bq
	}
	io = 0
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	jX = *(*float64)(unsafe.Add(a, _consts[48]))
	ap = base.I32_trunc_sat_f64_u(jX)
	en = ao + ap
	aq = ao + (ap + c<<3)
	B = c
	eo = c
br:
	bq = B << 3
	br = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	ep = *(*int32)(unsafe.Add(a, uint32(aq)))
	if B <= c {
		goto E
	}
	eq = *(*int32)(unsafe.Add(a, uint32(en+bq+-4)))
	if eq+1 < ep {
		goto E
	}
	if br <= eq {
		ar = B
		goto F
	}
	er = bq + -8
	ip = *(*int32)(unsafe.Add(a, uint32(en+er)))
	es = er + ap
	et = 2147483647
	if uint32(es) < uint32(et) {
		goto bs
	}
	eu = et
bt:
	ev = ao + eu
	*(*int32)(unsafe.Add(a, uint32(ev)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(ev))) = ip
	ar = B
F:
	eA = eo + 1
	if eA < d5 {
		aq = aq + 8
		B = ar
		eo = eA
		goto br
	}
	bs = ar
bq:
	*(*int32)(unsafe.Add(a, _consts[46])) = bs
	eB = bs - c
	d = *(*int32)(unsafe.Add(a, _consts[46]))
	bt = Fn1235(m)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	if bt < 0 {
		goto bu
	}
	eC = b + 480
	ir = 0
	is = *(*int32)(unsafe.Add(a, _consts[46]))
	eD = (is + 1) << 3
	bu = *(*int32)(unsafe.Add(a, _consts[47]))
	if eD <= bu {
		goto bv
	}
	if bu != 0 {
		goto bw
	}
	R = float64(4096)
bx:
	if base.F64_gt(R, float64(-2.147483649e+09)) == 0 {
		goto G
	}
	if base.F64_lt(R, float64(2.147483648e+09)) == 0 {
		goto G
	}
	eE = base.I32_trunc_sat_f64_s(R)
by:
	q = eE
bz:
	if q < eD {
		q = q << 1
		goto bz
	}
	if uint32(q) < 8193 {
		goto bA
	}
	iu = Fn2534(m, q, 0)
	a = m.M
	N = iu
j:
	eG = 2147483647
	if uint32(N) < uint32(eG) {
		goto bB
	}
	bw = eG
bC:
	gj = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(gj, float64(0)) != 0 {
		goto H
	}
	iC = 0
	iD = *(*int32)(unsafe.Add(a, _consts[46]))
	eH = iD << 3
	if eH == iC {
		goto H
	}
	eI = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, eI+bw, eI+base.I32_trunc_sat_f64_u(gj), eH)
H:
	*(*int64)(unsafe.Add(a, _consts[49])) = 195
	iE = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(bw)
	*(*int32)(unsafe.Add(a, _consts[47])) = q
bv:
	gA = 0
	*(*int64)(unsafe.Add(a, uint32(eC)+8)) = gA
	*(*int64)(unsafe.Add(a, uint32(eC))) = gA
	iF = 0
	iG = *(*int32)(unsafe.Add(a, _consts[46]))
	jY = *(*float64)(unsafe.Add(a, _consts[48]))
	eJ = iG<<3 + base.I32_trunc_sat_f64_u(jY)
	eK = 2147483647
	if uint32(eJ) < uint32(eK) {
		goto bD
	}
	eL = eK
bE:
	eM = am + eL
	*(*int32)(unsafe.Add(a, uint32(eM)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(eM))) = bt
	iH = 0
	iI = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, _consts[46])) = iI + 1
bu:
	kG = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kG
	kH = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = kH
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bY
	kI = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = kJ
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bY
	gB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bY
	jZ = *(*float64)(unsafe.Add(a, uint32(b)+416))
	gC = int64(*(*uint32)(unsafe.Add(a, uint32(b)+424)))
	eN = Fn2638(m, b+256, b+240)
	a = m.M
	if eN != 2 {
		eP = eN
		goto bF
	}
	if gC == 2 {
		goto k
	}
	if gC&4294967167 != 67 {
		goto k
	}
	eO = base.I32_trunc_sat_f64_u(jZ)
	if eO == 0 {
		goto bG
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(am+eO)))
	eP = base.B2i32(iJ == 0)
bF:
	if eP == 0 {
		goto k
	}
bG:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 0
bH:
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kR
	iL = *(*int32)(unsafe.Add(a, _consts[46]))
	bx = iL - d
	eQ = bx + d
	if bx < 2 {
		goto bI
	}
	iM = 0
	by = *(*int32)(unsafe.Add(a, _consts[1]))
	j0 = *(*float64)(unsafe.Add(a, _consts[48]))
	bz = base.I32_trunc_sat_f64_u(j0)
	eR = by + bz
	D = d + 1
bJ:
	bA = D << 3
	eS = eR + bA
	iN = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	if D <= d {
		bB = bA
		goto I
	}
	O = bA
	eU = D + -1
bK:
	eV = eR + O
	eW = *(*int32)(unsafe.Add(a, uint32(eV+-8)))
	if eW <= eT {
		bB = O
		goto I
	}
	eX = bz + O
	eY = 2147483647
	if uint32(eX) < uint32(eY) {
		goto bL
	}
	eZ = eY
bM:
	e0 = by + eZ
	iO = *(*int32)(unsafe.Add(a, uint32(eV+-4)))
	*(*int32)(unsafe.Add(a, uint32(e0)+4)) = iO
	*(*int32)(unsafe.Add(a, uint32(e0))) = eW
	e1 = O + -8
	e2 = eU + -1
	if d <= e2 {
		O = e1
		eU = e2
		goto bK
	}
	bB = e1
I:
	e3 = bB + bz
	e4 = 2147483647
	if uint32(e3) < uint32(e4) {
		goto bN
	}
	e5 = e4
bO:
	e6 = by + e5
	*(*int32)(unsafe.Add(a, uint32(e6)+4)) = iN
	*(*int32)(unsafe.Add(a, uint32(e6))) = eT
	e7 = D + 1
	if e7 < D {
		goto bP
	}
	bC = e7
bQ:
	if bC < eQ {
		D = bC
		goto bJ
	}
bI:
	if bx < 1 {
		bF = d
		goto bR
	}
	iP = 0
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	j1 = *(*float64)(unsafe.Add(a, _consts[48]))
	au = base.I32_trunc_sat_f64_u(j1)
	e8 = at + au
	av = at + (au + d<<3)
	E = d
	e9 = d
bS:
	bD = E << 3
	bE = *(*int32)(unsafe.Add(a, uint32(av+4)))
	fa = *(*int32)(unsafe.Add(a, uint32(av)))
	if E <= d {
		goto J
	}
	fb = *(*int32)(unsafe.Add(a, uint32(e8+bD+-4)))
	if fb+1 < fa {
		goto J
	}
	if bE <= fb {
		aw = E
		goto K
	}
	fc = bD + -8
	iQ = *(*int32)(unsafe.Add(a, uint32(e8+fc)))
	fd = fc + au
	fe = 2147483647
	if uint32(fd) < uint32(fe) {
		goto bT
	}
	ff = fe
bU:
	fg = at + ff
	*(*int32)(unsafe.Add(a, uint32(fg)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(fg))) = iQ
	aw = E
K:
	fl = e9 + 1
	if fl < eQ {
		av = av + 8
		E = aw
		e9 = fl
		goto bS
	}
	bF = aw
bR:
	*(*int32)(unsafe.Add(a, _consts[46])) = bF
	fm = bF - d
	iR = 0
	ax = *(*int32)(unsafe.Add(a, _consts[46]))
	bG = 1114111
	iS = m.G0
	ay = iS - 16
	m.G0 = ay
	if fm < 1 {
		aB = iR
		bK = ax
		goto L
	}
	iT = 0
	fn = *(*int32)(unsafe.Add(a, _consts[1]))
	j2 = *(*float64)(unsafe.Add(a, _consts[48]))
	az = fn + d<<3
	bH = d + 1
	bI = iT
	fo = ax
	bW = j2
bV:
	fp = base.I32_trunc_sat_f64_u(bW)
	fq = *(*int32)(unsafe.Add(a, uint32(az+fp)))
	if fq <= bI {
		aA = fo
		gl = bW
		fx = fp
		goto bW
	}
	Fn1051(m, ay, 1)
	a = m.M
	iU = 0
	iV = *(*int32)(unsafe.Add(a, _consts[46]))
	gk = *(*float64)(unsafe.Add(a, _consts[48]))
	fr = base.I32_trunc_sat_f64_u(gk)
	fs = iV<<3 + fr
	ft = 2147483647
	if uint32(fs) < uint32(ft) {
		goto bX
	}
	fu = ft
bY:
	fv = fn + fu
	*(*int32)(unsafe.Add(a, uint32(fv)+4)) = fq + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = bI
	iW = 0
	iX = *(*int32)(unsafe.Add(a, _consts[46]))
	fw = iX + 1
	*(*int32)(unsafe.Add(a, _consts[46])) = fw
	aA = fw
	gl = gk
	fx = fr
bW:
	fy = *(*int32)(unsafe.Add(a, uint32(az+fx+4)))
	bJ = fy + 1
	if bG <= fy {
		aB = bJ
		bK = aA
		goto L
	}
	if bH < fm+d {
		az = az + 8
		bH = bH + 1
		bI = bJ
		fo = aA
		bW = gl
		goto bV
	}
	aB = bJ
	bK = aA
L:
	if bG < aB {
		fE = bK
		goto bZ
	}
	Fn1051(m, ay, 1)
	a = m.M
	iY = 0
	iZ = *(*int32)(unsafe.Add(a, _consts[1]))
	i0 = *(*int32)(unsafe.Add(a, _consts[46]))
	j3 = *(*float64)(unsafe.Add(a, _consts[48]))
	fz = i0<<3 + base.I32_trunc_sat_f64_u(j3)
	fA = 2147483647
	if uint32(fz) < uint32(fA) {
		goto b0
	}
	fB = fA
b1:
	fC = iZ + fB
	*(*int32)(unsafe.Add(a, uint32(fC)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(fC))) = aB
	i1 = 0
	i2 = *(*int32)(unsafe.Add(a, _consts[46]))
	fD = i2 + 1
	*(*int32)(unsafe.Add(a, _consts[46])) = fD
	fE = fD
bZ:
	m.G0 = ay + 16
	fF = fE - ax
	P = *(*int32)(unsafe.Add(a, _consts[46]))
	i3 = m.G0
	bL = i3 - 16
	m.G0 = bL
	if eB < 1 {
		aF = P
		goto l
	}
	if fF < 1 {
		aF = P
		goto l
	}
	fG = 0
	j4 = *(*float64)(unsafe.Add(a, _consts[48]))
	fH = *(*int32)(unsafe.Add(a, _consts[1]))
	fI = P
	bX = j4
	bM = fG
	bN = fG
b2:
	fJ = fH + base.I32_trunc_sat_f64_u(bX)
	fK = 3
	fL = fJ + (bN+c)<<(uint(fK)%32)
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = fJ + (bM+ax)<<(uint(fK)%32)
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	if fO < fM {
		goto b3
	}
	bO = fO
b4:
	aC = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(fN)+4))
	i4 = base.B2i32(aC < aD)
	if aC < aD {
		goto b5
	}
	bP = aD
b6:
	if bP < bO {
		aE = fI
		gn = bX
		goto b7
	}
	Fn1051(m, bL, 1)
	a = m.M
	i5 = 0
	i6 = *(*int32)(unsafe.Add(a, _consts[46]))
	gm = *(*float64)(unsafe.Add(a, _consts[48]))
	fP = i6<<3 + base.I32_trunc_sat_f64_u(gm)
	fQ = 2147483647
	if uint32(fP) < uint32(fQ) {
		goto b8
	}
	fR = fQ
b9:
	fS = fH + fR
	*(*int32)(unsafe.Add(a, uint32(fS)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(fS))) = bO
	i7 = 0
	i8 = *(*int32)(unsafe.Add(a, _consts[46]))
	fT = i8 + 1
	*(*int32)(unsafe.Add(a, _consts[46])) = fT
	aE = fT
	gn = gm
b7:
	fU = bN + i4
	if eB <= fU {
		aF = aE
		goto l
	}
	fV = bM + base.B2i32(aD <= aC)
	if fV < fF {
		fI = aE
		bX = gn
		bM = fV
		bN = fU
		goto b2
	}
	aF = aE
l:
	m.G0 = bL + 16
	aG = aF - P
	fW = aG << 3
	if fW == 0 {
		goto ca
	}
	j5 = *(*float64)(unsafe.Add(a, _consts[48]))
	fX = am + base.I32_trunc_sat_f64_u(j5)
	base.MemoryCopy(m, fX+c<<3, fX+P<<3, fW)
ca:
	i9 = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = aG + c
	bQ = *(*int32)(unsafe.Add(a, _consts[42]))
	bR = *(*int32)(unsafe.Add(a, _consts[43]))
	if bQ < bR {
		l = bQ
		p = aG
		K = bR
		goto bc
	}
	e = bQ
	i = aG
	j = bR
	goto b
ag:
	gy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gy
	gz = 4677998664210186240
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gy
	Fn1205(m, b, b+16)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if h <= f {
		goto cb
	}
	dS = *(*int32)(unsafe.Add(a, _consts[1]))
	al = f
	bj = F
	dT = h
cc:
	h5 = 0
	jR = *(*float64)(unsafe.Add(a, _consts[45]))
	dU = dS + base.I32_trunc_sat_f64_u(jR)
	jS = *(*float64)(unsafe.Add(a, _consts[44]))
	if base.F64_eq(jS, float64(0)) != 0 {
		goto cd
	}
	h6 = int32(*(*uint16)(unsafe.Add(a, uint32(dU+al<<1)+4)))
	dV = h6
ce:
	if dV == 93 {
		e = al
		i = bj
		j = dT
		goto b
	}
	h8 = Fn1237(m)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	ku = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ku
	kv = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = kv
	gt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gt
	gu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gu
	kw = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = kx
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gt
	jT = *(*float64)(unsafe.Add(a, uint32(b)+416))
	gv = int64(*(*uint32)(unsafe.Add(a, uint32(b)+424)))
	dW = Fn2638(m, b+336, b+320)
	a = m.M
	if dW != 2 {
		dY = dW
		goto cf
	}
	if gv == 2 {
		goto m
	}
	if gv&4294967167 != 67 {
		goto m
	}
	dX = base.I32_trunc_sat_f64_u(jT)
	if dX == 0 {
		goto cg
	}
	ia = *(*int32)(unsafe.Add(a, uint32(dS+dX)))
	dY = base.B2i32(ia == 0)
cf:
	if dY == 0 {
		goto m
	}
cg:
	ky = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kz
ch:
	kE = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kF
	ic = 0
	dZ = *(*int32)(unsafe.Add(a, _consts[42]))
	d0 = *(*int32)(unsafe.Add(a, _consts[43]))
	if dZ < d0 {
		al = dZ
		bj = h8 + bj
		dT = d0
		goto cc
	}
cb:
	gw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gw
	gx = 4673804027350220800
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gw
	Fn1205(m, b, b+272)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	hi = 0
	hj = *(*int32)(unsafe.Add(a, _consts[1]))
	jG = *(*float64)(unsafe.Add(a, _consts[45]))
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(hj+base.I32_trunc_sat_f64_u(jG)+aN)+4)))
	aO = hk
	goto X
s:
	if U != 45 {
		goto e
	}
	if aO == 45 {
		goto bb
	}
	goto e
Z:
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(u+k)+4)))
	cf = hn
	goto aa
ab:
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(u+aQ)+4)))
	cg = hp
	goto ac
ae:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(u+W)+4)))
	ch = hr
	goto af
ak:
	cr = cp
	goto al
am:
	cx = cv
	goto an
ao:
	aV = 2147483647
	goto ap
u:
	cJ = aW + Y
	cK = 2147483647
	if uint32(cJ) < uint32(cK) {
		goto ci
	}
	cL = cK
cj:
	cM = X + cL
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(cM))) = cC
	aa = w + 1
	goto v
as:
	cH = cF
	goto at
ci:
	cL = cJ
	goto cj
w:
	hA = Fn2521(m, Q)
	a = m.M
	cR = hA
	goto ay
aw:
	Q = base.F64_convert_i32_s(a0)
	goto ax
aA:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[30]))))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(cS<<1)+uint32(_consts[10]))))
	a1 = cS * 12
	x = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[11])))
	hC = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[12])))
	if uint32(hC) <= uint32(x) {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[11]))) = x + ab
	hD = 0
	hE = *(*int32)(unsafe.Add(a, _consts[13]))
	hF = 254
	*(*uint8)(unsafe.Add(a, uint32(hE+int32(uint32(x)>>4)))) = uint8(hF)
	if ab == hD {
		H = x
		goto f
	}
	hG = 0
	hH = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, hH+x, hG, ab)
	H = x
	goto f
ck:
	hI = Fn2534(m, ab, 0)
	a = m.M
	H = hI
	goto f
aB:
	a2 = H
	goto aC
aD:
	cY = cW
	goto aE
g:
	km = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kr
	Fn1055(m, b+480, b+144, b+128, b+112)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	goto aH
aL:
	dc = da
	goto aM
aN:
	di = dg
	goto aO
aP:
	a8 = 2147483647
	goto aQ
z:
	du = a9 + ad
	dv = 2147483647
	if uint32(du) < uint32(dv) {
		goto cl
	}
	dw = dv
cm:
	dx = ac + dw
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(dx))) = dn
	af = z + 1
	goto A
aT:
	ds = dq
	goto aU
cl:
	dw = du
	goto cm
aW:
	bf = dG
	goto aX
aY:
	bg = ag
	goto aZ
a1:
	dL = dJ
	goto a2
cd:
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(dU+al)+4)))
	dV = h7
	goto ce
m:
	kA = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = kD
	Fn1054(m, b+480, b+304, b+288)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	goto ch
bd:
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(an+l)+4)))
	d2 = ii
	goto be
bf:
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(an+bk)+4)))
	d3 = ik
	goto bg
bk:
	ee = ec
	goto bl
bm:
	ek = ei
	goto bn
bo:
	bp = 2147483647
	goto bp
E:
	ew = bq + ap
	ex = 2147483647
	if uint32(ew) < uint32(ex) {
		goto cn
	}
	ey = ex
co:
	ez = ao + ey
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(ez))) = ep
	ar = B + 1
	goto F
bs:
	eu = es
	goto bt
cn:
	ey = ew
	goto co
G:
	it = Fn2521(m, R)
	a = m.M
	eE = it
	goto by
bw:
	R = base.F64_convert_i32_s(bu)
	goto bx
bA:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[30]))))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(eF<<1)+uint32(_consts[10]))))
	bv = eF * 12
	C = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[11])))
	iv = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[12])))
	if uint32(iv) <= uint32(C) {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[11]))) = C + as
	iw = 0
	ix = *(*int32)(unsafe.Add(a, _consts[13]))
	iy = 254
	*(*uint8)(unsafe.Add(a, uint32(ix+int32(uint32(C)>>4)))) = uint8(iy)
	if as == iw {
		N = C
		goto j
	}
	iz = 0
	iA = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, iA+C, iz, as)
	N = C
	goto j
cp:
	iB = Fn2534(m, as, 0)
	a = m.M
	N = iB
	goto j
bB:
	bw = N
	goto bC
bD:
	eL = eJ
	goto bE
k:
	kK = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = kP
	Fn1055(m, b+480, b+224, b+208, b+192)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	goto bH
bL:
	eZ = eX
	goto bM
bN:
	e5 = e3
	goto bO
bP:
	bC = 2147483647
	goto bQ
J:
	fh = bD + au
	fi = 2147483647
	if uint32(fh) < uint32(fi) {
		goto cq
	}
	fj = fi
cr:
	fk = at + fj
	*(*int32)(unsafe.Add(a, uint32(fk)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(fk))) = fa
	aw = E + 1
	goto K
bT:
	ff = fd
	goto bU
cq:
	fj = fh
	goto cr
bX:
	fu = fs
	goto bY
b0:
	fB = fz
	goto b1
b3:
	bO = fM
	goto b4
b5:
	bP = aC
	goto b6
b8:
	fR = fP
	goto b9
a4:
	jc = 0
	fZ = *(*int32)(unsafe.Add(a, _consts[1]))
	j8 = *(*float64)(unsafe.Add(a, _consts[45]))
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(fZ+base.I32_trunc_sat_f64_u(j8)+e)+4)))
	f0 = jd
	f1 = fZ
	goto a5
a7:
	jj = 0
	f6 = *(*int32)(unsafe.Add(a, _consts[1]))
	f7 = Fn1210(m, c, aI)
	a = m.M
	bS = Fn1212(m, c, f7, 1114111)
	a = m.M
	f8 = bS << 3
	if f8 == jj {
		goto cs
	}
	kb = *(*float64)(unsafe.Add(a, _consts[48]))
	f9 = f6 + base.I32_trunc_sat_f64_u(kb)
	ga = 3
	base.MemoryCopy(m, f9+c<<(uint(ga)%32), f9+(f7+c)<<(uint(ga)%32), f8)
cs:
	*(*int32)(unsafe.Add(a, _consts[46])) = bS + c
	bT = bS
	bU = f6
	goto a8
i:
	jo = 0
	gc = Fn1049(m, 2, jo)
	a = m.M
	kd = *(*float64)(unsafe.Add(a, _consts[50]))
	gd = bU + gc*24 + base.I32_trunc_sat_f64_u(kd)
	*(*int32)(unsafe.Add(a, uint32(gd)+8)) = bT
	*(*int32)(unsafe.Add(a, uint32(gd)+4)) = c
	ge = gc
	goto a9
}
func Fn1237(m *base.Module) int32 {
	a := m.M
	var at, b, au, h, av, aw, ax, o, A, ay, az, B, aA, aB, C, aC int32
	var c, D, p, E, F, aD, aE, G, aF, aG, H, s, aH, I, aI, aJ int32
	var J, t, aK, K, d, aL, L, q, u, f, aM, aN, aO, aP, aQ, aR int32
	var aS, i, N, v, aT, aU, O, P, aV, aW, aX, Q, R, S, T, aY int32
	var aZ, U, a0, a1, j, V, a2, a3, W, w, a4, X, e, a5, Y, r int32
	var x, g, a6, a7, a8, a9, ba, bb, bc, k, Z, y, bd, be, aa, ab int32
	var bf, bg, bh, ac, ad, ae, af, bi, bj, ag, z int32
	var ah, ai, aj, ak, l, al, bk, n, am, bl float64
	var an, ao, ap, aq, ar, as int64
	_, _, _, _, _, _, _, _, _, _, _ = ax, az, aB, aI, aV, aW, aY, a2, bf, bg, bi
	at = m.G0
	b = at - 80
	m.G0 = b
	au = *(*int32)(unsafe.Add(a, _consts[46]))
	h = Fn1235(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if -1 < h {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, _consts[46]))
	z = aw
e:
	m.G0 = b + 80
	return z - au
j:
	ax = 0
	o = *(*int32)(unsafe.Add(a, _consts[42]))
	A = *(*int32)(unsafe.Add(a, _consts[43]))
	if o < A {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	j = ay
b:
	V = b + 64
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[46]))
	W = (a3 + 1) << 3
	w = *(*int32)(unsafe.Add(a, _consts[47]))
	if W <= w {
		goto l
	}
	if w != 0 {
		goto m
	}
	n = float64(4096)
n:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto f
	}
	X = base.I32_trunc_sat_f64_s(n)
o:
	e = X
p:
	if e < W {
		e = e << 1
		goto p
	}
	if uint32(e) < 8193 {
		goto q
	}
	a5 = Fn2534(m, e, 0)
	a = m.M
	k = a5
c:
	Z = 2147483647
	if uint32(k) < uint32(Z) {
		goto r
	}
	y = Z
s:
	am = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(am, float64(0)) != 0 {
		goto g
	}
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[46]))
	aa = be << 3
	if aa == bd {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, ab+y, ab+base.I32_trunc_sat_f64_u(am), aa)
g:
	*(*int64)(unsafe.Add(a, _consts[49])) = 195
	bf = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(y)
	*(*int32)(unsafe.Add(a, _consts[47])) = e
l:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(V))) = as
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[46]))
	bl = *(*float64)(unsafe.Add(a, _consts[48]))
	ac = bh<<3 + base.I32_trunc_sat_f64_u(bl)
	ad = 2147483647
	if uint32(ac) < uint32(ad) {
		goto t
	}
	ae = ad
u:
	af = j + ae
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(af))) = h
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[46]))
	ag = bj + 1
	*(*int32)(unsafe.Add(a, _consts[46])) = ag
	z = ag
	goto e
a:
	return 0
k:
	ah = *(*float64)(unsafe.Add(a, _consts[44]))
	if base.F64_eq(ah, float64(0)) != 0 {
		goto v
	}
	az = 0
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = *(*float64)(unsafe.Add(a, _consts[45]))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(B+base.I32_trunc_sat_f64_u(ai)+o<<1)+4)))
	c = B
	ak = ai
	D = aA
w:
	if D != 45 {
		j = c
		goto b
	}
	p = o + 1
	if A <= p {
		goto x
	}
	E = c + base.I32_trunc_sat_f64_u(ak)
	if base.F64_eq(ah, float64(0)) != 0 {
		goto y
	}
	F = E + p<<1
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(F)+4)))
	if aD == 93 {
		j = c
		goto b
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(F)+4)))
	H = aE
z:
	if H == 45 {
		j = c
		goto b
	}
x:
	*(*int32)(unsafe.Add(a, _consts[42])) = p
	s = Fn1235(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if s <= -1 {
		goto A
	}
	if uint32(s) < uint32(h) {
		goto B
	}
	I = b + 64
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[46]))
	J = (aJ + 1) << 3
	t = *(*int32)(unsafe.Add(a, _consts[47]))
	if J <= t {
		goto C
	}
	if t != 0 {
		goto D
	}
	l = float64(4096)
E:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto h
	}
	K = base.I32_trunc_sat_f64_s(l)
F:
	d = K
G:
	if d < J {
		d = d << 1
		goto G
	}
	if uint32(d) < 8193 {
		goto H
	}
	aL = Fn2534(m, d, 0)
	a = m.M
	i = aL
d:
	N = 2147483647
	if uint32(i) < uint32(N) {
		goto I
	}
	v = N
J:
	al = *(*float64)(unsafe.Add(a, _consts[48]))
	if base.F64_eq(al, float64(0)) != 0 {
		goto i
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[46]))
	O = aU << 3
	if O == aT {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, P+v, P+base.I32_trunc_sat_f64_u(al), O)
i:
	*(*int64)(unsafe.Add(a, _consts[49])) = 195
	aV = 0
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(v)
	*(*int32)(unsafe.Add(a, _consts[47])) = d
C:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(I))) = an
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[46]))
	bk = *(*float64)(unsafe.Add(a, _consts[48]))
	Q = aX<<3 + base.I32_trunc_sat_f64_u(bk)
	R = 2147483647
	if uint32(Q) < uint32(R) {
		goto K
	}
	S = R
L:
	T = c + S
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(T))) = h
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[46]))
	U = aZ + 1
	*(*int32)(unsafe.Add(a, _consts[46])) = U
	z = U
	goto e
v:
	aB = 0
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = *(*float64)(unsafe.Add(a, _consts[45]))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(C+base.I32_trunc_sat_f64_u(aj)+o)+4)))
	c = C
	ak = aj
	D = aC
	goto w
y:
	G = E + p
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if aF == 93 {
		j = c
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	H = aG
	goto z
B:
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	ar = 4673837012699054080
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	Fn1205(m, b, b+16)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	ap = 4673826017582776320
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn1205(m, b, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aK = Fn2521(m, l)
	a = m.M
	K = aK
	goto F
D:
	l = base.F64_convert_i32_s(t)
	goto E
H:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+7)>>3))+uint32(_consts[30]))))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[10]))))
	u = L * 12
	f = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[11])))
	aM = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[12])))
	if uint32(aM) <= uint32(f) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[11]))) = f + q
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[13]))
	aP = 254
	*(*uint8)(unsafe.Add(a, uint32(aO+int32(uint32(f)>>4)))) = uint8(aP)
	if q == aN {
		i = f
		goto d
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aR+f, aQ, q)
	i = f
	goto d
M:
	aS = Fn2534(m, q, 0)
	a = m.M
	i = aS
	goto d
I:
	v = i
	goto J
K:
	S = Q
	goto L
f:
	a4 = Fn2521(m, n)
	a = m.M
	X = a4
	goto o
m:
	n = base.F64_convert_i32_s(w)
	goto n
q:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[30]))))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<1)+uint32(_consts[10]))))
	x = Y * 12
	g = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[11])))
	a6 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[12])))
	if uint32(a6) <= uint32(g) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[11]))) = g + r
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[13]))
	a9 = 254
	*(*uint8)(unsafe.Add(a, uint32(a8+int32(uint32(g)>>4)))) = uint8(a9)
	if r == a7 {
		k = g
		goto c
	}
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, bb+g, ba, r)
	k = g
	goto c
N:
	bc = Fn2534(m, r, 0)
	a = m.M
	k = bc
	goto c
r:
	y = k
	goto s
t:
	ae = ac
	goto u
}
func Fn1312(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, g, bY, r, E, Q, h, R, bZ, b0, S, T, b1, b2, F, U int64
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, V, v, cf, cg int64
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, W, X, Y, cr, cs, Z int64
	var ct, cu, cv, aa, ab, ac, ad, cw, cx, ae, af, cy, cz, ag, ah, cA int64
	var cB, ai, aj, cC, cD, cE, cF, ak, al, cG, cH, am, an, cI, cJ, cK int64
	var cL, cM, cN, ao, ap, cO, cP, aq, ar, as, at, cQ, cR, au, av, cS int64
	var cT, aw, cU, cV, ax, ay, cW, cX, az, aA, cY, cZ, aB, c0, c1, aC int64
	var aD, c2, c3, aE, aF, aG, aH, c4, c5, c6, c7, aI, aJ, c8, c9, G int64
	var da, db, dc, aK, aL, aM, dd, de, df, dg, dh, aN, aO, di, dj, H int64
	var dk, dl, dm, aP, aQ, aR, dn, do, dp, dq, dr, aS, aT, ds, dt, I int64
	var du, dv, dw, aU, aV, aW, dx, dy, dz, dA, dB, aX, dC, dD, aY, aZ int64
	var dE, dF, a0, dG, dH, a1, a2, dI, dJ, a3, a4, dK, dL, a5, a6, a7 int64
	var a8, a9, dM, dN, dO, dP, dQ, ba, bb, dR, dS, dT, dU, bc, bd, dV int64
	var dW, be, bf, dX, dY, bg, dZ, d0, d1, d2, d3, bh, bi, d4, d5, bj int64
	var d6, d7, d8, d9, ea, eb, ec int64
	var ed, b, w, i, ee, ef, eg, bk, eh, ei, ej, bl, ek, el, em, x int32
	var en, eo, bm, ep, eq, er, es, et, eu, ev, ew, bn, bo, bp, J, y int32
	var ex, ey, ez, z, K, bq, br, bs, eA, bt, bu, bv, eB, bw, bx, by int32
	var bz, eC, bA, bB, bC, eD, bD, bE, bF, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, L, eV, eW, eX, N, eY int32
	var eZ, e0, O, e1, e2, e3, e4, e5, e6, e7, e8, e9, s, j, fa, d int32
	var bG, bH, fb, A, fc, fd, t, k, fe, e, bI, bJ, ff, B, u, l int32
	var fg, f, bK, bL, fh, C, fi, fj, fk, fl, fm int32
	var fn, fo, D, P, bM, fp, fq, fr, fs, bN, n, o, p, q, ft, fu float64
	var bO, bP, bQ, bR, bS, bT, fv, fw, bU, bV, bW, bX, fx, fy, fz, fA float64
	var fB, fC, fD, fE, fF, fG, fH, fI float64
	c = 0
	ed = m.G0
	b = ed - 2080
	m.G0 = b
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
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	fn = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = w + base.I32_trunc_sat_f64_u(fn)
	ee = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(ee) < 2 {
		goto c
	}
	ef = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(ef) < 2 {
		goto c
	}
	eg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g = *(*int64)(unsafe.Add(a, uint32(w+eg)+8))
	if g == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(g) {
		goto z
	}
	P = base.F64_reinterpret_i64(g)
	E = 1
n:
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = P
	eh = *(*int32)(unsafe.Add(a, uint32(i)))
	if eh == 0 {
		goto A
	}
	ei = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ei != 0 {
		goto B
	}
A:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = Q
d:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = b0
	S = 4675418110419795968
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = S
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = T
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = T
	Fn1302(m, b+2064, b+1312, b+1296)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	F = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	U = F & 4294967295
	if U != 0 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(bM) != 0 {
		goto o
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b6
	Fn1172(m, l0, b+16, b)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
e:
	m.G0 = b + 2080
	return
C:
	Fn2532(m, 42, 47912)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn2532(m, 42, 47808)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn2532(m, 42, 47600)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn2532(m, 42, 47536)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn2532(m, 42, 47440)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	bo = 7
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(bn<<1)+uint32(_consts[10]))))
	J = bn * 12
	y = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[11])))
	ex = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[12])))
	if uint32(ex) <= uint32(y) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[11]))) = y + bp
	ey = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*uint8)(unsafe.Add(a, uint32(ey+int32(uint32(y)>>4)))) = uint8(bo)
	z = y
I:
	K = w + z
	*(*int64)(unsafe.Add(a, uint32(K))) = 281474976841728
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 0
	bq = z + 16
	br = 2147483647
	if uint32(bq) < uint32(br) {
		goto J
	}
	bs = br
K:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bs
	ab = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ab
	ac = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ac
	bN = base.F64_convert_i32_u(z)
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = bN
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ad
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ab
	Fn1121(m, b+2064, b+1152, b+1136)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto p
	}
	bv = base.I32_trunc_sat_f64_s(n)
L:
	ae = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ae
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = af
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = af
	Fn1121(m, b+1872, b+1120, b+1104)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto q
	}
	by = base.I32_trunc_sat_f64_s(o)
M:
	bz = by | bv
	if bz == 0 {
		goto N
	}
	ag = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ag
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ah
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ah
	Fn1121(m, b+2064, b+1088, b+1072)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	if base.F64_gt(p, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(p, float64(2.147483648e+09)) == 0 {
		goto r
	}
	bC = base.I32_trunc_sat_f64_s(p)
O:
	ai = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ai
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aj
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aj
	Fn1121(m, b+1872, b+1056, b+1040)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto s
	}
	bF = base.I32_trunc_sat_f64_s(q)
P:
	if bF|bC != 0 {
		goto G
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = cF
	ak = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ak
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = al
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = al
	Fn1170(m, b+1984, b+1024, b+1008, -1892672149)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = am
	an = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = am
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cL
	Fn1173(m, b+2064, b+992, b+976, b+960, -1892672149)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cN
	ao = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ao
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ap
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cP
	Fn1170(m, b+2064, b+944, b+928, 1512546099)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ar
	as = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = as
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = at
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aq
	Fn1173(m, b+2064, b+912, b+896, b+880, 1512546099)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	au = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = au
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = av
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cT
	Fn1170(m, b+1744, b+864, b+848, -1892672149)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+1752))
	if eJ != 0 {
		goto Q
	}
	ft = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	if base.I32_trunc_sat_f64_u(ft) == 0 {
		goto R
	}
Q:
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aw
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cV
	ax = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aw
	Fn1170(m, b+1712, b+832, b+816, -1892672149)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b)+1720))
	if eL != 6 {
		goto F
	}
R:
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ay
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cX
	az = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ay
	Fn1170(m, b+1680, b+800, b+784, 1512546099)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	eN = *(*int32)(unsafe.Add(a, uint32(b)+1688))
	if eN != 0 {
		goto S
	}
	fu = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	if base.I32_trunc_sat_f64_u(fu) == 0 {
		goto g
	}
S:
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aA
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cZ
	aB = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aA
	Fn1170(m, b+1648, b+768, b+752, 1512546099)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b)+1656))
	if eP == 6 {
		goto g
	}
	Fn2532(m, 42, 47568)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn2532(m, 42, 47352)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn2532(m, 42, 47272)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2532(m, 42, 47192)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2532(m, 42, 7248)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if g&4398046511104 == 0 {
		goto V
	}
	bk = b + 2064
	*(*int64)(unsafe.Add(a, uint32(bk)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bk))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	fo = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	D = fo
	r = bY
W:
	if r == 0 {
		goto c
	}
	if r != 7 {
		P = D
		E = r
		goto n
	}
	if base.I32_trunc_sat_f64_u(D) == 0 {
		goto c
	}
	P = D
	E = r
	goto n
V:
	D = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	r = int64(uint64(g)>>43) & 255
	goto W
B:
	ej = *(*int32)(unsafe.Add(a, uint32(i)+4))
	h = *(*int64)(unsafe.Add(a, uint32(w+ej)))
	if h == 0 {
		R = 0
		*(*int64)(unsafe.Add(a, uint32(b)+2072)) = R
		*(*int64)(unsafe.Add(a, uint32(b)+2064)) = R
		goto d
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+2064)) = h
		goto d
	}
	if h&4398046511104 != 0 {
		bl = b + 2064
		*(*int64)(unsafe.Add(a, uint32(bl)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bl))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
a:
	return
o:
	if U != 6 {
		goto X
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = F
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cd
	Fn1720(m, b+2000, b+1280, b+1264, b+1248, b+1232)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ce
	V = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = V
	fp = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	x = base.I32_trunc_sat_f64_u(fp)
	v = V & 4294967295
	if v != 0 {
		goto t
	}
	if x != 0 {
		goto t
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ci
	Fn1172(m, b+2064, b+1184, b+1168)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ck
	if x != 0 {
		goto f
	}
Y:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if eq != 0 {
		goto u
	}
	fq = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if base.I32_trunc_sat_f64_u(fq) != 0 {
		goto u
	}
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto e
t:
	bm = base.I32_wrap_i64(v)
	if bm&-129 == 67 {
		goto h
	}
	if bm < 6 {
		goto h
	}
	if base.B2i32(v == 7)&base.B2i32(x == 0) != 0 {
		goto h
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = co
	Fn1172(m, b+2064, b+1216, b+1200)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cq
	if v != 0 {
		goto f
	}
	if x != 0 {
		goto f
	}
	goto Y
X:
	Fn2532(m, 42, 47120)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	X = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = Y
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Fn1170(m, b+2064, b+64, b+48, 378559351)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = Z
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ct
	if base.I32_wrap_i64(Z) != 2 {
		goto Z
	}
	fr = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	if base.I32_trunc_sat_f64_u(fr) == 0 {
		goto U
	}
Z:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cv
	Fn1272(m, b+2064, b+32)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	fs = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	if base.F64_eq(fs, float64(0)) != 0 {
		goto T
	}
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	goto e
H:
	ez = Fn2534(m, bp, bo)
	a = m.M
	z = ez
	goto I
J:
	bs = bq
	goto K
p:
	if base.F64_lt(n, float64(0)) != 0 {
		goto aa
	}
	bt = 2147483647
ab:
	if base.F64_ne(n, n) != 0 {
		goto ac
	}
	bu = bt
ad:
	bv = bu
	goto L
aa:
	bt = -2147483648
	goto ab
ac:
	bu = 0
	goto ad
q:
	if base.F64_lt(o, float64(0)) != 0 {
		goto ae
	}
	bw = 2147483647
af:
	if base.F64_ne(o, o) != 0 {
		goto ag
	}
	bx = bw
ah:
	by = bx
	goto M
ae:
	bw = -2147483648
	goto af
ag:
	bx = 0
	goto ah
g:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dh
	aN = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aN
	aO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aO
	di = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aO
	Fn1170(m, b+2064, b+560, b+544, -2091850227)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = H
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dk
	if 1 < uint64(H+-1) {
		goto ai
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	bR = float64(0)
	N = base.F64_gt(bQ, bR) | base.F64_lt(bQ, bR)
v:
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_s(N)
	aP = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aP
	aQ = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aQ
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aR
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aP
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dp
	Fn1173(m, b+2064, b+512, b+496, b+480, -2091850227)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dr
	aS = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aS
	aT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aT
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dt
	Fn1170(m, b+2064, b+464, b+448, 378559351)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = I
	du = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = du
	if 1 < uint64(I+-1) {
		goto aj
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	bT = float64(0)
	O = base.F64_gt(bS, bT) | base.F64_lt(bS, bT)
w:
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_s(O)
	aU = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aU
	aV = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aV
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aW
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aU
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dz
	Fn1173(m, b+2064, b+416, b+400, b+384, 378559351)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dB
	Fn1272(m, b+2064, b+368)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if e3 != 0 {
		goto x
	}
	fv = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if base.I32_trunc_sat_f64_u(fv) != 0 {
		goto x
	}
	fw = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	if base.F64_eq(fw, float64(0)) != 0 {
		goto E
	}
	aX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aX
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dD
	aY = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	Fn1170(m, b+1488, b+112, b+96, 378559351)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	if 1 < uint64(aZ+-1) {
		goto ak
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	bV = float64(0)
	if base.F64_gt(bU, bV)|base.F64_lt(bU, bV) != 1 {
		goto i
	}
b:
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ec
	goto e
N:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = c1
	aC = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aC
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aD
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aD
	Fn1170(m, b+2064, b+736, b+720, 344506837)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aF
	aG = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aG
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aH
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aE
	Fn1173(m, b+2064, b+704, b+688, b+672, 344506837)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = c7
	aI = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aI
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aJ
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c9
	Fn1170(m, b+2064, b+656, b+640, 1217607948)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = G
	da = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = da
	if 1 < uint64(G+-1) {
		goto al
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	bP = float64(0)
	L = base.F64_gt(bO, bP) | base.F64_lt(bO, bP)
y:
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_s(L)
	aK = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aK
	aL = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aL
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aM
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aK
	df = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = df
	Fn1173(m, b+2064, b+608, b+592, b+576, 1217607948)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	goto g
r:
	if base.F64_lt(p, float64(0)) != 0 {
		goto am
	}
	bA = 2147483647
an:
	if base.F64_ne(p, p) != 0 {
		goto ao
	}
	bB = bA
ap:
	bC = bB
	goto O
am:
	bA = -2147483648
	goto an
ao:
	bB = 0
	goto ap
s:
	if base.F64_lt(q, float64(0)) != 0 {
		goto aq
	}
	bD = 2147483647
ar:
	if base.F64_ne(q, q) != 0 {
		goto as
	}
	bE = bD
at:
	bF = bE
	goto P
aq:
	bD = -2147483648
	goto ar
as:
	bE = 0
	goto at
al:
	if base.B2i32(G == 0) != 0 {
		L = 0
		goto y
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dc
	eU = Fn2518(m, b+624)
	a = m.M
	L = eU
	goto y
ai:
	if base.B2i32(H == 0) != 0 {
		N = 0
		goto v
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dm
	eX = Fn2518(m, b+528)
	a = m.M
	N = eX
	goto v
aj:
	if base.B2i32(I == 0) != 0 {
		O = 0
		goto w
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dw
	e0 = Fn2518(m, b+432)
	a = m.M
	O = e0
	goto w
x:
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = a0
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dH
	a1 = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a0
	Fn1170(m, b+1456, b+352, b+336, 378559351)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if 1 < uint64(a2+-1) {
		goto au
	}
	bW = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	bX = float64(0)
	if base.F64_gt(bW, bX)|base.F64_lt(bW, bX) != 1 {
		goto j
	}
	goto b
i:
	Fn2532(m, 42, 47696)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	if aZ == 0 {
		goto i
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dF
	e5 = Fn2518(m, b+80)
	a = m.M
	if e5 != 0 {
		goto b
	}
	goto i
j:
	a3 = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = a3
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = a4
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a4
	Fn1170(m, b+2064, b+304, b+288, 378559351)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = a6
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = a7
	a8 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a5
	s = b + 272
	j = b + 256
	fa = m.G0
	d = fa - 32
	m.G0 = d
	a9 = *(*int64)(unsafe.Add(a, uint32(s)+8))
	if a9 != 1 {
		goto av
	}
	dM = *(*int64)(unsafe.Add(a, uint32(j)+8))
	fx = *(*float64)(unsafe.Add(a, uint32(s)))
	fy = *(*float64)(unsafe.Add(a, uint32(j)))
	A = base.B2i32(dM == 1) & base.F64_eq(fx, fy)
k:
	m.G0 = d + 32
	if A == 0 {
		goto D
	}
	ba = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ba
	bb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bb
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bb
	Fn1170(m, b+2064, b+240, b+224, 1217607948)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dU
	bc = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bc
	bd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bd
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dW
	Fn1170(m, b+1376, b+208, b+192, 1217607948)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	be = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = be
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = be
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dY
	t = b + 176
	k = b + 160
	fe = m.G0
	e = fe - 32
	m.G0 = e
	bg = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if bg != 1 {
		goto aw
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(k)+8))
	fB = *(*float64)(unsafe.Add(a, uint32(t)))
	fC = *(*float64)(unsafe.Add(a, uint32(k)))
	B = base.B2i32(dZ == 1) & base.F64_eq(fB, fC)
l:
	m.G0 = e + 32
	bh = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bh
	bi = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bh
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d5
	u = b + 144
	l = b + 128
	fg = m.G0
	f = fg - 32
	m.G0 = f
	bj = *(*int64)(unsafe.Add(a, uint32(u)+8))
	if bj != 1 {
		goto ax
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	fF = *(*float64)(unsafe.Add(a, uint32(u)))
	fG = *(*float64)(unsafe.Add(a, uint32(l)))
	C = base.B2i32(d6 == 1) & base.F64_eq(fF, fG)
m:
	m.G0 = f + 32
	if B == 0 {
		goto b
	}
	if C == 0 {
		goto b
	}
	if bz == 0 {
		goto C
	}
	goto b
au:
	if a2 == 0 {
		goto j
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dJ
	e8 = Fn2518(m, b+320)
	a = m.M
	if e8 != 0 {
		goto b
	}
	goto j
av:
	bG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bH = base.I32_wrap_i64(a9)
	if bH&-129 != 67 {
		goto ay
	}
	if bG&-129 == 67 {
		dN = *(*int64)(unsafe.Add(a, uint32(s)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = dN
		dO = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = dO
		dP = *(*int64)(unsafe.Add(a, uint32(j)))
		*(*int64)(unsafe.Add(a, uint32(d))) = dP
		dQ = *(*int64)(unsafe.Add(a, uint32(j)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = dQ
		fb = Fn2625(m, d+16, d)
		a = m.M
		A = fb
		goto k
	}
ay:
	if bH != bG {
		A = 0
		goto k
	}
	fz = *(*float64)(unsafe.Add(a, uint32(s)))
	fA = *(*float64)(unsafe.Add(a, uint32(j)))
	A = base.B2i32(base.I32_trunc_sat_f64_u(fz) == base.I32_trunc_sat_f64_u(fA))
	goto k
aw:
	bI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bJ = base.I32_wrap_i64(bg)
	if bJ&-129 != 67 {
		goto az
	}
	if bI&-129 == 67 {
		d0 = *(*int64)(unsafe.Add(a, uint32(t)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = d0
		d1 = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = d1
		d2 = *(*int64)(unsafe.Add(a, uint32(k)))
		*(*int64)(unsafe.Add(a, uint32(e))) = d2
		d3 = *(*int64)(unsafe.Add(a, uint32(k)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = d3
		ff = Fn2625(m, e+16, e)
		a = m.M
		B = ff
		goto l
	}
az:
	if bJ != bI {
		B = 0
		goto l
	}
	fD = *(*float64)(unsafe.Add(a, uint32(t)))
	fE = *(*float64)(unsafe.Add(a, uint32(k)))
	B = base.B2i32(base.I32_trunc_sat_f64_u(fD) == base.I32_trunc_sat_f64_u(fE))
	goto l
ax:
	bK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bL = base.I32_wrap_i64(bj)
	if bL&-129 != 67 {
		goto aA
	}
	if bK&-129 == 67 {
		d7 = *(*int64)(unsafe.Add(a, uint32(u)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = d7
		d8 = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = d8
		d9 = *(*int64)(unsafe.Add(a, uint32(l)))
		*(*int64)(unsafe.Add(a, uint32(f))) = d9
		ea = *(*int64)(unsafe.Add(a, uint32(l)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = ea
		fh = Fn2625(m, f+16, f)
		a = m.M
		C = fh
		goto m
	}
aA:
	if bL != bK {
		C = 0
		goto m
	}
	fH = *(*float64)(unsafe.Add(a, uint32(u)))
	fI = *(*float64)(unsafe.Add(a, uint32(l)))
	C = base.B2i32(base.I32_trunc_sat_f64_u(fH) == base.I32_trunc_sat_f64_u(fI))
	goto m
}
