package p35

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p34"
	"unsafe"
)

func Fn233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cU, b, cV, cW, aG, aH, Q, G, cX, cY, cZ, c0, l, c1, H, aI int32
	var aJ, c2, aK, c3, aL, aM, c4, c5, aN, aO, aP, c6, p, c7, c8, c9 int32
	var da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, q, do int32
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int32
	var dF, C, j, dG, dH, R, S, r, dI, dJ, dK, dL, dM, dN, dO, dP int32
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, s, d0, d1, d2, d3, d4 int32
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, t, ej int32
	var ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez int32
	var T, aQ, aR, aS, U, I, eA, eB, eC, D, J, aT, eD, V, eE, eF int32
	var eG, W, eH, eI, eJ, aU, aV, eK, eL, aW, aX, eM, aY, aZ, K, eN int32
	var eO, eP, eQ, eR, eS, X, eT, eU, Y, eV, eW, u, eX, eY, eZ, e0 int32
	var e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, a0, fe, ff int32
	var v, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu int32
	var fv, fw, fx, w, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ int32
	var fK, fL, fM, fN, fO, a1, fP, Z, a2, a3, fQ, a4, fR, aa, a5, a6 int32
	var fS, a7, fT, ab, a8, a9, fU, ba, fV, ac, bb, bc, fW, fX, fY, fZ int32
	var f0, f1, f2, f3, f4, bd, be, f5, L, f6, f7, bf, bg, f8, N, f9 int32
	var ga, gb, bh, gc, bi, gd, ge int32
	var c, bj, ad, gf, gg, gh, gi, gj, gk, gl, gm, h, bk, gn, gp, E int64
	var gq, gr, gs, gt, gu, gv, gw, gx, gy, bl, bm, gz, gA, gB, gC, bn int64
	var ae, gD, gE, af, x, gF, gG, gH, gI, gJ, gK, gL, gM, gN, f, ag int64
	var gO, gP, gQ, gR, ah, gS, gT, gU, gV, gW, A, bo, gX, gY, gZ, g0 int64
	var y, bp, g1, g2, g3, bq, g4, g5, br, g6, g7, bs, bt, g8, g9, bu int64
	var ha, bv, hb, hc, hd, he, bw, bx, hf, hg, hh, hi, hj, hk, by, hl int64
	var hm, bz, hn, ho, hp, hq, hr, bA, hs, ht, hu, bB, hv, hw, bC, bD int64
	var bE, hx, hy, hz, hA, hB, hC, hD, bF, bG, hE, hF, hG, hH, bH, bI int64
	var hI, hJ, hK, hL, hM, hN, bJ, bK, hO, hP, hQ, hR, bL, bM, hS, hT int64
	var bN, hU, bO, bP, hV, hW, hX, hY, hZ, h0, bQ, h1, h2, bR, O, h3 int64
	var h4, h5, h6, h7, h8, ai, h9, bS, ia, ib, bT, bU, ic, id, P, ie int64
	var B, ig, ih, aj, ak, bV, bW, bX, bY, bZ, b0, b1, al, b2, b3, b4 int64
	var b5, am, b6, b7, b8, b9, an, ca, cb, cc, cd, ce, ao, ii, ij, ik int64
	var il, im, in, io, ip, ap, aq, ar, as, cf, cg, iq, ir, is, it, iu int64
	var iv, iw, ix, at, iy, iz, iA, iB, iC, ch, ci, au, iD, iE, iF, cj int64
	var ck, iG, iH, iI, iJ, iK, iL, cl, cm, iM, iN, av, cn, iO, iP, iQ int64
	var iR, iS, iT, aw, iU, iV, iW, co, d, iX, iY, iZ int64
	var cp, cq, i0, z, cr, cs, ct, cu, ax, ay, F, cv, cw, g, cx, cy float64
	var cz, cA, cB, i, cC, i1, i2, i3, i4, i5, i6, az, cD, i7, cE, cF float64
	var cG, i8, i9, ja, k, cH, aA, cI, cJ, aB, e, n, aC, cK, cL, jb float64
	var aD, cM, jc, cN, cO, cP, cQ, aE, cR, cS, aF, cT, o float64
	cU = m.G0
	b = cU - 4112
	m.G0 = b
	if 33030144 <= uint32(b+2048) {
		goto w
	}
	cV = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(cV-(b+2048)) < 131073 {
		goto w
	}
	Fn1427(m, b+2048)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
w:
	c = 0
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
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[1]))))
	Q = aG * 12
	G = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[2])))
	cX = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[3])))
	if uint32(cX) <= uint32(G) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[2]))) = G + aH
	cY = *(*int32)(unsafe.Add(a, _consts[4]))
	cZ = 37
	*(*uint8)(unsafe.Add(a, uint32(cY+int32(uint32(G)>>4)))) = uint8(cZ)
	l = G
ac:
	c1 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(c1+l))) = l1
	H = l + 32
	aI = 0
ad:
	aJ = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[5]))
	aK = c2 + H
	*(*uint8)(unsafe.Add(a, uint32(aK+-16))) = uint8(aJ)
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(aK+-24))) = bj
	c3 = *(*int32)(unsafe.Add(a, _consts[5]))
	aL = c3 + H
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(aJ)
	*(*int64)(unsafe.Add(a, uint32(aL+-8))) = bj
	aM = aI + 2
	if 2 != aM {
		H = H + 32
		aI = aM
		goto ad
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(c4+l)+4)) = 2
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ad
	gf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gf
	if 1 < uint64(ad+-1) {
		goto ae
	}
	cp = *(*float64)(unsafe.Add(a, uint32(l3)))
	cq = float64(0)
	if base.F64_gt(cp, cq)|base.F64_lt(cp, cq) != 1 {
		goto e
	}
x:
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(l3))) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gm
	Fn3806(m, b+4096, b+1416, 91560, 1547216)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = h
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = h
	gn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gp
	z = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	E = h & -129
	if E != 67 {
		goto y
	}
	p = base.I32_trunc_sat_f64_u(z)
	c7 = *(*int32)(unsafe.Add(a, _consts[9]))
	if c7 != p {
		goto af
	}
	c8 = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = c8
af:
	c9 = *(*int32)(unsafe.Add(a, _consts[11]))
	if c9 != p {
		goto ag
	}
	da = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = da
ag:
	db = *(*int32)(unsafe.Add(a, _consts[13]))
	if db != p {
		goto ah
	}
	dc = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = dc
ah:
	dd = *(*int32)(unsafe.Add(a, _consts[15]))
	if dd != p {
		goto ai
	}
	de = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = de
ai:
	df = *(*int32)(unsafe.Add(a, _consts[17]))
	if df != p {
		goto aj
	}
	dg = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = dg
aj:
	dh = *(*int32)(unsafe.Add(a, _consts[19]))
	if dh != p {
		goto ak
	}
	di = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = di
ak:
	dj = *(*int32)(unsafe.Add(a, _consts[21]))
	if dj != p {
		goto al
	}
	dk = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = dk
al:
	dl = *(*int32)(unsafe.Add(a, _consts[23]))
	if dl != p {
		goto y
	}
	dm = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = dm
y:
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = h
	if 1 < uint64(h+-1) {
		goto am
	}
	cr = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	cs = float64(0)
	if base.F64_gt(cr, cs)|base.F64_lt(cr, cs) == 1 {
		goto z
	}
f:
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gy
	Fn3806(m, b+4096, b+1368, 103168, 1547360)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bm
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	j = C + l
	dG = *(*int32)(unsafe.Add(a, uint32(j)))
	gz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bl
	Fn997(m, b+1840, dG, b+1352, b+1336, b+1320)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if 1 < uint64(bn+-1) {
		goto an
	}
	ct = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	cu = float64(0)
	R = base.F64_gt(ct, cu) | base.F64_lt(ct, cu)
	if R != 0 {
		goto ao
	}
	ae = h
ap:
	if R != 0 {
		goto aq
	}
	ax = z
ar:
	if R != 0 {
		x = ae
		F = ax
		goto c
	}
	if E == 67 {
		goto g
	}
	x = ae
	F = ax
c:
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = x
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gF
	if 1 < uint64(x+-1) {
		goto as
	}
	cv = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	cw = float64(0)
	if base.F64_gt(cv, cw)|base.F64_lt(cv, cw) == 1 {
		goto A
	}
B:
	gI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gL
	Fn734(m, b+1936, b+1272, b+1256)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
at:
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(l3))) = gN
	g = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	f = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	ag = f & -129
	if ag != 67 {
		goto C
	}
	s = base.I32_trunc_sat_f64_u(g)
	d0 = *(*int32)(unsafe.Add(a, _consts[9]))
	if d0 != s {
		goto au
	}
	d1 = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = d1
au:
	d2 = *(*int32)(unsafe.Add(a, _consts[11]))
	if d2 != s {
		goto av
	}
	d3 = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = d3
av:
	d4 = *(*int32)(unsafe.Add(a, _consts[13]))
	if d4 != s {
		goto aw
	}
	d5 = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = d5
aw:
	d6 = *(*int32)(unsafe.Add(a, _consts[15]))
	if d6 != s {
		goto ax
	}
	d7 = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = d7
ax:
	d8 = *(*int32)(unsafe.Add(a, _consts[17]))
	if d8 != s {
		goto ay
	}
	d9 = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = d9
ay:
	ea = *(*int32)(unsafe.Add(a, _consts[19]))
	if ea != s {
		goto az
	}
	eb = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = eb
az:
	ec = *(*int32)(unsafe.Add(a, _consts[21]))
	if ec != s {
		goto aA
	}
	ed = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = ed
aA:
	ee = *(*int32)(unsafe.Add(a, _consts[23]))
	if ee != s {
		goto C
	}
	ef = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = ef
C:
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = f
	if 1 < uint64(f+-1) {
		goto aB
	}
	cx = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	cy = float64(0)
	if base.F64_gt(cx, cy)|base.F64_lt(cx, cy) != 1 {
		goto h
	}
D:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ah
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(l3))) = gS
	if 1 < uint64(ah+-1) {
		goto aC
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	cA = float64(0)
	if base.F64_gt(cz, cA)|base.F64_lt(cz, cA) == 1 {
		goto E
	}
	o = float64(1)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 4112
	return
a:
	return
ab:
	c0 = Fn3696(m, aH, 37)
	a = m.M
	l = c0
	goto ac
e:
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 37
	aN = *(*int32)(unsafe.Add(a, _consts[5]))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+l)))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(aO)
	aP = aN + aO
	gi = int64(*(*uint8)(unsafe.Add(a, uint32(aP)+1744)))
	i0 = *(*float64)(unsafe.Add(a, uint32(aP)+1736))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = i0
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gi
	goto x
ae:
	if ad == 0 {
		goto e
	}
	gg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gh
	c5 = Fn3680(m, b+1432)
	a = m.M
	if c5 != 0 {
		goto x
	}
	goto e
z:
	if E != 67 {
		goto F
	}
	q = base.I32_trunc_sat_f64_u(z)
	do = *(*int32)(unsafe.Add(a, _consts[9]))
	if do != q {
		goto aD
	}
	dp = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = dp
aD:
	dq = *(*int32)(unsafe.Add(a, _consts[11]))
	if dq != q {
		goto aE
	}
	dr = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = dr
aE:
	ds = *(*int32)(unsafe.Add(a, _consts[13]))
	if ds != q {
		goto aF
	}
	dt = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = dt
aF:
	du = *(*int32)(unsafe.Add(a, _consts[15]))
	if du != q {
		goto aG
	}
	dv = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = dv
aG:
	dw = *(*int32)(unsafe.Add(a, _consts[17]))
	if dw != q {
		goto aH
	}
	dx = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = dx
aH:
	dy = *(*int32)(unsafe.Add(a, _consts[19]))
	if dy != q {
		goto aI
	}
	dz = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = dz
aI:
	dA = *(*int32)(unsafe.Add(a, _consts[21]))
	if dA != q {
		goto aJ
	}
	dB = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = dB
aJ:
	dC = *(*int32)(unsafe.Add(a, _consts[23]))
	if dC != q {
		goto F
	}
	dD = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = dD
F:
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = h
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = gs
	Fn3806(m, b+1968, b+1384, 86328, 1547288)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gu
	goto f
am:
	if h == 0 {
		goto f
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gr
	dn = Fn3680(m, b+1400)
	a = m.M
	if dn == 0 {
		goto f
	}
	goto z
G:
	x = h
	F = z
	goto c
g:
	r = base.I32_trunc_sat_f64_u(z)
	dI = *(*int32)(unsafe.Add(a, _consts[9]))
	if dI != r {
		goto aK
	}
	dJ = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = dJ
aK:
	dK = *(*int32)(unsafe.Add(a, _consts[11]))
	if dK != r {
		goto aL
	}
	dL = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = dL
aL:
	dM = *(*int32)(unsafe.Add(a, _consts[13]))
	if dM != r {
		goto aM
	}
	dN = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = dN
aM:
	dO = *(*int32)(unsafe.Add(a, _consts[15]))
	if dO != r {
		goto aN
	}
	dP = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = dP
aN:
	dQ = *(*int32)(unsafe.Add(a, _consts[17]))
	if dQ != r {
		goto aO
	}
	dR = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = dR
aO:
	dS = *(*int32)(unsafe.Add(a, _consts[19]))
	if dS != r {
		goto aP
	}
	dT = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = dT
aP:
	dU = *(*int32)(unsafe.Add(a, _consts[21]))
	if dU != r {
		goto aQ
	}
	dV = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = dV
aQ:
	dW = *(*int32)(unsafe.Add(a, _consts[23]))
	if dW != r {
		goto aR
	}
	dX = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = dX
aR:
	goto G
an:
	if bn != 0 {
		goto aS
	}
	if E == 67 {
		goto g
	}
	goto G
ao:
	ae = 7
	goto ap
aq:
	ax = float64(0)
	goto ar
aS:
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gE
	S = Fn3680(m, b+1304)
	a = m.M
	if S != 0 {
		goto aT
	}
	af = h
aU:
	if S != 0 {
		goto aV
	}
	ay = z
aW:
	if S != 0 {
		x = af
		F = ay
		goto c
	}
	if E != 67 {
		x = af
		F = ay
		goto c
	}
	goto g
aT:
	af = 7
	goto aU
aV:
	ay = float64(0)
	goto aW
A:
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = 0
	goto at
as:
	if x == 0 {
		goto B
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gH
	dY = Fn3680(m, b+1288)
	a = m.M
	if dY == 0 {
		goto B
	}
	goto A
h:
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gR
	goto D
aB:
	if f == 0 {
		goto h
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gP
	eg = Fn3680(m, b+1240)
	a = m.M
	if eg != 0 {
		goto D
	}
	goto h
E:
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gW
	Fn3806(m, b+4096, b+1208, 86328, 1548008)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = A
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bo
	i = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = i
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = A
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto aX
	}
	Fn3723(m, l)
	a = m.M
aX:
	if ag != 67 {
		goto aY
	}
	t = base.I32_trunc_sat_f64_u(g)
	ej = *(*int32)(unsafe.Add(a, _consts[9]))
	if ej != t {
		goto aZ
	}
	ek = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = ek
aZ:
	el = *(*int32)(unsafe.Add(a, _consts[11]))
	if el != t {
		goto a0
	}
	em = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = em
a0:
	en = *(*int32)(unsafe.Add(a, _consts[13]))
	if en != t {
		goto a1
	}
	eo = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = eo
a1:
	ep = *(*int32)(unsafe.Add(a, _consts[15]))
	if ep != t {
		goto a2
	}
	eq = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = eq
a2:
	er = *(*int32)(unsafe.Add(a, _consts[17]))
	if er != t {
		goto a3
	}
	es = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = es
a3:
	et = *(*int32)(unsafe.Add(a, _consts[19]))
	if et != t {
		goto a4
	}
	eu = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = eu
a4:
	ev = *(*int32)(unsafe.Add(a, _consts[21]))
	if ev != t {
		goto a5
	}
	ew = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = ew
a5:
	ex = *(*int32)(unsafe.Add(a, _consts[23]))
	if ex != t {
		goto a6
	}
	ey = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = ey
a6:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = g
a7:
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gY
	ez = Fn3680(m, b+1192)
	a = m.M
	T = ez
H:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_s(T)
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	aR = 72
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(aQ<<1)+uint32(_consts[1]))))
	U = aQ * 12
	I = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[2])))
	eA = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[3])))
	if uint32(eA) <= uint32(I) {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[2]))) = I + aS
	eB = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(eB+int32(uint32(I)>>4)))) = uint8(aR)
	D = I
a9:
	J = C + D
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = D + 16
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = aT
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = g0
	Fn3768(m, D, aT, b+1176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(D)
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = y
	bp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = y
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = g3
	Fn1657(m, b+2016, b+1160, b+1144, b+1128, b+1112)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if V < 6 {
		goto i
	}
	i1 = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	if base.B2i32(V == 7)&base.B2i32(base.I32_trunc_sat_f64_u(i1) == 0) != 0 {
		goto i
	}
	if V|128 == 195 {
		goto i
	}
	bq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bq
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = g5
	br = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bq
	Fn1765(m, b+1984, b+1096, b+1080)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
ba:
	bs = 4686575404662652928
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bs
	bt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bt
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bt
	Fn1710(m, b+4096, b+1064, b+1048)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bu
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ha
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bu != 1 {
		goto I
	}
	if bv != 1 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 1
	i2 = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	i3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_add(i2, i3)
j:
	hj = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = hk
bb:
	by = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = by
	hl = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = hm
	bz = 4686575404662652928
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = by
	Fn1710(m, b+1904, b+968, b+952)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	if A != 1 {
		goto J
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	if hn != 1 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	i5 = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_add(i, i5)
bc:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 37
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(aU)
	aV = C + aU
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(aV)+1824)))
	i6 = *(*float64)(unsafe.Add(a, uint32(aV)+1816))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = i6
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bA
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hu
	Fn2471(m, b+1712, b+904, b+888)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	if 1 < uint64(bB+-1) {
		goto bd
	}
	az = float64(0)
	cD = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	if base.F64_gt(cD, az)|base.F64_lt(cD, az) != 1 {
		goto k
	}
	o = az
	goto b
aC:
	cB = float64(1)
	if ah == 0 {
		o = cB
		goto b
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gU
	eh = Fn3680(m, b+1224)
	a = m.M
	if eh == 0 {
		o = cB
		goto b
	}
	goto E
aY:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = f
	if !(1 < uint64(f+-1)) {
		cC = float64(0)
		T = base.F64_gt(g, cC) | base.F64_lt(g, cC)
		goto H
	}
	if base.B2i32(f == 0) == 0 {
		goto a7
	}
	T = 0
	goto H
a8:
	eC = Fn3696(m, aS, aR)
	a = m.M
	D = eC
	goto a9
i:
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = g7
	goto ba
I:
	hb = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = he
	Fn1974(m, b+1952, b+1032, b+1016)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+1960))
	if W < 6 {
		goto j
	}
	i4 = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	if base.B2i32(W == 7)&base.B2i32(base.I32_trunc_sat_f64_u(i4) == 0) != 0 {
		goto j
	}
	if W|128 == 195 {
		goto j
	}
	bw = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bw
	bx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bx
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bx
	Fn1765(m, b+4096, b+1000, b+984)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = hi
	goto bb
J:
	ho = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hr
	Fn1974(m, l3, b+936, b+920)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto bc
l:
	o = float64(0)
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 37
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(aW)
	aX = C + aW
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(aX)+1824)))
	i7 = *(*float64)(unsafe.Add(a, uint32(aX)+1816))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = i7
	bD = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bD
	bE = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bC
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hy
	Fn2466(m, b+4096, b+856, b+840, b+824)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 37
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(aY)
	aZ = C + aY
	K = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+928)))
	cE = *(*float64)(unsafe.Add(a, uint32(aZ)+920))
	*(*float64)(unsafe.Add(a, uint32(l3))) = cE
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = base.I64_extend_i32_u(K) & 255
	if 1 < uint32((K+-1)&255) {
		goto be
	}
	cF = *(*float64)(unsafe.Add(a, uint32(l3)))
	cG = float64(0)
	if base.F64_gt(cF, cG)|base.F64_lt(cF, cG) == 1 {
		goto K
	}
L:
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = 0
bf:
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = hH
	if K&255 != 7 {
		goto bg
	}
	if base.I32_trunc_sat_f64_u(cE) == 0 {
		goto M
	}
bg:
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+1896))
	if eQ != 7 {
		goto bh
	}
	i8 = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	if base.I32_trunc_sat_f64_u(i8) == 0 {
		goto M
	}
bh:
	bH = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bH
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bI
	eR = *(*int32)(unsafe.Add(a, uint32(j)))
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hL
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hK
	Fn231(m, b+2032, eR, b+744, b+728, b+712)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
bi:
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = hN
	X = base.I32_wrap_i64(bv)
	if X < 6 {
		goto m
	}
	i9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(X == 7)&base.B2i32(base.I32_trunc_sat_f64_u(i9) == 0) != 0 {
		goto m
	}
	if X|128 == 195 {
		goto m
	}
	bJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bJ
	bK = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bK
	hO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hP
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bJ
	Fn1765(m, b+2032, b+696, b+680)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
bj:
	bL = 4680688619407540224
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bL
	bM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bM
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hT
	Fn1710(m, b+4096, b+664, b+648)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bN
	hU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = hU
	Y = base.I32_wrap_i64(bN)
	if Y < 6 {
		goto n
	}
	ja = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	if base.B2i32(Y == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ja) == 0) != 0 {
		goto n
	}
	if Y|128 == 195 {
		goto n
	}
	bO = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bO
	bP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bP
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bP
	Fn1765(m, b+4096, b+632, b+616)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = hY
bk:
	bQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bQ
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = h2
	bR = 4680689169163354112
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bQ
	Fn1710(m, b+1856, b+600, b+584)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = k
	O = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*uint8)(unsafe.Add(a, uint32(j)+32)) = uint8(O)
	if uint32(base.I32_wrap_i64(O)) < 3 {
		goto bl
	}
	Fn3723(m, l)
	a = m.M
bl:
	if ag != 67 {
		goto bm
	}
	u = base.I32_trunc_sat_f64_u(g)
	eX = *(*int32)(unsafe.Add(a, _consts[9]))
	if eX != u {
		goto bn
	}
	eY = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = eY
bn:
	eZ = *(*int32)(unsafe.Add(a, _consts[11]))
	if eZ != u {
		goto bo
	}
	e0 = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = e0
bo:
	e1 = *(*int32)(unsafe.Add(a, _consts[13]))
	if e1 != u {
		goto bp
	}
	e2 = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = e2
bp:
	e3 = *(*int32)(unsafe.Add(a, _consts[15]))
	if e3 != u {
		goto bq
	}
	e4 = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = e4
bq:
	e5 = *(*int32)(unsafe.Add(a, _consts[17]))
	if e5 != u {
		goto br
	}
	e6 = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = e6
br:
	e7 = *(*int32)(unsafe.Add(a, _consts[19]))
	if e7 != u {
		goto bs
	}
	e8 = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = e8
bs:
	e9 = *(*int32)(unsafe.Add(a, _consts[21]))
	if e9 != u {
		goto bt
	}
	fa = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = fa
bt:
	fb = *(*int32)(unsafe.Add(a, _consts[23]))
	if fb != u {
		goto bu
	}
	fc = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = fc
bu:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = g
bv:
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = h4
	fd = Fn3680(m, b+568)
	a = m.M
	if fd == 0 {
		goto o
	}
bw:
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = 0
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = h6
	a0 = Fn3786(m, b+552, 149680, 5)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_s(a0)
	if a0 == 0 {
		goto bx
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = h8
	fe = Fn3786(m, b+536, 149624, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_s(fe)
bx:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ai
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = h9
	if 1 < uint64(ai+-1) {
		goto by
	}
	aA = float64(0)
	cI = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	if base.F64_gt(cI, aA)|base.F64_lt(cI, aA) == 1 {
		goto N
	}
	B = 195
	e = aA
p:
	ig = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ig
	ih = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ih
	Fn3806(m, b+4096, b+472, 84560, 1548152)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aj
	Fn3806(m, b+4096, b+456, 84576, 1548224)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bV
	if B&-129 != 67 {
		goto O
	}
	w = base.I32_trunc_sat_f64_u(e)
	fy = *(*int32)(unsafe.Add(a, _consts[9]))
	if fy != w {
		goto bz
	}
	fz = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = fz
bz:
	fA = *(*int32)(unsafe.Add(a, _consts[11]))
	if fA != w {
		goto bA
	}
	fB = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = fB
bA:
	fC = *(*int32)(unsafe.Add(a, _consts[13]))
	if fC != w {
		goto bB
	}
	fD = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = fD
bB:
	fE = *(*int32)(unsafe.Add(a, _consts[15]))
	if fE != w {
		goto bC
	}
	fF = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = fF
bC:
	fG = *(*int32)(unsafe.Add(a, _consts[17]))
	if fG != w {
		goto bD
	}
	fH = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = fH
bD:
	fI = *(*int32)(unsafe.Add(a, _consts[19]))
	if fI != w {
		goto bE
	}
	fJ = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = fJ
bE:
	fK = *(*int32)(unsafe.Add(a, _consts[21]))
	if fK != w {
		goto bF
	}
	fL = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = fL
bF:
	fM = *(*int32)(unsafe.Add(a, _consts[23]))
	if fM != w {
		goto O
	}
	fN = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = fN
O:
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = -536561674141088
	bY = O + -1
	if 3 < uint64(bY) {
		goto q
	}
	switch base.I32_wrap_i64(bY) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto bG
	}
	bZ = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(bZ) {
		goto bH
	}
	b0 = bZ
bI:
	al = b0
P:
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = al
	b2 = A + -1
	if 3 < uint64(b2) {
		goto r
	}
	switch base.I32_wrap_i64(b2) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto bJ
	}
	b3 = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(b3) {
		goto bK
	}
	b4 = b3
bL:
	am = b4
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = am
	b6 = B + -1
	if 3 < uint64(b6) {
		goto s
	}
	switch base.I32_wrap_i64(b6) {
	default:
	case 1, 2:
		goto s
	case 3:
		goto bM
	}
	b7 = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(b7) {
		goto bN
	}
	b8 = b7
bO:
	an = b8
R:
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = an
	n = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	cb = ca + -1
	if 3 < uint64(cb) {
		goto t
	}
	switch base.I32_wrap_i64(cb) {
	default:
	case 1, 2:
		goto t
	case 3:
		goto bP
	}
	cc = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(cc) {
		goto bQ
	}
	cd = cc
bR:
	ao = cd
S:
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ao
	ii = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = in
	Fn2513(m, b+4096, b+440, b+424, b+408, 5, b+1544)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
bS:
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = at
	iy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = iy
	if 1 < uint64(at+-1) {
		goto bT
	}
	aC = float64(0)
	cK = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_gt(cK, aC)|base.F64_lt(cK, aC) == 1 {
		goto T
	}
	o = aC
	goto b
bd:
	if bB == 0 {
		goto k
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hw
	eL = Fn3680(m, b+872)
	a = m.M
	if eL != 0 {
		goto l
	}
	goto k
K:
	hC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hD
	Fn3806(m, b+4096, b+792, 5712, 1548080)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bF
	hE = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hF
	Fn232(m, b+2016, b+776, b+760)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	goto bf
be:
	if K&255 == 0 {
		goto L
	}
	hA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hB
	eN = Fn3680(m, b+808)
	a = m.M
	if eN == 0 {
		goto L
	}
	goto K
M:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = 0
	goto bi
m:
	hQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = hR
	goto bj
n:
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = h0
	goto bk
o:
	io = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = io
	ip = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ip
	Fn3806(m, b+4096, b+392, 84560, 1548296)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ap
	Fn3806(m, b+4096, b+376, 84576, 1548368)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ar
	cf = 4686582276610326528
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cf
	cg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ar
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ix
	Fn2507(m, b+4096, b+360, b+344, b+328, b+312, b+296, b+280)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	goto bS
bm:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = f
	if 1 < uint64(f+-1) {
		goto bU
	}
	cH = float64(0)
	if base.F64_gt(g, cH)|base.F64_lt(g, cH) == 1 {
		goto bw
	}
	goto o
bU:
	if f == 0 {
		goto o
	}
	goto bv
N:
	bT = 4686575679540559872
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bT
	bU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bU
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = id
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bU
	Fn3780(m, b+4096, b+504, b+488)
	a = m.M
	P = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = P
	ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ie
	aB = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	if P&-129 != 67 {
		goto U
	}
	v = base.I32_trunc_sat_f64_u(aB)
	fg = *(*int32)(unsafe.Add(a, _consts[9]))
	if fg != v {
		goto bV
	}
	fh = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = fh
bV:
	fi = *(*int32)(unsafe.Add(a, _consts[11]))
	if fi != v {
		goto bW
	}
	fj = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = fj
bW:
	fk = *(*int32)(unsafe.Add(a, _consts[13]))
	if fk != v {
		goto bX
	}
	fl = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = fl
bX:
	fm = *(*int32)(unsafe.Add(a, _consts[15]))
	if fm != v {
		goto bY
	}
	fn = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = fn
bY:
	fo = *(*int32)(unsafe.Add(a, _consts[17]))
	if fo != v {
		goto bZ
	}
	fp = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = fp
bZ:
	fq = *(*int32)(unsafe.Add(a, _consts[19]))
	if fq != v {
		goto b0
	}
	fr = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = fr
b0:
	fs = *(*int32)(unsafe.Add(a, _consts[21]))
	if fs != v {
		goto b1
	}
	ft = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = ft
b1:
	fu = *(*int32)(unsafe.Add(a, _consts[23]))
	if fu != v {
		goto U
	}
	fv = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = fv
U:
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = aB
	B = P
	e = aB
	goto p
by:
	cJ = float64(0)
	bS = 195
	if ai == 0 {
		B = bS
		e = cJ
		goto p
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ib
	ff = Fn3680(m, b+520)
	a = m.M
	if ff == 0 {
		B = bS
		e = cJ
		goto p
	}
	goto N
q:
	al = O<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto P
bG:
	if base.F64_ge(k, float64(0)) == 0 {
		goto b2
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto q
	}
b2:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto V
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto V
	}
	a3 = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
b3:
	al = base.I64_extend_i32_u(a3) | -2212217395085312
	goto P
bH:
	b0 = 9221120237041090560
	goto bI
V:
	fO = 0
	a1 = Fn3674(m, fO, 4)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, _consts[5]))
	Z = a1 + fP
	b1 = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(Z))) = base.F64_lt(k, float64(0))
	if uint64(b1) < 4294967296 {
		goto b4
	}
	a2 = 2
b5:
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = a2
	a3 = a1
	goto b3
b4:
	a2 = 1
	goto b5
r:
	am = A<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto Q
bJ:
	if base.F64_ge(i, float64(0)) == 0 {
		goto b6
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto r
	}
b6:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto W
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto W
	}
	a6 = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
b7:
	am = base.I64_extend_i32_u(a6) | -2212217395085312
	goto Q
bK:
	b4 = 9221120237041090560
	goto bL
W:
	fQ = 0
	a4 = Fn3674(m, fQ, 4)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, _consts[5]))
	aa = a4 + fR
	b5 = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(aa))) = base.F64_lt(i, float64(0))
	if uint64(b5) < 4294967296 {
		goto b8
	}
	a5 = 2
b9:
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = a5
	a6 = a4
	goto b7
b8:
	a5 = 1
	goto b9
s:
	an = B<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto R
bM:
	if base.F64_ge(e, float64(0)) == 0 {
		goto ca
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto s
	}
ca:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto X
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto X
	}
	a9 = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
cb:
	an = base.I64_extend_i32_u(a9) | -2212217395085312
	goto R
bN:
	b8 = 9221120237041090560
	goto bO
X:
	fS = 0
	a7 = Fn3674(m, fS, 4)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, _consts[5]))
	ab = a7 + fT
	b9 = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(ab))) = base.F64_lt(e, float64(0))
	if uint64(b9) < 4294967296 {
		goto cc
	}
	a8 = 2
cd:
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = a8
	a9 = a7
	goto cb
cc:
	a8 = 1
	goto cd
t:
	ao = ca<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto S
bP:
	if base.F64_ge(n, float64(0)) == 0 {
		goto ce
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto t
	}
ce:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto Y
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto Y
	}
	bc = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
cf:
	ao = base.I64_extend_i32_u(bc) | -2212217395085312
	goto S
bQ:
	cd = 9221120237041090560
	goto bR
Y:
	fU = 0
	ba = Fn3674(m, fU, 4)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, _consts[5]))
	ac = ba + fV
	ce = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(ac))) = base.F64_lt(n, float64(0))
	if uint64(ce) < 4294967296 {
		goto cg
	}
	bb = 2
ch:
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bb
	bc = ba
	goto cf
cg:
	bb = 1
	goto ch
T:
	iB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iC
	Fn3806(m, b+4096, b+248, 5712, 1548440)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ci
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ch
	*(*int64)(unsafe.Add(a, uint32(l2))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 2
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+1896))
	jb = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	aD = base.F64_convert_i32_u(base.B2i32(f2 == 7) & base.B2i32(base.I32_trunc_sat_f64_u(jb) == 0))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = aD
	cM = float64(0)
	if base.F64_gt(aD, cM)|base.F64_lt(aD, cM) != 0 {
		goto ci
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 2
	f3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	jc = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(base.B2i32(f3 == 7) & base.B2i32(base.I32_trunc_sat_f64_u(jc) == 0))
ci:
	au = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = au
	iD = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = iD
	if 1 < uint64(au+-1) {
		goto cj
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	cO = float64(0)
	if base.F64_gt(cN, cO)|base.F64_lt(cN, cO) != 1 {
		goto u
	}
Z:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aw
	iU = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = iU
	if 1 < uint64(aw+-1) {
		goto ck
	}
	aF = float64(0)
	cT = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if base.F64_gt(cT, aF)|base.F64_lt(cT, aF) != 1 {
		goto d
	}
	o = aF
	goto b
bT:
	cL = float64(0)
	if at == 0 {
		o = cL
		goto b
	}
	iz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = iA
	f0 = Fn3680(m, b+264)
	a = m.M
	if f0 == 0 {
		o = cL
		goto b
	}
	goto T
u:
	cP = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	if ck != 1 {
		goto cl
	}
	L = base.B2i32(cj == 1) & base.F64_eq(cP, cQ)
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_s(L)
	if L == 0 {
		goto cm
	}
	iK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iL
	Fn3806(m, b+4096, b+184, 145496, 1548512)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cl
	iM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iN
	Fn3806(m, b+4096, b+168, 145496, 1548584)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = av
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aE
	cR = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if cn != 1 {
		goto cn
	}
	N = base.B2i32(av == 1) & base.F64_eq(cR, aE)
v:
	cS = base.F64_convert_i32_s(N)
co:
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = cS
cm:
	iS = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = iT
	goto Z
cj:
	if au == 0 {
		goto u
	}
	iE = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = iF
	f4 = Fn3680(m, b+232)
	a = m.M
	if f4 != 0 {
		goto Z
	}
	goto u
cl:
	bd = base.I32_wrap_i64(cj)
	be = base.I32_wrap_i64(ck)
	if be&-129 != 67 {
		goto cp
	}
	if bd&-129 == 67 {
		iG = *(*int64)(unsafe.Add(a, uint32(b)+1896))
		*(*int64)(unsafe.Add(a, uint32(b)+224)) = iG
		iH = *(*int64)(unsafe.Add(a, uint32(b)+1888))
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = iH
		iI = *(*int64)(unsafe.Add(a, uint32(b)+2016))
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = iI
		iJ = *(*int64)(unsafe.Add(a, uint32(b)+2024))
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = iJ
		f5 = Fn3787(m, b+216, b+200)
		a = m.M
		L = f5
		goto aa
	}
cp:
	if be != bd {
		cS = float64(0)
		goto co
	}
	L = base.B2i32(base.I32_trunc_sat_f64_u(cP) == base.I32_trunc_sat_f64_u(cQ))
	goto aa
cn:
	bf = base.I32_wrap_i64(av)
	bg = base.I32_wrap_i64(cn)
	if bg&-129 != 67 {
		goto cq
	}
	if bf&-129 == 67 {
		iO = *(*int64)(unsafe.Add(a, uint32(b)+1944))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = iO
		iP = *(*int64)(unsafe.Add(a, uint32(b)+1936))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = iP
		iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = iQ
		iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = iR
		f8 = Fn3787(m, b+152, b+136)
		a = m.M
		N = f8
		goto v
	}
cq:
	if bg != bf {
		N = 0
		goto v
	}
	N = base.B2i32(base.I32_trunc_sat_f64_u(cR) == base.I32_trunc_sat_f64_u(aE))
	goto v
d:
	ga = 0
	gb = *(*int32)(unsafe.Add(a, _consts[28]))
	bh = Fn3674(m, ga, 6)
	a = m.M
	gc = *(*int32)(unsafe.Add(a, _consts[5]))
	bi = bh + gc
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(bi))) = gb + 353
	co = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = co
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(bh)
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = d
	gd = *(*int32)(unsafe.Add(a, uint32(j)))
	iX = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iY
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = co
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iZ
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	Fn488(m, b+4096, gd, b+104, b+88, b+72, b+56, b+40, b+24, b+8)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	goto l
ck:
	if aw == 0 {
		goto d
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iW
	f9 = Fn3680(m, b+120)
	a = m.M
	if f9 != 0 {
		goto l
	}
	goto d
	goto d
}
func Fn390(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cY, b, cZ, c0, d, aH, aI, ac, J, c1, c2, c3, c4, g, c5, aJ int32
	var c6, aK, c7, e, K, ad, c8, c9, L, N, da, db, dc, E, O, dd int32
	var de, df, aL, aM, dg, dh, di, aN, dj, aO, dk, dl, aP, dm, dn, do int32
	var aQ, dp, aR, dq, dr, aS, ds, dt, du, dv, aT, aU, ae, aV, p, aW int32
	var af, dw, dx, dy, dz, dA, dB, dC, dD, h, dE, dF, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, aX, aY, dV, P, i int32
	var dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb int32
	var ec, ed, ee, aZ, ef, eg, eh, ei, a0, a1, ag, a2, ah, ej, ek, el int32
	var em, en, eo, ep, eq, er, es, a3, a4, a5, et, eu, ev, ew, ex, ey int32
	var Q, A, ez, eA, eB, eC, eD, a6, q, a7, ai, eE, eF, eG, eH, eI int32
	var eJ, eK, a8, r, a9, aj, eL, eM, eN, eO, eP, eQ, eR, ba, bb, ak int32
	var bc, bd, s, be, al, eS, eT, eU, eV, eW, eX, eY, eZ, R, e0, e1 int32
	var e2, e3, e4, e5, e6, e7, e8, bf, bg, am, bh, t, bi, an, e9, fa int32
	var fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, ao, bj, fn, j int32
	var fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD int32
	var fE, k, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS int32
	var fT, fU, bk, bl, ap, S, fV, fW, fX, T, aq, bm, bn, ar, U, fY int32
	var fZ, f0, F, G, bo, f1, f2, l, f3, f4, f5, f6, f7, f8, f9, ga int32
	var gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, bp, gp, bq int32
	var V, gq, gr, W, as, gs, gt, gu int32
	var c, br, at, gv, gw, gx, bs, gy, gz, gA, bt, gB, gC, gD, gE, gF int64
	var gG, gH, gI, gJ, gK, gL, gM, gN, bu, gO, gP, bv, gQ, gR, gS, gT int64
	var gU, u, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8 int64
	var g9, ha, bw, bx, hb, by, hc, hd, he, hf, n, hg, bz, bA, hh, hi int64
	var hj, hk, bB, hl, hm, bC, hn, ho, bD, hp, hq, bE, hr, hs, ht, hu int64
	var hv, bF, v, bG, bH, hw, bI, hx, hy, hz, hA, hB, bJ, bK, hC, hD int64
	var hE, hF, bL, bM, hG, hH, hI, hJ, bN, bO, bP, hK, hL, hM, hN, hO int64
	var bQ, hP, bR, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2 int64
	var h3, h4, h5, au, h6, h7, h8, h9, ia, ib, H, bS, bT, ic, id, bU int64
	var ie, ig, ih, ii, ij, w, ik, il, im, in, io, ip, iq, ir, is, it int64
	var iu, iv, iw, ix, iy, iz, iA, iB, bV, bW, iC, bX, iD, iE, iF, iG int64
	var iH, bY, x, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU int64
	var iV, iW, iX, iY, iZ, bZ, b0, i0, b1, i1, i2, i3, i4, i5, i6, i7 int64
	var y, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm int64
	var jn, jo, jp, b2, b3, jq, b4, jr, js, jt, ju, jv, av, jw, jx, jy int64
	var jz, jA, jB, jC, jD, jE, aw, jF, jG, jH, jI, jJ, b5, jK, jL, b6 int64
	var jM, jN, b7, b8, ax, ay, b9, ca, jO, jP, cb, jQ, jR, jS, jT, z int64
	var jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9 int64
	var ka, kb, cc, cd, kc, ce, kd, ke, kf, kg, kh, az, ki, kj, kk, aA int64
	var kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA int64
	var kB, kC, kD, X, aB, kE, kF, aC, Y, cf, kG, kH, kI, kJ, kK, kL int64
	var kM, kN, cg, ch, Z, ci, cj, kO, kP, kQ, kR, kS, kT, kU, ck, kV int64
	var kW, cl, cm, kX, kY, cn, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8 int64
	var k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo int64
	var lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, co int64
	var lB, lC, cp, cq, lD, cr, cs, lE, ct, cu, lF, lG, o, cv, lH, cw float64
	var aa, cx, cy, lI, cz, cA, lJ, cB, lK, lL, cC, lM, lN, cD, cE, lO float64
	var f, lP, lQ, lR, B, lS, C, lT, cF, cG, cH, aD, cI, cJ, cK, cL float64
	var cM, cN, cO, cP, D, lU, cQ, cR, cS, cT, lV, cU, aE, ab, aF, aG float64
	var cV, lW, cW, lX, I, lY, cX float64
	_, _ = dD, ez
	cY = m.G0
	b = cY - 4544
	m.G0 = b
	if 33030144 <= uint32(b+2480) {
		goto C
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(cZ-(b+2480)) < 131073 {
		goto C
	}
	Fn1427(m, b+2480)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
C:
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
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<1)+uint32(_consts[1]))))
	ac = aH * 12
	J = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[2])))
	c1 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[3])))
	if uint32(c1) <= uint32(J) {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[2]))) = J + aI
	c2 = *(*int32)(unsafe.Add(a, _consts[4]))
	c3 = 37
	*(*uint8)(unsafe.Add(a, uint32(c2+int32(uint32(J)>>4)))) = uint8(c3)
	g = J
aj:
	c5 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(c5+g))) = l1
	aJ = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[5]))
	aK = c6 + g + aJ
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aK)+16)) = uint8(aJ)
	c7 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(c7+g)+4)) = 1
	e = d + g
	lB = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = lB
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(br)
	if uint32(base.I32_wrap_i64(br)) < 3 {
		goto ak
	}
	Fn3723(m, g)
	a = m.M
ak:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = d + K
	at = int64(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[30]))))
	if at == 7 {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 2
	lC = *(*float64)(unsafe.Add(a, uint32(ad)+uint32(_consts[31])))
	cq = lC
am:
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = at
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_convert_i32_u(K)
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = at
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gx
	Fn391(m, b+4528, K, b+1872, b+1856)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(e)))
	L = c9
an:
	N = d + L
	da = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[32]))))
	if da == 7 {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 2
	lD = *(*float64)(unsafe.Add(a, uint32(N)+uint32(_consts[33])))
	cs = lD
ap:
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[32]))))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bs
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = gA
	Fn391(m, b+4528, L, b+1840, b+1824)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(e)))
	E = dc
aq:
	O = d + E
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[34]))))
	if dd == 7 {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 2
	lE = *(*float64)(unsafe.Add(a, uint32(O)+uint32(_consts[35])))
	cu = lE
as:
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_convert_i32_u(E)
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[34]))))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bt
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gD
	Fn391(m, b+4528, E, b+1808, b+1792)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = df
at:
	aM = d + aL
	gE = int64(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[36]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = gE
	lF = *(*float64)(unsafe.Add(a, uint32(aM)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = lF
	dg = *(*int32)(unsafe.Add(a, uint32(b)+2424))
	if dg == 6 {
		goto au
	}
	dh = 0
	di = *(*int32)(unsafe.Add(a, _consts[28]))
	aN = Fn3674(m, dh, 6)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, _consts[5]))
	aO = aN + dj
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(aO))) = di + 1117
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(aN)
au:
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gI
	Fn2491(m, b+4528, b+1776, b+1760)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(e)))
	aP = d + dl
	gJ = int64(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[38]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = gJ
	lG = *(*float64)(unsafe.Add(a, uint32(aP)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = lG
	dm = *(*int32)(unsafe.Add(a, uint32(b)+2424))
	if dm == 6 {
		goto av
	}
	dn = 0
	do = *(*int32)(unsafe.Add(a, _consts[28]))
	aQ = Fn3674(m, dn, 6)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, _consts[5]))
	aR = aQ + dp
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(aR))) = do + 1117
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(aQ)
av:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gN
	Fn2491(m, b+4528, b+1744, b+1728)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = 0
	o = float64(0)
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 1
	dr = *(*int32)(unsafe.Add(a, uint32(e)))
	aS = d + dr
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[40]))))
	cv = *(*float64)(unsafe.Add(a, uint32(aS)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bu
	if bu != 72 {
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 1
	ds = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(cv))))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(ds)
ay:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	bv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bv
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if gQ != bv {
		goto az
	}
	lH = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	if base.F64_lt(o, lH) != 0 {
		goto D
	}
d:
	ee = *(*int32)(unsafe.Add(a, uint32(e)))
	aZ = d + ee
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[40]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bD
	cA = *(*float64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = cA
	if bD != 72 {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 1
	ef = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(cA))))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_convert_i32_u(ef)
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = 0
	bE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bE
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	if hr != bE {
		goto aC
	}
	lJ = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	if base.F64_gt(lJ, float64(0)) != 0 {
		goto E
	}
f:
	h4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = h5
	Fn3806(m, b+4528, b+1520, 156784, 1237976)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = au
	lN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = lN
	if 1 < uint64(au+-1) {
		goto aD
	}
	cD = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	cE = float64(0)
	if base.F64_gt(cD, cE)|base.F64_lt(cD, cE) != 1 {
		goto g
	}
F:
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ib
	Fn3806(m, b+4528, b+1488, 161928, 1238048)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = H
	bS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = bS
	if H == 0 {
		goto h
	}
	if H != 7 {
		goto aE
	}
	lO = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	if base.I32_trunc_sat_f64_u(lO) == 0 {
		goto h
	}
aE:
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = 0
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	bT = H
	f = float64(0)
aF:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	A = base.I32_wrap_i64(bT)
	ez = base.B2i32(A != 72)
	if A != 72 {
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 1
	lP = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	eA = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(lP))))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_convert_i32_u(eA)
aH:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = f
	bU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bU
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	if ie != bU {
		goto aI
	}
	lQ = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	if base.F64_lt(f, lQ) != 0 {
		goto G
	}
h:
	co = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = co
	*(*int64)(unsafe.Add(a, uint32(l0))) = co
	m.G0 = b + 4544
	return
a:
	return
ai:
	c4 = Fn3696(m, aI, 37)
	a = m.M
	g = c4
	goto aj
al:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 2
	cp = *(*float64)(unsafe.Add(a, uint32(ad)+uint32(_consts[31])))
	if base.I32_trunc_sat_f64_u(cp) == 0 {
		L = K
		goto an
	}
	cq = cp
	goto am
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 2
	cr = *(*float64)(unsafe.Add(a, uint32(N)+uint32(_consts[33])))
	if base.I32_trunc_sat_f64_u(cr) == 0 {
		E = L
		goto aq
	}
	cs = cr
	goto ap
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 2
	ct = *(*float64)(unsafe.Add(a, uint32(O)+uint32(_consts[35])))
	if base.I32_trunc_sat_f64_u(ct) == 0 {
		aL = E
		goto at
	}
	cu = ct
	goto as
aJ:
	Fn3694(m, 42, 85048)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gP
	Fn2465(m, b+2432, b+1712)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto ay
D:
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 37
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = base.F64_convert_i32_u(aT)
	aU = d + aT
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[40]))))
	cw = *(*float64)(unsafe.Add(a, uint32(aU)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = base.I64_extend_i32_u(ae)
	if ae != 72 {
		goto aK
	}
	if base.F64_gt(o, float64(-1)) == 0 {
		goto H
	}
	if base.F64_lt(o, float64(4.294967296e+09)) == 0 {
		goto H
	}
	p = base.I32_trunc_sat_f64_u(o)
aL:
	if 2147483646 < uint32(p) {
		goto I
	}
	if base.F64_ne(o, base.F64_convert_i32_u(p)) != 0 {
		goto I
	}
	aW = base.I32_trunc_sat_f64_u(cw)
	af = d + aW
	dw = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(dw) <= uint32(p) {
		goto i
	}
	dx = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if uint32(dx) <= uint32(p) {
		goto i
	}
	dy = *(*int32)(unsafe.Add(a, uint32(af)+4))
	u = *(*int64)(unsafe.Add(a, uint32(d+dy+p<<3)))
	if u == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(u) {
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
j:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bx
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = hb
	if base.I32_wrap_i64(bx) != 0 {
		goto aN
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u(aW)
	by = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = by
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hc
	Fn2157(m, b+2320, b+80, p)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
aN:
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = he
k:
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = hf
	n = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = n
	aa = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	dD = base.B2i32(n&-129 != 67)
	if n&-129 != 67 {
		goto J
	}
	h = base.I32_trunc_sat_f64_u(aa)
	dE = *(*int32)(unsafe.Add(a, _consts[9]))
	if dE != h {
		goto aO
	}
	dF = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = dF
aO:
	dG = *(*int32)(unsafe.Add(a, _consts[11]))
	if dG != h {
		goto aP
	}
	dH = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = dH
aP:
	dI = *(*int32)(unsafe.Add(a, _consts[13]))
	if dI != h {
		goto aQ
	}
	dJ = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = dJ
aQ:
	dK = *(*int32)(unsafe.Add(a, _consts[15]))
	if dK != h {
		goto aR
	}
	dL = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = dL
aR:
	dM = *(*int32)(unsafe.Add(a, _consts[17]))
	if dM != h {
		goto aS
	}
	dN = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = dN
aS:
	dO = *(*int32)(unsafe.Add(a, _consts[19]))
	if dO != h {
		goto aT
	}
	dP = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = dP
aT:
	dQ = *(*int32)(unsafe.Add(a, _consts[21]))
	if dQ != h {
		goto aU
	}
	dR = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = dR
aU:
	dS = *(*int32)(unsafe.Add(a, _consts[23]))
	if dS != h {
		goto J
	}
	dT = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = dT
J:
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hg
	Fn3806(m, b+2352, b+64, 158600, 1235744)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cx = *(*float64)(unsafe.Add(a, uint32(l2)))
	cy = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if bA != 1 {
		goto aV
	}
	P = base.B2i32(bz == 1) & base.F64_eq(cy, cx)
K:
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_convert_i32_s(P)
	if P == 0 {
		goto L
	}
	if n&-129 != 67 {
		goto M
	}
	i = base.I32_trunc_sat_f64_u(aa)
	dW = *(*int32)(unsafe.Add(a, _consts[9]))
	if dW != i {
		goto aW
	}
	dX = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = dX
aW:
	dY = *(*int32)(unsafe.Add(a, _consts[11]))
	if dY != i {
		goto aX
	}
	dZ = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = dZ
aX:
	d0 = *(*int32)(unsafe.Add(a, _consts[13]))
	if d0 != i {
		goto aY
	}
	d1 = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = d1
aY:
	d2 = *(*int32)(unsafe.Add(a, _consts[15]))
	if d2 != i {
		goto aZ
	}
	d3 = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = d3
aZ:
	d4 = *(*int32)(unsafe.Add(a, _consts[17]))
	if d4 != i {
		goto a0
	}
	d5 = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = d5
a0:
	d6 = *(*int32)(unsafe.Add(a, _consts[19]))
	if d6 != i {
		goto a1
	}
	d7 = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = d7
a1:
	d8 = *(*int32)(unsafe.Add(a, _consts[21]))
	if d8 != i {
		goto a2
	}
	d9 = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = d9
a2:
	ea = *(*int32)(unsafe.Add(a, _consts[23]))
	if ea != i {
		goto M
	}
	eb = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = eb
M:
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = n
	if base.I32_wrap_i64(n) == 0 {
		goto aJ
	}
	bB = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bB
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hm
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bC
	*(*int64)(unsafe.Add(a, uint32(b))) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bB
	Fn1559(m, b+2304, b+16, 158600, b, 1235816, 1)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
L:
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ho
	lI = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	cz = base.F64_add(lI, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = cz
	o = cz
	goto aw
az:
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gU
	du = Fn3800(m, b+1696, b+1680)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if du != -1 {
		goto d
	}
	goto D
i:
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bw
	goto j
aK:
	if ae&127 != 67 {
		goto a3
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g2
	Fn1679(m, b+4528, b+144, b+128)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = g4
	goto k
H:
	if base.F64_gt(o, float64(0)) != 0 {
		goto a4
	}
	aV = 0
a5:
	p = aV
	goto aL
a4:
	aV = -1
	goto a5
I:
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gY
	Fn2471(m, b+2336, b+112, b+96)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto k
aM:
	if u&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto j
a3:
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g8
	Fn2471(m, b+4528, b+176, b+160)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = ha
	goto k
aV:
	aX = base.I32_wrap_i64(bz)
	aY = base.I32_wrap_i64(bA)
	if aY&-129 != 67 {
		goto a6
	}
	if aX&-129 == 67 {
		hh = *(*int64)(unsafe.Add(a, uint32(b)+2360))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = hh
		hi = *(*int64)(unsafe.Add(a, uint32(b)+2352))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = hi
		hj = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = hj
		hk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = hk
		dV = Fn3787(m, b+48, b+32)
		a = m.M
		P = dV
		goto K
	}
a6:
	if aY != aX {
		*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 2
		*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 0
		goto L
	}
	P = base.B2i32(base.I32_trunc_sat_f64_u(cy) == base.I32_trunc_sat_f64_u(cx))
	goto K
aA:
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = hq
	Fn2465(m, b+2448, b+1664)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	goto aB
E:
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 37
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(a0)
	a1 = d + a0
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[40]))))
	cB = *(*float64)(unsafe.Add(a, uint32(a1)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = base.I64_extend_i32_u(ag)
	if ag != 72 {
		goto a7
	}
	a2 = base.I32_trunc_sat_f64_u(cB)
	ah = d + a2
	ej = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ej == 0 {
		goto a8
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if ek != 0 {
		goto a9
	}
a8:
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bF
e:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bH
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = hw
	if base.I32_wrap_i64(bH) != 0 {
		goto ba
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(a2)
	bI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bI
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = hx
	Fn2157(m, b+4528, b+1552, 0)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = hz
ba:
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = hB
N:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bN
	Fn3806(m, b+4528, b+1536, 158600, 1235888)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bP
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = hK
	if base.I32_wrap_i64(bP) != 7 {
		goto f
	}
	lK = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	if base.I32_trunc_sat_f64_u(lK) != 0 {
		goto f
	}
	eq = *(*int32)(unsafe.Add(a, uint32(e)))
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hM
	Fn392(m, b+4528, eq, b+272)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hO
	Fn3806(m, b+4528, b+256, 158600, 1237904)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bQ
	hP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = hP
	if base.I32_wrap_i64(bQ) == 7 {
		goto bb
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 0
	goto d
aC:
	hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = hv
	eh = Fn3800(m, b+1648, b+1632)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if eh != -1 {
		goto f
	}
	goto E
a7:
	if ag&127 != 67 {
		goto bc
	}
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bJ
	bK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bK
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bK
	Fn1679(m, b+4528, b+1584, b+1568)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = hF
	goto N
a9:
	el = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	v = *(*int64)(unsafe.Add(a, uint32(d+el)))
	if v == 0 {
		bG = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bG
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bG
		goto e
	}
	if !(18444492273895866367 < uint64(v)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = v
		goto e
	}
	if v&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto e
bc:
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bL
	bM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bM
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = hH
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bM
	Fn2471(m, b+4528, b+1616, b+1600)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = hJ
	goto N
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 2
	lL = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	a3 = base.I32_trunc_sat_f64_u(lL)
	if a3 != 0 {
		goto bd
	}
	cC = float64(1)
be:
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = cC
	if a3 != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(a4)
	a5 = d + a4
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[40]))))
	lM = *(*float64)(unsafe.Add(a, uint32(a5)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = lM
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bR
	if bR != 72 {
		goto bf
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hR
	Fn1929(m, b+4528, b+192)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = hT
bg:
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = h3
	goto d
bd:
	cC = float64(0)
	goto be
bf:
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hV
	Fn3806(m, b+2224, b+240, 229432, 1678760)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hZ
	Fn2475(m, b+4528, b+224, b+208)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = h1
	goto bg
g:
	h8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = h9
	goto F
aD:
	if au == 0 {
		goto g
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = h7
	ex = Fn3680(m, b+1504)
	a = m.M
	if ex != 0 {
		goto F
	}
	goto g
bh:
	Fn3694(m, 42, 85048)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = id
	Fn2465(m, b+2464, b+1472)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	goto aH
G:
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = f
	if A != 72 {
		goto bi
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto O
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto O
	}
	q = base.I32_trunc_sat_f64_u(f)
bj:
	if 2147483646 < uint32(q) {
		goto P
	}
	if base.F64_ne(f, base.F64_convert_i32_u(q)) != 0 {
		goto P
	}
	lR = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	a7 = base.I32_trunc_sat_f64_u(lR)
	ai = d + a7
	eE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if uint32(eE) <= uint32(q) {
		goto l
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if uint32(eF) <= uint32(q) {
		goto l
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	w = *(*int64)(unsafe.Add(a, uint32(d+eG+q<<3)))
	if w == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(w) {
		goto bk
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = w
m:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bW
	iC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = iC
	if base.I32_wrap_i64(bW) != 0 {
		goto bl
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(a7)
	bX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bX
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = iD
	Fn2157(m, b+2384, b+1328, q)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
bl:
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = iF
n:
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = iH
	bY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bY
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = f
	B = base.F64_add(f, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = B
	if A != 72 {
		goto bm
	}
	if base.F64_gt(B, float64(-1)) == 0 {
		goto Q
	}
	if base.F64_lt(B, float64(4.294967296e+09)) == 0 {
		goto Q
	}
	r = base.I32_trunc_sat_f64_u(B)
bn:
	if 2147483646 < uint32(r) {
		goto R
	}
	if base.F64_ne(B, base.F64_convert_i32_u(r)) != 0 {
		goto R
	}
	lS = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	a9 = base.I32_trunc_sat_f64_u(lS)
	aj = d + a9
	eL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(eL) <= uint32(r) {
		goto o
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if uint32(eM) <= uint32(r) {
		goto o
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	x = *(*int64)(unsafe.Add(a, uint32(d+eN+r<<3)))
	if x == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(x) {
		goto bo
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = x
p:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = b0
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = i0
	if base.I32_wrap_i64(b0) != 0 {
		goto bp
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(a9)
	b1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = b1
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = i1
	Fn2157(m, b+4528, b+1216, r)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = i3
bp:
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = i5
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 37
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_convert_i32_u(ba)
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = i7
	bb = d + ba
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+1232)))
	C = *(*float64)(unsafe.Add(a, uint32(bb)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = base.I64_extend_i32_u(ak) & 255
	bc = *(*int32)(unsafe.Add(a, uint32(b)+2296))
	if bc != 72 {
		goto bq
	}
	if ak&255 != 1 {
		goto r
	}
	if base.F64_gt(C, float64(-1)) == 0 {
		goto S
	}
	if base.F64_lt(C, float64(4.294967296e+09)) == 0 {
		goto S
	}
	s = base.I32_trunc_sat_f64_u(C)
br:
	if 2147483646 < uint32(s) {
		goto T
	}
	if base.F64_ne(C, base.F64_convert_i32_u(s)) != 0 {
		goto T
	}
	lT = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	be = base.I32_trunc_sat_f64_u(lT)
	al = d + be
	eS = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(eS) <= uint32(s) {
		goto s
	}
	eT = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if uint32(eT) <= uint32(s) {
		goto s
	}
	eU = *(*int32)(unsafe.Add(a, uint32(al)+4))
	y = *(*int64)(unsafe.Add(a, uint32(d+eU+s<<3)))
	if y == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(y) {
		goto bs
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = y
t:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = b3
	jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = jq
	if base.I32_wrap_i64(b3) != 0 {
		goto bt
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(be)
	b4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = b4
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = jr
	Fn2157(m, b+4528, b+1104, s)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	js = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = jt
bt:
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = jv
u:
	av = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = av
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = jw
	if 1 < uint64(av+-1) {
		goto bu
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	cG = float64(0)
	if base.F64_gt(cF, cG)|base.F64_lt(cF, cG) != 1 {
		goto v
	}
U:
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = jA
	R = *(*int32)(unsafe.Add(a, uint32(b)+2280))
	if R != 33 {
		goto bv
	}
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = jC
	Fn1896(m, b+2048, b+1072)
	a = m.M
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = jE
	e0 = Fn3786(m, b+1056, 26696, 8)
	a = m.M
	aD = base.F64_convert_i32_s(e0)
bw:
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = aD
	if base.F64_eq(aD, float64(0)) != 0 {
		goto bx
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aw
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = jF
	if 1 < uint64(aw+-1) {
		goto by
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	cJ = float64(0)
	if base.F64_gt(cI, cJ)|base.F64_lt(cI, cJ) != 1 {
		goto w
	}
b:
	lY = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	cX = base.F64_add(lY, float64(3))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = cX
	lA = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	bT = lA
	f = cX
	goto aF
aI:
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ij
	eC = Fn3800(m, b+1456, b+1440)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	if eC != -1 {
		goto h
	}
	goto G
l:
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bV
	goto m
bi:
	if A&-129 != 67 {
		goto bz
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = it
	Fn1679(m, b+4528, b+1392, b+1376)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = iv
	goto n
O:
	if base.F64_gt(f, float64(0)) != 0 {
		goto bA
	}
	a6 = 0
bB:
	q = a6
	goto bj
bA:
	a6 = -1
	goto bB
P:
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = in
	Fn2471(m, b+4528, b+1360, b+1344)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = ip
	goto n
bk:
	if w&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto m
bz:
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = iz
	Fn2471(m, b+4528, b+1424, b+1408)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	iA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = iB
	goto n
o:
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bZ
	goto p
bm:
	if A&-129 != 67 {
		goto bC
	}
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = iR
	Fn1679(m, b+4528, b+1280, b+1264)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	iS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = iT
	goto q
Q:
	if base.F64_gt(B, float64(0)) != 0 {
		goto bD
	}
	a8 = 0
bE:
	r = a8
	goto bn
bD:
	a8 = -1
	goto bE
R:
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = iL
	Fn2471(m, b+4528, b+1248, b+1232)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = iN
	goto q
bo:
	if x&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto p
bC:
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = iX
	Fn2471(m, b+4528, b+1312, b+1296)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = iZ
	goto q
s:
	b2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = b2
	goto t
r:
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = jn
	Fn2471(m, b+4528, b+1168, b+1152)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	jo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = jp
	goto u
bq:
	if bc&-129 != 67 {
		goto r
	}
	if ak&255 != 1 {
		goto r
	}
	je = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = jh
	Fn1679(m, b+4528, b+1200, b+1184)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = jj
	goto u
S:
	if base.F64_gt(C, float64(0)) != 0 {
		goto bF
	}
	bd = 0
bG:
	s = bd
	goto br
bF:
	bd = -1
	goto bG
T:
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = jb
	Fn2471(m, b+4528, b+1136, b+1120)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = jd
	goto u
bs:
	if y&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto t
v:
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = 0
	goto U
bu:
	if av == 0 {
		goto v
	}
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = jy
	eZ = Fn3680(m, b+1088)
	a = m.M
	if eZ != 0 {
		goto U
	}
	goto v
bv:
	if R == 6 {
		goto bH
	}
	cH = float64(0)
bI:
	aD = cH
	goto bw
bH:
	cH = float64(1)
	goto bI
bx:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if 1 < uint64(b5+-1) {
		goto bJ
	}
	cK = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	cL = float64(0)
	if base.F64_gt(cK, cL)|base.F64_lt(cK, cL) == 1 {
		goto V
	}
	goto b
w:
	e2 = *(*int32)(unsafe.Add(a, uint32(e)))
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jJ
	Fn393(m, b+4528, e2, b+288)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	goto b
by:
	if aw == 0 {
		goto w
	}
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = jH
	e1 = Fn3680(m, b+304)
	a = m.M
	if e1 != 0 {
		goto b
	}
	goto w
V:
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 0
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if 1 < uint64(b6+-1) {
		goto bK
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	cN = float64(0)
	if base.F64_gt(cM, cN)|base.F64_lt(cM, cN) == 1 {
		goto W
	}
c:
	ku = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = kv
	Fn3806(m, b+4528, b+752, 101344, 1238480)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = kx
	ao = b + 2432
bL:
	ky = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = kz
bM:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+2248))
	if bj != 33 {
		goto bN
	}
	kA = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = kB
	Fn1896(m, b+1968, b+736)
	a = m.M
	kC = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = kD
	fn = Fn3786(m, b+720, 26696, 8)
	a = m.M
	aE = base.F64_convert_i32_s(fn)
bO:
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = aE
	if base.F64_eq(aE, float64(0)) != 0 {
		goto bP
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	X = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if X&-129 != 67 {
		goto bQ
	}
	j = base.I32_trunc_sat_f64_u(ab)
	fo = *(*int32)(unsafe.Add(a, _consts[9]))
	if fo != j {
		goto bR
	}
	fp = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = fp
bR:
	fq = *(*int32)(unsafe.Add(a, _consts[11]))
	if fq != j {
		goto bS
	}
	fr = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = fr
bS:
	fs = *(*int32)(unsafe.Add(a, _consts[13]))
	if fs != j {
		goto bT
	}
	ft = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = ft
bT:
	fu = *(*int32)(unsafe.Add(a, _consts[15]))
	if fu != j {
		goto bU
	}
	fv = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = fv
bU:
	fw = *(*int32)(unsafe.Add(a, _consts[17]))
	if fw != j {
		goto bV
	}
	fx = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = fx
bV:
	fy = *(*int32)(unsafe.Add(a, _consts[19]))
	if fy != j {
		goto bW
	}
	fz = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = fz
bW:
	fA = *(*int32)(unsafe.Add(a, _consts[21]))
	if fA != j {
		goto bX
	}
	fB = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = fB
bX:
	fC = *(*int32)(unsafe.Add(a, _consts[23]))
	if fC != j {
		goto bY
	}
	fD = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = fD
bY:
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = ab
bZ:
	cl = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cl
	cm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cm
	kX = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = kY
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cm
	Fn1974(m, b+4528, b+512, b+496)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cn
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = kZ
	if base.I32_wrap_i64(cn) == 1 {
		goto X
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b)+2408))
	if gm == 0 {
		goto bh
	}
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k5
	Fn1764(m, b+4528, b+480, b+464, b+448)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = k7
	W = b + 2224
Y:
	lu = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = lv
	as = b + 2320
b0:
	lw = *(*int64)(unsafe.Add(a, uint32(as)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = lx
	gs = *(*int32)(unsafe.Add(a, uint32(e)))
	ly = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = lz
	Fn393(m, b+4528, gs, b+320)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	goto b
bJ:
	if b5 == 0 {
		goto b
	}
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = jL
	e4 = Fn3680(m, b+1040)
	a = m.M
	if e4 == 0 {
		goto b
	}
	goto V
W:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = b7
	Fn3806(m, b+4528, b+1008, 162000, 1238336)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ay
	b9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b9
	ca = 4683048171360747520
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ax
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = jP
	Fn2464(m, b+2032, b+992, b+976, b+960)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	if 1 < uint64(cb+-1) {
		goto b1
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	cP = float64(0)
	if base.F64_gt(cO, cP)|base.F64_lt(cO, cP) != 1 {
		goto c
	}
b2:
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 37
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(bf)
	jS = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = jT
	bg = d + bf
	am = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+1232)))
	D = *(*float64)(unsafe.Add(a, uint32(bg)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = base.I64_extend_i32_u(am) & 255
	if R != 72 {
		goto b3
	}
	if am&255 != 1 {
		goto x
	}
	if base.F64_gt(D, float64(-1)) == 0 {
		goto Z
	}
	if base.F64_lt(D, float64(4.294967296e+09)) == 0 {
		goto Z
	}
	t = base.I32_trunc_sat_f64_u(D)
b4:
	if 2147483646 < uint32(t) {
		goto aa
	}
	if base.F64_ne(D, base.F64_convert_i32_u(t)) != 0 {
		goto aa
	}
	lU = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	bi = base.I32_trunc_sat_f64_u(lU)
	an = d + bi
	e9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if uint32(e9) <= uint32(t) {
		goto y
	}
	fa = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if uint32(fa) <= uint32(t) {
		goto y
	}
	fb = *(*int32)(unsafe.Add(a, uint32(an)+4))
	z = *(*int64)(unsafe.Add(a, uint32(d+fb+t<<3)))
	if z == 0 {
		goto y
	}
	if 18444492273895866367 < uint64(z) {
		goto b5
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = z
z:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cd
	kc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = kc
	if base.I32_wrap_i64(cd) != 0 {
		goto b6
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(bi)
	ce = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ce
	kd = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = kd
	Fn2157(m, b+4528, b+832, t)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = kf
b6:
	kg = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = kh
A:
	az = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = az
	ki = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = ki
	if 1 < uint64(az+-1) {
		goto b7
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	cR = float64(0)
	if base.F64_gt(cQ, cR)|base.F64_lt(cQ, cR) != 1 {
		goto B
	}
ab:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aA
	kl = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = kl
	if 1 < uint64(aA+-1) {
		goto b8
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	cT = float64(0)
	if base.F64_gt(cS, cT)|base.F64_lt(cS, cT) == 1 {
		goto ac
	}
ad:
	fj = *(*int32)(unsafe.Add(a, uint32(e)))
	ks = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = kt
	Fn394(m, b+1984, fj, b+768)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	fl = *(*int32)(unsafe.Add(a, uint32(b)+1992))
	if fl != 7 {
		goto b
	}
	lV = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	if base.I32_trunc_sat_f64_u(lV) == 0 {
		goto bM
	}
	goto b
bK:
	if b6 == 0 {
		goto c
	}
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = jN
	e5 = Fn3680(m, b+1024)
	a = m.M
	if e5 == 0 {
		goto c
	}
	goto W
b1:
	if cb == 0 {
		goto c
	}
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = jR
	e8 = Fn3680(m, b+944)
	a = m.M
	if e8 == 0 {
		goto c
	}
	goto b2
y:
	cc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cc
	goto z
x:
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = j9
	Fn2471(m, b+4528, b+896, b+880)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = kb
	goto A
b3:
	if R&-129 != 67 {
		goto x
	}
	if am&255 != 1 {
		goto x
	}
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = j3
	Fn1679(m, b+4528, b+928, b+912)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = j5
	goto A
Z:
	if base.F64_gt(D, float64(0)) != 0 {
		goto b9
	}
	bh = 0
ca:
	t = bh
	goto b4
b9:
	bh = -1
	goto ca
aa:
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = jX
	Fn2471(m, b+4528, b+864, b+848)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	jY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = jZ
	goto A
b5:
	if z&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto z
B:
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 0
	goto ab
b7:
	if az == 0 {
		goto B
	}
	kj = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = kk
	fg = Fn3680(m, b+816)
	a = m.M
	if fg != 0 {
		goto ab
	}
	goto B
ac:
	ko = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = kp
	Fn3806(m, b+4528, b+784, 120952, 1238408)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = kr
	ao = b + 2320
	goto bL
b8:
	if aA == 0 {
		goto ad
	}
	km = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = kn
	fh = Fn3680(m, b+800)
	a = m.M
	if fh == 0 {
		goto ad
	}
	goto ac
bN:
	if bj == 6 {
		goto cb
	}
	cU = float64(0)
cc:
	aE = cU
	goto bO
cb:
	cU = float64(1)
	goto cc
X:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+2408))
	if bp == 72 {
		goto cd
	}
	if bp != 0 {
		goto ce
	}
	Fn3694(m, 42, 85048)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	fE = *(*int32)(unsafe.Add(a, uint32(b)+2408))
	if fE != 72 {
		goto cf
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if aB&-129 != 67 {
		goto ae
	}
	k = base.I32_trunc_sat_f64_u(aF)
	fF = *(*int32)(unsafe.Add(a, _consts[9]))
	if fF != k {
		goto cg
	}
	fG = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = fG
cg:
	fH = *(*int32)(unsafe.Add(a, _consts[11]))
	if fH != k {
		goto ch
	}
	fI = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = fI
ch:
	fJ = *(*int32)(unsafe.Add(a, _consts[13]))
	if fJ != k {
		goto ci
	}
	fK = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = fK
ci:
	fL = *(*int32)(unsafe.Add(a, _consts[15]))
	if fL != k {
		goto cj
	}
	fM = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = fM
cj:
	fN = *(*int32)(unsafe.Add(a, _consts[17]))
	if fN != k {
		goto ck
	}
	fO = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = fO
ck:
	fP = *(*int32)(unsafe.Add(a, _consts[19]))
	if fP != k {
		goto cl
	}
	fQ = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = fQ
cl:
	fR = *(*int32)(unsafe.Add(a, _consts[21]))
	if fR != k {
		goto cm
	}
	fS = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = fS
cm:
	fT = *(*int32)(unsafe.Add(a, _consts[23]))
	if fT != k {
		goto ae
	}
	fU = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = fU
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = aF
	bk = 72
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[1]))))
	ap = Q * 12
	S = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[2])))
	fV = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[3])))
	if uint32(fV) <= uint32(S) {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[2]))) = S + bl
	fW = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(fW+int32(uint32(S)>>4)))) = uint8(bk)
	T = S
co:
	aq = d + T
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = T + 16
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	bm = 72
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[1]))))
	ar = Q * 12
	U = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[2])))
	fY = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[3])))
	if uint32(fY) <= uint32(U) {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[2]))) = U + bn
	fZ = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(fZ+int32(uint32(U)>>4)))) = uint8(bm)
	F = U
cq:
	G = d + F
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = F + 16
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = bo
	kE = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = kF
	Fn3768(m, F, bo, b+624)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G))) = 2
	aC = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(T)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = Y
	cf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(F)
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Y
	kG = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = kJ
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aC
	kK = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = kK
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Y
	kL = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = kL
	Fn1935(m, b+4528, b+608, b+592, b+576, b+560, b+544)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = kN
	ck = aB
	cV = aF
cr:
	if ck == 1 {
		cW = cV
		goto cs
	}
	kV = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = kW
	Fn1523(m, b+4528, b+528)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	lW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	cW = lW
cs:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_add(cW, float64(-3))
	as = b + 2368
	goto b0
bQ:
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = X
	if X != 1 {
		goto bZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_add(ab, float64(1))
	goto X
cf:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cg
	Fn3806(m, b+2208, b+704, 229192, 1678904)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if Z&-129 != 67 {
		goto af
	}
	l = base.I32_trunc_sat_f64_u(aG)
	f3 = *(*int32)(unsafe.Add(a, _consts[9]))
	if f3 != l {
		goto ct
	}
	f4 = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = f4
ct:
	f5 = *(*int32)(unsafe.Add(a, _consts[11]))
	if f5 != l {
		goto cu
	}
	f6 = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = f6
cu:
	f7 = *(*int32)(unsafe.Add(a, _consts[13]))
	if f7 != l {
		goto cv
	}
	f8 = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = f8
cv:
	f9 = *(*int32)(unsafe.Add(a, _consts[15]))
	if f9 != l {
		goto cw
	}
	ga = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = ga
cw:
	gb = *(*int32)(unsafe.Add(a, _consts[17]))
	if gb != l {
		goto cx
	}
	gc = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = gc
cx:
	gd = *(*int32)(unsafe.Add(a, _consts[19]))
	if gd != l {
		goto cy
	}
	ge = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = ge
cy:
	gf = *(*int32)(unsafe.Add(a, _consts[21]))
	if gf != l {
		goto cz
	}
	gg = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = gg
cz:
	gh = *(*int32)(unsafe.Add(a, _consts[23]))
	if gh != l {
		goto af
	}
	gi = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = gi
af:
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = Z
	ci = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ci
	cj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cj
	kO = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = kR
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cj
	kS = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = kS
	Fn2469(m, b+4528, b+688, b+672, b+656, b+640)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	kT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = kU
	ck = Z
	cV = aG
	goto cr
cn:
	fX = Fn3696(m, bl, bk)
	a = m.M
	T = fX
	goto co
cp:
	f0 = Fn3696(m, bn, bm)
	a = m.M
	F = f0
	goto cq
ce:
	lm = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = lr
	Fn1764(m, b+4528, b+368, b+352, b+336)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = lt
	W = b + 2304
	goto Y
cd:
	lX = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	I = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	if base.F64_gt(I, float64(-1)) == 0 {
		goto ag
	}
	if base.F64_lt(I, float64(4.294967296e+09)) == 0 {
		goto ag
	}
	V = base.I32_trunc_sat_f64_u(I)
cA:
	if 2147483646 < uint32(V) {
		goto ah
	}
	if base.F64_ne(I, base.F64_convert_i32_u(V)) != 0 {
		goto ah
	}
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = k9
	Fn3771(m, base.I32_trunc_sat_f64_u(lX), V, b+384)
	a = m.M
	la = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = lb
cB:
	lk = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ll
	W = b + 2304
	goto Y
ag:
	if base.F64_gt(I, float64(0)) != 0 {
		goto cC
	}
	bq = 0
cD:
	V = bq
	goto cA
cC:
	bq = -1
	goto cD
ah:
	lc = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = lh
	Fn1764(m, b+4528, b+432, b+416, b+400)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	li = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = lj
	goto cB
}
func Fn573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var dd, b, de, df, K, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, R, dt, ai, aj, ak, o, S, du, dv, dw, al, am, an, dx int32
	var dy, dz, ao, dA, dB, dC, ba, bb, bc, ap, T, dD, dE, dF, L, U int32
	var bd, dG, dH, aq, ar, as, dI, at, au, av, dJ, V, be, dK, dL, dM int32
	var dN, bf, dO, bg, dP, dQ, aw, dR, dS, ax, dT, dU, dV, ay, az, aA int32
	var dW, r, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea int32
	var eb, ec, ed, ee, bh, bi, N, bj, W, ef, eg, eh, ei, ej, ek, X int32
	var el, em, en, eo, ep, eq, er, bk, aB, Y, aC, es, bl, aD, et, eu int32
	var s, t, aE, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH int32
	var eI, aF, eJ, eK, aG, eL, eM, bm, bn, bo, eN, bp, bq, eO, eP, eQ int32
	var br, eR, bs, eS, eT, eU, eV, I, eW, f, bt, bu, eX, aH, eY, bv int32
	var bw, bx, E, by, aI, eZ, e0, e1, e2, e3, e4, e5, e6, bz, e7, bA int32
	var e8, e9, fa, fb, aJ, u, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl int32
	var fm, fn, fo, fp, fq, fr, bB, fs, ft, v, fu, fv, fw, fx, fy, fz int32
	var fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, bC, fK, fL, aK, fM, fN int32
	var fO, fP, bD, w, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1 int32
	var f2, f3, f4, f5, aL, f6, f7, aM, f8, f9, ga, aN, aO, aP, x, gb int32
	var gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs int32
	var aQ, aR, aS, gt, bE, gu, aT, gv, gw, O, gx, aU, aV, aW int32
	var c, F, bF, gy, gz, gA, p, gB, gC, gD, gE, gF, gG, gH, Z, bG int64
	var y, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, bH, gU, gV int64
	var gW, gX, gY, bI, bJ, gZ, g0, g1, g2, bK, aa, g3, g4, g5, bL, g6 int64
	var g7, bM, bN, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, aX, hi, hj int64
	var hk, bO, bP, hl, hm, hn, ho, hp, hq, bQ, bR, hr, hs, ht, hu, hv int64
	var hw, z, bS, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ int64
	var hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, bT, hU, hV, hW, hX, hY int64
	var hZ, bU, A, h0, h1, h2, bV, h3, h4, bW, bX, h5, h6, h7, h8, bY int64
	var bZ, h9, ia, b0, ib, ic, b1, id, ie, b2, ig, ih, b3, ii, ij, ik int64
	var il, im, in, io, ip, iq, ir, ab, b4, is, it, iu, iv, iw, b5, ix int64
	var iy, iz, iA, iB, d, g, h, G, b6, b7, iC, iD, iE, iF, iG, iH int64
	var b8, iI, iJ, iK, iL, iM, iN, iO, iP, b9, ca, iQ, iR, iS, iT, cb int64
	var iU, iV, B, iW, iX, iY, iZ, ac, cc, cd, i0, i1, i2, i3, i4, i5 int64
	var ce, cf, i6, i7, cg, i8, i9, ch, ja, jb, ci, jc, jd, cj, ck, cl int64
	var je, jf, jg, jh, cm, ji, J, jj, jk, jl, jm, jn, jo, jp, jq, jr int64
	var js, jt, ju, jv, jw, P, cn, jx, jy, jz, co, H, cp, cq, jA, cr int64
	var jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ int64
	var jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, aY, C, j4 int64
	var j5, j6, j7, j8, j9, aZ, ka, kb, kc, kd, ke, cs, kf, kg, kh, ct int64
	var ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, cu, kw int64
	var cv, kx, ky, kz, cw, kA, cx, cy, kB, kC, kD, kE, kF, kG, cz, cA int64
	var kH, kI, cB, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV int64
	var kW, kX, kY, a0, i, j, q, ad, cC, a1, cD, cE, kZ, k0, k1, k2 int64
	var k3, k4, cF, cG, k5, k6, cH, cI, k7, k8, k9, la, lb, lc, cJ, cK int64
	var ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls int64
	var lt, lu, lv, lw, lx, ly, lz, ae, cL, lA, lB, lC, cM, lD, lE, cN int64
	var lF, lG, cO, lH, lI, cP, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS int64
	var lT, D, cQ, cR, lU, lV, lW, lX, lY, lZ, a2, l7, cS, cT, l8, cU float64
	var cV, l9, ma, mb, a3, cW, cX, cY, mc, md, me, af, mf, mg, cZ, c0 float64
	var mh, e, k, c1, c2, c3, c4, mi, mj, ag, ah, c5, c6, mk, ml, mm float64
	var c7, mn, mo, c8, mp, Q, a4, mq, mr, c9, a5, ms, da, db, mt, dc float64
	var mu, mv, mw, mx, my, a6, l, n, a7, a8, a9, mz, mA, mB, mC, mD float64
	var mE float64
	_, _, _ = eh, eo, eN
	dd = m.G0
	b = dd - 5200
	m.G0 = b
	if 33030144 <= uint32(b+3136) {
		goto B
	}
	de = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(de-(b+3136)) < 131073 {
		goto B
	}
	Fn1427(m, b+3136)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
B:
	c = 0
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
	F = 195
	bF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	K = base.I32_wrap_i64(bF)
	switch K {
	case 0:
		goto ah
	case 1:
		D = float64(216)
		p = F
		goto e
	case 2:
		goto ai
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto aj
	case 5:
		goto ak
	case 6:
		goto al
	case 33:
		goto am
	case 67:
		goto C
	default:
	}
	if K == 195 {
		goto C
	}
aj:
	D = float64(26712)
	p = F
e:
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = p
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gB
	dg = Fn3786(m, b+2208, 2856, 6)
	a = m.M
	if dg != 0 {
		goto an
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = gD
	dh = Fn3786(m, b+1904, 26712, 6)
	a = m.M
	if dh != 0 {
		goto ao
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gF
	di = Fn3786(m, b+272, 26696, 8)
	a = m.M
	if di == 0 {
		goto ap
	}
	gG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gH
	Fn3806(m, b+5184, b+256, 84520, 1179080)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = Z
	bG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = Z
	if 1 < uint64(Z+-1) {
		goto aq
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	cR = float64(0)
	if base.F64_gt(cQ, cR)|base.F64_lt(cQ, cR) != 1 {
		goto l
	}
D:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = aX
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(l6))) = hi
	if 1 < uint64(aX+-1) {
		goto ar
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	cV = float64(0)
	if base.F64_gt(cU, cV)|base.F64_lt(cU, cV) == 1 {
		goto E
	}
F:
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = 4673067354559610880
as:
	dI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dI == 0 {
		goto at
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hN
	at = b + 128
	au = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if au < 6 {
		goto G
	}
	if au&2147483519 == 67 {
		goto G
	}
	mb = *(*float64)(unsafe.Add(a, uint32(at)))
	if base.B2i32(au != 7)|base.B2i32(base.I32_trunc_sat_f64_u(mb) != 0) != 0 {
		av = at
		goto au
	}
G:
	av = b + 112
au:
	hO = *(*int64)(unsafe.Add(a, uint32(av)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hP
b:
	m.G0 = b + 5200
	return
a:
	return
C:
	D = float64(2856)
	p = F
	goto e
am:
	gy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = gz
	Fn1896(m, b+5184, b+2224)
	a = m.M
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	lT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	D = lT
	p = gA
	goto e
ak:
	D = float64(84144)
	p = F
	goto e
al:
	D = float64(26696)
	p = F
	goto e
ah:
	D = float64(536)
	p = F
	goto e
ai:
	D = float64(84128)
	p = F
	goto e
g:
	lJ = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = lK
	gx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gx == 0 {
		goto av
	}
	lL = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = lO
	aU = b + 1936
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if aV < 6 {
		goto H
	}
	if aV&2147483519 == 67 {
		goto H
	}
	mE = *(*float64)(unsafe.Add(a, uint32(aU)))
	if base.B2i32(aV != 7)|base.B2i32(base.I32_trunc_sat_f64_u(mE) != 0) != 0 {
		aW = aU
		goto aw
	}
H:
	aW = b + 1920
aw:
	lP = *(*int64)(unsafe.Add(a, uint32(aW)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(aW)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lQ
	goto b
I:
	lx = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if lx == 1 {
		bE = l6
		goto ax
	}
	ly = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = lz
	Fn1523(m, b+5184, b+2064)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	bE = b + 5184
ax:
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = ae
	mC = *(*float64)(unsafe.Add(a, uint32(bE)))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_add(mC, float64(-4))
	cL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = ae
	lA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = lB
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ae
	lC = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = lC
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ae
	Fn2467(m, b+3040, b+2048, b+2032, b+2016)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+3048))
	if aT < 6 {
		goto m
	}
	mD = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	if base.B2i32(aT == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mD) == 0) != 0 {
		goto m
	}
	if aT|128 == 195 {
		goto m
	}
	cM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = cM
	lD = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = lE
	cN = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cM
	Fn1765(m, b+3024, b+2000, b+1984)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
ay:
	cO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = cO
	lH = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = lI
	cP = 4684403594319888384
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cO
	Fn1710(m, b+3072, b+1968, b+1952)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	O = b + 3072
	goto g
n:
	hS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = hT
	Fn3806(m, b+3104, b+1792, 86176, 1178864)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 37
	a3 = *(*float64)(unsafe.Add(a, uint32(S)+1672))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1680)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = base.I64_extend_i32_u(V)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = a3
	cW = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	bT = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	if bT != 1 {
		goto az
	}
	if V != 1 {
		goto f
	}
	if base.F64_ne(cW, a3) != 0 {
		goto f
	}
J:
	hY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = hZ
	Fn3806(m, b+3072, b+1744, 86568, 1178936)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	dM = 0
	dN = *(*int32)(unsafe.Add(a, _consts[28]))
	bf = Fn3674(m, dM, 6)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, _consts[5]))
	bg = bf + dO
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(bg))) = dN + 231
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_convert_i32_u(bf)
	bU = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bU
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = A
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = h2
	Fn355(m, l6, b+1728, l2, b+1712, b+1696, b+1680)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(bV+-1) {
		goto aA
	}
	cX = *(*float64)(unsafe.Add(a, uint32(l6)))
	cY = float64(0)
	if base.F64_gt(cX, cY)|base.F64_lt(cX, cY) == 1 {
		goto K
	}
L:
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = 4680659482349404160
aB:
	dV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dV == 0 {
		goto aC
	}
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = il
	ay = b + 1520
	az = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if az < 6 {
		goto M
	}
	if az&2147483519 == 67 {
		goto M
	}
	me = *(*float64)(unsafe.Add(a, uint32(ay)))
	if base.B2i32(az != 7)|base.B2i32(base.I32_trunc_sat_f64_u(me) != 0) != 0 {
		aA = ay
		goto aD
	}
M:
	aA = b + 1504
aD:
	im = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = im
	in = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = in
	goto b
ap:
	dC = *(*int32)(unsafe.Add(a, _consts[5]))
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	bb = 72
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(ba<<1)+uint32(_consts[1]))))
	ap = ba * 12
	T = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[2])))
	dD = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[3])))
	if uint32(dD) <= uint32(T) {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[2]))) = T + bc
	dE = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(dE+int32(uint32(T)>>4)))) = uint8(bb)
	L = T
aF:
	U = dC + L
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = L + 16
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(U))) = bd
	hv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hw
	Fn3768(m, L, bd, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U))) = 1
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(L)
	bS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	hx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	hy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bS
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hx
	Fn1657(m, b+5184, b+80, b+64, b+48, b+32)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = hB
	dH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dH == 0 {
		goto aG
	}
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hF
	aq = b + 16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if ar < 6 {
		goto N
	}
	if ar&2147483519 == 67 {
		goto N
	}
	ma = *(*float64)(unsafe.Add(a, uint32(aq)))
	if base.B2i32(ar != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ma) != 0) != 0 {
		as = aq
		goto aH
	}
N:
	as = b
aH:
	hG = *(*int64)(unsafe.Add(a, uint32(as)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hH
	goto b
l:
	he = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hf
	Fn3806(m, b+3072, b+224, 368, 1179152)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = hh
	goto D
aq:
	if Z == 0 {
		goto l
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hd
	dx = Fn3680(m, b+240)
	a = m.M
	if dx != 0 {
		goto D
	}
	goto l
ao:
	lY = *(*float64)(unsafe.Add(a, uint32(l5)))
	R = base.I32_trunc_sat_f64_u(lY)
	if bF&4294967295 != 7 {
		goto O
	}
	if R != 0 {
		goto O
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dt == 0 {
		goto aI
	}
	bI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bI
	bJ = 4648066659167240192
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bI
	gZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g0
	ai = b + 304
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if aj < 6 {
		goto P
	}
	if aj&2147483519 == 67 {
		goto P
	}
	lZ = *(*float64)(unsafe.Add(a, uint32(ai)))
	if base.B2i32(aj != 7)|base.B2i32(base.I32_trunc_sat_f64_u(lZ) != 0) != 0 {
		ak = ai
		goto aJ
	}
P:
	ak = b + 288
aJ:
	g1 = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g2
	goto b
an:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = y
	gI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = y
	Fn1586(m, b+5184, b+2192, b+2176, b+2160)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = gL
	dl = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if dl != 72 {
		goto aK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 1
	dm = *(*int32)(unsafe.Add(a, _consts[5]))
	lU = *(*float64)(unsafe.Add(a, uint32(l5)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm+base.I32_trunc_sat_f64_u(lU))))
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = base.F64_convert_i32_u(dn)
aL:
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	if gO != 1 {
		goto Q
	}
	gP = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if gP != 1 {
		goto Q
	}
	lV = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	lW = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.F64_gt(lV, lW) != 0 {
		goto R
	}
	O = l5
	goto g
aK:
	gM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = gN
	Fn2465(m, b+3104, b+2144)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto aL
R:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = 4617315517961601024
	bH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bH
	gU = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if gU != bH {
		goto aM
	}
	lX = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.F64_lt(lX, float64(5)) != 0 {
		goto S
	}
	goto I
Q:
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = gT
	dp = Fn3800(m, b+2128, b+2112)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if dp != 1 {
		O = l5
		goto g
	}
	goto R
S:
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = 4684403044564074496
	O = b + 3072
	goto g
aM:
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = gY
	dr = Fn3800(m, b+2096, b+2080)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if dr != 1 {
		goto I
	}
	goto S
O:
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 37
	a2 = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = a2
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	S = o + l2
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(S)+16)))
	l7 = *(*float64)(unsafe.Add(a, uint32(S)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = l7
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aa
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = g5
	Fn2464(m, b+2784, b+1888, b+1872, b+1856)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if 1 < uint64(bL+-1) {
		goto aN
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	cT = float64(0)
	if base.F64_gt(cS, cT)|base.F64_lt(cS, cT) == 1 {
		goto T
	}
	goto n
aI:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4648066659167240192
	goto b
T:
	dw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dw == 0 {
		goto aO
	}
	bM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bM
	bN = 4684403869197795328
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bM
	g8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = g9
	al = b + 1824
	am = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if am < 6 {
		goto U
	}
	if am&2147483519 == 67 {
		goto U
	}
	l8 = *(*float64)(unsafe.Add(a, uint32(al)))
	if base.B2i32(am != 7)|base.B2i32(base.I32_trunc_sat_f64_u(l8) != 0) != 0 {
		an = al
		goto aP
	}
U:
	an = b + 1808
aP:
	ha = *(*int64)(unsafe.Add(a, uint32(an)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hb
	goto b
aN:
	if bL == 0 {
		goto n
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = g7
	dv = Fn3680(m, b+1840)
	a = m.M
	if dv == 0 {
		goto n
	}
	goto T
aO:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4684403869197795328
	goto b
E:
	ao = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if ao < 6 {
		goto o
	}
	l9 = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.B2i32(ao == 7)&base.B2i32(base.I32_trunc_sat_f64_u(l9) == 0) != 0 {
		goto o
	}
	if ao|128 == 195 {
		goto o
	}
	bO = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = bO
	bP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bP
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hm
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bP
	Fn1765(m, b+5184, b+192, b+176)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = ho
aQ:
	bQ = 4676884858931249152
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bQ
	bR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bR
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hs
	Fn1710(m, b+5184, b+160, b+144)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = hu
	goto as
ar:
	if aX == 0 {
		goto F
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hk
	dz = Fn3680(m, b+208)
	a = m.M
	if dz == 0 {
		goto F
	}
	goto E
o:
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = hq
	goto aQ
aE:
	dF = Fn3696(m, bc, bb)
	a = m.M
	L = dF
	goto aF
aG:
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hJ
	goto b
at:
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hR
	goto b
f:
	iq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ir
	Fn572(m, b+2976, b+1488)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	b4 = ab & -129
	if b4 != 67 {
		goto V
	}
	r = base.I32_trunc_sat_f64_u(af)
	dX = *(*int32)(unsafe.Add(a, _consts[9]))
	if dX != r {
		goto aR
	}
	dY = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = dY
aR:
	dZ = *(*int32)(unsafe.Add(a, _consts[11]))
	if dZ != r {
		goto aS
	}
	d0 = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = d0
aS:
	d1 = *(*int32)(unsafe.Add(a, _consts[13]))
	if d1 != r {
		goto aT
	}
	d2 = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = d2
aT:
	d3 = *(*int32)(unsafe.Add(a, _consts[15]))
	if d3 != r {
		goto aU
	}
	d4 = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = d4
aU:
	d5 = *(*int32)(unsafe.Add(a, _consts[17]))
	if d5 != r {
		goto aV
	}
	d6 = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = d6
aV:
	d7 = *(*int32)(unsafe.Add(a, _consts[19]))
	if d7 != r {
		goto aW
	}
	d8 = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = d8
aW:
	d9 = *(*int32)(unsafe.Add(a, _consts[21]))
	if d9 != r {
		goto aX
	}
	ea = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = ea
aX:
	eb = *(*int32)(unsafe.Add(a, _consts[23]))
	if eb != r {
		goto V
	}
	ec = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = ec
V:
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ab
	is = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = is
	ed = Fn3786(m, b+1472, 87744, 6)
	a = m.M
	if ed == 0 {
		goto aY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = 0
	it = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if it == 1 {
		bh = l6
		goto aZ
	}
	iu = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = iv
	Fn1523(m, b+5184, b+1456)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	bh = b + 5184
aZ:
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 1
	mf = *(*float64)(unsafe.Add(a, uint32(bh)))
	*(*float64)(unsafe.Add(a, uint32(l6))) = base.F64_add(mf, float64(-2))
	iw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = iw
	b5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = b5
	bi = 0
	if base.I32_wrap_i64(b5) != 7 {
		X = bi
		goto p
	}
	mg = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	N = base.I32_trunc_sat_f64_u(mg)
	bj = o + N
	W = int32(*(*uint16)(unsafe.Add(a, uint32(bj)+6)))
	if W == 0 {
		X = N
		goto p
	}
	ix = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = iy
	ef = Fn1796(m, b+1440)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if ef != 0 {
		X = N
		goto p
	}
	eh = 0
	ei = *(*int32)(unsafe.Add(a, _consts[5]))
	ej = *(*int32)(unsafe.Add(a, _consts[46]))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(ei+ej+W*24)+22)))
	if ek == 0 {
		goto a0
	}
	X = N
p:
	iz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = iA
	Fn1594(m, b+3088, b+1424)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	em = *(*int32)(unsafe.Add(a, uint32(o+base.I32_trunc_sat_f64_u(cZ))))
	c0 = cZ
	bk = bi
	aB = X
	Y = 65536
	aC = em
a1:
	es = *(*int32)(unsafe.Add(a, _consts[47]))
	if aC != 0 {
		goto a2
	}
	a8 = float64(0)
	cC = 195
a3:
	w = base.I32_trunc_sat_f64_u(a8)
	fQ = *(*int32)(unsafe.Add(a, _consts[9]))
	if fQ != w {
		goto a4
	}
	fR = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = fR
a4:
	fS = *(*int32)(unsafe.Add(a, _consts[11]))
	if fS != w {
		goto a5
	}
	fT = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = fT
a5:
	fU = *(*int32)(unsafe.Add(a, _consts[13]))
	if fU != w {
		goto a6
	}
	fV = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = fV
a6:
	fW = *(*int32)(unsafe.Add(a, _consts[15]))
	if fW != w {
		goto a7
	}
	fX = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = fX
a7:
	fY = *(*int32)(unsafe.Add(a, _consts[17]))
	if fY != w {
		goto a8
	}
	fZ = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = fZ
a8:
	f0 = *(*int32)(unsafe.Add(a, _consts[19]))
	if f0 != w {
		goto a9
	}
	f1 = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = f1
a9:
	f2 = *(*int32)(unsafe.Add(a, _consts[21]))
	if f2 != w {
		goto ba
	}
	f3 = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = f3
ba:
	f4 = *(*int32)(unsafe.Add(a, _consts[23]))
	if f4 != w {
		goto bb
	}
	f5 = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = f5
bb:
	a9 = a8
	a1 = cC
bc:
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = a1
	aL = base.I32_wrap_i64(a1)
	if aL < 6 {
		goto q
	}
	if base.B2i32(base.I32_trunc_sat_f64_u(a9) == 0)&base.B2i32(aL == 7) != 0 {
		goto q
	}
	if aL|128 == 195 {
		goto q
	}
	cD = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = cD
	cE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cE
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = k0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cE
	Fn1765(m, b+5184, b+496, b+480)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = k2
bd:
	cF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = cF
	cG = 4681235076686544896
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cF
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k6
	Fn1710(m, b+3072, b+464, b+448)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+3080))
	if aM < 6 {
		goto r
	}
	mz = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	if base.B2i32(aM == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mz) == 0) != 0 {
		goto r
	}
	if aM|128 == 195 {
		goto r
	}
	cH = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = cH
	cI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cI
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = k8
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cI
	Fn1765(m, b+5184, b+432, b+416)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = la
be:
	cJ = 4680844750058684416
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = cJ
	cK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cK
	ld = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = le
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cK
	Fn1710(m, b+5184, b+400, b+384)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = lg
	ga = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ga == 0 {
		goto bf
	}
	lh = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = lk
	aN = b + 368
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if aO < 6 {
		goto W
	}
	if aO&2147483519 == 67 {
		goto W
	}
	mA = *(*float64)(unsafe.Add(a, uint32(aN)))
	if base.B2i32(aO != 7)|base.B2i32(base.I32_trunc_sat_f64_u(mA) != 0) != 0 {
		aP = aN
		goto bg
	}
W:
	aP = b + 352
bg:
	ll = *(*int64)(unsafe.Add(a, uint32(aP)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lm
	goto b
az:
	be = base.I32_wrap_i64(bT)
	if be&-129 != 67 {
		goto bh
	}
	if V&127 == 67 {
		goto bi
	}
bh:
	if be != V {
		goto f
	}
	if base.I32_trunc_sat_f64_u(cW) == base.I32_trunc_sat_f64_u(a3) {
		goto J
	}
	goto f
bi:
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = hX
	dK = Fn3787(m, b+1776, b+1760)
	a = m.M
	if dK == 0 {
		goto f
	}
	goto J
K:
	aw = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if aw < 6 {
		goto s
	}
	mc = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.B2i32(aw == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mc) == 0) != 0 {
		goto s
	}
	if aw|128 == 195 {
		goto s
	}
	bW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bW
	bX = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = bX
	h5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = h6
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bW
	Fn1765(m, b+3040, b+1648, b+1632)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
bj:
	bY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bY
	bZ = 4680688619407540224
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bY
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ia
	Fn1710(m, b+3024, b+1616, b+1600)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+3032))
	if ax < 6 {
		goto t
	}
	md = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	if base.B2i32(ax == 7)&base.B2i32(base.I32_trunc_sat_f64_u(md) == 0) != 0 {
		goto t
	}
	if ax|128 == 195 {
		goto t
	}
	b0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = b0
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ic
	b1 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = b0
	Fn1765(m, b+2992, b+1584, b+1568)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
bk:
	b2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = b2
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ih
	b3 = 4680689169163354112
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = b2
	Fn1710(m, b+3056, b+1552, b+1536)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto aB
aA:
	if bV == 0 {
		goto L
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = h4
	dQ = Fn3680(m, b+1664)
	a = m.M
	if dQ == 0 {
		goto L
	}
	goto K
s:
	h7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = h8
	goto bj
t:
	id = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = ie
	goto bk
aC:
	io = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ip
	goto b
aY:
	if b4 != 67 {
		goto X
	}
	x = base.I32_trunc_sat_f64_u(af)
	gb = *(*int32)(unsafe.Add(a, _consts[9]))
	if gb != x {
		goto bl
	}
	gc = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = gc
bl:
	gd = *(*int32)(unsafe.Add(a, _consts[11]))
	if gd != x {
		goto bm
	}
	ge = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = ge
bm:
	gf = *(*int32)(unsafe.Add(a, _consts[13]))
	if gf != x {
		goto bn
	}
	gg = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = gg
bn:
	gh = *(*int32)(unsafe.Add(a, _consts[15]))
	if gh != x {
		goto bo
	}
	gi = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = gi
bo:
	gj = *(*int32)(unsafe.Add(a, _consts[17]))
	if gj != x {
		goto bp
	}
	gk = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = gk
bp:
	gl = *(*int32)(unsafe.Add(a, _consts[19]))
	if gl != x {
		goto bq
	}
	gm = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = gm
bq:
	gn = *(*int32)(unsafe.Add(a, _consts[21]))
	if gn != x {
		goto br
	}
	gp = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = gp
br:
	gq = *(*int32)(unsafe.Add(a, _consts[23]))
	if gq != x {
		goto X
	}
	gr = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = gr
X:
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = af
	gs = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gs == 0 {
		goto bs
	}
	lp = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ls
	aQ = b + 336
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if aR < 6 {
		goto Y
	}
	if aR&2147483519 == 67 {
		goto Y
	}
	mB = *(*float64)(unsafe.Add(a, uint32(aQ)))
	if base.B2i32(aR != 7)|base.B2i32(base.I32_trunc_sat_f64_u(mB) != 0) != 0 {
		aS = aQ
		goto bt
	}
Y:
	aS = b + 320
bt:
	lt = *(*int64)(unsafe.Add(a, uint32(aS)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lu
	goto b
a0:
	en = int32(*(*uint16)(unsafe.Add(a, uint32(bj))))
	eo = 0
	ep = *(*int32)(unsafe.Add(a, _consts[5]))
	eq = *(*int32)(unsafe.Add(a, _consts[46]))
	er = *(*int32)(unsafe.Add(a, uint32(ep+eq+W*24)+8))
	c0 = a2
	bk = er + 8
	aB = N
	Y = W
	aC = en
	goto a1
a2:
	bl = o + aB
	aD = o + base.I32_trunc_sat_f64_u(c0)
	et = 0
	eu = *(*int32)(unsafe.Add(a, _consts[28]))
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	mh = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	e = float64(0)
	d = 195
	s = bk + o + 9
	t = et
	g = iB
	k = mh
	aE = o
	h = 0
bu:
	if Y != 65536 {
		goto bv
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aD)))
	if uint32(ev) <= uint32(t) {
		goto u
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if uint32(ew) <= uint32(t) {
		goto u
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	G = *(*int64)(unsafe.Add(a, uint32(aE+ex)))
	if G == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(G) {
		goto bw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = G
v:
	iC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = iD
bx:
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(bl)+6)))
	if Y == eA {
		goto h
	}
	eB = *(*int32)(unsafe.Add(a, uint32(b)+3112))
	if eB != 7 {
		goto by
	}
	eC = *(*int32)(unsafe.Add(a, _consts[47]))
	if eC == es {
		goto h
	}
by:
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = iH
	Fn1877(m, b+2624, b+1408, b+1392)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	if 1 < uint64(b8+-1) {
		goto bz
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	c2 = float64(0)
	if base.F64_gt(c1, c2)|base.F64_lt(c1, c2) == 1 {
		goto h
	}
	l = e
	i = d
	j = g
	n = k
	q = h
c:
	bD = t + 1
	if aC != bD {
		e = l
		d = i
		s = s + 12
		t = bD
		g = j
		k = n
		aE = aE + 8
		h = q
		goto bu
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = n
	a7 = l
	ad = i
bA:
	if ad&-129 != 67 {
		a9 = a7
		a1 = ad
		goto bc
	}
	a8 = a7
	cC = ad
	goto a3
u:
	b7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = b7
	goto v
bv:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(s+-1))))
	if ey&4 == 0 {
		l = e
		i = d
		j = g
		n = k
		q = h
		goto c
	}
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(s))))
	if b6 == 5 {
		l = e
		i = d
		j = g
		n = k
		q = h
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = b6
	ez = *(*int32)(unsafe.Add(a, uint32(s+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_convert_i32_u(ez)
	goto bx
bw:
	if G&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(G)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto v
h:
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = iP
	Fn3806(m, b+3024, b+1360, 84000, 1673648)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ca
	iQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	iR = *(*int64)(unsafe.Add(a, uint32(l5)))
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = iT
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = iQ
	Fn2464(m, b+3056, b+1344, b+1328, b+1312)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	if 1 < uint64(cb+-1) {
		goto bB
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	c4 = float64(0)
	if base.F64_gt(c3, c4)|base.F64_lt(c3, c4) == 1 {
		goto Z
	}
	l = e
	i = d
	j = g
	n = k
	q = h
	goto c
bz:
	if b8 == 0 {
		l = e
		i = d
		j = g
		n = k
		q = h
		goto c
	}
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = iJ
	eE = Fn3680(m, b+1376)
	a = m.M
	if eE == 0 {
		l = e
		i = d
		j = g
		n = k
		q = h
		goto c
	}
	goto h
Z:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = B
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = iX
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = B
	Fn1586(m, b+2944, b+1280, b+1264, b+1248)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = iZ
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	aF = base.I32_wrap_i64(ac)
	if aF < 6 {
		goto w
	}
	mi = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	if base.B2i32(aF == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mi) == 0) != 0 {
		goto w
	}
	if aF|128 == 195 {
		goto w
	}
	cc = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = cc
	cd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = cd
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = i1
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cd
	Fn1765(m, b+5184, b+1232, b+1216)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = i3
bC:
	ce = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ce
	cf = 4681442884384194560
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ce
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = i7
	Fn1710(m, b+2992, b+1200, b+1184)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+3000))
	if aG < 6 {
		goto x
	}
	mj = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	if base.B2i32(aG == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mj) == 0) != 0 {
		goto x
	}
	if aG|128 == 195 {
		goto x
	}
	cg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = cg
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = i9
	ch = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cg
	Fn1765(m, b+2928, b+1168, b+1152)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
bD:
	ci = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = ci
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = jd
	cj = 4681442884384194560
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ci
	Fn1710(m, b+2528, b+1136, b+1120)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	ah = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	if cl != 1 {
		goto bE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 2
	bm = base.B2i32(ck != 1) | base.F64_ne(ag, ah)
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(bm)
	if bm != 0 {
		goto i
	}
	J = ac
y:
	jj = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = jk
	bq = base.I32_wrap_i64(J)
	if bq != 72 {
		goto bF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 1
	mk = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	eO = *(*int32)(unsafe.Add(a, uint32(o+base.I32_trunc_sat_f64_u(mk))))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(eO)
bG:
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	if jp == 1 {
		br = b + 3040
		goto bH
	}
	jq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = jr
	Fn1523(m, b+5184, b+1056)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	br = b + 5184
bH:
	ml = *(*float64)(unsafe.Add(a, uint32(br)))
	js = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	if js == 1 {
		bs = b + 3024
		goto bI
	}
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ju
	Fn1523(m, b+2496, b+1040)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	bs = b + 2496
bI:
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 1
	mm = *(*float64)(unsafe.Add(a, uint32(bs)))
	c7 = base.F64_sub(ml, base.F64_add(mm, float64(-2)))
	*(*float64)(unsafe.Add(a, uint32(l6))) = c7
	if K == 72 {
		goto bJ
	}
	if K != 7 {
		goto bK
	}
	if aB != R {
		goto d
	}
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(bl)+6)))
	if Y != eS {
		goto d
	}
	eT = *(*int32)(unsafe.Add(a, uint32(s+-5)))
	mn = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	if eT != base.I32_trunc_sat_f64_u(mn) {
		goto d
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bq != eU {
		goto d
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(s+-1))))
	if eV&1 != 0 {
		goto d
	}
	jv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = jw
	I = b + 3040
	eW = m.G0
	f = eW - 48
	m.G0 = f
	bt = *(*int32)(unsafe.Add(a, _consts[5]))
	mo = *(*float64)(unsafe.Add(a, uint32(b+976)))
	bu = bt + base.I32_trunc_sat_f64_u(mo)
	eX = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	aH = bt + eX
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(bu)+6)))
	if eY != 0 {
		goto bL
	}
	bv = aH + t*20
	c8 = *(*float64)(unsafe.Add(a, uint32(bv)+8))
	P = int64(*(*uint8)(unsafe.Add(a, uint32(bv)+17)))
	if P != 58 {
		goto bM
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = P
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = c8
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = P
	cn = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cn
	*(*int64)(unsafe.Add(a, uint32(f))) = cn
	Fn3784(m, f+32, f)
	a = m.M
	jx = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(I))) = jy
aa:
	m.G0 = f + 48
bN:
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = j1
	if base.F64_lt(c7, float64(15)) == 0 {
		goto bO
	}
	j2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = j3
bP:
	if h == 6 {
		aY = g
		a4 = k
		goto bQ
	}
	e6 = 0
	bz = Fn3674(m, e6, 6)
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, _consts[5]))
	bA = bz + e7
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(bA))) = eu + 338
	aY = 6
	a4 = base.F64_convert_i32_u(bz)
bQ:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = C
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = j5
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = C
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = j9
	Fn573(m, b+5184, b+896, l2, b+880, b+864, b+848, b+832)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = aZ
	ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = kc
	if base.I32_wrap_i64(aZ) != 72 {
		goto bR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 1
	mq = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	e9 = *(*int32)(unsafe.Add(a, uint32(o+base.I32_trunc_sat_f64_u(mq))))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(e9)
	mr = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	a5 = mr
	aJ = b + 3024
ab:
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 1
	ms = *(*float64)(unsafe.Add(a, uint32(aJ)))
	da = base.F64_sub(a5, ms)
	*(*float64)(unsafe.Add(a, uint32(l6))) = da
	ct = d & -129
	if base.F64_lt(da, float64(0)) == 0 {
		goto bS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = a4
	if ct != 67 {
		goto ac
	}
	u = base.I32_trunc_sat_f64_u(e)
	fc = *(*int32)(unsafe.Add(a, _consts[9]))
	if fc != u {
		goto bT
	}
	fd = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = fd
bT:
	fe = *(*int32)(unsafe.Add(a, _consts[11]))
	if fe != u {
		goto bU
	}
	ff = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = ff
bU:
	fg = *(*int32)(unsafe.Add(a, _consts[13]))
	if fg != u {
		goto bV
	}
	fh = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = fh
bV:
	fi = *(*int32)(unsafe.Add(a, _consts[15]))
	if fi != u {
		goto bW
	}
	fj = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = fj
bW:
	fk = *(*int32)(unsafe.Add(a, _consts[17]))
	if fk != u {
		goto bX
	}
	fl = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = fl
bX:
	fm = *(*int32)(unsafe.Add(a, _consts[19]))
	if fm != u {
		goto bY
	}
	fn = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = fn
bY:
	fo = *(*int32)(unsafe.Add(a, _consts[21]))
	if fo != u {
		goto bZ
	}
	fp = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = fp
bZ:
	fq = *(*int32)(unsafe.Add(a, _consts[23]))
	if fq != u {
		goto ac
	}
	fr = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = fr
ac:
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	ki = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ki
	bB = 0
	fs = Fn3786(m, b+576, bB, bB)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 195
	if fs != 0 {
		goto b0
	}
	db = float64(150328)
b1:
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = db
	if d&4294967167 != 67 {
		goto b2
	}
	kj = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = km
	Fn3780(m, b+5184, b+528, b+512)
	a = m.M
	kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = ko
b3:
	kv = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = kv
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = cu
	mt = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	a7 = mt
	ad = cu
	goto bA
bB:
	if cb == 0 {
		l = e
		i = d
		j = g
		n = k
		q = h
		goto c
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = iV
	eH = Fn3680(m, b+1296)
	a = m.M
	if eH == 0 {
		l = e
		i = d
		j = g
		n = k
		q = h
		goto c
	}
	goto Z
w:
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = i5
	goto bC
x:
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = jb
	goto bD
i:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = cm
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = ji
	J = cm
	goto y
bE:
	bn = base.I32_wrap_i64(ck)
	bo = base.I32_wrap_i64(cl)
	if bo&-129 != 67 {
		goto b4
	}
	if bn&-129 == 67 {
		goto b5
	}
b4:
	if bo == bn {
		goto b6
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = 4607182418800017408
	goto i
b5:
	je = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = jh
	bp = Fn3787(m, b+1104, b+1088)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 2
	if bp != 0 {
		goto b7
	}
	c6 = float64(1)
b8:
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = c6
	if bp != 0 {
		J = ac
		goto y
	}
	goto i
b6:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 2
	eN = base.B2i32(base.I32_trunc_sat_f64_u(ag) != base.I32_trunc_sat_f64_u(ah))
	if base.I32_trunc_sat_f64_u(ag) != base.I32_trunc_sat_f64_u(ah) {
		goto b9
	}
	c5 = float64(0)
ca:
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = c5
	if base.I32_trunc_sat_f64_u(ag) != base.I32_trunc_sat_f64_u(ah) {
		goto i
	}
	J = ac
	goto y
b9:
	c5 = float64(1)
	goto ca
b7:
	c6 = float64(0)
	goto b8
bF:
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = jm
	Fn2465(m, b+5184, b+1072)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	jn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = jo
	goto bG
j:
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = jZ
	goto bN
d:
	jS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = jV
	Fn2471(m, b+5184, b+960, b+944)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	jW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = jX
	goto j
bK:
	if J != 1 {
		goto d
	}
	if K&-129 != 67 {
		goto d
	}
	jM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = jP
	Fn1679(m, b+5184, b+928, b+912)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = jR
	goto j
bJ:
	if J != 1 {
		goto d
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	if base.F64_gt(Q, float64(-1)) == 0 {
		goto ad
	}
	if base.F64_lt(Q, float64(4.294967296e+09)) == 0 {
		goto ad
	}
	E = base.I32_trunc_sat_f64_u(Q)
cb:
	if 2147483646 < uint32(E) {
		goto ae
	}
	if base.F64_ne(Q, base.F64_convert_i32_u(E)) != 0 {
		goto ae
	}
	by = *(*int32)(unsafe.Add(a, _consts[5]))
	aI = by + R
	eZ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if uint32(eZ) <= uint32(E) {
		goto cc
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if uint32(E) < uint32(e0) {
		goto cd
	}
cc:
	co = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = co
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = co
k:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = cq
	jA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = jA
	if base.I32_wrap_i64(cq) != 0 {
		goto ce
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(R)
	cr = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cr
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = jB
	Fn2157(m, b+5184, b+992, E)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	jC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = jD
ce:
	jE = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = jF
	goto j
bL:
	bw = t << 3
	jz = int64(*(*uint8)(unsafe.Add(a, uint32(aH+t+bw&-64))))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = jz
	mp = *(*float64)(unsafe.Add(a, uint32(aH+bw+t&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(I))) = mp
	goto aa
bM:
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = P
	*(*float64)(unsafe.Add(a, uint32(I))) = c8
	goto aa
ad:
	if base.F64_gt(Q, float64(0)) != 0 {
		goto cf
	}
	bx = 0
cg:
	E = bx
	goto cb
cf:
	bx = -1
	goto cg
ae:
	jG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = jJ
	Fn2471(m, b+5184, b+1024, b+1008)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	jK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = jL
	goto j
cd:
	e1 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	H = *(*int64)(unsafe.Add(a, uint32(by+e1+E<<3)))
	if H == 0 {
		cp = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cp
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cp
		goto k
	}
	if !(18444492273895866367 < uint64(H)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = H
		goto k
	}
	if H&4398046511104 != 0 {
		Fn3675(m, b+5184, H)
		a = m.M
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = int64(uint64(H)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	goto k
bO:
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = 4624633867356078080
	goto bP
bR:
	kd = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ke
	Fn2465(m, b+5184, b+816)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = cs
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = kf
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	if cs == 1 {
		a5 = c9
		aJ = b + 3024
		goto ab
	}
	kg = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = kh
	Fn1523(m, b+5184, b+800)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	a5 = c9
	aJ = b + 5184
	goto ab
bS:
	if ct != 67 {
		goto af
	}
	v = base.I32_trunc_sat_f64_u(e)
	fu = *(*int32)(unsafe.Add(a, _consts[9]))
	if fu != v {
		goto ch
	}
	fv = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = fv
ch:
	fw = *(*int32)(unsafe.Add(a, _consts[11]))
	if fw != v {
		goto ci
	}
	fx = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = fx
ci:
	fy = *(*int32)(unsafe.Add(a, _consts[13]))
	if fy != v {
		goto cj
	}
	fz = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = fz
cj:
	fA = *(*int32)(unsafe.Add(a, _consts[15]))
	if fA != v {
		goto ck
	}
	fB = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = fB
ck:
	fC = *(*int32)(unsafe.Add(a, _consts[17]))
	if fC != v {
		goto cl
	}
	fD = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = fD
cl:
	fE = *(*int32)(unsafe.Add(a, _consts[19]))
	if fE != v {
		goto cm
	}
	fF = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = fF
cm:
	fG = *(*int32)(unsafe.Add(a, _consts[21]))
	if fG != v {
		goto cn
	}
	fH = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = fH
cn:
	fI = *(*int32)(unsafe.Add(a, _consts[23]))
	if fI != v {
		goto af
	}
	fJ = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = fJ
af:
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	kw = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = kw
	bC = 0
	fK = Fn3786(m, b+784, bC, bC)
	a = m.M
	if fK != 0 {
		goto co
	}
	dc = float64(48848)
cp:
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = dc
	cv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cv
	kx = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = kz
	Fn1974(m, b+5184, b+768, b+752)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = cw
	kA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = kA
	aK = base.I32_wrap_i64(cw)
	if aK < 6 {
		goto z
	}
	mu = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	if base.B2i32(aK == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mu) == 0) != 0 {
		goto z
	}
	if aK|128 == 195 {
		goto z
	}
	cx = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = cx
	cy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = cy
	kB = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = kC
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cy
	Fn1765(m, b+5184, b+736, b+720)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	kD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = kE
cq:
	cz = 4680776580337762304
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = cz
	cA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = cA
	kH = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = kI
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cA
	Fn1710(m, b+5184, b+704, b+688)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = cB
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = kJ
	if aZ != 1 {
		goto ag
	}
	if cB != 1 {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 1
	mv = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	mw = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_add(mv, mw)
cr:
	if d&4294967167 != 67 {
		goto cs
	}
	kO = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	if kO&4294967167 != 67 {
		goto A
	}
	kP = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = kS
	Fn3780(m, b+5184, b+608, b+592)
	a = m.M
ct:
	kY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	my = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	a6 = my
	a0 = kY
cu:
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = a0
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = a6
	l = a6
	i = a0
	j = aY
	n = a4
	q = 6
	goto c
b0:
	db = float64(150248)
	goto b1
b2:
	kp = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ks
	Fn1593(m, b+5184, b+560, b+544)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = ku
	goto b3
co:
	dc = float64(0)
	goto cp
z:
	kF = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = kG
	goto cq
ag:
	kK = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = kN
	Fn1974(m, b+2912, b+672, b+656)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	goto cr
A:
	kU = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = kX
	Fn1593(m, b+5184, b+640, b+624)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	goto ct
cs:
	if d != 1 {
		goto A
	}
	kT = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	if kT != 1 {
		goto A
	}
	mx = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	a6 = base.F64_add(e, mx)
	a0 = 1
	goto cu
q:
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = k4
	goto bd
r:
	lb = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = lc
	goto be
bf:
	ln = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lo
	goto b
bs:
	lv = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lw
	goto b
m:
	lF = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = lG
	goto ay
av:
	lR = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lS
	goto b
}
func Fn1213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var dR, b, dS, dT, t, c, W, dU, z, dV, dW, X, dX, dY, u, dZ int32
	var d0, d1, Y, d2, d3, Z, d4, d5, d6, d7, aT, aU, aa, A, d8, d9 int32
	var ea, eb, o, aV, ec, B, aW, aX, ed, ee, C, ef, eg, eh, ei, aY int32
	var ej, ek, aZ, ab, el, a0, a1, a2, ac, D, em, en, eo, p, E, a3 int32
	var a4, a5, a6, a7, ad, F, ep, eq, er, q, v, a8, es, et, G, eu int32
	var ev, ew, ex, a9, ba, ey, ez, ae, bb, eA, bc, eB, bd, eC, af, be int32
	var bf, eD, bg, eE, ag, bh, bi, eF, bj, eG, ah, bk, bl, eH, bm, eI int32
	var ai, bn, bo, eJ, bp, eK, eL, bq, aj, eM, br, bs, bt, ak, H, eN int32
	var eO, eP, r, I, bu, bv, bw, bx, by, al, J, eQ, eR, eS, s, w int32
	var bz, eT, eU, bA, bB, bC, eV, eW, am, bD, eX, bE, eY, bF, eZ, an int32
	var bG, bH, e0, bI, e1, ao, bJ, bK, e2, bL, e3, ap, bM, bN, e4, bO int32
	var e5, aq, bP, bQ, e6, e7, bR, bS, bT, ar, K, e8, e9, fa, y, L int32
	var bU, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp int32
	var fq, fr, fs, ft, fu, fv int32
	var d, fw, fx, bV, fy, fz, bW, fA, fB, bX, bY, fC, fD, bZ, fE, fF int64
	var b0, fG, fH, b1, fI, fJ, b2, fK, fL, fM, fN, b3, fO, fP, b4, fQ int64
	var fR, b5, fS, fT, b6, b7, b8, fU, fV, fW, fX, fY, fZ, b9, ca, f0 int64
	var f1, cb, f2, f3, f4, f5, f6, f7, cc, f8, f9, ga, cd, ce, gb, gc int64
	var gd, ge, gf, gg, cf, x, cg, gh, ch, ci, gi, gj, as, gk, cj, ck int64
	var gl, gm, gn, gp, gq, gr, cl, cm, gs, gt, gu, gv, cn, co, gw, gx int64
	var gy, gz, gA, gB, gC, gD, at, gE, cp, gF, gG, gH, gI, gJ, gK, gL int64
	var gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, au, gY, gZ, g0 int64
	var g1, g2, g3, g4, g5, N, O, cq, g6, g7, g8, g9, ha, hb, hc, hd int64
	var he, hf, cr, cs, ct, hg, hh, cu, hi, hj, cv, hk, hl, cw, cx, cy int64
	var hm, hn, ho, hp, hq, hr, hs, ht, av, cz, cA, hu, hv, hw, hx, hy int64
	var hz, hA, hB, hC, hD, hE, aw, ax, cB, cC, cD, cE, cF, ay, cG, cH int64
	var cI, az, cJ, cK, cL, cM, aA, cN, cO, cP, aB, hF, hG, hH, hI, hJ int64
	var hK, hL, hM, P, hN, hO, cQ, hP, hQ, hR, hS, hT, cR, hU, hV, hW int64
	var hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, cS, h8, h9, ia, ib int64
	var ic, id, ie, ig, Q, R, S, ih, ii, ij, ik, il, im, in, io, ip int64
	var iq, cT, cU, T, cV, cW, cX, ir, is, it, iu, iv, iw, ix, iy, iz int64
	var iA, cY, U, cZ, c0, c1, aC, c2, c3, c4, aD, c5, c6, c7, c8, c9 int64
	var aE, da, db, dc, aF, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL int64
	var iM, iN, iO, iP, iQ, dd, iR, iS, iT, iU, iV, iW, iX, de, df, iY int64
	var iZ, dg, dh, i0, i1, i2, i3, di, i4, i5, dj, i6, i7, dk, dl, dm int64
	var dn, i8, i9, do, dp, dq, dr, ja, jb, jc, jd, je, jf, jg, jh, ds int64
	var dt, du, dv, ji, jj, dw, dx, dy, dz, jk, jl, jm, jn, jo, jp, jq int64
	var jr, js, jt, aG, aH, aI, aJ, dA, dB, ju, jv, jw, jx, jy, jz, jA int64
	var jB, jC, jD, dC, dD, dE, dF, jE, jF, jG, jH, jI, jJ, jK, jL, V int64
	var jM, jN, jO, jP, dG int64
	var aK, e, dH, dI, jQ, dJ, dK, dL, jR, dM, jS, dN, jT, jU, jV, aL float64
	var jW, jX, aM, jY, jZ, dO, j0, j1, f, aN, j2, j3, aO, j4, j5, g float64
	var k, l, j6, j7, aP, j8, j9, aQ, ka, kb, h, i, aR, kc, kd, aS float64
	var ke, j, n, kf, dP, dQ float64
	dR = m.G0
	b = dR - 5200
	m.G0 = b
	if 33030144 <= uint32(b+3136) {
		goto n
	}
	dS = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(dS-(b+3136)) < 131073 {
		goto n
	}
	Fn1427(m, b+3136)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
n:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = d
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	c = t + l1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))))
	aK = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = base.I64_extend_i32_u(W) & 255
	e = base.F64_convert_i32_u(l1)
	if 1 < uint32((W+-1)&255) {
		goto S
	}
	dH = float64(0)
	if base.F64_gt(aK, dH)|base.F64_lt(aK, dH) == 1 {
		goto o
	}
p:
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = 4686241977761529856
T:
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = fL
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))))
	dJ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = base.I64_extend_i32_u(u)
	if 1 < uint32((u+-1)&255) {
		goto U
	}
	dK = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	dL = float64(0)
	if base.F64_gt(dK, dL)|base.F64_lt(dK, dL) != 1 {
		goto c
	}
V:
	if uint32(u) < 6 {
		goto b
	}
	if base.B2i32(u == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dJ) == 0) != 0 {
		goto b
	}
	if u|128 == 195 {
		goto b
	}
	b3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = b3
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = fP
	b4 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = b3
	Fn1765(m, b+3088, b+2000, b+1984)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
W:
	b5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = b5
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fT
	b6 = 4680546782407557120
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = b5
	Fn1710(m, b+3072, b+1968, b+1952)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+3080))
	if Y < 6 {
		goto d
	}
	jR = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	if base.B2i32(Y == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jR) == 0) != 0 {
		goto d
	}
	if Y|128 == 195 {
		goto d
	}
	b7 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = b7
	b8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = b8
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = b8
	Fn1765(m, b+5184, b+1936, b+1920)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = fX
X:
	b9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = b9
	ca = 4686244176784785408
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = b9
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = f1
	Fn1710(m, b+3008, b+1904, b+1888)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Z = base.I32_wrap_i64(cb)
	if Z != 33 {
		goto Y
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = f3
	Fn1896(m, b+2656, b+1872)
	a = m.M
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = f5
	d4 = Fn3786(m, b+1856, 26712, 6)
	a = m.M
	dM = base.F64_convert_i32_s(d4)
Z:
	if base.F64_eq(dM, float64(0)) != 0 {
		goto e
	}
	if cb&4294967295 != 7 {
		goto aa
	}
	jS = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(jS) == 0 {
		goto e
	}
aa:
	f6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = f7
	Fn3806(m, b+5184, b+1840, 203968, 1461176)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = cc
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = f8
	if cc&4294967167 != 67 {
		goto e
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ga
	Fn3806(m, b+5184, b+1824, 203968, 1461248)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = cd
	d7 = 4
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aT<<1)+uint32(_consts[1]))))
	aa = aT * 12
	A = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[2])))
	d8 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[3])))
	if uint32(d8) <= uint32(A) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[2]))) = A + aU
	d9 = *(*int32)(unsafe.Add(a, _consts[4]))
	ea = 72
	*(*uint8)(unsafe.Add(a, uint32(d9+int32(uint32(A)>>4)))) = uint8(ea)
	o = A
ac:
	aV = 0
	ec = *(*int32)(unsafe.Add(a, _consts[5]))
	B = ec + o
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = d7
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = o + 16
	*(*int32)(unsafe.Add(a, uint32(B))) = aV
	aW = t + o
	aX = 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	*(*int64)(unsafe.Add(a, uint32(aW)+16)) = -536561674150696
	gb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gc
	Fn3768(m, o, aX, b+1808)
	a = m.M
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ge
	Fn3768(m, o, 2, b+1792)
	a = m.M
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gg
	Fn3768(m, o, 3, b+1776)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = base.F64_convert_i32_u(o)
	cf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = cf
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = x
	cg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = x
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gh
	Fn1930(m, l4, b+1760, b+1744, b+1728)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	ch = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ch
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = ci
	gi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ch
	Fn2471(m, b+2608, b+1712, b+1696)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	as = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	if gk&4294967167 != 67 {
		goto ad
	}
	if as != 72 {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = e
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))))
	dN = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = base.I64_extend_i32_u(C)
	if uint32(C) < 6 {
		goto f
	}
	if base.B2i32(base.I32_trunc_sat_f64_u(dN) == 0)&base.B2i32(C == 7) != 0 {
		goto f
	}
	if C|128 == 195 {
		goto f
	}
	cj = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = cj
	ck = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = ck
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ck
	Fn1765(m, b+5184, b+1024, b+1008)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = gp
af:
	cl = 4677078372977737728
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = cl
	cm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = cm
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cm
	Fn1710(m, b+5184, b+992, b+976)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = gv
	cn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = cn
	co = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = co
	gw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = co
	Fn2471(m, b+2976, b+960, b+944)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	if gy != 1 {
		goto q
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	if gz != 1 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 1
	jT = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	jU = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_add(jT, jU)
ag:
	at = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = at
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = e
	gE = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = gE
	jV = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = jV
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = e
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = cp
	aL = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = aL
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = e
	if cp != 1 {
		goto r
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	if gF != 1 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = 1
	jW = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = base.F64_add(aL, jW)
	aY = 1
	aZ = aY
	ab = aY
	aM = aL
ah:
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = base.I64_extend_i32_u(ab) & 255
	if aZ == 0 {
		goto s
	}
	if ab&255 != 1 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 1
	jY = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_add(aM, jY)
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = e
	gP = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = gP
	jZ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = jZ
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	a1 = 72
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(a0<<1)+uint32(_consts[1]))))
	ac = a0 * 12
	D = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[2])))
	em = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[3])))
	if uint32(em) <= uint32(D) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[2]))) = D + a2
	en = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(en+int32(uint32(D)>>4)))) = uint8(a1)
	p = D
ak:
	E = t + p
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = p + 16
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = a3
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gR
	Fn3768(m, p, a3, b+832)
	a = m.M
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gT
	a4 = 1
	Fn3768(m, p, a4, b+816)
	a = m.M
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gV
	Fn3768(m, p, 2, b+800)
	a = m.M
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gX
	Fn3768(m, p, 3, b+784)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E))) = 4
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	a6 = 72
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(a5<<(uint(a4)%32))+uint32(_consts[1]))))
	ad = a5 * 12
	F = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[2])))
	ep = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[3])))
	if uint32(ep) <= uint32(F) {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[2]))) = F + a7
	eq = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(eq+int32(uint32(F)>>4)))) = uint8(a6)
	q = F
am:
	v = t + q
	au = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = au
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = -2243003720663040
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = q + 16
	a8 = 2
	*(*int32)(unsafe.Add(a, uint32(v))) = a8
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gZ
	Fn3768(m, q, a8, b+768)
	a = m.M
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = g1
	Fn3768(m, q, 3, b+752)
	a = m.M
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = g3
	Fn3768(m, q, 4, b+736)
	a = m.M
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = g5
	Fn3768(m, q, 5, b+720)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v))) = 6
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = N
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = O
	cq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(p)
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(q)
	g6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	g7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = O
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = N
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = g9
	Fn1935(m, b+5184, b+704, b+688, b+672, b+656, b+640)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = hb
g:
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = iK
	if as != 72 {
		goto an
	}
	iL = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iL
	iM = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iM
	Fn3806(m, b+5184, b+544, 84560, 1461320)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = iO
	bR = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	bS = 72
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(bR<<1)+uint32(_consts[1]))))
	ar = bR * 12
	K = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[2])))
	e8 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[3])))
	if uint32(e8) <= uint32(K) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[2]))) = K + bT
	e9 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(e9+int32(uint32(K)>>4)))) = uint8(bS)
	y = K
ap:
	L = t + y
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = y + 16
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(L))) = bU
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iQ
	Fn3768(m, y, bU, b+528)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	dd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = dd
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_convert_i32_u(y)
	iR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	iS = *(*int64)(unsafe.Add(a, uint32(l4)))
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iT
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iS
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iR
	Fn1937(m, b+5184, b+512, b+496)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = e
	di = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[62]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = di
	kf = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = kf
	if di != 6 {
		goto ar
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i5
	Fn1927(m, b+2208, b+368)
	a = m.M
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	if 1 < uint64(dj+-1) {
		goto as
	}
	dP = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	dQ = float64(0)
	if base.F64_gt(dP, dQ)|base.F64_lt(dP, dQ) == 1 {
		goto t
	}
u:
	jC = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jC
	jD = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jD
	Fn3806(m, b+5184, b+224, 84560, 1461608)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dC
	Fn3806(m, b+5184, b+208, 84576, 1461680)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = dF
	jE = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = jF
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dE
	jG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jH
	Fn1947(m, b+5184, b+192, b+176, b+160)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	jI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = jJ
at:
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = jL
au:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = V
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jN
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	Fn2475(m, b+5184, b+144, b+128)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
av:
	fv = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fv == 0 {
		goto aw
	}
	jO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jP
ax:
	m.G0 = b + 5200
	return
a:
	return
o:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = e
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))))
	dI = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = base.I64_extend_i32_u(z)
	if uint32(z) < 6 {
		goto h
	}
	if base.B2i32(base.I32_trunc_sat_f64_u(dI) == 0)&base.B2i32(z == 7) != 0 {
		goto h
	}
	if z|128 == 195 {
		goto h
	}
	bV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bV
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = fz
	bW = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bV
	Fn1765(m, b+3056, b+2144, b+2128)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
ay:
	bX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bX
	bY = 4686240603371995136
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bX
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fD
	Fn1710(m, b+3040, b+2112, b+2096)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+3048))
	if X < 6 {
		goto i
	}
	jQ = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	if base.B2i32(X == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jQ) == 0) != 0 {
		goto i
	}
	if X|128 == 195 {
		goto i
	}
	bZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bZ
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = fF
	b0 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bZ
	Fn1765(m, b+3024, b+2080, b+2064)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
az:
	b1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = b1
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = fJ
	b2 = 4686232082156879872
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = b1
	Fn1710(m, b+3104, b+2048, b+2032)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto T
S:
	if W&255 == 0 {
		goto p
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fx
	dU = Fn3680(m, b+2160)
	a = m.M
	if dU == 0 {
		goto p
	}
	goto o
h:
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = fB
	goto ay
i:
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = fH
	goto az
b:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = fR
	goto W
c:
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = 4686247750197575680
	goto b
U:
	if u == 0 {
		goto c
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = fN
	dZ = Fn3680(m, b+2016)
	a = m.M
	if dZ != 0 {
		goto V
	}
	goto c
d:
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = fZ
	goto X
Y:
	dM = base.F64_convert_i32_u(base.B2i32(2 < uint32(Z&-5)) & base.B2i32(Z&-129 != 67))
	goto Z
e:
	js = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = js
	jt = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jt
	Fn3806(m, b+5184, b+112, 84560, 1461752)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	Fn3806(m, b+5184, b+96, 84576, 1461824)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = aJ
	dA = 4686249124587110400
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dA
	dB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jv
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dA
	jw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b))) = jB
	Fn2507(m, b+5184, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto av
ab:
	eb = Fn3696(m, aU, 72)
	a = m.M
	o = eb
	goto ac
ad:
	if as != 72 {
		goto aA
	}
	P = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = e
	hN = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = hN
	j6 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = j6
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = e
	hO = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = hO
	j7 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = j7
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = e
	cQ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = cQ
	aP = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = e
	if cQ != 1 {
		goto v
	}
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	if hP != 1 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 1
	j8 = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_add(aP, j8)
	bp = 1
	bq = bp
	aj = bp
	aQ = aP
aB:
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = base.I64_extend_i32_u(aj) & 255
	if bq == 0 {
		goto w
	}
	if aj&255 != 1 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = 1
	ka = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = base.F64_add(aQ, ka)
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = e
	hZ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = hZ
	kb = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = kb
	br = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	bs = 72
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(br<<1)+uint32(_consts[1]))))
	ak = br * 12
	H = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[2])))
	eN = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[3])))
	if uint32(eN) <= uint32(H) {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[2]))) = H + bt
	eO = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(eO+int32(uint32(H)>>4)))) = uint8(bs)
	r = H
aE:
	I = t + r
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = r + 16
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = bu
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = h1
	Fn3768(m, r, bu, b+1488)
	a = m.M
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = h3
	bv = 1
	Fn3768(m, r, bv, b+1472)
	a = m.M
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = h5
	Fn3768(m, r, 2, b+1456)
	a = m.M
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = h7
	Fn3768(m, r, 3, b+1440)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I))) = 4
	bw = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	bx = 72
	by = int32(*(*uint16)(unsafe.Add(a, uint32(bw<<(uint(bv)%32))+uint32(_consts[1]))))
	al = bw * 12
	J = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[2])))
	eQ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[3])))
	if uint32(eQ) <= uint32(J) {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[2]))) = J + by
	eR = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(eR+int32(uint32(J)>>4)))) = uint8(bx)
	s = J
aG:
	w = t + s
	cS = -2243003720663040
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = cS
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = cS
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = s + 16
	bz = 2
	*(*int32)(unsafe.Add(a, uint32(w))) = bz
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = h9
	Fn3768(m, s, bz, b+1424)
	a = m.M
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ib
	Fn3768(m, s, 3, b+1408)
	a = m.M
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = id
	Fn3768(m, s, 4, b+1392)
	a = m.M
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ig
	Fn3768(m, s, 5, b+1376)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w))) = 6
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = Q
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = R
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = base.F64_convert_i32_u(r)
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(s)
	ih = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ii = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = R
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ij
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ii
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ih
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = Q
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ik
	Fn1935(m, b+5184, b+1360, b+1344, b+1328, b+1312, b+1296)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = im
	goto g
ae:
	hc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = hf
	Fn3806(m, b+5184, b+1280, 229192, 1692296)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = cs
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))))
	dO = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = base.I64_extend_i32_u(G)
	if uint32(G) < 6 {
		goto j
	}
	if base.B2i32(base.I32_trunc_sat_f64_u(dO) == 0)&base.B2i32(G == 7) != 0 {
		goto j
	}
	if G|128 == 195 {
		goto j
	}
	ct = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = ct
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = hh
	cu = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ct
	Fn1765(m, b+2960, b+1264, b+1248)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
aH:
	cv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = cv
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = hl
	cw = 4677078372977737728
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cv
	Fn1710(m, b+2944, b+1232, b+1216)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	cx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cx
	cy = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cy
	hm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hn
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cx
	Fn2471(m, b+2928, b+1200, b+1184)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	if ho != 1 {
		goto x
	}
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	if hp != 1 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 1
	j0 = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	j1 = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_add(j0, j1)
aI:
	av = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = av
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = e
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = av
	f = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = e
	cz = base.I64_extend_i32_u(a9)
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = cz
	cA = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = cA
	aN = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = aN
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = e
	if cA != 1 {
		goto y
	}
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	if hu != 1 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 1
	j2 = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_add(aN, j2)
	ba = 1
	ae = ba
	aO = aN
	bb = ba
aJ:
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = base.I64_extend_i32_u(ae) & 255
	if bb == 0 {
		goto z
	}
	if ae&255 != 1 {
		goto z
	}
	j4 = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	aw = 1
	g = base.F64_add(aO, j4)
aK:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ax
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ax
	k = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	l = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	cC = cB + -1
	if 3 < uint64(cC) {
		goto k
	}
	switch base.I32_wrap_i64(cC) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto aL
	}
	cD = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(cD) {
		goto aM
	}
	cE = cD
aN:
	ay = cE
A:
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ay
	switch a9 + -1 {
	case 0:
		goto aO
	default:
	case 3:
		goto aP
	}
aQ:
	az = cz<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
B:
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = az
	cJ = aw + -1
	if 3 < uint64(cJ) {
		goto l
	}
	switch base.I32_wrap_i64(cJ) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aR
	}
	cK = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(cK) {
		goto aS
	}
	cL = cK
aT:
	aA = cL
C:
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = aA
	switch bc + -1 {
	case 0:
		goto aU
	default:
	case 3:
		goto aV
	}
aW:
	aB = base.I64_extend_i32_u(bc)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
D:
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aB
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = hK
	Fn2513(m, b+5184, b+1072, b+1056, b+1040, 6, b+2368)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = hM
	goto g
f:
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = gr
	goto af
q:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gD
	Fn1974(m, b+2960, b+928, b+912)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto ag
r:
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gJ
	Fn1974(m, b+2864, b+896, b+880)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))))
	jX = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	aZ = base.B2i32(gK == 1)
	ab = ek
	aM = jX
	goto ah
s:
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gO
	Fn1974(m, b+2832, b+864, b+848)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto ai
aj:
	eo = Fn3696(m, a2, a1)
	a = m.M
	p = eo
	goto ak
al:
	er = Fn3696(m, a7, a6)
	a = m.M
	q = er
	goto am
j:
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = hj
	goto aH
x:
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ht
	Fn1974(m, b+2912, b+1168, b+1152)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	goto aI
y:
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = hy
	Fn1974(m, b+2816, b+1136, b+1120)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))))
	j3 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	ae = ez
	aO = j3
	bb = base.B2i32(hz == 1)
	goto aJ
z:
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = hD
	Fn1974(m, b+5184, b+1104, b+1088)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	j5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	aw = hE
	g = j5
	goto aK
k:
	ay = cB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto A
aL:
	if base.F64_ge(l, float64(0)) == 0 {
		goto aX
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto k
	}
aX:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto E
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto E
	}
	bf = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
aY:
	ay = base.I64_extend_i32_u(bf) | -2212217395085312
	goto A
aM:
	cE = 9221120237041090560
	goto aN
E:
	eB = 0
	bd = Fn3674(m, eB, 4)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, _consts[5]))
	af = bd + eC
	cF = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(af))) = base.F64_lt(l, float64(0))
	if uint64(cF) < 4294967296 {
		goto aZ
	}
	be = 2
a0:
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = be
	bf = bd
	goto aY
aZ:
	be = 1
	goto a0
aP:
	if base.F64_ge(f, float64(0)) == 0 {
		goto a1
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto aQ
	}
a1:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto F
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto F
	}
	bi = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
a2:
	az = base.I64_extend_i32_u(bi) | -2212217395085312
	goto B
aO:
	cG = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(cG) {
		goto a3
	}
	cH = cG
a4:
	az = cH
	goto B
a3:
	cH = 9221120237041090560
	goto a4
F:
	eD = 0
	bg = Fn3674(m, eD, 4)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, _consts[5]))
	ag = bg + eE
	cI = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(ag))) = base.F64_lt(f, float64(0))
	if uint64(cI) < 4294967296 {
		goto a5
	}
	bh = 2
a6:
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bh
	bi = bg
	goto a2
a5:
	bh = 1
	goto a6
l:
	aA = aw<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto C
aR:
	if base.F64_ge(g, float64(0)) == 0 {
		goto a7
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto l
	}
a7:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto G
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto G
	}
	bl = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
a8:
	aA = base.I64_extend_i32_u(bl) | -2212217395085312
	goto C
aS:
	cL = 9221120237041090560
	goto aT
G:
	eF = 0
	bj = Fn3674(m, eF, 4)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, _consts[5]))
	ah = bj + eG
	cM = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = cM
	*(*int32)(unsafe.Add(a, uint32(ah))) = base.F64_lt(g, float64(0))
	if uint64(cM) < 4294967296 {
		goto a9
	}
	bk = 2
ba:
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bk
	bl = bj
	goto a8
a9:
	bk = 1
	goto ba
aV:
	if base.F64_ge(k, float64(0)) == 0 {
		goto bb
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto aW
	}
bb:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto H
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto H
	}
	bo = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
bc:
	aB = base.I64_extend_i32_u(bo) | -2212217395085312
	goto D
aU:
	cN = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(cN) {
		goto bd
	}
	cO = cN
be:
	aB = cO
	goto D
bd:
	cO = 9221120237041090560
	goto be
H:
	eH = 0
	bm = Fn3674(m, eH, 4)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, _consts[5]))
	ai = bm + eI
	cP = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(ai))) = base.F64_lt(k, float64(0))
	if uint64(cP) < 4294967296 {
		goto bf
	}
	bn = 2
bg:
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = bn
	bo = bm
	goto bc
bf:
	bn = 1
	goto bg
aA:
	in = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = iq
	Fn3806(m, b+5184, b+1680, 229192, 1692368)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = cU
	T = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = cU
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = T
	h = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = e
	cV = base.I64_extend_i32_u(bA)
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = cV
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))))
	i = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = e
	cW = base.I64_extend_i32_u(bB)
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = T
	aR = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	cX = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = cX
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = T
	if cX != 1 {
		goto I
	}
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	if ir != 1 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 1
	kc = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = base.F64_add(aR, kc)
	bC = 1
	aS = aR
	am = bC
	bD = bC
bh:
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = base.I64_extend_i32_u(am) & 255
	if bD == 0 {
		goto J
	}
	if am&255 != 1 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = 1
	ke = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = base.F64_add(aS, ke)
bi:
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = e
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))))
	j = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = j
	cY = base.I64_extend_i32_u(bE)
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = cY
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = U
	switch bA + -1 {
	case 0:
		goto bj
	default:
	case 3:
		goto bk
	}
bl:
	aC = cV<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
K:
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = aC
	switch bB + -1 {
	case 0:
		goto bm
	default:
	case 3:
		goto bn
	}
bo:
	aD = cW<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
L:
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aD
	n = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	c6 = c5 + -1
	if 3 < uint64(c6) {
		goto m
	}
	switch base.I32_wrap_i64(c6) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto bp
	}
	c7 = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(c7) {
		goto bq
	}
	c8 = c7
br:
	aE = c8
M:
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aE
	switch bE + -1 {
	case 0:
		goto bs
	default:
	case 3:
		goto bt
	}
bu:
	aF = cY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
N:
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = iB
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aF
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	iE = *(*int64)(unsafe.Add(a, uint32(l4)))
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = iD
	Fn2513(m, b+5184, b+1600, b+1584, b+1568, 6, b+2240)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = iI
	goto g
v:
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = hT
	Fn1974(m, b+5184, b+1552, b+1536)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = cR
	hU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = hU
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))))
	j9 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	bq = base.B2i32(cR == 1)
	aj = eL
	aQ = j9
	goto aB
w:
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = hY
	Fn1974(m, b+2896, b+1520, b+1504)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	goto aC
aD:
	eP = Fn3696(m, bt, bs)
	a = m.M
	r = eP
	goto aE
aF:
	eS = Fn3696(m, by, bx)
	a = m.M
	s = eS
	goto aG
I:
	is = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = iv
	Fn1974(m, b+2880, b+1664, b+1648)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))))
	kd = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	aS = kd
	am = eW
	bD = base.B2i32(iw == 1)
	goto bh
J:
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = iA
	Fn1974(m, b+2848, b+1632, b+1616)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto bi
bk:
	if base.F64_ge(h, float64(0)) == 0 {
		goto bv
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto bl
	}
bv:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto O
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto O
	}
	bH = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
bw:
	aC = base.I64_extend_i32_u(bH) | -2212217395085312
	goto K
bj:
	cZ = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(cZ) {
		goto bx
	}
	c0 = cZ
by:
	aC = c0
	goto K
bx:
	c0 = 9221120237041090560
	goto by
O:
	eY = 0
	bF = Fn3674(m, eY, 4)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, _consts[5]))
	an = bF + eZ
	c1 = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(an))) = base.F64_lt(h, float64(0))
	if uint64(c1) < 4294967296 {
		goto bz
	}
	bG = 2
bA:
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = bG
	bH = bF
	goto bw
bz:
	bG = 1
	goto bA
bn:
	if base.F64_ge(i, float64(0)) == 0 {
		goto bB
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto bo
	}
bB:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto P
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto P
	}
	bK = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
bC:
	aD = base.I64_extend_i32_u(bK) | -2212217395085312
	goto L
bm:
	c2 = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(c2) {
		goto bD
	}
	c3 = c2
bE:
	aD = c3
	goto L
bD:
	c3 = 9221120237041090560
	goto bE
P:
	e0 = 0
	bI = Fn3674(m, e0, 4)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, _consts[5]))
	ao = bI + e1
	c4 = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = c4
	*(*int32)(unsafe.Add(a, uint32(ao))) = base.F64_lt(i, float64(0))
	if uint64(c4) < 4294967296 {
		goto bF
	}
	bJ = 2
bG:
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bJ
	bK = bI
	goto bC
bF:
	bJ = 1
	goto bG
m:
	aE = c5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto M
bp:
	if base.F64_ge(n, float64(0)) == 0 {
		goto bH
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto m
	}
bH:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto Q
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto Q
	}
	bN = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
bI:
	aE = base.I64_extend_i32_u(bN) | -2212217395085312
	goto M
bq:
	c8 = 9221120237041090560
	goto br
Q:
	e2 = 0
	bL = Fn3674(m, e2, 4)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, _consts[5]))
	ap = bL + e3
	c9 = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = c9
	*(*int32)(unsafe.Add(a, uint32(ap))) = base.F64_lt(n, float64(0))
	if uint64(c9) < 4294967296 {
		goto bJ
	}
	bM = 2
bK:
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = bM
	bN = bL
	goto bI
bJ:
	bM = 1
	goto bK
bt:
	if base.F64_ge(j, float64(0)) == 0 {
		goto bL
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto bu
	}
bL:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto R
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto R
	}
	bQ = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
bM:
	aF = base.I64_extend_i32_u(bQ) | -2212217395085312
	goto N
bs:
	da = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(da) {
		goto bN
	}
	db = da
bO:
	aF = db
	goto N
bN:
	db = 9221120237041090560
	goto bO
R:
	e4 = 0
	bO = Fn3674(m, e4, 4)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, _consts[5]))
	aq = bO + e5
	dc = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = dc
	*(*int32)(unsafe.Add(a, uint32(aq))) = base.F64_lt(j, float64(0))
	if uint64(dc) < 4294967296 {
		goto bP
	}
	bP = 2
bQ:
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bP
	bQ = bO
	goto bM
bP:
	bP = 1
	goto bQ
an:
	iU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = iX
	Fn3806(m, b+5184, b+624, 229256, 1692440)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = de
	iY = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = iY
	iZ = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = iZ
	Fn3806(m, b+5184, b+608, 84560, 1692512)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = dh
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	i3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = i3
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = i2
	Fn2464(m, b+5184, b+592, b+576, b+560)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	goto aq
ao:
	fa = Fn3696(m, bT, bS)
	a = m.M
	y = fa
	goto ap
ar:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ds
	Fn3806(m, b+5184, b+480, 26592, 1692584)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = du
	ji = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ji
	jj = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = jj
	Fn3806(m, b+5184, b+464, 84560, 1692656)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dw
	Fn3806(m, b+5184, b+448, 84576, 1692728)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dz
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = jp
	Fn2469(m, b+5184, b+432, b+416, b+400, b+384)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = jr
	goto au
t:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dk
	Fn3806(m, b+5184, b+336, 26592, 1461392)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = dm
	i8 = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i8
	i9 = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i9
	Fn3806(m, b+5184, b+320, 84560, 1461464)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = do
	Fn3806(m, b+5184, b+304, 84576, 1461536)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dr
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = jf
	Fn2469(m, b+5184, b+288, b+272, b+256, b+240)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = jh
	goto at
as:
	if dj == 0 {
		goto u
	}
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i7
	ff = Fn3680(m, b+352)
	a = m.M
	if ff == 0 {
		goto u
	}
	goto t
aw:
	dG = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dG
	*(*int64)(unsafe.Add(a, uint32(l0))) = dG
	goto ax
}
func Fn1404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn3865(m, cv, 1, 0, (64-base.I32_wrap_i64(base.I64_clz(oE+-1)))&65535)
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
	rT = Fn1407(m, h, k, n+48)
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
func Fn1908(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a int32
	Fn3694(m, 44, 56840)
	a = m.ExcPending
	if a != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2247(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cs, b, ct, cu, cv, cw, cx, cy, cz, cA, S, cB, cC, cD, cE, c int32
	var as, at, T, N, cF, cG, cH, cI, E, cJ, au, O, av, U, cK, cL int32
	var cM, cN, cO, cP, aw, ax, V, P, cQ, cR, cS, cT, F, ay, cU, Q int32
	var cV, az, aA, h, aB, W, cW, cX, cY, cZ, c0, c1, c2, aC, aD, X int32
	var c3, c4, c5, c6, c7, c8, c9, aE, aF, i, aG, Y, da, db, dc, dd int32
	var de, df, dg, aH, aI, Z, dh, di, dj, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, dt, du, dv, aa, j, ab, aJ, k, dw, dx, dy, dz, dA, aK int32
	var aL, ac, dB, dC, dD, dE, dF, dG, aM, l, dH, dI, dJ, dK, dL, aN int32
	var aO, ad, dM, dN, dO, dP, dQ, dR, aP, aQ, n, aR, ae, dS, dT, dU int32
	var dV, dW, dX, dY, G, H, dZ, aS, o, af, d0, d1, d2, d3, d4, d5 int32
	var d6, I, d7, aT, p, ag, d8, d9, ea, eb, ec, ed, ee, aU, q, aV int32
	var ah, ef, eg, eh, ei, ej, aW, aX, ai, ek, el, em, en, eo, ep, aj int32
	var eq, er, ak, es, et, eu, ev, aY, aZ, ew, g, ex, ey, ez, eA, eB int32
	var eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM int32
	var d, eN, eO, a0, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, a1, eZ int64
	var e0, a2, e1, e2, a3, a4, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc int64
	var fd, fe, ff, fg, fh, fi, fj, a5, fk, fl, fm, fn, fo, fp, fq, fr int64
	var fs, ft, fu, fv, fw, a6, fx, r, fy, fz, fA, fB, fC, fD, fE, fF int64
	var fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, a7, a8, fQ, a9, fR, fS int64
	var fT, fU, fV, s, ba, bb, fW, fX, fY, fZ, bc, bd, f0, f1, f2, f3 int64
	var be, bf, f4, bg, f5, f6, f7, f8, f9, ga, gb, bh, gc, t, gd, ge int64
	var gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, bi, bj int64
	var gu, bk, gv, gw, gx, u, gy, al, bl, gz, gA, am, bm, bn, gB, gC int64
	var gD, gE, bo, bp, gF, gG, gH, gI, gJ, gK, gL, bq, gM, gN, gO, gP int64
	var gQ, gR, gS, gT, gU, gV, R, gW, gX, br, bs, bt, bu, v, gY, gZ int64
	var g0, g1, g2, g3, bv, bw, g4, bx, g5, g6, g7, g8, g9, w, by, bz int64
	var ha, hb, hc, hd, bA, bB, he, hf, hg, hh, bC, bD, hi, bE, hj, hk int64
	var hl, hm, hn, ho, hp, x, hq, hr, hs, ht, hu, hv, bF, bG, hw, bH int64
	var hx, hy, hz, hA, hB, y, bI, bJ, hC, hD, hE, hF, bK, bL, hG, hH int64
	var hI, hJ, bM, bN, hK, bO, hL, hM, hN, hO, hP, hQ, z, hR, hS, hT int64
	var hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9 int64
	var bP, bQ, ia, bR, ib, ic, id, ie, ig, bS, bT, A, ih, ii, ij, ik int64
	var il, im, an, in, io, ip, iq, ir, is, ao, it, iu, iv, iw, ix, iy int64
	var bU, bV, iz, bW, iA, iB, iC, iD, iE, B, iF, iG, iH, iI, iJ, iK int64
	var iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, bX, bY, iX, bZ int64
	var iY, iZ, i0, i1, i2, i3, i4, C, i5, i6, i7, i8, i9, ja, b0, b1 int64
	var jb, b2, jc, jd, je, jf, jg, D, b3, b4, jh, ji, jj, jk, b5, b6 int64
	var jl, jm, jn, jo, b7, b8, jp, b9, jq, jr, js, jt, ju, ca, cb, jv int64
	var jw, jx, jy, jz, jA, cc, cd, jB, jC, ce, jD, cf, cg, jE, jF, jG int64
	var jH, jI, jJ, ch, ci, jK, jL, cj, jM, jN, ck, jO, jP, jQ, jR, cl int64
	var jS, ap, cm, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, cn int64
	var co, cp, j5, f, j6, j7, j8, j9, ka, kb, kc, kd, cq, ke, aq, kf float64
	var e, kg, kh, J, ki, kj, K, kk, L, kl, km, kn, ko, kp, kq, kr float64
	var ks, ar, kt, cr float64
	_ = dZ
	cs = m.G0
	b = cs - 6688
	m.G0 = b
	if 33030144 <= uint32(b+2544) {
		goto M
	}
	ct = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(ct-(b+2544)) < 131073 {
		goto M
	}
	Fn1427(m, b+2544)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
M:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = d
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
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = 4690121604540137472
	eN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = eO
	Fn3806(m, b+2512, b+1792, 371176, 1707992)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	if 1 < uint64(a0+-1) {
		goto ap
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	cp = float64(0)
	if base.F64_gt(co, cp)|base.F64_lt(co, cp) == 1 {
		goto N
	}
c:
	cE = 0
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	as = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(as<<1)+uint32(_consts[1]))))
	T = as * 12
	N = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[2])))
	cF = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[3])))
	if uint32(cF) <= uint32(N) {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[2]))) = N + at
	cG = *(*int32)(unsafe.Add(a, _consts[4]))
	cH = 72
	*(*uint8)(unsafe.Add(a, uint32(cG+int32(uint32(N)>>4)))) = uint8(cH)
	E = N
ar:
	cJ = 0
	au = *(*int32)(unsafe.Add(a, _consts[5]))
	O = au + E
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = cJ
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 4
	av = E + 16
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(O))) = cE
	base.MemoryFill(m, au+av, int32(0), int32(32))
	U = c + E
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = base.F64_convert_i32_u(E)
	f = float64(0)
as:
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = f
	fi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fj
	Fn3806(m, b+4640, b+1568, 371168, 1708136)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = a5
	fk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = fk
	if base.I32_wrap_i64(a5) != 72 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 1
	j6 = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	cL = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(j6))))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(cL)
au:
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	if fn != 1 {
		goto O
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	if fo != 1 {
		goto O
	}
	j7 = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	j8 = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	if base.F64_lt(j7, j8) != 0 {
		goto P
	}
av:
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = gV
	Fn2326(m, b+4640, b+1504)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = R
	gW = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gW
	gX = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gX
	Fn2475(m, b+4640, b+1488, b+1472)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = br
	Fn3806(m, b+4640, b+1456, 370936, 1708352)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bt
	dv = *(*int32)(unsafe.Add(a, uint32(U)))
	if dv == 0 {
		goto aw
	}
	e = float64(0)
	aa = E
	j = U
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = e
	ab = base.F64_gt(e, float64(-1)) & base.F64_lt(e, float64(4.294967296e+09))
	if ab != 1 {
		goto ay
	}
	k = base.I32_trunc_sat_f64_u(e)
az:
	if 2147483646 < uint32(k) {
		goto Q
	}
	if base.F64_ne(e, base.F64_convert_i32_u(k)) != 0 {
		goto Q
	}
	dw = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(dw) <= uint32(k) {
		goto d
	}
	dx = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(dx) <= uint32(k) {
		goto d
	}
	dy = *(*int32)(unsafe.Add(a, uint32(j)+4))
	v = *(*int64)(unsafe.Add(a, uint32(c+dy+k<<3)))
	if v == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(v) {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = v
e:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bw
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = g4
	if base.I32_wrap_i64(bw) != 0 {
		goto aB
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(aa)
	bx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bx
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = g5
	Fn2157(m, b+4640, b+1408, k)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = g7
aB:
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = g9
aC:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+2488))
	if aK != 72 {
		goto aD
	}
	kg = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	aL = base.I32_trunc_sat_f64_u(kg)
	ac = c + aL
	dB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(dB) < 2 {
		goto f
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if uint32(dC) <= 1 {
		goto f
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	w = *(*int64)(unsafe.Add(a, uint32(c+dD)+8))
	if w == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(w) {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = w
g:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bD
	hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hi
	if base.I32_wrap_i64(bD) != 0 {
		goto aF
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(aL)
	bE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bE
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = hj
	Fn2157(m, b+4640, b+1328, 1)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hl
aF:
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = hn
R:
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = hp
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = e
	if ab == 0 {
		goto aG
	}
	l = base.I32_trunc_sat_f64_u(e)
aH:
	if 2147483646 < uint32(l) {
		goto S
	}
	if base.F64_ne(e, base.F64_convert_i32_u(l)) != 0 {
		goto S
	}
	dH = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(dH) <= uint32(l) {
		goto h
	}
	dI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(dI) <= uint32(l) {
		goto h
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	x = *(*int64)(unsafe.Add(a, uint32(c+dJ+l<<3)))
	if x == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(x) {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = x
i:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bG
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = hw
	if base.I32_wrap_i64(bG) != 0 {
		goto aJ
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(aa)
	bH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bH
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = hx
	Fn2157(m, b+4640, b+1280, l)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = hz
aJ:
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = hB
aK:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+2488))
	if aN != 72 {
		goto aL
	}
	kh = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	aO = base.I32_trunc_sat_f64_u(kh)
	ad = c + aO
	dM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if dM == 0 {
		goto j
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if dN == 0 {
		goto j
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	y = *(*int64)(unsafe.Add(a, uint32(c+dO)))
	if y == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(y) {
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = y
k:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bN
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hK
	if base.I32_wrap_i64(bN) != 0 {
		goto aN
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(aO)
	bO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bO
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = hL
	Fn2157(m, b+4640, b+1200, 0)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	hM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hN
aN:
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = hP
T:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+2312))
	if aP != 72 {
		goto aO
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	if hQ != 1 {
		goto l
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	if base.F64_gt(J, float64(-1)) == 0 {
		goto U
	}
	if base.F64_lt(J, float64(4.294967296e+09)) == 0 {
		goto U
	}
	n = base.I32_trunc_sat_f64_u(J)
aP:
	if 2147483646 < uint32(n) {
		goto V
	}
	if base.F64_ne(J, base.F64_convert_i32_u(n)) != 0 {
		goto V
	}
	ki = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	aR = base.I32_trunc_sat_f64_u(ki)
	ae = c + aR
	dS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(dS) <= uint32(n) {
		goto m
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if uint32(dT) <= uint32(n) {
		goto m
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	z = *(*int64)(unsafe.Add(a, uint32(c+dU+n<<3)))
	if z == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(z) {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = z
n:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bQ
	ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = ia
	if base.I32_wrap_i64(bQ) != 0 {
		goto aR
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(aR)
	bR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bR
	ib = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ib
	Fn2157(m, b+4640, b+1088, n)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = id
aR:
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = ig
o:
	kj = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	G = base.I32_trunc_sat_f64_u(kj)
	bS = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2456)))
	if bS != 0 {
		goto aS
	}
	if G == 0 {
		goto W
	}
aS:
	H = base.I32_wrap_i64(bS)
	dZ = base.B2i32(H != 72)
	if H != 72 {
		goto aT
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	if bT != 1 {
		ao = bT
		goto p
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	if base.F64_gt(K, float64(-1)) == 0 {
		goto X
	}
	if base.F64_lt(K, float64(4.294967296e+09)) == 0 {
		goto X
	}
	o = base.I32_trunc_sat_f64_u(K)
aU:
	if 2147483646 < uint32(o) {
		goto Y
	}
	if base.F64_ne(K, base.F64_convert_i32_u(o)) != 0 {
		goto Y
	}
	af = c + G
	d0 = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(d0) <= uint32(o) {
		goto q
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if uint32(d1) <= uint32(o) {
		goto q
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	A = *(*int64)(unsafe.Add(a, uint32(c+d2+o<<3)))
	if A == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(A) {
		goto aV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = A
r:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bV
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = iz
	if base.I32_wrap_i64(bV) != 0 {
		goto aW
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(G)
	bW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bW
	iA = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = iA
	Fn2157(m, b+4640, b+976, o)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	iB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = iC
aW:
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = iE
	I = 1
s:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+2504))
	if d7 != 0 {
		goto aX
	}
	kk = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	if base.I32_trunc_sat_f64_u(kk) == 0 {
		goto W
	}
aX:
	if H != 72 {
		goto aY
	}
	if I == 0 {
		goto Z
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	if base.F64_gt(L, float64(-1)) == 0 {
		goto aa
	}
	if base.F64_lt(L, float64(4.294967296e+09)) == 0 {
		goto aa
	}
	p = base.I32_trunc_sat_f64_u(L)
aZ:
	if 2147483646 < uint32(p) {
		goto ab
	}
	if base.F64_ne(L, base.F64_convert_i32_u(p)) != 0 {
		goto ab
	}
	ag = c + G
	d8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(d8) <= uint32(p) {
		goto t
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if uint32(d9) <= uint32(p) {
		goto t
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	B = *(*int64)(unsafe.Add(a, uint32(c+ea+p<<3)))
	if B == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(B) {
		goto a0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = B
u:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bY
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = iX
	if base.I32_wrap_i64(bY) != 0 {
		goto a1
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(G)
	bZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bZ
	iY = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = iY
	Fn2157(m, b+4640, b+864, p)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = i0
a1:
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = i2
v:
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = i4
W:
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = e
	if ab == 0 {
		goto a2
	}
	q = base.I32_trunc_sat_f64_u(e)
a3:
	if 2147483646 < uint32(q) {
		goto ac
	}
	if base.F64_ne(e, base.F64_convert_i32_u(q)) != 0 {
		goto ac
	}
	kl = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	aV = base.I32_trunc_sat_f64_u(kl)
	ah = c + aV
	ef = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(ef) <= uint32(q) {
		goto w
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if uint32(eg) <= uint32(q) {
		goto w
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	C = *(*int64)(unsafe.Add(a, uint32(c+eh+q<<3)))
	if C == 0 {
		goto w
	}
	if 18444492273895866367 < uint64(C) {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = C
x:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = b1
	jb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = jb
	if base.I32_wrap_i64(b1) != 0 {
		goto a5
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(aV)
	b2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b2
	jc = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = jc
	Fn2157(m, b+4640, b+816, q)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = je
a5:
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = jg
a6:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+2488))
	if aW != 72 {
		goto a7
	}
	km = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	aX = base.I32_trunc_sat_f64_u(km)
	ai = c + aX
	ek = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ek == 0 {
		goto y
	}
	el = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if el == 0 {
		goto y
	}
	em = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	D = *(*int64)(unsafe.Add(a, uint32(c+em)))
	if D == 0 {
		goto y
	}
	if 18444492273895866367 < uint64(D) {
		goto a8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = D
z:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = b8
	jp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = jp
	if base.I32_wrap_i64(b8) != 0 {
		goto a9
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(aX)
	b9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b9
	jq = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = jq
	Fn2157(m, b+4640, b+736, 0)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	jr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = js
a9:
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = ju
ad:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+2472))
	if aj < 6 {
		goto A
	}
	kn = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	if base.B2i32(aj == 7)&base.B2i32(base.I32_trunc_sat_f64_u(kn) == 0) != 0 {
		goto A
	}
	if aj|128 == 195 {
		goto A
	}
	ca = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ca
	cb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cb
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = jw
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cb
	Fn1765(m, b+4640, b+720, b+704)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	jx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = jy
ba:
	cc = 4690118031127347200
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cc
	cd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cd
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = jC
	Fn1710(m, b+4640, b+688, b+672)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ce
	jD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = jD
	ak = base.I32_wrap_i64(ce)
	if ak < 6 {
		goto B
	}
	ko = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	if base.B2i32(ak == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ko) == 0) != 0 {
		goto B
	}
	if ak|128 == 195 {
		goto B
	}
	cf = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cf
	cg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cg
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = jF
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cg
	Fn1765(m, b+4640, b+656, b+640)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	jG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = jH
bb:
	ch = 4690118031127347200
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ch
	ci = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ci
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = jL
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ci
	Fn1710(m, b+4640, b+624, b+608)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = cj
	jM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = jM
	if cj != 1 {
		goto ae
	}
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	if jN != 1 {
		goto ae
	}
	ck = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ck
	kp = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	kq = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_add(kp, kq)
	ap = ck
bc:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	if cm&4294967167 != 67 {
		goto bd
	}
	if ap&4294967167 != 67 {
		goto C
	}
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jW
	Fn3780(m, b+2352, b+528, b+512)
	a = m.M
af:
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = j4
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 1
	ar = base.F64_add(e, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = ar
	kt = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	aY = base.I32_trunc_sat_f64_u(kt)
	aZ = c + aY
	ew = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if base.F64_lt(ar, base.F64_convert_i32_u(ew)) != 0 {
		e = ar
		aa = aY
		j = aZ
		goto ax
	}
aw:
	cr = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	if cn&-129 != 67 {
		goto ag
	}
	g = base.I32_trunc_sat_f64_u(cr)
	ex = *(*int32)(unsafe.Add(a, _consts[9]))
	if ex != g {
		goto be
	}
	ey = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = ey
be:
	ez = *(*int32)(unsafe.Add(a, _consts[11]))
	if ez != g {
		goto bf
	}
	eA = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = eA
bf:
	eB = *(*int32)(unsafe.Add(a, _consts[13]))
	if eB != g {
		goto bg
	}
	eC = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = eC
bg:
	eD = *(*int32)(unsafe.Add(a, _consts[15]))
	if eD != g {
		goto bh
	}
	eE = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = eE
bh:
	eF = *(*int32)(unsafe.Add(a, _consts[17]))
	if eF != g {
		goto bi
	}
	eG = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = eG
bi:
	eH = *(*int32)(unsafe.Add(a, _consts[19]))
	if eH != g {
		goto bj
	}
	eI = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = eI
bj:
	eJ = *(*int32)(unsafe.Add(a, _consts[21]))
	if eJ != g {
		goto bk
	}
	eK = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = eK
bk:
	eL = *(*int32)(unsafe.Add(a, _consts[23]))
	if eL != g {
		goto ag
	}
	eM = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = eM
ag:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cn
	*(*float64)(unsafe.Add(a, uint32(l0))) = cr
	m.G0 = b + 6688
	return
a:
	return
N:
	eR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = eS
	Fn3806(m, b+2496, b+1760, 371176, 1708064)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eU
	Fn2244(m, b+2480, b+1744)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eW
	Fn2285(m, b+2464, b+1728)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = eY
	Fn2370(m, b+2448, b+1712)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+2456))
	if S < 6 {
		goto D
	}
	j5 = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	if base.B2i32(S == 7)&base.B2i32(base.I32_trunc_sat_f64_u(j5) == 0) != 0 {
		goto D
	}
	if S|128 == 195 {
		goto D
	}
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = a1
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = e0
	a2 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = a1
	Fn1765(m, b+2432, b+1696, b+1680)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
bl:
	a3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = a3
	a4 = 4690118031127347200
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = a3
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = e4
	Fn1710(m, b+2416, b+1664, b+1648)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	if e5&4294967167 != 67 {
		goto bm
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = e9
	Fn3780(m, b+2400, b+1600, b+1584)
	a = m.M
bn:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = fh
	goto c
ap:
	if a0 == 0 {
		goto c
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = eQ
	cw = Fn3680(m, b+1776)
	a = m.M
	if cw == 0 {
		goto c
	}
	goto N
D:
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = e2
	goto bl
bm:
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fd
	Fn1593(m, b+4640, b+1632, b+1616)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = ff
	goto bn
aq:
	cI = Fn3696(m, at, 72)
	a = m.M
	E = cI
	goto ar
at:
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fm
	Fn2465(m, b+2480, b+1552)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto au
P:
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = fu
	cP = 2
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[1]))))
	V = aw * 12
	P = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[2])))
	cQ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3])))
	if uint32(cQ) <= uint32(P) {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[2]))) = P + ax
	cR = *(*int32)(unsafe.Add(a, _consts[4]))
	cS = 72
	*(*uint8)(unsafe.Add(a, uint32(cR+int32(uint32(P)>>4)))) = uint8(cS)
	F = P
bp:
	ay = 0
	cU = *(*int32)(unsafe.Add(a, _consts[5]))
	Q = cU + F
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = F + 16
	*(*int32)(unsafe.Add(a, uint32(Q))) = ay
	fv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fw
	Fn3806(m, b+4640, b+496, 371168, 1708208)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = a6
	fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = f
	az = base.I32_wrap_i64(a6)
	if az != 72 {
		goto bq
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto ah
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto ah
	}
	h = base.I32_trunc_sat_f64_u(f)
br:
	if 2147483646 < uint32(h) {
		goto ai
	}
	if base.F64_ne(f, base.F64_convert_i32_u(h)) != 0 {
		goto ai
	}
	j9 = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	aB = base.I32_trunc_sat_f64_u(j9)
	W = c + aB
	cW = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(cW) <= uint32(h) {
		goto E
	}
	cX = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if uint32(cX) <= uint32(h) {
		goto E
	}
	cY = *(*int32)(unsafe.Add(a, uint32(W)+4))
	r = *(*int64)(unsafe.Add(a, uint32(c+cY+h<<3)))
	if r == 0 {
		goto E
	}
	if 18444492273895866367 < uint64(r) {
		goto bs
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
F:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = a8
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = fQ
	if base.I32_wrap_i64(a8) != 0 {
		goto bt
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(aB)
	a9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a9
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fR
	Fn2157(m, b+4640, b+384, h)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = fT
bt:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = fV
G:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+2424))
	if aC != 72 {
		goto bu
	}
	ka = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	aD = base.I32_trunc_sat_f64_u(ka)
	X = c + aD
	c3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if c3 == 0 {
		goto H
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if c4 == 0 {
		goto H
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	s = *(*int64)(unsafe.Add(a, uint32(c+c5)))
	if s == 0 {
		goto H
	}
	if 18444492273895866367 < uint64(s) {
		goto bv
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = s
I:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bf
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = f4
	if base.I32_wrap_i64(bf) != 0 {
		goto bw
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_convert_i32_u(aD)
	bg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bg
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f5
	Fn2157(m, b+2368, b+304, 0)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
bw:
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = f7
aj:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f9
	Fn3771(m, F, 0, b+288)
	a = m.M
	ga = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gb
	Fn3806(m, b+4640, b+272, 371168, 1708280)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bh
	gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = f
	aE = base.I32_wrap_i64(bh)
	if aE != 72 {
		goto bx
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto ak
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto ak
	}
	i = base.I32_trunc_sat_f64_u(f)
by:
	if 2147483646 < uint32(i) {
		goto al
	}
	if base.F64_ne(f, base.F64_convert_i32_u(i)) != 0 {
		goto al
	}
	kb = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	aG = base.I32_trunc_sat_f64_u(kb)
	Y = c + aG
	da = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(da) <= uint32(i) {
		goto J
	}
	db = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(db) <= uint32(i) {
		goto J
	}
	dc = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	t = *(*int64)(unsafe.Add(a, uint32(c+dc+i<<3)))
	if t == 0 {
		goto J
	}
	if 18444492273895866367 < uint64(t) {
		goto bz
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = t
K:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bj
	gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = gu
	if base.I32_wrap_i64(bj) != 0 {
		goto bA
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u(aG)
	bk = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bk
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gv
	Fn2157(m, b+2320, b+160, i)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
bA:
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = gx
L:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+2344))
	if aH != 72 {
		goto bB
	}
	kc = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	aI = base.I32_trunc_sat_f64_u(kc)
	Z = c + aI
	dh = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(dh) < 2 {
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if uint32(di) < 2 {
		goto b
	}
	dj = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	u = *(*int64)(unsafe.Add(a, uint32(c+dj)+8))
	if u == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(u) {
		goto bC
	}
	am = 1
	aq = base.F64_reinterpret_i64(u)
am:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = aq
an:
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gK
	Fn3771(m, F, 1, b+64)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(F)
	kf = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	gL = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2472)))
	if 33030144 <= uint32(b+4640) {
		goto ao
	}
	dn = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(dn-(b+4640)) < 131073 {
		goto ao
	}
	Fn1427(m, b+4640)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
ao:
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = bq
	if gL != 72 {
		goto bD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 1
	dp = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kf))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = base.F64_convert_i32_u(dp)
bE:
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b))) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gT
	Fn2466(m, b+4608, b+32, b+16, b)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	f = base.F64_add(f, float64(1))
	goto as
O:
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fs
	cN = Fn3800(m, b+1536, b+1520)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN != -1 {
		goto av
	}
	goto P
bo:
	cT = Fn3696(m, ax, 72)
	a = m.M
	F = cT
	goto bp
E:
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = a7
	goto F
bq:
	if az&-129 != 67 {
		goto bF
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fH
	Fn1679(m, b+4640, b+448, b+432)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = fJ
	goto G
ah:
	if base.F64_gt(f, float64(0)) != 0 {
		goto bG
	}
	aA = 0
bH:
	h = aA
	goto br
bG:
	aA = -1
	goto bH
ai:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fB
	Fn2471(m, b+4640, b+416, b+400)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = fD
	goto G
bs:
	if r&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto F
bF:
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fN
	Fn2471(m, b+4640, b+480, b+464)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = fP
	goto G
H:
	be = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = be
	goto I
bu:
	if aC&-129 != 67 {
		goto bI
	}
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = ba
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bb
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bb
	Fn1679(m, b+4640, b+336, b+320)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = fZ
	goto aj
bv:
	if s&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto I
bI:
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = bc
	bd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bd
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bd
	Fn2471(m, b+4640, b+368, b+352)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = f3
	goto aj
J:
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = bi
	goto K
bx:
	if aE&-129 != 67 {
		goto bJ
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gk
	Fn1679(m, b+4640, b+224, b+208)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = gm
	goto L
ak:
	if base.F64_gt(f, float64(0)) != 0 {
		goto bK
	}
	aF = 0
bL:
	i = aF
	goto by
bK:
	aF = -1
	goto bL
al:
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gg
	Fn2471(m, b+2336, b+192, b+176)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto L
bz:
	if t&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto K
bJ:
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gr
	Fn2471(m, b+4640, b+256, b+240)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = gt
	goto L
bB:
	if aH&-129 != 67 {
		goto bM
	}
	bm = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bm
	bn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bn
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bn
	Fn1679(m, b+4640, b+112, b+96)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = gE
	goto an
b:
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(aI)
	bl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bl
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gz
	Fn2157(m, b+4640, b+80, 1)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	ke = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	am = gA
	aq = ke
	goto am
bC:
	if u&4398046511104 == 0 {
		goto bN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	kd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	al = gy
	cq = kd
bO:
	if base.I32_wrap_i64(al) != 0 {
		am = al
		aq = cq
		goto am
	}
	goto b
bN:
	al = int64(uint64(u)>>43) & 255
	cq = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto bO
bM:
	bo = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bo
	bp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bp
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bp
	Fn2471(m, b+4640, b+144, b+128)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = gI
	goto an
bD:
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gN
	Fn2465(m, b+4624, b+48)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto bE
ay:
	if base.F64_gt(e, float64(0)) != 0 {
		goto bP
	}
	aJ = 0
bQ:
	k = aJ
	goto az
bP:
	aJ = -1
	goto bQ
d:
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = bv
	goto e
Q:
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = g1
	Fn1759(m, b+4640, b+1440, b+1424)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = g3
	goto aC
aA:
	if v&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto e
f:
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = bC
	goto g
aD:
	if aK&-129 != 67 {
		goto bR
	}
	by = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = by
	bz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bz
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = hb
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bz
	Fn1679(m, b+4640, b+1360, b+1344)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = hd
	goto R
aE:
	if w&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto g
bR:
	bA = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bA
	bB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bB
	he = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = hf
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bB
	Fn2471(m, b+4640, b+1392, b+1376)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = hh
	goto R
aG:
	if base.F64_gt(e, float64(0)) != 0 {
		goto bS
	}
	aM = 0
bT:
	l = aM
	goto aH
bS:
	aM = -1
	goto bT
h:
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = bF
	goto i
S:
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ht
	Fn1759(m, b+4640, b+1312, b+1296)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	hu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = hv
	goto aK
aI:
	if x&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto i
j:
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = bM
	goto k
aL:
	if aN&-129 != 67 {
		goto bU
	}
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bI
	bJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bJ
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bJ
	Fn1679(m, b+4640, b+1232, b+1216)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = hF
	goto T
aM:
	if y&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto k
bU:
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bK
	bL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bL
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = hH
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bL
	Fn2471(m, b+4640, b+1264, b+1248)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = hJ
	goto T
m:
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = bP
	goto n
l:
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = h7
	Fn2471(m, b+4640, b+1152, b+1136)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = h9
	goto o
aO:
	if aP&-129 != 67 {
		goto l
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	if hX != 1 {
		goto l
	}
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = h1
	Fn1679(m, b+4640, b+1184, b+1168)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = h3
	goto o
U:
	if base.F64_gt(J, float64(0)) != 0 {
		goto bV
	}
	aQ = 0
bW:
	n = aQ
	goto aP
bV:
	aQ = -1
	goto bW
V:
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = hU
	Fn2471(m, b+4640, b+1120, b+1104)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hW
	goto o
aQ:
	if z&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto n
q:
	bU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = bU
	goto r
p:
	it = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = iw
	Fn2471(m, b+4640, b+1040, b+1024)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = iy
	I = base.B2i32(ao == 1)
	goto s
aT:
	an = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	if H&-129 != 67 {
		ao = an
		goto p
	}
	if an != 1 {
		ao = an
		goto p
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = iq
	Fn1679(m, b+4640, b+1072, b+1056)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = is
	I = 1
	goto s
X:
	if base.F64_gt(K, float64(0)) != 0 {
		goto bX
	}
	aS = 0
bY:
	o = aS
	goto aU
bX:
	aS = -1
	goto bY
Y:
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ik
	Fn2471(m, b+4640, b+1008, b+992)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = im
	I = 1
	goto s
aV:
	if A&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto r
t:
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = bX
	goto u
Z:
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = iU
	Fn2471(m, b+4640, b+928, b+912)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = iW
	goto v
aY:
	if base.B2i32(H&-129 == 67)&I != 1 {
		goto Z
	}
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = iO
	Fn1679(m, b+4640, b+960, b+944)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = iQ
	goto v
aa:
	if base.F64_gt(L, float64(0)) != 0 {
		goto bZ
	}
	aT = 0
b0:
	p = aT
	goto aZ
bZ:
	aT = -1
	goto b0
ab:
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = iI
	Fn2471(m, b+4640, b+896, b+880)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = iK
	goto v
a0:
	if B&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto u
a2:
	if base.F64_gt(e, float64(0)) != 0 {
		goto b1
	}
	aU = 0
b2:
	q = aU
	goto a3
b1:
	aU = -1
	goto b2
w:
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = b0
	goto x
ac:
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = i8
	Fn1759(m, b+4640, b+848, b+832)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = ja
	goto a6
a4:
	if C&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto x
y:
	b7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = b7
	goto z
a7:
	if aW&-129 != 67 {
		goto b3
	}
	b3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = b3
	b4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = b4
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ji
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b4
	Fn1679(m, b+4640, b+768, b+752)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = jk
	goto ad
a8:
	if D&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto z
b3:
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = b5
	b6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = b6
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = jm
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b6
	Fn2471(m, b+4640, b+800, b+784)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	jn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = jo
	goto ad
A:
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = jA
	goto ba
B:
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = jJ
	goto bb
ae:
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = jR
	Fn1974(m, b+4640, b+592, b+576)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cl
	jS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = jS
	ap = cl
	goto bc
C:
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j0
	Fn1593(m, b+4640, b+560, b+544)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = j2
	goto af
bd:
	if cm != 1 {
		goto C
	}
	if ap != 1 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 1
	kr = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	ks = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_add(kr, ks)
	goto af
}
