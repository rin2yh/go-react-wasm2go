package p128

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p127"
	"unsafe"
)

func Fn1657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c7, b, c8, c9, da, db, dc, dd, de, df, aw, dg, Y, dh, k, ax int32
	var Z, aa, ab, ay, h, az, di, dj, dk, dl, dm, dn, aA, do, dp, dq int32
	var G, dr, H, ac, ds, aB, aC, aD, dt, aE, du, aF, d, I, dv, J int32
	var ad, dw, aG, aH, aI, dx, dy, dz, dA, dB, aJ, K, aK, aL, u, dC int32
	var dD, dE, dF, ae, dG, aM, L, dH, dI, aN, N, aO, aP, af, dJ, dK int32
	var x, aQ, aR, dL, dM, dN, aS, aT, aU, aV, aW, dO, aX, aY, dP, dQ int32
	var y, aZ, a0, l, a1, ag, dR, dS, dT, dU, dV, dW, dX, dY, dZ, a2 int32
	var a3, ah, e, a4, d0, d1, d2, ai, d3, d4, d5, a5, d6, d7, a6, d8 int32
	var f, a7, O, d9, P, aj, ea, a8, a9, ba, eb, ec, ed, ee, bb, ak int32
	var ef, eg, bc, Q, eh, R, al, ei, bd, be, bf, ej, ek, el, em, en int32
	var bg, S, eo, T, am, ep, bh, bi, bj, eq, er, bk, es, bl, bm, i int32
	var bn, et, eu, z, U, ev, g, bo, ew, ex, ey, ez, eA, eB, eC, an int32
	var eD, bp, V, eE, eF, eG, bq, W, br, bs, ao, eH, eI, A, bt, bu int32
	var eJ, eK, eL, bv, bw, bx, by, bz, eM, bA, bB, eN, eO, eP, eQ, eR int32
	var eS int32
	var c, eT, eU, bC, eV, eW, eX, eY, eZ, e0, e1, e2, bD, e3, e4, bE int64
	var bF, e5, e6, bG, bH, e7, bI, e8, e9, fa, fb, fc, n, fd, fe, ff int64
	var fg, o, bJ, bK, fh, fi, fj, fk, fl, bL, bM, fm, bN, fn, fo, fp int64
	var fq, fr, fs, ft, fu, fv, ap, fw, fx, fy, fz, fA, fB, fC, fD, fE int64
	var fF, fG, bO, bP, fH, fI, fJ, fK, fL, fM, bQ, bR, bS, bT, fN, fO int64
	var fP, fQ, fR, fS, p, bU, bV, fT, bW, fU, fV, fW, bX, bY, fX, fY int64
	var bZ, aq, ar, b0, b1, b2, fZ, f0, f1, f2, f3, b3, b4, b5, f4, f5 int64
	var f6, f7, b6, b7, f8, f9, ga, gb, gc, gd, b8, ge, gf, gg, gh, b9 int64
	var gi, gj, q, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx int64
	var gy, gz, gA, gB, gC, ca, cb, gD, cc, gE, gF, gG, cd, gH, ce, cf int64
	var gI, gJ, cg, ch, r, gK, gL, gM, gN, s, ci, cj, gO, gP, gQ, gR int64
	var gS, ck, cl, gT, cm, gU, gV, B, gW, gX, gY, gZ, g0, g1, cn, co int64
	var g2, g3, g4, g5, cp, g6, g7, g8, g9, as, ha, hb, hc, hd, he, hf int64
	var hg, hh, hi, hj, hk, hl, hm, hn, ho, cq, cr, hp, hq, hr, hs, ht int64
	var hu, hv, hw, hx, hy, cs, hz, hA, ct, cu, hB, hC, hD, hE, hF, hG int64
	var hH, hI, hJ, hK, cv, cw, cx, hL, hM, hN, hO, hP, cy, hQ, hR, hS int64
	var hT, hU, hV, hW, hX, hY, cz, hZ, h0, h1, h2, h3, h4, h5, h6, cA int64
	var cB, cC, cD, h7, at, cE, cF, h8, h9, cG, ia, ib, ic, id, ie, ig int64
	var ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, iw int64
	var ix, iy, iz, iA, iB, iC, iD, cH, cI, v, cJ, cK, cL, cM, iE, iF int64
	var cN, cO, cP, cQ, iG, iH, iI, cR, cS, iJ, iK, iL, iM, iN, C, iO float64
	var cT, w, D, iP, iQ, cU, au, cV, E, iR, iS, iT, cW, cX, iU, X float64
	var iV, iW, cY, cZ, c0, iX, iY, c1, c2, iZ, i0, i1, j, i2, i3, i4 float64
	var F, i5, c3, c4, i6, i7, i8, t, i9, ja, c5, av, c6 float64
	c7 = m.G0
	b = c7 - 4416
	m.G0 = b
	if 33030144 <= uint32(b+2352) {
		goto A
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(c8-(b+2352)) < 131073 {
		goto A
	}
	Fn8678(m, b+2352)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
A:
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
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = c
	da = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if da != 0 {
		goto aa
	}
	eT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = eU
aa:
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(bC+-1) {
		goto ab
	}
	cN = *(*float64)(unsafe.Add(a, uint32(l3)))
	cO = float64(0)
	if base.F64_gt(cN, cO)|base.F64_lt(cN, cO) == 1 {
		goto B
	}
C:
	cI = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cI
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = v
	cJ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cJ
	cK = 4691205723005124608
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cK
	cL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = v
	cM = 4680773831558692864
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	Fn9123(m, b+2000, b+72, b+56, b+40, b+24)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iF
	Fn10015(m, b+8)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
B:
	eX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = eY
	Fn10157(m, b+2336, b+1640, 111328, 3722712)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = e2
	Fn9881(m, b+1920, b+1624, b+1608)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	if 1 < uint64(bD+-1) {
		goto ac
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	cQ = float64(0)
	if base.F64_gt(cP, cQ)|base.F64_lt(cP, cQ) == 1 {
		goto D
	}
E:
	aF = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	iK = *(*float64)(unsafe.Add(a, uint32(l2)))
	fD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fD == 7 {
		goto ad
	}
	I = aF
ae:
	if I == 0 {
		J = aF
		goto af
	}
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(d+I)+6)))
	J = dv
af:
	if J == 0 {
		goto F
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+J<<2&28)+uint32(_consts[2])))
	if int32(uint32(ad)>>16) != J {
		goto F
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d+I)+12))
	aG = d + dw
	aH = ad & 65535
	aI = aH << 3
	fE = int64(*(*uint8)(unsafe.Add(a, uint32(aG+aH+aI&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fE
	iL = *(*float64)(unsafe.Add(a, uint32(aG+aI+ad&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = iL
ag:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bO
	fH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fI
	Fn9881(m, b+2208, b+1352, b+1336)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fM
	Fn10157(m, b+2304, b+1320, 217480, 3722928)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bQ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bQ
	bR = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bT
	fN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	fO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fN
	Fn9870(m, b+2192, b+1304, b+1288, b+1272)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fQ
	Fn9551(m, b+4400, b+1256)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = fS
	iM = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	aJ = base.I32_trunc_sat_f64_u(iM)
	K = d + aJ
	aK = *(*int32)(unsafe.Add(a, uint32(K)))
	if aK < 1 {
		goto d
	}
	aL = aK
	u = 0
ah:
	if uint32(aL) <= uint32(u) {
		goto h
	}
	dC = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(dC) <= uint32(u) {
		goto h
	}
	dD = *(*int32)(unsafe.Add(a, uint32(K)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+dD+u<<3)))
	if p == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(p) {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
i:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bV
	fT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = fT
	if base.I32_wrap_i64(bV) != 0 {
		goto aj
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(aJ)
	bW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bW
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fU
	Fn9424(m, b+4400, b+1240, u)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = fW
aj:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bX
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fY
	Fn10157(m, b+2272, b+1224, 431216, 3723000)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bZ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2280)))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	if base.I32_wrap_i64(aq) != 1 {
		goto ak
	}
	ae = base.I32_wrap_i64(bZ)
	if ae == 72 {
		goto al
	}
	if ae == 81 {
		goto am
	}
	if ae != 0 {
		goto an
	}
	Fn10017(m, 42, 96824)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	if bC == 0 {
		goto C
	}
	eV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = eW
	db = Fn10003(m, b+1656)
	a = m.M
	if db == 0 {
		goto C
	}
	goto B
d:
	cH = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cH
	*(*int64)(unsafe.Add(a, uint32(l0))) = cH
	m.G0 = b + 4416
	return
D:
	bE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bE
	bF = 4684167749075730432
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bF
	e5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bE
	Fn9900(m, b+2320, b+1576, b+1560)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bH
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = e7
	aw = 0
	bI = bH & 4294967295
	if bI == 72 {
		Y = aw
		goto ao
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = e9
	Fn9115(m, b+2288, b+1544)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fb
	Fn10116(m, b+1528)
	a = m.M
	iG = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	Y = base.I32_trunc_sat_f64_u(iG)
ao:
	dh = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	iH = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	ax = base.I32_trunc_sat_f64_u(iH)
	Z = k + ax
	aa = k + Y
	iI = *(*float64)(unsafe.Add(a, uint32(l2)))
	fc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fc == 7 {
		goto ap
	}
	ab = dh
aq:
	ay = k + ab
	h = aw
ar:
	if bI != 72 {
		goto as
	}
	az = *(*int32)(unsafe.Add(a, uint32(Z)))
	if az <= h {
		goto j
	}
	if uint32(az) <= uint32(h) {
		goto k
	}
	di = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if uint32(di) <= uint32(h) {
		goto k
	}
	dj = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	n = *(*int64)(unsafe.Add(a, uint32(k+dj+h<<3)))
	if n == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(n) {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = n
l:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bM
	fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = fm
	if base.I32_wrap_i64(bM) != 0 {
		goto au
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(ax)
	bN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bN
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fn
	Fn9424(m, b+2240, b+1464, h)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
au:
	G = h + 1
m:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = fr
	if ab != 0 {
		goto av
	}
	H = 0
aw:
	if H == 0 {
		goto G
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k+3722784+H<<2&28)))
	if int32(uint32(ac)>>16) != H {
		goto G
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	aB = k + ds
	aC = ac & 65535
	aD = aC << 3
	fs = int64(*(*uint8)(unsafe.Add(a, uint32(aB+aC+aD&524224))))
	ap = fs
	aE = aB + aD + ac&65528 + 8
ax:
	iJ = *(*float64)(unsafe.Add(a, uint32(aE)))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = iJ
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ap
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fC
	Fn9876(m, b+4400, b+1432, b+1416, b+1400, b+1384)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	h = G
	goto ar
ac:
	if bD == 0 {
		goto E
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = e4
	de = Fn10003(m, b+1592)
	a = m.M
	if de == 0 {
		goto E
	}
	goto D
ap:
	ab = base.I32_trunc_sat_f64_u(iI)
	goto aq
k:
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bL
	goto l
j:
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	if fj != 0 {
		goto ay
	}
	if Y == 0 {
		goto d
	}
ay:
	Fn10117(m)
	a = m.M
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fl
	Fn9116(m, b+4400, b+1480)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto d
as:
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fe
	Fn9207(m, b+4400, b+1512)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = fg
	dl = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(dl) < 3 {
		goto n
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if uint32(dm) <= 2 {
		goto n
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	o = *(*int64)(unsafe.Add(a, uint32(k+dn)+16))
	if o == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(o) {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = o
o:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	if 1 < uint64(bK+-1) {
		goto aA
	}
	cR = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	cS = float64(0)
	if base.F64_gt(cR, cS)|base.F64_lt(cR, cS) != 1 {
		G = h
		goto m
	}
	goto j
at:
	if n&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto l
n:
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bJ
	goto o
az:
	if o&4398046511104 != 0 {
		aA = b + 1872
		*(*int64)(unsafe.Add(a, uint32(aA)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aA))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto o
aA:
	if bK == 0 {
		G = h
		goto m
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fi
	do = Fn10003(m, b+1496)
	a = m.M
	if do == 0 {
		G = h
		goto m
	}
	goto j
av:
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+6)))
	H = dr
	goto aw
G:
	ft = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fu
	Fn9162(m, b+4400, b+1448, 433048, 3722784)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	ap = fv
	aE = b + 4400
	goto ax
ad:
	I = base.I32_trunc_sat_f64_u(iK)
	goto ae
F:
	fF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fG
	Fn9162(m, b+4400, b+1368, 433024, 3722856)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto ag
p:
	Fn10017(m, 42, 243456)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn10017(m, 42, 96824)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bU
	goto i
ai:
	if p&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto i
e:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cd
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = gH
	ce = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ce
	cf = cd & 4294967295
	if cf == 72 {
		goto aB
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gJ
	Fn9115(m, b+4400, b+904)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cg
	Fn10116(m, b+888)
	a = m.M
aB:
	a2 = u + 1
	iS = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	a3 = base.I32_trunc_sat_f64_u(iS)
	ah = d + a3
	e = 0
b:
	if cf != 72 {
		goto aC
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if a4 <= e {
		goto q
	}
	if uint32(a4) <= uint32(e) {
		goto r
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if uint32(d0) <= uint32(e) {
		goto r
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	r = *(*int64)(unsafe.Add(a, uint32(d+d1+e<<3)))
	if r == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(r) {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = r
s:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = cl
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = gT
	if base.I32_wrap_i64(cl) != 0 {
		goto aE
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_u(a3)
	cm = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cm
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gU
	Fn9424(m, b+2160, b+824, e)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
aE:
	f = e + 1
t:
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = gV
	B = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = B
	gW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = gX
	X = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = X
	a7 = 0
	iV = *(*float64)(unsafe.Add(a, uint32(l2)))
	gY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gY == 7 {
		goto aF
	}
	O = a7
aG:
	if O == 0 {
		P = a7
		goto aH
	}
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(d+O)+6)))
	P = d9
aH:
	if P == 0 {
		goto I
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+3723072+P<<2&28)))
	if int32(uint32(aj)>>16) != P {
		goto I
	}
	ea = *(*int32)(unsafe.Add(a, uint32(d+O)+12))
	a8 = d + ea
	a9 = aj & 65535
	ba = a9 << 3
	gZ = int64(*(*uint8)(unsafe.Add(a, uint32(a8+a9+ba&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gZ
	iW = *(*float64)(unsafe.Add(a, uint32(a8+ba+aj&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = iW
aI:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cn
	g2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	g3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = g3
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = g2
	Fn9870(m, b+2128, b+792, b+776, b+760)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	if 1 < uint64(cp+-1) {
		goto aJ
	}
	cY = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	cZ = float64(0)
	if base.F64_gt(cY, cZ)|base.F64_lt(cY, cZ) == 1 {
		goto J
	}
u:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	if 1 < uint64(cs+-1) {
		goto aK
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	c2 = float64(0)
	if base.F64_gt(c1, c2)|base.F64_lt(c1, c2) == 1 {
		goto K
	}
L:
	bg = 0
	iZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	hH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hH == 7 {
		goto aL
	}
	S = bg
aM:
	if S == 0 {
		T = bg
		goto aN
	}
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(d+S)+6)))
	T = eo
aN:
	if T == 0 {
		goto M
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+3723360+T<<2&28)))
	if int32(uint32(am)>>16) != T {
		goto M
	}
	ep = *(*int32)(unsafe.Add(a, uint32(d+S)+12))
	bh = d + ep
	bi = am & 65535
	bj = bi << 3
	hI = int64(*(*uint8)(unsafe.Add(a, uint32(bh+bi+bj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hI
	i0 = *(*float64)(unsafe.Add(a, uint32(bh+bj+am&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = i0
aO:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = cv
	er = *(*int32)(unsafe.Add(a, uint32(d+l1)))
	bk = d + er
	i1 = *(*float64)(unsafe.Add(a, uint32(bk)+456))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = i1
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(bk)+464)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = cx
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hL
	j = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	hM = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2184)))
	Fn10157(m, b+2080, b+440, 6328, 3723432)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	i2 = *(*float64)(unsafe.Add(a, uint32(l3)))
	i3 = *(*float64)(unsafe.Add(a, uint32(l5)))
	i4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	hN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bl = 4
	Fn9120(m, b+2064, bl)
	a = m.M
	F = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	bm = base.I32_trunc_sat_f64_u(F)
	i = d + bm
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(hP)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(hO)
	*(*uint8)(unsafe.Add(a, uint32(i)+19)) = uint8(hN)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = i4
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = X
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = i3
	*(*float64)(unsafe.Add(a, uint32(i)+48)) = i2
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(bl)
	bn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	if bn != 0 {
		goto aP
	}
	et = Fn10115(m, 434368)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(et)
	cy = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cy
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hS
	Fn9394(m, b+4400, b+424, 2255064, b+408)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
aQ:
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hU
	z = b + 1680
	U = b + 392
	ev = m.G0
	g = ev - 48
	m.G0 = g
	bo = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if bo == 6 {
		goto aR
	}
	if bo != 33 {
		goto aS
	}
	hV = *(*int64)(unsafe.Add(a, uint32(U)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = hW
	Fn8721(m, g+32, g+16)
	a = m.M
	hX = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = hY
	Fn8779(m, z, g)
	a = m.M
N:
	m.G0 = g + 48
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if 1 < uint64(cz+-1) {
		goto aT
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	c4 = float64(0)
	if base.F64_gt(c3, c4)|base.F64_lt(c3, c4) == 1 {
		goto O
	}
	goto p
f:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cb
	gD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = gD
	if base.I32_wrap_i64(cb) != 0 {
		goto aU
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(a1)
	cc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cc
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gE
	Fn9424(m, b+2256, b+920, l)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
aU:
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = gG
	goto e
v:
	ca = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ca
	goto f
aV:
	Fn10017(m, 42, 96824)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	gi = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = gj
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+2200))
	if aZ != 72 {
		goto aW
	}
	if aq != 1 {
		goto w
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	if base.F64_gt(E, float64(-1)) == 0 {
		goto P
	}
	if base.F64_lt(E, float64(4.294967296e+09)) == 0 {
		goto P
	}
	l = base.I32_trunc_sat_f64_u(E)
aX:
	if 2147483646 < uint32(l) {
		goto Q
	}
	if base.F64_ne(E, base.F64_convert_i32_u(l)) != 0 {
		goto Q
	}
	iR = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	a1 = base.I32_trunc_sat_f64_u(iR)
	ag = d + a1
	dR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(dR) <= uint32(l) {
		goto v
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if uint32(dS) <= uint32(l) {
		goto v
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	q = *(*int64)(unsafe.Add(a, uint32(d+dT+l<<3)))
	if q == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(q) {
		goto aY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = q
	goto f
ak:
	if bZ == 0 {
		goto aV
	}
	b8 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = b8
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gh
	b9 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = b8
	Fn9292(m, b+2224, b+1208, b+1192, b+1176)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	y = b + 2224
	goto g
an:
	b6 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = b6
	b7 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = b7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = b7
	Fn9292(m, b+4400, b+1064, b+1048, b+1032)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = gd
	y = b + 2240
	goto g
am:
	b4 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = b4
	b5 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = b4
	Fn9062(m, b+1792, b+1160)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	D = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	if base.F64_gt(D, float64(-1)) == 0 {
		goto R
	}
	if base.F64_lt(D, float64(4.294967296e+09)) == 0 {
		goto R
	}
	N = base.I32_trunc_sat_f64_u(D)
aZ:
	if base.F64_ne(D, base.F64_convert_i32_u(N)) != 0 {
		goto S
	}
	iP = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	aO = d + base.I32_trunc_sat_f64_u(iP)
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if aP != -1 {
		aW = aP
		goto a0
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = f5
	af = b + 1144
	dJ = 0
	dK = m.G0
	x = dK - 16
	m.G0 = x
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	iQ = *(*float64)(unsafe.Add(a, uint32(af)))
	aR = aQ + base.I32_trunc_sat_f64_u(iQ)
	dL = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(dL-dM+aQ)))
	if dN&2147483647 == 2147483646 {
		aV = dJ
		goto a1
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(x))) = f7
	aS = Fn9061(m, x)
	a = m.M
	aT = 0
	if aT < aS {
		goto a2
	}
	aU = aT
a3:
	aV = aU
a1:
	m.G0 = x + 16
	aW = aV
a0:
	if uint32(aW) <= uint32(N) {
		goto S
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if base.F64_lt(base.F64_abs(w), float64(9.223372036854776e+18)) == 0 {
		goto a4
	}
	aY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
a5:
	*(*uint8)(unsafe.Add(a, uint32(d+dO+N)+4)) = uint8(aY)
S:
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 4607182418800017408
	y = b + 2240
	goto g
al:
	iN = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	C = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	if base.F64_gt(C, float64(-1)) == 0 {
		goto T
	}
	if base.F64_lt(C, float64(4.294967296e+09)) == 0 {
		goto T
	}
	L = base.I32_trunc_sat_f64_u(C)
a6:
	if 2147483646 < uint32(L) {
		goto U
	}
	if base.F64_ne(C, base.F64_convert_i32_u(L)) != 0 {
		goto U
	}
	ar = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ar
	b0 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ar
	Fn10112(m, base.I32_trunc_sat_f64_u(iN), L, b+1080)
	a = m.M
	b3 = ar
	cT = float64(1)
a7:
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = b3
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = cT
	y = b + 2240
	goto g
T:
	if base.F64_gt(C, float64(0)) != 0 {
		goto a8
	}
	aM = 0
a9:
	L = aM
	goto a6
a8:
	aM = -1
	goto a9
U:
	b1 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = b1
	b2 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = b2
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = b2
	Fn9292(m, b+4400, b+1128, b+1112, b+1096)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	iO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	b3 = f3
	cT = iO
	goto a7
R:
	if base.F64_gt(D, float64(0)) != 0 {
		goto ba
	}
	aN = 0
bb:
	N = aN
	goto aZ
ba:
	aN = -1
	goto bb
a2:
	aU = aS
	goto a3
a4:
	if 9218868437227405311 < base.I64_reinterpret_f64(w)&9223372036854775807 {
		aX = 0
		goto bc
	}
	cU = float64(4.294967296e+09)
	au = base.F64_copysign(base.F64_sub(w, base.F64_mul(base.F64_trunc(base.F64_mul(w, float64(2.3283064365386963e-10))), cU)), w)
	if base.F64_lt(au, float64(0)) != 0 {
		goto bd
	}
	cV = au
be:
	aX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cV))
bc:
	aY = aX
	goto a5
bd:
	cV = base.F64_add(au, cU)
	goto be
w:
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gA
	Fn9878(m, b+4400, b+984, b+968)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = gC
	goto e
aW:
	if aq != 1 {
		goto w
	}
	if aZ&-129 != 67 {
		goto w
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gu
	Fn9060(m, b+4400, b+1016, b+1000)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = gw
	goto e
P:
	if base.F64_gt(E, float64(0)) != 0 {
		goto bf
	}
	a0 = 0
bg:
	l = a0
	goto aX
bf:
	a0 = -1
	goto bg
Q:
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gn
	Fn9878(m, b+4400, b+952, b+936)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = gq
	goto e
aY:
	if q&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto f
r:
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ck
	goto s
q:
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if gQ != 0 {
		goto bh
	}
	iU = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	if base.I32_trunc_sat_f64_u(iU) == 0 {
		goto bi
	}
bh:
	Fn10117(m)
	a = m.M
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gS
	Fn9116(m, b+4400, b+840)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
bi:
	a6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a6 <= a2 {
		goto d
	}
	aL = a6
	u = a2
	goto ah
aC:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gL
	Fn9207(m, b+4400, b+872)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = gN
	iT = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	ai = d + base.I32_trunc_sat_f64_u(iT)
	d3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if uint32(d3) < 3 {
		goto x
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if uint32(d4) <= 2 {
		goto x
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	s = *(*int64)(unsafe.Add(a, uint32(d+d5)+16))
	if s == 0 {
		goto x
	}
	if 18444492273895866367 < uint64(s) {
		goto bj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = s
y:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	if 1 < uint64(cj+-1) {
		goto bk
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	cX = float64(0)
	if base.F64_gt(cW, cX)|base.F64_lt(cW, cX) != 1 {
		f = e
		goto t
	}
	goto q
aD:
	if r&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto s
x:
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ci
	goto y
bj:
	if s&4398046511104 != 0 {
		a5 = b + 1712
		*(*int64)(unsafe.Add(a, uint32(a5)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a5))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto y
bk:
	if cj == 0 {
		f = e
		goto t
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gP
	d6 = Fn10003(m, b+856)
	a = m.M
	if d6 == 0 {
		f = e
		goto t
	}
	goto q
aF:
	O = base.I32_trunc_sat_f64_u(iV)
	goto aG
I:
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = g1
	Fn9162(m, b+4400, b+808, 430216, 3723072)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto aI
J:
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = g9
	Fn10157(m, b+4400, b+728, 183536, 3723144)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = as
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ha
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	if as != 1 {
		goto bl
	}
	if B != 1 {
		goto c
	}
	if base.F64_eq(c0, X) != 0 {
		e = f
		goto b
	}
c:
	hj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = hk
	bc = 0
	iX = *(*float64)(unsafe.Add(a, uint32(l2)))
	hl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hl == 7 {
		goto bm
	}
	Q = bc
bn:
	if Q == 0 {
		R = bc
		goto bo
	}
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(d+Q)+6)))
	R = eh
bo:
	if R == 0 {
		goto V
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+3723216+R<<2&28)))
	if int32(uint32(al)>>16) != R {
		goto V
	}
	ei = *(*int32)(unsafe.Add(a, uint32(d+Q)+12))
	bd = d + ei
	be = al & 65535
	bf = be << 3
	hm = int64(*(*uint8)(unsafe.Add(a, uint32(bd+be+bf&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hm
	iY = *(*float64)(unsafe.Add(a, uint32(bd+bf+al&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = iY
bp:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cr
	hp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hq = *(*int64)(unsafe.Add(a, uint32(l2)))
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hp
	ht = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hy
	Fn9924(m, b+4400, b+632, b+616, b+600, b+584, b+568, b+552)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto u
aJ:
	if cp == 0 {
		goto u
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = g7
	ed = Fn10003(m, b+744)
	a = m.M
	if ed == 0 {
		goto u
	}
	goto J
bl:
	bb = base.I32_wrap_i64(B)
	ak = base.I32_wrap_i64(as)
	if ak&-129 != 67 {
		goto bq
	}
	if bb&-129 == 67 {
		goto br
	}
bq:
	if ak != bb {
		goto c
	}
	if ak != 4 {
		goto bs
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = he
	ef = Fn10146(m, b+712, b+696)
	a = m.M
	if ef == 0 {
		e = f
		goto b
	}
	goto c
br:
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hi
	eg = Fn10130(m, b+680, b+664)
	a = m.M
	if eg != 0 {
		e = f
		goto b
	}
	goto c
bs:
	if base.I32_trunc_sat_f64_u(c0) == base.I32_trunc_sat_f64_u(X) {
		e = f
		goto b
	}
	goto c
bm:
	Q = base.I32_trunc_sat_f64_u(iX)
	goto bn
V:
	hn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ho
	Fn9162(m, b+4400, b+648, 434112, 3723216)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	goto bp
K:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ct
	Fn10157(m, b+2112, b+520, 431248, 3723288)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hG
	Fn9870(m, b+4400, b+504, b+488, b+472)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	e = f
	goto b
aK:
	if cs == 0 {
		goto L
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hA
	el = Fn10003(m, b+536)
	a = m.M
	if el == 0 {
		goto L
	}
	goto K
aL:
	S = base.I32_trunc_sat_f64_u(iZ)
	goto aM
M:
	hJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hK
	Fn9162(m, b+4400, b+456, 430656, 3723360)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto aO
aP:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(bn)
	goto aQ
aR:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 2
	ew = *(*int32)(unsafe.Add(a, _consts[1]))
	i5 = *(*float64)(unsafe.Add(a, uint32(U)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew+base.I32_trunc_sat_f64_u(i5))))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ex)+uint32(_consts[6]))))
	*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_convert_i32_u(int32(uint32(ey)>>4) & 1)
	goto N
aS:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	goto N
O:
	Fn9120(m, b+2048, 4)
	a = m.M
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h2
	Fn10157(m, b+2032, b+360, 376, 3723504)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = h6
	Fn9306(m, b+4400, b+344, b+328)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	cB = cA + -1
	if 3 < uint64(cB) {
		goto z
	}
	switch base.I32_wrap_i64(cB) {
	default:
	case 1, 2:
		goto z
	case 3:
		goto bt
	}
	cC = base.I64_reinterpret_f64(F)
	if 18444492273895866367 < uint64(cC) {
		goto bu
	}
	cD = cC
bv:
	at = cD
W:
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = at
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cF
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h9
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cF
	Fn9895(m, b+2016, b+312, b+296, b+280, 1, b+1672)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	cG = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2120)))
	if hM != 1 {
		goto bw
	}
	an = base.I32_wrap_i64(cG)
	if an == 72 {
		goto bx
	}
	if an == 81 {
		goto by
	}
	if an != 0 {
		goto bz
	}
	Fn10017(m, 42, 96824)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	if cz == 0 {
		goto p
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h0
	ez = Fn10003(m, b+376)
	a = m.M
	if ez == 0 {
		goto p
	}
	goto O
z:
	at = cA<<43 | base.I64_extend_i32_u(bm) | -2251799813685248
	goto W
bt:
	if base.F64_ge(F, float64(0)) == 0 {
		goto bA
	}
	if base.F64_lt(F, float64(4.294967296e+09)) != 0 {
		goto z
	}
bA:
	h7 = Fn9997(m, F)
	a = m.M
	at = h7
	goto W
bu:
	cD = 9221120237041090560
	goto bv
bw:
	if cG == 0 {
		goto H
	}
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = iD
	Fn9292(m, b+4400, b+264, b+248, b+232)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	e = f
	goto b
bz:
	is = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ix
	Fn9292(m, b+4400, b+120, b+104, b+88)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	e = f
	goto b
by:
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	if ij != 1 {
		goto bB
	}
	i7 = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	t = i7
bC:
	if base.F64_gt(j, float64(-1)) == 0 {
		goto X
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto X
	}
	W = base.I32_trunc_sat_f64_u(j)
bD:
	if base.F64_ne(j, base.F64_convert_i32_u(W)) != 0 {
		e = f
		goto b
	}
	i9 = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	br = d + base.I32_trunc_sat_f64_u(i9)
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if bs != -1 {
		bz = bs
		goto bE
	}
	io = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ip
	ao = b + 200
	eH = 0
	eI = m.G0
	A = eI - 16
	m.G0 = A
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	ja = *(*float64)(unsafe.Add(a, uint32(ao)))
	bu = bt + base.I32_trunc_sat_f64_u(ja)
	eJ = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(eJ-eK+bt)))
	if eL&2147483647 == 2147483646 {
		by = eH
		goto bF
	}
	iq = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(A))) = ir
	bv = Fn9061(m, A)
	a = m.M
	bw = 0
	if bw < bv {
		goto bG
	}
	bx = bw
bH:
	by = bx
bF:
	m.G0 = A + 16
	bz = by
bE:
	if uint32(bz) <= uint32(W) {
		e = f
		goto b
	}
	eM = *(*int32)(unsafe.Add(a, uint32(br)+4))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto bI
	}
	bB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
bJ:
	*(*uint8)(unsafe.Add(a, uint32(d+eM+W)+4)) = uint8(bB)
	e = f
	goto b
bx:
	i6 = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	if base.F64_gt(j, float64(-1)) == 0 {
		goto Y
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto Y
	}
	V = base.I32_trunc_sat_f64_u(j)
bK:
	if 2147483646 < uint32(V) {
		goto Z
	}
	if base.F64_ne(j, base.F64_convert_i32_u(V)) != 0 {
		goto Z
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ib
	Fn10112(m, base.I32_trunc_sat_f64_u(i6), V, b+136)
	a = m.M
	e = f
	goto b
Y:
	if base.F64_gt(j, float64(0)) != 0 {
		goto bL
	}
	bp = 0
bM:
	V = bp
	goto bK
bL:
	bp = -1
	goto bM
Z:
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ii
	Fn9292(m, b+4400, b+184, b+168, b+152)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	e = f
	goto b
bB:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if eF != 1 {
		goto bN
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = il
bO:
	i8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	t = i8
	goto bC
bN:
	im = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = in
	Fn9062(m, b+4400, b+216)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto bO
X:
	if base.F64_gt(j, float64(0)) != 0 {
		goto bP
	}
	bq = 0
bQ:
	W = bq
	goto bD
bP:
	bq = -1
	goto bQ
bG:
	bx = bv
	goto bH
bI:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		bA = 0
		goto bR
	}
	c5 = float64(4.294967296e+09)
	av = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), c5)), t)
	if base.F64_lt(av, float64(0)) != 0 {
		goto bS
	}
	c6 = av
bT:
	bA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c6))
bR:
	bB = bA
	goto bJ
bS:
	c6 = base.F64_add(av, c5)
	goto bT
	goto H
}
func Fn1965(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c4, b, c5, c6, c, e, c7, c8, c9, da, aN, db, am, dc, an, aO int32
	var D, aP, X, dd, de, df, dg, dh, di, Y, dj, dk, dl, dm, dn, do int32
	var dp, aQ, ao, Z, ap, dq, aR, j, w, aq, ar, dr, ds, dt, du, dv int32
	var dw, dx, dy, dz, dA, dB, dC, dD, aa, dE, dF, x, dG, f, aS, aT int32
	var dH, as, dI, aU, aV, aW, l, aX, at, dJ, dK, dL, dM, dN, dO, dP int32
	var dQ, aY, aZ, n, a0, au, dR, dS, dT, dU, dV, dW, dX, a1, a2, y int32
	var dY, a3, dZ, d0, E, ab, d1, h, a4, d2, d3, d4, d5, d6, d7, d8 int32
	var d9, av, ea, a5, ac, eb, ec, ed, a6, ad, a7, a8, aw, ee, ef, F int32
	var a9, ba, eg, eh, ei, bb, bc, bd, be, bf, ej, bg, bh, ek, el, bi int32
	var em, en, bj, G, bk, ae, eo, ep, eq, er, es, et, af, eu, ev, ew int32
	var ex, ey, ez, eA, bl, ag, ax, ay, eB, bm, az, z, k, aA, eC, eD int32
	var eE, eF, eG, eH, eI, eJ, eK, aB, eL, eM, A, eN, g, bn, bo, eO int32
	var aC, eP, bp, bq, br, o, bs, aD, eQ, eR, eS, eT, eU, eV, eW, bt int32
	var bu, B, eX, bv, eY, eZ, H, ah, e0, i, bw, e1, e2, e3, e4, bx int32
	var e5, e6, e7, e8, aE, e9, by, ai, fa, fb, fc, bz, aj, bA, bB, aF int32
	var fd, fe, I, bC, bD, ff, fg, fh, bE, bF, bG, bH, bI, fi, bJ, bK int32
	var fj, fk, bL, fl, bM, fm, fn, fo int32
	var d, bN, fp, fq, fr, fs, ft, fu, fv, fw, bO, bP, ak, fx, fy, fz int64
	var fA, fB, fC, fD, fE, fF, fG, fH, fI, p, bQ, bR, fJ, fK, fL, fM int64
	var fN, fO, bS, fP, fQ, bT, bU, fR, fS, fT, fU, fV, fW, fX, bV, bW int64
	var bX, bY, C, bZ, b0, fY, fZ, f0, f1, aG, f2, f3, J, b1, f4, f5 int64
	var f6, f7, q, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk int64
	var gl, gm, gn, gp, b2, b3, gq, b4, gr, gs, gt, gu, gv, b5, gw, gx int64
	var gy, gz, gA, gB, gC, gD, r, gE, gF, gG, gH, gI, gJ, gK, gL, gM int64
	var gN, gO, gP, gQ, gR, gS, gT, gU, b6, b7, gV, b8, gW, gX, gY, gZ int64
	var g0, g1, g2, g3, g4, g5, b9, g6, g7, g8, g9, ha, hb, hc, hd, he int64
	var ca, hf, hg, hh, hi, hj, hk, hl, hm, cb, cc, cd, ce, hn, aH, cf int64
	var cg, ho, hp, ch, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB int64
	var hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR int64
	var hS, hT, hU, hV, hW, hX, hY, hZ, h0, ci, cj, ck, h1, cl, h2, h3 int64
	var h4, h5, h6, h7, s, cm, cn, h8, h9, ia, ib, ic, id, co, ie, ig int64
	var ih, ii, ij, aI, ik, il, im, K, cp, in, io, ip, t, iq, ir, is int64
	var it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, cq int64
	var cr, iI, cs, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, ct int64
	var iV, iW, iX, iY, iZ, i0, i1, i2, i3, cu, i4, i5, i6, i7, i8, i9 int64
	var cv, cw, ja, jb, cx, cy, cz, cA, jc, aJ, cB, cC, jd, je, jf, jg int64
	var cD, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv int64
	var jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL int64
	var jM, jN, jO, jP, jQ, jR, jS, jT, cE, cF, cG, al, cH, cI, jU, jV int64
	var jW, jX, jY int64
	var jZ, cJ, aK, cK, L, cL, j0, j1, cM, cN, j2, N, j3, cO, j4, O float64
	var cP, cQ, j5, P, j6, Q, j7, j8, cR, cS, j9, R, ka, kb, u, S float64
	var kc, kd, cT, aL, cU, ke, cV, cW, cX, cY, kf, kg, kh, cZ, ki, T float64
	var kj, U, kk, kl, c0, c1, km, V, kn, ko, v, W, kp, kq, c2, aM float64
	var c3, kr float64
	_, _, _, _ = df, dm, eq, ex
	c4 = m.G0
	b = c4 - 4272
	m.G0 = b
	if 33030144 <= uint32(b+2208) {
		goto F
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(c5-(b+2208)) < 131073 {
		goto F
	}
	Fn8678(m, b+2208)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
F:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = d
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	e = c + l1
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	jZ = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = jZ
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bN
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fp
	Fn10157(m, b+2160, b+1568, 721928, 5516448)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fr
	Fn10157(m, b+2144, b+1552, 722080, 5516520)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ft
	Fn10157(m, b+2128, b+1536, 710072, 5516592)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = fv
	da = *(*int32)(unsafe.Add(a, uint32(e)))
	aN = c + da
	fw = int64(*(*uint8)(unsafe.Add(a, uint32(aN)+1616)))
	cJ = *(*float64)(unsafe.Add(a, uint32(aN)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fw
	Fn9120(m, b+4256, 2)
	a = m.M
	bO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bP
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ak
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bO
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fA
	Fn9876(m, l0, b+1520, b+1504, b+1488, b+1472)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	aK = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = base.I64_extend_i32_u(am) & 255
	if 1 < uint32((am+-1)&255) {
		goto af
	}
	cK = float64(0)
	if base.F64_gt(aK, cK)|base.F64_lt(aK, cK) == 1 {
		goto G
	}
H:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ck
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = h1
	bj = 0
	cl = ck & 4294967295
	if cl != 7 {
		af = bj
		goto l
	}
	ke = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	G = base.I32_trunc_sat_f64_u(ke)
	bk = c + G
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(bk)+6)))
	if ae == 0 {
		af = G
		goto l
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = h3
	eo = Fn9094(m, b+624)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if eo != 0 {
		af = G
		goto l
	}
	eq = 0
	er = *(*int32)(unsafe.Add(a, _consts[1]))
	es = *(*int32)(unsafe.Add(a, _consts[9]))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(er+es+ae*24)+22)))
	if et == 0 {
		goto ag
	}
	af = G
l:
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = h5
	Fn8826(m, b+4256, b+608)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = h7
	cV = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	ev = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cV))))
	bl = bj
	cW = cV
	ag = 65536
	ax = af
	ay = ev
ah:
	eB = *(*int32)(unsafe.Add(a, _consts[10]))
	if ay == 0 {
		goto m
	}
	bm = c + ax
	az = c + base.I32_trunc_sat_f64_u(cW)
	z = bl + c + 9
	k = 0
	aA = c
ai:
	if ag != 65536 {
		goto aj
	}
	eC = *(*int32)(unsafe.Add(a, uint32(az)))
	if uint32(eC) <= uint32(k) {
		goto n
	}
	eD = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if uint32(eD) <= uint32(k) {
		goto n
	}
	eE = *(*int32)(unsafe.Add(a, uint32(az)+4))
	s = *(*int64)(unsafe.Add(a, uint32(aA+eE)))
	if s == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(s) {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
o:
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = h9
al:
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(bm)+6)))
	if ag == eH {
		goto e
	}
	if cl != 7 {
		goto am
	}
	eI = *(*int32)(unsafe.Add(a, _consts[10]))
	if eI == eB {
		goto e
	}
am:
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = id
	Fn9434(m, b+1672, b+592, b+576)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	if 1 < uint64(co+-1) {
		goto an
	}
	cX = *(*float64)(unsafe.Add(a, uint32(b)+1672))
	cY = float64(0)
	if base.F64_gt(cX, cY)|base.F64_lt(cX, cY) == 1 {
		goto e
	}
c:
	bL = k + 1
	if ay != bL {
		z = z + 12
		k = bL
		aA = aA + 8
		goto ai
	}
m:
	fl = *(*int32)(unsafe.Add(a, uint32(e)))
	bM = c + fl
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(bM)+uint32(_consts[11]))))
	kr = *(*float64)(unsafe.Add(a, uint32(bM)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = kr
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = al
	cH = 4694346684128296960
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cH
	cI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jW
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jV
	jX = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jY
	Fn9933(m, b+4256, b+64, b+48, b+32, b+16, b)
	a = m.M
	fm = m.ExcPending
	if fm == 0 {
		m.G0 = b + 4272
		return
	}
a:
	return
p:
	Fn10017(m, 42, 243456)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn10017(m, 42, 96824)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 37
	L = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = L
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	cL = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = base.I64_extend_i32_u(an)
	aO = 0
	if an != 7 {
		Y = aO
		goto q
	}
	D = base.I32_trunc_sat_f64_u(cL)
	aP = c + D
	X = int32(*(*uint16)(unsafe.Add(a, uint32(aP)+6)))
	if X == 0 {
		Y = D
		goto q
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fE
	dd = Fn9094(m, b+1440)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if dd != 0 {
		Y = D
		goto q
	}
	df = 0
	dg = *(*int32)(unsafe.Add(a, _consts[1]))
	dh = *(*int32)(unsafe.Add(a, _consts[9]))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(dg+dh+X*24)+22)))
	if di == 0 {
		goto ap
	}
	Y = D
q:
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fG
	Fn8826(m, b+4256, b+1424)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = fI
	j0 = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	dk = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(j0))))
	aQ = aO
	ao = Y
	Z = 65536
	ap = dk
aq:
	dq = *(*int32)(unsafe.Add(a, _consts[10]))
	if ap == 0 {
		goto m
	}
	aR = c + ao
	j = 0
	w = aQ + c + 9
	aq = c
ar:
	if Z != 65536 {
		goto as
	}
	j1 = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	ar = c + base.I32_trunc_sat_f64_u(j1)
	dr = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(dr) <= uint32(j) {
		goto r
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if uint32(ds) <= uint32(j) {
		goto r
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	p = *(*int64)(unsafe.Add(a, uint32(aq+dt)))
	if p == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(p) {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
s:
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fK
au:
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(aR)+6)))
	if Z == dw {
		goto f
	}
	if an != 7 {
		goto av
	}
	dx = *(*int32)(unsafe.Add(a, _consts[10]))
	if dx == dq {
		goto f
	}
av:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fO
	Fn9434(m, b+1872, b+1408, b+1392)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	if 1 < uint64(bS+-1) {
		goto aw
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	cN = float64(0)
	if base.F64_gt(cM, cN)|base.F64_lt(cM, cN) == 1 {
		goto f
	}
b:
	bi = j + 1
	if ap != bi {
		j = bi
		w = w + 12
		aq = aq + 8
		goto ar
	}
	goto m
af:
	if am&255 == 0 {
		goto H
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fC
	dc = Fn10003(m, b+1456)
	a = m.M
	if dc == 0 {
		goto H
	}
	goto G
ap:
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	dm = 0
	dn = *(*int32)(unsafe.Add(a, _consts[1]))
	do = *(*int32)(unsafe.Add(a, _consts[9]))
	dp = *(*int32)(unsafe.Add(a, uint32(dn+do+X*24)+8))
	aQ = dp + 8
	ao = D
	Z = X
	ap = dl
	goto aq
t:
	Fn10017(m, 42, 243456)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Fn10017(m, 42, 96824)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bR
	goto s
as:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(w+-1))))
	if du&4 == 0 {
		goto b
	}
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bQ == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bQ
	dv = *(*int32)(unsafe.Add(a, uint32(w+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(dv)
	goto au
at:
	if p&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto s
f:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bU
	fR = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bT
	Fn8774(m, b+4256, b+1360, b+1344)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	j2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if base.F64_ne(j2, float64(0)) != 0 {
		goto ay
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	if fT&4294967167 != 67 {
		goto az
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = fV
aA:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bW
	bX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = 4694607337103556608
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = 4683926956029247488
	Fn10143(m, b+2064, 3, b+1824)
	a = m.M
	bY = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bY
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = C
	bZ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = C
	b0 = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = C
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fZ
	Fn9118(m, b+1808, b+704, b+688, b+672, b+656)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f1
	Fn10015(m, b+640)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	if bS == 0 {
		goto b
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fQ
	dz = Fn10003(m, b+1376)
	a = m.M
	if dz == 0 {
		goto b
	}
	goto f
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = L
	N = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = N
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	aG = base.I64_extend_i32_u(aa)
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = aG
	if aa != 7 {
		goto aB
	}
	if ao != base.I32_trunc_sat_f64_u(N) {
		goto u
	}
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(aR)+6)))
	if Z != dE {
		goto u
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(w+-1))))
	if dF&1 != 0 {
		goto u
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = f3
	x = b + 2064
	dG = m.G0
	f = dG - 48
	m.G0 = f
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	j3 = *(*float64)(unsafe.Add(a, uint32(b+1216)))
	aT = aS + base.I32_trunc_sat_f64_u(j3)
	dH = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	as = aS + dH
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(aT)+6)))
	if dI != 0 {
		goto aC
	}
	aU = as + j*20
	cO = *(*float64)(unsafe.Add(a, uint32(aU)+8))
	J = int64(*(*uint8)(unsafe.Add(a, uint32(aU)+17)))
	if J != 58 {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = J
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = cO
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = J
	b1 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = b1
	*(*int64)(unsafe.Add(a, uint32(f))) = b1
	Fn10127(m, f+32, f)
	a = m.M
	f4 = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(x))) = f5
I:
	m.G0 = f + 48
aE:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if 1 < uint64(b5+-1) {
		goto aF
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	cQ = float64(0)
	if base.F64_gt(cP, cQ)|base.F64_lt(cP, cQ) == 1 {
		goto J
	}
	goto b
az:
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fX
	Fn9072(m, b+4256, b+720)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto aA
g:
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gv
	goto aE
h:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = b3
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gq
	if base.I32_wrap_i64(b3) != 0 {
		goto aG
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(aX)
	b4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = b4
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gr
	Fn9424(m, b+2000, b+1264, l)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
aG:
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gt
	goto g
v:
	b2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = b2
	goto h
i:
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gm
	Fn9878(m, b+4256, b+1248, b+1232)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gp
	goto g
u:
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = N
	goto i
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = N
	if aa != 72 {
		goto aH
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	if f7 != 1 {
		goto i
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	if base.F64_gt(O, float64(-1)) == 0 {
		goto K
	}
	if base.F64_lt(O, float64(4.294967296e+09)) == 0 {
		goto K
	}
	l = base.I32_trunc_sat_f64_u(O)
aI:
	if 2147483646 < uint32(l) {
		goto L
	}
	if base.F64_ne(O, base.F64_convert_i32_u(l)) != 0 {
		goto L
	}
	aX = base.I32_trunc_sat_f64_u(N)
	at = c + aX
	dJ = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(dJ) <= uint32(l) {
		goto v
	}
	dK = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if uint32(dK) <= uint32(l) {
		goto v
	}
	dL = *(*int32)(unsafe.Add(a, uint32(at)+4))
	q = *(*int64)(unsafe.Add(a, uint32(c+dL+l<<3)))
	if q == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(q) {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	goto h
aC:
	aV = j << 3
	f6 = int64(*(*uint8)(unsafe.Add(a, uint32(as+j+aV&-64))))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = f6
	j4 = *(*float64)(unsafe.Add(a, uint32(as+aV+j&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(x))) = j4
	goto I
aD:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = J
	*(*float64)(unsafe.Add(a, uint32(x))) = cO
	goto I
aH:
	if aa&127 != 67 {
		goto i
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	if gc != 1 {
		goto i
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = gg
	Fn9060(m, b+4256, b+1328, b+1312)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gi
	goto g
K:
	if base.F64_gt(O, float64(0)) != 0 {
		goto aK
	}
	aW = 0
aL:
	l = aW
	goto aI
aK:
	aW = -1
	goto aL
L:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gb
	Fn9878(m, b+2016, b+1296, b+1280)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto g
aJ:
	if q&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto h
J:
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = L
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = gB
	gC = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	j5 = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = j5
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gC
	aY = *(*int32)(unsafe.Add(a, uint32(b)+2200))
	if aY != 72 {
		goto aM
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	if gD != 1 {
		goto w
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	if base.F64_gt(P, float64(-1)) == 0 {
		goto M
	}
	if base.F64_lt(P, float64(4.294967296e+09)) == 0 {
		goto M
	}
	n = base.I32_trunc_sat_f64_u(P)
aN:
	if 2147483646 < uint32(n) {
		goto N
	}
	if base.F64_ne(P, base.F64_convert_i32_u(n)) != 0 {
		goto N
	}
	j6 = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	a0 = base.I32_trunc_sat_f64_u(j6)
	au = c + a0
	dR = *(*int32)(unsafe.Add(a, uint32(au)))
	if uint32(dR) <= uint32(n) {
		goto x
	}
	dS = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if uint32(dS) <= uint32(n) {
		goto x
	}
	dT = *(*int32)(unsafe.Add(a, uint32(au)+4))
	r = *(*int64)(unsafe.Add(a, uint32(c+dT+n<<3)))
	if r == 0 {
		goto x
	}
	if 18444492273895866367 < uint64(r) {
		goto aO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
y:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = b7
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gV
	if base.I32_wrap_i64(b7) != 0 {
		goto aP
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_u(a0)
	b8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b8
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gW
	Fn9424(m, b+4256, b+1088, n)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gY
aP:
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = g0
z:
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = g2
	a1 = 2
	Fn9120(m, b+4256, a1)
	a = m.M
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = g4
	Q = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	a2 = base.I32_trunc_sat_f64_u(Q)
	y = c + a2
	dY = 195
	*(*uint8)(unsafe.Add(a, uint32(y)+16)) = uint8(dY)
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = 4694478831682060288
	j7 = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	*(*float64)(unsafe.Add(a, uint32(y)+32)) = j7
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*uint8)(unsafe.Add(a, uint32(y)+17)) = uint8(g5)
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(a1)
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	if a3 != 0 {
		goto aQ
	}
	dZ = Fn10115(m, 740568)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(dZ)
	b9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = b9
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = g8
	Fn9394(m, b+4256, b+1072, 2489424, b+1056)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
aR:
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ha
	E = b + 1696
	ab = b + 1040
	d1 = m.G0
	h = d1 - 48
	m.G0 = h
	a4 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if a4 == 6 {
		goto aS
	}
	if a4 != 33 {
		goto aT
	}
	hb = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = hc
	Fn8721(m, h+32, h+16)
	a = m.M
	hd = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h))) = he
	Fn8779(m, E, h)
	a = m.M
O:
	m.G0 = h + 48
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	if 1 < uint64(ca+-1) {
		goto aU
	}
	cR = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	cS = float64(0)
	if base.F64_gt(cR, cS)|base.F64_lt(cR, cS) == 1 {
		goto P
	}
	goto t
aF:
	if b5 == 0 {
		goto b
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gx
	dQ = Fn10003(m, b+1200)
	a = m.M
	if dQ == 0 {
		goto b
	}
	goto J
x:
	b6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = b6
	goto y
w:
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gS
	Fn9878(m, b+4256, b+1152, b+1136)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gU
	goto z
aM:
	if aY&-129 != 67 {
		goto w
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	if gI != 1 {
		goto w
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gM
	Fn9060(m, b+4256, b+1184, b+1168)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gO
	goto z
M:
	if base.F64_gt(P, float64(0)) != 0 {
		goto aV
	}
	aZ = 0
aW:
	n = aZ
	goto aN
aV:
	aZ = -1
	goto aW
N:
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gH
	Fn9878(m, b+2032, b+1120, b+1104)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto z
aO:
	if r&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto y
aQ:
	*(*uint16)(unsafe.Add(a, uint32(y)+6)) = uint16(a3)
	goto aR
aS:
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 2
	d2 = *(*int32)(unsafe.Add(a, _consts[1]))
	j8 = *(*float64)(unsafe.Add(a, uint32(ab)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2+base.I32_trunc_sat_f64_u(j8))))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d3)+uint32(_consts[6]))))
	*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_convert_i32_u(int32(uint32(d4)>>4) & 1)
	goto O
aT:
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(E))) = 0
	goto O
P:
	Fn9120(m, b+1984, 4)
	a = m.M
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hi
	Fn10157(m, b+1968, b+1008, 376, 5516664)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = hm
	Fn9306(m, b+4256, b+992, b+976)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	cc = cb + -1
	if 3 < uint64(cc) {
		goto A
	}
	switch base.I32_wrap_i64(cc) {
	default:
	case 1, 2:
		goto A
	case 3:
		goto aX
	}
	cd = base.I64_reinterpret_f64(Q)
	if 18444492273895866367 < uint64(cd) {
		goto aY
	}
	ce = cd
aZ:
	aH = ce
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aH
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cg
	ho = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hp
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cg
	Fn9895(m, b+1952, b+960, b+944, b+928, 1, b+1688)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	ch = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2104)))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+2088))
	if d9 != 1 {
		goto a0
	}
	av = base.I32_wrap_i64(ch)
	if av == 72 {
		goto a1
	}
	if av == 81 {
		goto a2
	}
	if av != 0 {
		goto a3
	}
	Fn10017(m, 42, 96824)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	if ca == 0 {
		goto t
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = hg
	d5 = Fn10003(m, b+1024)
	a = m.M
	if d5 == 0 {
		goto t
	}
	goto P
A:
	aH = cb<<43 | base.I64_extend_i32_u(a2) | -2251799813685248
	goto Q
aX:
	if base.F64_ge(Q, float64(0)) == 0 {
		goto a4
	}
	if base.F64_lt(Q, float64(4.294967296e+09)) != 0 {
		goto A
	}
a4:
	hn = Fn9997(m, Q)
	a = m.M
	aH = hn
	goto Q
aY:
	ce = 9221120237041090560
	goto aZ
a0:
	if ch == 0 {
		goto ax
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = h0
	Fn9292(m, b+4256, b+912, b+896, b+880)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ci
	goto b
B:
	hT = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = hU
	goto b
a3:
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hS
	Fn9292(m, b+1920, b+768, b+752, b+736)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto B
a2:
	hC = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	if hC != 1 {
		goto a5
	}
	ka = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	u = ka
a6:
	S = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	if base.F64_gt(S, float64(-1)) == 0 {
		goto R
	}
	if base.F64_lt(S, float64(4.294967296e+09)) == 0 {
		goto R
	}
	ad = base.I32_trunc_sat_f64_u(S)
a7:
	if base.F64_ne(S, base.F64_convert_i32_u(ad)) != 0 {
		goto S
	}
	kc = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	a7 = c + base.I32_trunc_sat_f64_u(kc)
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if a8 != -1 {
		bf = a8
		goto a8
	}
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hI
	aw = b + 848
	ee = 0
	ef = m.G0
	F = ef - 16
	m.G0 = F
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
	kd = *(*float64)(unsafe.Add(a, uint32(aw)))
	ba = a9 + base.I32_trunc_sat_f64_u(kd)
	eg = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(eg-eh+a9)))
	if ei&2147483647 == 2147483646 {
		be = ee
		goto a9
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(F))) = hK
	bb = Fn9061(m, F)
	a = m.M
	bc = 0
	if bc < bb {
		goto ba
	}
	bd = bc
bb:
	be = bd
a9:
	m.G0 = F + 16
	bf = be
a8:
	if uint32(bf) <= uint32(ad) {
		goto S
	}
	ej = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto bc
	}
	bh = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
bd:
	*(*uint8)(unsafe.Add(a, uint32(c+ej+ad)+4)) = uint8(bh)
S:
	hL = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = hM
	goto B
a1:
	j9 = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	R = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	if base.F64_gt(R, float64(-1)) == 0 {
		goto T
	}
	if base.F64_lt(R, float64(4.294967296e+09)) == 0 {
		goto T
	}
	ac = base.I32_trunc_sat_f64_u(R)
be:
	if 2147483646 < uint32(ac) {
		goto U
	}
	if base.F64_ne(R, base.F64_convert_i32_u(ac)) != 0 {
		goto U
	}
	hq = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hr
	Fn10112(m, base.I32_trunc_sat_f64_u(j9), ac, b+784)
	a = m.M
	hs = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ht
bf:
	hA = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = hB
	goto B
T:
	if base.F64_gt(R, float64(0)) != 0 {
		goto bg
	}
	a5 = 0
bh:
	ac = a5
	goto be
bg:
	a5 = -1
	goto bh
U:
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hz
	Fn9292(m, b+1904, b+832, b+816, b+800)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto bf
a5:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+1960))
	if ec != 1 {
		goto bi
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = hE
bj:
	kb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	u = kb
	goto a6
bi:
	hF = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hG
	Fn9062(m, b+4256, b+864)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto bj
R:
	if base.F64_gt(S, float64(0)) != 0 {
		goto bk
	}
	a6 = 0
bl:
	ad = a6
	goto a7
bk:
	a6 = -1
	goto bl
ba:
	bd = bb
	goto bb
bc:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		bg = 0
		goto bm
	}
	cT = float64(4.294967296e+09)
	aL = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), cT)), u)
	if base.F64_lt(aL, float64(0)) != 0 {
		goto bn
	}
	cU = aL
bo:
	bg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cU))
bm:
	bh = bg
	goto bd
bn:
	cU = base.F64_add(aL, cT)
	goto bo
ag:
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(bk))))
	ex = 0
	ey = *(*int32)(unsafe.Add(a, _consts[1]))
	ez = *(*int32)(unsafe.Add(a, _consts[9]))
	eA = *(*int32)(unsafe.Add(a, uint32(ey+ez+ae*24)+8))
	bl = eA + 8
	cW = cJ
	ag = ae
	ax = G
	ay = ew
	goto ah
n:
	cn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = cn
	goto o
aj:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(z+-1))))
	if eF&4 == 0 {
		goto c
	}
	cm = int64(*(*uint8)(unsafe.Add(a, uint32(z))))
	if cm == 5 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = cm
	eG = *(*int32)(unsafe.Add(a, uint32(z+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(eG)
	goto al
ak:
	if s&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto o
e:
	ih = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ij
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = aI
	ik = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	kf = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = kf
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ik
	aB = *(*int32)(unsafe.Add(a, uint32(b)+2200))
	if aB == 72 {
		goto bp
	}
	if aB != 7 {
		goto bq
	}
	kg = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	if ax != base.I32_trunc_sat_f64_u(kg) {
		goto d
	}
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(bm)+6)))
	if ag != eL {
		goto d
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(z+-1))))
	if eM&1 != 0 {
		goto d
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = im
	A = b + 2048
	eN = m.G0
	g = eN - 48
	m.G0 = g
	bn = *(*int32)(unsafe.Add(a, _consts[1]))
	kh = *(*float64)(unsafe.Add(a, uint32(b+496)))
	bo = bn + base.I32_trunc_sat_f64_u(kh)
	eO = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	aC = bn + eO
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(bo)+6)))
	if eP != 0 {
		goto br
	}
	bp = aC + k*20
	cZ = *(*float64)(unsafe.Add(a, uint32(bp)+8))
	K = int64(*(*uint8)(unsafe.Add(a, uint32(bp)+17)))
	if K != 58 {
		goto bs
	}
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = K
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = cZ
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = K
	cp = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = cp
	*(*int64)(unsafe.Add(a, uint32(g))) = cp
	Fn10127(m, g+32, g)
	a = m.M
	in = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = in
	io = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(A))) = io
V:
	m.G0 = g + 48
bt:
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = iR
	bt = 2
	Fn9120(m, b+4256, bt)
	a = m.M
	iS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = iT
	U = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	bu = base.I32_trunc_sat_f64_u(U)
	B = c + bu
	eX = 195
	*(*uint8)(unsafe.Add(a, uint32(B)+16)) = uint8(eX)
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = 4694478831682060288
	kk = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	*(*float64)(unsafe.Add(a, uint32(B)+32)) = kk
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(B)+17)) = uint8(iU)
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(bt)
	bv = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	if bv != 0 {
		goto bu
	}
	eY = Fn10115(m, 740600)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = base.F64_convert_i32_u(eY)
	ct = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ct
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = iX
	Fn9394(m, b+4256, b+416, 2489496, b+400)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
bv:
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = iZ
	H = b + 1624
	ah = b + 384
	e0 = m.G0
	i = e0 - 48
	m.G0 = i
	bw = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if bw == 6 {
		goto bw
	}
	if bw != 33 {
		goto bx
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = i1
	Fn8721(m, i+32, i+16)
	a = m.M
	i2 = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i))) = i3
	Fn8779(m, H, i)
	a = m.M
W:
	m.G0 = i + 48
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	if 1 < uint64(cu+-1) {
		goto by
	}
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+1624))
	c1 = float64(0)
	if base.F64_gt(c0, c1)|base.F64_lt(c0, c1) == 1 {
		goto X
	}
	goto p
an:
	if co == 0 {
		goto c
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ig
	eK = Fn10003(m, b+560)
	a = m.M
	if eK == 0 {
		goto c
	}
	goto e
j:
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = iP
	goto bt
k:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cr
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = iI
	if base.I32_wrap_i64(cr) != 0 {
		goto bz
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1656)) = base.F64_convert_i32_u(bs)
	cs = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cs
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iJ
	Fn9424(m, b+4256, b+512, o)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = iL
bz:
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = iN
	goto j
C:
	cq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = cq
	goto k
d:
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = iF
	Fn9878(m, b+4256, b+480, b+464)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	iG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = iH
	goto j
bq:
	if aB&-129 != 67 {
		goto d
	}
	if aI != 1 {
		goto d
	}
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = iz
	Fn9060(m, b+4256, b+448, b+432)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	iA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = iB
	goto j
bp:
	if aI != 1 {
		goto d
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_gt(T, float64(-1)) == 0 {
		goto Y
	}
	if base.F64_lt(T, float64(4.294967296e+09)) == 0 {
		goto Y
	}
	o = base.I32_trunc_sat_f64_u(T)
bA:
	if 2147483646 < uint32(o) {
		goto Z
	}
	if base.F64_ne(T, base.F64_convert_i32_u(o)) != 0 {
		goto Z
	}
	kj = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	bs = base.I32_trunc_sat_f64_u(kj)
	aD = c + bs
	eQ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if uint32(eQ) <= uint32(o) {
		goto C
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if uint32(eR) <= uint32(o) {
		goto C
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	t = *(*int64)(unsafe.Add(a, uint32(c+eS+o<<3)))
	if t == 0 {
		goto C
	}
	if 18444492273895866367 < uint64(t) {
		goto bB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = t
	goto k
br:
	bq = k << 3
	ip = int64(*(*uint8)(unsafe.Add(a, uint32(aC+k+bq&-64))))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = ip
	ki = *(*float64)(unsafe.Add(a, uint32(aC+bq+k&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(A))) = ki
	goto V
bs:
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = K
	*(*float64)(unsafe.Add(a, uint32(A))) = cZ
	goto V
Y:
	if base.F64_gt(T, float64(0)) != 0 {
		goto bC
	}
	br = 0
bD:
	o = br
	goto bA
bC:
	br = -1
	goto bD
Z:
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = it
	Fn9878(m, b+4256, b+544, b+528)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = iv
	goto j
bB:
	if t&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto k
bu:
	*(*uint16)(unsafe.Add(a, uint32(B)+6)) = uint16(bv)
	goto bv
bw:
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 2
	e1 = *(*int32)(unsafe.Add(a, _consts[1]))
	kl = *(*float64)(unsafe.Add(a, uint32(ah)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1+base.I32_trunc_sat_f64_u(kl))))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(e2)+uint32(_consts[6]))))
	*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_convert_i32_u(int32(uint32(e3)>>4) & 1)
	goto W
bx:
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(H))) = 0
	goto W
X:
	bx = b + 4256
	Fn9120(m, bx, 4)
	a = m.M
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i9
	Fn10157(m, bx, b+352, 376, 5516736)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = cw
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = jb
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cv
	Fn9306(m, b+4256, b+336, b+320)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	cy = cx + -1
	if 3 < uint64(cy) {
		goto D
	}
	switch base.I32_wrap_i64(cy) {
	default:
	case 1, 2:
		goto D
	case 3:
		goto bE
	}
	cz = base.I64_reinterpret_f64(U)
	if 18444492273895866367 < uint64(cz) {
		goto bF
	}
	cA = cz
bG:
	aJ = cA
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aJ
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cC
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = je
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cC
	Fn9895(m, b+4256, b+304, b+288, b+272, 1, b+1616)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	jf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = jg
	cD = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2136)))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+2104))
	if e8 != 1 {
		goto bH
	}
	aE = base.I32_wrap_i64(cD)
	if aE == 72 {
		goto bI
	}
	if aE == 81 {
		goto bJ
	}
	if aE != 0 {
		goto bK
	}
	Fn10017(m, 42, 96824)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
by:
	if cu == 0 {
		goto p
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i5
	e4 = Fn10003(m, b+368)
	a = m.M
	if e4 == 0 {
		goto p
	}
	goto X
D:
	aJ = cx<<43 | base.I64_extend_i32_u(bu) | -2251799813685248
	goto aa
bE:
	if base.F64_ge(U, float64(0)) == 0 {
		goto bL
	}
	if base.F64_lt(U, float64(4.294967296e+09)) != 0 {
		goto D
	}
bL:
	jc = Fn9997(m, U)
	a = m.M
	aJ = jc
	goto aa
bF:
	cA = 9221120237041090560
	goto bG
bH:
	if cD == 0 {
		goto ao
	}
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jT
	Fn9292(m, b+4256, b+256, b+240, b+224)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cE
	goto c
E:
	jM = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = jN
	goto c
bK:
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jL
	Fn9292(m, b+1936, b+112, b+96, b+80)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	goto E
bJ:
	jv = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	if jv != 1 {
		goto bM
	}
	kn = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	v = kn
bN:
	W = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	if base.F64_gt(W, float64(-1)) == 0 {
		goto ab
	}
	if base.F64_lt(W, float64(4.294967296e+09)) == 0 {
		goto ab
	}
	aj = base.I32_trunc_sat_f64_u(W)
bO:
	if base.F64_ne(W, base.F64_convert_i32_u(aj)) != 0 {
		goto ac
	}
	kp = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	bA = c + base.I32_trunc_sat_f64_u(kp)
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if bB != -1 {
		bI = bB
		goto bP
	}
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jB
	aF = b + 192
	fd = 0
	fe = m.G0
	I = fe - 16
	m.G0 = I
	bC = *(*int32)(unsafe.Add(a, _consts[1]))
	kq = *(*float64)(unsafe.Add(a, uint32(aF)))
	bD = bC + base.I32_trunc_sat_f64_u(kq)
	ff = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(ff-fg+bC)))
	if fh&2147483647 == 2147483646 {
		bH = fd
		goto bQ
	}
	jC = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(I))) = jD
	bE = Fn9061(m, I)
	a = m.M
	bF = 0
	if bF < bE {
		goto bR
	}
	bG = bF
bS:
	bH = bG
bQ:
	m.G0 = I + 16
	bI = bH
bP:
	if uint32(bI) <= uint32(aj) {
		goto ac
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto bT
	}
	bK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
bU:
	*(*uint8)(unsafe.Add(a, uint32(c+fi+aj)+4)) = uint8(bK)
ac:
	jE = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = jF
	goto E
bI:
	km = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	V = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	if base.F64_gt(V, float64(-1)) == 0 {
		goto ad
	}
	if base.F64_lt(V, float64(4.294967296e+09)) == 0 {
		goto ad
	}
	ai = base.I32_trunc_sat_f64_u(V)
bV:
	if 2147483646 < uint32(ai) {
		goto ae
	}
	if base.F64_ne(V, base.F64_convert_i32_u(ai)) != 0 {
		goto ae
	}
	jh = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ji
	Fn10112(m, base.I32_trunc_sat_f64_u(km), ai, b+128)
	a = m.M
	jj = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = jk
bW:
	jt = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ju
	goto E
ad:
	if base.F64_gt(V, float64(0)) != 0 {
		goto bX
	}
	by = 0
bY:
	ai = by
	goto bV
bX:
	by = -1
	goto bY
ae:
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jq
	Fn9292(m, b+4256, b+176, b+160, b+144)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	jr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = js
	goto bW
bM:
	fb = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if fb != 1 {
		goto bZ
	}
	jw = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = jx
b0:
	ko = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	v = ko
	goto bN
bZ:
	jy = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jz
	Fn9062(m, b+4256, b+208)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	goto b0
ab:
	if base.F64_gt(W, float64(0)) != 0 {
		goto b1
	}
	bz = 0
b2:
	aj = bz
	goto bO
b1:
	bz = -1
	goto b2
bR:
	bG = bE
	goto bS
bT:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		bJ = 0
		goto b3
	}
	c2 = float64(4.294967296e+09)
	aM = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), c2)), v)
	if base.F64_lt(aM, float64(0)) != 0 {
		goto b4
	}
	c3 = aM
b5:
	bJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c3))
b3:
	bK = bJ
	goto bU
b4:
	c3 = base.F64_add(aM, c2)
	goto b5
}
func Fn2820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bK, b, bL, bM, bN, e, d, bO, f, c, I, bP, bQ, N, k, bR int32
	var O, bS, bT, bU, bV, bW, bX, bY, bZ, b0, P, Q, b1, R, S, b2 int32
	var T, U, b3, V, W, b4, X, Y, b5, Z, aa, b6, ab, ac, b7, ad int32
	var ae, b8, b9, ca, cb, cc, cd, ce, cf, af, h, cg, ag, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz int32
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, ah, i, cM, ai int32
	var cN, cO, cP, cQ, cR, cS, cT, cU, aj, j, cV, ak, cW, cX, cY, cZ int32
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd int32
	var g, de, df, al, dg, dh, di, am, an, dj, dk, dl, dm, dn, do, dp int64
	var dq, ao, dr, l, ds, dt, du, dv, ap, dw, dx, dy, dz, dA, aq, n int64
	var dB, ar, as, o, dC, at, au, p, dD, av, aw, q, dE, ax, ay, r int64
	var dF, az, aA, s, dG, aB, aC, t, dH, aD, aE, u, dI, aF, aG, v int64
	var dJ, aH, aI, w, aJ, aK, aL, dK, dL, J, aM, dM, dN, dO, dP, dQ int64
	var dR, dS, dT, dU, aN, dV, dW, aO, aP, aQ, x, dX, dY, dZ, aR, d0 int64
	var d1, aS, aT, aU, y, d2, d3, d4, aV, d5, d6, aW, aX, aY, z, d7 int64
	var d8, d9, aZ, ea, eb, a0, a1, a2, A, ec, ed, ee, a3, ef, eg, a4 int64
	var a5, a6, B, eh, ei, ej, a7, ek, el, a8, a9, ba, C, em, en, eo int64
	var bb, ep, eq, bc, bd, be, D, er, es, et, bf, K, bg, eu, ev, ew int64
	var ex, ey, bh, L, ez, eA, bi, eB, eC, eD, eE, eF, bj, eG, eH, bk int64
	var bl, bm, E, eI, eJ, eK, bn, eL, eM, bo, bp, bq, F, eN, eO, eP int64
	var br, eQ, eR, bs, bt, bu, G, eS, eT, eU, bv, eV, eW, bw, bx, by int64
	var H, eX, eY, eZ, bz, bA int64
	var e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff float64
	var fg, fh, fi, bB, bC, bD, fj, fk, fl, fm, fn, fo, fp, fq, fr, bE float64
	var bF, bG, fs, ft, bH, bI, bJ, fu, fv, fw, fx, fy, fz float64
	bK = m.G0
	b = bK - 4048
	m.G0 = b
	if 33030144 <= uint32(b+2000) {
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bL-(b+2000)) < 131073 {
		goto b
	}
	Fn8678(m, b+2000)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = g
	bN = 0
	e = *(*int32)(unsafe.Add(a, _consts[15]))
	d = Fn10114(m, l1, 26)
	a = m.M
	bO = Fn10113(m, e+4463, d)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	c = d + f
	I = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_convert_i32_u(bO)
	Fn10056(m, d)
	a = m.M
	bP = Fn10113(m, e+4465, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_convert_i32_u(bP)
	Fn10056(m, d)
	a = m.M
	bQ = Fn10113(m, e+4534, bN)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+368)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(c)+360)) = base.F64_convert_i32_u(bQ)
	Fn10056(m, d)
	a = m.M
	de = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = df
	N = 2
	Fn9120(m, b+1968, N)
	a = m.M
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	k = f + base.I32_trunc_sat_f64_u(e0)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4607182418800017408
	bR = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(bR)
	O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	if O != 0 {
		goto c
	}
	bS = Fn10115(m, 513720)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(bS)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = al
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = di
	Fn9394(m, b+1824, b+1376, 2311080, b+1360)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
d:
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = am
	an = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = an
	dj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = am
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dm
	Fn9304(m, b+1824, b+1344, b+1328, b+1312)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = Fn10113(m, e+4467, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(bV)
	bW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bW == 0 {
		goto e
	}
	dn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dq
	Fn9166(m, b+1984, b+1296, 513744, b+1280, 4405992, 1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ao
	dr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dr
	if base.I32_wrap_i64(ao) == 0 {
		goto f
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = l
	ds = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = l
	Fn9166(m, b+1824, b+1264, 513904, b+1248, 4406064, 1)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = dv
	bZ = Fn10113(m, e+4483, d)
	a = m.M
	ap = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(bZ)
	dw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ap
	Fn9166(m, b+1824, b+1232, 513936, b+1216, 4413048, 1)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 37
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(P)
	Q = f + P
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+3408)))
	e1 = *(*float64)(unsafe.Add(a, uint32(Q)+3400))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aq
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aq
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = n
	Fn9881(m, b+1824, b+1200, b+1184)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*uint8)(unsafe.Add(a, uint32(c)+256)) = uint8(ar)
	*(*float64)(unsafe.Add(a, uint32(c)+248)) = e2
	if uint32(base.I32_wrap_i64(ar)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 37
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(R)
	S = f + R
	as = int64(*(*uint8)(unsafe.Add(a, uint32(S)+3488)))
	e3 = *(*float64)(unsafe.Add(a, uint32(S)+3480))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = as
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = o
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dC
	Fn9881(m, b+1824, b+1168, b+1152)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	e4 = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	at = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*uint8)(unsafe.Add(a, uint32(c)+240)) = uint8(at)
	*(*float64)(unsafe.Add(a, uint32(c)+232)) = e4
	if uint32(base.I32_wrap_i64(at)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 37
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(T)
	U = f + T
	au = int64(*(*uint8)(unsafe.Add(a, uint32(U)+3504)))
	e5 = *(*float64)(unsafe.Add(a, uint32(U)+3496))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = au
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = p
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dD
	Fn9881(m, b+1824, b+1136, b+1120)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	av = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(av)
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = e6
	if uint32(base.I32_wrap_i64(av)) < 3 {
		goto i
	}
	Fn10056(m, d)
	a = m.M
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 37
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(V)
	W = f + V
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(W)+3424)))
	e7 = *(*float64)(unsafe.Add(a, uint32(W)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aw
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = q
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dE
	Fn9881(m, b+1824, b+1104, b+1088)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*uint8)(unsafe.Add(a, uint32(c)+400)) = uint8(ax)
	*(*float64)(unsafe.Add(a, uint32(c)+392)) = e8
	if uint32(base.I32_wrap_i64(ax)) < 3 {
		goto j
	}
	Fn10056(m, d)
	a = m.M
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 37
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(X)
	Y = f + X
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(Y)+3472)))
	e9 = *(*float64)(unsafe.Add(a, uint32(Y)+3464))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ay
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = r
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dF
	Fn9881(m, b+1824, b+1072, b+1056)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	fa = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	az = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(az)
	*(*float64)(unsafe.Add(a, uint32(c)+408)) = fa
	if uint32(base.I32_wrap_i64(az)) < 3 {
		goto k
	}
	Fn10056(m, d)
	a = m.M
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 37
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(Z)
	aa = f + Z
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(aa)+3328)))
	fb = *(*float64)(unsafe.Add(a, uint32(aa)+3320))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aA
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = s
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dG
	Fn9881(m, b+1824, b+1040, b+1024)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	fc = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*uint8)(unsafe.Add(a, uint32(c)+192)) = uint8(aB)
	*(*float64)(unsafe.Add(a, uint32(c)+184)) = fc
	if uint32(base.I32_wrap_i64(aB)) < 3 {
		goto l
	}
	Fn10056(m, d)
	a = m.M
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 37
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(ab)
	ac = f + ab
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(ac)+3360)))
	fd = *(*float64)(unsafe.Add(a, uint32(ac)+3352))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = fd
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = t
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dH
	Fn9881(m, b+1920, b+1008, b+992)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	fe = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = fe
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(aD)
	if uint32(base.I32_wrap_i64(aD)) < 3 {
		goto m
	}
	Fn10056(m, d)
	a = m.M
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 37
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(ad)
	ae = f + ad
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(ae)+3392)))
	ff = *(*float64)(unsafe.Add(a, uint32(ae)+3384))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aE
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = u
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dI
	Fn9881(m, b+1824, b+976, b+960)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	fg = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = fg
	if uint32(base.I32_wrap_i64(aF)) < 3 {
		goto n
	}
	Fn10056(m, d)
	a = m.M
n:
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	fh = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aG
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = v
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dJ
	Fn9881(m, b+1824, b+944, b+928)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aI
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = w
	aJ = 4692583685952634880
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aJ
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aH
	Fn9870(m, b+1824, b+912, b+896, b+880)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	fi = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*uint8)(unsafe.Add(a, uint32(c)+384)) = uint8(aL)
	*(*float64)(unsafe.Add(a, uint32(c)+376)) = fi
	if uint32(base.I32_wrap_i64(aL)) < 3 {
		goto o
	}
	Fn10056(m, d)
	a = m.M
o:
	dK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dL
	cb = Fn10113(m, e+4469, d)
	a = m.M
	J = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = J
	bB = base.F64_convert_i32_u(cb)
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = bB
	cc = Fn10113(m, e+4470, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = J
	bC = base.F64_convert_i32_u(cc)
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = bC
	cd = Fn10113(m, e+4471, d)
	a = m.M
	ce = Fn10113(m, e+4472, d)
	a = m.M
	cf = Fn10113(m, e+4473, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = J
	bD = base.F64_convert_i32_u(cf)
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = bD
	af = 5
	Fn9120(m, b+1872, af)
	a = m.M
	fj = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	h = f + base.I32_trunc_sat_f64_u(fj)
	cg = 6
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(cg)
	*(*int32)(unsafe.Add(a, uint32(h)+17)) = 101058054
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = bB
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = bC
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = base.F64_convert_i32_u(cd)
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = base.F64_convert_i32_u(ce)
	*(*float64)(unsafe.Add(a, uint32(h)+56)) = bD
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(af)
	ag = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
	if ag != 0 {
		goto p
	}
	ch = Fn10115(m, 515048)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(ch)
	aM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aM
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dO
	Fn9394(m, b+1824, b+864, 2312304, b+848)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
q:
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dQ
	Fn2821(m, b+1856, d, b+832)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+1992))
	if ck == 0 {
		goto r
	}
	dR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dU
	Fn9166(m, b+1824, b+816, 513904, b+800, 4417008, 1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	fk = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(aN)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = fk
	if uint32(base.I32_wrap_i64(aN)) < 3 {
		goto s
	}
	Fn10056(m, d)
	a = m.M
s:
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dW
	Fn10157(m, b+1824, b+784, 486280, 4417080)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aO
	cn = Fn10113(m, e+4475, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(cn)
	aQ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aQ
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aQ
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dZ
	Fn9870(m, b+1824, b+768, b+752, b+736)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	fl = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aR)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = fl
	if uint32(base.I32_wrap_i64(aR)) < 3 {
		goto t
	}
	Fn10056(m, d)
	a = m.M
t:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d1
	Fn10157(m, b+1824, b+720, 486280, 4417440)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aS
	cq = Fn10113(m, e+4476, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(cq)
	aU = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aU
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aU
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d4
	Fn9870(m, b+1824, b+704, b+688, b+672)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	fm = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(aV)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = fm
	if uint32(base.I32_wrap_i64(aV)) < 3 {
		goto u
	}
	Fn10056(m, d)
	a = m.M
u:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d6
	Fn10157(m, b+1824, b+656, 486280, 4417944)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aW
	ct = Fn10113(m, e+4478, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(ct)
	aY = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aY
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aY
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d9
	Fn9870(m, b+1824, b+640, b+624, b+608)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	fn = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(aZ)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = fn
	if uint32(base.I32_wrap_i64(aZ)) < 3 {
		goto v
	}
	Fn10056(m, d)
	a = m.M
v:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eb
	Fn10157(m, b+1824, b+592, 486280, 4418448)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = a0
	cw = Fn10113(m, e+4480, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(cw)
	a2 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = a2
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a2
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ee
	Fn9870(m, b+1824, b+576, b+560, b+544)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	fo = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(a3)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = fo
	if uint32(base.I32_wrap_i64(a3)) < 3 {
		goto w
	}
	Fn10056(m, d)
	a = m.M
w:
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eg
	Fn10157(m, b+1824, b+528, 486280, 4419096)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = a4
	cz = Fn10113(m, e+4490, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(cz)
	a6 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = a6
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a6
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ej
	Fn9870(m, b+1824, b+512, b+496, b+480)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	fp = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*uint8)(unsafe.Add(a, uint32(c)+208)) = uint8(a7)
	*(*float64)(unsafe.Add(a, uint32(c)+200)) = fp
	if uint32(base.I32_wrap_i64(a7)) < 3 {
		goto x
	}
	Fn10056(m, d)
	a = m.M
x:
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = el
	Fn10157(m, b+1824, b+464, 486280, 4419528)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = a8
	cC = Fn10113(m, e+4491, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(cC)
	ba = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ba
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ba
	em = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eo
	Fn9870(m, b+1824, b+448, b+432, b+416)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	fq = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*uint8)(unsafe.Add(a, uint32(c)+224)) = uint8(bb)
	*(*float64)(unsafe.Add(a, uint32(c)+216)) = fq
	if uint32(base.I32_wrap_i64(bb)) < 3 {
		goto y
	}
	Fn10056(m, d)
	a = m.M
y:
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eq
	Fn10157(m, b+1824, b+400, 486280, 4419960)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bc
	cF = Fn10113(m, e+4492, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(cF)
	be = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = be
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = be
	er = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = et
	Fn9870(m, b+1824, b+384, b+368, b+352)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	fr = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*uint8)(unsafe.Add(a, uint32(c)+352)) = uint8(bf)
	*(*float64)(unsafe.Add(a, uint32(c)+344)) = fr
	if uint32(base.I32_wrap_i64(bf)) < 3 {
		goto z
	}
	Fn10056(m, d)
	a = m.M
z:
	cH = Fn10113(m, e+4493, d)
	a = m.M
	K = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = K
	bE = base.F64_convert_i32_u(cH)
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = bE
	cI = Fn10113(m, e+4494, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = K
	bF = base.F64_convert_i32_u(cI)
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = bF
	cJ = Fn10113(m, e+4495, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = K
	bG = base.F64_convert_i32_u(cJ)
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = bG
	cK = Fn10113(m, e+4496, d)
	a = m.M
	cL = Fn10113(m, e+4497, d)
	a = m.M
	ah = 5
	Fn9120(m, b+1888, ah)
	a = m.M
	fs = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	i = f + base.I32_trunc_sat_f64_u(fs)
	cM = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(cM)
	*(*int32)(unsafe.Add(a, uint32(i)+17)) = 101058054
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = bE
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = bF
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = bG
	*(*float64)(unsafe.Add(a, uint32(i)+48)) = base.F64_convert_i32_u(cK)
	*(*float64)(unsafe.Add(a, uint32(i)+56)) = base.F64_convert_i32_u(cL)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
	if ai != 0 {
		goto A
	}
	cN = Fn10115(m, 515312)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(cN)
	bg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bg
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ew
	Fn9394(m, b+1824, b+336, 2312664, b+320)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
B:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ey
	Fn2821(m, b+1824, d, b+304)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	ft = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*uint8)(unsafe.Add(a, uint32(c)+176)) = uint8(bh)
	*(*float64)(unsafe.Add(a, uint32(c)+168)) = ft
	if uint32(base.I32_wrap_i64(bh)) < 3 {
		goto C
	}
	Fn10056(m, d)
	a = m.M
C:
	cQ = Fn10113(m, e+4498, d)
	a = m.M
	L = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = L
	bH = base.F64_convert_i32_u(cQ)
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = bH
	cR = Fn10113(m, e+4499, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = L
	bI = base.F64_convert_i32_u(cR)
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = bI
	cS = Fn10113(m, e+4500, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = L
	bJ = base.F64_convert_i32_u(cS)
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = bJ
	cT = Fn10113(m, e+4501, d)
	a = m.M
	cU = Fn10113(m, e+4502, d)
	a = m.M
	aj = 5
	Fn9120(m, b+1824, aj)
	a = m.M
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = eA
	fu = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	j = f + base.I32_trunc_sat_f64_u(fu)
	cV = 6
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(cV)
	*(*int32)(unsafe.Add(a, uint32(j)+17)) = 101058054
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = bH
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = bI
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = bJ
	*(*float64)(unsafe.Add(a, uint32(j)+48)) = base.F64_convert_i32_u(cT)
	*(*float64)(unsafe.Add(a, uint32(j)+56)) = base.F64_convert_i32_u(cU)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	if ak != 0 {
		goto D
	}
	cW = Fn10115(m, 515392)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(cW)
	bi = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bi
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eD
	Fn9394(m, b+1824, b+288, 2312808, b+272)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
E:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eF
	Fn2821(m, b+1824, d, b+256)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	fv = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*uint8)(unsafe.Add(a, uint32(c)+336)) = uint8(bj)
	*(*float64)(unsafe.Add(a, uint32(c)+328)) = fv
	if uint32(base.I32_wrap_i64(bj)) < 3 {
		goto F
	}
	Fn10056(m, d)
	a = m.M
F:
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eH
	Fn10157(m, b+1824, b+240, 486280, 4421472)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bk
	c0 = Fn10113(m, e+4504, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(c0)
	bm = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bm
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bm
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eK
	Fn9870(m, b+1824, b+224, b+208, b+192)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	fw = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(bn)
	*(*float64)(unsafe.Add(a, uint32(c)+264)) = fw
	if uint32(base.I32_wrap_i64(bn)) < 3 {
		goto G
	}
	Fn10056(m, d)
	a = m.M
G:
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eM
	Fn10157(m, b+1824, b+176, 486280, 4421688)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bo
	c3 = Fn10113(m, e+4505, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(c3)
	bq = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bq
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bq
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eP
	Fn9870(m, b+1824, b+160, b+144, b+128)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	fx = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	br = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*uint8)(unsafe.Add(a, uint32(c)+288)) = uint8(br)
	*(*float64)(unsafe.Add(a, uint32(c)+280)) = fx
	if uint32(base.I32_wrap_i64(br)) < 3 {
		goto H
	}
	Fn10056(m, d)
	a = m.M
H:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eR
	Fn10157(m, b+1824, b+112, 486280, 4421976)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bs
	c6 = Fn10113(m, e+4507, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(c6)
	bu = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bu
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eU
	Fn9870(m, b+1824, b+96, b+80, b+64)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	fy = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*uint8)(unsafe.Add(a, uint32(c)+304)) = uint8(bv)
	*(*float64)(unsafe.Add(a, uint32(c)+296)) = fy
	if uint32(base.I32_wrap_i64(bv)) < 3 {
		goto I
	}
	Fn10056(m, d)
	a = m.M
I:
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eW
	Fn10157(m, b+1824, b+48, 486280, 4422264)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bw
	c9 = Fn10113(m, e+4509, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(c9)
	by = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = by
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = by
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b))) = eZ
	Fn9870(m, b+1824, b+32, b+16, b)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	fz = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*uint8)(unsafe.Add(a, uint32(c)+320)) = uint8(bz)
	*(*float64)(unsafe.Add(a, uint32(c)+312)) = fz
	if uint32(base.I32_wrap_i64(bz)) < 3 {
		goto J
	}
	Fn10056(m, d)
	a = m.M
J:
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bA
	*(*int64)(unsafe.Add(a, uint32(l0))) = bA
	m.G0 = b + 4048
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(O)
	goto d
r:
	Fn10017(m, 42, 96824)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(ag)
	goto q
A:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(ai)
	goto B
D:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(ak)
	goto E
}
func Fn3410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c3, b, c4, c5, aM, c, h, c6, i, ad, c7, aN, aO, aP, c8, aQ int32
	var j, c9, k, ae, da, aR, aS, aT, db, dc, dd, de, aU, df, dg, dh int32
	var aV, aW, af, di, dj, aX, l, dk, n, ag, dl, aY, aZ, a0, dm, a1 int32
	var o, dn, p, ah, do, a2, a3, a4, dp, dq, dr, ds, a5, dt, du, dv int32
	var a6, q, dw, r, ai, dx, a7, a8, a9, dy, dz, ba, s, dA, t, aj int32
	var dB, bb, bc, bd, dC, dD, f, be, u, dE, v, ak, dF, bf, bg, bh int32
	var dG, dH, bi, w, dI, x, al, dJ, bj, bk, bl, dK, dL, dM, bm, y int32
	var dN, z, am, dO, bn, bo, bp, dP, bq, dQ, dR, br, A, dS, B, an int32
	var dT, bs, bt, bu, dU, dV, dW, dX, bv, C, dY, D, ao, dZ, bw, bx int32
	var by, d0, bz, d1, d2, bA, d3, d4, d5, d6, d7, d8, d9, bB, E, ea int32
	var F, ap, eb, bC, bD, bE, ec, ed, ee, bF, G, ef, H, aq, eg, bG int32
	var bH, bI, eh, bJ, ei, ej, bK, I, ek, J, ar, el, bL, bM, bN, em int32
	var en, eo, ep, bO, K, eq, L, as, er, bP, bQ, bR, es, bS, et, eu int32
	var bT, ev, ew, ex, ey, ez, eA, eB, bU, N, eC, O, at, eD, bV, bW int32
	var bX, eE, eF, bY, P, eG, Q, au, eH, bZ, b0, b1, eI, eJ int32
	var d, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, b2, b3, eU, b4, eV int64
	var eW, b5, eX, eY, eZ, e0, e1, e2, R, b6, b7, av, e3, e4, e5, e6 int64
	var e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, b8, b9 int64
	var ca, fl, cb, cc, fm, fn, fo, fp, fq, fr, fs, ft, fu, cd, fv, fw int64
	var fx, fy, aw, ax, ce, S, cf, fz, fA, fB, fC, fD, fE, cg, ch, ci int64
	var T, cj, fF, fG, fH, fI, fJ, g, U, fK, fL, fM, fN, ay, az, ck int64
	var V, cl, fO, fP, fQ, fR, fS, fT, fU, fV, aA, aB, cm, cn, fW, fX int64
	var co, fY, fZ, f0, f1, f2, f3, f4, f5, f6, aC, cp, W, cq, f7, f8 int64
	var f9, ga, gb, gc, gd, ge, gf, cr, gg, cs, gh, gi, ct, gj, cu, gk int64
	var gl, cv, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, aD, cw, cx int64
	var gy, gz, gA, gB, gC, cy, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM int64
	var gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, aE int64
	var aF, cz, cA, g2, g3, cB, g4, g5, g6, g7, g8, g9, ha, hb, hc, aG int64
	var cC, X, cD, hd, he, hf, hg, hh, hi, hj, hk, hl, cE, hm, cF, hn int64
	var ho, cG, hp, cH, hq, hr, cI, hs, ht, hu, hv, hw, hx, hy, hz, hA int64
	var hB, hC, aH, cJ, cK, hD, hE, hF, hG, hH, cL, hI, hJ, hK, hL, hM int64
	var hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2 int64
	var h3, h4, cM, cN, Y, cO, h5, h6, h7, h8, h9, ia, ib, ic, id, aI int64
	var aJ, cP, Z, cQ, ie, ig, cR int64
	var ih, ii, ij, ik, il, aK, im, in, aa, cS, ab, cT, io, ip, iq, ir float64
	var is, aL, it, cU, cV, iu, iv, iw, ix, cW, cX, e, ac, iy, iz, iA float64
	var iB, cY, cZ, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, c0, c1, iM float64
	var iN, iO, iP, iQ, iR, iS, iT, iU, iV, c2, iW, iX float64
	c3 = m.G0
	b = c3 - 4496
	m.G0 = b
	if 33030144 <= uint32(b+2432) {
		goto m
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(c4-(b+2432)) < 131073 {
		goto m
	}
	Fn8678(m, b+2432)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
m:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = d
	aM = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ih = *(*float64)(unsafe.Add(a, uint32(l2)))
	eK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eK == 7 {
		goto N
	}
	h = aM
O:
	if h == 0 {
		i = aM
		goto P
	}
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = c6
P:
	if i == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[22])))
	if int32(uint32(ad)>>16) != i {
		goto n
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	aN = c + c7
	aO = ad & 65535
	aP = aO << 3
	eL = int64(*(*uint8)(unsafe.Add(a, uint32(aN+aO+aP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = eL
	ii = *(*float64)(unsafe.Add(a, uint32(aN+aP+ad&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ii
Q:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = eP
	aQ = 0
	ij = *(*float64)(unsafe.Add(a, uint32(l2)))
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eQ == 7 {
		goto R
	}
	j = aQ
S:
	if j == 0 {
		k = aQ
		goto T
	}
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = c9
T:
	if k == 0 {
		goto o
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[23])))
	if int32(uint32(ae)>>16) != k {
		goto o
	}
	da = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	aR = c + da
	aS = ae & 65535
	aT = aS << 3
	eR = int64(*(*uint8)(unsafe.Add(a, uint32(aR+aS+aT&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = eR
	ik = *(*float64)(unsafe.Add(a, uint32(aR+aT+ae&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ik
U:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = b2
	Fn10157(m, b+2384, b+1696, 125312, 3032520)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if eU != 1 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	il = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_add(il, float64(1))
W:
	de = *(*int32)(unsafe.Add(a, uint32(b)+2424))
	if de != 195 {
		goto e
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if eX != 1 {
		goto e
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	if base.F64_ge(aK, float64(0)) == 0 {
		goto e
	}
	im = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	aU = c + base.I32_trunc_sat_f64_u(im)
	df = *(*int32)(unsafe.Add(a, uint32(aU)))
	if base.F64_lt(aK, base.F64_convert_i32_s(df)) == 0 {
		goto e
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(aU+base.I32_trunc_sat_f64_u(aK))+4)))
	eY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	in = *(*float64)(unsafe.Add(a, uint32(l3)))
	b7 = eY
	ab = base.F64_convert_i32_u(dg)
	cT = in
X:
	av = 1
	aV = 1
	if b7 != av {
		f = aV
		g = av
		e = ab
		goto i
	}
	if base.F64_ne(ab, cT) != 0 {
		f = aV
		g = av
		e = ab
		goto i
	}
j:
	aX = 0
	io = *(*float64)(unsafe.Add(a, uint32(l2)))
	fb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fb == 7 {
		goto Y
	}
	l = aX
Z:
	if l == 0 {
		n = aX
		goto aa
	}
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = dk
aa:
	if n == 0 {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[24])))
	if int32(uint32(ag)>>16) != n {
		goto p
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	aY = c + dl
	aZ = ag & 65535
	a0 = aZ << 3
	fc = int64(*(*uint8)(unsafe.Add(a, uint32(aY+aZ+a0&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = fc
	ip = *(*float64)(unsafe.Add(a, uint32(aY+a0+ag&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ip
ab:
	ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = fg
	a1 = 0
	iq = *(*float64)(unsafe.Add(a, uint32(l2)))
	fh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fh == 7 {
		goto ac
	}
	o = a1
ad:
	if o == 0 {
		p = a1
		goto ae
	}
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = dn
ae:
	if p == 0 {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[25])))
	if int32(uint32(ah)>>16) != p {
		goto q
	}
	do = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	a2 = c + do
	a3 = ah & 65535
	a4 = a3 << 3
	fi = int64(*(*uint8)(unsafe.Add(a, uint32(a2+a3+a4&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = fi
	ir = *(*float64)(unsafe.Add(a, uint32(a2+a4+ah&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ir
af:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = b8
	Fn10157(m, b+4480, b+1520, 125312, 3032736)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ca
	fl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fl
	if ca != 1 {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	is = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_add(is, float64(2))
ah:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+2424))
	if ds != 195 {
		goto f
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if fq != 1 {
		goto f
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	if base.F64_ge(aL, float64(0)) == 0 {
		goto f
	}
	it = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	a5 = c + base.I32_trunc_sat_f64_u(it)
	dt = *(*int32)(unsafe.Add(a, uint32(a5)))
	if base.F64_lt(aL, base.F64_convert_i32_s(dt)) == 0 {
		goto f
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(a5+base.I32_trunc_sat_f64_u(aL))+4)))
	cV = base.F64_convert_i32_u(du)
ai:
	if base.F64_eq(cV, float64(61)) != 0 {
		goto r
	}
s:
	ba = 0
	iw = *(*float64)(unsafe.Add(a, uint32(l2)))
	fB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fB == 7 {
		goto aj
	}
	s = ba
ak:
	if s == 0 {
		t = ba
		goto al
	}
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = dA
al:
	if t == 0 {
		goto t
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[26])))
	if int32(uint32(aj)>>16) != t {
		goto t
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	bb = c + dB
	bc = aj & 65535
	bd = bc << 3
	fC = int64(*(*uint8)(unsafe.Add(a, uint32(bb+bc+bd&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = fC
	ix = *(*float64)(unsafe.Add(a, uint32(bb+bd+aj&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ix
am:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cg
	cW = *(*float64)(unsafe.Add(a, uint32(l3)))
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ci != 1 {
		goto an
	}
	if base.F64_ne(cW, float64(124)) != 0 {
		goto k
	}
ao:
	cX = float64(41)
ap:
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = cX
	cj = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = T
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fI = *(*int64)(unsafe.Add(a, uint32(l2)))
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fH
	Fn9876(m, b+4480, b+1424, b+1408, b+1392, b+1376)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
b:
	cR = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cR
	*(*int64)(unsafe.Add(a, uint32(l0))) = cR
	m.G0 = b + 4496
	return
a:
	return
N:
	h = base.I32_trunc_sat_f64_u(ih)
	goto O
n:
	eM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eN
	Fn9162(m, b+4480, b+1728, 45304, 3032376)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto Q
R:
	j = base.I32_trunc_sat_f64_u(ij)
	goto S
o:
	eS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = eT
	Fn9162(m, b+4480, b+1712, 245536, 3032448)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto U
V:
	b4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = b4
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eW
	b5 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = b4
	Fn9558(m, b+2368, b+1680, b+1664)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto W
i:
	ac = *(*float64)(unsafe.Add(a, uint32(l3)))
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if U != 1 {
		goto aq
	}
	if base.F64_eq(ac, float64(124)) != 0 {
		goto u
	}
c:
	if f != 0 {
		goto v
	}
ar:
	if base.I32_wrap_i64(g) != 1 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(e) != 61 {
		goto g
	}
as:
	bY = 0
	iW = *(*float64)(unsafe.Add(a, uint32(l2)))
	ia = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ia == 7 {
		goto at
	}
	P = bY
au:
	if P == 0 {
		Q = bY
		goto av
	}
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(c+P)+6)))
	Q = eG
av:
	if Q == 0 {
		goto w
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+Q<<2&28)+uint32(_consts[27])))
	if int32(uint32(au)>>16) != Q {
		goto w
	}
	eH = *(*int32)(unsafe.Add(a, uint32(c+P)+12))
	bZ = c + eH
	b0 = au & 65535
	b1 = b0 << 3
	ib = int64(*(*uint8)(unsafe.Add(a, uint32(bZ+b0+b1&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ib
	iX = *(*float64)(unsafe.Add(a, uint32(bZ+b1+au&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = iX
x:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aI
	cP = 4629137466983448576
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cP
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = Z
	cQ = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	ie = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ig
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cQ
	Fn9876(m, b+4480, b+128, b+112, b+96, b+80)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto b
h:
	f = 0
	g = R
	e = aa
	goto i
aw:
	aW = base.I32_wrap_i64(b6)
	af = base.I32_wrap_i64(R)
	if af&-129 != 67 {
		goto ax
	}
	if aW&-129 == 67 {
		goto ay
	}
ax:
	if af != aW {
		goto h
	}
	if af != 4 {
		goto az
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = e6
	di = Fn10146(m, b+1616, b+1600)
	a = m.M
	if di != 0 {
		goto h
	}
	goto j
e:
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = e2
	Fn9869(m, b+4480, b+1648, b+1632)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	R = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aa
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cS = *(*float64)(unsafe.Add(a, uint32(l3)))
	if R != 1 {
		goto aw
	}
	b7 = b6
	ab = aa
	cT = cS
	goto X
ay:
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fa
	dj = Fn10130(m, b+1584, b+1568)
	a = m.M
	if dj == 0 {
		goto h
	}
	goto j
az:
	if base.I32_trunc_sat_f64_u(aa) != base.I32_trunc_sat_f64_u(cS) {
		goto h
	}
	goto j
Y:
	l = base.I32_trunc_sat_f64_u(io)
	goto Z
p:
	fd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fe
	Fn9162(m, b+4480, b+1552, 45304, 3032592)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto ab
ac:
	o = base.I32_trunc_sat_f64_u(iq)
	goto ad
q:
	fj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fk
	Fn9162(m, b+4480, b+1536, 245536, 3032664)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto af
ag:
	cb = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = cb
	cc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cc
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cc
	Fn9558(m, b+4480, b+1504, b+1488)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = fp
	goto ah
r:
	a6 = 0
	iu = *(*float64)(unsafe.Add(a, uint32(l2)))
	fv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fv == 7 {
		goto aA
	}
	q = a6
aB:
	if q == 0 {
		r = a6
		goto aC
	}
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = dw
aC:
	if r == 0 {
		goto y
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[28])))
	if int32(uint32(ai)>>16) != r {
		goto y
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	a7 = c + dx
	a8 = ai & 65535
	a9 = a8 << 3
	fw = int64(*(*uint8)(unsafe.Add(a, uint32(a7+a8+a9&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = fw
	iv = *(*float64)(unsafe.Add(a, uint32(a7+a9+ai&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = iv
aD:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aw
	ce = 4629137466983448576
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ce
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = S
	cf = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ax
	fz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cf
	Fn9876(m, b+4480, b+1344, b+1328, b+1312, b+1296)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto b
aE:
	if base.I32_wrap_i64(cd) != 1 {
		goto s
	}
	if base.I32_trunc_sat_f64_u(cU) != 61 {
		goto s
	}
	goto r
f:
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fu
	Fn9869(m, b+4480, b+1472, b+1456)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	if cd != 1 {
		goto aE
	}
	cV = cU
	goto ai
aA:
	q = base.I32_trunc_sat_f64_u(iu)
	goto aB
y:
	fx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fy
	Fn9162(m, b+4480, b+1360, 265416, 3032808)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto aD
aj:
	s = base.I32_trunc_sat_f64_u(iw)
	goto ak
t:
	fD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fE
	Fn9162(m, b+4480, b+1440, 265416, 3032880)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto am
k:
	cX = float64(42)
	goto ap
an:
	if base.I32_wrap_i64(ci) != 1 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(cW) == 124 {
		goto ao
	}
	goto k
g:
	bU = 0
	iU = *(*float64)(unsafe.Add(a, uint32(l2)))
	h1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if h1 == 7 {
		goto aF
	}
	N = bU
aG:
	if N == 0 {
		O = bU
		goto aH
	}
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(c+N)+6)))
	O = eC
aH:
	if O == 0 {
		goto z
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+O<<2&28)+uint32(_consts[29])))
	if int32(uint32(at)>>16) != O {
		goto z
	}
	eD = *(*int32)(unsafe.Add(a, uint32(c+N)+12))
	bV = c + eD
	bW = at & 65535
	bX = bW << 3
	h2 = int64(*(*uint8)(unsafe.Add(a, uint32(bV+bW+bX&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = h2
	iV = *(*float64)(unsafe.Add(a, uint32(bV+bX+at&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = iV
aI:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = cM
	if U != 1 {
		goto aJ
	}
	if base.F64_ne(ac, float64(124)) != 0 {
		goto l
	}
aK:
	c2 = float64(43)
aL:
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = c2
	cO = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = Y
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h9
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h8
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h7
	Fn9876(m, b+4480, b+208, b+192, b+176, b+160)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto b
v:
	if base.F64_eq(e, float64(61)) != 0 {
		goto as
	}
	goto g
u:
	if f == 0 {
		goto aM
	}
	if base.F64_eq(e, float64(62)) != 0 {
		goto A
	}
B:
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = fR
	bi = 0
	iA = *(*float64)(unsafe.Add(a, uint32(l2)))
	fS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fS == 7 {
		goto aN
	}
	w = bi
aO:
	if w == 0 {
		x = bi
		goto aP
	}
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = dI
aP:
	if x == 0 {
		goto C
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[30])))
	if int32(uint32(al)>>16) != x {
		goto C
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	bj = c + dJ
	bk = al & 65535
	bl = bk << 3
	fT = int64(*(*uint8)(unsafe.Add(a, uint32(bj+bk+bl&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = fT
	iB = *(*float64)(unsafe.Add(a, uint32(bj+bl+al&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = iB
aQ:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aA
	cm = 4688302050235121664
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = cm
	cn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aA
	fW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fW
	Fn9870(m, b+2096, b+1264, b+1248, b+1232)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	if 1 < uint64(co+-1) {
		goto aR
	}
	cY = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	cZ = float64(0)
	if base.F64_gt(cY, cZ)|base.F64_lt(cY, cZ) == 1 {
		goto D
	}
d:
	gW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = gX
	bB = 0
	iK = *(*float64)(unsafe.Add(a, uint32(l2)))
	gY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gY == 7 {
		goto aS
	}
	E = bB
aT:
	if E == 0 {
		F = bB
		goto aU
	}
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = ea
aU:
	if F == 0 {
		goto E
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[31])))
	if int32(uint32(ap)>>16) != F {
		goto E
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	bC = c + eb
	bD = ap & 65535
	bE = bD << 3
	gZ = int64(*(*uint8)(unsafe.Add(a, uint32(bC+bD+bE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = gZ
	iL = *(*float64)(unsafe.Add(a, uint32(bC+bE+ap&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = iL
aV:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aE
	cz = 4688302050235121664
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cz
	cA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aE
	g2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	g3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = g3
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = g2
	Fn9870(m, b+1936, b+736, b+720, b+704)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if 1 < uint64(cB+-1) {
		goto aW
	}
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	c1 = float64(0)
	if base.F64_gt(c0, c1)|base.F64_lt(c0, c1) != 1 {
		goto c
	}
aX:
	if f == 0 {
		goto aY
	}
	if base.F64_eq(e, float64(93)) != 0 {
		goto F
	}
	goto v
aq:
	if base.I32_wrap_i64(U) != 1 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(ac) != 124 {
		goto c
	}
	goto u
A:
	be = 0
	iy = *(*float64)(unsafe.Add(a, uint32(l2)))
	fK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fK == 7 {
		goto aZ
	}
	u = be
a0:
	if u == 0 {
		v = be
		goto a1
	}
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = dE
a1:
	if v == 0 {
		goto G
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[32])))
	if int32(uint32(ak)>>16) != v {
		goto G
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	bf = c + dF
	bg = ak & 65535
	bh = bg << 3
	fL = int64(*(*uint8)(unsafe.Add(a, uint32(bf+bg+bh&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = fL
	iz = *(*float64)(unsafe.Add(a, uint32(bf+bh+ak&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = iz
a2:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ay
	ck = 4630685579355357184
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ck
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = V
	cl = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	fO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(b))) = cl
	Fn9876(m, b+4480, b+48, b+32, b+16, b)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto b
aM:
	if base.I32_wrap_i64(g) != 1 {
		goto B
	}
	if base.I32_trunc_sat_f64_u(e) != 62 {
		goto B
	}
	goto A
aZ:
	u = base.I32_trunc_sat_f64_u(iy)
	goto a0
G:
	fM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fN
	Fn9162(m, b+4480, b+64, 265416, 3032952)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto a2
aN:
	w = base.I32_trunc_sat_f64_u(iA)
	goto aO
C:
	fU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fV
	Fn9162(m, b+4480, b+1280, 245184, 3033024)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto aQ
D:
	if f == 0 {
		goto a3
	}
	if base.F64_ne(e, float64(125)) != 0 {
		goto d
	}
a4:
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = f1
	bm = 0
	iC = *(*float64)(unsafe.Add(a, uint32(l2)))
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f2 == 7 {
		goto a5
	}
	y = bm
a6:
	if y == 0 {
		z = bm
		goto a7
	}
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = dN
a7:
	if z == 0 {
		goto H
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[33])))
	if int32(uint32(am)>>16) != z {
		goto H
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	bn = c + dO
	bo = am & 65535
	bp = bo << 3
	f3 = int64(*(*uint8)(unsafe.Add(a, uint32(bn+bo+bp&524224))))
	bq = bn + bp + am&65528 + 8
	aC = f3
a8:
	iD = *(*float64)(unsafe.Add(a, uint32(bq)))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = iD
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aC
	cp = 4688302050235121664
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = cp
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = W
	cq = 4688302737429889024
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aC
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = f8
	Fn9876(m, b+2064, b+1184, b+1168, b+1152, b+1136)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gb
	dR = Fn10129(m, b+1120, 265392, 3)
	a = m.M
	if dR == 0 {
		goto a9
	}
	br = 0
	iE = *(*float64)(unsafe.Add(a, uint32(l2)))
	gc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gc == 7 {
		goto ba
	}
	A = br
bb:
	if A == 0 {
		B = br
		goto bc
	}
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = dS
bc:
	if B == 0 {
		goto I
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[34])))
	if int32(uint32(an)>>16) != B {
		goto I
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	bs = c + dT
	bt = an & 65535
	bu = bt << 3
	gd = int64(*(*uint8)(unsafe.Add(a, uint32(bs+bt+bu&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = gd
	iF = *(*float64)(unsafe.Add(a, uint32(bs+bu+an&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = iF
bd:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cr
	gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gg
	if base.I32_wrap_i64(cr) == 0 {
		goto be
	}
	cs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cs
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gi
	ct = 4683347788279316480
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cs
	Fn9303(m, b+2224, b+1088, b+1072, 1558171334)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if gj != 1 {
		goto bf
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 1
	iG = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_add(iG, float64(2))
bg:
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gq
	Fn9166(m, b+4480, b+1024, 125312, b+1008, 3033528, 1)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	gr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = gs
	bv = 0
	iH = *(*float64)(unsafe.Add(a, uint32(l2)))
	gt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gt == 7 {
		goto bh
	}
	C = bv
bi:
	if C == 0 {
		D = bv
		goto bj
	}
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = dY
bj:
	if D == 0 {
		goto J
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[35])))
	if int32(uint32(ao)>>16) != D {
		goto J
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	bw = c + dZ
	bx = ao & 65535
	by = bx << 3
	gu = int64(*(*uint8)(unsafe.Add(a, uint32(bw+bx+by&524224))))
	bz = bw + by + ao&65528 + 8
	aD = gu
bk:
	iI = *(*float64)(unsafe.Add(a, uint32(bz)))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = iI
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aD
	cw = 4621256167635550208
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cw
	cx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aD
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gz
	Fn9870(m, b+4480, b+976, b+960, b+944)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto b
aR:
	if co == 0 {
		goto d
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fZ
	dM = Fn10003(m, b+1216)
	a = m.M
	if dM == 0 {
		goto d
	}
	goto D
a3:
	if base.I32_wrap_i64(g) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(e) != 125 {
		goto d
	}
	goto a4
a5:
	y = base.I32_trunc_sat_f64_u(iC)
	goto a6
H:
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = f5
	Fn9162(m, b+4480, b+1200, 244760, 3033096)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	bq = b + 4480
	aC = f6
	goto a8
be:
	Fn10017(m, 42, 96824)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	gB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gC
	Fn10155(m, b+2320, b+928, 245448, 3033168, 1)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	bA = c + l1
	iJ = *(*float64)(unsafe.Add(a, uint32(bA)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = iJ
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(bA)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cy
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gD
	Fn10157(m, b+2272, b+912, 236888, 3033240)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	gE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gF
	Fn10155(m, b+2256, b+896, 245536, 3033312, 1)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gH
	Fn10157(m, b+2240, b+880, 263688, 3033384)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gL
	Fn9881(m, b+2224, b+864, b+848)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gP = *(*int64)(unsafe.Add(a, uint32(l2)))
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gO
	Fn9876(m, b+2016, b+832, b+816, b+800, b+784)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gV
	Fn10015(m, b+768)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	A = base.I32_trunc_sat_f64_u(iE)
	goto bb
I:
	ge = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gf
	Fn9162(m, b+4480, b+1104, 245536, 3033456)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto bd
bf:
	cu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cu
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gl
	cv = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cu
	Fn9558(m, b+1984, b+1056, b+1040)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto bg
bh:
	C = base.I32_trunc_sat_f64_u(iH)
	goto bi
J:
	gv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gw
	Fn9162(m, b+4480, b+992, 264992, 3033600)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	bz = b + 4480
	aD = gx
	goto bk
aS:
	E = base.I32_trunc_sat_f64_u(iK)
	goto aT
E:
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = g1
	Fn9162(m, b+4480, b+752, 245184, 3033672)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto aV
aW:
	if cB == 0 {
		goto c
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = g5
	ee = Fn10003(m, b+688)
	a = m.M
	if ee == 0 {
		goto c
	}
	goto aX
F:
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = g7
	bF = 0
	iM = *(*float64)(unsafe.Add(a, uint32(l2)))
	g8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if g8 == 7 {
		goto bl
	}
	G = bF
bm:
	if G == 0 {
		H = bF
		goto bn
	}
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(c+G)+6)))
	H = ef
bn:
	if H == 0 {
		goto K
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[36])))
	if int32(uint32(aq)>>16) != H {
		goto K
	}
	eg = *(*int32)(unsafe.Add(a, uint32(c+G)+12))
	bG = c + eg
	bH = aq & 65535
	bI = bH << 3
	g9 = int64(*(*uint8)(unsafe.Add(a, uint32(bG+bH+bI&524224))))
	bJ = bG + bI + aq&65528 + 8
	aG = g9
bo:
	iN = *(*float64)(unsafe.Add(a, uint32(bJ)))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = iN
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aG
	cC = 4688302050235121664
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cC
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = X
	cD = 4688302737429889024
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aG
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hf
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = he
	Fn9876(m, b+1904, b+656, b+640, b+624, b+608)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hh
	ej = Fn10129(m, b+592, 265392, 3)
	a = m.M
	if ej == 0 {
		goto bp
	}
	bK = 0
	iO = *(*float64)(unsafe.Add(a, uint32(l2)))
	hi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hi == 7 {
		goto bq
	}
	I = bK
br:
	if I == 0 {
		J = bK
		goto bs
	}
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(c+I)+6)))
	J = ek
bs:
	if J == 0 {
		goto L
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[37])))
	if int32(uint32(ar)>>16) != J {
		goto L
	}
	el = *(*int32)(unsafe.Add(a, uint32(c+I)+12))
	bL = c + el
	bM = ar & 65535
	bN = bM << 3
	hj = int64(*(*uint8)(unsafe.Add(a, uint32(bL+bM+bN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = hj
	iP = *(*float64)(unsafe.Add(a, uint32(bL+bN+ar&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = iP
bt:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cE
	hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = hm
	if base.I32_wrap_i64(cE) == 0 {
		goto bu
	}
	cF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cF
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ho
	cG = 4683347788279316480
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cF
	Fn9303(m, b+2224, b+560, b+544, 1558171334)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if hp != 1 {
		goto bv
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 1
	iQ = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_add(iQ, float64(2))
bw:
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hv
	Fn9166(m, b+4480, b+496, 125312, b+480, 3034176, 1)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	hw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = hx
	bO = 0
	iR = *(*float64)(unsafe.Add(a, uint32(l2)))
	hy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hy == 7 {
		goto bx
	}
	K = bO
by:
	if K == 0 {
		L = bO
		goto bz
	}
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(c+K)+6)))
	L = eq
bz:
	if L == 0 {
		goto M
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+L<<2&28)+uint32(_consts[38])))
	if int32(uint32(as)>>16) != L {
		goto M
	}
	er = *(*int32)(unsafe.Add(a, uint32(c+K)+12))
	bP = c + er
	bQ = as & 65535
	bR = bQ << 3
	hz = int64(*(*uint8)(unsafe.Add(a, uint32(bP+bQ+bR&524224))))
	bS = bP + bR + as&65528 + 8
	aH = hz
bA:
	iS = *(*float64)(unsafe.Add(a, uint32(bS)))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = iS
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aH
	cJ = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cJ
	cK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aH
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hF
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hE
	Fn9870(m, b+4480, b+448, b+432, b+416)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto b
aY:
	if base.I32_wrap_i64(g) != 1 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(e) != 93 {
		goto ar
	}
	goto F
bl:
	G = base.I32_trunc_sat_f64_u(iM)
	goto bm
K:
	ha = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hb
	Fn9162(m, b+4480, b+672, 244760, 3033744)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	bJ = b + 4480
	aG = hc
	goto bo
bu:
	Fn10017(m, 42, 96824)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	hG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hH
	Fn10155(m, b+2320, b+400, 245448, 3033816, 1)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	bT = c + l1
	iT = *(*float64)(unsafe.Add(a, uint32(bT)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = iT
	cL = int64(*(*uint8)(unsafe.Add(a, uint32(bT)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cL
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hI
	Fn10157(m, b+2272, b+384, 237296, 3033888)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hK
	Fn10155(m, b+2256, b+368, 245536, 3033960, 1)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hM
	Fn10157(m, b+2240, b+352, 263688, 3034032)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hQ
	Fn9881(m, b+2224, b+336, b+320)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hU = *(*int64)(unsafe.Add(a, uint32(l2)))
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hY
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hT
	Fn9876(m, b+1856, b+304, b+288, b+272, b+256)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h0
	Fn10015(m, b+240)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	I = base.I32_trunc_sat_f64_u(iO)
	goto br
L:
	hk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hl
	Fn9162(m, b+4480, b+576, 245536, 3034104)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto bt
bv:
	cH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cH
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hr
	cI = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cH
	Fn9558(m, b+1824, b+528, b+512)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto bw
bx:
	K = base.I32_trunc_sat_f64_u(iR)
	goto by
M:
	hA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hB
	Fn9162(m, b+4480, b+464, 264992, 3034248)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	hC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	bS = b + 4480
	aH = hC
	goto bA
aF:
	N = base.I32_trunc_sat_f64_u(iU)
	goto aG
z:
	h3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h4
	Fn9162(m, b+4480, b+224, 265416, 3034392)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	goto aI
l:
	c2 = float64(45)
	goto aL
aJ:
	if base.I32_wrap_i64(U) != 1 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(ac) == 124 {
		goto aK
	}
	goto l
at:
	P = base.I32_trunc_sat_f64_u(iW)
	goto au
w:
	ic = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = id
	Fn9162(m, b+4480, b+144, 265416, 3034320)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	goto x
	goto x
}
func Fn4829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var bQ, a, bR, bS, bT, bU, I, z, d, f, bV, bW, J, n, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, K, L, g, N, A, b7, b8, b9 int32
	var O, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var P, Q, cp, cq, cr, cs, ct, cu, cv, o, p, R, cw, cx, cy, cz int32
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, q, r, S int32
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, s, t, T, cX, cY, cZ int32
	var c0, c1, u, c2, c3, c4, c5, c6, U, h, V, B, c7, c8, c9, W int32
	var da, db, dc, dd, de, df, dg, dh, X, Y, di, dj, Z, aa, dk, dl int32
	var dm, dn, do, dp, dq, v, w, ab, dr, ds, dt int32
	var c, du, dv, k, ac, ad, dw, dx, ae, dy, dz, dA, dB, dC, dD, dE int64
	var dF, C, dG, dH, dI, dJ, dK, D, dL, dM, dN, af, dO, dP, dQ, dR int64
	var dS, dT, i, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int64
	var d7, d8, d9, ea, ag, ah, eb, ai, ec, ed, ee, ef, eg, eh, ei, aj int64
	var ak, ej, ek, al, el, em, am, en, eo, ep, eq, er, es, an, ao, ap int64
	var aq, et, eu, ar, as, at, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE int64
	var eF, E, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT int64
	var eU, eV, eW, au, av, F, G, eX, eY, eZ, e0, e1, e2, e3, e4, aw int64
	var e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk int64
	var fl, fm, fn, ax, ay, az, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx int64
	var fy, fz, fA, fB, fC, fD, fE, fF, fG, aA, aB, fH, fI, aC, fJ, fK int64
	var aD, fL, fM, aE, fN, fO, aF, aG, fP, fQ, aH, fR, fS, aI, aJ, aK int64
	var aL, aM, aN, fT, fU, fV, fW, fX, fY, fZ, f0, aO, f1, f2, f3, f4 int64
	var f5, aP, f6, f7, f8, f9, aQ, aR, ga, gb, aS, gc, gd, ge, gf, aT int64
	var aU, aV, aW, aX, aY, gg, gh, aZ, a0, gi, gj, gk, gl, gm, gn, a1 int64
	var a2, gp, gq, gr, gs, gt, gu, a3, gv, gw, gx, gy, gz, gA, gB, a4 int64
	var a5, gC, gD, a6, gE, gF, a7, gG, gH, gI, gJ, gK, gL, gM, gN, gO int64
	var gP, gQ, gR, j, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3 int64
	var g4, g5, g6, g7, g8, g9, a8, a9, ha, ba, hb, hc, hd, he, hf, hg int64
	var hh, hi, hj, hk, hl, bb, bc, bd, be, hm, hn, bf, ho, hp, hq, x int64
	var bg, hr, hs, ht, hu, hv, hw, hx, bh, hy, hz, hA, y, bi, hB, hC int64
	var hD, hE, hF, hG, hH, hI, hJ, H, hK, hL, hM, bj, bk, bl, bm, bn int64
	var bo, hN, hO, hP, hQ, hR, hS, hT, hU, bp, hV, hW, hX, hY, hZ, h0 int64
	var h1, h2, h3, h4, h5 int64
	var bq, br, bs, bt, h6, l, h7, bu, bv, bw, bx, by, bz, h8, bA, bB float64
	var bC, bD, bE, bF, bG, bH, h9, bI, bJ, bK, bL, e, ia, ib, ic, id float64
	var ie, bM, bN, bO, bP float64
	_ = c2
	bQ = m.G0
	a = bQ - 4960
	m.G0 = a
	if 33030144 <= uint32(a+2912) {
		goto m
	}
	bR = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(bR-(a+2912)) < 131073 {
		goto m
	}
	Fn8678(m, a+2912)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
m:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = c
	bT = *(*int32)(unsafe.Add(b, uint32(l4)+8))
	if bT != 0 {
		goto F
	}
	*(*int64)(unsafe.Add(b, uint32(l4)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(l4))) = 0
F:
	bU = *(*int32)(unsafe.Add(b, uint32(l5)+8))
	if bU != 0 {
		goto G
	}
	*(*int64)(unsafe.Add(b, uint32(l5)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(l5))) = 0
G:
	I = 0
	z = Fn10106(m, I, 2)
	b = m.M
	du = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = dv
	Fn10109(m, z, I, a+2192)
	b = m.M
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	f = z + d
	*(*int32)(unsafe.Add(b, uint32(f))) = 1
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+2896)) = base.F64_convert_i32_u(z)
	ac = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = k
	Fn9311(m, a+2880, a+2176, a+2160)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(b, uint32(f)))
	if bW == 0 {
		goto H
	}
	J = d + l1
	n = int32(*(*uint8)(unsafe.Add(b, _consts[39])))
I:
	bX = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if bX == 0 {
		goto J
	}
	ad = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = ad
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = dx
	ae = 4686547367116144640
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = ad
	Fn9303(m, a+2832, a+2144, a+2128, 1019114153)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = dB
	Fn9881(m, a+2848, a+2112, a+2096)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
K:
	C = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = C
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = dG
	if 1 < uint64(C+-1) {
		goto L
	}
	bq = *(*float64)(unsafe.Add(b, uint32(a)+2848))
	br = float64(0)
	if base.F64_gt(bq, br)|base.F64_lt(bq, br) == 1 {
		goto n
	}
b:
	ds = *(*int32)(unsafe.Add(b, uint32(f)))
	if ds != 0 {
		goto I
	}
H:
	dt = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if dt == 0 {
		goto M
	}
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = h0
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = h1
	h2 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = h2
	h3 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = h3
	Fn10004(m, l0, a+16, a)
	b = m.M
N:
	m.G0 = a + 4960
	return
a:
	return
J:
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = dD
	Fn8737(m, a+2576, a+2080)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = dF
	goto K
n:
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = dK
	Fn10157(m, a+2576, a+2048, 214592, 4157664)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = D
	dL = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = dL
	if 1 < uint64(D+-1) {
		goto O
	}
	bs = *(*float64)(unsafe.Add(b, uint32(a)+2848))
	bt = float64(0)
	if base.F64_gt(bs, bt)|base.F64_lt(bs, bt) == 1 {
		goto o
	}
	goto b
L:
	if C == 0 {
		goto b
	}
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = dI
	b1 = Fn10003(m, a+2064)
	b = m.M
	if b1 == 0 {
		goto b
	}
	goto n
o:
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2848)) = base.F64_convert_i32_u(l1)
	af = int64(*(*uint8)(unsafe.Add(b, uint32(J)+160)))
	h6 = *(*float64)(unsafe.Add(b, uint32(J)+152))
	*(*float64)(unsafe.Add(b, uint32(a)+2832)) = h6
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = af
	dO = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = dO
	Fn10157(m, a+2800, a+2016, 212688, 4157736)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = dQ
	Fn10157(m, a+2784, a+2000, 214592, 4157808)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = dS
	Fn10157(m, a+2768, a+1984, 97528, 4157880)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(a)+2808))
	if K != 72 {
		goto P
	}
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	if dT != 1 {
		goto e
	}
	l = *(*float64)(unsafe.Add(b, uint32(a)+2768))
	if base.F64_gt(l, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto p
	}
	g = base.I32_trunc_sat_f64_u(l)
Q:
	if 2147483646 < uint32(g) {
		goto q
	}
	if base.F64_ne(l, base.F64_convert_i32_u(g)) != 0 {
		goto q
	}
	h7 = *(*float64)(unsafe.Add(b, uint32(a)+2800))
	N = base.I32_trunc_sat_f64_u(h7)
	A = d + N
	b7 = *(*int32)(unsafe.Add(b, uint32(A)))
	if uint32(b7) <= uint32(g) {
		goto f
	}
	b8 = *(*int32)(unsafe.Add(b, uint32(A)+8))
	if uint32(b8) <= uint32(g) {
		goto f
	}
	b9 = *(*int32)(unsafe.Add(b, uint32(A)+4))
	i = *(*int64)(unsafe.Add(b, uint32(d+b9+g<<3)))
	if i == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(i) {
		goto R
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = i
g:
	ah = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = ah
	eb = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = eb
	if base.I32_wrap_i64(ah) != 0 {
		goto S
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2560)) = base.F64_convert_i32_u(N)
	ai = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = ai
	ec = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = ec
	Fn9424(m, a+2736, a+1872, g)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
S:
	ed = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = ee
h:
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = ei
	Fn10157(m, a+2576, a+1856, 104176, 4157952)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = aj
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = ek
	Fn9881(m, a+2544, a+1840, a+1824)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	if 1 < uint64(al+-1) {
		goto T
	}
	bu = *(*float64)(unsafe.Add(b, uint32(a)+2544))
	bv = float64(0)
	if base.F64_gt(bu, bv)|base.F64_lt(bu, bv) == 1 {
		goto r
	}
s:
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = fG
	Fn10157(m, a+2576, a+1232, 101464, 4158528)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = aA
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = fI
	Fn9881(m, a+2512, a+1216, a+1200)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	if 1 < uint64(aC+-1) {
		goto U
	}
	bA = *(*float64)(unsafe.Add(b, uint32(a)+2512))
	bB = float64(0)
	if base.F64_gt(bA, bB)|base.F64_lt(bA, bB) == 1 {
		goto t
	}
u:
	aP = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	if 1 < uint64(aP+-1) {
		goto V
	}
	bE = *(*float64)(unsafe.Add(b, uint32(l5)))
	bF = float64(0)
	if base.F64_gt(bE, bF)|base.F64_lt(bE, bF) == 1 {
		goto v
	}
d:
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	if 1 < uint64(a7+-1) {
		goto W
	}
	bK = *(*float64)(unsafe.Add(b, uint32(a)+2816))
	bL = float64(0)
	if base.F64_gt(bK, bL)|base.F64_lt(bK, bL) != 1 {
		goto b
	}
X:
	u = *(*int32)(unsafe.Add(b, uint32(a)+2824))
	e = float64(0)
Y:
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2848)) = e
	c2 = base.B2i32(u != 72)
	if u != 72 {
		goto Z
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = 1
	ia = *(*float64)(unsafe.Add(b, uint32(a)+2816))
	c3 = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(ia))))
	*(*float64)(unsafe.Add(b, uint32(a)+2832)) = base.F64_convert_i32_u(c3)
aa:
	gM = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	if gM != 1 {
		goto w
	}
	gN = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	if gN != 1 {
		goto w
	}
	ib = *(*float64)(unsafe.Add(b, uint32(a)+2848))
	ic = *(*float64)(unsafe.Add(b, uint32(a)+2832))
	if base.F64_lt(ib, ic) == 0 {
		goto b
	}
ab:
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2800)) = e
	if u != 72 {
		goto ac
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto x
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto x
	}
	h = base.I32_trunc_sat_f64_u(e)
ad:
	if 2147483646 < uint32(h) {
		goto y
	}
	if base.F64_ne(e, base.F64_convert_i32_u(h)) != 0 {
		goto y
	}
	id = *(*float64)(unsafe.Add(b, uint32(a)+2816))
	V = base.I32_trunc_sat_f64_u(id)
	B = d + V
	c7 = *(*int32)(unsafe.Add(b, uint32(B)))
	if uint32(c7) <= uint32(h) {
		goto i
	}
	c8 = *(*int32)(unsafe.Add(b, uint32(B)+8))
	if uint32(c8) <= uint32(h) {
		goto i
	}
	c9 = *(*int32)(unsafe.Add(b, uint32(B)+4))
	j = *(*int64)(unsafe.Add(b, uint32(d+c9+h<<3)))
	if j == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(j) {
		goto ae
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = j
j:
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = a9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = ha
	if base.I32_wrap_i64(a9) != 0 {
		goto af
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2352)) = base.F64_convert_i32_u(V)
	ba = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ba
	hb = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = hb
	Fn9424(m, a+2576, a+464, h)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	hc = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = hd
af:
	he = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = he
	hf = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = hf
k:
	hg = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = hg
	hh = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = hh
	hi = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = hi
	hj = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = hj
	Fn9900(m, a+2656, a+448, a+432)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = hk
	hl = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = hl
	Fn8719(m, a+2576, a+416)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	ie = *(*float64)(unsafe.Add(b, uint32(a)+2576))
	if base.F64_eq(ie, float64(0)) != 0 {
		goto ag
	}
	dg = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if dg == 0 {
		goto ah
	}
	bb = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = bc
	bd = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = bd
	be = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = be
	Fn9303(m, a+2576, a+240, a+224, -378767545)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	hm = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = hm
	hn = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = hn
	X = 0
	Y = Fn10106(m, X, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+Y))) = X
	bM = base.F64_convert_i32_u(Y)
	*(*float64)(unsafe.Add(b, uint32(a)+2320)) = bM
	bf = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bf
	ho = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ho
	hp = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = hp
	hq = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = hq
	Fn9212(m, a+2576, a+208, a+192)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2288)) = bM
	x = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = x
	bg = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bg
	hr = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = hr
	hs = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = hs
	ht = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ht
	hu = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = hv
	Fn9894(m, a+2576, a+176, a+160, a+144, a+128)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	hw = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = hw
	hx = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = hx
c:
	e = base.F64_add(e, float64(1))
	goto Y
O:
	if D == 0 {
		goto b
	}
	dM = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = dN
	b3 = Fn10003(m, a+2032)
	b = m.M
	if b3 == 0 {
		goto b
	}
	goto o
f:
	ag = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = ag
	goto g
e:
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = d8
	Fn9878(m, a+2576, a+1936, a+1920)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = ea
	goto h
P:
	if K&-129 != 67 {
		goto e
	}
	dY = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	if dY != 1 {
		goto e
	}
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = d2
	Fn9060(m, a+2576, a+1968, a+1952)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = d4
	goto h
p:
	if base.F64_gt(l, float64(0)) != 0 {
		goto ai
	}
	L = 0
aj:
	g = L
	goto Q
ai:
	L = -1
	goto aj
q:
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = dX
	Fn9878(m, a+2752, a+1904, a+1888)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto h
R:
	if i&4398046511104 != 0 {
		O = a + 2576
		*(*int64)(unsafe.Add(b, uint32(O)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2576)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto g
r:
	am = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	if 1 < uint64(am+-1) {
		goto ak
	}
	bw = *(*float64)(unsafe.Add(b, uint32(l4)))
	bx = float64(0)
	if base.F64_gt(bw, bx)|base.F64_lt(bw, bx) == 1 {
		goto z
	}
A:
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = fn
	Fn10157(m, a+2576, a+1360, 214592, 4158384)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = ax
	Fn10157(m, a+2576, a+1344, 368, 4158456)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = az
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = fo
	if base.I32_wrap_i64(az) != 1 {
		goto al
	}
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = fu
	Fn9292(m, a+2576, a+1280, a+1264, a+1248)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = fw
	goto b
T:
	if al == 0 {
		goto s
	}
	el = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = em
	cg = Fn10003(m, a+1808)
	b = m.M
	if cg == 0 {
		goto s
	}
	goto r
z:
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = es
	Fn10157(m, a+2576, a+1776, 214592, 4158024)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = an
	Fn10157(m, a+2576, a+1760, 368, 4158096)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = ap
	et = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = eu
	Fn10157(m, a+2576, a+1744, 214592, 4158168)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = ar
	Fn10157(m, a+2576, a+1728, 368, 4158240)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = at
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = ev
	if base.I32_wrap_i64(at) != 1 {
		goto am
	}
	ew = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = ez
	Fn9290(m, a+2720, a+1680, a+1664)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
an:
	E = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = E
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = eG
	if 1 < uint64(E+-1) {
		goto ao
	}
	by = *(*float64)(unsafe.Add(b, uint32(a)+2720))
	bz = float64(0)
	if base.F64_gt(by, bz)|base.F64_lt(by, bz) != 1 {
		goto l
	}
B:
	cp = *(*int32)(unsafe.Add(b, uint32(a)+2776))
	if cp != 1 {
		goto ap
	}
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = eO
	Fn9292(m, a+2688, a+1584, a+1568, a+1552)
	b = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
aq:
	cs = *(*int32)(unsafe.Add(b, uint32(a)+2696))
	if cs != 72 {
		goto ar
	}
	h8 = *(*float64)(unsafe.Add(b, uint32(a)+2688))
	ct = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(h8))+12))
	if ct == 0 {
		goto as
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = au
	Fn10157(m, a+2576, a+1472, 111680, 4158312)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = F
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = e0
	Fn9870(m, a+2576, a+1456, a+1440, a+1424)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = e2
at:
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = fb
	goto b
ak:
	if am == 0 {
		goto A
	}
	en = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = eo
	ch = Fn10003(m, a+1792)
	b = m.M
	if ch == 0 {
		goto A
	}
	goto z
am:
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = eD
	Fn9290(m, a+2576, a+1712, a+1696)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = eF
	goto an
l:
	P = 0
	Q = Fn10106(m, P, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+Q))) = P
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+2704)) = base.F64_convert_i32_u(Q)
	goto B
ao:
	if E == 0 {
		goto l
	}
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = eI
	co = Fn10003(m, a+1648)
	b = m.M
	if co != 0 {
		goto B
	}
	goto l
ap:
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = eU
	Fn9292(m, a+2576, a+1632, a+1616, a+1600)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = eW
	goto aq
ar:
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = fd
	Fn10157(m, a+2640, a+1536, 111680, 6235080)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = fj
	Fn9870(m, a+2576, a+1520, a+1504, a+1488)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = fl
	goto b
as:
	o = Fn10049(m, n, 72)
	b = m.M
	p = d + o
	*(*int64)(unsafe.Add(b, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(p)+4)) = o + 16
	R = 0
	*(*int32)(unsafe.Add(b, uint32(p))) = R
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = e4
	Fn10109(m, o, R, a+1408)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(p))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2528)) = base.F64_convert_i32_u(o)
	aw = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = aw
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = e7
	Fn9301(m, a+2576, a+1392, a+1376)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = e9
	goto at
al:
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = fC
	Fn9292(m, a+2576, a+1328, a+1312, a+1296)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = fE
	goto b
t:
	aD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = aD
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = fM
	aE = 4684283197796646912
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = aD
	Fn9900(m, a+2672, a+1168, a+1152)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = fO
	Fn10157(m, a+2576, a+1136, 99656, 4158600)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = aF
	fP = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = fQ
	Fn9881(m, a+2480, a+1120, a+1104)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	if 1 < uint64(aH+-1) {
		goto au
	}
	bC = *(*float64)(unsafe.Add(b, uint32(a)+2480))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) != 1 {
		goto b
	}
av:
	cK = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if cK == 0 {
		goto aw
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = aJ
	aK = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = aK
	aL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = aL
	Fn9303(m, a+2576, a+1072, a+1056, -378767545)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = aM
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = fW
	Fn9870(m, a+2576, a+1040, a+1024, a+1008)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = fY
	goto b
U:
	if aC == 0 {
		goto u
	}
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = fK
	cF = Fn10003(m, a+1184)
	b = m.M
	if cF == 0 {
		goto u
	}
	goto t
au:
	if aH == 0 {
		goto b
	}
	fR = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = fS
	cJ = Fn10003(m, a+1088)
	b = m.M
	if cJ == 0 {
		goto b
	}
	goto av
aw:
	q = Fn10049(m, n, 72)
	b = m.M
	r = d + q
	*(*int64)(unsafe.Add(b, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(r)+4)) = q + 16
	S = 0
	*(*int32)(unsafe.Add(b, uint32(r))) = S
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = f0
	Fn10109(m, q, S, a+992)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(r))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = base.F64_convert_i32_u(q)
	aO = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = aO
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = f3
	Fn9301(m, a+2576, a+976, a+960)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = f5
	goto b
v:
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = f9
	Fn10157(m, a+2576, a+928, 103928, 4158672)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = aQ
	ga = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = gb
	Fn9881(m, a+2432, a+912, a+896)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	if 1 < uint64(aS+-1) {
		goto ax
	}
	bG = *(*float64)(unsafe.Add(b, uint32(a)+2432))
	bH = float64(0)
	if base.F64_gt(bG, bH)|base.F64_lt(bG, bH) == 1 {
		goto C
	}
D:
	gA = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = gB
	Fn10157(m, a+2576, a+688, 103960, 4158816)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = a4
	gC = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = gD
	Fn9881(m, a+2368, a+672, a+656)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	if 1 < uint64(a6+-1) {
		goto ay
	}
	bI = *(*float64)(unsafe.Add(b, uint32(a)+2368))
	bJ = float64(0)
	if base.F64_gt(bI, bJ)|base.F64_lt(bI, bJ) == 1 {
		goto b
	}
	goto d
V:
	if aP == 0 {
		goto d
	}
	f6 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = f7
	cO = Fn10003(m, a+944)
	b = m.M
	if cO == 0 {
		goto d
	}
	goto v
C:
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = gf
	h9 = *(*float64)(unsafe.Add(b, uint32(a)+2832))
	cS = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(h9))+12))
	if cS == 0 {
		goto az
	}
	aT = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = aT
	Fn10157(m, a+2576, a+864, 111680, 4158744)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = aV
	aX = 4682414852663148544
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = aX
	aY = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = aY
	gg = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = gh
	Fn9900(m, a+2576, a+848, a+832)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = a0
	gi = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = gl
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aZ
	Fn9870(m, a+2576, a+816, a+800, a+784)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = gn
	goto b
ax:
	if aS == 0 {
		goto D
	}
	gc = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = gd
	cR = Fn10003(m, a+880)
	b = m.M
	if cR == 0 {
		goto D
	}
	goto C
az:
	a1 = 4682414852663148544
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = a1
	a2 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = a2
	gp = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = gq
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = a2
	Fn9900(m, a+2576, a+768, a+752)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	gr = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = gs
	s = Fn10049(m, n, 72)
	b = m.M
	t = d + s
	*(*int64)(unsafe.Add(b, uint32(t)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(t)+4)) = s + 16
	T = 0
	*(*int32)(unsafe.Add(b, uint32(t))) = T
	gt = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = gu
	Fn10109(m, s, T, a+736)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(t))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2384)) = base.F64_convert_i32_u(s)
	a3 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = a3
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = gx
	Fn9301(m, a+2576, a+720, a+704)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = gz
	goto b
ay:
	if a6 == 0 {
		goto d
	}
	gE = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = gF
	c0 = Fn10003(m, a+640)
	b = m.M
	if c0 != 0 {
		goto b
	}
	goto d
W:
	if a7 == 0 {
		goto b
	}
	gG = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = gH
	c1 = Fn10003(m, a+624)
	b = m.M
	if c1 == 0 {
		goto b
	}
	goto X
Z:
	gI = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = gJ
	Fn9872(m, a+2576, a+608)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = gL
	goto aa
w:
	gO = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = gR
	c5 = Fn10149(m, a+592, a+576)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if c5 != -1 {
		goto b
	}
	goto ab
i:
	a8 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = a8
	goto j
ac:
	if u&-129 != 67 {
		goto aA
	}
	gY = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = g1
	Fn9060(m, a+2576, a+528, a+512)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = g3
	goto k
x:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aB
	}
	U = 0
aC:
	h = U
	goto ad
aB:
	U = -1
	goto aC
y:
	gS = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = gV
	Fn9878(m, a+2576, a+496, a+480)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	gW = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = gX
	goto k
ae:
	if j&4398046511104 != 0 {
		W = a + 2576
		*(*int64)(unsafe.Add(b, uint32(W)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(W))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2576)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto j
aA:
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = g7
	Fn9878(m, a+2576, a+560, a+544)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = g9
	goto k
ag:
	hI = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = hI
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = hJ
	Fn10157(m, a+2576, a+400, 214592, 4158888)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = H
	hK = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = hK
	if 1 < uint64(H+-1) {
		goto aD
	}
	bO = *(*float64)(unsafe.Add(b, uint32(a)+2800))
	bP = float64(0)
	if base.F64_gt(bO, bP)|base.F64_lt(bO, bP) == 1 {
		goto E
	}
	goto c
ah:
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = 4680794722279620608
	Z = 0
	aa = Fn10106(m, Z, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+aa))) = Z
	bN = base.F64_convert_i32_u(aa)
	*(*float64)(unsafe.Add(b, uint32(a)+2272)) = bN
	bh = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bh
	hy = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = hy
	hz = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = hA
	Fn9212(m, a+2576, a+112, a+96)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2240)) = bN
	y = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = y
	bi = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bi
	hB = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = hB
	hC = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = hC
	hD = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = hD
	hE = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = hF
	Fn9894(m, a+2576, a+80, a+64, a+48, a+32)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	hG = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = hG
	hH = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = hH
	goto c
E:
	do = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if do == 0 {
		goto aE
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = bk
	bl = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = bl
	bm = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bm
	Fn9303(m, a+2576, a+368, a+352, -378767545)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bn
	hN = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = hN
	hO = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = hO
	hP = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = hP
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = hQ
	Fn9870(m, a+2576, a+336, a+320, a+304)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = hR
	hS = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = hS
	goto c
aD:
	if H == 0 {
		goto c
	}
	hL = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = hM
	dn = Fn10003(m, a+384)
	b = m.M
	if dn == 0 {
		goto c
	}
	goto E
aE:
	v = Fn10049(m, n, 72)
	b = m.M
	w = d + v
	*(*int64)(unsafe.Add(b, uint32(w)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(w)+4)) = v + 16
	ab = 0
	*(*int32)(unsafe.Add(b, uint32(w))) = ab
	hT = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = hT
	hU = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = hU
	Fn10109(m, v, ab, a+288)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(w))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2208)) = base.F64_convert_i32_u(v)
	bp = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bp
	hV = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = hV
	hW = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = hX
	Fn9301(m, a+2576, a+272, a+256)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	hY = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = hY
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = hZ
	goto c
M:
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = h4
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(l0))) = h5
	goto N
}
func Fn5236(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bp, b, bq, br, bs, f, d, bt, bu, c, A, bv, bw, bx, by, B int32
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck int32
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk int32
	var e, C, D, g, dl, dm, dn, E, F, do, dp, dq, h, G, dr, ds int64
	var H, I, dt, du, dv, i, J, dw, dx, K, L, dy, dz, dA, j, N int64
	var dB, dC, O, P, dD, dE, dF, k, Q, dG, dH, R, S, dI, dJ, dK int64
	var l, T, dL, dM, U, V, dN, dO, dP, n, W, dQ, dR, X, Y, dS int64
	var dT, dU, o, Z, dV, dW, aa, ab, dX, dY, dZ, p, ac, d0, d1, ad int64
	var ae, d2, d3, d4, q, af, d5, d6, ag, ah, d7, d8, d9, r, ai, ea int64
	var eb, aj, ak, ec, ed, ee, s, al, ef, eg, am, an, ao, t, eh, ap int64
	var ei, ej, aq, ar, ek, el, em, u, as, en, eo, at, au, ep, eq, er int64
	var v, av, es, et, aw, ax, ay, w, eu, az, ev, ew, aA, aB, aC, x int64
	var ex, aD, ey, ez, aE, aF, aG, y, eA, aH, eB, eC, aI, aJ, aK, z int64
	var eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS int64
	var eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8 int64
	var e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo int64
	var fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE int64
	var fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU int64
	var fV, fW, fX, aL, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9 int64
	var ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq int64
	var gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG int64
	var gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW int64
	var gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, aM int64
	var hc, hd, he, aN int64
	var aO, aP, aQ, hf, aR, aS, hg, aT, aU, hh, aV, aW, hi, aX, aY, hj float64
	var aZ, a0, hk, a1, a2, hl, a3, a4, hm, a5, a6, hn, a7, a8, ho, a9 float64
	var ba, hp, bb, bc, hq, bd, be, hr, bf, bg, hs, bh, bi, ht, bj, bk float64
	var hu, bl, bm, hv, bn, bo, hw, hx, hy float64
	bp = m.G0
	b = bp - 4112
	m.G0 = b
	if 33030144 <= uint32(b+2064) {
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bq-(b+2064)) < 131073 {
		goto g
	}
	Fn8678(m, b+2064)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
g:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = e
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
	bs = 0
	f = *(*int32)(unsafe.Add(a, _consts[15]))
	d = Fn10114(m, bs, 20)
	a = m.M
	bt = Fn10113(m, f+5112, d)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, _consts[1]))
	c = d + bu
	A = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+224)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+216)) = base.F64_convert_i32_u(bt)
	Fn10056(m, d)
	a = m.M
	bv = Fn10113(m, f+5113, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+240)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+232)) = base.F64_convert_i32_u(bv)
	Fn10056(m, d)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, _consts[40]))
	if bw != 0 {
		aO = float64(87888)
		goto M
	}
	bx = Fn9378(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aO = base.F64_convert_i32_u(bx)
M:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = aO
	C = 4681374714663272448
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = D
	B = Fn10129(m, b+1472, 96600, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_s(B)
	if B == 0 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = 4681280706419097600
N:
	g = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = g
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = dl
	if 1 < uint64(g+-1) {
		goto O
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	aQ = float64(0)
	if base.F64_gt(aP, aQ)|base.F64_lt(aP, aQ) == 1 {
		goto h
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = 4678493307003731968
P:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	h = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+192)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dq
	hf = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	*(*float64)(unsafe.Add(a, uint32(c)+184)) = hf
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = h
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto Q
	}
	Fn10056(m, d)
	a = m.M
Q:
	G = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	if 1 < uint64(G+-1) {
		goto R
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	aS = float64(0)
	if base.F64_gt(aR, aS)|base.F64_lt(aR, aS) == 1 {
		goto j
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = 4678493719320592384
S:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	i = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+208)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dv
	hg = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	*(*float64)(unsafe.Add(a, uint32(c)+200)) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = i
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto T
	}
	Fn10056(m, d)
	a = m.M
T:
	J = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	if 1 < uint64(J+-1) {
		goto U
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	aU = float64(0)
	if base.F64_gt(aT, aU)|base.F64_lt(aT, aU) == 1 {
		goto l
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = 4678493856759545856
V:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	j = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = dA
	hh = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = j
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto W
	}
	Fn10056(m, d)
	a = m.M
W:
	N = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	if 1 < uint64(N+-1) {
		goto X
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	aW = float64(0)
	if base.F64_gt(aV, aW)|base.F64_lt(aV, aW) == 1 {
		goto n
	}
o:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = 4678493994198499328
Y:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	k = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = dF
	hi = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = hi
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = k
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto Z
	}
	Fn10056(m, d)
	a = m.M
Z:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if 1 < uint64(Q+-1) {
		goto aa
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	aY = float64(0)
	if base.F64_gt(aX, aY)|base.F64_lt(aX, aY) == 1 {
		goto p
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = 4678494818832220160
ab:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	l = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = dK
	hj = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = l
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto ac
	}
	Fn10056(m, d)
	a = m.M
ac:
	T = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if 1 < uint64(T+-1) {
		goto ad
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	a0 = float64(0)
	if base.F64_gt(aZ, a0)|base.F64_lt(aZ, a0) == 1 {
		goto r
	}
s:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = 4678494131637452800
ae:
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	n = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+176)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dP
	hk = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	*(*float64)(unsafe.Add(a, uint32(c)+168)) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = n
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto af
	}
	Fn10056(m, d)
	a = m.M
af:
	W = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if 1 < uint64(W+-1) {
		goto ag
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	a2 = float64(0)
	if base.F64_gt(a1, a2)|base.F64_lt(a1, a2) == 1 {
		goto t
	}
u:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = 4678494269076406272
ah:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	o = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dU
	hl = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = hl
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = o
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto ai
	}
	Fn10056(m, d)
	a = m.M
ai:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if 1 < uint64(Z+-1) {
		goto aj
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	a4 = float64(0)
	if base.F64_gt(a3, a4)|base.F64_lt(a3, a4) == 1 {
		goto v
	}
w:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = 4678494406515359744
ak:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	p = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = dZ
	hm = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = hm
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = p
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto al
	}
	Fn10056(m, d)
	a = m.M
al:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if 1 < uint64(ac+-1) {
		goto am
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) == 1 {
		goto x
	}
y:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = 4678494406515359744
an:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	q = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = d4
	hn = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = hn
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = q
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto ao
	}
	Fn10056(m, d)
	a = m.M
ao:
	af = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if 1 < uint64(af+-1) {
		goto ap
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	a8 = float64(0)
	if base.F64_gt(a7, a8)|base.F64_lt(a7, a8) == 1 {
		goto z
	}
A:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = 4678494543954313216
aq:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	r = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = d9
	ho = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = r
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto ar
	}
	Fn10056(m, d)
	a = m.M
ar:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if 1 < uint64(ai+-1) {
		goto as
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	ba = float64(0)
	if base.F64_gt(a9, ba)|base.F64_lt(a9, ba) == 1 {
		goto B
	}
C:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = 4678494681393266688
at:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	s = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ee
	hp = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = hp
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = s
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto au
	}
	Fn10056(m, d)
	a = m.M
au:
	al = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if 1 < uint64(al+-1) {
		goto av
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	bc = float64(0)
	if base.F64_gt(bb, bc)|base.F64_lt(bb, bc) != 1 {
		goto b
	}
aw:
	an = 4693304140946735104
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = an
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ao
	Fn8806(m, b+1776, b+1088)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = t
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = eh
	hq = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	*(*uint8)(unsafe.Add(a, uint32(c)+256)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+248)) = hq
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto D
	}
	Fn10056(m, d)
	a = m.M
D:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if 1 < uint64(ap+-1) {
		goto ax
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	be = float64(0)
	if base.F64_gt(bd, be)|base.F64_lt(bd, be) == 1 {
		goto E
	}
F:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = 4678494956271173632
ay:
	em = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	u = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(u)
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = em
	hr = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = u
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto az
	}
	Fn10056(m, d)
	a = m.M
az:
	as = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if 1 < uint64(as+-1) {
		goto aA
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) == 1 {
		goto G
	}
H:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = 4678495093710127104
aB:
	er = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	v = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = er
	hs = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = v
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto aC
	}
	Fn10056(m, d)
	a = m.M
aC:
	av = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if 1 < uint64(av+-1) {
		goto aD
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	bi = float64(0)
	if base.F64_gt(bh, bi)|base.F64_lt(bh, bi) != 1 {
		goto c
	}
aE:
	ax = 4693304621983072256
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ax
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ay
	Fn8806(m, b+1776, b+992)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = w
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = eu
	ht = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	*(*uint8)(unsafe.Add(a, uint32(c)+320)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+312)) = ht
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto I
	}
	Fn10056(m, d)
	a = m.M
I:
	az = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if 1 < uint64(az+-1) {
		goto aF
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	bk = float64(0)
	if base.F64_gt(bj, bk)|base.F64_lt(bj, bk) != 1 {
		goto d
	}
aG:
	aB = 4693304759422025728
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aB
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aC
	Fn8806(m, b+1776, b+960)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = x
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ex
	hu = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(x)
	*(*float64)(unsafe.Add(a, uint32(c)+264)) = hu
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto J
	}
	Fn10056(m, d)
	a = m.M
J:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if 1 < uint64(aD+-1) {
		goto aH
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	bm = float64(0)
	if base.F64_gt(bl, bm)|base.F64_lt(bl, bm) != 1 {
		goto e
	}
aI:
	aF = 4693304965580455936
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aF
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aG
	Fn8806(m, b+1776, b+928)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = y
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = eA
	hv = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	*(*uint8)(unsafe.Add(a, uint32(c)+288)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(c)+280)) = hv
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto K
	}
	Fn10056(m, d)
	a = m.M
K:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if 1 < uint64(aH+-1) {
		goto aJ
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	bo = float64(0)
	if base.F64_gt(bn, bo)|base.F64_lt(bn, bo) != 1 {
		goto f
	}
aK:
	aJ = 4693305171738886144
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aJ
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aK
	Fn8806(m, b+1776, b+896)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = z
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = eD
	hw = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	*(*uint8)(unsafe.Add(a, uint32(c)+304)) = uint8(z)
	*(*float64)(unsafe.Add(a, uint32(c)+296)) = hw
	if uint32(base.I32_wrap_i64(z)) < 3 {
		goto L
	}
	Fn10056(m, d)
	a = m.M
L:
	ce = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ce == 0 {
		goto aL
	}
	eE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eH
	Fn9166(m, b+1776, b+880, 588840, b+864, 4522920, 1)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eN
	Fn9166(m, b+1776, b+848, 588856, b+832, 4522992, 1)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eT
	Fn9166(m, b+1776, b+816, 588880, b+800, 4523064, 1)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eZ
	Fn9166(m, b+1776, b+784, 588904, b+768, 4523136, 1)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e5
	Fn9166(m, b+1776, b+752, 588928, b+736, 4523208, 1)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fb
	Fn9166(m, b+1776, b+720, 588944, b+704, 4523280, 1)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fh
	Fn9166(m, b+1776, b+688, 433952, b+672, 4523352, 1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fn
	Fn9166(m, b+1776, b+656, 588960, b+640, 4523424, 1)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ft
	Fn9166(m, b+1776, b+624, 588968, b+608, 4523496, 1)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fz
	Fn9166(m, b+1776, b+592, 588976, b+576, 4523568, 1)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fF
	Fn9166(m, b+1776, b+560, 588992, b+544, 4523640, 1)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fL
	Fn9166(m, b+1776, b+528, 589008, b+512, 4523712, 1)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fR
	Fn9166(m, b+1776, b+496, 589024, b+480, 4523784, 1)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fT
	cs = Fn10113(m, f+5114, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(cs)
	ct = *(*int32)(unsafe.Add(a, uint32(b)+2040))
	if ct == 0 {
		goto aM
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fX
	Fn9166(m, b+1776, b+464, 589040, b+448, 4524072, 1)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aL
	hx = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = hx
	fY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aL
	Fn9166(m, b+2016, b+432, 589056, b+416, 4524144, 1)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = f2
	cw = Fn10113(m, f+5115, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(cw)
	cx = *(*int32)(unsafe.Add(a, uint32(b)+2040))
	if cx == 0 {
		goto aN
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f6
	Fn9166(m, b+1776, b+400, 589080, b+384, 4524216, 1)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = f8
	cz = Fn10113(m, f+5116, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(cz)
	cA = *(*int32)(unsafe.Add(a, uint32(b)+2040))
	if cA == 0 {
		goto aO
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gc
	Fn9166(m, b+1776, b+368, 589104, b+352, 4524288, 1)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ge
	cC = Fn10113(m, f+5117, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(cC)
	cD = *(*int32)(unsafe.Add(a, uint32(b)+2040))
	if cD == 0 {
		goto aP
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gi
	Fn9166(m, b+1776, b+336, 589128, b+320, 4524432, 1)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	gj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gk
	cF = Fn10113(m, f+5118, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(cF)
	cG = *(*int32)(unsafe.Add(a, uint32(b)+2040))
	if cG == 0 {
		goto aQ
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gp
	Fn9166(m, b+1776, b+304, 589144, b+288, 4524504, 1)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gr
	cI = Fn10113(m, f+5119, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(cI)
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+2040))
	if cJ == 0 {
		goto aR
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gv
	Fn9166(m, b+1776, b+272, 589160, b+256, 4524576, 1)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	gw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gx
	cL = Fn10113(m, f+5120, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(cL)
	cM = *(*int32)(unsafe.Add(a, uint32(b)+2040))
	if cM == 0 {
		goto aS
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gB
	Fn9166(m, b+1776, b+240, 589176, b+224, 4524648, 1)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gD
	cO = Fn10113(m, f+5121, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(cO)
	cP = *(*int32)(unsafe.Add(a, uint32(b)+2040))
	if cP == 0 {
		goto aT
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gH
	Fn9166(m, b+1776, b+208, 589192, b+192, 4524720, 1)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	gI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gJ
	cR = Fn10113(m, f+5122, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(cR)
	cS = *(*int32)(unsafe.Add(a, uint32(b)+2040))
	if cS == 0 {
		goto aU
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gN
	Fn9166(m, b+1776, b+176, 589208, b+160, 4524792, 1)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	gO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gP
	cU = Fn10113(m, f+5123, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(cU)
	cV = *(*int32)(unsafe.Add(a, uint32(b)+2040))
	if cV == 0 {
		goto aV
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gT
	Fn9166(m, b+1776, b+144, 589224, b+128, 4524864, 1)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	gU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gV
	cX = Fn10113(m, f+5124, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(cX)
	cY = *(*int32)(unsafe.Add(a, uint32(b)+2040))
	if cY == 0 {
		goto aW
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gZ
	Fn9166(m, b+1776, b+112, 589240, b+96, 4524936, 1)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = g1
	c0 = Fn10113(m, f+5125, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(c0)
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+2040))
	if c1 == 0 {
		goto aX
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g5
	Fn9166(m, b+1776, b+80, 589256, b+64, 4525008, 1)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = g7
	c3 = Fn10113(m, f+5126, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(c3)
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+2040))
	if c4 == 0 {
		goto aY
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hb
	Fn9166(m, b+1776, b+48, 589272, b+32, 4525728, 1)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(c)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aM
	hy = *(*float64)(unsafe.Add(a, uint32(c)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = hy
	hc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b))) = he
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	Fn9166(m, b+1776, b+16, 589296, b, 4525800, 1)
	a = m.M
	c6 = m.ExcPending
	if c6 == 0 {
		aN = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
		*(*int64)(unsafe.Add(a, uint32(l0))) = aN
		m.G0 = b + 4112
		return
	}
a:
	return
h:
	E = 4693301873204002816
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = F
	Fn8806(m, b+1776, b+1440)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = dp
	goto P
O:
	if g == 0 {
		goto i
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dn
	bz = Fn10003(m, b+1456)
	a = m.M
	if bz == 0 {
		goto i
	}
	goto h
j:
	H = 4693302079362433024
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = H
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = I
	Fn8806(m, b+1776, b+1408)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = du
	goto S
R:
	if G == 0 {
		goto k
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ds
	bB = Fn10003(m, b+1424)
	a = m.M
	if bB == 0 {
		goto k
	}
	goto j
l:
	K = 4693302216801386496
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = L
	Fn8806(m, b+1776, b+1376)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = dz
	goto V
U:
	if J == 0 {
		goto m
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dx
	bD = Fn10003(m, b+1392)
	a = m.M
	if bD == 0 {
		goto m
	}
	goto l
n:
	O = 4693302422959816704
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = O
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = P
	Fn8806(m, b+1776, b+1344)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = dE
	goto Y
X:
	if N == 0 {
		goto o
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dC
	bF = Fn10003(m, b+1360)
	a = m.M
	if bF == 0 {
		goto o
	}
	goto n
p:
	R = 4693302629118246912
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = R
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = S
	Fn8806(m, b+1776, b+1312)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = dJ
	goto ab
aa:
	if Q == 0 {
		goto q
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dH
	bH = Fn10003(m, b+1328)
	a = m.M
	if bH == 0 {
		goto q
	}
	goto p
r:
	U = 4693302835276677120
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = U
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = V
	Fn8806(m, b+1776, b+1280)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = dO
	goto ae
ad:
	if T == 0 {
		goto s
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dM
	bJ = Fn10003(m, b+1296)
	a = m.M
	if bJ == 0 {
		goto s
	}
	goto r
t:
	X = 4693303041435107328
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = Y
	Fn8806(m, b+1776, b+1248)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = dT
	goto ah
ag:
	if W == 0 {
		goto u
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dR
	bL = Fn10003(m, b+1264)
	a = m.M
	if bL == 0 {
		goto u
	}
	goto t
v:
	aa = 4693303247593537536
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aa
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ab
	Fn8806(m, b+1776, b+1216)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = dY
	goto ak
aj:
	if Z == 0 {
		goto w
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dW
	bN = Fn10003(m, b+1232)
	a = m.M
	if bN == 0 {
		goto w
	}
	goto v
x:
	ad = 4693303453751967744
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ae
	Fn8806(m, b+1776, b+1184)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = d3
	goto an
am:
	if ac == 0 {
		goto y
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = d1
	bP = Fn10003(m, b+1200)
	a = m.M
	if bP == 0 {
		goto y
	}
	goto x
z:
	ag = 4693303728629874688
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ag
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ah
	Fn8806(m, b+1776, b+1152)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = d8
	goto aq
ap:
	if af == 0 {
		goto A
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d6
	bR = Fn10003(m, b+1168)
	a = m.M
	if bR == 0 {
		goto A
	}
	goto z
B:
	aj = 4693303934788304896
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aj
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ak
	Fn8806(m, b+1776, b+1120)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ed
	goto at
as:
	if ai == 0 {
		goto C
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eb
	bT = Fn10003(m, b+1136)
	a = m.M
	if bT == 0 {
		goto C
	}
	goto B
b:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 1
	am = 4678495643465940992
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = am
	bW = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+256)) = uint8(bW)
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = am
	goto D
av:
	if al == 0 {
		goto b
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eg
	bV = Fn10003(m, b+1104)
	a = m.M
	if bV != 0 {
		goto aw
	}
	goto b
E:
	aq = 4693304347105165312
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aq
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ar
	Fn8806(m, b+1776, b+1056)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = el
	goto ay
ax:
	if ap == 0 {
		goto F
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ej
	bY = Fn10003(m, b+1072)
	a = m.M
	if bY == 0 {
		goto F
	}
	goto E
G:
	at = 4693304484544118784
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = at
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = au
	Fn8806(m, b+1776, b+1024)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = eq
	goto aB
aA:
	if as == 0 {
		goto H
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eo
	b0 = Fn10003(m, b+1040)
	a = m.M
	if b0 == 0 {
		goto H
	}
	goto G
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 1
	aw = 4678495780904894464
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aw
	b3 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+320)) = uint8(b3)
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = aw
	goto I
aD:
	if av == 0 {
		goto c
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = et
	b2 = Fn10003(m, b+1008)
	a = m.M
	if b2 != 0 {
		goto aE
	}
	goto c
d:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 1
	aA = 4678495231149080576
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aA
	b6 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(b6)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = aA
	goto J
aF:
	if az == 0 {
		goto d
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ew
	b5 = Fn10003(m, b+976)
	a = m.M
	if b5 != 0 {
		goto aG
	}
	goto d
e:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 1
	aE = 4678495368588034048
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aE
	b9 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+288)) = uint8(b9)
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = aE
	goto K
aH:
	if aD == 0 {
		goto e
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ez
	b8 = Fn10003(m, b+944)
	a = m.M
	if b8 != 0 {
		goto aI
	}
	goto e
f:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 1
	aI = 4678495506026987520
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aI
	cc = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+304)) = uint8(cc)
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = aI
	goto L
aJ:
	if aH == 0 {
		goto f
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eC
	cb = Fn10003(m, b+912)
	a = m.M
	if cb != 0 {
		goto aK
	}
	goto f
aY:
	Fn10017(m, 42, 96824)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	Fn10017(m, 42, 96824)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	Fn10017(m, 42, 96824)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	Fn10017(m, 42, 96824)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	Fn10017(m, 42, 96824)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	Fn10017(m, 42, 96824)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	Fn10017(m, 42, 96824)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Fn10017(m, 42, 96824)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	Fn10017(m, 42, 96824)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	Fn10017(m, 42, 96824)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	Fn10017(m, 42, 96824)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	Fn10017(m, 42, 96824)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	Fn10017(m, 42, 96824)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	Fn10017(m, 42, 96824)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ch, b, ci, cj, ck, cl, X, c, Y, cm, q, v, cn, e, Z, co int32
	var cp, cq, cr, cs, w, aa, ab, O, ct, cu, cv, ac, cw, ad, P, cx int32
	var cy, cz, cA, cB, ae, x, cC, y, Q, cD, af, ag, ah, cE, cF, cG int32
	var cH, cI, cJ, ai, cK, aj, f, cL, ak, cM, cN, cO, cP, cQ, cR, cS int32
	var al, cT, am, g, cU, an, cV, cW, cX, cY, cZ, c0, c1, ao, c2, ap int32
	var h, c3, aq, c4, c5, c6, z, A, ar, c7, c8, as, r, c9, B, R int32
	var da, at, au, av, aw, db, ax, C, dc, D, S, dd, ay, az, aA, de int32
	var df, dg, dh, di, dj, aB, dk, aC, i, dl, aD, dm, dn, do, dp, dq int32
	var dr, ds, aE, dt, aF, j, du, aG, dv, dw, dx, dy, dz, dA, dB, aH int32
	var dC, aI, k, dD, aJ, dE, dF, dG, E, F, aK, dH, dI, aL, s, dJ int32
	var G, T, dK, aM, aN, aO, aP, dL, aQ, H, dM, I, U, dN, aR, aS int32
	var aT, dO, dP, dQ, dR, dS, dT, aU, dU, aV, l, dV, aW, dW, dX, dY int32
	var dZ, d0, d1, d2, aX, d3, aY, n, d4, aZ, d5, d6, d7, d8, d9, ea int32
	var eb, a0, ec, a1, o, ed, a2, ee, ef, eg, J, K, a3, eh, ei, a4 int32
	var t, ej, L, V, ek, a5, a6, a7, a8, el, em, en, a9, u, eo, N int32
	var W, ep, ba, bb, bc, bd, eq, er, es, et, eu int32
	var d, be, ev, ew, bf, ex, ey, bg, ez, eA, eB, eC, eD, eE, eF, eG int64
	var eH, bh, eI, eJ, eK, eL, bi, eM, eN, eO, eP, eQ, eR, eS, bj, bk int64
	var eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, bl, bm, e5, e6 int64
	var e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, bn, fl int64
	var fm, fn, fo, bo, fp, fq, fr, bp, fs, ft, fu, fv, fw, bq, fx, fy int64
	var br, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN int64
	var bs, fO, fP, bt, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1 int64
	var f2, bu, f3, f4, bv, f5, f6, f7, f8, f9, bw, ga, gb, gc, gd, ge int64
	var gf, gg, gh, gi, gj, bx, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu int64
	var gv, gw, by, gx, gy, gz, bz, gA, gB, gC, gD, gE, bA, gF, bB, gG int64
	var gH, gI, bC, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV int64
	var gW, gX, gY, gZ, bD, g0, g1, g2, g3, bE, g4, g5, g6, g7, g8, g9 int64
	var ha, hb, hc, hd, he, hf, hg, bF, hh, hi, hj, hk, bG, hl, hm, hn int64
	var ho, hp, bH, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, bI, hA, hB int64
	var hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, bJ, hM, hN, hO, bK, hP int64
	var hQ, hR, hS, hT, bL, hU, bM, hV, hW, hX, bN, hY, hZ, h0, h1, h2 int64
	var h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, bO, ig, ih, ii int64
	var ij, bP, ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, bQ int64
	var ix, iy, iz, iA, bR, iB, iC, iD, iE, iF, bS, iG, iH, iI, iJ, iK int64
	var iL, iM, iN, iO, iP, bT, iQ, iR, iS, iT, iU, iV, iW, iX, bU, bV int64
	var p, bW, iY, iZ, i0, bX, i1, i2, i3, i4 int64
	var bY, bZ, b0, i5, b1, b2, i6, b3, b4, b5, b6, i7, i8, b7, b8, i9 float64
	var ja, b9, jb, jc, jd, je, jf, jg, ca, jh, ji, jj, jk, jl, jm, cb float64
	var cc, jn, jo, cd, jp, jq, jr, js, jt, ju, ce, jv, jw, jx, jy, jz float64
	var jA, cf, cg, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN float64
	var jO float64
	ch = m.G0
	b = ch - 4400
	m.G0 = b
	if 33030144 <= uint32(b+2336) {
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ci-(b+2336)) < 131073 {
		goto g
	}
	Fn8678(m, b+2336)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = d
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
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(be+-1) {
		goto C
	}
	bY = *(*float64)(unsafe.Add(a, uint32(l3)))
	bZ = float64(0)
	if base.F64_gt(bY, bZ)|base.F64_lt(bY, bZ) == 1 {
		goto h
	}
i:
	Fn10017(m, 42, 310064)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	*(*int64)(unsafe.Add(a, uint32(l0))) = bf
	ex = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ey
	Fn8752(m, b+2320, b+1760)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	X = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = Fn10106(m, X, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+Y))) = X
	b0 = base.F64_convert_i32_u(Y)
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = b0
	bg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bg
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = eB
	Fn9212(m, b+4384, b+1744, b+1728)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eD
	q = b + 2128
	v = b + 1712
	cn = m.G0
	e = cn - 48
	m.G0 = e
	Z = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if Z == 6 {
		goto D
	}
	if Z != 33 {
		goto E
	}
	eE = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = eF
	Fn8721(m, e+32, e+16)
	a = m.M
	eG = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = eH
	Fn8779(m, q, e)
	a = m.M
j:
	m.G0 = e + 48
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	if 1 < uint64(bh+-1) {
		goto F
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	b2 = float64(0)
	if base.F64_gt(b1, b2)|base.F64_lt(b1, b2) == 1 {
		goto k
	}
l:
	Fn10017(m, 42, 243880)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if be == 0 {
		goto i
	}
	ev = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ew
	ck = Fn10003(m, b+1776)
	a = m.M
	if ck == 0 {
		goto i
	}
	goto h
D:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	co = *(*int32)(unsafe.Add(a, _consts[1]))
	i5 = *(*float64)(unsafe.Add(a, uint32(v)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+base.I32_trunc_sat_f64_u(i5))))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+uint32(_consts[6]))))
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(int32(uint32(cq)>>4) & 1)
	goto j
E:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	goto j
k:
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = eL
	bi = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bi
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = b0
	eM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l3)))
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bi
	Fn9894(m, b+2304, b+1680, b+1664, b+1648, b+1632)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eS
	w = *(*int32)(unsafe.Add(a, uint32(b)+2312))
	if w < 6 {
		goto b
	}
	if w&2147483519 == 67 {
		goto b
	}
	i6 = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	aa = 0
	if base.B2i32(w != 7)|base.B2i32(base.I32_trunc_sat_f64_u(i6) != aa) == aa {
		goto b
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	b3 = *(*float64)(unsafe.Add(a, uint32(l4)))
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if bk != 1 {
		goto G
	}
	if bj != 1 {
		goto c
	}
	if base.F64_ne(b4, b3) != 0 {
		goto c
	}
b:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cB == 0 {
		goto H
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bn
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = fl
	ae = 0
	i7 = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	if bn == 7 {
		goto I
	}
	x = ae
J:
	if x == 0 {
		y = ae
		goto K
	}
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = cC
K:
	if y == 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[41])))
	if int32(uint32(Q)>>16) != y {
		goto m
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	af = c + cD
	ag = Q & 65535
	ah = ag << 3
	fm = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = fm
	i8 = *(*float64)(unsafe.Add(a, uint32(af+ah+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = i8
L:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = fp
	if base.I32_wrap_i64(bo) != 6 {
		goto M
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fr
	Fn8778(m, b+2064, b+1264)
	a = m.M
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if 1 < uint64(bp+-1) {
		goto N
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	b8 = float64(0)
	if base.F64_gt(b7, b8)|base.F64_lt(b7, b8) == 1 {
		goto n
	}
o:
	cZ = Fn10115(m, 304128)
	a = m.M
	c0 = Fn10115(m, 304160)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(c+l2)))
	ao = c + c1
	jg = *(*float64)(unsafe.Add(a, uint32(ao)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = jg
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = 72
	ca = base.F64_convert_i32_u(c0)
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = ca
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(ao)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bu
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = f3
	Fn10157(m, b+4384, b+1104, 302152, 3484608)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	jh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	ap = 3
	Fn9120(m, b+2224, ap)
	a = m.M
	ji = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	h = c + base.I32_trunc_sat_f64_u(ji)
	c3 = 18504
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(c3)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(f4)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = base.F64_convert_i32_u(cZ)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = ca
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = jh
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	if aq != 0 {
		goto O
	}
	c4 = Fn10115(m, 304240)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(c4)
	bv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bv
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = f7
	Fn9394(m, b+4384, b+1088, 2222664, b+1072)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
P:
	c6 = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	z = Fn10049(m, c6, 72)
	a = m.M
	A = c + z
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = z + 16
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = ar
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = f9
	Fn10109(m, z, ar, b+1056)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	bw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bw
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(z)
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	gd = *(*int64)(unsafe.Add(a, uint32(l0)))
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gc
	Fn9302(m, b+4384, b+1040, b+1024, b+1008)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = gg
Q:
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = gi
R:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+2328))
	if c8 == 0 {
		goto S
	}
	as = 0
	jj = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if gj == 7 {
		goto T
	}
	r = as
U:
	if r == 0 {
		B = as
		goto V
	}
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	B = c9
V:
	if B == 0 {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[45])))
	if int32(uint32(R)>>16) != B {
		goto p
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	da = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	at = c + da
	au = R & 65535
	av = 3
	aw = au << (uint(av) % 32)
	jk = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	*(*float64)(unsafe.Add(a, uint32(at+aw+R&65528)+8)) = jk
	*(*uint8)(unsafe.Add(a, uint32(at+au+aw&524224))) = uint8(bx)
	if uint32(base.I32_wrap_i64(bx)) < uint32(av) {
		goto q
	}
	Fn10056(m, r)
	a = m.M
q:
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = gs
	ax = 0
	jl = *(*float64)(unsafe.Add(a, uint32(l0)))
	gt = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if gt == 7 {
		goto W
	}
	C = ax
X:
	if C == 0 {
		D = ax
		goto Y
	}
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = dc
Y:
	if D == 0 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[46])))
	if int32(uint32(S)>>16) != D {
		goto r
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	ay = c + dd
	az = S & 65535
	aA = az << 3
	gu = int64(*(*uint8)(unsafe.Add(a, uint32(ay+az+aA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = gu
	jm = *(*float64)(unsafe.Add(a, uint32(ay+aA+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = jm
Z:
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = by
	gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = gx
	if base.I32_wrap_i64(by) != 6 {
		goto aa
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gz
	Fn8778(m, b+1984, b+816)
	a = m.M
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if 1 < uint64(bz+-1) {
		goto ab
	}
	cb = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	cc = float64(0)
	if base.F64_gt(cb, cc)|base.F64_lt(cb, cc) == 1 {
		goto s
	}
t:
	dz = Fn10115(m, 304400)
	a = m.M
	dA = Fn10115(m, 304424)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(c+l2)))
	aH = c + dB
	ju = *(*float64)(unsafe.Add(a, uint32(aH)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = ju
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = 72
	ce = base.F64_convert_i32_u(dA)
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = ce
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(aH)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bF
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hh
	Fn10157(m, b+4384, b+656, 302192, 3485040)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	jv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	aI = 3
	Fn9120(m, b+4384, aI)
	a = m.M
	hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = hk
	jw = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	k = c + base.I32_trunc_sat_f64_u(jw)
	dD = 18504
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(dD)
	*(*uint8)(unsafe.Add(a, uint32(k)+18)) = uint8(hi)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = base.F64_convert_i32_u(dz)
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = ce
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = jv
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aI)
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	if aJ != 0 {
		goto ac
	}
	dE = Fn10115(m, 304456)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(dE)
	bG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bG
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hn
	Fn9394(m, b+4384, b+640, 2222808, b+624)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
ad:
	dG = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	E = Fn10049(m, dG, 72)
	a = m.M
	F = c + E
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = E + 16
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = aK
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hp
	Fn10109(m, E, aK, b+608)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	bH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bH
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(E)
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	ht = *(*int64)(unsafe.Add(a, uint32(l0)))
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hs
	Fn9302(m, b+4384, b+592, b+576, b+560)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = hw
ae:
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = hy
af:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+2328))
	if dI == 0 {
		goto ag
	}
	aL = 0
	jx = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if hz == 7 {
		goto ah
	}
	s = aL
ai:
	if s == 0 {
		G = aL
		goto aj
	}
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	G = dJ
aj:
	if G == 0 {
		goto u
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[48])))
	if int32(uint32(T)>>16) != G {
		goto u
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	dK = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aM = c + dK
	aN = T & 65535
	aO = 3
	aP = aN << (uint(aO) % 32)
	jy = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	*(*float64)(unsafe.Add(a, uint32(aM+aP+T&65528)+8)) = jy
	*(*uint8)(unsafe.Add(a, uint32(aM+aN+aP&524224))) = uint8(bI)
	if uint32(base.I32_wrap_i64(bI)) < uint32(aO) {
		goto v
	}
	Fn10056(m, s)
	a = m.M
v:
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = hH
	aQ = 0
	jz = *(*float64)(unsafe.Add(a, uint32(l0)))
	hI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if hI == 7 {
		goto ak
	}
	H = aQ
al:
	if H == 0 {
		I = aQ
		goto am
	}
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = dM
am:
	if I == 0 {
		goto w
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[49])))
	if int32(uint32(U)>>16) != I {
		goto w
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	aR = c + dN
	aS = U & 65535
	aT = aS << 3
	hJ = int64(*(*uint8)(unsafe.Add(a, uint32(aR+aS+aT&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = hJ
	jA = *(*float64)(unsafe.Add(a, uint32(aR+aT+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = jA
an:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bJ
	hM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = hM
	if base.I32_wrap_i64(bJ) != 6 {
		goto ao
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hO
	Fn8778(m, b+1904, b+368)
	a = m.M
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	if 1 < uint64(bK+-1) {
		goto ap
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	cg = float64(0)
	if base.F64_gt(cf, cg)|base.F64_lt(cf, cg) == 1 {
		goto x
	}
y:
	d9 = Fn10115(m, 304680)
	a = m.M
	ea = Fn10115(m, 304720)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(c+l2)))
	a0 = c + eb
	jI = *(*float64)(unsafe.Add(a, uint32(a0)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = jI
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(a0)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bQ
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ix
	Fn10157(m, b+4384, b+208, 302152, 3485472)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	jJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	a1 = 3
	Fn9120(m, b+4384, a1)
	a = m.M
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = iA
	jK = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	o = c + base.I32_trunc_sat_f64_u(jK)
	ed = 18504
	*(*uint16)(unsafe.Add(a, uint32(o)+16)) = uint16(ed)
	*(*uint8)(unsafe.Add(a, uint32(o)+18)) = uint8(iy)
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = base.F64_convert_i32_u(d9)
	*(*float64)(unsafe.Add(a, uint32(o)+32)) = base.F64_convert_i32_u(ea)
	*(*float64)(unsafe.Add(a, uint32(o)+40)) = jJ
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(a1)
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
	if a2 != 0 {
		goto aq
	}
	ee = Fn10115(m, 304792)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(ee)
	bR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bR
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iD
	Fn9394(m, b+4384, b+192, 2222952, b+176)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
ar:
	eg = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	J = Fn10049(m, eg, 72)
	a = m.M
	K = c + J
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = J + 16
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = a3
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iF
	Fn10109(m, J, a3, b+160)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	bS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bS
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(J)
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	iJ = *(*int64)(unsafe.Add(a, uint32(l0)))
	iK = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iK
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iJ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iI
	Fn9302(m, b+4384, b+144, b+128, b+112)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = iM
as:
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = iO
at:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+2328))
	if ei == 0 {
		goto au
	}
	a4 = 0
	jL = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if iP == 7 {
		goto av
	}
	t = a4
aw:
	if t == 0 {
		L = a4
		goto ax
	}
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	L = ej
ax:
	if L == 0 {
		goto z
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+L<<2&28)+uint32(_consts[51])))
	if int32(uint32(V)>>16) != L {
		goto z
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	ek = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	a5 = c + ek
	a6 = V & 65535
	a7 = 3
	a8 = a6 << (uint(a7) % 32)
	jM = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	*(*float64)(unsafe.Add(a, uint32(a5+a8+V&65528)+8)) = jM
	*(*uint8)(unsafe.Add(a, uint32(a5+a6+a8&524224))) = uint8(bT)
	if uint32(base.I32_wrap_i64(bT)) < uint32(a7) {
		goto A
	}
	Fn10056(m, t)
	a = m.M
A:
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = iX
	bU = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bU
	bV = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bV
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = p
	bW = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	Fn9121(m, b+4384, b+64, b+48, b+32)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = iZ
	en = *(*int32)(unsafe.Add(a, uint32(b)+2328))
	if en == 0 {
		goto ay
	}
	a9 = 0
	jN = *(*float64)(unsafe.Add(a, uint32(l0)))
	i0 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if i0 == 7 {
		goto az
	}
	u = a9
aA:
	if u == 0 {
		N = a9
		goto aB
	}
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	N = eo
aB:
	if N == 0 {
		goto B
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+N<<2&28)+uint32(_consts[52])))
	if int32(uint32(W)>>16) != N {
		goto B
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	ep = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	ba = c + ep
	bb = W & 65535
	bc = 3
	bd = bb << (uint(bc) % 32)
	jO = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	*(*float64)(unsafe.Add(a, uint32(ba+bd+W&65528)+8)) = jO
	*(*uint8)(unsafe.Add(a, uint32(ba+bb+bd&524224))) = uint8(bX)
	if uint32(base.I32_wrap_i64(bX)) < uint32(bc) {
		goto f
	}
	Fn10056(m, u)
	a = m.M
f:
	m.G0 = b + 4400
	return
F:
	if bh == 0 {
		goto l
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = eJ
	cr = Fn10003(m, b+1696)
	a = m.M
	if cr == 0 {
		goto l
	}
	goto k
c:
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = e2
	Fn10157(m, b+2288, b+1552, 376, 3484320)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	ac = w + -6
	if 27 < uint32(ac) {
		goto d
	}
	if int32(1)<<(uint(ac)%32)&134217731 == 0 {
		goto d
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = e4
	Fn8763(m, b+2096, b+1536)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	if bm != 1 {
		goto aC
	}
	if bl != 1 {
		goto e
	}
	if base.F64_eq(b5, b6) != 0 {
		goto d
	}
e:
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(l4))) = fk
	goto b
G:
	ab = base.I32_wrap_i64(bj)
	O = base.I32_wrap_i64(bk)
	if O&-129 != 67 {
		goto aD
	}
	if ab&-129 == 67 {
		goto aE
	}
aD:
	if O != ab {
		goto c
	}
	if O != 4 {
		goto aF
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eW
	ct = Fn10146(m, b+1616, b+1600)
	a = m.M
	if ct != 0 {
		goto c
	}
	goto b
aE:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = e0
	cu = Fn10130(m, b+1584, b+1568)
	a = m.M
	if cu != 0 {
		goto b
	}
	goto c
aF:
	if base.I32_trunc_sat_f64_u(b4) != base.I32_trunc_sat_f64_u(b3) {
		goto c
	}
	goto b
d:
	fd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fe
	Fn8763(m, b+2080, b+1456)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fi
	Fn9299(m, b+4384, b+1440, b+1424)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto e
aC:
	ad = base.I32_wrap_i64(bl)
	P = base.I32_wrap_i64(bm)
	if P&-129 != 67 {
		goto aG
	}
	if ad&-129 == 67 {
		goto aH
	}
aG:
	if P != ad {
		goto e
	}
	if P != 4 {
		goto aI
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = e8
	cx = Fn10146(m, b+1520, b+1504)
	a = m.M
	if cx == 0 {
		goto d
	}
	goto e
aH:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fc
	cy = Fn10130(m, b+1488, b+1472)
	a = m.M
	if cy == 0 {
		goto e
	}
	goto d
aI:
	if base.I32_trunc_sat_f64_u(b5) == base.I32_trunc_sat_f64_u(b6) {
		goto d
	}
	goto e
H:
	Fn10017(m, 43, 262008)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	x = base.I32_trunc_sat_f64_u(i7)
	goto J
m:
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fo
	Fn9162(m, b+4384, b+1408, 303880, 3484392)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto L
M:
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fL
	Fn10157(m, b+4384, b+1392, 207472, 6206928)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = fN
	cQ = Fn10115(m, 904160)
	a = m.M
	cR = Fn10115(m, 904192)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(c+l2)))
	al = c + cS
	jd = *(*float64)(unsafe.Add(a, uint32(al)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = jd
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(al)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bs
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fO
	Fn10157(m, b+4384, b+1376, 302152, 6207000)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	je = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	fP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	am = 3
	Fn9120(m, b+2160, am)
	a = m.M
	jf = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	g = c + base.I32_trunc_sat_f64_u(jf)
	cU = 18504
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(cU)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(fP)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = base.F64_convert_i32_u(cQ)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(cR)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = je
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(am)
	an = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	if an != 0 {
		goto aJ
	}
	cV = Fn10115(m, 904272)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(cV)
	bt = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bt
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fS
	Fn9394(m, b+4384, b+1360, 3484680, b+1344)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
aK:
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	fY = *(*int64)(unsafe.Add(a, uint32(l0)))
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fX
	Fn9876(m, b+4384, b+1328, b+1312, b+1296, b+1280)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = f2
	goto R
n:
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fv
	Fn10157(m, b+4384, b+1232, 207472, 3484464)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = fw
	i9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = i9
	cH = Fn10115(m, 303904)
	a = m.M
	cI = Fn10115(m, 303936)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(c+l2)))
	ai = c + cJ
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(ai)+1232)))
	ja = *(*float64)(unsafe.Add(a, uint32(ai)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = ja
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 72
	b9 = base.F64_convert_i32_u(cI)
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bq
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fx
	Fn10157(m, b+2208, b+1216, 302152, 3484536)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	jb = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	aj = 3
	Fn9120(m, b+2192, aj)
	a = m.M
	jc = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	f = c + base.I32_trunc_sat_f64_u(jc)
	cL = 18504
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(cL)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(fy)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = base.F64_convert_i32_u(cH)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = b9
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = jb
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	if ak != 0 {
		goto aL
	}
	cM = Fn10115(m, 304088)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_u(cM)
	br = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = br
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fB
	Fn9394(m, b+4384, b+1200, 2222592, b+1184)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
aM:
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	fH = *(*int64)(unsafe.Add(a, uint32(l0)))
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fG
	Fn9876(m, b+2272, b+1168, b+1152, b+1136, b+1120)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto Q
N:
	if bp == 0 {
		goto o
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ft
	cF = Fn10003(m, b+1248)
	a = m.M
	if cF == 0 {
		goto o
	}
	goto n
aL:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(ak)
	goto aM
aJ:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(an)
	goto aK
O:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(aq)
	goto P
S:
	Fn10017(m, 42, 96824)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	r = base.I32_trunc_sat_f64_u(jj)
	goto U
p:
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gn
	Fn9166(m, b+4384, b+992, 303848, b+976, 3484752, 1)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto q
W:
	C = base.I32_trunc_sat_f64_u(jl)
	goto X
r:
	gv = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gw
	Fn9162(m, b+4384, b+960, 303880, 3484824)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto Z
aa:
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gX
	Fn10157(m, b+4384, b+944, 207472, 6207072)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = gZ
	dq = Fn10115(m, 904312)
	a = m.M
	dr = Fn10115(m, 904336)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(c+l2)))
	aE = c + ds
	jr = *(*float64)(unsafe.Add(a, uint32(aE)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = jr
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(aE)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bD
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = g0
	Fn10157(m, b+4384, b+928, 302192, 6207144)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	js = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	aF = 3
	Fn9120(m, b+4384, aF)
	a = m.M
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = g3
	jt = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	j = c + base.I32_trunc_sat_f64_u(jt)
	du = 18504
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(du)
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(g1)
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = base.F64_convert_i32_u(dq)
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = base.F64_convert_i32_u(dr)
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = js
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aF)
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	if aG != 0 {
		goto aN
	}
	dv = Fn10115(m, 904368)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(dv)
	bE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bE
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = g6
	Fn9394(m, b+4384, b+912, 3485112, b+896)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
aO:
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	hc = *(*int64)(unsafe.Add(a, uint32(l0)))
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = he
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hb
	Fn9876(m, b+4384, b+880, b+864, b+848, b+832)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = hg
	goto af
s:
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gD
	Fn10157(m, b+4384, b+784, 207472, 3484896)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = gE
	jn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = jn
	dh = Fn10115(m, 304304)
	a = m.M
	di = Fn10115(m, 304328)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(c+l2)))
	aB = c + dj
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(aB)+1232)))
	jo = *(*float64)(unsafe.Add(a, uint32(aB)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = jo
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 72
	cd = base.F64_convert_i32_u(di)
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bA
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gF
	Fn10157(m, b+4384, b+768, 302192, 3484968)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bB
	gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gG
	jp = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	aC = 3
	Fn9120(m, b+4384, aC)
	a = m.M
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = gI
	jq = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	i = c + base.I32_trunc_sat_f64_u(jq)
	dl = 18504
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(dl)
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(bB)
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = base.F64_convert_i32_u(dh)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = cd
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = jp
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	if aD != 0 {
		goto aP
	}
	dm = Fn10115(m, 304360)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(dm)
	bC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bC
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gL
	Fn9394(m, b+4384, b+752, 2222736, b+736)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
aQ:
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	gR = *(*int64)(unsafe.Add(a, uint32(l0)))
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gQ
	Fn9876(m, b+4384, b+720, b+704, b+688, b+672)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = gV
	goto ae
ab:
	if bz == 0 {
		goto t
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gB
	df = Fn10003(m, b+800)
	a = m.M
	if df == 0 {
		goto t
	}
	goto s
aP:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(aD)
	goto aQ
aN:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(aG)
	goto aO
ac:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(aJ)
	goto ad
ag:
	Fn10017(m, 42, 96824)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	s = base.I32_trunc_sat_f64_u(jx)
	goto ai
u:
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hD
	Fn9166(m, b+4384, b+544, 304280, b+528, 3485184, 1)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto v
ak:
	H = base.I32_trunc_sat_f64_u(jz)
	goto al
w:
	hK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hL
	Fn9162(m, b+4384, b+512, 303880, 3485256)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto an
ao:
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ic
	Fn10157(m, b+4384, b+496, 207472, 6207216)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = ie
	d0 = Fn10115(m, 904408)
	a = m.M
	d1 = Fn10115(m, 904448)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(c+l2)))
	aX = c + d2
	jF = *(*float64)(unsafe.Add(a, uint32(aX)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = jF
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(aX)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bO
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ig
	Fn10157(m, b+4384, b+480, 302152, 6207288)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	jG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	aY = 3
	Fn9120(m, b+4384, aY)
	a = m.M
	ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ij
	jH = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	n = c + base.I32_trunc_sat_f64_u(jH)
	d4 = 18504
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(d4)
	*(*uint8)(unsafe.Add(a, uint32(n)+18)) = uint8(ih)
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = base.F64_convert_i32_u(d0)
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = base.F64_convert_i32_u(d1)
	*(*float64)(unsafe.Add(a, uint32(n)+40)) = jG
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	if aZ != 0 {
		goto aR
	}
	d5 = Fn10115(m, 904520)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(d5)
	bP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bP
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = im
	Fn9394(m, b+4384, b+464, 3485544, b+448)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
aS:
	in = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	is = *(*int64)(unsafe.Add(a, uint32(l0)))
	it = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = iu
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = is
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ir
	Fn9876(m, b+4384, b+432, b+416, b+400, b+384)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = iw
	goto at
x:
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hS
	Fn10157(m, b+4384, b+336, 207472, 3485328)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = hT
	jB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = jB
	dR = Fn10115(m, 304528)
	a = m.M
	dS = Fn10115(m, 304568)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(c+l2)))
	aU = c + dT
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(aU)+1232)))
	jC = *(*float64)(unsafe.Add(a, uint32(aU)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = jC
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bL
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hU
	Fn10157(m, b+4384, b+320, 302152, 3485400)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bM
	hV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = hV
	jD = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	aV = 3
	Fn9120(m, b+4384, aV)
	a = m.M
	hW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = hX
	jE = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	l = c + base.I32_trunc_sat_f64_u(jE)
	dV = 18504
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(dV)
	*(*uint8)(unsafe.Add(a, uint32(l)+18)) = uint8(bM)
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = base.F64_convert_i32_u(dR)
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = base.F64_convert_i32_u(dS)
	*(*float64)(unsafe.Add(a, uint32(l)+40)) = jD
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aV)
	aW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	if aW != 0 {
		goto aT
	}
	dW = Fn10115(m, 304640)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(dW)
	bN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bN
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h0
	Fn9394(m, b+4384, b+304, 2222880, b+288)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
aU:
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	h6 = *(*int64)(unsafe.Add(a, uint32(l0)))
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h8
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h5
	Fn9876(m, b+4384, b+272, b+256, b+240, b+224)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ia
	goto as
ap:
	if bK == 0 {
		goto y
	}
	hP = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hQ
	dP = Fn10003(m, b+352)
	a = m.M
	if dP == 0 {
		goto y
	}
	goto x
aT:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(aW)
	goto aU
aR:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(aZ)
	goto aS
aq:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(a2)
	goto ar
ay:
	Fn10017(m, 42, 96824)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Fn10017(m, 42, 96824)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	t = base.I32_trunc_sat_f64_u(jL)
	goto aw
z:
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iT
	Fn9166(m, b+4384, b+96, 304496, b+80, 3485616, 1)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto A
az:
	u = base.I32_trunc_sat_f64_u(jN)
	goto aA
B:
	i1 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b))) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i4
	Fn9166(m, b+4384, b+16, 304832, b, 3485688, 1)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn9837(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	c = Fn8676(m, b)
	a = m.M
	return c
}
