package p140

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p139"
	"unsafe"
)

func Fn269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cr, b, cs, ct, cu, an, c, e, cv, f, L, cw, ao, ap, aq, cx int32
	var cy, cz, ar, g, cA, h, N, cB, as, at, au, cC, cD, cE, cF, cG int32
	var cH, av, i, cI, j, O, cJ, aw, ax, ay, cK, cL, cM, cN, cO, cP int32
	var cQ, az, k, cR, l, P, cS, aA, aB, aC, cT, cU, cV, cW, aD, n int32
	var cX, o, Q, cY, aE, aF, aG, cZ, c0, c1, c2, c3, aH, p, c4, q int32
	var R, c5, aI, aJ, aK, c6, aL, aM, c7, aN, r, c8, s, S, c9, aO int32
	var aP, aQ, da, db, dc, aR, t, dd, u, T, de, aS, aT, aU, df, aV int32
	var v, dg, w, U, dh, aW, aX, aY, di, dj, dk, dl, aZ, x, dm, y int32
	var V, dn, a0, a1, a2, do, dp, dq, a3, z, dr, A, W, ds, a4, a5 int32
	var a6, dt, du, dv, dw, a7, B, dx, C, X, dy, a8, a9, ba, dz, dA int32
	var bb, D, dB, E, Y, dC, bc, bd, be, dD, bf, F, dE, G, Z, dF int32
	var bg, bh, bi, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, aa, ab int32
	var dR, dS, dT, dU, bj, H, dV, I, ac, dW, bk, bl, bm, dX, dY, dZ int32
	var d0, bn, J, d1, K, ad, d2, bo, bp, bq, d3, d4, d5, d6 int32
	var d, d7, d8, d9, ea, eb, ec, br, bs, ed, ee, bt, ef, eg, eh, ei int64
	var ej, ek, el, em, ae, af, bu, bv, en, eo, ep, eq, ag, er, es, et int64
	var bw, bx, eu, ev, ew, ex, ey, ez, by, bz, bA, eA, bB, eB, eC, eD int64
	var eE, bC, eF, eG, bD, eH, eI, eJ, eK, eL, eM, bE, bF, eN, eO, eP int64
	var eQ, eR, eS, eT, eU, eV, eW, eX, eY, bG, bH, eZ, e0, bI, bJ, bK int64
	var bL, e1, e2, e3, e4, bM, bN, e5, e6, e7, e8, e9, fa, fb, fc, bO int64
	var bP, bQ, bR, fd, fe, ff, fg, fh, bS, bT, fi, fj, fk, fl, fm, fn int64
	var fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, bU, bV, fy, fz, fA, fB int64
	var bW, bX, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP int64
	var fQ, fR, ah, ai, bY, bZ, fS, fT, b0, fU, fV, fW, fX, fY, fZ, f0 int64
	var f1, f2, f3, aj, ak, b1, b2, f4, f5, f6, f7, f8, f9, ga, gb, gc int64
	var gd, ge, gf, b3, b4, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr int64
	var gs, gt, gu, gv, gw, b5, gx, gy, gz, b6, gA, gB, b7, b8, b9, ca int64
	var gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR int64
	var cb, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6 int64
	var g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm int64
	var cc, cd, ce, cf, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy int64
	var hz, hA, hB, hC, hD, hE, al, am, cg, ch, hF, hG, hH, hI int64
	var hJ, hK, ci, cj, hL, hM, ck, cl, hN, hO, cm, hP, hQ, hR, hS, hT float64
	var hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, cn, co, h4, h5, h6, h7 float64
	var h8, h9, ia, ib, cp, cq, ic, id, ie, ig float64
	cr = m.G0
	b = cr - 3936
	m.G0 = b
	if 33030144 <= uint32(b+1872) {
		goto e
	}
	cs = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cs-(b+1872)) < 131073 {
		goto e
	}
	Fn8678(m, b+1872)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
e:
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
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = d
	cu = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if cu != 0 {
		goto D
	}
	Fn9120(m, b+1856, 2)
	a = m.M
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(l4))) = d8
D:
	an = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	hJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d9 == 7 {
		goto E
	}
	e = an
F:
	if e == 0 {
		f = an
		goto G
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = cv
G:
	if f == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[2])))
	if int32(uint32(L)>>16) != f {
		goto f
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	ao = c + cw
	ap = L & 65535
	aq = ap << 3
	ea = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = ea
	hK = *(*float64)(unsafe.Add(a, uint32(ao+aq+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = hK
H:
	br = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = br
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ee
	Fn9881(m, b+1648, b+1440, b+1424)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if 1 < uint64(bt+-1) {
		goto I
	}
	ci = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	cj = float64(0)
	if base.F64_gt(ci, cj)|base.F64_lt(ci, cj) == 1 {
		goto g
	}
h:
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ei
	ar = 0
	hL = *(*float64)(unsafe.Add(a, uint32(l2)))
	ej = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ej == 7 {
		goto J
	}
	g = ar
K:
	if g == 0 {
		h = ar
		goto L
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = cA
L:
	if h == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[3])))
	if int32(uint32(N)>>16) != h {
		goto i
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	as = c + cB
	at = N & 65535
	au = at << 3
	ek = int64(*(*uint8)(unsafe.Add(a, uint32(as+at+au&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = ek
	hM = *(*float64)(unsafe.Add(a, uint32(as+au+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = hM
M:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ae
	bu = 4638777984935788544
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bu
	bv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = af
	en = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bu
	Fn9870(m, b+3920, b+1376, b+1360, b+1344)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = eq
	Fn10157(m, b+3920, b+1328, 135424, 3533064)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ag
	er = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = er
	if 1 < uint64(ag+-1) {
		goto N
	}
	ck = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	cl = float64(0)
	if base.F64_gt(ck, cl)|base.F64_lt(ck, cl) == 1 {
		goto j
	}
b:
	av = 0
	hN = *(*float64)(unsafe.Add(a, uint32(l2)))
	ew = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ew == 7 {
		goto O
	}
	i = av
P:
	if i == 0 {
		j = av
		goto Q
	}
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = cI
Q:
	if j == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[4])))
	if int32(uint32(O)>>16) != j {
		goto k
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	aw = c + cJ
	ax = O & 65535
	ay = ax << 3
	ex = int64(*(*uint8)(unsafe.Add(a, uint32(aw+ax+ay&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = ex
	hO = *(*float64)(unsafe.Add(a, uint32(aw+ay+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = hO
R:
	by = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = by
	Fn10157(m, b+3920, b+1248, 97528, 3533280)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bA
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = eA
	cm = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = 4636244710145392640
	bB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = bB
	if bA != bB {
		goto S
	}
	if base.F64_ge(cm, float64(93)) == 0 {
		goto c
	}
	if base.F64_le(cm, float64(134)) != 0 {
		goto l
	}
c:
	c2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c2 == 0 {
		goto T
	}
	bM = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bM
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bN
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bM
	Fn9166(m, b+1824, b+992, 111736, b+976, 3533640, 1)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = e8
	aH = 0
	hT = *(*float64)(unsafe.Add(a, uint32(l2)))
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e9 == 7 {
		goto U
	}
	p = aH
V:
	if p == 0 {
		q = aH
		goto W
	}
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = c4
W:
	if q == 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[5])))
	if int32(uint32(R)>>16) != q {
		goto m
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	aI = c + c5
	aJ = R & 65535
	aK = aJ << 3
	fa = int64(*(*uint8)(unsafe.Add(a, uint32(aI+aJ+aK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = fa
	hU = *(*float64)(unsafe.Add(a, uint32(aI+aK+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = hU
X:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bP
	bQ = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bQ
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(l1)
	aL = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(aL)
	aM = c + aL
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(aM)+1232)))
	hV = *(*float64)(unsafe.Add(a, uint32(aM)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = hV
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bR
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fd
	Fn10157(m, b+1728, b+944, 302400, 3533784)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	aN = 0
	hW = *(*float64)(unsafe.Add(a, uint32(l2)))
	fe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fe == 7 {
		goto Y
	}
	r = aN
Z:
	if r == 0 {
		s = aN
		goto aa
	}
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = c8
aa:
	if s == 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[6])))
	if int32(uint32(S)>>16) != s {
		goto n
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aO = c + c9
	aP = S & 65535
	aQ = aP << 3
	ff = int64(*(*uint8)(unsafe.Add(a, uint32(aO+aP+aQ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = ff
	hX = *(*float64)(unsafe.Add(a, uint32(aO+aQ+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = hX
ab:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bS
	Fn10157(m, b+1696, b+912, 262944, 3533928)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fl = *(*int64)(unsafe.Add(a, uint32(l2)))
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fk
	Fn9876(m, b+3920, b+896, b+880, b+864, b+848)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
ac:
	fq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ft
	aR = 0
	hY = *(*float64)(unsafe.Add(a, uint32(l2)))
	fu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fu == 7 {
		goto ad
	}
	t = aR
ae:
	if t == 0 {
		u = aR
		goto af
	}
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = dd
af:
	if u == 0 {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[7])))
	if int32(uint32(T)>>16) != u {
		goto o
	}
	de = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aS = c + de
	aT = T & 65535
	aU = aT << 3
	fv = int64(*(*uint8)(unsafe.Add(a, uint32(aS+aT+aU&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = fv
	hZ = *(*float64)(unsafe.Add(a, uint32(aS+aU+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = hZ
ag:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bU
	aV = 0
	h0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	fy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fy == 7 {
		goto ah
	}
	v = aV
ai:
	if v == 0 {
		w = aV
		goto aj
	}
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = dg
aj:
	if w == 0 {
		goto p
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[8])))
	if int32(uint32(U)>>16) != w {
		goto p
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aW = c + dh
	aX = U & 65535
	aY = aX << 3
	fz = int64(*(*uint8)(unsafe.Add(a, uint32(aW+aX+aY&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = fz
	h1 = *(*float64)(unsafe.Add(a, uint32(aW+aY+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = h1
ak:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bX
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fE
	Fn9870(m, b+3920, b+800, b+784, b+768)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fH
	dk = *(*int32)(unsafe.Add(a, uint32(b)+1864))
	if dk == 0 {
		goto al
	}
	fI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fL
	Fn9166(m, b+1760, b+752, 127936, b+736, 3534144, 1)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fN
	aZ = 0
	h2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	fO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fO == 7 {
		goto am
	}
	x = aZ
an:
	if x == 0 {
		y = aZ
		goto ao
	}
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = dm
ao:
	if y == 0 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[9])))
	if int32(uint32(V)>>16) != y {
		goto q
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	a0 = c + dn
	a1 = V & 65535
	a2 = a1 << 3
	fP = int64(*(*uint8)(unsafe.Add(a, uint32(a0+a1+a2&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = fP
	h3 = *(*float64)(unsafe.Add(a, uint32(a0+a2+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = h3
ap:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ah
	bY = 4635400285215260672
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bY
	bZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ah
	fS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fS
	Fn9870(m, b+1568, b+704, b+688, b+672)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	if 1 < uint64(b0+-1) {
		goto aq
	}
	cn = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	co = float64(0)
	if base.F64_gt(cn, co)|base.F64_lt(cn, co) == 1 {
		goto r
	}
d:
	a7 = 0
	h6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	gc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gc == 7 {
		goto ar
	}
	B = a7
as:
	if B == 0 {
		C = a7
		goto at
	}
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = dx
at:
	if C == 0 {
		goto s
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[10])))
	if int32(uint32(X)>>16) != C {
		goto s
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	a8 = c + dy
	a9 = X & 65535
	ba = a9 << 3
	gd = int64(*(*uint8)(unsafe.Add(a, uint32(a8+a9+ba&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = gd
	h7 = *(*float64)(unsafe.Add(a, uint32(a8+ba+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = h7
au:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b3
	gg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gh
	Fn9881(m, b+1680, b+528, b+512)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = gl
	bb = 0
	h8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	gm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gm == 7 {
		goto av
	}
	D = bb
aw:
	if D == 0 {
		E = bb
		goto ax
	}
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = dB
ax:
	if E == 0 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[11])))
	if int32(uint32(Y)>>16) != E {
		goto t
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	bc = c + dC
	bd = Y & 65535
	be = bd << 3
	gn = int64(*(*uint8)(unsafe.Add(a, uint32(bc+bd+be&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = gn
	h9 = *(*float64)(unsafe.Add(a, uint32(bc+be+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = h9
ay:
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gs
	bf = 0
	ia = *(*float64)(unsafe.Add(a, uint32(l2)))
	gt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gt == 7 {
		goto az
	}
	F = bf
aA:
	if F == 0 {
		G = bf
		goto aB
	}
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = dE
aB:
	if G == 0 {
		goto u
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[12])))
	if int32(uint32(Z)>>16) != G {
		goto u
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	bg = c + dF
	bh = Z & 65535
	bi = bh << 3
	gu = int64(*(*uint8)(unsafe.Add(a, uint32(bg+bh+bi&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = gu
	ib = *(*float64)(unsafe.Add(a, uint32(bg+bi+Z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = ib
aC:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = b5
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gx
	if base.I32_wrap_i64(b5) != 6 {
		goto aD
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gz
	Fn8778(m, b+1520, b+400)
	a = m.M
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	if 1 < uint64(b6+-1) {
		goto aE
	}
	cp = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	cq = float64(0)
	if base.F64_gt(cp, cq)|base.F64_lt(cp, cq) == 1 {
		goto v
	}
w:
	dQ = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	aa = Fn10049(m, dQ, 72)
	a = m.M
	ab = c + aa
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aa + 16
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	cb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cb
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(aa)
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gV = *(*int64)(unsafe.Add(a, uint32(l2)))
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gU
	Fn9302(m, b+3920, b+304, b+288, b+272)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gY
aF:
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = g0
aG:
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	g4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g3
	Fn9870(m, b+3920, b+256, b+240, b+224)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = g8
	dT = *(*int32)(unsafe.Add(a, uint32(b)+1864))
	if dT == 0 {
		goto aH
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hc
	Fn9166(m, b+3920, b+208, 127048, b+192, 3534720, 1)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hi
	bj = 0
	ic = *(*float64)(unsafe.Add(a, uint32(l2)))
	hj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hj == 7 {
		goto aI
	}
	H = bj
aJ:
	if H == 0 {
		I = bj
		goto aK
	}
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = dV
aK:
	if I == 0 {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[14])))
	if int32(uint32(ac)>>16) != I {
		goto x
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	bk = c + dW
	bl = ac & 65535
	bm = bl << 3
	hk = int64(*(*uint8)(unsafe.Add(a, uint32(bk+bl+bm&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = hk
	id = *(*float64)(unsafe.Add(a, uint32(bk+bm+ac&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = id
aL:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cd
	ce = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ce
	cf = 4682233433244565504
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cd
	hn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ce
	Fn9876(m, b+3920, b+160, b+144, b+128, b+112)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = hs
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+1864))
	if dZ == 0 {
		goto aM
	}
	ht = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hw
	Fn9166(m, b+3920, b+96, 127048, b+80, 3534864, 1)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = hA
	bn = 0
	ie = *(*float64)(unsafe.Add(a, uint32(l2)))
	hB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hB == 7 {
		goto aN
	}
	J = bn
aO:
	if J == 0 {
		K = bn
		goto aP
	}
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = d1
aP:
	if K == 0 {
		goto y
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[15])))
	if int32(uint32(ad)>>16) != K {
		goto y
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	bo = c + d2
	bp = ad & 65535
	bq = bp << 3
	hC = int64(*(*uint8)(unsafe.Add(a, uint32(bo+bp+bq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = hC
	ig = *(*float64)(unsafe.Add(a, uint32(bo+bq+ad&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = ig
z:
	al = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = am
	cg = 4681604512593477632
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cg
	ch = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	hF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hI
	*(*int64)(unsafe.Add(a, uint32(b))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ch
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
aQ:
	m.G0 = b + 3936
	return
a:
	return
E:
	e = base.I32_trunc_sat_f64_u(hJ)
	goto F
f:
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ec
	Fn9162(m, b+3920, b+1456, 268008, 3532920)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto H
aM:
	Fn10017(m, 42, 96824)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	Fn10017(m, 42, 96824)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto aQ
I:
	if bt == 0 {
		goto h
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eg
	cz = Fn10003(m, b+1408)
	a = m.M
	if cz == 0 {
		goto h
	}
	goto g
J:
	g = base.I32_trunc_sat_f64_u(hL)
	goto K
i:
	el = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = em
	Fn9162(m, b+3920, b+1392, 267928, 3532992)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto M
aR:
	Fn10017(m, 42, 96824)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn10017(m, 42, 96824)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn10017(m, 42, 96824)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	Fn10017(m, 42, 96824)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eI
	az = 0
	hP = *(*float64)(unsafe.Add(a, uint32(l2)))
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eJ == 7 {
		goto aT
	}
	k = az
aU:
	if k == 0 {
		l = az
		goto aV
	}
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = cR
aV:
	if l == 0 {
		goto A
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[16])))
	if int32(uint32(P)>>16) != l {
		goto A
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	aA = c + cS
	aB = P & 65535
	aC = aB << 3
	eK = int64(*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = eK
	hQ = *(*float64)(unsafe.Add(a, uint32(aA+aC+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = hQ
aW:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bE
	eN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eO
	Fn9881(m, b+1792, b+1152, b+1136)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+1832))
	if cV == 0 {
		goto aS
	}
	eP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eS
	Fn9166(m, b+1776, b+1120, 111736, b+1104, 3533424, 1)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eU
	aD = 0
	hR = *(*float64)(unsafe.Add(a, uint32(l2)))
	eV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eV == 7 {
		goto aX
	}
	n = aD
aY:
	if n == 0 {
		o = aD
		goto aZ
	}
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = cX
aZ:
	if o == 0 {
		goto B
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[17])))
	if int32(uint32(Q)>>16) != o {
		goto B
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	aE = c + cY
	aF = Q & 65535
	aG = aF << 3
	eW = int64(*(*uint8)(unsafe.Add(a, uint32(aE+aF+aG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = eW
	hS = *(*float64)(unsafe.Add(a, uint32(aE+aG+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = hS
a0:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bG
	eZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = e0
	Fn10157(m, b+3920, b+1072, 111736, 3533568)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bJ
	bK = 4638777984935788544
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bK
	bL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bL
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e3
	Fn9876(m, b+3920, b+1056, b+1040, b+1024, b+1008)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto ac
a1:
	bC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = bC
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eG
	bD = 4638918722424143872
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bC
	cP = Fn10149(m, b+1200, b+1184)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if 0 < cP {
		goto c
	}
	goto l
a2:
	Fn10017(m, 42, 96824)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cG == 0 {
		goto a2
	}
	bw = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bw
	bx = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bx
	eu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bw
	Fn9166(m, b+1840, b+1296, 135424, b+1280, 3533136, 1)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto b
N:
	if ag == 0 {
		goto b
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = et
	cF = Fn10003(m, b+1312)
	a = m.M
	if cF == 0 {
		goto b
	}
	goto j
O:
	i = base.I32_trunc_sat_f64_u(hN)
	goto P
k:
	ey = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ez
	Fn9162(m, b+3920, b+1264, 245536, 3533208)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto R
S:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eE
	cM = Fn10149(m, b+1232, b+1216)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if uint32(cM) < 2 {
		goto a1
	}
	goto c
aT:
	k = base.I32_trunc_sat_f64_u(hP)
	goto aU
A:
	eL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eM
	Fn9162(m, b+3920, b+1168, 269720, 3533352)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto aW
aX:
	n = base.I32_trunc_sat_f64_u(hR)
	goto aY
B:
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eY
	Fn9162(m, b+3920, b+1088, 270184, 3533496)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto a0
U:
	p = base.I32_trunc_sat_f64_u(hT)
	goto V
m:
	fb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fc
	Fn9162(m, b+3920, b+960, 245448, 3533712)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto X
Y:
	r = base.I32_trunc_sat_f64_u(hW)
	goto Z
n:
	fg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fh
	Fn9162(m, b+3920, b+928, 245536, 3533856)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto ab
ad:
	t = base.I32_trunc_sat_f64_u(hY)
	goto ae
o:
	fw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fx
	Fn9162(m, b+3920, b+832, 305904, 3534000)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto ag
ah:
	v = base.I32_trunc_sat_f64_u(h0)
	goto ai
p:
	fA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fB
	Fn9162(m, b+3920, b+816, 304496, 3534072)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto ak
am:
	x = base.I32_trunc_sat_f64_u(h2)
	goto an
q:
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fR
	Fn9162(m, b+3920, b+720, 264544, 3534216)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto ap
r:
	fW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fZ
	a3 = 0
	h4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f0 == 7 {
		goto a3
	}
	z = a3
a4:
	if z == 0 {
		A = a3
		goto a5
	}
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = dr
a5:
	if A == 0 {
		goto C
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[18])))
	if int32(uint32(W)>>16) != A {
		goto C
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	a4 = c + ds
	a5 = W & 65535
	a6 = a5 << 3
	f1 = int64(*(*uint8)(unsafe.Add(a, uint32(a4+a5+a6&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = f1
	h5 = *(*float64)(unsafe.Add(a, uint32(a4+a6+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = h5
a6:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aj
	b1 = 4683247182965374976
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = b1
	b2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aj
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f4
	Fn9870(m, b+1744, b+624, b+608, b+592)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b)+1816))
	if dv == 0 {
		goto aR
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f9
	Fn9166(m, b+3920, b+576, 123848, b+560, 3534360, 1)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gb
	goto d
aq:
	if b0 == 0 {
		goto d
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fV
	dq = Fn10003(m, b+656)
	a = m.M
	if dq == 0 {
		goto d
	}
	goto r
a3:
	z = base.I32_trunc_sat_f64_u(h4)
	goto a4
C:
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f3
	Fn9162(m, b+3920, b+640, 307744, 3534288)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto a6
ar:
	B = base.I32_trunc_sat_f64_u(h6)
	goto as
s:
	ge = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gf
	Fn9162(m, b+3920, b+544, 244960, 3534432)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto au
av:
	D = base.I32_trunc_sat_f64_u(h8)
	goto aw
t:
	gp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gq
	Fn9162(m, b+3920, b+496, 307448, 3534504)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto ay
az:
	F = base.I32_trunc_sat_f64_u(ia)
	goto aA
u:
	gv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gw
	Fn9162(m, b+3920, b+480, 306520, 3534576)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto aC
aD:
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gJ
	Fn10157(m, b+1664, b+464, 207472, 6208224)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gP
	Fn9870(m, b+3920, b+448, b+432, b+416)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gR
	goto aG
v:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b7
	Fn10157(m, b+3920, b+368, 207472, 3534648)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b9
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gF
	Fn9870(m, b+3920, b+352, b+336, b+320)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gH
	goto aF
aE:
	if b6 == 0 {
		goto w
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gB
	dH = Fn10003(m, b+384)
	a = m.M
	if dH == 0 {
		goto w
	}
	goto v
aI:
	H = base.I32_trunc_sat_f64_u(ic)
	goto aJ
x:
	hl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hm
	Fn9162(m, b+3920, b+176, 245008, 3534792)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto aL
aN:
	J = base.I32_trunc_sat_f64_u(ie)
	goto aO
y:
	hD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hE
	Fn9162(m, b+3920, b+64, 245008, 3534936)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto z
	goto z
}
func Fn1043(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bo, b, bp, bq, e, br, bs, bt, bu, bv, bw, bx, by, B, C, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, D, f, E, i, F, G, H, I, J, K int32
	var q, bW, bX, bY, bZ, b0, L, g, r, s, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, N, cb, t, cc, cd, ce, cf, cg, ch, ci, cj, O int32
	var j, k, P, ck, cl, u, cm, cn, co, cp, cq, cr, cs, l, n, Q int32
	var ct, cu, cv, cw, o, p, R, cx, cy, cz, cA, cB int32
	var c, cC, cD, S, cE, cF, T, cG, cH, cI, cJ, cK, cL, cM, cN, cO int64
	var U, V, W, X, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int64
	var c1, c2, c3, Y, Z, aa, ab, c4, c5, c6, c7, c8, c9, da, db, dc int64
	var dd, de, df, dg, ac, ad, ae, af, dh, di, dj, dk, dl, dm, dn, do int64
	var dp, dq, dr, ag, ah, ai, aj, ds, dt, du, dv, dw, dx, dy, dz, dA int64
	var dB, dC, ak, al, am, an, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM int64
	var ao, dN, dO, dP, dQ, dR, dS, dT, dU, dV, ap, aq, ar, as, dW, dX int64
	var at, au, dY, dZ, d0, d1, d2, d3, av, d4, d5, d6, d7, d8, d9, aw int64
	var ax, ay, az, ea, eb, ec, ed, ee, ef, aA, aB, eg, eh, ei, ej, aC int64
	var aD, ek, el, em, en, eo, ep, eq, er, es, et, aE, eu, ev, ew, ex int64
	var ey, h, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM int64
	var eN, eO, eP, eQ, eR, eS, v, eT, eU, eV, aF, aG, eW, eX, eY, eZ int64
	var aH, aI, e0, aJ, e1, e2, e3, e4, e5, aK, e6, e7, w, e8, aL, e9 int64
	var fa, aM, aN, aO, fb, fc, fd, fe, ff, fg, fh, aP, aQ, aR, fi, fj int64
	var fk, fl, fm, fn, fo, fp, fq, fr, fs, aS, aT, aU, ft, fu, fv, fw int64
	var aV, fx, fy, fz, fA, fB, fC, fD, fE, fF, aW, aX, aY, aZ, fG, fH int64
	var fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, a0, a1, fS, fT, x, fU int64
	var fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga int64
	var gb, a2, a3, gc, gd, y, ge, gf, a4, gg, gh, gi, gj, gk, gl, gm int64
	var a5, a6, z, A, gn, gp, gq, gr, gs, gt, gu, gv, a7, gw, gx, gy int64
	var gz, gA, gB, gC, a8, a9, ba, bb, bc, bd, gD, gE, gF, gG, be, bf int64
	var gH, gI, gJ int64
	var bg, bh, bi, gK, gL, gM, gN, bj, bk, d, gO, gP, gQ, gR, gS, gT float64
	var bl, gU, gV, gW, bm, bn, gX float64
	_ = bW
	bo = m.G0
	b = bo - 4640
	m.G0 = b
	if 33030144 <= uint32(b+2576) {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bp-(b+2576)) < 131073 {
		goto g
	}
	Fn8678(m, b+2576)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
g:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e == 72 {
		goto A
	}
	cC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cD
	Fn9872(m, b+4624, b+1536)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	S = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	if S == 1 {
		goto B
	}
	if base.I32_wrap_i64(S) != 1 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(bg) == 2 {
		goto i
	}
h:
	dL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dM
	Fn9872(m, b+2560, b+1280)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
C:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = 4607182418800017408
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ao
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	if dN != ao {
		goto D
	}
	gM = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	if base.F64_le(gM, float64(1)) != 0 {
		goto j
	}
E:
	D = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	E = Fn10106(m, D, 2)
	a = m.M
	i = f + E
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_convert_i32_u(E)
	F = b + 1840
	G = b + 1888
	H = b + 1680
	I = b + 1648
	J = b + 1760
	K = b + 1728
	q = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	bW = base.B2i32(e != 72)
	d = float64(0)
F:
	if e != 72 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 1
	gO = *(*float64)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(gO))))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(bX)
H:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = d
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aE
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	if eu != aE {
		goto I
	}
	gP = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	if base.F64_lt(d, gP) != 0 {
		goto k
	}
J:
	cy = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if cy == 0 {
		goto K
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = a9
	ba = 4681420344395825152
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ba
	bb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bb
	Fn9303(m, b+2544, b+896, b+880, -2121884290)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bc
	bd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bd
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gG
	Fn9870(m, b+4624, b+864, b+848, b+832)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
l:
	gX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gJ
	*(*float64)(unsafe.Add(a, uint32(l0))) = gX
m:
	m.G0 = b + 4640
	return
a:
	return
b:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dK
	goto m
n:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = dI
	goto b
c:
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dy&4294967167 != 67 {
		goto L
	}
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = dA
M:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = al
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = am
	an = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = an
	Fn10143(m, b+2512, 3, b+2096)
	a = m.M
	dD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dG
	Fn9179(m, b+2544, b+1312, b+1296)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto n
A:
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	gK = *(*float64)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(B+base.I32_trunc_sat_f64_u(gK))))
	if C == 2 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(C)
	goto C
i:
	if e != 81 {
		goto O
	}
	cE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cF
	Fn8778(m, b+2192, b+1440)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if 1 < uint64(T+-1) {
		goto P
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	bi = float64(0)
	if base.F64_gt(bh, bi)|base.F64_lt(bh, bi) == 1 {
		goto o
	}
	goto c
B:
	if base.F64_ne(bg, float64(2)) != 0 {
		goto h
	}
	goto i
O:
	cV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cW
	Fn10157(m, b+2480, b+1520, 97264, 6286128)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cZ&4294967167 != 67 {
		goto Q
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = c1
R:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = Z
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aa
	ab = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ab
	Fn10143(m, b+2400, 3, b+2048)
	a = m.M
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = c6
	Fn9870(m, b+2560, b+1488, b+1472, b+1456)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
o:
	cI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cJ
	Fn10157(m, b+2512, b+1408, 97264, 5347104)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cK&4294967167 != 67 {
		goto S
	}
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = cM
T:
	U = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = V
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = W
	X = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = X
	Fn10143(m, b+2464, 3, b+2144)
	a = m.M
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cS = *(*int64)(unsafe.Add(a, uint32(l1)))
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cR
	Fn9870(m, b+2544, b+1376, b+1360, b+1344)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto n
P:
	if T == 0 {
		goto c
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cH
	bs = Fn10003(m, b+1424)
	a = m.M
	if bs == 0 {
		goto c
	}
	goto o
S:
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cO
	Fn9072(m, b+4624, b+1392)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto T
Q:
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = c3
	Fn9072(m, b+4624, b+1504)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto R
N:
	gL = *(*float64)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(B+base.I32_trunc_sat_f64_u(gL))+12))
	if bz == 0 {
		goto U
	}
	da = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = db
	Fn10157(m, b+2512, b+112, 97264, 5347032)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dc&4294967167 != 67 {
		goto V
	}
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = de
W:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ae
	af = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = af
	Fn10143(m, b+2464, 3, b+2256)
	a = m.M
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dk = *(*int64)(unsafe.Add(a, uint32(l1)))
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dj
	Fn9870(m, b+2544, b+80, b+64, b+48)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
X:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = dx
	goto b
U:
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dn&4294967167 != 67 {
		goto Y
	}
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = dp
Z:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ai
	aj = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = aj
	Fn10143(m, b+2512, 3, b+2208)
	a = m.M
	ds = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b))) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dv
	Fn9192(m, b+2544, b+16, b)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto X
V:
	df = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dg
	Fn9072(m, b+4624, b+96)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto W
Y:
	dq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dr
	Fn9072(m, b+4624, b+32)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto Z
L:
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dC
	Fn9072(m, b+4624, b+1328)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto M
j:
	if e == 81 {
		goto aa
	}
	if e != 72 {
		goto ab
	}
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[0]))
	gN = *(*float64)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+base.I32_trunc_sat_f64_u(gN))+12))
	if bM == bK {
		goto ac
	}
	dS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dV
	Fn10157(m, b+2496, b+1104, 97264, 5347176)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ap
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = as
	dW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dW
	Fn9870(m, b+2528, b+1088, b+1072, b+1056)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
ad:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = d1
p:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ep
	goto m
D:
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dR
	bI = Fn10149(m, b+1264, b+1248)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if 0 < bI {
		goto E
	}
	goto j
q:
	em = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = en
	goto p
d:
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aC
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aD
	ek = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aC
	Fn9179(m, b+2528, b+1136, b+1120)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto q
ab:
	ec = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ef
	Fn10157(m, b+2464, b+1008, 97264, 6286200)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aA
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aB
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ej = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ei
	Fn9870(m, b+2544, b+992, b+976, b+960)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto p
aa:
	d2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = d3
	Fn8778(m, b+2000, b+1232)
	a = m.M
	av = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	if 1 < uint64(av+-1) {
		goto ae
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	bk = float64(0)
	if base.F64_gt(bj, bk)|base.F64_lt(bj, bk) == 1 {
		goto r
	}
	goto d
ac:
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = at
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = au
	dY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = at
	Fn9192(m, b+2528, b+1040, b+1024)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto ad
r:
	d6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = d9
	Fn10157(m, b+2496, b+1200, 97264, 5347248)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aw
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = az
	ea = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	eb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ea
	Fn9870(m, b+2528, b+1184, b+1168, b+1152)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto q
ae:
	if av == 0 {
		goto d
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = d5
	bQ = Fn10003(m, b+1216)
	a = m.M
	if bQ == 0 {
		goto d
	}
	goto r
G:
	eq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = er
	Fn9872(m, b+4624, b+944)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = et
	goto H
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = d
	if e != 72 {
		goto af
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto s
	}
	g = base.I32_trunc_sat_f64_u(d)
ag:
	if 2147483646 < uint32(g) {
		goto t
	}
	if base.F64_ne(d, base.F64_convert_i32_u(g)) != 0 {
		goto t
	}
	gQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = base.I32_trunc_sat_f64_u(gQ)
	s = f + r
	b1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(b1) <= uint32(g) {
		goto e
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(b2) <= uint32(g) {
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	h = *(*int64)(unsafe.Add(a, uint32(f+b3+g<<3)))
	if h == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(h) {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = h
f:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = aI
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = e0
	if base.I32_wrap_i64(aI) != 0 {
		goto ai
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(r)
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aJ
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e1
	Fn9424(m, b+2512, b+624, g)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
ai:
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = e3
	N = r
aj:
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = e5
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = aK
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = aK
	cb = *(*int32)(unsafe.Add(a, uint32(f+N)))
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_u(cb)
	t = b + 2528
u:
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 1
	gT = *(*float64)(unsafe.Add(a, uint32(t)))
	bl = base.F64_add(gT, float64(-2))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = bl
	if base.F64_lt(d, bl) != 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = d
	if e != 72 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 1
	gU = *(*float64)(unsafe.Add(a, uint32(l1)))
	cc = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(gU))))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(cc)
	u = b + 2480
x:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 1
	gW = *(*float64)(unsafe.Add(a, uint32(u)))
	bm = base.F64_add(gW, float64(-2))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = bm
	bn = bm
ak:
	if base.F64_ne(d, bn) != 0 {
		goto al
	}
	cm = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if cm == 0 {
		goto am
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aW
	Fn10157(m, b+4624, b+432, 111680, 5347392)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aY
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if fG&4294967167 != 67 {
		goto an
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = fI
ao:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fN&4294967167 != 67 {
		goto ap
	}
	fO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = fP
aq:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = a1
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(K))) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = fT
	*(*int64)(unsafe.Add(a, uint32(J))) = a1
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = a0
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = x
	Fn10143(m, b+2304, 5, b+1712)
	a = m.M
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fZ
	Fn9870(m, b+2400, b+384, b+368, b+352)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
ar:
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = gm
y:
	d = base.F64_add(d, float64(1))
	goto F
I:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ey
	bZ = Fn10149(m, b+928, b+912)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ != -1 {
		goto J
	}
	goto k
as:
	if w == 1 {
		u = b + 2480
		goto x
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fF
	Fn9067(m, b+4624, b+592)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	u = b + 4624
	goto x
v:
	cf = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if cf == 0 {
		goto at
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aN
	Fn10157(m, b+2416, b+256, 111680, 5347320)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if fd&4294967167 != 67 {
		goto au
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ff
av:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = aQ
	*(*int64)(unsafe.Add(a, uint32(G))) = aQ
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = aP
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = 4687098222441660416
	Fn10143(m, b+2368, 3, b+1872)
	a = m.M
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fn
	Fn9870(m, b+2480, b+224, b+208, b+192)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
aw:
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = fD
	goto y
w:
	e6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e7
	Fn9872(m, b+4624, b+608)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = w
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = e8
	if base.I32_wrap_i64(w) != 4 {
		goto as
	}
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aL
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fa
	aM = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aL
	Fn9070(m, b+2464, 1, b+576, b+560)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	gV = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	bn = gV
	goto ak
e:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aH
	goto f
z:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = d
	eR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eS
	Fn9872(m, b+4624, b+720)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = v
	eT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = eT
	if base.I32_wrap_i64(v) == 4 {
		goto ax
	}
	if v == 1 {
		t = b + 2528
		goto u
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eV
	Fn9067(m, b+4624, b+704)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	t = b + 4624
	goto u
ay:
	eJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eM
	Fn9878(m, b+4624, b+784, b+768)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = eO
	goto z
t:
	eF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eI
	Fn9878(m, b+2528, b+656, b+640)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	gR = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = base.I32_trunc_sat_f64_u(gR)
	goto aj
af:
	if e&-129 != 67 {
		goto ay
	}
	ez = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eC
	Fn9060(m, b+4624, b+752, b+736)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = eE
	goto z
s:
	if base.F64_gt(d, float64(0)) != 0 {
		goto az
	}
	L = 0
aA:
	g = L
	goto ag
az:
	L = -1
	goto aA
ah:
	if h&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto f
ax:
	aF = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = aF
	aG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aG
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aG
	Fn9070(m, b+4624, 1, b+688, b+672)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = eZ
	gS = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	if base.F64_lt(d, gS) != 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = d
	goto w
at:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if fo&4294967167 != 67 {
		goto aB
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = fq
aC:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = aT
	*(*int64)(unsafe.Add(a, uint32(F))) = aT
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = aS
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = 4687098222441660416
	O = b + 4624
	Fn10143(m, O, 3, b+1824)
	a = m.M
	ft = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = fu
	j = Fn10049(m, q, 72)
	a = m.M
	k = f + j
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j + 16
	P = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fw
	Fn10109(m, j, P, b+160)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(j)
	aV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aV
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fz
	Fn9301(m, O, b+144, b+128)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = fB
	goto aw
au:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fh
	Fn9072(m, b+4624, b+240)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto av
aB:
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fs
	Fn9072(m, b+4624, b+176)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto aC
al:
	cu = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if cu == 0 {
		goto aD
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a5
	Fn10157(m, b+4624, b+544, 111680, 5347464)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = z
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gr
	Fn9870(m, b+4624, b+528, b+512, b+496)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = gt
aE:
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = gC
	goto y
am:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if f0&4294967167 != 67 {
		goto aF
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = f2
aG:
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f7&4294967167 != 67 {
		goto aH
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = f9
aI:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = a3
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(I))) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = gd
	*(*int64)(unsafe.Add(a, uint32(H))) = a3
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = a2
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = y
	Fn10143(m, b+2352, 5, b+1632)
	a = m.M
	l = Fn10049(m, q, 72)
	a = m.M
	n = f + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l + 16
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gf
	Fn10109(m, l, Q, b+304)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(l)
	a4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a4
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gi
	Fn9301(m, b+4624, b+288, b+272)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = gk
	goto ar
an:
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fK
	Fn9072(m, b+4624, b+416)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto ao
ap:
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fR
	Fn9072(m, b+4624, b+400)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto aq
aF:
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f4
	Fn9072(m, b+4624, b+336)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto aG
aH:
	ga = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gb
	Fn9072(m, b+4624, b+320)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto aI
aD:
	o = Fn10049(m, q, 72)
	a = m.M
	p = f + o
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o + 16
	R = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gv
	Fn10109(m, o, R, b+480)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(o)
	a7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a7
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gy
	Fn9301(m, b+4624, b+464, b+448)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = gA
	goto aE
K:
	be = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = be
	bf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bf
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bf
	Fn9192(m, b+4624, b+816, b+800)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn3552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var bJ, a, bK, bL, j, d, bM, L, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, w, bY, bZ, b0, b1, b2, N, b3, o, l, O, b4, b5 int32
	var b6, b7, b8, b9, ca, P, Q, x, p, cb, cc, cd, ce, f, R, cf int32
	var q, y, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var cu, cv, z, cw, cx, cy, cz, S, T, A, r, cA, cB, cC, cD, g int32
	var U, cE, s, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, t, cQ int32
	var V, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int32
	var c, W, X, c5, c6, Y, c7, c8, c9, da, db, dc, dd, de, df, dg int64
	var dh, Z, aa, ab, ac, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ad int64
	var ae, af, ag, ds, dt, du, dv, dw, ah, ai, dx, dy, dz, dA, dB, dC int64
	var dD, dE, aj, dF, dG, ak, dH, dI, dJ, dK, B, dL, al, am, dM, dN int64
	var C, dO, an, ao, dP, dQ, dR, dS, dT, dU, dV, dW, ap, dX, aq, ar int64
	var dY, dZ, d0, d1, d2, d3, as, u, at, au, av, d4, d5, d6, d7, aw int64
	var ax, d8, d9, ay, ea, eb, ec, ed, az, ee, aA, aB, aC, v, aD, aE int64
	var aF, aG, aH, ef, eg, aI, aJ, eh, ei, ej, ek, el, em, aK, aL, en int64
	var eo, aM, ep, aN, aO, aP, aQ, eq, er, es, et, eu, ev, ew, ex, aR int64
	var aS, aT, aU, ey, ez, eA, eB, aV, aW, eC, eD, eE, eF, k, aX, eG int64
	var D, eH, eI, eJ, aY, eK, aZ, a0, a1, eL, a2, a3, eM, eN, eO, eP int64
	var a4, a5, eQ, eR, eS, eT, eU, eV, a6, a7, eW, eX, a8, eY, eZ, e0 int64
	var e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, h, a9, fb, E, F, ba int64
	var bb, fc, fd, fe, ff, bc, fg, G, H, fh, fi, fj, fk, fl, fm, fn int64
	var fo, fp, fq, bd, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, be, bf int64
	var bg, fB, fC, fD, fE, fF, bh, bi, bj, bk, bl, bm, fG, fH, bn, fI int64
	var fJ, bo, fK, fL, bp, fM, I, J, fN, fO, fP, fQ, bq, fR, fS, fT int64
	var fU, fV, fW, fX, fY, fZ, f0, f1, br, f2, f3, f4, f5, f6, f7, f8 int64
	var f9, ga, gb, bs, bt, bu, gc, gd, ge, gf, gg, bv, bw, K, gh, gi int64
	var bx int64
	var e, by, gj, gk, gl, bz, gm, gn, gp, bA, bB, bC, bD, bE, gq, gr float64
	var gs, bF, bG, gt, gu, n, gv, bH, bI, gw, gx, gy, gz, gA, i, gB float64
	var gC, gD, gE, gF, gG, gH float64
	bJ = m.G0
	a = bJ - 4832
	m.G0 = a
	if 33030144 <= uint32(a+2768) {
		goto f
	}
	bK = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(bK-(a+2768)) < 131073 {
		goto f
	}
	Fn8678(m, a+2768)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = c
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
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = c
	e = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+2736)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = 37
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	d = j + l1
	by = *(*float64)(unsafe.Add(b, uint32(d)+8))
	W = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = W
	*(*float64)(unsafe.Add(b, uint32(a)+2720)) = by
	if W != 1 {
		goto r
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2704)) = base.F64_add(by, float64(1))
	L = 1
s:
	if L == 0 {
		goto g
	}
	c8 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if c8 != 1 {
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = 1
	gj = *(*float64)(unsafe.Add(b, uint32(a)+2704))
	gk = *(*float64)(unsafe.Add(b, uint32(l3)))
	*(*float64)(unsafe.Add(b, uint32(a)+2752)) = base.F64_add(gj, gk)
t:
	dd = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	if dd&4294967167 != 67 {
		goto u
	}
	de = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = df
v:
	Z = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = aa
	ab = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = 0
	Fn10143(m, a+2720, 3, a+2368)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2704)) = e
	ac = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	gl = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+2672)) = gl
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = ac
	di = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = di
	Fn9067(m, a+2656, a+1632)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bz = *(*float64)(unsafe.Add(b, uint32(a)+2656))
	bQ = *(*int32)(unsafe.Add(b, uint32(a)+2664))
	if bQ != 4 {
		goto w
	}
	Fn9010(m, a+2640, 1, float64(0), bz)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
x:
	dj = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = dm
	Fn9877(m, a+2688, a+1616, a+1600)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	if dn&4294967167 != 67 {
		goto y
	}
	do = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = dp
z:
	ad = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = ae
	af = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = 4689176161979203584
	Fn10143(m, a+2624, 3, a+2320)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2736)) = e
	ag = int64(*(*uint8)(unsafe.Add(b, uint32(d)+48)))
	gm = *(*float64)(unsafe.Add(b, uint32(d)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+2720)) = gm
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = ag
	ds = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = du
	Fn9878(m, a+2608, a+1568, a+1552)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2736)) = e
	dv = int64(*(*uint8)(unsafe.Add(b, uint32(d)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = dv
	gn = *(*float64)(unsafe.Add(b, uint32(d)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+2720)) = gn
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	if dw != 1 {
		goto A
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = 1
	gp = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	*(*float64)(unsafe.Add(b, uint32(a)+2704)) = base.F64_add(gp, float64(1))
B:
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = dE
	Fn9878(m, a+2288, a+1504, a+1488)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	if 1 < uint64(aj+-1) {
		goto C
	}
	bA = *(*float64)(unsafe.Add(b, uint32(a)+2288))
	bB = float64(0)
	w = base.F64_gt(bA, bB) | base.F64_lt(bA, bB) ^ 1
h:
	ak = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	if 1 < uint64(ak+-1) {
		goto D
	}
	bC = *(*float64)(unsafe.Add(b, uint32(a)+2608))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) == 1 {
		goto i
	}
j:
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2736)) = e
	bp = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	gF = *(*float64)(unsafe.Add(b, uint32(d)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+2720)) = gF
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bp
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = fM
	Fn10157(m, a+4816, a+144, 315640, 4486920)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = I
	fN = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = fQ
	Fn9870(m, a+4816, a+128, a+112, a+96)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = bq
	fR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = fR
	if bq&4294967167 != 67 {
		goto E
	}
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = fT
F:
	fW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = fX
	cY = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if cY != 72 {
		goto G
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = 1
	gG = *(*float64)(unsafe.Add(b, uint32(l2)))
	cZ = *(*int32)(unsafe.Add(b, uint32(j+base.I32_trunc_sat_f64_u(gG))))
	*(*float64)(unsafe.Add(b, uint32(a)+2576)) = base.F64_convert_i32_u(cZ)
H:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = 0
	br = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = br
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	if f2 != br {
		goto I
	}
	gH = *(*float64)(unsafe.Add(b, uint32(a)+2576))
	if base.F64_gt(gH, float64(0)) != 0 {
		goto k
	}
J:
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = 0
K:
	gc = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	if gc&4294967167 != 67 {
		goto L
	}
	gd = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = ge
l:
	bv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = bw
	K = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = 4676634170280116224
	gh = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = gi
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = K
	bx = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = K
	Fn10143(m, l0, 5, a+1728)
	b = m.M
M:
	m.G0 = a + 4832
	return
a:
	return
r:
	X = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = X
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = c6
	Y = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = X
	Fn9558(m, a+2704, a+1712, a+1696)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	L = base.B2i32(c7 == 1)
	goto s
g:
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = da
	db = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = dc
	Fn9558(m, a+2752, a+1680, a+1664)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto t
u:
	dg = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = dh
	Fn9072(m, a+4816, a+1648)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto v
w:
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2640)) = base.F64_neg(bz)
	goto x
y:
	dq = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = dr
	Fn9072(m, a+4816, a+1584)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto z
A:
	ah = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = ah
	ai = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = ai
	dx = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = dy
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = ai
	Fn9558(m, a+4816, a+1536, a+1520)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = dA
	goto B
C:
	if base.B2i32(aj == 0) != 0 {
		w = 1
		goto h
	}
	dF = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = dG
	bX = Fn10003(m, a+1472)
	b = m.M
	w = base.B2i32(bX == 0)
	goto h
i:
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = dK
	Fn8719(m, a+4816, a+1440)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	bE = float64(0)
	gq = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	if base.F64_eq(gq, bE) != 0 {
		i = bE
		h = 195
		goto b
	}
	B = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = B
	dL = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = dL
	if B == 0 {
		goto m
	}
	if B != 7 {
		goto N
	}
	gr = *(*float64)(unsafe.Add(b, uint32(a)+2736))
	if base.I32_trunc_sat_f64_u(gr) == 0 {
		goto m
	}
N:
	al = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = al
	am = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = am
	dM = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = dN
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = am
	Fn9878(m, a+4816, a+1424, a+1408)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = C
	dO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = dO
	if base.I32_wrap_i64(C) != 4 {
		goto O
	}
	an = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = an
	ao = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = ao
	dP = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = dQ
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = ao
	Fn9070(m, a+4816, 1, a+1376, a+1360)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = dS
P:
	b3 = int32(*(*uint8)(unsafe.Add(b, _consts[13])))
	o = Fn10049(m, b3, 72)
	b = m.M
	l = j + o
	*(*int64)(unsafe.Add(b, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(l)+4)) = o + 16
	O = 0
	*(*int32)(unsafe.Add(b, uint32(l))) = O
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = dW
	Fn10109(m, o, O, a+1344)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(l))) = 2
	*(*int64)(unsafe.Add(b, uint32(l)+24)) = -2243003720663040
	*(*float64)(unsafe.Add(b, uint32(a)+2240)) = base.F64_convert_i32_u(o)
	ap = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = ap
	dX = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = dX
	Fn8761(m, a+2672, a+1328)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aq = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = aq
	ar = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = ar
	dY = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = dZ
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = aq
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = d1
	Fn9874(m, a+4816, a+1312, a+1296, a+1280)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = d3
	as = 4689176299418157056
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = as
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = u
	at = 4686004483249930240
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = u
	Fn9329(m, a+2576, a+1264, a+1248)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	au = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = au
	av = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = au
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = d7
	Fn9898(m, a+2592, a+1232, a+1216, a+1200)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aw = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = aw
	ax = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aw
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = d9
	Fn9878(m, a+2736, a+1184, a+1168)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	if 1 < uint64(ay+-1) {
		goto Q
	}
	bF = *(*float64)(unsafe.Add(b, uint32(a)+2736))
	bG = float64(0)
	if base.F64_gt(bF, bG)|base.F64_lt(bF, bG) != 1 {
		goto c
	}
n:
	ec = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = ed
	ca = 5
	P = int32(*(*uint8)(unsafe.Add(b, _consts[23])))
	Q = int32(*(*uint16)(unsafe.Add(b, uint32(P<<1)+uint32(_consts[24]))))
	x = P * 12
	p = *(*int32)(unsafe.Add(b, uint32(x)+uint32(_consts[25])))
	cb = *(*int32)(unsafe.Add(b, uint32(x)+uint32(_consts[26])))
	if uint32(cb) <= uint32(p) {
		goto R
	}
	*(*int32)(unsafe.Add(b, uint32(x)+uint32(_consts[25]))) = p + Q
	cc = *(*int32)(unsafe.Add(b, _consts[27]))
	cd = 72
	*(*uint8)(unsafe.Add(b, uint32(cc+int32(uint32(p)>>4)))) = uint8(cd)
	f = p
S:
	R = 0
	cf = *(*int32)(unsafe.Add(b, _consts[0]))
	q = cf + f
	*(*int32)(unsafe.Add(b, uint32(q)+12)) = R
	*(*int32)(unsafe.Add(b, uint32(q)+8)) = ca
	*(*int32)(unsafe.Add(b, uint32(q)+4)) = f + 16
	*(*int32)(unsafe.Add(b, uint32(q))) = R
	y = j + f
	*(*int64)(unsafe.Add(b, uint32(y)+16)) = -536561674038448
	*(*int32)(unsafe.Add(b, uint32(y))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2736)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = 37
	az = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	gt = *(*float64)(unsafe.Add(b, uint32(d)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+2720)) = gt
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = az
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = ee
	Fn10157(m, a+4816, a+1136, 315640, 4486272)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = aA
	aC = 4689176711735017472
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = aC
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = v
	aD = 4686004483249930240
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = v
	Fn9329(m, a+4816, a+1120, a+1104)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = aF
	aG = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = aG
	aH = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = aH
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = eg
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = aE
	Fn9898(m, a+4816, a+1088, a+1072, a+1056)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = aJ
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = ek
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = aI
	Fn9870(m, a+2112, a+1040, a+1024, a+1008)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = em
	Fn10112(m, f, 1, a+992)
	b = m.M
	aK = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = aK
	aL = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = aK
	Fn10112(m, f, 2, a+976)
	b = m.M
	en = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = eo
	Fn10112(m, f, 3, a+960)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2576)) = e
	aM = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	gu = *(*float64)(unsafe.Add(b, uint32(d)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+2544)) = gu
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = aM
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = ep
	Fn10157(m, a+2528, a+944, 315656, 4486344)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aN = 4683509416488599552
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = aN
	aO = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = aP
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = er
	Fn9870(m, a+2496, a+928, a+912, a+896)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = ev
	Fn9911(m, a+2064, a+880, a+864)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = ex
	Fn10112(m, f, 4, a+848)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+2480)) = base.F64_convert_i32_u(f)
	cn = *(*int32)(unsafe.Add(b, uint32(y)+12))
	if cn == 0 {
		goto T
	}
	aR = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = aR
	Fn10157(m, a+2432, a+832, 97264, 4486416)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aT = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = aT
	aU = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aT
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = eB
	Fn9870(m, a+2464, a+816, a+800, a+784)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
U:
	k = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	n = *(*float64)(unsafe.Add(b, uint32(a)+2464))
	if w == 0 {
		i = n
		h = k
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2736)) = e
	aX = int64(*(*uint8)(unsafe.Add(b, uint32(d)+80)))
	gv = *(*float64)(unsafe.Add(b, uint32(d)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+2720)) = gv
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = aX
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = eG
	Fn10157(m, a+4816, a+736, 392, 4486488)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = D
	eH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = eH
	if 1 < uint64(D+-1) {
		goto V
	}
	bH = *(*float64)(unsafe.Add(b, uint32(a)+2704))
	bI = float64(0)
	if base.F64_gt(bH, bI)|base.F64_lt(bH, bI) == 1 {
		goto o
	}
	i = n
	h = k
b:
	cz = 4
	S = int32(*(*uint8)(unsafe.Add(b, _consts[28])))
	T = int32(*(*uint16)(unsafe.Add(b, uint32(S<<1)+uint32(_consts[24]))))
	A = S * 12
	r = *(*int32)(unsafe.Add(b, uint32(A)+uint32(_consts[25])))
	cA = *(*int32)(unsafe.Add(b, uint32(A)+uint32(_consts[26])))
	if uint32(cA) <= uint32(r) {
		goto W
	}
	*(*int32)(unsafe.Add(b, uint32(A)+uint32(_consts[25]))) = r + T
	cB = *(*int32)(unsafe.Add(b, _consts[27]))
	cC = 72
	*(*uint8)(unsafe.Add(b, uint32(cB+int32(uint32(r)>>4)))) = uint8(cC)
	g = r
X:
	U = 0
	cE = *(*int32)(unsafe.Add(b, _consts[0]))
	s = cE + g
	*(*int32)(unsafe.Add(b, uint32(s)+12)) = U
	*(*int32)(unsafe.Add(b, uint32(s)+8)) = cz
	*(*int32)(unsafe.Add(b, uint32(s)+4)) = g + 16
	*(*int32)(unsafe.Add(b, uint32(s))) = U
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2736)) = e
	a9 = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	gB = *(*float64)(unsafe.Add(b, uint32(d)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+2720)) = gB
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = a9
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = fb
	Fn10157(m, a+4816, a+496, 315656, 4486704)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = F
	ba = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ba
	bb = 4683493473569996800
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = E
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = fd
	Fn9870(m, a+1984, a+480, a+464, a+448)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ff
	Fn10112(m, g, 0, a+432)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2656)) = e
	bc = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	gC = *(*float64)(unsafe.Add(b, uint32(d)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+2640)) = gC
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bc
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = fg
	Fn10157(m, a+4816, a+416, 315640, 4486776)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = G
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = fk
	Fn9870(m, a+1952, a+400, a+384, a+368)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = fm
	Fn10112(m, g, 1, a+352)
	b = m.M
	cJ = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if cJ != 72 {
		goto Y
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = 1
	gD = *(*float64)(unsafe.Add(b, uint32(l2)))
	cK = *(*int32)(unsafe.Add(b, uint32(j+base.I32_trunc_sat_f64_u(gD))))
	*(*float64)(unsafe.Add(b, uint32(a)+2528)) = base.F64_convert_i32_u(cK)
Z:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = 0
	bd = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = bd
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	if fr != bd {
		goto aa
	}
	gE = *(*float64)(unsafe.Add(b, uint32(a)+2528))
	if base.F64_gt(gE, float64(0)) != 0 {
		goto p
	}
ab:
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = 0
ac:
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = fE
	Fn10112(m, g, 2, a+272)
	b = m.M
	if h&-129 != 67 {
		goto ad
	}
	t = -32
ae:
	cQ = *(*int32)(unsafe.Add(b, uint32(t)+uint32(_consts[29])))
	if cQ != base.I32_trunc_sat_f64_u(i) {
		goto af
	}
	*(*int32)(unsafe.Add(b, uint32(t)+uint32(_consts[30]))) = 0
af:
	V = t + 4
	if V != 0 {
		t = V
		goto ae
	}
ad:
	*(*float64)(unsafe.Add(b, uint32(a)+1888)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = h
	fF = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = fF
	Fn10112(m, g, 3, a+256)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+2496)) = base.F64_convert_i32_u(g)
	cR = *(*int32)(unsafe.Add(b, uint32(j+g)+12))
	if cR == 0 {
		goto ag
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bh
	Fn10157(m, a+2448, a+240, 97264, 4486848)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	bj = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = bj
	bk = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bl
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = fH
	Fn9870(m, a+2480, a+224, a+208, a+192)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
ah:
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(l0))) = fL
	goto M
D:
	if ak == 0 {
		goto j
	}
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = dI
	bY = Fn10003(m, a+1456)
	b = m.M
	if bY == 0 {
		goto j
	}
	goto i
m:
	Fn10017(m, 42, 97192)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if C == 1 {
		N = a + 2720
		goto ai
	}
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = dU
	Fn9067(m, a+4816, a+1392)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	N = a + 4816
ai:
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = 1
	gs = *(*float64)(unsafe.Add(b, uint32(N)))
	*(*float64)(unsafe.Add(b, uint32(a)+2704)) = base.F64_add(gs, float64(-1))
	goto P
c:
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = 4607182418800017408
	goto n
Q:
	if ay == 0 {
		goto c
	}
	ea = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = eb
	b9 = Fn10003(m, a+1152)
	b = m.M
	if b9 != 0 {
		goto n
	}
	goto c
R:
	ce = Fn10019(m, Q, 72)
	b = m.M
	f = ce
	goto S
T:
	aV = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = aV
	aW = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = aW
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = eD
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aW
	Fn9192(m, a+4816, a+768, a+752)
	b = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = eF
	goto U
o:
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2736)) = e
	aY = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	gw = *(*float64)(unsafe.Add(b, uint32(d)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+2720)) = gw
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aY
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = eK
	Fn10157(m, a+4816, a+704, 392, 4486560)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2656)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = a0
	a1 = int64(*(*uint8)(unsafe.Add(b, uint32(d)+80)))
	gx = *(*float64)(unsafe.Add(b, uint32(d)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+2640)) = gx
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = a1
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = eL
	Fn10157(m, a+4816, a+688, 392, 4486632)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = a3
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = eP
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = a2
	Fn9870(m, a+2544, a+672, a+656, a+640)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(a)+2552))
	if z < 6 {
		goto d
	}
	gy = *(*float64)(unsafe.Add(b, uint32(a)+2544))
	if base.B2i32(z == 7)&base.B2i32(base.I32_trunc_sat_f64_u(gy) == 0) != 0 {
		goto d
	}
	if z|128 == 195 {
		goto d
	}
	a4 = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = a4
	a5 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = a5
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = eR
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = a5
	Fn9293(m, a+4816, a+624, a+608)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = eT
aj:
	a6 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = a6
	a7 = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = a6
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = eX
	Fn9233(m, a+2512, a+592, a+576)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	if k&4294967167 != 67 {
		goto ak
	}
	if a8&4294967167 != 67 {
		goto e
	}
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = e1
	Fn10122(m, a+4816, a+528, a+512)
	b = m.M
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = e3
q:
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	gA = *(*float64)(unsafe.Add(b, uint32(a)+2496))
	i = gA
	h = fa
	goto b
V:
	if D == 0 {
		i = n
		h = k
		goto b
	}
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = eJ
	cs = Fn10003(m, a+720)
	b = m.M
	if cs == 0 {
		i = n
		h = k
		goto b
	}
	goto o
d:
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = eV
	goto aj
e:
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = e7
	Fn9559(m, a+4816, a+560, a+544)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = e9
	goto q
ak:
	if k != 1 {
		goto e
	}
	if a8 != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = 1
	gz = *(*float64)(unsafe.Add(b, uint32(a)+2512))
	*(*float64)(unsafe.Add(b, uint32(a)+2496)) = base.F64_add(n, gz)
	goto q
W:
	cD = Fn10019(m, T, 72)
	b = m.M
	g = cD
	goto X
Y:
	fn = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = fo
	Fn9872(m, a+4816, a+336)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = fq
	goto Z
p:
	fw = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if fw&4294967167 != 67 {
		goto al
	}
	fx = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = fy
am:
	be = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = bf
	bg = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = 0
	Fn10143(m, a+4816, 3, a+1904)
	b = m.M
	fB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = fC
	goto ac
aa:
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = fv
	cM = Fn10149(m, a+320, a+304)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM != 1 {
		goto ab
	}
	goto p
al:
	fz = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = fA
	Fn9072(m, a+4816, a+288)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto am
ag:
	bn = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = bn
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = fJ
	bo = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bn
	Fn9192(m, a+2480, a+176, a+160)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto ah
E:
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = fV
	Fn9072(m, a+4816, a+80)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto F
G:
	fY = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = fZ
	Fn9872(m, a+4816, a+64)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = f1
	goto H
k:
	f7 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if f7&4294967167 != 67 {
		goto an
	}
	f8 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = f9
ao:
	bs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = bt
	bu = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = 0
	Fn10143(m, a+2544, 3, a+1808)
	b = m.M
	goto K
I:
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f6
	c1 = Fn10149(m, a+48, a+32)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if c1 != 1 {
		goto J
	}
	goto k
an:
	ga = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = gb
	Fn9072(m, a+4816, a+16)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto ao
L:
	gf = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a))) = gg
	Fn9072(m, a+4816, a)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn4529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cf, b, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var cu, cv, e, u, cw, cx, G, cy, cz, ae, g, cA, cB, af, cC, cD int32
	var ag, h, cE, cF, ah, cG, cH, cI, cJ, cK, cL, ai, aj, ak, H, al int32
	var d, am, cM, cN, an, cO, I, cP, cQ, cR, ao, ap, cS, cT, s, cU int32
	var aq, J, K, L, cV, cW, cX, v, N, ar, as, cY, at, cZ, c0, O int32
	var P, Q, au, av, aw, ax, c1, ay, az, R, w, c2, c3, c4, c5, i int32
	var aA, c6, x, aB, p, c7, c8, c9, aC, da, db, dc, dd, aD, de, df int32
	var dg, dh, f, t, di, dj, dk, dl, dm, dn, y, z, aE, do, dp, dq int32
	var dr, ds, dt, du, dv, aF, S, dw, dx, dy, dz, dA, dB, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, A, B, aG, aH, dO, dP, dQ int32
	var dR int32
	var c, dS, dT, aI, dU, dV, aJ, aK, dW, dX, dY, dZ, aL, aM, d0, d1 int64
	var d2, d3, d4, d5, aN, aO, d6, d7, d8, d9, T, U, aP, aQ, ea, eb int64
	var ec, ed, ee, ef, eg, eh, ei, ej, aR, ek, el, em, V, aS, en, aT int64
	var aU, aV, eo, ep, aW, aX, C, D, eq, er, aY, es, et, eu, ev, ew int64
	var aZ, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, a0, a1, q, a2 int64
	var eI, eJ, W, a3, a4, a5, eK, eL, a6, a7, j, eM, eN, k, a8, a9 int64
	var eO, eP, eQ, eR, eS, eT, eU, ba, eV, eW, eX, l, bb, eY, eZ, r int64
	var e0, e1, e2, e3, e4, e5, bc, n, bd, be, e6, bf, e7, e8, e9, X int64
	var Y, o, bg, bh, fa, bi, fb, fc, fd, bj, bk, bl, bm, E, fe, ff int64
	var bn, bo, fg, bp, fh, fi, fj, bq, br, fk, fl, bs, fm, fn, fo, fp int64
	var fq, bt, bu, fr, fs, ft, fu, fv, fw, fx, fy, bv, fz, fA, fB, fC int64
	var fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, F, bw, fP, fQ int64
	var bx, by, fR, fS, bz, fT, fU, bA, fV, fW, bB, bC, bD, fX, fY, fZ int64
	var f0, f1, f2, f3, f4, f5, f6, bE, bF, Z, f7, f8, f9, ga, gb, bG int64
	var bH, bI, bJ, bK, bL, gc, gd, bM, bN, bO, bP, bQ, bR, ge, gf, aa int64
	var gg, gh, bS, gi, gj, gk, gl, gm, bT, gn, bU, bV, bW, bX, gp, gq int64
	var gr, gs, gt, gu, bY, gv, gw, gx, gy, gz, gA, bZ, b0, gB, gC, gD int64
	var gE, gF, gG int64
	var b1, b2, b3, gH, b4, gI, gJ, b5, ab, ac, gK, gL, gM, gN, gO, b6 float64
	var b7, gP, gQ, ad, gR, gS, gT, b8, b9, ca, cb, cc, cd, ce, gU, gV float64
	cf = m.G0
	b = cf - 4288
	m.G0 = b
	if 33030144 <= uint32(b+2240) {
		goto o
	}
	cg = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cg-(b+2240)) < 131073 {
		goto o
	}
	Fn8678(m, b+2240)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
o:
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
	dS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dT
	Fn10157(m, b+2224, b+1632, 713336, 5461656)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if 1 < uint64(aI+-1) {
		goto w
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	b2 = float64(0)
	if base.F64_gt(b1, b2)|base.F64_lt(b1, b2) == 1 {
		goto p
	}
c:
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aN
	aO = 4684309586075713536
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aO
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aN
	Fn9900(m, b+2160, b+1488, b+1472)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = d9
	Fn10157(m, b+1920, b+1456, 268120, 5462016)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = T
	Fn10157(m, b+1920, b+1440, 433120, 5462088)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aP
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eb
	Fn10157(m, b+2128, b+1424, 214592, 5462160)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ed
	Fn10157(m, b+2112, b+1408, 368, 5462232)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ej
	Fn9870(m, b+2144, b+1392, b+1376, b+1360)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 37
	b3 = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = b3
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	u = e + l1
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[31]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aR
	gH = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = gH
	ek = *(*int64)(unsafe.Add(a, uint32(l3)))
	el = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aR
	em = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ek
	Fn9900(m, b+1920, b+1344, b+1328)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = b3
	V = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(u)+1120)))
	gI = *(*float64)(unsafe.Add(a, uint32(u)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aS
	en = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = en
	Fn10157(m, b+1920, b+1312, 487464, 5462304)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aT
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if base.B2i32(aV == 0) == 0 {
		goto x
	}
	b5 = float64(0)
y:
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = b5
	G = Fn10106(m, 0, 2)
	a = m.M
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ep
	Fn10157(m, b+1920, b+1296, 214592, 5462376)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aW
	Fn10157(m, b+2096, b+1280, 128032, 5462448)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	if C == 0 {
		goto z
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	if C != 7 {
		D = C
		ac = ab
		goto q
	}
	if base.I32_trunc_sat_f64_u(ab) != 0 {
		D = C
		ac = ab
		goto q
	}
z:
	D = 7
	ac = float64(0)
q:
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = D
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = eq
	ae = 3
	Fn9120(m, b+2048, ae)
	a = m.M
	gK = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	g = e + base.I32_trunc_sat_f64_u(gK)
	cA = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(cA)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4688354277037441024
	gL = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = gL
	er = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(er)
	cB = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(cB)
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ae)
	af = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	if af != 0 {
		goto A
	}
	cC = Fn10115(m, 713568)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(cC)
	aY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aY
	es = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eu
	Fn9394(m, b+1920, b+1264, 2471928, b+1248)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
B:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ew
	Fn10112(m, G, 0, b+1232)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+G))) = 1
	ag = 3
	Fn9120(m, b+2032, ag)
	a = m.M
	gM = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	h = e + base.I32_trunc_sat_f64_u(gM)
	cE = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(cE)
	cF = 18439
	*(*uint16)(unsafe.Add(a, uint32(h)+17)) = uint16(cF)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4694375546308526080
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = base.F64_convert_i32_u(G)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	if ah != 0 {
		goto C
	}
	cG = Fn10115(m, 713608)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(cG)
	aZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aZ
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ez
	Fn9394(m, b+1920, b+1216, 2472000, b+1200)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
D:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eH
	Fn9876(m, b+1920, b+1184, b+1168, b+1152, b+1136)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	a0 = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = a0
	a1 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = a1
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = q
	a2 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = q
	Fn9121(m, b+2016, b+1120, b+1104, b+1088)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eJ
	Fn10157(m, b+1920, b+1072, 431176, 5462520)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = W
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = a3
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = a3
	a5 = W & 4294967295
	if a5 == 72 {
		goto E
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eL
	Fn9115(m, b+1920, b+1056)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a6
	Fn10116(m, b+1040)
	a = m.M
E:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[35]))
	gN = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	ak = base.I32_trunc_sat_f64_u(gN)
	H = e + ak
	al = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	d = ai
b:
	if a5 != 72 {
		goto F
	}
	am = *(*int32)(unsafe.Add(a, uint32(H)))
	if am <= d {
		goto d
	}
	if uint32(am) <= uint32(d) {
		goto e
	}
	cM = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(cM) <= uint32(d) {
		goto e
	}
	cN = *(*int32)(unsafe.Add(a, uint32(H)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+cN+d<<3)))
	if j == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(j) {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = j
f:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bo
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fg
	if base.I32_wrap_i64(bo) != 0 {
		goto H
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(ak)
	bp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bp
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fh
	Fn9424(m, b+1920, b+816, d)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fj
H:
	f = d + 1
	t = b + 2112
g:
	bq = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bq
	if base.B2i32(V == 0)|base.B2i32(V == 7)&base.B2i32(base.I32_trunc_sat_f64_u(b4) == ai) != 0 {
		goto r
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = b4
	di = Fn10113(m, aj+8600, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(di)
	bs = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bs
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fq
	Fn4508(m, b+2064, b+800, b+784, b+768)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+2072))
	if dk != 72 {
		goto I
	}
	gR = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	dl = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(gR))+12))
	if dl == 0 {
		goto J
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bt
	Fn10157(m, b+2000, b+688, 111680, 5462592)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fw
	Fn9870(m, b+1920, b+672, b+656, b+640)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
K:
	gS = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = fC
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = gS
r:
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fO
	Fn10157(m, b+1920, b+576, 428544, 5462664)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = F
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bw
	if F == 0 {
		d = f
		goto b
	}
	if F != 7 {
		goto L
	}
	gT = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	if base.I32_trunc_sat_f64_u(gT) == 0 {
		d = f
		goto b
	}
L:
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fQ
	Fn10157(m, b+1920, b+560, 105616, 5462736)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bx
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fS
	Fn9881(m, b+1760, b+544, b+528)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	if 1 < uint64(bz+-1) {
		goto M
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	b9 = float64(0)
	if base.F64_gt(b8, b9)|base.F64_lt(b8, b9) != 1 {
		d = f
		goto b
	}
N:
	bA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bA
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fW
	bB = 4682409355105009664
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bA
	Fn9900(m, b+1744, b+496, b+480)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	ca = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	cb = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	if bD != 1 {
		goto O
	}
	if bC != 1 {
		d = f
		goto b
	}
	if base.F64_ne(ca, cb) != 0 {
		d = f
		goto b
	}
h:
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f6
	Fn10157(m, b+1920, b+400, 214592, 5462808)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bE
	Fn10157(m, b+1920, b+384, 130528, 5462880)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = Z
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = f7
	if 1 < uint64(Z+-1) {
		goto P
	}
	cc = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	cd = float64(0)
	if base.F64_gt(cc, cd)|base.F64_lt(cc, cd) == 1 {
		d = f
		goto b
	}
s:
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gb
	Fn10157(m, b+1920, b+352, 214592, 5462952)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bG
	Fn10157(m, b+1920, b+336, 111688, 5463024)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bI
	Fn10157(m, b+1920, b+320, 97528, 5463096)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bK
	dE = Fn10129(m, b+304, 102208, 10)
	a = m.M
	if dE == 0 {
		d = f
		goto b
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gd
	Fn10157(m, b+1920, b+288, 214592, 5463168)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bM
	Fn10157(m, b+1920, b+272, 111688, 5463240)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bO
	Fn10157(m, b+1920, b+256, 368, 5463312)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bR
	ge = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bQ
	Fn9900(m, b+1920, b+240, b+224)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	ce = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	if aa == 0 {
		d = f
		goto b
	}
	if aa != 7 {
		goto Q
	}
	if base.I32_trunc_sat_f64_u(ce) == 0 {
		d = f
		goto b
	}
Q:
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = ce
	dJ = Fn10113(m, aj+8601, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(dJ)
	bS = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bS
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gm
	Fn4508(m, b+1920, b+208, b+192, b+176)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bT
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gn
	if base.I32_wrap_i64(bT) != 72 {
		goto R
	}
	gU = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	dL = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(gU))+12))
	if dL == 0 {
		goto S
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bU
	Fn10157(m, b+1920, b+96, 111680, 5463384)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bW
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gs
	Fn9870(m, b+1920, b+80, b+64, b+48)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
t:
	gV = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gy
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = gV
	d = f
	goto b
a:
	return
T:
	Fn10017(m, 42, 96824)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ck = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if ck == 0 {
		goto T
	}
	aJ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aJ
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = aK
	dW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aJ
	Fn9166(m, b+2208, b+1600, 713336, b+1584, 5461728, 1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dZ
	Fn10157(m, b+1920, b+1568, 134064, 5461800)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aL
	Fn10157(m, b+2192, b+1552, 268120, 5461872)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = d1
	Fn10157(m, b+2176, b+1536, 434616, 5461944)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = d5
	Fn9881(m, b+1920, b+1520, b+1504)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto c
w:
	if aI == 0 {
		goto c
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dV
	cj = Fn10003(m, b+1616)
	a = m.M
	if cj == 0 {
		goto c
	}
	goto p
x:
	gJ = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	b5 = base.F64_convert_i32_u(base.B2i32(aV != 7) | base.B2i32(base.I32_trunc_sat_f64_u(gJ) != 0))
	goto y
A:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(af)
	goto B
C:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(ah)
	goto D
e:
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bn
	goto f
d:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if eQ != 0 {
		goto U
	}
	gP = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	if base.I32_trunc_sat_f64_u(gP) == 0 {
		goto V
	}
U:
	Fn10117(m)
	a = m.M
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eS
	Fn9116(m, b+1920, b+992)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
V:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = eU
	gQ = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	s = e + base.I32_trunc_sat_f64_u(gQ)
	cU = *(*int32)(unsafe.Add(a, uint32(s)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	J = cU
	K = aq
	L = aq
W:
	if K != L {
		goto X
	}
	v = J
	N = K
Y:
	ar = e + N
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as <= v {
		goto Z
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	at = v << 3
	cZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(e+cZ)+4))
	O = v
	P = e + (cY + at)
	Q = e + (c0 + at)
aa:
	l = *(*int64)(unsafe.Add(a, uint32(P)))
	if l != -1 {
		goto ab
	}
	au = 8
	av = O + 1
	if as != av {
		O = av
		P = P + au
		Q = Q + au
		goto aa
	}
Z:
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bb
	*(*int64)(unsafe.Add(a, uint32(l0))) = bb
	m.G0 = b + 4288
	return
F:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eN
	Fn9207(m, b+2080, b+1024)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	gO = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	I = e + base.I32_trunc_sat_f64_u(gO)
	cP = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(cP) < 3 {
		goto i
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(cQ) <= 2 {
		goto i
	}
	cR = *(*int32)(unsafe.Add(a, uint32(I)+4))
	k = *(*int64)(unsafe.Add(a, uint32(e+cR)+16))
	if k == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(k) {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = k
j:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	if 1 < uint64(a9+-1) {
		goto ad
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	b7 = float64(0)
	if base.F64_gt(b6, b7)|base.F64_lt(b6, b7) != 1 {
		f = d
		t = b + 2080
		goto g
	}
	goto d
G:
	if j&4398046511104 != 0 {
		an = b + 1920
		*(*int64)(unsafe.Add(a, uint32(an)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(an))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto f
i:
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = a8
	goto j
ac:
	if k&4398046511104 != 0 {
		ao = b + 1792
		*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ao))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto j
ad:
	ap = b + 2080
	if a9 == 0 {
		f = d
		t = ap
		goto g
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eP
	cS = Fn10003(m, b+1008)
	a = m.M
	if cS == 0 {
		f = d
		t = ap
		goto g
	}
	goto d
X:
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(L)
	ba = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ba
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ba
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eX
	cV = Fn8894(m, b+976, b+960, J)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(s)))
	v = cV
	N = cX
	goto Y
ab:
	if 18444492273895866367 < uint64(l) {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = l
u:
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = eZ
	r = *(*int64)(unsafe.Add(a, uint32(Q)))
	if 18444492273895866367 < uint64(r) {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = r
v:
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = e1
	c1 = 2
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ay<<1)+uint32(_consts[24]))))
	R = ay * 12
	w = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[25])))
	c2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[26])))
	if uint32(c2) <= uint32(w) {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[25]))) = w + az
	c3 = *(*int32)(unsafe.Add(a, _consts[27]))
	c4 = 72
	*(*uint8)(unsafe.Add(a, uint32(c3+int32(uint32(w)>>4)))) = uint8(c4)
	i = w
ah:
	aA = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[0]))
	x = c6 + i
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(x))) = aA
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = e3
	aB = 0
	Fn10109(m, i, aB, b+944)
	a = m.M
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = e5
	Fn10109(m, i, 1, b+928)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 72
	ad = base.F64_convert_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = ad
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bc
	p = e + i
	c7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if c7 == aB {
		goto k
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if c8 == 0 {
		goto k
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	n = *(*int64)(unsafe.Add(a, uint32(e+c9)))
	if n == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(n) {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = n
l:
	be = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = be
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = e6
	if base.I32_wrap_i64(be) != 0 {
		goto aj
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = ad
	bf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bf
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = e7
	Fn9424(m, b+1920, b+912, 0)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = e9
aj:
	X = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = X
	db = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(db) < 2 {
		goto m
	}
	dc = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(dc) <= 1 {
		goto m
	}
	dd = *(*int32)(unsafe.Add(a, uint32(p)+4))
	o = *(*int64)(unsafe.Add(a, uint32(e+dd)+8))
	if o == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(o) {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = o
n:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bh
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = fa
	if base.I32_wrap_i64(bh) != 0 {
		goto al
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = ad
	bi = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bi
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fb
	Fn9424(m, b+1920, b+896, 1)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = fd
al:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bm
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bk
	fe = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ff
	Fn9876(m, b+1920, b+880, b+864, b+848, b+832)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(s)))
	J = O + 1
	K = dg
	L = N
	goto W
ae:
	if l&4398046511104 != 0 {
		aw = b + 1920
		*(*int64)(unsafe.Add(a, uint32(aw)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto u
af:
	if r&4398046511104 != 0 {
		ax = b + 1920
		*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ax))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto v
ag:
	c5 = Fn10019(m, az, 72)
	a = m.M
	i = c5
	goto ah
k:
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bd
	goto l
ai:
	if n&4398046511104 != 0 {
		aC = b + 1920
		*(*int64)(unsafe.Add(a, uint32(aC)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aC))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto l
m:
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bg
	goto n
ak:
	if o&4398046511104 != 0 {
		aD = b + 1920
		*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto n
I:
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fE
	Fn10157(m, b+1952, b+752, 111680, 6290304)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fK
	Fn9870(m, b+1920, b+736, b+720, b+704)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = fM
	goto r
J:
	y = Fn10049(m, al, 72)
	a = m.M
	z = e + y
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = y + 16
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = aE
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fy
	Fn10109(m, y, aE, b+624)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(y)
	bv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bv
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fB
	Fn9301(m, b+1920, b+608, b+592)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto K
M:
	if bz == 0 {
		d = f
		goto b
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fU
	du = Fn10003(m, b+512)
	a = m.M
	if du == 0 {
		d = f
		goto b
	}
	goto N
O:
	aF = base.I32_wrap_i64(bC)
	S = base.I32_wrap_i64(bD)
	if S&-129 != 67 {
		goto am
	}
	if aF&-129 == 67 {
		goto an
	}
am:
	if S != aF {
		d = f
		goto b
	}
	if S != 4 {
		goto ao
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f0
	dw = Fn10146(m, b+464, b+448)
	a = m.M
	if dw != 0 {
		d = f
		goto b
	}
	goto h
an:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f4
	dx = Fn10130(m, b+432, b+416)
	a = m.M
	if dx == 0 {
		d = f
		goto b
	}
	goto h
ao:
	if base.I32_trunc_sat_f64_u(ca) != base.I32_trunc_sat_f64_u(cb) {
		d = f
		goto b
	}
	goto h
P:
	if Z == 0 {
		goto s
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f9
	dA = Fn10003(m, b+368)
	a = m.M
	if dA != 0 {
		d = f
		goto b
	}
	goto s
R:
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gA
	Fn10157(m, b+1920, b+160, 111680, 6290376)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bZ
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gE
	Fn9870(m, b+1920, b+144, b+128, b+112)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gG
	d = f
	goto b
S:
	A = Fn10049(m, al, 72)
	a = m.M
	B = e + A
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	aG = 16
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = A + aG
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = aH
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gu
	Fn10109(m, A, aH, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(A)
	bY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bY
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b))) = gx
	Fn9301(m, b+1920, b+aG, b)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto t
	goto t
}
func Fn5646(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var cr, a, cs, ct, d, au, v, B, cu, e, av, cv, cw, cx, cy, cz int32
	var cA, cB, cC, cD, cE, cF, cG, aw, L, f, ax, cH, cI, ay, cJ, N int32
	var cK, cL, cM, az, cN, cO, cP, aA, aB, O, C, cQ, cR, cS, cT, r int32
	var aC, cU, D, cV, w, h, cW, aD, aE, P, cX, cY, cZ, aF, c0, c1 int32
	var c2, c3, c4, aG, Q, c5, c6, c7, aH, c8, c9, da, aI, db, dc, aJ int32
	var R, g, aK, dd, de, aL, df, S, dg, dh, di, aM, dj, dk, dl, E int32
	var x, dm, aN, T, s, dn, do, dp, aO, dq, aP, dr, ds, dt, du, dv int32
	var dw, dx, dy, dz, aQ, dA, U, dB, y, dC, dD, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY int32
	var c, aR, dZ, d0, d1, d2, d3, aS, d4, d5, d6, d7, d8, d9, ea, eb int64
	var aT, aU, ec, ed, aV, aW, ee, ef, eg, eh, ei, ej, aX, aY, t, aZ int64
	var ek, el, em, a0, V, en, eo, a1, a2, i, ep, eq, er, es, j, a3 int64
	var a4, et, eu, ev, ew, ex, ey, ez, eA, eB, a5, a6, eC, a7, eD, a8 int64
	var W, X, a9, eE, eF, ba, bb, Y, bc, F, k, Z, bd, eG, eH, be int64
	var bf, bg, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, bh, bi int64
	var eU, bj, eV, eW, eX, aa, bk, bl, l, bm, bn, eY, eZ, e0, e1, bo int64
	var bp, e2, e3, e4, e5, bq, br, e6, bs, e7, e8, e9, fa, fb, bt, fc int64
	var fd, bu, fe, bv, bw, ff, fg, bx, by, n, fh, fi, fj, fk, o, bz int64
	var bA, fl, fm, fn, fo, fp, bB, bC, fq, bD, fr, fs, ab, bE, bF, ft int64
	var fu, bG, bH, ac, bI, u, p, fv, ad, bJ, fw, fx, ae, bK, bL, fy int64
	var fz, fA, fB, fC, fD, fE, fF, bM, bN, fG, fH, bO, bP, bQ, fI, fJ int64
	var bR, bS, fK, fL, z, q, fM, af, bT, fN, ag, ah, fO, bU, bV, bW int64
	var ai, aj, ak, fP, fQ, bX, bY, bZ, b0, fR, fS, fT, fU, G, fV, fW int64
	var fX, fY, fZ, f0, b1, f1, f2, b2, b3, al, am, f3, f4, f5, f6, b4 int64
	var b5, f7, f8, f9, ga, gb, gc, H, gd, ge, gf, gg, I, gh, an, gi int64
	var gj, gk, gl, gm, gn, gp, gq, gr, gs, J, gt, gu, gv, gw, gx, gy int64
	var gz, gA, gB, gC, b6, gD, gE, gF, gG, b7, b8, gH, gI, gJ, gK, gL int64
	var gM, gN, gO, gP, gQ, gR, gS, gT, gU, K, gV, gW, gX, gY, gZ, g0 int64
	var g1, g2, ao, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc int64
	var hd, he, b9, ca, hf, cb, hg, cc, cd, hh, ce, hi, hj, hk, cf, cg float64
	var hl, hm, hn, ho, ch, hp, hq, hr, ci, A, hs, cj, ap, ht, ck, cl float64
	var aq, ar, hu, cm, cn, as, hv, at, hw, co, cp, cq float64
	_ = dC
	cr = m.G0
	a = cr - 4528
	m.G0 = a
	if 33030144 <= uint32(a+2480) {
		goto x
	}
	cs = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(cs-(a+2480)) < 131073 {
		goto x
	}
	Fn8678(m, a+2480)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
x:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = c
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
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	au = d + l1
	aR = int64(*(*uint8)(unsafe.Add(b, uint32(au)+uint32(_consts[36]))))
	hd = *(*float64)(unsafe.Add(b, uint32(au)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = hd
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = aR
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = dZ
	v = a + 2112
	B = a + 1656
	cu = m.G0
	e = cu - 48
	m.G0 = e
	av = *(*int32)(unsafe.Add(b, uint32(B)+8))
	if av == 6 {
		goto T
	}
	if av != 33 {
		goto U
	}
	d0 = *(*int64)(unsafe.Add(b, uint32(B)+8))
	*(*int64)(unsafe.Add(b, uint32(e)+24)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(B)))
	*(*int64)(unsafe.Add(b, uint32(e)+16)) = d1
	Fn8721(m, e+32, e+16)
	b = m.M
	d2 = *(*int64)(unsafe.Add(b, uint32(e)+40))
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(e)+32))
	*(*int64)(unsafe.Add(b, uint32(e))) = d3
	Fn8779(m, v, e)
	b = m.M
y:
	m.G0 = e + 48
	aS = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	if 1 < uint64(aS+-1) {
		goto V
	}
	b9 = *(*float64)(unsafe.Add(b, uint32(a)+2112))
	ca = float64(0)
	if base.F64_gt(b9, ca)|base.F64_lt(b9, ca) == 1 {
		goto z
	}
A:
	Fn10017(m, 42, 243456)
	b = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
T:
	*(*int64)(unsafe.Add(b, uint32(v)+8)) = 2
	cv = *(*int32)(unsafe.Add(b, _consts[0]))
	he = *(*float64)(unsafe.Add(b, uint32(B)))
	cw = *(*int32)(unsafe.Add(b, uint32(cv+base.I32_trunc_sat_f64_u(he))))
	cx = int32(*(*uint8)(unsafe.Add(b, uint32(cw)+uint32(_consts[38]))))
	*(*float64)(unsafe.Add(b, uint32(v))) = base.F64_convert_i32_u(int32(uint32(cx)>>4) & 1)
	goto y
U:
	*(*int64)(unsafe.Add(b, uint32(v)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(v))) = 0
	goto y
z:
	Fn9120(m, a+2432, 4)
	b = m.M
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = d7
	Fn10157(m, a+2416, a+1624, 376, 5270064)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = eb
	Fn9306(m, a+2096, a+1608, a+1592)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = -2251799813685248
	aT = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = aU
	ec = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = ed
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = aU
	Fn9895(m, a+2464, a+1576, a+1560, a+1544, 0, a+2088)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	aV = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = aV
	aW = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = aW
	ee = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = eh
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = aV
	Fn5615(m, a+2096, a+1528, a+1512, a+1496)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = ej
	Fn10157(m, a+2096, a+1480, 693592, 5270136)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aX = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = aX
	aY = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = aY
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = t
	aZ = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = t
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = ek
	hf = *(*float64)(unsafe.Add(b, uint32(a)+2096))
	*(*float64)(unsafe.Add(b, uint32(a)+2400)) = hf
	Fn9121(m, a+2384, a+1464, a+1448, a+1432)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = em
	Fn10157(m, a+2096, a+1416, 693616, 5270208)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	a0 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = a0
	V = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = V
	cb = *(*float64)(unsafe.Add(b, uint32(a)+2096))
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = cb
	if base.I32_wrap_i64(V) == 72 {
		goto W
	}
	en = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = eo
	Fn9115(m, a+2096, a+1400)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = a1
	Fn10116(m, a+1384)
	b = m.M
W:
	aw = base.I32_trunc_sat_f64_u(cb)
	L = d + aw
	f = 0
B:
	if V&4294967295 != 72 {
		goto X
	}
	ax = *(*int32)(unsafe.Add(b, uint32(L)))
	if ax <= f {
		goto e
	}
	if uint32(ax) <= uint32(f) {
		goto f
	}
	cH = *(*int32)(unsafe.Add(b, uint32(L)+8))
	if uint32(cH) <= uint32(f) {
		goto f
	}
	cI = *(*int32)(unsafe.Add(b, uint32(L)+4))
	i = *(*int64)(unsafe.Add(b, uint32(d+cI+f<<3)))
	if i == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(i) {
		goto Y
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = i
g:
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = a6
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = eC
	if base.I32_wrap_i64(a6) != 0 {
		goto Z
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2008)) = base.F64_convert_i32_u(aw)
	a7 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = a7
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = eD
	Fn9424(m, a+2352, a+1288, f)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
Z:
	w = f + 1
h:
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = a8
	W = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = X
	ce = *(*float64)(unsafe.Add(b, uint32(a)+2368))
	h = base.I32_wrap_i64(X)
	if uint32(h+-80) < 12 {
		Z = W
		goto C
	}
	a9 = 0
	if h == 72 {
		F = a9
		goto D
	}
	if h == 195 {
		F = a9
		goto D
	}
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = eF
	Fn9115(m, a+2096, a+1272)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = ba
	Fn10116(m, a+1256)
	b = m.M
	hi = *(*float64)(unsafe.Add(b, uint32(a)+2352))
	aD = base.I32_trunc_sat_f64_u(hi)
	Y = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	bc = Y & 4294967295
	if bc != 0 {
		goto E
	}
	if aD != 0 {
		goto E
	}
	F = Y
D:
	if h != 72 {
		Z = F
		goto C
	}
	aE = base.I32_trunc_sat_f64_u(ce)
	P = d + aE
	cX = *(*int32)(unsafe.Add(b, uint32(P)))
	if cX == 0 {
		goto i
	}
	cY = *(*int32)(unsafe.Add(b, uint32(P)+8))
	if cY == 0 {
		goto i
	}
	cZ = *(*int32)(unsafe.Add(b, uint32(P)+4))
	k = *(*int64)(unsafe.Add(b, uint32(d+cZ)))
	if k == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(k) {
		goto aa
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = k
j:
	bi = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = bi
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = eU
	if base.I32_wrap_i64(bi) != 0 {
		goto ab
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1976)) = base.F64_convert_i32_u(aE)
	bj = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = bj
	eV = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = eV
	Fn9424(m, a+2288, a+1240, 0)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
ab:
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = eX
	aa = F
F:
	bk = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = bk
	if h != 72 {
		goto ac
	}
	aG = base.I32_trunc_sat_f64_u(ce)
	Q = d + aG
	c5 = *(*int32)(unsafe.Add(b, uint32(Q)))
	if uint32(c5) < 2 {
		goto k
	}
	c6 = *(*int32)(unsafe.Add(b, uint32(Q)+8))
	if uint32(c6) <= 1 {
		goto k
	}
	c7 = *(*int32)(unsafe.Add(b, uint32(Q)+4))
	l = *(*int64)(unsafe.Add(b, uint32(d+c7)+8))
	if l == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(l) {
		goto ad
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = l
l:
	br = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = br
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = e6
	if base.I32_wrap_i64(br) != 0 {
		goto ae
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1928)) = base.F64_convert_i32_u(aG)
	bs = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = bs
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = e7
	Fn9424(m, a+2272, a+1064, 1)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
ae:
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = e9
G:
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = fb
	aI = 0
	bt = aa
af:
	if bt != 0 {
		goto ag
	}
	if aI == 0 {
		goto ah
	}
ag:
	Fn10117(m)
	b = m.M
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = fd
	Fn9116(m, a+2096, a+1048)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
ah:
	bu = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = bu
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = fe
	bv = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = bv
	bw = bu & 4294967295
	if bw == 72 {
		goto ai
	}
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = fg
	Fn9115(m, a+2096, a+1032)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bx
	Fn10116(m, a+1016)
	b = m.M
ai:
	hj = *(*float64)(unsafe.Add(b, uint32(a)+2288))
	aJ = base.I32_trunc_sat_f64_u(hj)
	R = d + aJ
	g = 0
aj:
	if bw != 72 {
		goto ak
	}
	aK = *(*int32)(unsafe.Add(b, uint32(R)))
	if aK <= g {
		goto m
	}
	if uint32(aK) <= uint32(g) {
		goto n
	}
	dd = *(*int32)(unsafe.Add(b, uint32(R)+8))
	if uint32(dd) <= uint32(g) {
		goto n
	}
	de = *(*int32)(unsafe.Add(b, uint32(R)+4))
	n = *(*int64)(unsafe.Add(b, uint32(d+de+g<<3)))
	if n == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(n) {
		goto al
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = n
o:
	bC = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = bC
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = fq
	if base.I32_wrap_i64(bC) != 0 {
		goto am
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1880)) = base.F64_convert_i32_u(aJ)
	bD = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bD
	fr = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = fr
	Fn9424(m, a+2240, a+952, g)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
am:
	E = g + 1
p:
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = fs
	ab = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = ab
	bE = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = bE
	x = base.I32_wrap_i64(bE)
	if uint32(x+-80) < 12 {
		ae = ab
		goto H
	}
	hm = *(*float64)(unsafe.Add(b, uint32(a)+2256))
	bF = 0
	if x == 72 {
		u = bF
		goto I
	}
	if x == 195 {
		u = bF
		goto I
	}
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = fu
	Fn9115(m, a+2096, a+936)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bG
	Fn10116(m, a+920)
	b = m.M
	hn = *(*float64)(unsafe.Add(b, uint32(a)+2240))
	aN = base.I32_trunc_sat_f64_u(hn)
	ac = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	bI = ac & 4294967295
	if bI != 0 {
		goto J
	}
	if aN != 0 {
		goto J
	}
	u = ac
I:
	if x != 72 {
		ae = u
		goto H
	}
	T = base.I32_trunc_sat_f64_u(hm)
	s = d + T
	dn = *(*int32)(unsafe.Add(b, uint32(s)))
	if dn == 0 {
		goto b
	}
	do = *(*int32)(unsafe.Add(b, uint32(s)+8))
	if do == 0 {
		goto b
	}
	dp = *(*int32)(unsafe.Add(b, uint32(s)+4))
	p = *(*int64)(unsafe.Add(b, uint32(d+dp)))
	if p == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(p) {
		goto an
	}
	z = 1
	A = base.F64_reinterpret_i64(p)
K:
	dx = *(*int32)(unsafe.Add(b, uint32(s)))
	if uint32(dx) < 2 {
		goto c
	}
	dy = *(*int32)(unsafe.Add(b, uint32(s)+8))
	if uint32(dy) < 2 {
		goto c
	}
	dz = *(*int32)(unsafe.Add(b, uint32(s)+4))
	q = *(*int64)(unsafe.Add(b, uint32(d+dz)+8))
	if q == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(q) {
		goto ao
	}
	bU = 1
	ck = base.F64_reinterpret_i64(q)
	bV = u
	bW = z
	cl = A
ap:
	U = 0
	ai = bU
	aq = ck
	aj = bV
	ak = bW
	ar = cl
L:
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = ai
	*(*float64)(unsafe.Add(b, uint32(a)+2224)) = aq
	if aj != 0 {
		goto aq
	}
	if U == 0 {
		goto ar
	}
aq:
	Fn10117(m)
	b = m.M
	fP = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = fQ
	Fn9116(m, a+2096, a+712)
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
ar:
	y = *(*int32)(unsafe.Add(b, uint32(a)+2408))
	dC = base.B2i32(y == 81)
	if y == 81 {
		goto as
	}
	if y != 72 {
		goto at
	}
	hu = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	dD = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(hu))+12))
	if dD == 0 {
		goto au
	}
	bX = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bX
	Fn10157(m, a+2192, a+552, 296120, 5270280)
	b = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bZ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = fU
	Fn9870(m, a+2096, a+536, a+520, a+504)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
d:
	as = *(*float64)(unsafe.Add(b, uint32(a)+2096))
	I = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	if I == 0 {
		goto av
	}
	if I != 7 {
		an = I
		at = as
		goto M
	}
	if base.I32_trunc_sat_f64_u(as) != 0 {
		an = I
		at = as
		goto M
	}
av:
	gh = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	hv = *(*float64)(unsafe.Add(b, uint32(a)+2336))
	an = gh
	at = hv
M:
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = an
	*(*float64)(unsafe.Add(b, uint32(a)+2208)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = ak
	*(*float64)(unsafe.Add(b, uint32(a)+2192)) = ar
	if y == 81 {
		goto aw
	}
	if y != 72 {
		goto ax
	}
	hw = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	dN = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(hw))+12))
	if dN == 0 {
		goto ay
	}
	gi = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = gj
	Fn10157(m, a+2144, a+232, 296120, 5270424)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	gk = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = gq
	Fn9870(m, a+2096, a+216, a+200, a+184)
	b = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	gr = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = gs
az:
	gz = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = gA
N:
	ao = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	if ao == 0 {
		goto O
	}
	cq = *(*float64)(unsafe.Add(b, uint32(a)+2176))
	if ao != 7 {
		goto aA
	}
	if base.I32_trunc_sat_f64_u(cq) == 0 {
		goto O
	}
aA:
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = ao
	*(*float64)(unsafe.Add(b, uint32(a)+2160)) = cq
aB:
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = hc
	Fn5647(m, a+2096, a+56, a+40, a+24, a+8)
	b = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	g = E
	goto aj
V:
	if aS == 0 {
		goto A
	}
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = d5
	cy = Fn10003(m, a+1640)
	b = m.M
	if cy == 0 {
		goto A
	}
	goto z
f:
	a5 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = a5
	goto g
e:
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	if ev != 0 {
		goto aC
	}
	hh = *(*float64)(unsafe.Add(b, uint32(a)+2432))
	if base.I32_trunc_sat_f64_u(hh) == 0 {
		goto aD
	}
aC:
	Fn10117(m)
	b = m.M
	ew = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = ex
	Fn9116(m, a+2096, a+1336)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
aD:
	cP = 2
	aA = int32(*(*uint8)(unsafe.Add(b, _consts[13])))
	aB = int32(*(*uint16)(unsafe.Add(b, uint32(aA<<1)+uint32(_consts[24]))))
	O = aA * 12
	C = *(*int32)(unsafe.Add(b, uint32(O)+uint32(_consts[25])))
	cQ = *(*int32)(unsafe.Add(b, uint32(O)+uint32(_consts[26])))
	if uint32(cQ) <= uint32(C) {
		goto aE
	}
	*(*int32)(unsafe.Add(b, uint32(O)+uint32(_consts[25]))) = C + aB
	cR = *(*int32)(unsafe.Add(b, _consts[27]))
	cS = 72
	*(*uint8)(unsafe.Add(b, uint32(cR+int32(uint32(C)>>4)))) = uint8(cS)
	r = C
aF:
	aC = 0
	cU = *(*int32)(unsafe.Add(b, _consts[0]))
	D = cU + r
	*(*int32)(unsafe.Add(b, uint32(D)+12)) = aC
	*(*int32)(unsafe.Add(b, uint32(D)+8)) = cP
	*(*int32)(unsafe.Add(b, uint32(D)+4)) = r + 16
	*(*int32)(unsafe.Add(b, uint32(D))) = aC
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = ez
	Fn10109(m, r, 0, a+1320)
	b = m.M
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = eB
	Fn10109(m, r, 1, a+1304)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_u(r)
	m.G0 = a + 4528
	return
X:
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = eq
	Fn9207(m, a+2096, a+1368)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = es
	hg = *(*float64)(unsafe.Add(b, uint32(a)+2432))
	N = d + base.I32_trunc_sat_f64_u(hg)
	cK = *(*int32)(unsafe.Add(b, uint32(N)))
	if uint32(cK) < 3 {
		goto q
	}
	cL = *(*int32)(unsafe.Add(b, uint32(N)+8))
	if uint32(cL) <= 2 {
		goto q
	}
	cM = *(*int32)(unsafe.Add(b, uint32(N)+4))
	j = *(*int64)(unsafe.Add(b, uint32(d+cM)+16))
	if j == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(j) {
		goto aG
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = j
r:
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	if 1 < uint64(a4+-1) {
		goto aH
	}
	cc = *(*float64)(unsafe.Add(b, uint32(a)+1992))
	cd = float64(0)
	if base.F64_gt(cc, cd)|base.F64_lt(cc, cd) != 1 {
		w = f
		goto h
	}
	goto e
Y:
	if i&4398046511104 != 0 {
		ay = a + 2096
		*(*int64)(unsafe.Add(b, uint32(ay)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ay))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto g
q:
	a3 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = a3
	goto r
aG:
	if j&4398046511104 != 0 {
		az = a + 1992
		*(*int64)(unsafe.Add(b, uint32(az)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(az))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1992)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto r
aH:
	if a4 == 0 {
		w = f
		goto h
	}
	et = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = eu
	cN = Fn10003(m, a+1352)
	b = m.M
	if cN == 0 {
		w = f
		goto h
	}
	goto e
aE:
	cT = Fn10019(m, aB, 72)
	b = m.M
	r = cT
	goto aF
i:
	bh = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = bh
	goto j
E:
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = eN
	Fn9207(m, a+2320, a+1224)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = eR
	Fn9207(m, a+2096, a+1208)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = eT
	aI = base.B2i32(bc == 0) | base.B2i32(aD != 0)
	bt = Y
	goto af
C:
	if h&-129 != 67 {
		goto aI
	}
	bd = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = bd
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = eH
	be = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = bd
	Fn9060(m, a+2304, a+1160, a+1144)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	aa = Z
	goto F
aa:
	if k&4398046511104 != 0 {
		aF = a + 2096
		*(*int64)(unsafe.Add(b, uint32(aF)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto j
aI:
	bf = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = bf
	bg = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = bg
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = eJ
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = bg
	Fn9878(m, a+2096, a+1192, a+1176)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = eL
	aa = Z
	goto F
k:
	bq = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = bq
	goto l
ac:
	if h&-129 != 67 {
		goto aJ
	}
	bm = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = bm
	bn = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = bn
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = eZ
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = bn
	Fn9060(m, a+2096, a+1096, a+1080)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = e1
	goto G
ad:
	if l&4398046511104 != 0 {
		aH = a + 2096
		*(*int64)(unsafe.Add(b, uint32(aH)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aH))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto l
aJ:
	bo = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = bo
	bp = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = bp
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = e3
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = bp
	Fn9878(m, a+2096, a+1128, a+1112)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = e5
	goto G
n:
	bB = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = bB
	goto o
m:
	fn = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	if fn != 0 {
		goto aK
	}
	hl = *(*float64)(unsafe.Add(b, uint32(a)+2272))
	if base.I32_trunc_sat_f64_u(hl) == 0 {
		f = w
		goto B
	}
aK:
	Fn10117(m)
	b = m.M
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = fp
	Fn9116(m, a+2096, a+968)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	f = w
	goto B
ak:
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = fi
	Fn9207(m, a+2096, a+1000)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = fk
	hk = *(*float64)(unsafe.Add(b, uint32(a)+2272))
	S = d + base.I32_trunc_sat_f64_u(hk)
	dg = *(*int32)(unsafe.Add(b, uint32(S)))
	if uint32(dg) < 3 {
		goto s
	}
	dh = *(*int32)(unsafe.Add(b, uint32(S)+8))
	if uint32(dh) <= 2 {
		goto s
	}
	di = *(*int32)(unsafe.Add(b, uint32(S)+4))
	o = *(*int64)(unsafe.Add(b, uint32(d+di)+16))
	if o == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(o) {
		goto aL
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = o
t:
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	if 1 < uint64(bA+-1) {
		goto aM
	}
	cf = *(*float64)(unsafe.Add(b, uint32(a)+1864))
	cg = float64(0)
	if base.F64_gt(cf, cg)|base.F64_lt(cf, cg) != 1 {
		E = g
		goto p
	}
	goto m
al:
	if n&4398046511104 != 0 {
		aL = a + 2096
		*(*int64)(unsafe.Add(b, uint32(aL)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto o
s:
	bz = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = bz
	goto t
aL:
	if o&4398046511104 != 0 {
		aM = a + 1864
		*(*int64)(unsafe.Add(b, uint32(aM)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aM))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1864)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto t
aM:
	if bA == 0 {
		E = g
		goto p
	}
	fl = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = fm
	dj = Fn10003(m, a+984)
	b = m.M
	if dj == 0 {
		E = g
		goto p
	}
	goto m
u:
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	ht = *(*float64)(unsafe.Add(b, uint32(a)+2096))
	bU = fO
	ck = ht
	bV = ag
	bW = ah
	cl = ap
	goto ap
P:
	bO = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	ci = *(*float64)(unsafe.Add(b, uint32(a)+2096))
	if aP != 67 {
		goto aN
	}
	bP = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = bP
	bQ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = bQ
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = fJ
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bQ
	Fn9060(m, a+2096, a+744, a+728)
	b = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	ag = ae
	ah = bO
	ap = ci
	goto u
aO:
	bM = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = bM
	bN = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = bN
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = fH
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = bN
	Fn9060(m, a+2096, a+808, a+792)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto P
J:
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = fB
	Fn9207(m, a+2096, a+872)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	hq = *(*float64)(unsafe.Add(b, uint32(a)+2096))
	Fn9207(m, a+2096, a+856)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	hr = *(*float64)(unsafe.Add(b, uint32(a)+2096))
	U = base.B2i32(bI == 0) | base.B2i32(aN != 0)
	ai = fF
	aq = hr
	aj = ac
	ak = fE
	ar = hq
	goto L
H:
	aP = x & -129
	if aP == 67 {
		goto aO
	}
	bK = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = bK
	bL = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = bL
	fy = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = fz
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bL
	Fn9878(m, a+2096, a+840, a+824)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto P
b:
	*(*float64)(unsafe.Add(b, uint32(a)+1848)) = base.F64_convert_i32_u(T)
	bJ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bJ
	fw = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = fw
	Fn9424(m, a+2096, a+904, 0)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	hp = *(*float64)(unsafe.Add(b, uint32(a)+2096))
	z = fx
	A = hp
	goto K
an:
	if p&4398046511104 == 0 {
		goto aP
	}
	aO = a + 2096
	*(*int64)(unsafe.Add(b, uint32(aO)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(aO))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	ho = *(*float64)(unsafe.Add(b, uint32(a)+2096))
	ad = fv
	ch = ho
aQ:
	if base.I32_wrap_i64(ad) != 0 {
		z = ad
		A = ch
		goto K
	}
	goto b
aP:
	ad = int64(uint64(p)>>43) & 255
	ch = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto aQ
aN:
	bR = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = bR
	bS = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = bS
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = fL
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bS
	Fn9878(m, a+2096, a+776, a+760)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	ag = ae
	ah = bO
	ap = ci
	goto u
c:
	*(*float64)(unsafe.Add(b, uint32(a)+1800)) = base.F64_convert_i32_u(T)
	bT = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bT
	fN = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = fN
	Fn9424(m, a+2096, a+888, 1)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	ag = u
	ah = z
	ap = A
	goto u
ao:
	if q&4398046511104 == 0 {
		goto aR
	}
	aQ = a + 2096
	*(*int64)(unsafe.Add(b, uint32(aQ)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(aQ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	hs = *(*float64)(unsafe.Add(b, uint32(a)+2096))
	af = fM
	cj = hs
aS:
	if base.I32_wrap_i64(af) != 0 {
		U = 0
		ai = af
		aq = cj
		aj = u
		ak = z
		ar = A
		goto L
	}
	goto c
aR:
	af = int64(uint64(q)>>43) & 255
	cj = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto aS
v:
	H = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = H
	gd = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = gg
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = H
	Fn9626(m, a+2096, a+600, a+584, a+568)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto d
at:
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = b4
	Fn10157(m, a+2160, a+440, 296120, 6283896)
	b = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = gc
	Fn9870(m, a+2096, a+424, a+408, a+392)
	b = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto d
as:
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = f0
	Fn8778(m, a+1736, a+696)
	b = m.M
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	if 1 < uint64(b1+-1) {
		goto aT
	}
	cm = *(*float64)(unsafe.Add(b, uint32(a)+1736))
	cn = float64(0)
	if base.F64_gt(cm, cn)|base.F64_lt(cm, cn) == 1 {
		goto Q
	}
	goto v
au:
	G = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = G
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = fY
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = G
	Fn8725(m, a+2096, a+488, a+472, a+456)
	b = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto d
Q:
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = b2
	Fn10157(m, a+2096, a+664, 296120, 5270352)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = al
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = f6
	Fn9870(m, a+2096, a+648, a+632, a+616)
	b = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto d
aT:
	if b1 == 0 {
		goto v
	}
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = f2
	dH = Fn10003(m, a+680)
	b = m.M
	if dH == 0 {
		goto v
	}
	goto Q
R:
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = g2
	goto N
w:
	K = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = K
	gV = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = gY
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = K
	Fn9626(m, a+2096, a+280, a+264, a+248)
	b = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = g0
	goto R
ax:
	gN = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = gO
	Fn10157(m, a+2128, a+120, 296120, 6283968)
	b = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	gP = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = gU
	Fn9870(m, a+2176, a+104, a+88, a+72)
	b = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto N
aw:
	gB = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = gC
	Fn8778(m, a+1688, a+376)
	b = m.M
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	if 1 < uint64(b6+-1) {
		goto aU
	}
	co = *(*float64)(unsafe.Add(b, uint32(a)+1688))
	cp = float64(0)
	if base.F64_gt(co, cp)|base.F64_lt(co, cp) == 1 {
		goto S
	}
	goto w
ay:
	J = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = J
	gt = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = gw
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = J
	Fn8725(m, a+2096, a+168, a+152, a+136)
	b = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	gx = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = gy
	goto az
S:
	gF = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = gG
	Fn10157(m, a+2096, a+344, 296120, 5270496)
	b = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = b7
	gH = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = gK
	Fn9870(m, a+2096, a+328, a+312, a+296)
	b = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	gL = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = gM
	goto R
aU:
	if b6 == 0 {
		goto w
	}
	gD = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = gE
	dR = Fn10003(m, a+360)
	b = m.M
	if dR == 0 {
		goto w
	}
	goto S
O:
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = g4
	goto aB
}
func Fn7965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cg, b, ch, ci, cj, ck, cl, cm, ak, f, i, cn, j, G, co, al int32
	var am, an, cp, cq, ao, k, cr, l, H, cs, ap, aq, ar, ct, cu, cv int32
	var cw, as, g, n, cx, o, I, cy, at, au, av, cz, cA, aw, p, cB int32
	var q, J, cC, ax, ay, az, cD, cE, cF, cG, cH, cI, aA, r, s, cJ int32
	var t, K, cK, aB, aC, aD, cL, cM, cN, aE, cO, cP, aF, cQ, d, aG int32
	var u, cR, v, L, cS, aH, aI, aJ, cT, cU, aK, w, cV, x, N, cW int32
	var aL, aM, aN, cX, cY, aO, y, cZ, z, O, c0, aP, aQ, aR, c1, c2 int32
	var h, aS, A, c3, B, P, c4, aT, aU, aV, c5, c6, e, c7, c8, aW int32
	var C, c9, D, Q, da, aX, aY, aZ, db, dc, a0, E, dd, F, R, de int32
	var a1, a2, a3, df, dg, dh, a4, di, dj, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, a5 int32
	var dG, dH, dI, dJ, dK, dL, dM int32
	var c, dN, dO, dP, dQ, dR, dS, a6, a7, dT, dU, dV, dW, dX, dY, dZ int64
	var d0, d1, d2, S, T, d3, d4, d5, d6, d7, d8, d9, ea, a8, a9, eb int64
	var ec, ed, ee, U, ef, eg, eh, ei, ej, ek, el, em, en, V, W, ba int64
	var bb, bc, bd, eo, ep, eq, er, es, et, be, bf, eu, ev, ew, ex, ey int64
	var ez, eA, eB, X, eC, eD, eE, eF, eG, eH, eI, eJ, eK, Y, Z, bg int64
	var bh, eL, eM, eN, eO, aa, eP, eQ, eR, eS, eT, eU, eV, eW, eX, ab int64
	var ac, bi, bj, eY, eZ, e0, e1, e2, e3, e4, e5, bk, bl, e6, e7, e8 int64
	var e9, fa, fb, fc, fd, fe, ff, ad, ae, bm, bn, fg, fh, fi, fj, fk int64
	var fl, fm, fn, af, ag, fo, fp, fq, fr, fs, ft, ah, fu, fv, fw, fx int64
	var fy, fz, fA, fB, fC, ai, aj, bo, bp, fD, fE, fF, fG, fH, fI, bq int64
	var br, bs, fJ, fK, bt, fL, fM, bu, fN, fO, fP, fQ, fR, fS, bv, fT int64
	var fU, fV, fW, fX, fY, fZ, f0, bw, f1, f2, f3, f4, bx, f5, f6, f7 int64
	var f8, f9, ga, gb, gc, by, gd, ge, bz, bA, gf, gg, bB, bC, gh, gi int64
	var gj, gk, gl, gm, gn, gp, gq, gr, bD, bE, gs, gt, bF, bG, gu, gv int64
	var gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, bH, gG, gH, gI, gJ, gK int64
	var gL, gM, gN, bI, gO, gP, bJ, bK, gQ, gR, bL, bM, gS, gT, gU, gV int64
	var gW, gX, bN, gY, gZ, bO, g0, g1, g2, g3, bP, bQ, g4, g5, g6, g7 int64
	var g8, g9, ha, hb, hc, hd, bR, bS, he, hf, hg, hh, hi, hj, hk, hl int64
	var hm, hn, bT, bU, ho, hp, hq, hr, hs, ht, bV int64
	var hu, hv, hw, hx, bW, bX, hy, hz, hA, hB, bY, bZ, hC, hD, b0, b1 float64
	var hE, hF, hG, hH, hI, hJ, hK, hL, b2, b3, hM, hN, hO, hP, b4, b5 float64
	var hQ, b6, b7, b8, b9, ca, cb, cc, cd, hR, ce, cf float64
	cg = m.G0
	b = cg - 4368
	m.G0 = b
	if 33030144 <= uint32(b+2320) {
		goto j
	}
	ch = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ch-(b+2320)) < 131073 {
		goto j
	}
	Fn8678(m, b+2320)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
j:
	c = 0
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
	dN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = dO
	Fn10157(m, b+2288, b+1792, 139696, 3843240)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = dS
	Fn10157(m, b+2032, b+1776, 130592, 3843312)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = a6
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dU
	cl = Fn10129(m, b+1760, 3120, 3)
	a = m.M
	if cl != 0 {
		goto I
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dW
	cm = Fn10129(m, b+1744, 3128, 3)
	a = m.M
	if cm == 0 {
		goto J
	}
I:
	dX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = dY
	ak = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	hu = *(*float64)(unsafe.Add(a, uint32(l3)))
	dZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dZ == 7 {
		goto K
	}
	i = ak
L:
	if i == 0 {
		j = ak
		goto M
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(f+i)+6)))
	j = cn
M:
	if j == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(f+j<<2&28)+uint32(_consts[39])))
	if int32(uint32(G)>>16) != j {
		goto k
	}
	co = *(*int32)(unsafe.Add(a, uint32(f+i)+12))
	al = f + co
	am = G & 65535
	an = am << 3
	d0 = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = d0
	hv = *(*float64)(unsafe.Add(a, uint32(al+an+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = hv
N:
	S = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = S
	d3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d6
	Fn9870(m, b+2032, b+1712, b+1696, b+1680)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	ao = 0
	hw = *(*float64)(unsafe.Add(a, uint32(l3)))
	d7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if d7 == 7 {
		goto O
	}
	k = ao
P:
	if k == 0 {
		l = ao
		goto Q
	}
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(f+k)+6)))
	l = cr
Q:
	if l == 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(f+l<<2&28)+uint32(_consts[40])))
	if int32(uint32(H)>>16) != l {
		goto l
	}
	cs = *(*int32)(unsafe.Add(a, uint32(f+k)+12))
	ap = f + cs
	aq = H & 65535
	ar = aq << 3
	d8 = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = d8
	hx = *(*float64)(unsafe.Add(a, uint32(ap+ar+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = hx
R:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = a8
	eb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ec
	Fn9881(m, b+2032, b+1648, b+1632)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
J:
	ed = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ee
	Fn10157(m, b+2032, b+1616, 135208, 3843528)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = U
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = ef
	if 1 < uint64(U+-1) {
		goto S
	}
	bW = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	bX = float64(0)
	if base.F64_gt(bW, bX)|base.F64_lt(bW, bX) == 1 {
		goto m
	}
e:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ex
	cF = Fn10129(m, b+1456, 139872, 6)
	a = m.M
	if cF != 0 {
		goto T
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ez
	cG = Fn10129(m, b+1440, 127168, 4)
	a = m.M
	if cG == 0 {
		goto c
	}
T:
	eA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eB
	Fn10157(m, b+2032, b+1424, 135192, 3843744)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = X
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = eC
	if 1 < uint64(X+-1) {
		goto U
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	bZ = float64(0)
	if base.F64_gt(bY, bZ)|base.F64_lt(bY, bZ) == 1 {
		goto n
	}
c:
	eN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = eO
	Fn10157(m, b+2032, b+1328, 130528, 3843888)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aa
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = eP
	if 1 < uint64(aa+-1) {
		goto V
	}
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	b1 = float64(0)
	if base.F64_gt(b0, b1)|base.F64_lt(b0, b1) != 1 {
		h = aE
		goto f
	}
	d = aE
W:
	eS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = eT
	aG = 0
	hE = *(*float64)(unsafe.Add(a, uint32(l3)))
	eU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eU == 7 {
		goto X
	}
	u = aG
Y:
	if u == 0 {
		v = aG
		goto Z
	}
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(d+u)+6)))
	v = cR
Z:
	if v == 0 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(d+v<<2&28)+uint32(_consts[41])))
	if int32(uint32(L)>>16) != v {
		goto o
	}
	cS = *(*int32)(unsafe.Add(a, uint32(d+u)+12))
	aH = d + cS
	aI = L & 65535
	aJ = aI << 3
	eV = int64(*(*uint8)(unsafe.Add(a, uint32(aH+aI+aJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = eV
	hF = *(*float64)(unsafe.Add(a, uint32(aH+aJ+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = hF
aa:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ab
	bi = 4636103972657037312
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bi
	bj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ac
	eY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bi
	Fn9870(m, b+2032, b+1280, b+1264, b+1248)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = e1
	aK = 0
	hG = *(*float64)(unsafe.Add(a, uint32(l3)))
	e2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if e2 == 7 {
		goto ab
	}
	w = aK
ac:
	if w == 0 {
		x = aK
		goto ad
	}
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(d+w)+6)))
	x = cV
ad:
	if x == 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+x<<2&28)+uint32(_consts[42])))
	if int32(uint32(N)>>16) != x {
		goto p
	}
	cW = *(*int32)(unsafe.Add(a, uint32(d+w)+12))
	aL = d + cW
	aM = N & 65535
	aN = aM << 3
	e3 = int64(*(*uint8)(unsafe.Add(a, uint32(aL+aM+aN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = e3
	hH = *(*float64)(unsafe.Add(a, uint32(aL+aN+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = hH
ae:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bk
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	e7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = e6
	Fn9870(m, b+2032, b+1216, b+1200, b+1184)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = fb
	aO = 0
	hI = *(*float64)(unsafe.Add(a, uint32(l3)))
	fc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fc == 7 {
		goto af
	}
	y = aO
ag:
	if y == 0 {
		z = aO
		goto ah
	}
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(d+y)+6)))
	z = cZ
ah:
	if z == 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(d+z<<2&28)+uint32(_consts[43])))
	if int32(uint32(O)>>16) != z {
		goto q
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(d+y)+12))
	aP = d + c0
	aQ = O & 65535
	aR = aQ << 3
	fd = int64(*(*uint8)(unsafe.Add(a, uint32(aP+aQ+aR&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fd
	hJ = *(*float64)(unsafe.Add(a, uint32(aP+aR+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = hJ
ai:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ad
	bm = 4636244710145392640
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bm
	bn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ae
	fg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bm
	Fn9870(m, b+2032, b+1152, b+1136, b+1120)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	e = d
aj:
	fs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ft
	Fn10157(m, b+2032, b+1040, 128088, 3844248)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ah
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = fu
	if 1 < uint64(ah+-1) {
		goto ak
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	b3 = float64(0)
	if base.F64_gt(b2, b3)|base.F64_lt(b2, b3) == 1 {
		goto r
	}
g:
	a0 = 0
	hO = *(*float64)(unsafe.Add(a, uint32(l3)))
	fF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fF == 7 {
		goto al
	}
	E = a0
am:
	if E == 0 {
		F = a0
		goto an
	}
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(e+E)+6)))
	F = dd
an:
	if F == 0 {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(e+F<<2&28)+uint32(_consts[44])))
	if int32(uint32(R)>>16) != F {
		goto s
	}
	de = *(*int32)(unsafe.Add(a, uint32(e+E)+12))
	a1 = e + de
	a2 = R & 65535
	a3 = a2 << 3
	fG = int64(*(*uint8)(unsafe.Add(a, uint32(a1+a2+a3&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fG
	hP = *(*float64)(unsafe.Add(a, uint32(a1+a3+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = hP
ao:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bq
	Fn10157(m, b+2256, b+928, 440760, 3844464)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	if 1 < uint64(bs+-1) {
		goto ap
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	b5 = float64(0)
	if base.F64_gt(b4, b5)|base.F64_lt(b4, b5) == 1 {
		goto t
	}
u:
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(l1)
	a5 = e + l1
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(a5)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bN
	hR = *(*float64)(unsafe.Add(a, uint32(a5)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = hR
	if bN != 6 {
		goto aq
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gZ
	Fn8778(m, b+1856, b+176)
	a = m.M
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	if 1 < uint64(bO+-1) {
		goto ar
	}
	ce = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	cf = float64(0)
	if base.F64_gt(ce, cf)|base.F64_lt(ce, cf) == 1 {
		goto v
	}
w:
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hn
	bT = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bT
	bU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bU
	ho = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bT
	*(*int64)(unsafe.Add(a, uint32(b))) = bU
	Fn9876(m, b+2032, b+48, b+32, b+16, b)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
b:
	dM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dM == 0 {
		goto as
	}
	hs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ht
at:
	m.G0 = b + 4368
	return
a:
	return
K:
	i = base.I32_trunc_sat_f64_u(hu)
	goto L
k:
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = d2
	Fn9162(m, b+2032, b+1728, 444072, 3843384)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto N
O:
	k = base.I32_trunc_sat_f64_u(hw)
	goto P
l:
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ea
	Fn9162(m, b+2032, b+1664, 444040, 3843456)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto R
m:
	ei = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = ej
	as = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	hy = *(*float64)(unsafe.Add(a, uint32(l3)))
	ek = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ek == 7 {
		goto au
	}
	n = as
av:
	if n == 0 {
		o = as
		goto aw
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(g+n)+6)))
	o = cx
aw:
	if o == 0 {
		goto x
	}
	I = *(*int32)(unsafe.Add(a, uint32(g+o<<2&28)+uint32(_consts[45])))
	if int32(uint32(I)>>16) != o {
		goto x
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g+n)+12))
	at = g + cy
	au = I & 65535
	av = au << 3
	el = int64(*(*uint8)(unsafe.Add(a, uint32(at+au+av&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = el
	hz = *(*float64)(unsafe.Add(a, uint32(at+av+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = hz
ax:
	V = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = V
	ba = 4683885724343205888
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ba
	bb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bb
	bc = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bc
	bd = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = W
	eo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bc
	Fn9876(m, b+2032, b+1568, b+1552, b+1536, b+1520)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	aw = 0
	hA = *(*float64)(unsafe.Add(a, uint32(l3)))
	eq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eq == 7 {
		goto ay
	}
	p = aw
az:
	if p == 0 {
		q = aw
		goto aA
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(g+p)+6)))
	q = cB
aA:
	if q == 0 {
		goto y
	}
	J = *(*int32)(unsafe.Add(a, uint32(g+q<<2&28)+uint32(_consts[46])))
	if int32(uint32(J)>>16) != q {
		goto y
	}
	cC = *(*int32)(unsafe.Add(a, uint32(g+p)+12))
	ax = g + cC
	ay = J & 65535
	az = ay << 3
	er = int64(*(*uint8)(unsafe.Add(a, uint32(ax+ay+az&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = er
	hB = *(*float64)(unsafe.Add(a, uint32(ax+az+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = hB
aB:
	be = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = be
	eu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ev
	Fn9881(m, b+2032, b+1488, b+1472)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto e
S:
	if U == 0 {
		goto e
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eh
	cw = Fn10003(m, b+1600)
	a = m.M
	if cw == 0 {
		goto e
	}
	goto m
au:
	n = base.I32_trunc_sat_f64_u(hy)
	goto av
x:
	em = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = en
	Fn9162(m, b+2032, b+1584, 444072, 3843600)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto ax
ay:
	p = base.I32_trunc_sat_f64_u(hA)
	goto az
y:
	es = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = et
	Fn9162(m, b+2032, b+1504, 444040, 3843672)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto aB
n:
	eF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = eG
	aA = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	hC = *(*float64)(unsafe.Add(a, uint32(l3)))
	eH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eH == 7 {
		goto aC
	}
	s = aA
aD:
	if s == 0 {
		t = aA
		goto aE
	}
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(r+s)+6)))
	t = cJ
aE:
	if t == 0 {
		goto z
	}
	K = *(*int32)(unsafe.Add(a, uint32(r+t<<2&28)+uint32(_consts[47])))
	if int32(uint32(K)>>16) != t {
		goto z
	}
	cK = *(*int32)(unsafe.Add(a, uint32(r+s)+12))
	aB = r + cK
	aC = K & 65535
	aD = aC << 3
	eI = int64(*(*uint8)(unsafe.Add(a, uint32(aB+aC+aD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = eI
	hD = *(*float64)(unsafe.Add(a, uint32(aB+aD+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = hD
aF:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = Y
	bg = 4631107791820423168
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bg
	bh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = Z
	eL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bg
	Fn9870(m, b+2032, b+1376, b+1360, b+1344)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto c
U:
	if X == 0 {
		goto c
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eE
	cI = Fn10003(m, b+1408)
	a = m.M
	if cI == 0 {
		goto c
	}
	goto n
aC:
	s = base.I32_trunc_sat_f64_u(hC)
	goto aD
z:
	eJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = eK
	Fn9162(m, b+2032, b+1392, 444056, 3843816)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto aF
f:
	fi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = fj
	aS = 0
	hK = *(*float64)(unsafe.Add(a, uint32(l3)))
	fk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fk == 7 {
		goto aG
	}
	A = aS
aH:
	if A == 0 {
		B = aS
		goto aI
	}
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(h+A)+6)))
	B = c3
aI:
	if B == 0 {
		goto A
	}
	P = *(*int32)(unsafe.Add(a, uint32(h+B<<2&28)+uint32(_consts[48])))
	if int32(uint32(P)>>16) != B {
		goto A
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(h+A)+12))
	aT = h + c4
	aU = P & 65535
	aV = aU << 3
	fl = int64(*(*uint8)(unsafe.Add(a, uint32(aT+aU+aV&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fl
	hL = *(*float64)(unsafe.Add(a, uint32(aT+aV+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = hL
aJ:
	af = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = af
	fo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fr
	Fn9870(m, b+2032, b+1088, b+1072, b+1056)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	e = h
	goto aj
V:
	if aa == 0 {
		cO = *(*int32)(unsafe.Add(a, _consts[0]))
		h = cO
		goto f
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eR
	cP = 0
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	cQ = Fn10003(m, b+1312)
	a = m.M
	if cQ == cP {
		h = aF
		goto f
	}
	d = aF
	goto W
X:
	u = base.I32_trunc_sat_f64_u(hE)
	goto Y
o:
	eW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eX
	Fn9162(m, b+2032, b+1296, 444056, 3843960)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto aa
ab:
	w = base.I32_trunc_sat_f64_u(hG)
	goto ac
p:
	e4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = e5
	Fn9162(m, b+2032, b+1232, 443768, 3844032)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto ae
af:
	y = base.I32_trunc_sat_f64_u(hI)
	goto ag
q:
	fe = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ff
	Fn9162(m, b+2032, b+1168, 444056, 3844104)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto ai
aG:
	A = base.I32_trunc_sat_f64_u(hK)
	goto aH
A:
	fm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fn
	Fn9162(m, b+2032, b+1104, 443768, 3844176)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto aJ
r:
	fx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = fy
	aW = 0
	hM = *(*float64)(unsafe.Add(a, uint32(l3)))
	fz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fz == 7 {
		goto aK
	}
	C = aW
aL:
	if C == 0 {
		D = aW
		goto aM
	}
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(e+C)+6)))
	D = c9
aM:
	if D == 0 {
		goto B
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e+D<<2&28)+uint32(_consts[49])))
	if int32(uint32(Q)>>16) != D {
		goto B
	}
	da = *(*int32)(unsafe.Add(a, uint32(e+C)+12))
	aX = e + da
	aY = Q & 65535
	aZ = aY << 3
	fA = int64(*(*uint8)(unsafe.Add(a, uint32(aX+aY+aZ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fA
	hN = *(*float64)(unsafe.Add(a, uint32(aX+aZ+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = hN
aN:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ai
	bo = 4634063279075885056
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bo
	bp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aj
	fD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bo
	Fn9870(m, b+2032, b+992, b+976, b+960)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto g
ak:
	if ah == 0 {
		goto g
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fw
	c8 = Fn10003(m, b+1024)
	a = m.M
	if c8 == 0 {
		goto g
	}
	goto r
aK:
	C = base.I32_trunc_sat_f64_u(hM)
	goto aL
B:
	fB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fC
	Fn9162(m, b+2032, b+1008, 444056, 3844320)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto aN
al:
	E = base.I32_trunc_sat_f64_u(hO)
	goto am
s:
	fH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fI
	Fn9162(m, b+2032, b+944, 441472, 3844392)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto ao
t:
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(l1)
	a4 = e + l1
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(a4)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bt
	hQ = *(*float64)(unsafe.Add(a, uint32(a4)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = hQ
	if bt != 6 {
		goto aO
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fM
	Fn8778(m, b+1920, b+688)
	a = m.M
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	if 1 < uint64(bu+-1) {
		goto aP
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	b7 = float64(0)
	if base.F64_gt(b6, b7)|base.F64_lt(b6, b7) == 1 {
		goto C
	}
D:
	gC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gF
	Fn10157(m, b+2192, b+448, 130528, 3844896)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if 1 < uint64(bH+-1) {
		goto aQ
	}
	cc = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	cd = float64(0)
	if base.F64_gt(cc, cd)|base.F64_lt(cc, cd) == 1 {
		goto E
	}
h:
	gO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gP
	Fn10157(m, b+2032, b+368, 130592, 3845112)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bJ
aR:
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gR
	bL = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bL
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bM
	gS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bM
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gX
	Fn9933(m, b+2032, b+352, b+336, b+320, b+304, b+288)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto b
ap:
	if bs == 0 {
		goto u
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fK
	dh = Fn10003(m, b+912)
	a = m.M
	if dh == 0 {
		goto u
	}
	goto t
F:
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gt
	bF = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bF
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bG
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bF
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gB
	Fn9924(m, b+2032, b+544, b+528, b+512, b+496, b+480, b+464)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto b
d:
	gq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gr
	Fn10157(m, b+2032, b+560, 130592, 3844824)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bD
	goto F
aO:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = f2
	Fn10157(m, b+2096, b+896, 96720, 6219960)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = f4
	Fn10157(m, b+2080, b+880, 130528, 6220032)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	if 1 < uint64(bx+-1) {
		goto aS
	}
	ca = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	cb = float64(0)
	if base.F64_gt(ca, cb)|base.F64_lt(ca, cb) == 1 {
		goto G
	}
i:
	gd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ge
	Fn10157(m, b+2032, b+800, 130592, 6220248)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bz
aT:
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gg
	bB = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bB
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bC
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bB
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gp
	Fn9924(m, b+2032, b+784, b+768, b+752, b+736, b+720, b+704)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto b
C:
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fQ
	Fn10157(m, b+2208, b+656, 96720, 3844536)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fS
	Fn10157(m, b+2144, b+640, 130528, 3844608)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if 1 < uint64(bv+-1) {
		goto aU
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	b9 = float64(0)
	if base.F64_gt(b8, b9)|base.F64_lt(b8, b9) == 1 {
		goto H
	}
	goto d
aP:
	if bu == 0 {
		goto D
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fO
	di = Fn10003(m, b+672)
	a = m.M
	if di == 0 {
		goto D
	}
	goto C
H:
	fV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fW
	Fn10157(m, b+2128, b+608, 130592, 3844680)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fY
	Fn10157(m, b+2112, b+592, 97528, 3844752)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f0
	do = Fn10129(m, b+576, 102240, 13)
	a = m.M
	if do != 0 {
		goto d
	}
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bw
	goto F
aU:
	if bv == 0 {
		goto d
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fU
	dl = Fn10003(m, b+624)
	a = m.M
	if dl == 0 {
		goto d
	}
	goto H
G:
	f7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = f8
	Fn10157(m, b+2064, b+848, 130592, 6220104)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ga
	Fn10157(m, b+2048, b+832, 97528, 6220176)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gc
	du = Fn10129(m, b+816, 102240, 13)
	a = m.M
	if du != 0 {
		goto i
	}
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = by
	goto aT
aS:
	if bx == 0 {
		goto i
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = f6
	dr = Fn10003(m, b+864)
	a = m.M
	if dr == 0 {
		goto i
	}
	goto G
E:
	gI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gJ
	Fn10157(m, b+2176, b+416, 130592, 3844968)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gL
	Fn10157(m, b+2160, b+400, 97528, 3845040)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gN
	dD = Fn10129(m, b+384, 102240, 13)
	a = m.M
	if dD != 0 {
		goto h
	}
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bI
	goto aR
aQ:
	if bH == 0 {
		goto h
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gH
	dA = Fn10003(m, b+432)
	a = m.M
	if dA == 0 {
		goto h
	}
	goto E
aq:
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hd
	Fn10157(m, b+2096, b+272, 96720, 6220320)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	bR = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bR
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = bS
	he = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hl
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bR
	Fn9933(m, b+2032, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto b
v:
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g3
	Fn10157(m, b+2208, b+144, 96720, 3845184)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	bP = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bP
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bQ
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hb
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bP
	Fn9933(m, b+2032, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto b
ar:
	if bO == 0 {
		goto w
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g1
	dG = Fn10003(m, b+160)
	a = m.M
	if dG == 0 {
		goto w
	}
	goto v
as:
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bV
	*(*int64)(unsafe.Add(a, uint32(l0))) = bV
	goto at
}
func Fn9154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var e, aU, dS, dT, dU, dV, dW, dX, bN, bO, dY, dZ, bP, d0, d1, d2 int64
	var d3, bQ, d4, d5, bR, bS, d6, d7, d8, d9, bT, bU, bV, bW, bX, bY int64
	var bZ, b0, ea, eb, b1, b2, ec, ed, ee, ef, b3, q, b4, aV, eg, eh int64
	var ei, ej, ek, el, em, en, eo, ep, eq, er, es, b5, et, eu, ev, ew int64
	var ex, ey, ez, eA, eB, eC, b6, eD, eE, eF, eG, eH, b7, eI, eJ, eK int64
	var eL, eM, eN, eO, aW, eP, eQ, b8, b9, eR, eS, eT, eU, eV, eW, eX int64
	var eY, eZ, e0, e1, e2, e3, ca, e4, e5, e6, e7, cb, e8, e9, fa, fb int64
	var af, fc, fd, r, cc, aX, cd, fe, ff, fg, fh, ce, s, cf, fi, fj int64
	var fk, fl, fm, fn, fo, fp, cg, fq, fr, fs, ag, ft, fu, fv, fw, fx int64
	var fy, fz, fA, fB, fC, fD, fE, fF, ch, ci, fG, fH, fI, fJ, fK, fL int64
	var fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, cj, fY, fZ, f0 int64
	var f1, f2, ck, cl, t, cm, cn, f3, f4, f5, f6, O, co, f7, f8, f9 int64
	var ga, gb, gc, gd, ge, gf, gg, gh, cp, u, cq, gi, gj, gk, gl, gm int64
	var gn, gp, gq, cr, gr, gs, gt, ah, gu, gv, gw, gx, gy, gz, gA, gB int64
	var gC, gD, gE, gF, gG, cs, ct, cu, cv, gH, gI, gJ, gK, gL, gM, gN int64
	var gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY int64
	var gZ, b, c, g0, g1, g2, g3, g4, g5, ai, aj, ak, P, cw, g6, cx int32
	var cy, cz, g7, x, Q, g8, g9, ha, aY, hb, al, aZ, y, hc, hd, he int32
	var hf, hg, a0, hh, hi, hj, hk, cA, am, a1, z, hl, hm, hn, ho, hp int32
	var A, R, hq, hr, hs, a2, ht, an, a3, B, hu, hv, hw, hx, hy, a4 int32
	var hz, hA, hB, hC, S, cB, ao, ap, cC, cD, T, hD, hE, hF, cE, hG int32
	var hH, hI, cF, hJ, hK, hL, hM, hN, hO, cG, hP, hQ, hR, hS, hT, hU int32
	var hV, cH, a5, cI, aq, a6, hW, hX, hY, cJ, a7, hZ, h0, cK, cL, ar int32
	var h1, h2, h3, C, cM, as, U, a8, h4, h5, h6, cN, a9, ba, h7, h8 int32
	var h9, ia, bb, ib, ic, id, ie, bc, at, au, v, ig, cO, cP, cQ, ih int32
	var D, V, ii, ij, ik, bd, il, av, be, E, im, in, io, ip, iq, bf int32
	var ir, is, it, iu, cR, aw, bg, F, iv, iw, ix, iy, iz, G, W, iA int32
	var iB, iC, bh, iD, ax, bi, H, iE, iF, iG, iH, iI, bj, iJ, iK, iL int32
	var iM, X, cS, ay, az, cT, cU, Y, bk, iN, iO, cV, cW, bl, cX, iP int32
	var iQ, cY, iR, iS, I, Z, bm, iT, iU, d, iV, iW, cZ, aA, c0, c1 int32
	var c2, c3, aB, bn, c4, iX, iY, c5, iZ, c6, J, j, c7, bo, i0, i1 int32
	var i2, i3, c8, aC, c9, da, i4, db, aD, i5, aE, aF, dc, aa, dd, de int32
	var ab, bp, i6, bq, br, i7, df, dg, i8, i9, ja, jb, dh, jc, di, dj int32
	var jd, je, ac, dk, bs, jf, jg, dl, jh, dm, ji, aG, jj, dn, jk, jl int32
	var jm, do, bt, bu, dp, bv, bw, aH, dq, aI, bx, by, aJ, w, bz, K int32
	var k, dr, bA, jn, jo, jp, bB, jq, jr, bC, js, jt, bD, ju, jv, jw int32
	var bE, jx, aK, jy, f, jz, ds, jA, dt, L, l, du, bF, jB, jC, jD int32
	var jE, dv, aL, dw, dx, jF, dy, aM, jG, aN, aO, dz, ad, dA, dB, ae int32
	var bG, jH, bH, bI, jI, dC, dD, jJ, jK, jL, jM, jN, jO, N, dE, dF int32
	var aP, jP, jQ, h, jR, jS int32
	var n, jT, jU, dG, dH, dI, jV, dJ, dK, dL, bJ, jW, dM, jX, bK, dN float64
	var dO, jY, i, dP, aQ, jZ, aR, o, bL, j0, j1, j2, g, j3, dQ, j4 float64
	var dR, aS, j5, aT, p, bM float64
	_, _, _, _, _, _, _, _, _, _, _, _ = g9, hh, hk, hr, hz, hC, ij, ir, iu, iB, iJ, iM
	e = 0
	gZ = m.G0
	b = gZ - 1600
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = e
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c = base.I32_wrap_i64(aU)
	if c&-129 != 67 {
		goto ag
	}
	dS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dT
	g0 = Fn9215(m, l0, b)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	h = g0
b:
	m.G0 = b + 1600
	return h
h:
	Fn10017(m, 42, 46976)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn10017(m, 42, 47024)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	n = *(*float64)(unsafe.Add(a, uint32(l1)))
	if c != 1 {
		goto ah
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aU
	if aU != 1 {
		goto ai
	}
	dG = n
	dH = n
aj:
	dI = base.F64_sub(dH, dG)
	if base.F64_eq(dI, dI) != 0 {
		goto ak
	}
	bN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bN
	bO = 4648066659167240192
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bN
	g4 = Fn9214(m, l0, b+16)
	a = m.M
	g5 = m.ExcPending
	if g5 == 0 {
		h = g4
		goto b
	}
a:
	return 0
ah:
	if c == 2 {
		goto al
	}
	if c != 7 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(n) != 0 {
		goto q
	}
	bT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bT
	bU = 4648066659167240192
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bT
	hH = Fn9214(m, l0, b+1216)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	h = hH
	goto b
ai:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dV
	Fn9067(m, b+1584, b+96)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dX
	jT = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	Fn9067(m, b+1568, b+80)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	jU = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	dG = jU
	dH = jT
	goto aj
ak:
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = ai + l0
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	P = *(*int32)(unsafe.Add(a, uint32(aj)))
	cw = P + 25
	g6 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if cw <= g6 {
		T = l0
		goto r
	}
	cx = cw << 1
	cy = cx << (uint(ak) % 32)
	cz = int32(int64(cy) + int64(int32(12)))
	if uint32(cz) < 8193 {
		goto am
	}
	g7 = m.G0
	x = g7 - 32
	m.G0 = x
	Q = cz
G:
	g8 = *(*int32)(unsafe.Add(a, _consts[50]))
	if g8 != 0 {
		goto an
	}
	Fn10023(m)
	a = m.M
	goto G
r:
	if ak == 0 {
		goto ao
	}
	bR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bR
	bS = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bS
	d6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bR
	Fn9422(m, b+1536, b+64, b+48)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d9
	hE = Fn9214(m, T, b+32)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	h = hE
	goto b
i:
	cB = 2147483647
	if uint32(S) < uint32(cB) {
		goto ap
	}
	ao = cB
aq:
	ap = ai + ao
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(ap))) = P
	cC = P << (uint(ak&31) % 32)
	if cC == 0 {
		T = ao
		goto r
	}
	cD = 12
	base.MemoryCopy(m, ap+cD, aj+cD, cC)
	T = ao
	goto r
am:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(cy)+int64(int32(19))))>>3))+uint32(_consts[51]))))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(cA<<1)+uint32(_consts[24]))))
	a1 = cA * 12
	z = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[25])))
	hl = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[26])))
	if uint32(hl) <= uint32(z) {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[25]))) = z + am
	hm = 0
	hn = *(*int32)(unsafe.Add(a, _consts[27]))
	ho = 254
	*(*uint8)(unsafe.Add(a, uint32(hn+int32(uint32(z)>>4)))) = uint8(ho)
	if am == hm {
		S = z
		goto i
	}
	base.MemoryFill(m, ai+z, int32(0), am)
	S = z
	goto i
as:
	S = a0
	goto i
at:
	hh = 0
	hi = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(x+16))) = hi
	*(*int32)(unsafe.Add(a, uint32(x))) = Q
	d1 = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = int64(uint64(d1) >> 20)
	hj = *(*int32)(unsafe.Add(a, _consts[54]))
	hk = Fn9991(m, hj, 33555012, x)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.G0 = x + 32
	goto as
au:
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[25]))) = y + al
	hd = *(*int32)(unsafe.Add(a, _consts[27]))
	he = -2
	*(*uint8)(unsafe.Add(a, uint32(hd+int32(uint32(y)>>4)))) = uint8(he)
	if al == 0 {
		a0 = y
		goto s
	}
	hf = 0
	hg = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, hg+y, hf, al)
	a0 = y
	goto s
an:
	g9 = 0
	dY = *(*int64)(unsafe.Add(a, _consts[55]))
	dZ = *(*int64)(unsafe.Add(a, _consts[56]))
	bP = dY + dZ
	d0 = Fn10050(m)
	a = m.M
	if bP < d0 {
		goto av
	}
	*(*int64)(unsafe.Add(a, _consts[55])) = 0
	Fn10051(m, bP)
	a = m.M
av:
	if !(uint32(Q) < 8193) {
		ha = Fn10052(m, Q, 0)
		a = m.M
		a0 = ha
		goto s
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Q+7)>>3))+uint32(_consts[51]))))
	hb = Fn10048(m, aY)
	a = m.M
	if hb == 0 {
		goto at
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(aY<<1)+uint32(_consts[24]))))
	aZ = aY * 12
	y = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[25])))
	hc = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[26])))
	if uint32(hc) <= uint32(y) {
		Q = al
		goto G
	}
	goto au
ar:
	hp = m.G0
	A = hp - 32
	m.G0 = A
	R = am
H:
	hq = *(*int32)(unsafe.Add(a, _consts[50]))
	if hq != 0 {
		goto aw
	}
	Fn10023(m)
	a = m.M
	goto H
ax:
	S = a4
	goto i
ay:
	hz = 0
	hA = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(A+16))) = hA
	*(*int32)(unsafe.Add(a, uint32(A))) = R
	d5 = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = int64(uint64(d5) >> 20)
	hB = *(*int32)(unsafe.Add(a, _consts[54]))
	hC = Fn9991(m, hB, 33555012, A)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = A + 32
	goto ax
az:
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[25]))) = B + an
	hv = *(*int32)(unsafe.Add(a, _consts[27]))
	hw = -2
	*(*uint8)(unsafe.Add(a, uint32(hv+int32(uint32(B)>>4)))) = uint8(hw)
	if an == 0 {
		a4 = B
		goto t
	}
	hx = 0
	hy = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, hy+B, hx, an)
	a4 = B
	goto t
aw:
	hr = 0
	d2 = *(*int64)(unsafe.Add(a, _consts[55]))
	d3 = *(*int64)(unsafe.Add(a, _consts[56]))
	bQ = d2 + d3
	d4 = Fn10050(m)
	a = m.M
	if bQ < d4 {
		goto aA
	}
	*(*int64)(unsafe.Add(a, _consts[55])) = 0
	Fn10051(m, bQ)
	a = m.M
aA:
	if !(uint32(R) < 8193) {
		hs = Fn10052(m, R, 0)
		a = m.M
		a4 = hs
		goto t
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(R+7)>>3))+uint32(_consts[51]))))
	ht = Fn10048(m, a2)
	a = m.M
	if ht == 0 {
		goto ay
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(a2<<1)+uint32(_consts[24]))))
	a3 = a2 * 12
	B = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[25])))
	hu = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[26])))
	if uint32(hu) <= uint32(B) {
		R = an
		goto H
	}
	goto az
ap:
	ao = S
	goto aq
ao:
	cE = ai + T
	hG = Fn10135(m, cE+P+12, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cE))) = hG + P
	h = T
	goto b
q:
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bZ
	b0 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = b0
	jV = *(*float64)(unsafe.Add(a, uint32(l1)))
	hN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ea = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	eb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ea
	hO = Fn10154(m, b+1200, b+1184)
	a = m.M
	if hN != 7 {
		goto j
	}
	if hO != 0 {
		goto j
	}
	cG = base.I32_trunc_sat_f64_u(jV)
	if cG == 0 {
		goto j
	}
	hP = 0
	hQ = *(*int32)(unsafe.Add(a, _consts[0]))
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(hQ+cG)+4)))
	if hR&4 == hP {
		goto j
	}
	b1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = b1
	b2 = 4676686946838249472
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = b2
	ec = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = b1
	Fn9303(m, b+1536, b+1168, b+1152, -1663660735)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ef
	hT = Fn9214(m, l0, b+1136)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	h = hT
	goto b
al:
	cF = base.I32_trunc_sat_f64_u(n)
	if cF != 1 {
		goto aB
	}
	bV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bV
	bW = 4648137027911417856
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bV
	hJ = Fn9214(m, l0, b+1232)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	h = hJ
	goto b
aB:
	if cF != 0 {
		goto q
	}
	bX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bX
	bY = 4648207396655595520
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bX
	hL = Fn9214(m, l0, b+1248)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	h = hL
	goto b
j:
	dJ = *(*float64)(unsafe.Add(a, uint32(l6)))
	if l4&(l4+-1) != 0 {
		goto I
	}
	if l4 < 1 {
		goto I
	}
	hV = 0
	cH = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = cH + base.I32_trunc_sat_f64_u(dJ)
	dK = *(*float64)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cI = base.I32_wrap_i64(b3)
	aq = hV
	a6 = cH
aC:
	hW = *(*int32)(unsafe.Add(a, uint32(a5)))
	if uint32(hW) <= uint32(aq) {
		goto u
	}
	hX = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if uint32(hX) <= uint32(aq) {
		goto u
	}
	hY = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	q = *(*int64)(unsafe.Add(a, uint32(a6+hY)))
	if q == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(q) {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = q
v:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aV
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eg
	dL = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	if aV != 1 {
		goto aE
	}
	if b3 != 1 {
		goto c
	}
	if base.F64_eq(dL, dK) != 0 {
		goto h
	}
c:
	cK = aq + 1
	if l4 != cK {
		aq = cK
		a6 = a6 + 8
		goto aC
	}
I:
	bJ = base.F64_convert_i32_s(l4)
	if -1 < l4 {
		ar = l4
		goto aF
	}
	if base.F64_gt(bJ, float64(0)) != 0 {
		goto aG
	}
	cL = 0
aH:
	ar = cL
aF:
	if 2147483646 < uint32(ar) {
		goto J
	}
	if base.F64_ne(bJ, base.F64_convert_i32_u(ar)) != 0 {
		goto J
	}
	ep = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eq
	Fn10112(m, base.I32_trunc_sat_f64_u(dJ), ar, b+1008)
	a = m.M
	er = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = es
aI:
	ey = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ez
	Fn8719(m, b+1584, b+992)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	jW = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	if base.F64_eq(jW, float64(0)) != 0 {
		goto aJ
	}
	h3 = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	cM = 91
	as = Fn9027(m, l0, 1)
	a = m.M
	U = C + as
	a8 = *(*int32)(unsafe.Add(a, uint32(U)))
	h4 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if h4 == h3 {
		goto aK
	}
	*(*uint16)(unsafe.Add(a, uint32(U+a8<<1)+12)) = uint16(cM)
aL:
	*(*int32)(unsafe.Add(a, uint32(U))) = a8 + 1
	h5 = *(*int32)(unsafe.Add(a, uint32(C+as)))
	eA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eB
	Fn9188(m, b+1584, b+336)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	dM = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	if base.F64_gt(dM, float64(0)) == 0 {
		cX = as
		goto K
	}
	cN = l4 + 1
	eC = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	jX = *(*float64)(unsafe.Add(a, uint32(l5)))
	a9 = 0
	bK = float64(0)
	ba = as
aM:
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = bK
	b6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = b6
	eD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b6
	Fn9193(m, b+1520, b+320, b+304)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	b7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = b7
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = bK
	eI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b7
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eO
	Fn9152(m, b+1584, b+288, b+272, b+256, b+240)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	dN = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	if eC != 0 {
		goto aN
	}
	if base.I32_trunc_sat_f64_u(jX) == 0 {
		bb = ba
		goto aO
	}
aN:
	eP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eQ
	h9 = Fn9029(m, ba, cN, b+224)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	bb = h9
aO:
	if base.I32_wrap_i64(aW) != 0 {
		goto L
	}
	if base.I32_trunc_sat_f64_u(dN) != 0 {
		goto L
	}
	b8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = b8
	b9 = 4648066659167240192
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b8
	ib = Fn9214(m, bb, b+128)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	bc = ib
aP:
	at = C + bc
	au = *(*int32)(unsafe.Add(a, uint32(at)+8))
	v = *(*int32)(unsafe.Add(a, uint32(at)))
	ig = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if v < ig {
		Y = bc
		goto w
	}
	cO = v<<1 + 2
	cP = cO << (uint(au) % 32)
	cQ = int32(int64(cP) + int64(int32(12)))
	if uint32(cQ) < 8193 {
		goto aQ
	}
	ih = m.G0
	D = ih - 32
	m.G0 = D
	V = cQ
M:
	ii = *(*int32)(unsafe.Add(a, _consts[50]))
	if ii != 0 {
		goto aR
	}
	Fn10023(m)
	a = m.M
	goto M
u:
	b4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = b4
	goto v
aD:
	if q&4398046511104 != 0 {
		cJ = b + 1584
		*(*int64)(unsafe.Add(a, uint32(cJ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cJ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto v
aE:
	a7 = base.I32_wrap_i64(aV)
	if a7&-129 != 67 {
		goto aS
	}
	if cI&-129 == 67 {
		goto aT
	}
aS:
	if a7 != cI {
		goto c
	}
	if a7 != 4 {
		goto aU
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ek
	hZ = Fn10146(m, b+1120, b+1104)
	a = m.M
	if hZ == 0 {
		goto h
	}
	goto c
aU:
	if base.I32_trunc_sat_f64_u(dL) == base.I32_trunc_sat_f64_u(dK) {
		goto h
	}
	goto c
aT:
	el = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eo
	h0 = Fn10130(m, b+1088, b+1072)
	a = m.M
	if h0 == 0 {
		goto c
	}
	goto h
aG:
	cL = -1
	goto aH
J:
	b5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = b5
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = bJ
	et = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = b5
	ew = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ex
	Fn9292(m, b+1536, b+1056, b+1040, b+1024)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	goto aI
aJ:
	cY = 123
	iR = 0
	iS = *(*int32)(unsafe.Add(a, _consts[0]))
	I = Fn9027(m, l0, 1)
	a = m.M
	Z = iS + I
	bm = *(*int32)(unsafe.Add(a, uint32(Z)))
	iT = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if iT == iR {
		goto aV
	}
	*(*uint16)(unsafe.Add(a, uint32(Z+bm<<1)+12)) = uint16(cY)
aW:
	*(*int32)(unsafe.Add(a, uint32(Z))) = bm + 1
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = af
	iU = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	iV = *(*int32)(unsafe.Add(a, uint32(I+d)))
	fc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = af
	iW = Fn10154(m, b+976, b+960)
	a = m.M
	if iW != 0 {
		goto aX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 72
	jY = *(*float64)(unsafe.Add(a, uint32(l3)))
	cZ = base.I32_trunc_sat_f64_u(jY)
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(cZ)
	aA = d + cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if c0 < 1 {
		aP = I
		goto x
	}
	c1 = base.I32_trunc_sat_f64_u(n)
	c2 = d + c1
	c3 = c0
	aB = 0
	bn = d
	c4 = I
aY:
	if uint32(c3) <= uint32(aB) {
		goto y
	}
	iX = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if uint32(iX) <= uint32(aB) {
		goto y
	}
	iY = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	r = *(*int64)(unsafe.Add(a, uint32(bn+iY)))
	if r == 0 {
		goto y
	}
	if 18444492273895866367 < uint64(r) {
		goto aZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = r
z:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aX
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aX
	if base.I32_wrap_i64(aX) != 1 {
		goto a0
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	if 80 < c {
		goto a1
	}
	if c == 67 {
		goto N
	}
	if base.B2i32(c == 72) == 0 {
		goto O
	}
	if base.F64_gt(i, float64(-1)) == 0 {
		goto P
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto P
	}
	J = base.I32_trunc_sat_f64_u(i)
a2:
	if 2147483646 < uint32(J) {
		goto Q
	}
	if base.F64_ne(i, base.F64_convert_i32_u(J)) != 0 {
		goto Q
	}
	j = b + 1456
	c7 = *(*int32)(unsafe.Add(a, _consts[0]))
	bo = c7 + c1
	i0 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if uint32(i0) <= uint32(J) {
		goto a3
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	if uint32(J) < uint32(i1) {
		goto a4
	}
a3:
	ce = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ce
	*(*int64)(unsafe.Add(a, uint32(j))) = ce
d:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fp
k:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ci
	fG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ci
	fO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fV
	dh = Fn9028(m, c4, b+464, b+448, b+432, b+416, b+400, l4+1, b+384, b+368)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	di = aB + 1
	dj = *(*int32)(unsafe.Add(a, uint32(aA)))
	if di < dj {
		c3 = dj
		aB = di
		bn = bn + 8
		c4 = dh
		goto aY
	}
	aP = dh
x:
	gX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gY
	jP = Fn9031(m, aP, iV, 125, l4, b+352)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	h = jP
	goto b
aK:
	*(*uint8)(unsafe.Add(a, uint32(U+a8)+12)) = uint8(cM)
	goto aL
K:
	fa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fb
	iP = Fn9031(m, cX, h5, 93, l4, b+112)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	h = iP
	goto b
a5:
	cX = Y
	goto K
L:
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aW
	eR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aW
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eR
	eU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e1
	id = Fn9154(m, bb, b+208, b+192, b+176, cN, b+160, b+144)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	bc = id
	goto aP
w:
	bk = C + Y
	if au == 0 {
		goto a6
	}
	iN = 44
	*(*uint16)(unsafe.Add(a, uint32(bk+v<<1)+12)) = uint16(iN)
a7:
	cV = 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = v + cV
	cW = a9 + cV
	if cW < a9 {
		goto a8
	}
	bl = cW
a9:
	dO = base.F64_convert_i32_s(bl)
	if base.F64_gt(dM, dO) != 0 {
		a9 = bl
		bK = dO
		ba = Y
		goto aM
	}
	goto a5
l:
	cS = 2147483647
	if uint32(X) < uint32(cS) {
		goto ba
	}
	ay = cS
bb:
	az = C + ay
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(az))) = v
	cT = v << (uint(au&31) % 32)
	if cT == 0 {
		Y = ay
		goto w
	}
	cU = 12
	base.MemoryCopy(m, az+cU, at+cU, cT)
	Y = ay
	goto w
aQ:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(cP)+int64(int32(19))))>>3))+uint32(_consts[51]))))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(cR<<1)+uint32(_consts[24]))))
	bg = cR * 12
	F = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[25])))
	iv = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[26])))
	if uint32(iv) <= uint32(F) {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[25]))) = F + aw
	iw = 0
	ix = *(*int32)(unsafe.Add(a, _consts[27]))
	iy = 254
	*(*uint8)(unsafe.Add(a, uint32(ix+int32(uint32(F)>>4)))) = uint8(iy)
	if aw == iw {
		X = F
		goto l
	}
	base.MemoryFill(m, C+F, int32(0), aw)
	X = F
	goto l
bd:
	X = bf
	goto l
be:
	ir = 0
	is = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(D+16))) = is
	*(*int32)(unsafe.Add(a, uint32(D))) = V
	e5 = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = int64(uint64(e5) >> 20)
	it = *(*int32)(unsafe.Add(a, _consts[54]))
	iu = Fn9991(m, it, 33555012, D)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.G0 = D + 32
	goto bd
bf:
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[25]))) = E + av
	in = *(*int32)(unsafe.Add(a, _consts[27]))
	io = -2
	*(*uint8)(unsafe.Add(a, uint32(in+int32(uint32(E)>>4)))) = uint8(io)
	if av == 0 {
		bf = E
		goto A
	}
	ip = 0
	iq = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, iq+E, ip, av)
	bf = E
	goto A
aR:
	ij = 0
	e2 = *(*int64)(unsafe.Add(a, _consts[55]))
	e3 = *(*int64)(unsafe.Add(a, _consts[56]))
	ca = e2 + e3
	e4 = Fn10050(m)
	a = m.M
	if ca < e4 {
		goto bg
	}
	*(*int64)(unsafe.Add(a, _consts[55])) = 0
	Fn10051(m, ca)
	a = m.M
bg:
	if !(uint32(V) < 8193) {
		ik = Fn10052(m, V, 0)
		a = m.M
		bf = ik
		goto A
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V+7)>>3))+uint32(_consts[51]))))
	il = Fn10048(m, bd)
	a = m.M
	if il == 0 {
		goto be
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(bd<<1)+uint32(_consts[24]))))
	be = bd * 12
	E = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[25])))
	im = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[26])))
	if uint32(im) <= uint32(E) {
		V = av
		goto M
	}
	goto bf
bc:
	iz = m.G0
	G = iz - 32
	m.G0 = G
	W = aw
R:
	iA = *(*int32)(unsafe.Add(a, _consts[50]))
	if iA != 0 {
		goto bh
	}
	Fn10023(m)
	a = m.M
	goto R
bi:
	X = bj
	goto l
bj:
	iJ = 0
	iK = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(G+16))) = iK
	*(*int32)(unsafe.Add(a, uint32(G))) = W
	e9 = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = int64(uint64(e9) >> 20)
	iL = *(*int32)(unsafe.Add(a, _consts[54]))
	iM = Fn9991(m, iL, 33555012, G)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.G0 = G + 32
	goto bi
bk:
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[25]))) = H + ax
	iF = *(*int32)(unsafe.Add(a, _consts[27]))
	iG = -2
	*(*uint8)(unsafe.Add(a, uint32(iF+int32(uint32(H)>>4)))) = uint8(iG)
	if ax == 0 {
		bj = H
		goto B
	}
	iH = 0
	iI = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, iI+H, iH, ax)
	bj = H
	goto B
bh:
	iB = 0
	e6 = *(*int64)(unsafe.Add(a, _consts[55]))
	e7 = *(*int64)(unsafe.Add(a, _consts[56]))
	cb = e6 + e7
	e8 = Fn10050(m)
	a = m.M
	if cb < e8 {
		goto bl
	}
	*(*int64)(unsafe.Add(a, _consts[55])) = 0
	Fn10051(m, cb)
	a = m.M
bl:
	if !(uint32(W) < 8193) {
		iC = Fn10052(m, W, 0)
		a = m.M
		bj = iC
		goto B
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(W+7)>>3))+uint32(_consts[51]))))
	iD = Fn10048(m, bh)
	a = m.M
	if iD == 0 {
		goto bj
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(bh<<1)+uint32(_consts[24]))))
	bi = bh * 12
	H = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[25])))
	iE = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[26])))
	if uint32(iE) <= uint32(H) {
		W = ax
		goto R
	}
	goto bk
ba:
	ay = X
	goto bb
a6:
	iO = 44
	*(*uint8)(unsafe.Add(a, uint32(bk+v)+12)) = uint8(iO)
	goto a7
a8:
	bl = 2147483647
	goto a9
aV:
	*(*uint8)(unsafe.Add(a, uint32(Z+bm)+12)) = uint8(cY)
	goto aW
aX:
	fW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fX
	jd = Fn9094(m, b+944)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cj
	fY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fY
	if base.I32_wrap_i64(cj) != 7 {
		aG = iU
		goto C
	}
	j0 = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	ac = base.I32_trunc_sat_f64_u(j0)
	dk = d + ac
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(dk)+6)))
	if bs == 0 {
		aG = ac
		goto C
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = f0
	jf = Fn9094(m, b+928)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	if jf != 0 {
		aG = ac
		goto C
	}
	dl = 0
	jh = *(*int32)(unsafe.Add(a, _consts[57]))
	dm = d + jh + bs*24
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+22)))
	if ji == dl {
		goto bm
	}
	aG = ac
C:
	f1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = f2
	Fn8826(m, b+1520, b+912)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	j1 = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	dn = base.I32_trunc_sat_f64_u(j1)
	jk = *(*int32)(unsafe.Add(a, uint32(d+dn)))
	do = 0
	bt = aG
	bu = jk
	dp = dn
	bv = 65536
bn:
	if bu == 0 {
		aP = I
		goto x
	}
	bw = base.I32_trunc_sat_f64_u(n)
	aH = 0
	dq = 1
	aI = d + bw
	ck = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	j2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bx = aH
	by = aH
	aJ = do
	w = aH
	bz = 8
	K = I
bo:
	if bv != 65536 {
		goto bp
	}
	k = b + 1504
	dr = *(*int32)(unsafe.Add(a, _consts[0]))
	bA = dr + dp
	jn = *(*int32)(unsafe.Add(a, uint32(bA)))
	if uint32(jn) <= uint32(w) {
		goto bq
	}
	jo = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if uint32(w) < uint32(jo) {
		goto br
	}
bq:
	cl = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = cl
	*(*int64)(unsafe.Add(a, uint32(k))) = cl
e:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+1512))
	if bC == 5 {
		N = K
		goto m
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	if jd == 0 {
		goto bs
	}
	if ck == 0 {
		goto F
	}
	if base.B2i32(ck != 7)|base.B2i32(base.I32_trunc_sat_f64_u(j2) != aH)^dq != 0 {
		goto F
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = f6
	Fn9316(m, b+1584, b+896, b+880)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	j3 = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	if base.F64_eq(j3, float64(0)) != 0 {
		N = K
		goto m
	}
bs:
	if base.B2i32(c != 7)|base.B2i32(bt != bw) != 0 {
		goto f
	}
	jt = int32(*(*uint16)(unsafe.Add(a, uint32(d+bt)+6)))
	if bv != jt {
		goto f
	}
	bD = d + aJ
	ju = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	if ju != base.I32_trunc_sat_f64_u(g) {
		goto f
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(bD+9))))
	if bC != jv {
		goto f
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(bD+8))))
	if jw&1 != 0 {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	jx = int32(*(*uint16)(unsafe.Add(a, uint32(aI)+6)))
	if jx != 0 {
		goto bt
	}
	aK = b + 1584
	jy = m.G0
	f = jy - 48
	m.G0 = f
	jz = *(*int32)(unsafe.Add(a, _consts[0]))
	ds = jz + (by + bE)
	dQ = *(*float64)(unsafe.Add(a, uint32(ds)+8))
	O = int64(*(*uint8)(unsafe.Add(a, uint32(ds)+17)))
	if O != 58 {
		goto bu
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = O
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = dQ
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = O
	co = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = co
	*(*int64)(unsafe.Add(a, uint32(f))) = co
	Fn10127(m, f+32, f)
	a = m.M
	f7 = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(aK))) = f8
bv:
	m.G0 = f + 48
bw:
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gb
bx:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cv
	gH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cv
	gP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gW
	jN = Fn9028(m, K, b+720, b+704, b+688, b+672, b+656, l4+dq, b+640, b+624)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	N = jN
m:
	dE = 8
	dF = w + 1
	if bu != dF {
		bx = bx + dE
		by = by + 20
		aJ = aJ + 12
		w = dF
		bz = bz + dE
		K = N
		goto bo
	}
	aP = N
	goto x
y:
	cc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cc
	goto z
aZ:
	if r&4398046511104 != 0 {
		c5 = b + 1584
		*(*int64)(unsafe.Add(a, uint32(c5)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(c5))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto z
a0:
	fA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fD
	Fn9290(m, b+1584, b+608, b+592)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fF
	goto k
O:
	fu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fx
	Fn9290(m, b+1584, b+496, b+480)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fz
	goto k
by:
	if base.F64_gt(i, float64(-1)) == 0 {
		goto S
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto S
	}
	aC = base.I32_trunc_sat_f64_u(i)
bz:
	cg = 0
	dP = float64(0)
	if base.F64_ne(i, base.F64_convert_i32_u(aC)) != 0 {
		ag = cg
		bL = dP
		goto T
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if c9 != -1 {
		dg = c9
		goto bA
	}
	fq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fr
	da = b + 576
	aQ = float64(0)
	i4 = 0
	db = *(*int32)(unsafe.Add(a, _consts[0]))
	jZ = *(*float64)(unsafe.Add(a, uint32(da)))
	aD = db + base.I32_trunc_sat_f64_u(jZ)
	i5 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(db+(i5-aE)+-4)))
	if aF < i4 {
		o = aQ
		goto n
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if -1 < dc {
		br = dc
		goto U
	}
	fs = *(*int64)(unsafe.Add(a, uint32(da)+8))
	aa = base.I32_wrap_i64(fs)
	if 83 <= aa {
		goto bB
	}
	ab = 1
D:
	bp = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if -1 < bp {
		goto bC
	}
	if aF < aE {
		o = aQ
		goto n
	}
	aR = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aF-aE), base.F64_convert_i32_u(ab)))
	if base.F64_gt(aR, float64(-2.147483649e+09)) == 0 {
		goto V
	}
	if base.F64_lt(aR, float64(2.147483648e+09)) == 0 {
		goto V
	}
	bq = base.I32_trunc_sat_f64_s(aR)
bD:
	if bq < 0 {
		o = aQ
		goto n
	}
	br = bq
U:
	o = base.F64_convert_i32_u(br)
n:
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto W
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto W
	}
	df = base.I32_trunc_sat_f64_s(o)
bE:
	dg = df
bA:
	if uint32(dg) <= uint32(aC) {
		ag = cg
		bL = dP
		goto T
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(d+i8+aC)+4)))
	ag = 1
	bL = base.F64_convert_i32_u(i9)
T:
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ag
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ft
	goto k
P:
	if base.F64_gt(i, float64(0)) != 0 {
		goto bF
	}
	c6 = 0
bG:
	J = c6
	goto a2
N:
	fe = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fh
	Fn9060(m, b+1472, b+560, b+544)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	goto k
a1:
	if c == 81 {
		goto by
	}
	if base.B2i32(c == 195) == 0 {
		goto O
	}
	goto N
bF:
	c6 = -1
	goto bG
Q:
	fi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fl
	Fn9290(m, b+1584, b+528, b+512)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fn
	goto d
a4:
	i2 = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	s = *(*int64)(unsafe.Add(a, uint32(c7+i2+J<<3)))
	if s == 0 {
		cf = 0
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = cf
		*(*int64)(unsafe.Add(a, uint32(j))) = cf
		goto d
	}
	if !(18444492273895866367 < uint64(s)) {
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(j))) = s
		goto d
	}
	if s&4398046511104 != 0 {
		Fn9998(m, j, s)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto d
S:
	if base.F64_gt(i, float64(0)) != 0 {
		goto bH
	}
	c8 = 0
bI:
	aC = c8
	goto bz
bH:
	c8 = -1
	goto bI
bB:
	if !(85 <= uint32(aa)) {
		ab = 2
		goto D
	}
	if !(87 <= uint32(aa)) {
		ab = 4
		goto D
	}
	if aa == 90 {
		goto bJ
	}
	dd = 8
bK:
	if aa == 89 {
		goto bL
	}
	de = dd
bM:
	ab = de
	goto D
bJ:
	dd = 4
	goto bK
bL:
	de = 2
	goto bM
V:
	i6 = Fn10005(m, aR)
	a = m.M
	bq = i6
	goto bD
bC:
	if bp*ab+aE <= aF {
		br = bp
		goto U
	}
	o = aQ
	goto n
W:
	i7 = Fn10005(m, o)
	a = m.M
	df = i7
	goto bE
bm:
	jl = *(*int32)(unsafe.Add(a, uint32(dm)+8))
	jm = int32(*(*uint16)(unsafe.Add(a, uint32(dk))))
	do = jl + 8
	bt = ac
	bu = jm
	dp = dl
	bv = bs
	goto bn
bp:
	bB = d + aJ
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(bB+8))))
	if jq&4 == 0 {
		N = K
		goto m
	}
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(bB+9))))
	if cn == 5 {
		N = K
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cn
	jr = *(*int32)(unsafe.Add(a, uint32(bB+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(jr)
	goto e
br:
	jp = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	t = *(*int64)(unsafe.Add(a, uint32(dr+jp+w<<3)))
	if t == 0 {
		cm = 0
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = cm
		*(*int64)(unsafe.Add(a, uint32(k))) = cm
		goto e
	}
	if !(18444492273895866367 < uint64(t)) {
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(k))) = t
		goto e
	}
	if t&4398046511104 != 0 {
		Fn9998(m, k, t)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto e
f:
	if bC != 1 {
		goto bN
	}
	if 80 < c {
		goto bO
	}
	if c == 67 {
		goto X
	}
	if base.B2i32(c == 72) == 0 {
		goto Y
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto Z
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto Z
	}
	L = base.I32_trunc_sat_f64_u(g)
bP:
	if 2147483646 < uint32(L) {
		goto aa
	}
	if base.F64_ne(g, base.F64_convert_i32_u(L)) != 0 {
		goto aa
	}
	l = b + 1440
	du = *(*int32)(unsafe.Add(a, _consts[0]))
	bF = du + bw
	jB = *(*int32)(unsafe.Add(a, uint32(bF)))
	if uint32(jB) <= uint32(L) {
		goto bQ
	}
	jC = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	if uint32(L) < uint32(jC) {
		goto bR
	}
bQ:
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cp
	*(*int64)(unsafe.Add(a, uint32(l))) = cp
g:
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gq
o:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cs
	goto bx
bt:
	f9 = int64(*(*uint8)(unsafe.Add(a, uint32(d+(w+bE+bx&-64)))))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = f9
	j4 = *(*float64)(unsafe.Add(a, uint32(d+(bE+(bz+w&-8)))))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = j4
	goto bw
bu:
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = O
	*(*float64)(unsafe.Add(a, uint32(aK))) = dQ
	goto bv
bN:
	gB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gE
	Fn9290(m, b+1584, b+864, b+848)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gG
	goto o
Y:
	gv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gy
	Fn9290(m, b+1584, b+752, b+736)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gA
	goto o
bS:
	if base.F64_gt(g, float64(-1)) == 0 {
		goto ab
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto ab
	}
	aL = base.I32_trunc_sat_f64_u(g)
bT:
	cr = 0
	dR = float64(0)
	if base.F64_ne(g, base.F64_convert_i32_u(aL)) != 0 {
		ah = cr
		bM = dR
		goto ac
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aI)))
	if dw != -1 {
		dD = dw
		goto bU
	}
	gr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gs
	dx = b + 832
	aS = float64(0)
	jF = 0
	dy = *(*int32)(unsafe.Add(a, _consts[0]))
	j5 = *(*float64)(unsafe.Add(a, uint32(dx)))
	aM = dy + base.I32_trunc_sat_f64_u(j5)
	jG = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(dy+(jG-aN)+-4)))
	if aO < jF {
		p = aS
		goto p
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aM)))
	if -1 < dz {
		bI = dz
		goto ad
	}
	gt = *(*int64)(unsafe.Add(a, uint32(dx)+8))
	ad = base.I32_wrap_i64(gt)
	if 83 <= ad {
		goto bV
	}
	ae = 1
E:
	bG = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if -1 < bG {
		goto bW
	}
	if aO < aN {
		p = aS
		goto p
	}
	aT = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aO-aN), base.F64_convert_i32_u(ae)))
	if base.F64_gt(aT, float64(-2.147483649e+09)) == 0 {
		goto ae
	}
	if base.F64_lt(aT, float64(2.147483648e+09)) == 0 {
		goto ae
	}
	bH = base.I32_trunc_sat_f64_s(aT)
bX:
	if bH < 0 {
		p = aS
		goto p
	}
	bI = bH
ad:
	p = base.F64_convert_i32_u(bI)
p:
	if base.F64_gt(p, float64(-2.147483649e+09)) == 0 {
		goto af
	}
	if base.F64_lt(p, float64(2.147483648e+09)) == 0 {
		goto af
	}
	dC = base.I32_trunc_sat_f64_s(p)
bY:
	dD = dC
bU:
	if uint32(dD) <= uint32(aL) {
		ah = cr
		bM = dR
		goto ac
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(d+jJ+aL)+4)))
	ah = 1
	bM = base.F64_convert_i32_u(jK)
ac:
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ah
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gu
	goto o
Z:
	if base.F64_gt(g, float64(0)) != 0 {
		goto bZ
	}
	dt = 0
b0:
	L = dt
	goto bP
X:
	gc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gf
	Fn9060(m, b+1584, b+816, b+800)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gh
	goto o
bO:
	if c == 81 {
		goto bS
	}
	if base.B2i32(c == 195) == 0 {
		goto Y
	}
	goto X
bZ:
	dt = -1
	goto b0
aa:
	gi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gl
	Fn9290(m, b+1584, b+784, b+768)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gn
	goto g
bR:
	jD = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	u = *(*int64)(unsafe.Add(a, uint32(du+jD+L<<3)))
	if u == 0 {
		cq = 0
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = cq
		*(*int64)(unsafe.Add(a, uint32(l))) = cq
		goto g
	}
	if !(18444492273895866367 < uint64(u)) {
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l))) = u
		goto g
	}
	if u&4398046511104 != 0 {
		Fn9998(m, l, u)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto g
ab:
	if base.F64_gt(g, float64(0)) != 0 {
		goto b1
	}
	dv = 0
b2:
	aL = dv
	goto bT
b1:
	dv = -1
	goto b2
bV:
	if !(85 <= uint32(ad)) {
		ae = 2
		goto E
	}
	if !(87 <= uint32(ad)) {
		ae = 4
		goto E
	}
	if ad == 90 {
		goto b3
	}
	dA = 8
b4:
	if ad == 89 {
		goto b5
	}
	dB = dA
b6:
	ae = dB
	goto E
b3:
	dA = 4
	goto b4
b5:
	dB = 2
	goto b6
ae:
	jH = Fn10005(m, aT)
	a = m.M
	bH = jH
	goto bX
bW:
	if bG*ae+aN <= aO {
		bI = bG
		goto ad
	}
	p = aS
	goto p
af:
	jI = Fn10005(m, p)
	a = m.M
	dC = jI
	goto bY
}
func Fn9309(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, aP, q, ds, dt, du, dv, dw, dx, t, bn, G, bo, dy, dz, u int64
	var bp, aQ, aR, dA, dB, bq, dC, dD, br, bs, dE, dF, bt, bu, dG, dH int64
	var bv, bw, bx, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU int64
	var dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, by, W, d8 int64
	var d9, ea, v, bz, eb, ec, ed, ee, ef, bA, eg, eh, bB, ei, ej, ek int64
	var el, em, en, eo, ep, eq, er, bC, es, et, eu, ev, ew, ex, ey, ez int64
	var eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP int64
	var eQ, eR, eS, w, bD, X, aS, eT, eU, eV, eW, eX, eY, aT, x, eZ int64
	var e0, e1, e2, bE, e3, e4, e5, e6, e7, e8, e9, fa, fb, g, bF, fc int64
	var fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs int64
	var ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, bG, fG, fH int64
	var fI, fJ, H, bH, fK, fL, bI, fM, fN, fO, fP, fQ, bJ, fR, fS, fT int64
	var fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9 int64
	var ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq int64
	var gr, gs, gt, gu int64
	var gv, b, aU, gw, c, Y, bK, bL, I, gx, gy, bM, Z, e, gz, aa int32
	var bN, ab, bO, aV, gA, gB, bP, gC, gD, gE, gF, gG, gH, aW, gI, bQ int32
	var ac, gJ, gK, gL, bR, ad, J, bS, gM, ae, bT, gN, af, aX, bU, bV int32
	var bW, bX, ag, gO, bY, bZ, gP, gQ, b0, b1, gR, y, b2, p, gS, gT int32
	var gU, gV, b3, D, gW, gX, gY, b4, gZ, g0, aY, g1, b5, ah, g2, g3 int32
	var g4, b6, ai, K, b7, g5, aj, b8, g6, ak, aZ, b9, ca, cb, cc, al int32
	var g7, cd, ce, g8, g9, cf, a0, ha, am, cg, r, an, ch, a1, hb, hc int32
	var ci, hd, cj, E, he, hf, hg, ck, hh, cl, ao, cm, hi, ap, aq, a2 int32
	var cn, co, cp, cq, a3, hj, hk, hl, hm, hn, a4, ho, cr, ar, hp, hq int32
	var hr, cs, as, L, ct, hs, at, cu, ht, au, a5, cv, cw, cx, cy, av int32
	var hu, cz, cA, hv, hw, cB, cC, hx, hy, hz, hA, s, hB, hC, hD, a6 int32
	var aw, ax, a7, a8, ay, F, az, cD, hE, cE, hF, hG, hH, a9, hI, cF int32
	var cG, cH, N, cI, ba, hJ, cJ, hK, hL, hM, hN, hO, cK, cL, cM, hP int32
	var cN, hQ, bb, f, cO, bc, hR, bd, hS, aA, cP, aB, cQ, hT, cR, cS int32
	var be, aC, hU, hV, hW, aD, hX, bf, cT, hY, hZ, h0, h1, cU, cV, h2 int32
	var cW, cX, h3, h4, h5, cY, h6, h7, cZ, bg, h8, c0, aE, h9, ia, ib int32
	var c1, aF, O, c2, ic, aG, c3, id, aH, bh, c4, c5, c6, c7, aI, ie int32
	var c8, c9, ig, ih, da, db, dc, dd, ii, ij int32
	var ik, il, im, in, io, de, df, ip, P, iq, ir, z, Q, is, aJ, h float64
	var dg, bi, dh, di, aK, it, R, iu, iv, dj, iw, ix, A, S, iy, aL float64
	var i, dk, bj, dl, iz, j, bk, dm, aM, k, iA, l, iB, T, iC, B float64
	var U, iD, aN, n, dn, bl, do, iE, V, dp, iF, iG, iH, iI, iJ, C float64
	var iK, aO, o, dq, bm, dr float64
	d = 0
	gv = m.G0
	b = gv - 1424
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = d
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
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aP == d {
		goto F
	}
	ik = *(*float64)(unsafe.Add(a, uint32(l2)))
	if aP != 7 {
		goto ao
	}
	il = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(il) == 0 {
		goto F
	}
ao:
	aU = base.I32_wrap_i64(aP)
	if uint32(aU+-1) < 2 {
		goto G
	}
	if aU == 195 {
		goto G
	}
	if aU != 67 {
		goto ap
	}
G:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = q
	ds = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dt
	Fn8968(m, b+1232, b+1152, b+1136, b+1120)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
aq:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(l1))) = dx
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = c + base.I32_trunc_sat_f64_u(ik)
	bK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bK < 1 {
		goto H
	}
	bL = bK
	I = 0
ar:
	if uint32(bL) <= uint32(I) {
		goto r
	}
	gx = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(gx) <= uint32(I) {
		goto r
	}
	gy = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	t = *(*int64)(unsafe.Add(a, uint32(c+gy+I<<3)))
	if t == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(t) {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = t
s:
	G = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = G
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = G
	if G == 0 {
		goto c
	}
	im = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	Z = base.I32_trunc_sat_f64_u(im)
	if G != 7 {
		goto at
	}
	if Z == 0 {
		goto c
	}
at:
	e = base.I32_wrap_i64(G)
	if 71 < e {
		goto au
	}
	switch e + -33 {
	case 0:
		goto av
	case 1, 2:
		goto h
	case 3:
		goto t
	default:
	}
	if e != 67 {
		goto h
	}
t:
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eS
	Fn9310(m, b+1344, b+304, 7)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	iz = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	am = c + base.I32_trunc_sat_f64_u(iz)
	cg = *(*int32)(unsafe.Add(a, uint32(am)))
	if cg < 1 {
		goto c
	}
	r = c + Z
	an = 0
	ch = cg
	a1 = c
aw:
	if uint32(ch) <= uint32(an) {
		goto u
	}
	hb = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if uint32(hb) <= uint32(an) {
		goto u
	}
	hc = *(*int32)(unsafe.Add(a, uint32(am)+4))
	w = *(*int64)(unsafe.Add(a, uint32(a1+hc)))
	if w == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(w) {
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = w
v:
	X = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = X
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = X
	eT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eU
	if base.I32_wrap_i64(X) != 1 {
		goto ay
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	if 80 < e {
		goto az
	}
	if e == 67 {
		goto I
	}
	if e != 72 {
		goto J
	}
	if base.F64_gt(j, float64(-1)) == 0 {
		goto K
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto K
	}
	E = base.I32_trunc_sat_f64_u(j)
aA:
	if 2147483646 < uint32(E) {
		goto L
	}
	if base.F64_ne(j, base.F64_convert_i32_u(E)) != 0 {
		goto L
	}
	bk = float64(0)
	aT = 0
	he = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(he) <= uint32(E) {
		g = aT
		l = bk
		goto d
	}
	hf = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(hf) <= uint32(E) {
		g = aT
		l = bk
		goto d
	}
	hg = *(*int32)(unsafe.Add(a, uint32(r)+4))
	x = *(*int64)(unsafe.Add(a, uint32(c+hg+E<<3)))
	if x == 0 {
		g = aT
		l = bk
		goto d
	}
	if 18444492273895866367 < uint64(x) {
		goto aB
	}
	g = 1
	l = base.F64_reinterpret_i64(x)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = l
	bF = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1288)))
	hn = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if hn != 1 {
		goto aC
	}
	a4 = base.I32_wrap_i64(bF)
	if a4 == 72 {
		goto aD
	}
	if a4 == 81 {
		goto aE
	}
	if a4 != 0 {
		goto aF
	}
	Fn10017(m, 42, 65096)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn10017(m, 42, 4816)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	du = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dv
	goto aq
a:
	return
aG:
	Fn10017(m, 42, 65096)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	gt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gu
	m.G0 = b + 1424
	return
r:
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bn
	goto s
as:
	if t&4398046511104 != 0 {
		bM = b + 1408
		*(*int64)(unsafe.Add(a, uint32(bM)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bM))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto s
c:
	dc = I + 1
	dd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if dc < dd {
		bL = dd
		I = dc
		goto ar
	}
	goto H
M:
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fB
	Fn9295(m, b+1360, b+544)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	hA = *(*int32)(unsafe.Add(a, uint32(b)+1368))
	if hA != 7 {
		goto c
	}
	iE = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	s = c + base.I32_trunc_sat_f64_u(iE)
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(s)+6)))
	if hB != 0 {
		goto aH
	}
	hC = *(*int32)(unsafe.Add(a, uint32(s)))
	a6 = hC
aI:
	if a6 < 1 {
		goto c
	}
	aw = 0
	ax = aw
	a7 = aw
	a8 = 8
	ay = aw
	F = aw
aJ:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(s)+6)))
	if az != 0 {
		goto aK
	}
	cD = *(*int32)(unsafe.Add(a, uint32(s)+12))
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(c+(ay+cD)+16))))
	if hE&4 == 0 {
		goto w
	}
	fC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fD
	cE = c + cD + F*20
	cF = cE
	cG = cE + 18
aL:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	N = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	V = base.F64_convert_i32_s(N)
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = base.I64_extend_i32_u(cH) & 255
	if az != 0 {
		goto aM
	}
	cI = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ba = c + (ay + cI)
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(ba+16))))
	if hJ&1 == 0 {
		goto aN
	}
	cK = cI
	cL = F*20 + 8
aO:
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 6
	cM = *(*int32)(unsafe.Add(a, uint32(c+cL+cK)))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(cM)
	if cM != 0 {
		goto aP
	}
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bG
i:
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fQ
	bJ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1352)))
	if cH&255 != 1 {
		goto aQ
	}
	bg = base.I32_wrap_i64(bJ)
	if bg == 72 {
		goto aR
	}
	if bg == 81 {
		goto aS
	}
	if bg != 0 {
		goto aT
	}
	Fn10017(m, 42, 65096)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	Fn10017(m, 42, 65096)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if 11 < uint32(e+-80) {
		goto M
	}
	goto t
aV:
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 72
	di = base.F64_convert_i32_u(Z)
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = di
	y = c + Z
	b2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if b2 < 1 {
		goto M
	}
	p = 0
aW:
	gS = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(gS) <= uint32(p) {
		goto j
	}
	gT = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(gT) <= uint32(p) {
		goto j
	}
	gU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d7 = *(*int64)(unsafe.Add(a, uint32(c+gU+p<<3)))
	if d7 == 0 {
		goto j
	}
	aK = base.F64_convert_i32_s(p)
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = aK
	by = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = by
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = W
	d8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = W
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ea
	Fn9422(m, b+1328, b+1104, b+1088)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = di
	if -1 < p {
		D = p
		goto aX
	}
	if base.F64_gt(aK, float64(0)) != 0 {
		goto aY
	}
	b3 = 0
aZ:
	D = b3
aX:
	if 2147483646 < uint32(D) {
		goto N
	}
	if base.F64_ne(aK, base.F64_convert_i32_u(D)) != 0 {
		goto N
	}
	gW = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(gW) <= uint32(D) {
		goto x
	}
	gX = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(gX) <= uint32(D) {
		goto x
	}
	gY = *(*int32)(unsafe.Add(a, uint32(y)+4))
	v = *(*int64)(unsafe.Add(a, uint32(c+gY+D<<3)))
	if v == 0 {
		goto x
	}
	if 18444492273895866367 < uint64(v) {
		goto a0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = v
y:
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eh
a1:
	bB = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1352)))
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+1336))
	if g0 != 1 {
		goto a2
	}
	aY = base.I32_wrap_i64(bB)
	if aY == 72 {
		goto a3
	}
	if aY == 81 {
		goto a4
	}
	if aY != 0 {
		goto a5
	}
	Fn10017(m, 42, 65096)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dz
	Fn8828(m, b+1344, b+864)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	in = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	aa = c + base.I32_trunc_sat_f64_u(in)
	bN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bN < 1 {
		goto c
	}
	ab = 0
	bO = bN
	aV = c
a6:
	if uint32(bO) <= uint32(ab) {
		goto z
	}
	gA = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if uint32(gA) <= uint32(ab) {
		goto z
	}
	gB = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	u = *(*int64)(unsafe.Add(a, uint32(aV+gB)))
	if u == 0 {
		goto z
	}
	if 18444492273895866367 < uint64(u) {
		goto a7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = u
A:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aQ
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aQ
	Fn8789(m, b+1296, b+848, b+832)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	gD = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	if gD != 0 {
		goto a8
	}
	io = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	if base.I32_trunc_sat_f64_u(io) == 0 {
		goto b
	}
a8:
	bq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bq
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dD
	br = 4659044183258955776
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bq
	Fn9303(m, b+1280, b+816, b+800, -2091850227)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if 1 < uint64(bs+-1) {
		goto a9
	}
	de = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	df = float64(0)
	if base.F64_gt(de, df)|base.F64_lt(de, df) == 1 {
		goto O
	}
b:
	b0 = ab + 1
	b1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if b0 < b1 {
		ab = b0
		bO = b1
		aV = aV + 8
		goto a6
	}
	goto c
au:
	if e == 72 {
		goto aV
	}
	if e != 195 {
		goto h
	}
	goto t
ba:
	Fn10017(m, 42, 65096)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bp
	goto A
a7:
	if u&4398046511104 != 0 {
		bP = b + 1408
		*(*int64)(unsafe.Add(a, uint32(bP)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bP))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto A
O:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bu
	dG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dH
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bw
	Fn9294(m, b+1248, b+768, b+752, b+736)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	bx = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1288)))
	gH = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if gH != 1 {
		goto bb
	}
	aW = base.I32_wrap_i64(bx)
	if aW == 72 {
		goto bc
	}
	if aW == 81 {
		goto bd
	}
	if aW != 0 {
		goto be
	}
	Fn10017(m, 42, 65096)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	if bs == 0 {
		goto b
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dF
	gF = Fn10003(m, b+784)
	a = m.M
	if gF == 0 {
		goto b
	}
	goto O
bb:
	if bx == 0 {
		goto ba
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d6
	Fn9292(m, b+1408, b+720, b+704, b+688)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	goto b
be:
	dV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d0
	Fn9292(m, b+1408, b+592, b+576, b+560)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	goto b
bd:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if dQ != 1 {
		goto bf
	}
	iq = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	z = iq
bg:
	Q = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	if base.F64_gt(Q, float64(-1)) == 0 {
		goto P
	}
	if base.F64_lt(Q, float64(4.294967296e+09)) == 0 {
		goto P
	}
	ad = base.I32_trunc_sat_f64_u(Q)
bh:
	if base.F64_ne(Q, base.F64_convert_i32_u(ad)) != 0 {
		goto b
	}
	is = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	J = c + base.I32_trunc_sat_f64_u(is)
	bS = *(*int32)(unsafe.Add(a, uint32(J)))
	if bS != -1 {
		ag = bS
		goto B
	}
	gM = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bT = gM - ae + c
	gN = *(*int32)(unsafe.Add(a, uint32(bT)))
	if gN&2147483647 == 2147483646 {
		ag = 0
		goto B
	}
	aJ = float64(0)
	af = *(*int32)(unsafe.Add(a, uint32(bT+-4)))
	if af < 0 {
		h = aJ
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if -1 < aX {
		goto bi
	}
	if af < ae {
		h = aJ
		goto k
	}
	bU = af - ae
	if 0 <= bU {
		bV = bU
		goto Q
	}
	h = aJ
k:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto R
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto R
	}
	ag = base.I32_trunc_sat_f64_s(h)
B:
	if uint32(ag) <= uint32(ad) {
		goto b
	}
	gO = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if base.F64_lt(base.F64_abs(z), float64(9.223372036854776e+18)) == 0 {
		goto bj
	}
	bZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z))
bk:
	*(*uint8)(unsafe.Add(a, uint32(c+gO+ad)+4)) = uint8(bZ)
	goto b
bc:
	ip = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	P = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	if base.F64_gt(P, float64(-1)) == 0 {
		goto S
	}
	if base.F64_lt(P, float64(4.294967296e+09)) == 0 {
		goto S
	}
	ac = base.I32_trunc_sat_f64_u(P)
bl:
	if 2147483646 < uint32(ac) {
		goto T
	}
	if base.F64_ne(P, base.F64_convert_i32_u(ac)) != 0 {
		goto T
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dJ
	Fn10112(m, base.I32_trunc_sat_f64_u(ip), ac, b+608)
	a = m.M
	goto b
S:
	if base.F64_gt(P, float64(0)) != 0 {
		goto bm
	}
	bQ = 0
bn:
	ac = bQ
	goto bl
bm:
	bQ = -1
	goto bn
T:
	dK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dP
	Fn9292(m, b+1408, b+656, b+640, b+624)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	goto b
bf:
	gK = *(*int32)(unsafe.Add(a, uint32(b)+1256))
	if gK != 1 {
		goto bo
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dS
bp:
	ir = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	z = ir
	goto bg
bo:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dU
	Fn9062(m, b+1408, b+672)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	goto bp
P:
	if base.F64_gt(Q, float64(0)) != 0 {
		goto bq
	}
	bR = 0
br:
	ad = bR
	goto bh
bq:
	bR = -1
	goto br
Q:
	h = base.F64_convert_i32_u(bV)
	goto k
bi:
	if af < aX+ae {
		h = aJ
		goto k
	}
	bV = aX
	goto Q
R:
	if base.F64_lt(h, float64(0)) != 0 {
		goto bs
	}
	bW = 2147483647
bt:
	if base.F64_ne(h, h) != 0 {
		goto bu
	}
	bX = bW
bv:
	ag = bX
	goto B
bs:
	bW = -2147483648
	goto bt
bu:
	bX = 0
	goto bv
bj:
	if 9218868437227405311 < base.I64_reinterpret_f64(z)&9223372036854775807 {
		bY = 0
		goto bw
	}
	dg = float64(4.294967296e+09)
	bi = base.F64_copysign(base.F64_sub(z, base.F64_mul(base.F64_trunc(base.F64_mul(z, float64(2.3283064365386963e-10))), dg)), z)
	if base.F64_lt(bi, float64(0)) != 0 {
		goto bx
	}
	dh = bi
by:
	bY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dh))
bw:
	bZ = bY
	goto bk
bx:
	dh = base.F64_add(bi, dg)
	goto by
j:
	cf = p + 1
	if cf < p {
		goto bz
	}
	a0 = cf
bA:
	if a0 < b2 {
		p = a0
		goto aW
	}
	goto h
aY:
	b3 = -1
	goto aZ
x:
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bA
	goto y
N:
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = aK
	bz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bz
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bz
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ed
	Fn9290(m, b+1408, b+1072, b+1056)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ef
	goto a1
a0:
	if v&4398046511104 != 0 {
		b4 = b + 1408
		*(*int64)(unsafe.Add(a, uint32(b4)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b4))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto y
l:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eQ
	goto j
a2:
	if bB == 0 {
		goto aU
	}
	eH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eM
	Fn9292(m, b+1408, b+1040, b+1024, b+1008)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eO
	goto l
a5:
	ez = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eE
	Fn9292(m, b+1408, b+912, b+896, b+880)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eG
	goto l
a4:
	es = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if es != 1 {
		goto bB
	}
	iw = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	A = iw
bC:
	S = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if base.F64_gt(S, float64(-1)) == 0 {
		goto U
	}
	if base.F64_lt(S, float64(4.294967296e+09)) == 0 {
		goto U
	}
	ai = base.I32_trunc_sat_f64_u(S)
bD:
	if base.F64_ne(S, base.F64_convert_i32_u(ai)) != 0 {
		goto V
	}
	iy = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	K = c + base.I32_trunc_sat_f64_u(iy)
	b7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if b7 != -1 {
		al = b7
		goto C
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(K)+8))
	b8 = g5 - aj + c
	g6 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if g6&2147483647 == 2147483646 {
		al = 0
		goto C
	}
	aL = float64(0)
	ak = *(*int32)(unsafe.Add(a, uint32(b8+-4)))
	if ak < 0 {
		i = aL
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if -1 < aZ {
		goto bE
	}
	if ak < aj {
		i = aL
		goto m
	}
	b9 = ak - aj
	if 0 <= b9 {
		ca = b9
		goto W
	}
	i = aL
m:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto X
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto X
	}
	al = base.I32_trunc_sat_f64_s(i)
C:
	if uint32(al) <= uint32(ai) {
		goto V
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if base.F64_lt(base.F64_abs(A), float64(9.223372036854776e+18)) == 0 {
		goto bF
	}
	ce = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
bG:
	*(*uint8)(unsafe.Add(a, uint32(c+g7+ai)+4)) = uint8(ce)
V:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ey
	goto l
a3:
	it = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	R = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if base.F64_gt(R, float64(-1)) == 0 {
		goto Y
	}
	if base.F64_lt(R, float64(4.294967296e+09)) == 0 {
		goto Y
	}
	ah = base.I32_trunc_sat_f64_u(R)
bH:
	if 2147483646 < uint32(ah) {
		goto Z
	}
	if base.F64_ne(R, base.F64_convert_i32_u(ah)) != 0 {
		goto Z
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ej
	Fn10112(m, base.I32_trunc_sat_f64_u(it), ah, b+928)
	a = m.M
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	iu = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	bC = ek
	dj = iu
bI:
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bC
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = dj
	goto l
Y:
	if base.F64_gt(R, float64(0)) != 0 {
		goto bJ
	}
	b5 = 0
bK:
	ah = b5
	goto bH
bJ:
	b5 = -1
	goto bK
Z:
	el = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = eq
	Fn9292(m, b+1408, b+976, b+960, b+944)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	iv = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	bC = er
	dj = iv
	goto bI
bB:
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+1288))
	if g3 != 1 {
		goto bL
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eu
bM:
	ix = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	A = ix
	goto bC
bL:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ew
	Fn9062(m, b+1408, b+992)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	goto bM
U:
	if base.F64_gt(S, float64(0)) != 0 {
		goto bN
	}
	b6 = 0
bO:
	ai = b6
	goto bD
bN:
	b6 = -1
	goto bO
W:
	i = base.F64_convert_i32_u(ca)
	goto m
bE:
	if ak < aZ+aj {
		i = aL
		goto m
	}
	ca = aZ
	goto W
X:
	if base.F64_lt(i, float64(0)) != 0 {
		goto bP
	}
	cb = 2147483647
bQ:
	if base.F64_ne(i, i) != 0 {
		goto bR
	}
	cc = cb
bS:
	al = cc
	goto C
bP:
	cb = -2147483648
	goto bQ
bR:
	cc = 0
	goto bS
bF:
	if 9218868437227405311 < base.I64_reinterpret_f64(A)&9223372036854775807 {
		cd = 0
		goto bT
	}
	dk = float64(4.294967296e+09)
	bj = base.F64_copysign(base.F64_sub(A, base.F64_mul(base.F64_trunc(base.F64_mul(A, float64(2.3283064365386963e-10))), dk)), A)
	if base.F64_lt(bj, float64(0)) != 0 {
		goto bU
	}
	dl = bj
bV:
	cd = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dl))
bT:
	ce = cd
	goto bG
bU:
	dl = base.F64_add(bj, dk)
	goto bV
bz:
	a0 = 2147483647
	goto bA
bW:
	Fn10017(m, 42, 65096)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bD
	goto v
ax:
	if w&4398046511104 != 0 {
		ci = b + 1408
		*(*int64)(unsafe.Add(a, uint32(ci)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ci))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto v
f:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	iA = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	g = fb
	l = iA
	goto d
ay:
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fa
	Fn9290(m, b+1408, b+288, b+272)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	goto f
J:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e6
	Fn9290(m, b+1408, b+192, b+176)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	goto f
bX:
	if base.F64_gt(j, float64(-1)) == 0 {
		goto aa
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto aa
	}
	ao = base.I32_trunc_sat_f64_u(j)
bY:
	dm = float64(0)
	bE = 0
	if base.F64_ne(j, base.F64_convert_i32_u(ao)) != 0 {
		g = bE
		l = dm
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, uint32(r)))
	if cm != -1 {
		a3 = cm
		goto ab
	}
	aM = float64(0)
	hi = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(c+(hi-ap)+-4)))
	if aq < 0 {
		k = aM
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if -1 < a2 {
		goto bZ
	}
	if aq < ap {
		k = aM
		goto n
	}
	cn = aq - ap
	if 0 <= cn {
		co = cn
		goto ac
	}
	k = aM
n:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto ad
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto ad
	}
	a3 = base.I32_trunc_sat_f64_s(k)
ab:
	if uint32(a3) <= uint32(ao) {
		g = bE
		l = dm
		goto d
	}
	hj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(c+hj+ao)+4)))
	g = 1
	l = base.F64_convert_i32_u(hk)
	goto d
K:
	if base.F64_gt(j, float64(0)) != 0 {
		goto b0
	}
	cj = 0
b1:
	E = cj
	goto aA
I:
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eY
	Fn9060(m, b+1408, b+256, b+240)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	goto f
az:
	if e == 81 {
		goto bX
	}
	if base.B2i32(e == 195) == 0 {
		goto J
	}
	goto I
b0:
	cj = -1
	goto b1
L:
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e2
	Fn9290(m, b+1408, b+224, b+208)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	goto f
aB:
	if x&4398046511104 != 0 {
		ck = b + 1408
		*(*int64)(unsafe.Add(a, uint32(ck)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ck))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto f
	}
	g = int64(uint64(x)>>43) & 255
	l = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto d
aa:
	if base.F64_gt(j, float64(0)) != 0 {
		goto b2
	}
	cl = 0
b3:
	ao = cl
	goto bY
b2:
	cl = -1
	goto b3
ac:
	k = base.F64_convert_i32_u(co)
	goto n
bZ:
	if aq < a2+ap {
		k = aM
		goto n
	}
	co = a2
	goto ac
ad:
	if base.F64_lt(k, float64(0)) != 0 {
		goto b4
	}
	cp = 2147483647
b5:
	if base.F64_ne(k, k) != 0 {
		goto b6
	}
	cq = cp
b7:
	a3 = cq
	goto ab
b4:
	cp = -2147483648
	goto b5
b6:
	cq = 0
	goto b7
e:
	cB = an + 1
	cC = *(*int32)(unsafe.Add(a, uint32(am)))
	if cB < cC {
		an = cB
		ch = cC
		a1 = a1 + 8
		goto aw
	}
	goto c
aC:
	if bF == 0 {
		goto bW
	}
	fu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fz
	Fn9292(m, b+1408, b+160, b+144, b+128)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	goto e
aF:
	fo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b))) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ft
	Fn9292(m, b+1408, b+32, b+16, b)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	goto e
aE:
	if g == 1 {
		B = l
		goto b8
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b)+1256))
	if hq != 1 {
		goto b9
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fl
ca:
	iC = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	B = iC
b8:
	U = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	if base.F64_gt(U, float64(-1)) == 0 {
		goto ae
	}
	if base.F64_lt(U, float64(4.294967296e+09)) == 0 {
		goto ae
	}
	as = base.I32_trunc_sat_f64_u(U)
cb:
	if base.F64_ne(U, base.F64_convert_i32_u(as)) != 0 {
		goto e
	}
	iD = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	L = c + base.I32_trunc_sat_f64_u(iD)
	ct = *(*int32)(unsafe.Add(a, uint32(L)))
	if ct != -1 {
		av = ct
		goto D
	}
	hs = *(*int32)(unsafe.Add(a, uint32(L)+4))
	at = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cu = hs - at + c
	ht = *(*int32)(unsafe.Add(a, uint32(cu)))
	if ht&2147483647 == 2147483646 {
		av = 0
		goto D
	}
	aN = float64(0)
	au = *(*int32)(unsafe.Add(a, uint32(cu+-4)))
	if au < 0 {
		n = aN
		goto o
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if -1 < a5 {
		goto cc
	}
	if au < at {
		n = aN
		goto o
	}
	cv = au - at
	if 0 <= cv {
		cw = cv
		goto af
	}
	n = aN
o:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto ag
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto ag
	}
	av = base.I32_trunc_sat_f64_s(n)
D:
	if uint32(av) <= uint32(as) {
		goto e
	}
	hu = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if base.F64_lt(base.F64_abs(B), float64(9.223372036854776e+18)) == 0 {
		goto cd
	}
	cA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B))
ce:
	*(*uint8)(unsafe.Add(a, uint32(c+hu+as)+4)) = uint8(cA)
	goto e
aD:
	iB = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	T = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	if base.F64_gt(T, float64(-1)) == 0 {
		goto ah
	}
	if base.F64_lt(T, float64(4.294967296e+09)) == 0 {
		goto ah
	}
	ar = base.I32_trunc_sat_f64_u(T)
cf:
	if 2147483646 < uint32(ar) {
		goto ai
	}
	if base.F64_ne(T, base.F64_convert_i32_u(ar)) != 0 {
		goto ai
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fd
	Fn10112(m, base.I32_trunc_sat_f64_u(iB), ar, b+48)
	a = m.M
	goto e
ah:
	if base.F64_gt(T, float64(0)) != 0 {
		goto cg
	}
	cr = 0
ch:
	ar = cr
	goto cf
cg:
	cr = -1
	goto ch
ai:
	fe = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fj
	Fn9292(m, b+1408, b+96, b+80, b+64)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	goto e
b9:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fn
	Fn9062(m, b+1408, b+112)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	goto ca
ae:
	if base.F64_gt(U, float64(0)) != 0 {
		goto ci
	}
	cs = 0
cj:
	as = cs
	goto cb
ci:
	cs = -1
	goto cj
af:
	n = base.F64_convert_i32_u(cw)
	goto o
cc:
	if au < a5+at {
		n = aN
		goto o
	}
	cw = a5
	goto af
ag:
	if base.F64_lt(n, float64(0)) != 0 {
		goto ck
	}
	cx = 2147483647
cl:
	if base.F64_ne(n, n) != 0 {
		goto cm
	}
	cy = cx
cn:
	av = cy
	goto D
ck:
	cx = -2147483648
	goto cl
cm:
	cy = 0
	goto cn
cd:
	if 9218868437227405311 < base.I64_reinterpret_f64(B)&9223372036854775807 {
		cz = 0
		goto co
	}
	dn = float64(4.294967296e+09)
	bl = base.F64_copysign(base.F64_sub(B, base.F64_mul(base.F64_trunc(base.F64_mul(B, float64(2.3283064365386963e-10))), dn)), B)
	if base.F64_lt(bl, float64(0)) != 0 {
		goto cp
	}
	do = bl
cq:
	cz = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(do))
co:
	cA = cz
	goto ce
cp:
	do = base.F64_add(bl, dn)
	goto cq
aH:
	hD = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	a6 = hD
	goto aI
w:
	da = 8
	db = F + 1
	if a6 != db {
		ax = ax + 12
		a7 = a7 + da
		a8 = a8 + da
		ay = ay + 20
		F = db
		goto aJ
	}
	goto c
aK:
	hF = 0
	hG = *(*int32)(unsafe.Add(a, _consts[57]))
	hH = *(*int32)(unsafe.Add(a, uint32(c+hG+az*24)+8))
	a9 = c + (ax + hH)
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(a9+16))))
	if hI&4 == hF {
		goto w
	}
	fE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fF
	cF = a9 + 8
	cG = a9 + 17
	goto aL
cr:
	cZ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	fO = int64(*(*uint8)(unsafe.Add(a, uint32(c+(F+cZ+a7&-64)))))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fO
	iG = *(*float64)(unsafe.Add(a, uint32(c+(cZ+cJ))))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = iG
	goto i
aN:
	dp = *(*float64)(unsafe.Add(a, uint32(ba+8)))
	H = int64(*(*uint8)(unsafe.Add(a, uint32(ba+17))))
	if H != 58 {
		goto cs
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = H
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bH
	cN = b + 1408
	hQ = m.G0
	bb = hQ - 16
	m.G0 = bb
	iF = *(*float64)(unsafe.Add(a, uint32(b+496)))
	f = base.I32_trunc_sat_f64_u(iF)
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = f
	cO = *(*int32)(unsafe.Add(a, _consts[0]))
	bc = cO + f
	hR = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cO+hR)+8))
	hS = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if hS != 0 {
		goto g
	}
	if bd != 0 {
		goto ct
	}
	aA = 195
cu:
	cP = *(*int32)(unsafe.Add(a, uint32(bc)))
	aB = cP << (uint(bd) % 32)
	cQ = int32(int64(aB) + int64(int32(4)))
	if uint32(cQ) < 8193 {
		goto cv
	}
	hT = Fn10019(m, cQ, aA)
	a = m.M
	aD = hT
aj:
	hX = 0
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	cT = bf + aD
	*(*int32)(unsafe.Add(a, uint32(cT))) = cP
	if aB == hX {
		goto cw
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bf+f)+4))
	base.MemoryCopy(m, cT+4, bf+hY+12, aB)
cw:
	hZ = 0
	h0 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(h0+f)+8)) = aD
	if f == hZ {
		goto g
	}
	h1 = 0
	cU = *(*int32)(unsafe.Add(a, _consts[50]))
	if cU == h1 {
		goto g
	}
	cV = int32(uint32(f) >> 4)
	if uint32(f) < uint32(cU) {
		goto cx
	}
	h2 = *(*int32)(unsafe.Add(a, _consts[58]))
	cW = int32(uint32(f) >> 5)
	cX = h2 + cW&134217472 + cW&224
	fK = *(*int64)(unsafe.Add(a, uint32(cX)))
	fL = *(*int64)(unsafe.Add(a, uint32(cX)+16))
	if fK&(int64(1)<<(uint(base.I64_extend_i32_u(cV))%64))&(fL^-1) == 0 {
		goto cy
	}
cx:
	h3 = *(*int32)(unsafe.Add(a, _consts[59]))
	h4 = 1
	*(*uint8)(unsafe.Add(a, uint32(h3+int32(uint32(f)>>9)))) = uint8(h4)
cy:
	h5 = *(*int32)(unsafe.Add(a, _consts[27]))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(h5+cV))))
	if cY == 58 {
		goto g
	}
	if cY == 246 {
		goto g
	}
	Fn10053(m, f, 58)
	a = m.M
g:
	if bd != 0 {
		goto cz
	}
	bI = 195
cA:
	*(*int64)(unsafe.Add(a, uint32(cN)+8)) = bI
	h6 = *(*int32)(unsafe.Add(a, _consts[0]))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6+f)+8))
	*(*float64)(unsafe.Add(a, uint32(cN))) = base.F64_convert_i32_u(h7)
	m.G0 = bb + 16
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fN
	goto i
aM:
	cJ = a8 + F&-8
	hK = 0
	hL = *(*int32)(unsafe.Add(a, _consts[57]))
	hM = *(*int32)(unsafe.Add(a, uint32(c+hL+az*24)+8))
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(c+(ax+hM)+16))))
	if hN&1 == hK {
		goto cr
	}
	hO = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cK = hO
	cL = cJ
	goto aO
aP:
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fJ
	Fn9881(m, b+1232, b+528, b+512)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	goto i
cs:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = dp
	goto i
ct:
	aA = 67
	goto cu
cv:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(aB)+int64(int32(11))))>>3))+uint32(_consts[51]))))
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(cR<<1)+uint32(_consts[24]))))
	be = cR * 12
	aC = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[25])))
	hU = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[26])))
	if !(uint32(hU) <= uint32(aC)) {
		*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[25]))) = aC + cS
		hV = *(*int32)(unsafe.Add(a, _consts[27]))
		*(*uint8)(unsafe.Add(a, uint32(hV+int32(uint32(aC)>>4)))) = uint8(aA)
		aD = aC
		goto aj
	}
	hW = Fn10019(m, cS, aA)
	a = m.M
	aD = hW
	goto aj
cz:
	bI = 67
	goto cA
p:
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gs
	goto w
aQ:
	if bJ == 0 {
		goto aG
	}
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gn
	Fn9292(m, b+1408, b+480, b+464, b+448)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gq
	goto p
aT:
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gh
	Fn9292(m, b+1264, b+352, b+336, b+320)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	goto p
aS:
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if f5 != 1 {
		goto cB
	}
	iI = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	C = iI
cC:
	if -1 < N {
		aF = N
		goto cD
	}
	if base.F64_gt(V, float64(0)) != 0 {
		goto cE
	}
	c1 = 0
cF:
	aF = c1
cD:
	if base.F64_ne(V, base.F64_convert_i32_u(aF)) != 0 {
		goto ak
	}
	iK = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	O = c + base.I32_trunc_sat_f64_u(iK)
	c2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if c2 != -1 {
		aI = c2
		goto E
	}
	ic = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(O)+8))
	c3 = ic - aG + c
	id = *(*int32)(unsafe.Add(a, uint32(c3)))
	if id&2147483647 == 2147483646 {
		aI = 0
		goto E
	}
	aO = float64(0)
	aH = *(*int32)(unsafe.Add(a, uint32(c3+-4)))
	if aH < 0 {
		o = aO
		goto q
	}
	bh = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if -1 < bh {
		goto cG
	}
	if aH < aG {
		o = aO
		goto q
	}
	c4 = aH - aG
	if 0 <= c4 {
		c5 = c4
		goto al
	}
	o = aO
q:
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto am
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto am
	}
	aI = base.I32_trunc_sat_f64_s(o)
E:
	if uint32(aI) <= uint32(aF) {
		goto ak
	}
	ie = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if base.F64_lt(base.F64_abs(C), float64(9.223372036854776e+18)) == 0 {
		goto cH
	}
	c9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C))
cI:
	*(*uint8)(unsafe.Add(a, uint32(c+ie+aF)+4)) = uint8(c9)
ak:
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gb
	goto p
aR:
	iH = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	if -1 < N {
		aE = N
		goto cJ
	}
	if base.F64_gt(V, float64(0)) != 0 {
		goto cK
	}
	c0 = 0
cL:
	aE = c0
cJ:
	if 2147483646 < uint32(aE) {
		goto an
	}
	if base.F64_ne(V, base.F64_convert_i32_u(aE)) != 0 {
		goto an
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fS
	Fn10112(m, base.I32_trunc_sat_f64_u(iH), aE, b+368)
	a = m.M
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fU
cM:
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = f4
	goto p
cK:
	c0 = -1
	goto cL
an:
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f0
	Fn9292(m, b+1408, b+416, b+400, b+384)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = f2
	goto cM
cB:
	ia = *(*int32)(unsafe.Add(a, uint32(b)+1320))
	if ia != 1 {
		goto cN
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = f7
cO:
	iJ = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	C = iJ
	goto cC
cN:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f9
	Fn9062(m, b+1408, b+432)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	goto cO
cE:
	c1 = -1
	goto cF
al:
	o = base.F64_convert_i32_u(c5)
	goto q
cG:
	if aH < bh+aG {
		o = aO
		goto q
	}
	c5 = bh
	goto al
am:
	if base.F64_lt(o, float64(0)) != 0 {
		goto cP
	}
	c6 = 2147483647
cQ:
	if base.F64_ne(o, o) != 0 {
		goto cR
	}
	c7 = c6
cS:
	aI = c7
	goto E
cP:
	c6 = -2147483648
	goto cQ
cR:
	c7 = 0
	goto cS
cH:
	if 9218868437227405311 < base.I64_reinterpret_f64(C)&9223372036854775807 {
		c8 = 0
		goto cT
	}
	dq = float64(4.294967296e+09)
	bm = base.F64_copysign(base.F64_sub(C, base.F64_mul(base.F64_trunc(base.F64_mul(C, float64(2.3283064365386963e-10))), dq)), C)
	if base.F64_lt(bm, float64(0)) != 0 {
		goto cU
	}
	dr = bm
cV:
	c8 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dr))
cT:
	c9 = c8
	goto cI
cU:
	dr = base.F64_add(bm, dq)
	goto cV
}
