package p130

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p129"
	"unsafe"
)

func Fn419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var dA, b, dB, dC, dD, dE, dF, dG, aW, c, f, dH, g, ad, dI, aX int32
	var aY, aZ, dJ, dK, a0, h, dL, i, ae, dM, a1, a2, a3, dN, dO, a4 int32
	var j, dP, k, af, dQ, a5, a6, a7, dR, dS, dT, dU, a8, l, dV, n int32
	var ag, dW, a9, ba, bb, dX, dY, bc, o, dZ, p, ah, d0, bd, be, bf int32
	var d1, d2, bg, q, d3, r, ai, d4, bh, bi, bj, d5, d6, bk, s, d7 int32
	var t, aj, d8, bl, bm, bn, d9, ea, eb, ec, bo, u, ed, v, ak, ee int32
	var bp, bq, br, ef, eg, bs, w, eh, x, al, ei, bt, bu, bv, ej, ek int32
	var bw, y, el, z, am, em, bx, by, bz, en, eo, bA, A, ep, B, an int32
	var eq, bB, bC, bD, er, es, et, eu, ev, bE, C, ew, D, ao, ex, bF int32
	var bG, bH, ey, ez, bI, E, eA, F, ap, eB, bJ, bK, bL, eC, eD, bM int32
	var G, eE, H, aq, eF, bN, bO, bP, eG, eH, bQ, I, eI, J, ar, eJ int32
	var bR, bS, bT, eK, eL, bU, K, eM, L, as, eN, bV, bW, bX, eO, eP int32
	var eQ, eR, bY, N, eS, O, at, eT, bZ, b0, b1, eU, eV, eW, b2, P int32
	var eX, Q, au, eY, b3, b4, b5, eZ, e0, b6, R, e1, S, av, e2, b7 int32
	var b8, b9, e3, e4, ca, T, e5, U, aw, e6, cb, cc, cd, e7, e8, ce int32
	var V, e9, W, ax, fa, cf, cg, ch, fb, fc, fd, ci, e, fe, X, ay int32
	var ff, cj, ck, cl, cm, fg, cn, Y, fh, Z, az, fi, co, cp, cq, fj int32
	var fk, fl, fm, fn int32
	var d, cr, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB int64
	var fC, fD, fE, fF, fG, fH, fI, fJ, aA, aB, cs, ct, fK, fL, fM, fN int64
	var fO, fP, cu, cv, fQ, fR, fS, fT, fU, fV, cw, cx, fW, fX, cy, fY int64
	var fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, aC, aD, cz, cA, ga int64
	var gb, gc, gd, ge, gf, cB, cC, gg, gh, gi, gj, gk, gl, gm, gn, aE int64
	var aF, cD, cE, gp, gq, gr, gs, gt, gu, gv, gw, cF, cG, gx, gy, cH int64
	var cI, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, cJ, cK, gJ, gK, gL int64
	var gM, gN, gO, gP, gQ, aG, aH, cL, cM, gR, gS, gT, gU, gV, gW, cN int64
	var cO, gX, gY, gZ, g0, g1, g2, g3, g4, cP, cQ, g5, g6, cR, cS, cT int64
	var cU, aa, cV, cW, g7, g8, g9, ha, cX, hb, hc, hd, he, hf, hg, cY int64
	var cZ, hh, hi, hj, hk, hl, hm, hn, ho, aI, aJ, c0, c1, hp, hq, hr int64
	var hs, ht, hu, c2, c3, hv, hw, hx, hy, hz, hA, hB, hC, aK, aL, c4 int64
	var c5, ab, c6, c7, hD, hE, hF, hG, hH, hI, hJ, hK, aM, aN, c8, c9 int64
	var hL, hM, da, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, aO int64
	var aP, db, dc, hZ, h0, dd, h1, h2, h3, h4, h5, h6, h7, h8, aQ, aR int64
	var de, df, h9, ia, ib, ic, id, ie, dg, dh, ig, ih, ii, ij, ik, il int64
	var im, in, aS, aT, di, dj, ac, dk, dl, io, ip, iq, ir, is, it, dm int64
	var dn, iu, iv, iw, do, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, aU int64
	var aV, dp, dq, iH, iI, iJ, iK, dr int64
	var iL, iM, iN, iO, iP, iQ, iR, ds, dt, iS, iT, iU, iV, iW, iX, iY float64
	var iZ, i0, i1, i2, i3, i4, i5, i6, i7, du, dv, i8, i9, ja, jb, jc float64
	var jd, je, jf, jg, jh, dw, dx, ji, jj, dy, dz, jk, jl, jm, jn, jo float64
	var jp, jq, jr, js, jt, ju, jv float64
	dA = m.G0
	b = dA - 4112
	m.G0 = b
	if 33030144 <= uint32(b+2048) {
		goto f
	}
	dB = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dB-(b+2048)) < 131073 {
		goto f
	}
	Fn8678(m, b+2048)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = d
	cr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if cr == d {
		goto g
	}
	if cr != 7 {
		goto J
	}
	iL = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(iL) == 0 {
		goto g
	}
J:
	fo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fp
	Fn10157(m, b+2016, b+1632, 173568, 3862968)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ft
	Fn10157(m, b+1984, b+1616, 128088, 3863040)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fx
	Fn10157(m, b+1952, b+1600, 153848, 3863112)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fB
	Fn10157(m, b+1920, b+1584, 127912, 3863184)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = fF
	aW = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	iM = *(*float64)(unsafe.Add(a, uint32(l3)))
	fG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fG == 7 {
		goto K
	}
	f = aW
L:
	if f == 0 {
		g = aW
		goto M
	}
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = dH
M:
	if g == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[2])))
	if int32(uint32(ad)>>16) != g {
		goto h
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	aX = c + dI
	aY = ad & 65535
	aZ = aY << 3
	fH = int64(*(*uint8)(unsafe.Add(a, uint32(aX+aY+aZ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fH
	iN = *(*float64)(unsafe.Add(a, uint32(aX+aZ+ad&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = iN
N:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aA
	cs = 4638355772470722560
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = cs
	ct = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aB
	fK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cs
	Fn9870(m, b+4096, b+1552, b+1536, b+1520)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	a0 = 0
	iO = *(*float64)(unsafe.Add(a, uint32(l3)))
	fM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fM == 7 {
		goto O
	}
	h = a0
P:
	if h == 0 {
		i = a0
		goto Q
	}
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = dL
Q:
	if i == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[5])))
	if int32(uint32(ae)>>16) != i {
		goto i
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	a1 = c + dM
	a2 = ae & 65535
	a3 = a2 << 3
	fN = int64(*(*uint8)(unsafe.Add(a, uint32(a1+a2+a3&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fN
	iP = *(*float64)(unsafe.Add(a, uint32(a1+a3+ae&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = iP
R:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cu
	fQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fR
	Fn9881(m, b+1904, b+1488, b+1472)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	a4 = 0
	iQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	fS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fS == 7 {
		goto S
	}
	j = a4
T:
	if j == 0 {
		k = a4
		goto U
	}
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = dP
U:
	if k == 0 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[6])))
	if int32(uint32(af)>>16) != k {
		goto j
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	a5 = c + dQ
	a6 = af & 65535
	a7 = a6 << 3
	fT = int64(*(*uint8)(unsafe.Add(a, uint32(a5+a6+a7&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fT
	iR = *(*float64)(unsafe.Add(a, uint32(a5+a7+af&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = iR
V:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cw
	fW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fX
	Fn9881(m, b+4096, b+1440, b+1424)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	if 1 < uint64(cy+-1) {
		goto W
	}
	ds = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	dt = float64(0)
	if base.F64_gt(ds, dt)|base.F64_lt(ds, dt) == 1 {
		goto k
	}
b:
	gi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gj
	bg = 0
	iW = *(*float64)(unsafe.Add(a, uint32(l3)))
	gk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gk == 7 {
		goto X
	}
	q = bg
Y:
	if q == 0 {
		r = bg
		goto Z
	}
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = d3
Z:
	if r == 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[7])))
	if int32(uint32(ai)>>16) != r {
		goto l
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	bh = c + d4
	bi = ai & 65535
	bj = bi << 3
	gl = int64(*(*uint8)(unsafe.Add(a, uint32(bh+bi+bj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gl
	iX = *(*float64)(unsafe.Add(a, uint32(bh+bj+ai&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = iX
aa:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aE
	cD = 4636103972657037312
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cD
	cE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aF
	gp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cD
	Fn9870(m, b+4096, b+1232, b+1216, b+1200)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	gr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gs
	bk = 0
	iY = *(*float64)(unsafe.Add(a, uint32(l3)))
	gt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gt == 7 {
		goto ab
	}
	s = bk
ac:
	if s == 0 {
		t = bk
		goto ad
	}
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = d7
ad:
	if t == 0 {
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[8])))
	if int32(uint32(aj)>>16) != t {
		goto m
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	bl = c + d8
	bm = aj & 65535
	bn = bm << 3
	gu = int64(*(*uint8)(unsafe.Add(a, uint32(bl+bm+bn&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gu
	iZ = *(*float64)(unsafe.Add(a, uint32(bl+bn+aj&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = iZ
ae:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cF
	gx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gy
	Fn10157(m, b+4096, b+1168, 172984, 3863832)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cH
	Fn10157(m, b+1888, b+1152, 368, 3863904)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gC = *(*int64)(unsafe.Add(a, uint32(l3)))
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gB
	Fn9870(m, b+4096, b+1136, b+1120, b+1104)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	bo = 0
	i0 = *(*float64)(unsafe.Add(a, uint32(l3)))
	gF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gF == 7 {
		goto af
	}
	u = bo
ag:
	if u == 0 {
		v = bo
		goto ah
	}
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = ed
ah:
	if v == 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[9])))
	if int32(uint32(ak)>>16) != v {
		goto n
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	bp = c + ee
	bq = ak & 65535
	br = bq << 3
	gG = int64(*(*uint8)(unsafe.Add(a, uint32(bp+bq+br&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gG
	i1 = *(*float64)(unsafe.Add(a, uint32(bp+br+ak&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = i1
ai:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cJ
	gJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gK
	Fn9881(m, b+4096, b+1072, b+1056)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	gL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gM
	bs = 0
	i2 = *(*float64)(unsafe.Add(a, uint32(l3)))
	gN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gN == 7 {
		goto aj
	}
	w = bs
ak:
	if w == 0 {
		x = bs
		goto al
	}
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = eh
al:
	if x == 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[10])))
	if int32(uint32(al)>>16) != x {
		goto o
	}
	ei = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	bt = c + ei
	bu = al & 65535
	bv = bu << 3
	gO = int64(*(*uint8)(unsafe.Add(a, uint32(bt+bu+bv&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gO
	i3 = *(*float64)(unsafe.Add(a, uint32(bt+bv+al&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = i3
am:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aG
	cL = 4683250481500258304
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cL
	cM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aH
	gR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gS
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cL
	Fn9870(m, b+4096, b+1024, b+1008, b+992)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	bw = 0
	i4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	gT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gT == 7 {
		goto an
	}
	y = bw
ao:
	if y == 0 {
		z = bw
		goto ap
	}
	el = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = el
ap:
	if z == 0 {
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[11])))
	if int32(uint32(am)>>16) != z {
		goto p
	}
	em = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	bx = c + em
	by = am & 65535
	bz = by << 3
	gU = int64(*(*uint8)(unsafe.Add(a, uint32(bx+by+bz&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gU
	i5 = *(*float64)(unsafe.Add(a, uint32(bx+bz+am&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = i5
aq:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cN
	gX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gY
	Fn9881(m, b+4096, b+960, b+944)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = g0
	bA = 0
	i6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	g1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if g1 == 7 {
		goto ar
	}
	A = bA
as:
	if A == 0 {
		B = bA
		goto at
	}
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = ep
at:
	if B == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[12])))
	if int32(uint32(an)>>16) != B {
		goto q
	}
	eq = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	bB = c + eq
	bC = an & 65535
	bD = bC << 3
	g2 = int64(*(*uint8)(unsafe.Add(a, uint32(bB+bC+bD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g2
	i7 = *(*float64)(unsafe.Add(a, uint32(bB+bD+an&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = i7
au:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cP
	g5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = g6
	Fn10157(m, b+4096, b+912, 172984, 3864264)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cR
	Fn10157(m, b+4096, b+896, 177168, 3864336)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cU
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aa
	cV = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cV
	cW = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cW
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cW
	Fn9933(m, b+4096, b+880, b+864, b+848, b+832, b+816)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	if 1 < uint64(cX+-1) {
		goto av
	}
	du = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	dv = float64(0)
	if base.F64_gt(du, dv)|base.F64_lt(du, dv) == 1 {
		goto r
	}
c:
	hF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = hG
	bU = 0
	jg = *(*float64)(unsafe.Add(a, uint32(l3)))
	hH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hH == 7 {
		goto aw
	}
	K = bU
ax:
	if K == 0 {
		L = bU
		goto ay
	}
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(c+K)+6)))
	L = eM
ay:
	if L == 0 {
		goto s
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+L<<2&28)+uint32(_consts[13])))
	if int32(uint32(as)>>16) != L {
		goto s
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c+K)+12))
	bV = c + eN
	bW = as & 65535
	bX = bW << 3
	hI = int64(*(*uint8)(unsafe.Add(a, uint32(bV+bW+bX&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hI
	jh = *(*float64)(unsafe.Add(a, uint32(bV+bX+as&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = jh
az:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aM
	c8 = 4636244710145392640
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = c8
	c9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aN
	hL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c8
	Fn9870(m, b+4096, b+512, b+496, b+480)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	if 1 < uint64(da+-1) {
		goto aA
	}
	dw = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	dx = float64(0)
	if base.F64_gt(dw, dx)|base.F64_lt(dw, dx) == 1 {
		goto t
	}
d:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if 1 < uint64(dd+-1) {
		goto aB
	}
	dy = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	dz = float64(0)
	if base.F64_gt(dy, dz)|base.F64_lt(dy, dz) == 1 {
		goto u
	}
e:
	ce = 0
	jq = *(*float64)(unsafe.Add(a, uint32(l3)))
	iq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if iq == 7 {
		goto aC
	}
	V = ce
aD:
	if V == 0 {
		W = ce
		goto aE
	}
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+V)+6)))
	W = e9
aE:
	if W == 0 {
		goto v
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+W<<2&28)+uint32(_consts[14])))
	if int32(uint32(ax)>>16) != W {
		goto v
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c+V)+12))
	cf = c + fa
	cg = ax & 65535
	ch = cg << 3
	ir = int64(*(*uint8)(unsafe.Add(a, uint32(cf+cg+ch&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ir
	jr = *(*float64)(unsafe.Add(a, uint32(cf+ch+ax&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = jr
aF:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dm
	iu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iv
	Fn9881(m, b+4096, b+112, b+96)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fd == 0 {
		goto aG
	}
	ci = 0
	js = *(*float64)(unsafe.Add(a, uint32(l3)))
	iw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if iw == 7 {
		goto aH
	}
	e = ci
aI:
	if e == 0 {
		X = ci
		goto aJ
	}
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	X = fe
aJ:
	if X == 0 {
		goto w
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+X<<2&28)+uint32(_consts[15])))
	if int32(uint32(ay)>>16) != X {
		goto w
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	ff = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	cj = c + ff
	ck = ay & 65535
	cl = 3
	cm = ck << (uint(cl) % 32)
	jt = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	*(*float64)(unsafe.Add(a, uint32(cj+cm+ay&65528)+8)) = jt
	*(*uint8)(unsafe.Add(a, uint32(cj+ck+cm&524224))) = uint8(do)
	if uint32(base.I32_wrap_i64(do)) < uint32(cl) {
		goto x
	}
	Fn10056(m, e)
	a = m.M
x:
	iB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = iC
	cn = 0
	ju = *(*float64)(unsafe.Add(a, uint32(l3)))
	iD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if iD == 7 {
		goto aK
	}
	Y = cn
aL:
	if Y == 0 {
		Z = cn
		goto aM
	}
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(c+Y)+6)))
	Z = fh
aM:
	if Z == 0 {
		goto y
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+Z<<2&28)+uint32(_consts[16])))
	if int32(uint32(az)>>16) != Z {
		goto y
	}
	fi = *(*int32)(unsafe.Add(a, uint32(c+Y)+12))
	co = c + fi
	cp = az & 65535
	cq = cp << 3
	iE = int64(*(*uint8)(unsafe.Add(a, uint32(co+cp+cq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iE
	jv = *(*float64)(unsafe.Add(a, uint32(co+cq+az&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = jv
aN:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aU
	dp = 4638496509959077888
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dp
	dq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aV
	iH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iI
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dq
	*(*int64)(unsafe.Add(a, uint32(b))) = dp
	Fn9870(m, b+4096, b+32, b+16, b)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fl == 0 {
		goto aO
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iK
aP:
	m.G0 = b + 4112
	return
a:
	return
aG:
	Fn10017(m, 42, 96824)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96968)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	f = base.I32_trunc_sat_f64_u(iM)
	goto L
h:
	fI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fJ
	Fn9162(m, b+4096, b+1568, 444056, 3863256)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto N
O:
	h = base.I32_trunc_sat_f64_u(iO)
	goto P
i:
	fO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fP
	Fn9162(m, b+4096, b+1504, 444096, 3863328)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto R
S:
	j = base.I32_trunc_sat_f64_u(iQ)
	goto T
j:
	fU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fV
	Fn9162(m, b+4096, b+1456, 444040, 3863400)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto V
k:
	f0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = f3
	Fn420(m, b+4096, b+1392, b+1376)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = f5
	a8 = 0
	iS = *(*float64)(unsafe.Add(a, uint32(l3)))
	f6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if f6 == 7 {
		goto aQ
	}
	l = a8
aR:
	if l == 0 {
		n = a8
		goto aS
	}
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = dV
aS:
	if n == 0 {
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[17])))
	if int32(uint32(ag)>>16) != n {
		goto z
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	a9 = c + dW
	ba = ag & 65535
	bb = ba << 3
	f7 = int64(*(*uint8)(unsafe.Add(a, uint32(a9+ba+bb&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f7
	iT = *(*float64)(unsafe.Add(a, uint32(a9+bb+ag&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = iT
aT:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aC
	cz = 4684526189866385408
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = cz
	cA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aD
	ga = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cz
	Fn9870(m, b+4096, b+1344, b+1328, b+1312)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bc = 0
	iU = *(*float64)(unsafe.Add(a, uint32(l3)))
	gc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gc == 7 {
		goto aU
	}
	o = bc
aV:
	if o == 0 {
		p = bc
		goto aW
	}
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = dZ
aW:
	if p == 0 {
		goto A
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[18])))
	if int32(uint32(ah)>>16) != p {
		goto A
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	bd = c + d0
	be = ah & 65535
	bf = be << 3
	gd = int64(*(*uint8)(unsafe.Add(a, uint32(bd+be+bf&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gd
	iV = *(*float64)(unsafe.Add(a, uint32(bd+bf+ah&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = iV
aX:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cB
	gg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gh
	Fn9881(m, b+4096, b+1280, b+1264)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto b
W:
	if cy == 0 {
		goto b
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fZ
	dT = Fn10003(m, b+1408)
	a = m.M
	if dT == 0 {
		goto b
	}
	goto k
aQ:
	l = base.I32_trunc_sat_f64_u(iS)
	goto aR
z:
	f8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = f9
	Fn9162(m, b+4096, b+1360, 444072, 3863544)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto aT
aU:
	o = base.I32_trunc_sat_f64_u(iU)
	goto aV
A:
	ge = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gf
	Fn9162(m, b+4096, b+1296, 444040, 3863616)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto aX
X:
	q = base.I32_trunc_sat_f64_u(iW)
	goto Y
l:
	gm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gn
	Fn9162(m, b+4096, b+1248, 444056, 3863688)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto aa
ab:
	s = base.I32_trunc_sat_f64_u(iY)
	goto ac
m:
	gv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gw
	Fn9162(m, b+4096, b+1184, 444072, 3863760)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto ae
af:
	u = base.I32_trunc_sat_f64_u(i0)
	goto ag
n:
	gH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gI
	Fn9162(m, b+4096, b+1088, 444040, 3863976)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto ai
aj:
	w = base.I32_trunc_sat_f64_u(i2)
	goto ak
o:
	gP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gQ
	Fn9162(m, b+4096, b+1040, 444072, 3864048)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	goto am
an:
	y = base.I32_trunc_sat_f64_u(i4)
	goto ao
p:
	gV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gW
	Fn9162(m, b+4096, b+976, 444040, 3864120)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	goto aq
ar:
	A = base.I32_trunc_sat_f64_u(i6)
	goto as
q:
	g3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = g4
	Fn9162(m, b+4096, b+928, 443768, 3864192)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	goto au
r:
	bE = 0
	i8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	hd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hd == 7 {
		goto aY
	}
	C = bE
aZ:
	if C == 0 {
		D = bE
		goto a0
	}
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = ew
a0:
	if D == 0 {
		goto B
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[19])))
	if int32(uint32(ao)>>16) != D {
		goto B
	}
	ex = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	bF = c + ex
	bG = ao & 65535
	bH = bG << 3
	he = int64(*(*uint8)(unsafe.Add(a, uint32(bF+bG+bH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = he
	i9 = *(*float64)(unsafe.Add(a, uint32(bF+bH+ao&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = i9
a1:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cY
	hh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hi
	Fn9881(m, b+4096, b+768, b+752)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	hj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = hk
	bI = 0
	ja = *(*float64)(unsafe.Add(a, uint32(l3)))
	hl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hl == 7 {
		goto a2
	}
	E = bI
a3:
	if E == 0 {
		F = bI
		goto a4
	}
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = eA
a4:
	if F == 0 {
		goto C
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[20])))
	if int32(uint32(ap)>>16) != F {
		goto C
	}
	eB = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	bJ = c + eB
	bK = ap & 65535
	bL = bK << 3
	hm = int64(*(*uint8)(unsafe.Add(a, uint32(bJ+bK+bL&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hm
	jb = *(*float64)(unsafe.Add(a, uint32(bJ+bL+ap&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = jb
a5:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aI
	c0 = 4687769474290417664
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = c0
	c1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aJ
	hp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c0
	Fn9870(m, b+4096, b+720, b+704, b+688)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	bM = 0
	jc = *(*float64)(unsafe.Add(a, uint32(l3)))
	hr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hr == 7 {
		goto a6
	}
	G = bM
a7:
	if G == 0 {
		H = bM
		goto a8
	}
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(c+G)+6)))
	H = eE
a8:
	if H == 0 {
		goto D
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[21])))
	if int32(uint32(aq)>>16) != H {
		goto D
	}
	eF = *(*int32)(unsafe.Add(a, uint32(c+G)+12))
	bN = c + eF
	bO = aq & 65535
	bP = bO << 3
	hs = int64(*(*uint8)(unsafe.Add(a, uint32(bN+bO+bP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hs
	jd = *(*float64)(unsafe.Add(a, uint32(bN+bP+aq&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = jd
a9:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c2
	hv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hw
	Fn9881(m, b+4096, b+656, b+640)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	hx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = hy
	bQ = 0
	je = *(*float64)(unsafe.Add(a, uint32(l3)))
	hz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hz == 7 {
		goto ba
	}
	I = bQ
bb:
	if I == 0 {
		J = bQ
		goto bc
	}
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(c+I)+6)))
	J = eI
bc:
	if J == 0 {
		goto E
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[22])))
	if int32(uint32(ar)>>16) != J {
		goto E
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c+I)+12))
	bR = c + eJ
	bS = ar & 65535
	bT = bS << 3
	hA = int64(*(*uint8)(unsafe.Add(a, uint32(bR+bS+bT&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hA
	jf = *(*float64)(unsafe.Add(a, uint32(bR+bT+ar&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = jf
bd:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aK
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = c5
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ab
	c6 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = c6
	c7 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aL
	hD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c6
	Fn9933(m, b+4096, b+608, b+592, b+576, b+560, b+544)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	goto c
av:
	if cX == 0 {
		goto c
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hc
	ev = Fn10003(m, b+800)
	a = m.M
	if ev == 0 {
		goto c
	}
	goto r
aY:
	C = base.I32_trunc_sat_f64_u(i8)
	goto aZ
B:
	hf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hg
	Fn9162(m, b+4096, b+784, 444040, 3864408)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	goto a1
a2:
	E = base.I32_trunc_sat_f64_u(ja)
	goto a3
C:
	hn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ho
	Fn9162(m, b+4096, b+736, 444072, 3864480)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto a5
a6:
	G = base.I32_trunc_sat_f64_u(jc)
	goto a7
D:
	ht = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hu
	Fn9162(m, b+4096, b+672, 444040, 3864552)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto a9
ba:
	I = base.I32_trunc_sat_f64_u(je)
	goto bb
E:
	hB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hC
	Fn9162(m, b+4096, b+624, 443768, 3864624)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto bd
aw:
	K = base.I32_trunc_sat_f64_u(jg)
	goto ax
s:
	hJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hK
	Fn9162(m, b+4096, b+528, 444056, 3864696)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto az
t:
	hP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hS
	Fn420(m, b+4096, b+448, b+432)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	hT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = hU
	bY = 0
	ji = *(*float64)(unsafe.Add(a, uint32(l3)))
	hV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hV == 7 {
		goto be
	}
	N = bY
bf:
	if N == 0 {
		O = bY
		goto bg
	}
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(c+N)+6)))
	O = eS
bg:
	if O == 0 {
		goto F
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+O<<2&28)+uint32(_consts[23])))
	if int32(uint32(at)>>16) != O {
		goto F
	}
	eT = *(*int32)(unsafe.Add(a, uint32(c+N)+12))
	bZ = c + eT
	b0 = at & 65535
	b1 = b0 << 3
	hW = int64(*(*uint8)(unsafe.Add(a, uint32(bZ+b0+b1&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hW
	jj = *(*float64)(unsafe.Add(a, uint32(bZ+b1+at&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = jj
bh:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aO
	db = 4634063279075885056
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = db
	dc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aP
	hZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = db
	Fn9870(m, b+4096, b+400, b+384, b+368)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	goto d
aA:
	if da == 0 {
		goto d
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hO
	eQ = Fn10003(m, b+464)
	a = m.M
	if eQ == 0 {
		goto d
	}
	goto t
be:
	N = base.I32_trunc_sat_f64_u(ji)
	goto bf
F:
	hX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hY
	Fn9162(m, b+4096, b+416, 444056, 3864768)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	goto bh
u:
	h3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = h4
	b2 = 0
	jk = *(*float64)(unsafe.Add(a, uint32(l3)))
	h5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if h5 == 7 {
		goto bi
	}
	P = b2
bj:
	if P == 0 {
		Q = b2
		goto bk
	}
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(c+P)+6)))
	Q = eX
bk:
	if Q == 0 {
		goto G
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+Q<<2&28)+uint32(_consts[24])))
	if int32(uint32(au)>>16) != Q {
		goto G
	}
	eY = *(*int32)(unsafe.Add(a, uint32(c+P)+12))
	b3 = c + eY
	b4 = au & 65535
	b5 = b4 << 3
	h6 = int64(*(*uint8)(unsafe.Add(a, uint32(b3+b4+b5&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h6
	jl = *(*float64)(unsafe.Add(a, uint32(b3+b5+au&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = jl
bl:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aQ
	de = 4633359591634108416
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = de
	df = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aR
	h9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = de
	Fn9870(m, b+4096, b+320, b+304, b+288)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	b6 = 0
	jm = *(*float64)(unsafe.Add(a, uint32(l3)))
	ib = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ib == 7 {
		goto bm
	}
	R = b6
bn:
	if R == 0 {
		S = b6
		goto bo
	}
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+R)+6)))
	S = e1
bo:
	if S == 0 {
		goto H
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+S<<2&28)+uint32(_consts[25])))
	if int32(uint32(av)>>16) != S {
		goto H
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(c+R)+12))
	b7 = c + e2
	b8 = av & 65535
	b9 = b8 << 3
	ic = int64(*(*uint8)(unsafe.Add(a, uint32(b7+b8+b9&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ic
	jn = *(*float64)(unsafe.Add(a, uint32(b7+b9+av&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = jn
bp:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dg
	ig = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ih
	Fn9881(m, b+4096, b+256, b+240)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	ii = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ij
	ca = 0
	jo = *(*float64)(unsafe.Add(a, uint32(l3)))
	ik = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ik == 7 {
		goto bq
	}
	T = ca
br:
	if T == 0 {
		U = ca
		goto bs
	}
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+T)+6)))
	U = e5
bs:
	if U == 0 {
		goto I
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+U<<2&28)+uint32(_consts[26])))
	if int32(uint32(aw)>>16) != U {
		goto I
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(c+T)+12))
	cb = c + e6
	cc = aw & 65535
	cd = cc << 3
	il = int64(*(*uint8)(unsafe.Add(a, uint32(cb+cc+cd&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = il
	jp = *(*float64)(unsafe.Add(a, uint32(cb+cd+aw&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = jp
bt:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aS
	di = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = dj
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ac
	dk = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dk
	dl = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aT
	io = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ip
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dk
	Fn9933(m, b+4096, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	goto e
aB:
	if dd == 0 {
		goto e
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h2
	eW = Fn10003(m, b+352)
	a = m.M
	if eW == 0 {
		goto e
	}
	goto u
bi:
	P = base.I32_trunc_sat_f64_u(jk)
	goto bj
G:
	h7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = h8
	Fn9162(m, b+4096, b+336, 444056, 3864840)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto bl
bm:
	R = base.I32_trunc_sat_f64_u(jm)
	goto bn
H:
	id = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ie
	Fn9162(m, b+4096, b+272, 444040, 3864912)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	goto bp
bq:
	T = base.I32_trunc_sat_f64_u(jo)
	goto br
I:
	im = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = im
	in = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = in
	Fn9162(m, b+4096, b+224, 443768, 3864984)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	goto bt
aC:
	V = base.I32_trunc_sat_f64_u(jq)
	goto aD
v:
	is = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = is
	it = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = it
	Fn9162(m, b+4096, b+128, 444040, 3865056)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	goto aF
aH:
	e = base.I32_trunc_sat_f64_u(js)
	goto aI
w:
	ix = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iA
	Fn9166(m, b+4096, b+80, 444168, b+64, 3865128, 1)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	goto x
aK:
	Y = base.I32_trunc_sat_f64_u(ju)
	goto aL
y:
	iF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iG
	Fn9162(m, b+4096, b+48, 444056, 3865200)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	goto aN
aO:
	dr = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dr
	*(*int64)(unsafe.Add(a, uint32(l0))) = dr
	goto aP
}
func Fn1492(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cg, b, ch, ci, e, c, cj, ck, cl, cm, cn, co, cp, B, i, cq int32
	var C, cr, cs, ct, cu, D, cv, cw, cx, cy, cz, E, j, cA, k, s int32
	var cB, F, G, H, cC, cD, I, l, cE, n, t, cF, J, K, L, cG int32
	var N, o, cH, O, cI, cJ, cK, P, p, cL, q, u, cM, Q, R, S int32
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, T, cW, U, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, c7, V, c8, W, c9, da, db, dc, dd, de int32
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du int32
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, X, g, dH, Y int32
	var dI, dJ, dK int32
	var d, Z, aa, dL, dM, ab, ac, dN, dO, ad, ae, dP, dQ, af, ag, dR int64
	var dS, ah, ai, dT, dU, aj, ak, dV, dW, al, am, dX, dY, dZ, d0, an int64
	var d1, d2, d3, ao, ap, d4, d5, aq, d6, ar, d7, d8, d9, as, at, ea int64
	var eb, ec, ed, au, av, aw, ax, ay, ee, ef, eg, eh, ei, az, aA, ej int64
	var ek, aB, aC, el, em, en, aD, aE, aF, r, aG, aH, eo, ep, eq, aI int64
	var er, es, et, eu, ev, ew, aJ, ex, ey, ez, eA, eB, eC, eD, eE, eF int64
	var eG, eH, aK, eI, eJ, eK, aL, aM, aN, eL, eM, eN, aO, eO, eP, eQ int64
	var aP, eR, eS, aQ, aR, eT, eU, eV, eW, eX, aS, eY, eZ, aT, e0, e1 int64
	var e2, aU, e3, aV, e4, e5, e6, aW, aX, e7, e8, e9, fa, fb, fc, fd int64
	var fe, aY, aZ, a0, ff, fg, fh, fi, a1, fj, v, w, a2, a3, a4, a5 int64
	var a6, fk, fl, fm, a7, fn, fo, fp, fq, fr, a8, fs, ft, a9, fu, fv int64
	var fw, ba, fx, bb, fy, fz, fA, bc, bd, fB, fC, fD, fE, fF, fG, fH int64
	var fI, be, bf, bg, fJ, fK, fL, fM, bh, fN, bi, fO, x, y, bj, bk int64
	var bl, bm, bn, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, bo, f0 int64
	var f1, f2, f3, bp, f4, bq, f5, f6, br, f7, f8, f9, ga, bs, gb, gc int64
	var gd, bt, bu, bv, bw, ge, gf, gg, gh, gi, gj, gk, gl, bx, by, bz int64
	var bA, gm, bB, gn, gp, bC, gq, bD, bE, bF, bG, gr, gs, bH, gt, gu int64
	var bI, bJ, bK, gv, gw, gx, gy, bL, gz, bM, bN, gA, bO, gB, gC, gD int64
	var bP, bQ, gE, gF, gG, gH, gI, gJ, gK, gL, bR, gM, z, A, bS, bT int64
	var gN, gO, bU, gP, bV, bW, gQ, bX, bY, gR, gS, gT, gU, gV, gW, gX int64
	var gY, gZ, g0, g1 int64
	var h, f, g2, g3, g4, g5, g6, g7, g8, g9, bZ, ha, hb, b0, hc, hd float64
	var he, b1, hf, hg, hh, b2, b3, hi, b4, b5, hj, hk, hl, hm, hn, ho float64
	var hp, b6, b7, hq, hr, hs, ht, hu, hv, hw, b8, b9, hx, ca, cb, hy float64
	var hz, hA, hB, cc, cd, hC, ce, cf, hD, hE, hF, hG, hH, hI, hJ, hK float64
	cg = m.G0
	b = cg - 5088
	m.G0 = b
	if 33030144 <= uint32(b+3024) {
		goto g
	}
	ch = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ch-(b+3024)) < 131073 {
		goto g
	}
	Fn8678(m, b+3024)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
g:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = d
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	c = e + l1
	h = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = h
	f = base.F64_convert_i32_u(l1)
	if Z != 1 {
		goto p
	}
	if base.F64_eq(h, float64(68)) != 0 {
		goto q
	}
	if base.F64_eq(h, float64(80)) != 0 {
		goto r
	}
	if base.F64_eq(h, float64(127)) != 0 {
		goto s
	}
	if base.F64_eq(h, float64(113)) != 0 {
		goto t
	}
p:
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = aa
	dL = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dM
	ab = 4636807660098813952
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aa
	cj = Fn10154(m, b+2176, b+2160)
	a = m.M
	if cj != 0 {
		goto u
	}
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = ac
	dN = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = dO
	ad = 4634978072750194688
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ac
	ck = Fn10154(m, b+2096, b+2080)
	a = m.M
	if ck != 0 {
		goto d
	}
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = ae
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = dQ
	af = 4634907704006017024
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ae
	cl = Fn10154(m, b+2064, b+2048)
	a = m.M
	if cl != 0 {
		goto d
	}
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = ag
	dR = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dS
	ah = 4637300241308057600
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ag
	cm = Fn10154(m, b+1568, b+1552)
	a = m.M
	if cm != 0 {
		goto v
	}
	ai = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = ai
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dU
	aj = 4636526185122103296
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ai
	cn = Fn10154(m, b+1200, b+1184)
	a = m.M
	if cn != 0 {
		goto w
	}
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ak
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dW
	al = 4638777984935788544
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ak
	co = Fn10154(m, b+816, b+800)
	a = m.M
	if co == 0 {
		goto f
	}
	g2 = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = g2
	am = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = am
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dX
	Fn10155(m, b+2976, b+784, 307800, 3550056, 1)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = f
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = dZ
	d0 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	g3 = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = g3
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = d0
	B = 2
	Fn9120(m, b+2912, B)
	a = m.M
	g4 = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	i = e + base.I32_trunc_sat_f64_u(g4)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4607182418800017408
	cq = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(cq)
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	if C != 0 {
		goto x
	}
	cr = Fn10115(m, 308376)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_convert_i32_u(cr)
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = an
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d3
	Fn9394(m, b+5072, b+768, 2224176, b+752)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
y:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fZ
	Fn9876(m, b+2768, b+736, b+720, b+704, b+688)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	if 1 < uint64(bo+-1) {
		goto z
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	b9 = float64(0)
	if base.F64_gt(b8, b9)|base.F64_lt(b8, b9) == 1 {
		goto h
	}
f:
	hx = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = hx
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bp
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f4
	Fn1472(m, b+5072, b+656)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	if 1 < uint64(bq+-1) {
		goto A
	}
	ca = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	cb = float64(0)
	if base.F64_gt(ca, cb)|base.F64_lt(ca, cb) != 1 {
		goto c
	}
B:
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = f
	br = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	hy = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = br
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f7
	Fn10155(m, b+2944, b+624, 308400, 3550128, 1)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = f
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 37
	hz = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = hz
	hA = *(*float64)(unsafe.Add(a, uint32(c)+24))
	ga = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ga
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = hA
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bs
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gb
	Fn10155(m, b+2848, b+608, 245536, 3550200, 1)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gd
	Fn10157(m, b+2832, b+592, 97528, 3550272)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bt = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bt
	bu = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bu
	bv = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bv
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = bw
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bv
	Fn9924(m, l0, b+576, b+560, b+544, b+528, b+512, b+496)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
b:
	m.G0 = b + 5088
	return
a:
	return
d:
	hB = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = hB
	by = 4634978072750194688
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = by
	bz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bz
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bz
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gm
	Fn9906(m, b+2512, b+2032, b+2016)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	if 1 < uint64(bB+-1) {
		goto C
	}
	cc = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	cd = float64(0)
	if base.F64_gt(cc, cd)|base.F64_lt(cc, cd) == 1 {
		goto i
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = f
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bI
	hD = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = hD
	if bI == 0 {
		goto D
	}
	bJ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bJ
	bK = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bK
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gw
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bK
	Fn9166(m, b+5072, b+1728, 135424, b+1712, 3548616, 1)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = f
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	hE = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bL
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gz
	Fn10155(m, b+5072, b+1696, 294152, 3548688, 1)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = bN
	gA = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = gA
	hF = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = hF
	hG = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = hG
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bO
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gB
	Fn10155(m, b+2848, b+1680, 245536, 3548760, 1)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gD
	Fn10157(m, b+2832, b+1664, 3152, 3548832)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bP = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bP
	bQ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = bQ
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gL
	Fn9933(m, l0, b+1648, b+1632, b+1616, b+1600, b+1584)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto b
c:
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(l0))) = bx
	goto b
E:
	Fn10017(m, 42, 96824)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn10017(m, 42, 96824)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn10017(m, 42, 96824)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn10017(m, 42, 96824)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(C)
	goto y
w:
	hp = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = hp
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = a7
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fn
	Fn10155(m, b+2976, b+1168, 293560, 3549552, 1)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fr
	Fn9881(m, b+2304, b+1152, b+1136)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if 1 < uint64(a8+-1) {
		goto I
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	b7 = float64(0)
	if base.F64_gt(b6, b7)|base.F64_lt(b6, b7) != 1 {
		goto c
	}
J:
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	hq = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = a9
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fu
	Fn10155(m, b+2928, b+1104, 245448, 3549624, 1)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = fw
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	c8 = *(*int32)(unsafe.Add(a, uint32(e+V)))
	W = e + c8
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(W)+1232)))
	hr = *(*float64)(unsafe.Add(a, uint32(W)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = base.F64_convert_i32_u(V)
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = ba
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fx
	Fn10157(m, b+2832, b+1088, 302072, 3549696)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	hs = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = hs
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bb
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fy
	Fn10155(m, b+2800, b+1072, 245536, 3549768, 1)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fA
	Fn10157(m, b+2784, b+1056, 262944, 3549840)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bc
	bd = 4683893146046693376
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bd
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bd
	Fn9933(m, b+5072, b+1040, b+1024, b+1008, b+992, b+976)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	be = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = be
	ht = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = ht
	if be == 0 {
		goto E
	}
	bf = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bf
	bg = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bg
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bg
	Fn9166(m, b+5072, b+960, 135424, b+944, 3549912, 1)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = fM
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	hu = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bh
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fN
	Fn9907(m, b+5072, b+928)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	hv = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bi
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fO
	Fn10155(m, b+5072, b+912, 294152, 3549984, 1)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = x
	bj = 4684172971755962368
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bj
	bk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bk
	bl = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bl
	bm = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bm
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	hw = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = hw
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bn
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bm
	Fn9933(m, l0, b+896, b+880, b+864, b+848, b+832)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto b
v:
	hi = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = hi
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aR
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eT
	Fn10155(m, b+2976, b+1536, 293456, 3549048, 1)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eX
	Fn9881(m, b+2384, b+1520, b+1504)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if 1 < uint64(aS+-1) {
		goto K
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	b5 = float64(0)
	if base.F64_gt(b4, b5)|base.F64_lt(b4, b5) == 1 {
		goto j
	}
	goto c
u:
	hh = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = hh
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aO
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = eO
	Fn10155(m, b+2976, b+2144, 245536, 3548400, 1)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = eQ
	Fn10157(m, b+2960, b+2128, 263592, 3548472)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	if 1 < uint64(aP+-1) {
		goto L
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	b3 = float64(0)
	if base.F64_gt(b2, b3)|base.F64_lt(b2, b3) == 1 {
		goto k
	}
	goto d
t:
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = aK
	b1 = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = b1
	P = 0
	if aK == 7 {
		goto M
	}
	p = P
N:
	if p == 0 {
		q = P
		goto O
	}
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(e+p)+6)))
	q = cL
O:
	if q == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(e+q<<2&28)+uint32(_consts[30])))
	if int32(uint32(u)>>16) != q {
		goto l
	}
	cM = *(*int32)(unsafe.Add(a, uint32(e+p)+12))
	Q = e + cM
	R = u & 65535
	S = R << 3
	eI = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = eI
	hf = *(*float64)(unsafe.Add(a, uint32(Q+S+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = hf
P:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = f
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	hg = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aL
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aN
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eN
	Fn9870(m, l0, b+464, b+448, b+432)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto b
s:
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = aI
	b0 = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = b0
	I = 0
	if aI == 7 {
		goto Q
	}
	l = I
R:
	if l == 0 {
		n = I
		goto S
	}
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(e+l)+6)))
	n = cE
S:
	if n == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(e+n<<2&28)+uint32(_consts[31])))
	if int32(uint32(t)>>16) != n {
		goto m
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e+l)+12))
	J = e + cF
	K = t & 65535
	L = K << 3
	er = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = er
	hc = *(*float64)(unsafe.Add(a, uint32(J+L+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = hc
T:
	eu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = f
	ew = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = ew
	hd = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = hd
	N = 2
	Fn9120(m, b+2912, N)
	a = m.M
	he = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	o = e + base.I32_trunc_sat_f64_u(he)
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = 4607182418800017408
	cH = 1
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(cH)
	O = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	if O != 0 {
		goto U
	}
	cI = Fn10115(m, 308320)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_u(cI)
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aJ
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ez
	Fn9394(m, b+5072, b+400, 2224032, b+384)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
V:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eH
	Fn9876(m, l0, b+368, b+352, b+336, b+320)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto b
r:
	az = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = az
	g9 = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = g9
	if az == 0 {
		goto G
	}
	aA = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = aA
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ek
	aB = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aA
	Fn9166(m, b+2976, b+304, 135424, b+288, 3548112, 1)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = aC
	bZ = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = bZ
	E = 0
	if aC == 7 {
		goto W
	}
	j = E
X:
	if j == 0 {
		k = E
		goto Y
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(e+j)+6)))
	k = cA
Y:
	if k == 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(e+k<<2&28)+uint32(_consts[33])))
	if int32(uint32(s)>>16) != k {
		goto n
	}
	cB = *(*int32)(unsafe.Add(a, uint32(e+j)+12))
	F = e + cB
	G = s & 65535
	H = G << 3
	el = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = el
	ha = *(*float64)(unsafe.Add(a, uint32(F+H+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ha
Z:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = aE
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = 37
	aF = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = aF
	r = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = r
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = aG
	hb = *(*float64)(unsafe.Add(a, uint32(c)+24))
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = aH
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = hb
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aH
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aG
	Fn9933(m, l0, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto b
q:
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = ao
	g5 = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = g5
	if ao == 0 {
		goto H
	}
	ap = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = ap
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d5
	aq = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	Fn9166(m, b+2976, b+176, 135424, b+160, 3547968, 1)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	d6 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 37
	g6 = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = f
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	D = e + cu
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	g7 = *(*float64)(unsafe.Add(a, uint32(D)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = d6
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ar
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d7
	Fn10157(m, b+2928, b+144, 376, 3548040)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d9
	Fn8763(m, b+2640, b+128)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = as
	at = 4688794494005411840
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ed
	Fn9218(m, b+2912, b+112, b+96, b+80)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	g8 = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = g8
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = au
	av = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = av
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aw
	ax = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = ax
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = ay
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto b
W:
	j = base.I32_trunc_sat_f64_u(bZ)
	goto X
n:
	em = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = en
	Fn9162(m, b+5072, b+272, 291136, 3548184)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto Z
Q:
	l = base.I32_trunc_sat_f64_u(b0)
	goto R
m:
	es = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = et
	Fn9162(m, b+5072, b+416, 307936, 3548256)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto T
U:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(O)
	goto V
M:
	p = base.I32_trunc_sat_f64_u(b1)
	goto N
l:
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eK
	Fn9162(m, b+5072, b+480, 308056, 3548328)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto P
k:
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
	goto b
L:
	if aP == 0 {
		goto d
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = eS
	cR = Fn10003(m, b+2112)
	a = m.M
	if cR == 0 {
		goto d
	}
	goto k
j:
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	hj = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aT
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = e0
	Fn10155(m, b+2928, b+1472, 245448, 3549120, 1)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = e2
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	cW = *(*int32)(unsafe.Add(a, uint32(e+T)))
	U = e + cW
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(U)+1232)))
	hk = *(*float64)(unsafe.Add(a, uint32(U)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = base.F64_convert_i32_u(T)
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = aU
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = e3
	Fn10157(m, b+2832, b+1456, 302240, 3549192)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	hl = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = hl
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aV
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = e4
	Fn10155(m, b+2800, b+1440, 245536, 3549264, 1)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = e6
	Fn10157(m, b+2784, b+1424, 262944, 3549336)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aW
	aX = 4683893146046693376
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = aX
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aX
	Fn9933(m, b+5072, b+1408, b+1392, b+1376, b+1360, b+1344)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = aY
	hm = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = hm
	if aY == 0 {
		goto F
	}
	aZ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = aZ
	a0 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = a0
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = a0
	Fn9166(m, b+5072, b+1328, 135424, b+1312, 3549408, 1)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = fi
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	hn = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = hn
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = a1
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fj
	Fn10155(m, b+5072, b+1296, 294152, 3549480, 1)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = v
	a2 = 4684172422000148480
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = a2
	a3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = a3
	a4 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = a4
	a5 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = a5
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	ho = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = a6
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = a5
	Fn9933(m, l0, b+1280, b+1264, b+1248, b+1232, b+1216)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto b
K:
	if aS == 0 {
		goto c
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eZ
	cU = Fn10003(m, b+1488)
	a = m.M
	if cU == 0 {
		goto c
	}
	goto j
I:
	if a8 == 0 {
		goto c
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ft
	c6 = Fn10003(m, b+1120)
	a = m.M
	if c6 == 0 {
		goto c
	}
	goto J
h:
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f3
	goto b
z:
	if bo == 0 {
		goto f
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f1
	di = Fn10003(m, b+672)
	a = m.M
	if di == 0 {
		goto f
	}
	goto h
A:
	if bq == 0 {
		goto c
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f6
	do = Fn10003(m, b+640)
	a = m.M
	if do == 0 {
		goto c
	}
	goto B
o:
	hH = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = hH
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bR
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = gM
	Fn10155(m, b+5072, b+1904, 268080, 3548904, 1)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = A
	bS = 4634978072750194688
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = bS
	bT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = z
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gO
	Fn9870(m, b+5072, b+1888, b+1872, b+1856)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	hI = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = hI
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bU
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = gP
	Fn10155(m, b+5072, b+1840, 307936, 3548976, 1)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = bW
	gQ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = gQ
	hJ = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = hJ
	X = 2
	Fn9120(m, b+2912, X)
	a = m.M
	hK = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	g = e + base.I32_trunc_sat_f64_u(hK)
	dH = 514
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(dH)
	bX = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bX
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bX
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(X)
	Y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	if Y != 0 {
		goto aa
	}
	dI = Fn10115(m, 308344)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(dI)
	bY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bY
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gT
	Fn9394(m, b+5072, b+1824, 2224104, b+1808)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
ab:
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = g1
	Fn9876(m, l0, b+1792, b+1776, b+1760, b+1744)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto b
i:
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = f
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	hC = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bC
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = gq
	Fn10155(m, b+2944, b+1984, 267872, 3548544, 1)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	bD = 4683224642977005568
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bD
	bE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bF
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gs
	Fn9870(m, b+2480, b+1968, b+1952, b+1936)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	if 1 < uint64(bH+-1) {
		goto ac
	}
	ce = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	cf = float64(0)
	if base.F64_gt(ce, cf)|base.F64_lt(ce, cf) != 1 {
		goto e
	}
	goto o
C:
	if bB == 0 {
		goto e
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gp
	du = Fn10003(m, b+2000)
	a = m.M
	if du == 0 {
		goto e
	}
	goto i
ac:
	if bH == 0 {
		goto e
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = gu
	dx = Fn10003(m, b+1920)
	a = m.M
	if dx != 0 {
		goto o
	}
	goto e
D:
	Fn10017(m, 42, 96824)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(Y)
	goto ab
}
func Fn3915(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cP, b, cQ, cR, an, c, g, cS, h, R, cT, ao, ap, aq, cU, cV int32
	var ar, i, cW, j, S, cX, as, at, au, cY, cZ, c0, av, k, c1, l int32
	var T, c2, aw, ax, ay, c3, c4, c5, az, n, c6, o, U, c7, aA, aB int32
	var aC, c8, c9, da, db, dc, dd, aD, de, aE, p, df, q, V, dg, aF int32
	var aG, aH, dh, di, dj, aI, r, dk, s, W, dl, aJ, aK, aL, dm, dn int32
	var aM, t, do, u, X, dp, aN, aO, aP, dq, dr, ds, aQ, v, dt, w int32
	var Y, du, aR, aS, aT, dv, dw, dx, dy, aU, x, dz, y, Z, dA, aV int32
	var aW, aX, dB, dC, dD, aY, aZ, a0, a1, dE, dF, dG, dH, dI, dJ, dK int32
	var a2, z, dL, A, aa, dM, a3, a4, a5, dN, dO, a6, dP, dQ, a7, B int32
	var dR, C, ab, dS, a8, a9, ba, dT, dU, dV, dW, dX, bb, dY, dZ, d0 int32
	var bc, D, d1, E, ac, d2, bd, be, bf, d3, bg, F, d4, G, ad, d5 int32
	var bh, bi, bj, d6, d7, d8, d9, bk, H, ea, I, ae, eb, bl, bm, bn int32
	var ec, ed, ee, ef, eg, bo, eh, ei, ej, bp, J, ek, K, af, el, bq int32
	var br, bs, em, bt, L, en, N, ag, eo, bu, bv, bw, ep, eq, er, es int32
	var et, eu, ev, bx, ew, ex, ey, ez, eA, eB int32
	var d, eC, eD, eE, eF, by, bz, bA, eG, eH, eI, eJ, bB, bC, eK, eL int64
	var bD, eM, eN, eO, eP, eQ, eR, bE, bF, bG, eS, bH, eT, eU, bI, eV int64
	var eW, eX, eY, eZ, e0, ah, ai, e1, e2, e3, e4, bJ, e5, e6, e7, e8 int64
	var e9, bK, fa, fb, fc, fd, fe, e, ff, fg, fh, fi, fj, fk, aj, ak int64
	var bL, bM, fl, fm, bN, fn, fo, fp, fq, fr, fs, bO, bP, bQ, bR, ft int64
	var fu, fv, fw, fx, fy, fz, fA, bS, bT, O, bU, bV, fB, fC, fD, fE int64
	var fF, fG, fH, fI, bW, fJ, bX, fK, fL, bY, fM, bZ, fN, fO, b0, fP int64
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY, b1, b2, b3, b4, fZ, f0, f1 int64
	var f2, f3, f4, b5, b6, f5, f6, b7, f7, b8, b9, f8, f9, ga, gb, ca int64
	var cb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr int64
	var gs, cc, cd, ce, cf, gt, gu, cg, P, gv, gw, gx, ch, gy, gz, gA int64
	var gB, gC, gD, ci, cj, gE, gF, gG, gH, gI, gJ, ck, cl, gK, gL, gM int64
	var gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, cm, cn, gY, gZ, g0 int64
	var g1, al, am, g2, g3, g4, g5, co, cp, cq, cr, g6, g7, g8, g9, ha int64
	var hb, hc, hd, cs, ct, he, hf, hg, hh, hi, hj, cu, cv, hk, hl, hm int64
	var hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, cw, cx, hy, hz, hA int64
	var hB, cy, cz, hC, hD, cA, cB, hE, hF, hG, hH, hI, hJ, hK, hL, cC int64
	var cD, cE, Q, cF, hM, hN, cG, hO, hP, hQ, hR, cH, hS, hT, hU, hV int64
	var hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia int64
	var ib, ic, cI, id, ie, cJ, cK, ig, ih, ii, ij, ik, il, im, f, in float64
	var io, cL, cM, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB float64
	var cN, cO, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP float64
	var iQ, iR, iS float64
	_ = de
	cP = m.G0
	b = cP - 4480
	m.G0 = b
	if 33030144 <= uint32(b+2416) {
		goto g
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cQ-(b+2416)) < 131073 {
		goto g
	}
	Fn8678(m, b+2416)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
g:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = d
	an = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ib = *(*float64)(unsafe.Add(a, uint32(l2)))
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eC == 7 {
		goto K
	}
	g = an
L:
	if g == 0 {
		h = an
		goto M
	}
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = cS
M:
	if h == 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[37])))
	if int32(uint32(R)>>16) != h {
		goto h
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	ao = c + cT
	ap = R & 65535
	aq = ap << 3
	eD = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = eD
	ic = *(*float64)(unsafe.Add(a, uint32(ao+aq+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ic
N:
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = by
	Fn10157(m, b+2384, b+1792, 125312, 3026616)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if bA != 1 {
		goto O
	}
	if base.F64_eq(cI, float64(0)) != 0 {
		goto i
	}
c:
	av = 0
	ig = *(*float64)(unsafe.Add(a, uint32(l2)))
	eO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eO == 7 {
		goto P
	}
	k = av
Q:
	if k == 0 {
		l = av
		goto R
	}
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = c1
R:
	if l == 0 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[38])))
	if int32(uint32(T)>>16) != l {
		goto j
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	aw = c + c2
	ax = T & 65535
	ay = ax << 3
	eP = int64(*(*uint8)(unsafe.Add(a, uint32(aw+ax+ay&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = eP
	ih = *(*float64)(unsafe.Add(a, uint32(aw+ay+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ih
S:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bE
	Fn10157(m, b+4464, b+1696, 125312, 3026832)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bG
	eS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = eS
	if bG != 1 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 1
	ii = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_add(ii, float64(1))
U:
	eV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = eW
	az = 0
	ij = *(*float64)(unsafe.Add(a, uint32(l2)))
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eX == 7 {
		goto V
	}
	n = az
W:
	if n == 0 {
		o = az
		goto X
	}
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = c6
X:
	if o == 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[39])))
	if int32(uint32(U)>>16) != o {
		goto k
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	aA = c + c7
	aB = U & 65535
	aC = aB << 3
	eY = int64(*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = eY
	ik = *(*float64)(unsafe.Add(a, uint32(aA+aC+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ik
Y:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ah
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = e4
	Fn9870(m, b+2336, b+1632, b+1616, b+1600)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = 4631952216750555136
	bJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bJ
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	if e5 != bJ {
		goto Z
	}
	il = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	if base.F64_ge(il, float64(48)) != 0 {
		goto l
	}
f:
	f = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	e = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	if e != 1 {
		goto aa
	}
	if base.F64_eq(f, float64(123)) != 0 {
		goto e
	}
	if base.F64_eq(f, float64(91)) != 0 {
		goto m
	}
d:
	a6 = c + l1
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(a6)+480)))
	iB = *(*float64)(unsafe.Add(a, uint32(a6)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = iB
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 37
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(l1)
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gw
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = cg
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gx
	Fn9870(m, b+1936, b+1264, b+1248, b+1232)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if 1 < uint64(ch+-1) {
		goto ab
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	cO = float64(0)
	if base.F64_gt(cN, cO)|base.F64_lt(cN, cO) == 1 {
		goto n
	}
o:
	if e != 1 {
		goto ac
	}
	if base.F64_eq(f, float64(92)) != 0 {
		goto p
	}
q:
	hK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hL
	Fn10155(m, b+2320, b+928, 265416, 3028920, 1)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	cC = 4628293042053316608
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = cE
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = Q
	cF = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cD
	hM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hN
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hM
	Fn9876(m, b+4464, b+912, b+896, b+880, b+864)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
b:
	cG = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cG
	*(*int64)(unsafe.Add(a, uint32(l0))) = cG
	m.G0 = b + 4480
	return
a:
	return
K:
	g = base.I32_trunc_sat_f64_u(ib)
	goto L
h:
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = eF
	Fn9162(m, b+4464, b+1808, 245536, 3026544)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto N
r:
	hO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = hP
	Fn10155(m, b+4464, b+1520, 245448, 3026976, 1)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = base.F64_convert_i32_u(l1)
	bx = c + l1
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(bx)+144)))
	iS = *(*float64)(unsafe.Add(a, uint32(bx)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = iS
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cH
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = hS
	Fn10157(m, b+2288, b+1504, 237520, 3027048)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	hT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hU
	Fn10155(m, b+2256, b+1488, 245536, 3027120, 1)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = hW
	Fn10157(m, b+2240, b+1472, 263688, 3027192)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = h0
	Fn9881(m, b+2224, b+1456, b+1440)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = h8
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = h4
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = h3
	Fn9876(m, b+2160, b+1424, b+1408, b+1392, b+1376)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ia
	Fn10015(m, b+1360)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ar = 0
	id = *(*float64)(unsafe.Add(a, uint32(l2)))
	eG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eG == 7 {
		goto ad
	}
	i = ar
ae:
	if i == 0 {
		j = ar
		goto af
	}
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = cW
af:
	if j == 0 {
		goto s
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[40])))
	if int32(uint32(S)>>16) != j {
		goto s
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	as = c + cX
	at = S & 65535
	au = at << 3
	eH = int64(*(*uint8)(unsafe.Add(a, uint32(as+at+au&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = eH
	ie = *(*float64)(unsafe.Add(a, uint32(as+au+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ie
ag:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bB
	eK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eL
	Fn9881(m, b+2192, b+1760, b+1744)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if 1 < uint64(bD+-1) {
		goto ah
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	cK = float64(0)
	if base.F64_gt(cJ, cK)|base.F64_lt(cJ, cK) != 1 {
		goto c
	}
	goto b
O:
	if base.I32_wrap_i64(bA) != 1 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(cI) != 0 {
		goto c
	}
	goto i
ad:
	i = base.I32_trunc_sat_f64_u(id)
	goto ae
s:
	eI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = eJ
	Fn9162(m, b+4464, b+1776, 265304, 3026688)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto ag
ah:
	if bD == 0 {
		goto c
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eN
	c0 = Fn10003(m, b+1728)
	a = m.M
	if c0 != 0 {
		goto b
	}
	goto c
P:
	k = base.I32_trunc_sat_f64_u(ig)
	goto Q
j:
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = eR
	Fn9162(m, b+4464, b+1712, 245536, 3026760)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto S
T:
	bH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bH
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eU
	bI = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bH
	Fn9558(m, b+2352, b+1680, b+1664)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto U
V:
	n = base.I32_trunc_sat_f64_u(ij)
	goto W
k:
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = e0
	Fn9162(m, b+4464, b+1648, 264936, 3026904)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto Y
l:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = 4633218854145753088
	bK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bK
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	if fa != bK {
		goto ai
	}
	im = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	if base.F64_le(im, float64(57)) == 0 {
		goto f
	}
	goto r
Z:
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = e9
	da = Fn10149(m, b+1584, b+1568)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if 1 < uint32(da) {
		goto f
	}
	goto l
ai:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fe
	dc = Fn10149(m, b+1552, b+1536)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if dc <= 0 {
		goto r
	}
	goto f
e:
	aI = 0
	ip = *(*float64)(unsafe.Add(a, uint32(l2)))
	fp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fp == 7 {
		goto aj
	}
	r = aI
ak:
	if r == 0 {
		s = aI
		goto al
	}
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = dk
al:
	if s == 0 {
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[41])))
	if int32(uint32(W)>>16) != s {
		goto t
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aJ = c + dl
	aK = W & 65535
	aL = aK << 3
	fq = int64(*(*uint8)(unsafe.Add(a, uint32(aJ+aK+aL&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = fq
	iq = *(*float64)(unsafe.Add(a, uint32(aJ+aL+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = iq
am:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bP
	bQ = 4688302050235121664
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bQ
	bR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bO
	ft = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ft
	Fn9870(m, b+4464, b+576, b+560, b+544)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = fw
	aM = 0
	ir = *(*float64)(unsafe.Add(a, uint32(l2)))
	fx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fx == 7 {
		goto an
	}
	t = aM
ao:
	if t == 0 {
		u = aM
		goto ap
	}
	do = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = do
ap:
	if u == 0 {
		goto u
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[42])))
	if int32(uint32(X)>>16) != u {
		goto u
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aN = c + dp
	aO = X & 65535
	aP = aO << 3
	fy = int64(*(*uint8)(unsafe.Add(a, uint32(aN+aO+aP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = fy
	is = *(*float64)(unsafe.Add(a, uint32(aN+aP+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = is
aq:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bT
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = O
	bU = 4688302050235121664
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bU
	bV = 4688302737429889024
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bS
	fB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fB
	Fn9876(m, b+2096, b+512, b+496, b+480, b+464)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fE
	ds = Fn10129(m, b+448, 265392, 3)
	a = m.M
	if ds != 0 {
		goto ar
	}
	aQ = 0
	it = *(*float64)(unsafe.Add(a, uint32(l2)))
	fF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fF == 7 {
		goto as
	}
	v = aQ
at:
	if v == 0 {
		w = aQ
		goto au
	}
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = dt
au:
	if w == 0 {
		goto v
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[43])))
	if int32(uint32(Y)>>16) != w {
		goto v
	}
	du = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aR = c + du
	aS = Y & 65535
	aT = aS << 3
	fG = int64(*(*uint8)(unsafe.Add(a, uint32(aR+aS+aT&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = fG
	iu = *(*float64)(unsafe.Add(a, uint32(aR+aT+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = iu
av:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bW
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = fJ
	if base.I32_wrap_i64(bW) == 0 {
		goto aw
	}
	bX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bX
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fL
	bY = 4683347788279316480
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bX
	Fn9303(m, b+2208, b+208, b+192, 1558171334)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	if fM != 1 {
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 1
	iv = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_add(iv, float64(2))
ay:
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fS
	Fn9166(m, b+4464, b+144, 125312, b+128, 3027912, 1)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fU
	if e != 1 {
		goto az
	}
	if base.F64_eq(f, float64(123)) != 0 {
		goto w
	}
x:
	a2 = 0
	iz = *(*float64)(unsafe.Add(a, uint32(l2)))
	gp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gp == 7 {
		goto aA
	}
	z = a2
aB:
	if z == 0 {
		A = a2
		goto aC
	}
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = dL
aC:
	if A == 0 {
		goto y
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[44])))
	if int32(uint32(aa)>>16) != A {
		goto y
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	a3 = c + dM
	a4 = aa & 65535
	a5 = a4 << 3
	gq = int64(*(*uint8)(unsafe.Add(a, uint32(a3+a4+a5&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = gq
	iA = *(*float64)(unsafe.Add(a, uint32(a3+a5+aa&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = iA
aD:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = cd
	ce = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ce
	cf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cc
	gt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gt
	Fn9870(m, b+4464, b+96, b+80, b+64)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto b
m:
	ff = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = fg
	aE = 0
	in = *(*float64)(unsafe.Add(a, uint32(l2)))
	fh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fh == 7 {
		goto aE
	}
	p = aE
aF:
	if p == 0 {
		q = aE
		goto aG
	}
	df = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = df
aG:
	if q == 0 {
		goto z
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[45])))
	if int32(uint32(V)>>16) != q {
		goto z
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	aF = c + dg
	aG = V & 65535
	aH = aG << 3
	fi = int64(*(*uint8)(unsafe.Add(a, uint32(aF+aG+aH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = fi
	io = *(*float64)(unsafe.Add(a, uint32(aF+aH+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = io
aH:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aj
	bL = 4688302050235121664
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bL
	bM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aj
	fl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fl
	Fn9870(m, b+2144, b+1328, b+1312, b+1296)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if 1 < uint64(bN+-1) {
		goto aI
	}
	cL = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	cM = float64(0)
	if base.F64_gt(cL, cM)|base.F64_lt(cL, cM) != 1 {
		goto d
	}
	goto e
aa:
	aD = base.I32_trunc_sat_f64_u(f)
	de = base.B2i32(base.I32_wrap_i64(e) != 1)
	if base.I32_wrap_i64(e) != 1 {
		goto aJ
	}
	if aD == 123 {
		goto e
	}
aJ:
	if base.I32_wrap_i64(e) != 1 {
		goto d
	}
	if aD != 91 {
		goto d
	}
	goto m
aE:
	p = base.I32_trunc_sat_f64_u(in)
	goto aF
z:
	fj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fk
	Fn9162(m, b+4464, b+1344, 245184, 3027264)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto aH
aI:
	if bN == 0 {
		goto d
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fo
	dj = Fn10003(m, b+1280)
	a = m.M
	if dj == 0 {
		goto d
	}
	goto e
aj:
	r = base.I32_trunc_sat_f64_u(ip)
	goto ak
t:
	fr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fs
	Fn9162(m, b+4464, b+592, 265360, 3027336)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto am
an:
	t = base.I32_trunc_sat_f64_u(ir)
	goto ao
u:
	fz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fA
	Fn9162(m, b+4464, b+528, 244760, 3027408)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto aq
aw:
	Fn10017(m, 42, 96824)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f4
	Fn10155(m, b+2304, b+432, 245448, 3027480, 1)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	b5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = b5
	b6 = 4638355772470722560
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b5
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f6
	aY = Fn10154(m, b+416, b+400)
	a = m.M
	aZ = c + l1
	b7 = int64(*(*uint8)(unsafe.Add(a, uint32(aZ)+144)))
	iy = *(*float64)(unsafe.Add(a, uint32(aZ)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = iy
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b7
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f7
	if aY != 0 {
		goto aK
	}
	a0 = 237392
aL:
	if aY != 0 {
		goto aM
	}
	a1 = 3027624
aN:
	Fn10157(m, b+2224, b+384, a0, a1)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = b9
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f9
	Fn10155(m, b+2240, b+368, 245536, 3027696, 1)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gb
	Fn10157(m, b+4464, b+352, 263688, 3027768)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ca
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gd
	Fn9881(m, b+2208, b+336, b+320)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gh = *(*int64)(unsafe.Add(a, uint32(l2)))
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gg
	Fn9876(m, b+2032, b+304, b+288, b+272, b+256)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gn
	Fn10015(m, b+240)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	v = base.I32_trunc_sat_f64_u(it)
	goto at
v:
	fH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fI
	Fn9162(m, b+4464, b+224, 245536, 3027840)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto av
ax:
	bZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bZ
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fO
	b0 = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bZ
	Fn9558(m, b+2000, b+176, b+160)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto ay
w:
	aU = 0
	iw = *(*float64)(unsafe.Add(a, uint32(l2)))
	fV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fV == 7 {
		goto aO
	}
	x = aU
aP:
	if x == 0 {
		y = aU
		goto aQ
	}
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = dz
aQ:
	if y == 0 {
		goto A
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[46])))
	if int32(uint32(Z)>>16) != y {
		goto A
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aV = c + dA
	aW = Z & 65535
	aX = aW << 3
	fW = int64(*(*uint8)(unsafe.Add(a, uint32(aV+aW+aX&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = fW
	ix = *(*float64)(unsafe.Add(a, uint32(aV+aX+Z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ix
aR:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = b2
	b3 = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = b3
	b4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b1
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fZ
	Fn9870(m, b+4464, b+32, b+16, b)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto b
az:
	if base.I32_wrap_i64(e) != 1 {
		goto x
	}
	if base.I32_trunc_sat_f64_u(f) != 123 {
		goto x
	}
	goto w
aO:
	x = base.I32_trunc_sat_f64_u(iw)
	goto aP
A:
	fX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fY
	Fn9162(m, b+4464, b+48, 264992, 3027984)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto aR
aK:
	a0 = 236984
	goto aL
aM:
	a1 = 3027552
	goto aN
aA:
	z = base.I32_trunc_sat_f64_u(iz)
	goto aB
y:
	gr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gs
	Fn9162(m, b+4464, b+112, 264992, 3028056)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto aD
n:
	a7 = 0
	iC = *(*float64)(unsafe.Add(a, uint32(l2)))
	gA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gA == 7 {
		goto aS
	}
	B = a7
aT:
	if B == 0 {
		C = a7
		goto aU
	}
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = dR
aU:
	if C == 0 {
		goto B
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[47])))
	if int32(uint32(ab)>>16) != C {
		goto B
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	a8 = c + dS
	a9 = ab & 65535
	ba = a9 << 3
	gB = int64(*(*uint8)(unsafe.Add(a, uint32(a8+a9+ba&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = gB
	iD = *(*float64)(unsafe.Add(a, uint32(a8+ba+ab&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = iD
aV:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ci
	Fn10157(m, b+2304, b+1184, 125312, 3028272)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gF
	Fn9067(m, b+2320, b+1168)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = gJ
	dW = *(*int32)(unsafe.Add(a, uint32(b)+2328))
	if dW != 4 {
		goto aW
	}
	ck = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ck
	cl = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ck
	Fn9085(m, b+2256, b+1152)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	bb = base.B2i32(gK == 1)
aX:
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if gL != 1 {
		goto C
	}
	if bb == 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 1
	iE = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	iF = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_add(iE, iF)
aY:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+2296))
	if dZ == 0 {
		goto aZ
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gT
	Fn9166(m, b+2224, b+1104, 125312, b+1088, 3028344, 1)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bc = 0
	iG = *(*float64)(unsafe.Add(a, uint32(l2)))
	gU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gU == 7 {
		goto a0
	}
	D = bc
a1:
	if D == 0 {
		E = bc
		goto a2
	}
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = d1
a2:
	if E == 0 {
		goto D
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[48])))
	if int32(uint32(ac)>>16) != E {
		goto D
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	bd = c + d2
	be = ac & 65535
	bf = be << 3
	gV = int64(*(*uint8)(unsafe.Add(a, uint32(bd+be+bf&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = gV
	iH = *(*float64)(unsafe.Add(a, uint32(bd+bf+ac&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = iH
a3:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = cm
	bg = 0
	iI = *(*float64)(unsafe.Add(a, uint32(l2)))
	gY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gY == 7 {
		goto a4
	}
	F = bg
a5:
	if F == 0 {
		G = bg
		goto a6
	}
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = d4
a6:
	if G == 0 {
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[49])))
	if int32(uint32(ad)>>16) != G {
		goto E
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	bh = c + d5
	bi = ad & 65535
	bj = bi << 3
	gZ = int64(*(*uint8)(unsafe.Add(a, uint32(bh+bi+bj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = gZ
	iJ = *(*float64)(unsafe.Add(a, uint32(bh+bj+ad&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = iJ
a7:
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = al
	g2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = g5
	Fn9870(m, b+4464, b+1040, b+1024, b+1008)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = cp
	cq = 4639129828656676864
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cq
	cr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cr
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	g9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cp
	Fn9876(m, b+4464, b+992, b+976, b+960, b+944)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto b
ab:
	if ch == 0 {
		goto o
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gz
	dQ = Fn10003(m, b+1216)
	a = m.M
	if dQ == 0 {
		goto o
	}
	goto n
aS:
	B = base.I32_trunc_sat_f64_u(iC)
	goto aT
B:
	gC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gD
	Fn9162(m, b+4464, b+1200, 245536, 3028200)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto aV
aW:
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 4607182418800017408
	bb = 1
	goto aX
C:
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gP
	Fn9558(m, b+2240, b+1136, b+1120)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto aY
aZ:
	Fn10017(m, 42, 96824)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	D = base.I32_trunc_sat_f64_u(iG)
	goto a1
D:
	gW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gX
	Fn9162(m, b+4464, b+1072, 264992, 3028416)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto a3
a4:
	F = base.I32_trunc_sat_f64_u(iI)
	goto a5
E:
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = g1
	Fn9162(m, b+4464, b+1056, 265400, 3028488)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto a7
p:
	bk = 0
	iK = *(*float64)(unsafe.Add(a, uint32(l2)))
	ha = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ha == 7 {
		goto a8
	}
	H = bk
a9:
	if H == 0 {
		I = bk
		goto ba
	}
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = ea
ba:
	if I == 0 {
		goto F
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[50])))
	if int32(uint32(ae)>>16) != I {
		goto F
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	bl = c + eb
	bm = ae & 65535
	bn = bm << 3
	hb = int64(*(*uint8)(unsafe.Add(a, uint32(bl+bm+bn&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = hb
	iL = *(*float64)(unsafe.Add(a, uint32(bl+bn+ae&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = iL
bb:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cs
	Fn10157(m, b+2304, b+832, 125312, 3028632)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hf
	Fn9067(m, b+2320, b+816)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = hj
	ef = *(*int32)(unsafe.Add(a, uint32(b)+2328))
	if ef != 4 {
		goto bc
	}
	cu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cu
	cv = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cu
	Fn9085(m, b+2256, b+800)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	bo = base.B2i32(hk == 1)
bd:
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if hl != 1 {
		goto G
	}
	if bo == 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 1
	iM = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	iN = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_add(iM, iN)
be:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+2296))
	if ei == 0 {
		goto bf
	}
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ht
	Fn9166(m, b+2224, b+752, 125312, b+736, 3028704, 1)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	bp = 0
	iO = *(*float64)(unsafe.Add(a, uint32(l2)))
	hu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hu == 7 {
		goto bg
	}
	J = bp
bh:
	if J == 0 {
		K = bp
		goto bi
	}
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = ek
bi:
	if K == 0 {
		goto H
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[51])))
	if int32(uint32(af)>>16) != K {
		goto H
	}
	el = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	bq = c + el
	br = af & 65535
	bs = br << 3
	hv = int64(*(*uint8)(unsafe.Add(a, uint32(bq+br+bs&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = hv
	iP = *(*float64)(unsafe.Add(a, uint32(bq+bs+af&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = iP
bj:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = cw
	bt = 0
	iQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	hy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hy == 7 {
		goto bk
	}
	L = bt
bl:
	if L == 0 {
		N = bt
		goto bm
	}
	en = int32(*(*uint16)(unsafe.Add(a, uint32(c+L)+6)))
	N = en
bm:
	if N == 0 {
		goto I
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+N<<2&28)+uint32(_consts[52])))
	if int32(uint32(ag)>>16) != N {
		goto I
	}
	eo = *(*int32)(unsafe.Add(a, uint32(c+L)+12))
	bu = c + eo
	bv = ag & 65535
	bw = bv << 3
	hz = int64(*(*uint8)(unsafe.Add(a, uint32(bu+bv+bw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = hz
	iR = *(*float64)(unsafe.Add(a, uint32(bu+bw+ag&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = iR
J:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cy
	hC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hD
	Fn9881(m, b+2272, b+688, b+672)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	cA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cA
	cB = 4639129828656676864
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = cB
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cA
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hJ
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hH
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hG
	Fn9876(m, b+4464, b+656, b+640, b+624, b+608)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	goto b
ac:
	if base.I32_wrap_i64(e) != 1 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(f) != 92 {
		goto q
	}
	goto p
a8:
	H = base.I32_trunc_sat_f64_u(iK)
	goto a9
F:
	hc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hd
	Fn9162(m, b+4464, b+848, 245536, 3028560)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto bb
bc:
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 4607182418800017408
	bo = 1
	goto bd
G:
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hp
	Fn9558(m, b+2240, b+784, b+768)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto be
bf:
	Fn10017(m, 42, 96824)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	J = base.I32_trunc_sat_f64_u(iO)
	goto bh
H:
	hw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hx
	Fn9162(m, b+4464, b+720, 264992, 3028776)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto bj
bk:
	L = base.I32_trunc_sat_f64_u(iQ)
	goto bl
I:
	hA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hB
	Fn9162(m, b+4464, b+704, 265400, 3028848)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto J
	goto J
}
func Fn5739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var ci, a, cj, ck, cl, cm, cn, co, H, d, ah, I, f, ai, cp, cq int32
	var aj, cr, J, cs, ct, cu, ak, cv, cw, cx, cy, cz, cA, cB, cC, cD int32
	var cE, cF, x, y, cG, al, K, u, cH, cI, cJ, am, cK, cL, cM, an int32
	var cN, cO, cP, cQ, ao, cR, cS, cT, cU, L, cV, cW, ap, cX, N, O int32
	var aq, P, h, ar, cY, cZ, as, c0, c1, c2, c3, at, c4, c5, c6, c7 int32
	var au, Q, g, av, c8, c9, aw, da, R, db, dc, dd, ax, de, df, dg int32
	var S, ay, az, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt int32
	var du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ int32
	var d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, aA, eb, ec, ed, ee int32
	var ef, eg, eh, ei, ej int32
	var c, ek, el, em, en, aB, aC, eo, aD, ep, eq, er, es, T, j, et int64
	var eu, ev, ew, k, aE, aF, ex, ey, ez, eA, eB, eC, eD, aG, aH, U int64
	var V, aI, aJ, eE, eF, eG, eH, eI, eJ, eK, eL, aK, aL, aM, eM, aN int64
	var eN, eO, W, aO, aP, eP, eQ, aQ, aR, X, aS, A, z, eR, aT, aU int64
	var eS, aV, aW, aX, eT, eU, eV, eW, eX, eY, eZ, l, aY, aZ, e0, e1 int64
	var a0, a1, e2, e3, a2, a3, e4, e5, e6, a4, Y, e7, a5, e8, e9, a6 int64
	var Z, aa, fa, fb, fc, fd, a7, a8, a9, fe, ff, fg, fh, n, fi, fj int64
	var fk, fl, o, ba, bb, fm, fn, fo, fp, fq, fr, fs, ft, bc, bd, be int64
	var fu, fv, bf, bg, fw, B, p, q, fx, fy, r, bh, bi, fz, fA, fB int64
	var fC, fD, fE, bj, ab, fF, bk, fG, bl, fH, bm, s, v, C, bn, bo int64
	var fI, ac, fJ, fK, fL, fM, fN, fO, bp, bq, br, bs, D, fP, fQ, fR int64
	var fS, fT, fU, fV, fW, fX, fY, fZ, f0, bt, bu, bv, bw, f1, f2, bx int64
	var by, bz, bA, f3, f4, f5, f6, f7, f8, f9, ga, E, gb, gc, gd, ge int64
	var gf, w, bB, bC, gg, ad, gh, gi, gj, gk, gl, gm, bD, bE, bF, bG int64
	var F, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, bH, bI, bJ int64
	var bK, gA, gB, bL, bM, bN, bO, gC, gD, gE, gF, gG, gH, gI, gJ, G int64
	var gK, gL, gM, gN, gO, gP, gQ, bP, bQ, gR, gS, bR, bS, gT, gU, bT int64
	var bU, gV, gW, gX, gY, bV, bW, gZ, g0, g1, g2, g3, g4, g5, g6, g7 int64
	var g8, g9, ha, bX, bY, hb, hc, bZ, b0, hd, he, b1, b2, hf, hg, b3 int64
	var i, hh, hi, hj, hk, hl, hm, b4, ae, hn, b5, ho, hp, b6, af, hq int64
	var b7, b8, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE int64
	var hF, hG int64
	var hH, hI, b9, ca, hJ, hK, hL, hM, hN, hO, ag, cb, hP, cc, cd, ce float64
	var hQ, t, hR, cf, cg, hS, e, hT, hU, ch, hV float64
	_ = dh
	ci = m.G0
	a = ci - 4608
	m.G0 = a
	if 33030144 <= uint32(a+2560) {
		goto x
	}
	cj = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(cj-(a+2560)) < 131073 {
		goto x
	}
	Fn8678(m, a+2560)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
x:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = c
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
	ek = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = el
	Fn10157(m, a+2544, a+1792, 127048, 4807680)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = en
	Fn10157(m, a+2528, a+1776, 622128, 4807752)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aB = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = aC
	eo = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = eo
	aD = aC & 4294967295
	if aD == 72 {
		goto L
	}
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = eq
	Fn9115(m, a+2496, a+1760)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = es
	Fn10116(m, a+1744)
	b = m.M
L:
	co = 0
	H = *(*int32)(unsafe.Add(b, _consts[53]))
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	hH = *(*float64)(unsafe.Add(b, uint32(a)+2512))
	ah = base.I32_trunc_sat_f64_u(hH)
	I = d + ah
	T = 0
	f = co
y:
	if aD != 72 {
		goto M
	}
	ai = *(*int32)(unsafe.Add(b, uint32(I)))
	if ai <= f {
		goto b
	}
	if uint32(ai) <= uint32(f) {
		goto c
	}
	cp = *(*int32)(unsafe.Add(b, uint32(I)+8))
	if uint32(cp) <= uint32(f) {
		goto c
	}
	cq = *(*int32)(unsafe.Add(b, uint32(I)+4))
	j = *(*int64)(unsafe.Add(b, uint32(d+cq+f<<3)))
	if j == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(j) {
		goto N
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = j
d:
	aM = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = aM
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = eM
	if base.I32_wrap_i64(aM) != 0 {
		goto O
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2160)) = base.F64_convert_i32_u(ah)
	aN = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aN
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = eN
	Fn9424(m, a+2464, a+1568, f)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
O:
	x = f + 1
e:
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = eO
	W = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = W
	aO = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = aO
	y = base.I32_wrap_i64(aO)
	if uint32(y+-80) < 12 {
		aV = W
		goto z
	}
	hK = *(*float64)(unsafe.Add(b, uint32(a)+2480))
	aP = 0
	if y == 72 {
		A = aP
		goto A
	}
	if y == 195 {
		A = aP
		goto A
	}
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = eQ
	Fn9115(m, a+2176, a+1552)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = aQ
	Fn10116(m, a+1536)
	b = m.M
	hL = *(*float64)(unsafe.Add(b, uint32(a)+2464))
	al = base.I32_trunc_sat_f64_u(hL)
	X = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	aS = X & 4294967295
	if aS != 0 {
		goto B
	}
	if al != 0 {
		goto B
	}
	A = X
A:
	if y != 72 {
		aV = A
		goto z
	}
	K = base.I32_trunc_sat_f64_u(hK)
	u = d + K
	cH = *(*int32)(unsafe.Add(b, uint32(u)))
	if cH == 0 {
		goto f
	}
	cI = *(*int32)(unsafe.Add(b, uint32(u)+8))
	if cI == 0 {
		goto f
	}
	cJ = *(*int32)(unsafe.Add(b, uint32(u)+4))
	z = *(*int64)(unsafe.Add(b, uint32(d+cJ)))
	if z == 0 {
		goto f
	}
	if uint64(z) <= 18444492273895866367 {
		goto C
	}
	if z&4398046511104 == 0 {
		goto P
	}
	am = a + 2176
	*(*int64)(unsafe.Add(b, uint32(am)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(am))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
	eR = int64(*(*uint32)(unsafe.Add(b, uint32(a)+2184)))
	aT = eR
Q:
	if aT != 0 {
		goto C
	}
f:
	*(*float64)(unsafe.Add(b, uint32(a)+2128)) = base.F64_convert_i32_u(K)
	aU = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = aU
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = eS
	Fn9424(m, a+2176, a+1520, 0)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
C:
	cL = *(*int32)(unsafe.Add(b, uint32(u)))
	if uint32(cL) < 2 {
		goto D
	}
	cM = *(*int32)(unsafe.Add(b, uint32(u)+8))
	if 1 < uint32(cM) {
		goto R
	}
D:
	a4 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = a4
g:
	Y = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = Y
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = e7
	if base.I32_wrap_i64(Y) != 0 {
		a6 = Y
		goto S
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2080)) = base.F64_convert_i32_u(K)
	a5 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = a5
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = e8
	Fn9424(m, a+2432, a+1504, 1)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	a6 = e9
S:
	hO = *(*float64)(unsafe.Add(b, uint32(a)+2432))
	Z = a6
	L = 0
	ag = hO
	aa = A
E:
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = Z
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = ag
	if aa != 0 {
		goto T
	}
	if L == 0 {
		goto U
	}
T:
	Fn10117(m)
	b = m.M
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = fb
	Fn9116(m, a+2176, a+1328)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
U:
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = fd
	Fn10157(m, a+2176, a+1312, 623648, 4807824)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	a7 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = a8
	cb = *(*float64)(unsafe.Add(b, uint32(a)+2176))
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = cb
	ap = 0
	a9 = a8 & 4294967295
	if a9 == 72 {
		N = ap
		goto V
	}
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = ff
	Fn9115(m, a+2416, a+1296)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = fh
	Fn10116(m, a+1280)
	b = m.M
	hP = *(*float64)(unsafe.Add(b, uint32(a)+2416))
	N = base.I32_trunc_sat_f64_u(hP)
V:
	O = d + N
	aq = base.I32_trunc_sat_f64_u(cb)
	P = d + aq
	h = ap
W:
	if a9 != 72 {
		goto X
	}
	ar = *(*int32)(unsafe.Add(b, uint32(P)))
	if ar <= h {
		goto h
	}
	if uint32(ar) <= uint32(h) {
		goto i
	}
	cY = *(*int32)(unsafe.Add(b, uint32(P)+8))
	if uint32(cY) <= uint32(h) {
		goto i
	}
	cZ = *(*int32)(unsafe.Add(b, uint32(P)+4))
	n = *(*int64)(unsafe.Add(b, uint32(d+cZ+h<<3)))
	if n == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(n) {
		goto Y
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = n
j:
	ae = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = ae
	hn = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = hn
	if base.I32_wrap_i64(ae) != 0 {
		b6 = ae
		goto Z
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2032)) = base.F64_convert_i32_u(aq)
	b5 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = b5
	ho = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ho
	Fn9424(m, a+2400, a+144, h)
	b = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	hp = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	b6 = hp
Z:
	af = b6
	aA = h + 1
aa:
	hV = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	*(*float64)(unsafe.Add(b, uint32(a)+2384)) = hV
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = af
	hq = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = hq
	Fn10157(m, a+2176, a+128, 594416, 4807896)
	b = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = b7
	Fn10157(m, a+2368, a+112, 183536, 4807968)
	b = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	hr = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = hr
	hs = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = hs
	ht = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ht
	hu = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = hu
	Fn10157(m, a+2336, a+96, 594416, 4808040)
	b = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = hv
	hw = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = hw
	Fn10157(m, a+2320, a+80, 183536, 4808112)
	b = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	hx = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = hx
	hy = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = hy
	Fn10157(m, a+2304, a+64, 97528, 4808184)
	b = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	hz = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = hA
	hB = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = hB
	hC = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = hC
	Fn9900(m, a+2288, a+48, a+32)
	b = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	eh = *(*int32)(unsafe.Add(b, uint32(a)+2360))
	if eh == 0 {
		goto F
	}
	hD = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = hD
	hE = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a))) = hF
	hG = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = hG
	Fn9166(m, a+2272, a+16, 97528, a, 4808256, 1)
	b = m.M
	ei = m.ExcPending
	if ei == 0 {
		h = aA
		goto W
	}
a:
	return
F:
	Fn10017(m, 42, 96824)
	b = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aL = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = aL
	goto d
b:
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	if ez != 0 {
		goto ab
	}
	hJ = *(*float64)(unsafe.Add(b, uint32(a)+2496))
	if base.I32_trunc_sat_f64_u(hJ) == 0 {
		goto ac
	}
ab:
	Fn10117(m)
	b = m.M
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = eB
	Fn9116(m, a+2176, a+1696)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
ac:
	eC = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = eD
	Fn10157(m, a+2176, a+1680, 621896, 4809696)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = aG
	Fn10157(m, a+2176, a+1664, 183536, 4809768)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = U
	Fn10157(m, a+2176, a+1648, 97528, 4809840)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = aJ
	eE = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = eF
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aI
	Fn9900(m, a+2512, a+1632, a+1616)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(b, uint32(a)+2552))
	if cB == 0 {
		goto ad
	}
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = eJ
	Fn9166(m, a+2176, a+1600, 97528, a+1584, 4809912, 1)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if cD == 0 {
		goto ae
	}
	eK = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = eL
af:
	m.G0 = a + 4608
	return
M:
	et = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = eu
	Fn9207(m, a+2176, a+1728)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = ew
	hI = *(*float64)(unsafe.Add(b, uint32(a)+2496))
	J = d + base.I32_trunc_sat_f64_u(hI)
	cs = *(*int32)(unsafe.Add(b, uint32(J)))
	if uint32(cs) < 3 {
		goto k
	}
	ct = *(*int32)(unsafe.Add(b, uint32(J)+8))
	if uint32(ct) <= 2 {
		goto k
	}
	cu = *(*int32)(unsafe.Add(b, uint32(J)+4))
	k = *(*int64)(unsafe.Add(b, uint32(d+cu)+16))
	if k == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(k) {
		goto ag
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = k
l:
	aF = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	if 1 < uint64(aF+-1) {
		goto ah
	}
	b9 = *(*float64)(unsafe.Add(b, uint32(a)+2144))
	ca = float64(0)
	if base.F64_gt(b9, ca)|base.F64_lt(b9, ca) != 1 {
		x = f
		goto e
	}
	goto b
N:
	if j&4398046511104 != 0 {
		aj = a + 2176
		*(*int64)(unsafe.Add(b, uint32(aj)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2176)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto d
k:
	aE = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = aE
	goto l
ag:
	if k&4398046511104 != 0 {
		ak = a + 2144
		*(*int64)(unsafe.Add(b, uint32(ak)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ak))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2144)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto l
ah:
	if aF == 0 {
		x = f
		goto e
	}
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = ey
	cv = Fn10003(m, a+1712)
	b = m.M
	if cv == 0 {
		x = f
		goto e
	}
	goto b
ad:
	Fn10017(m, 42, 96824)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	aK = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aK
	*(*int64)(unsafe.Add(b, uint32(l0))) = aK
	goto af
G:
	if an != 67 {
		goto ai
	}
	a0 = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = a0
	a1 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = a1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = e3
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = a1
	Fn9060(m, a+2176, a+1360, a+1344)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
aj:
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	hN = *(*float64)(unsafe.Add(b, uint32(a)+2176))
	Z = e6
	L = 0
	ag = hN
	aa = aV
	goto E
ak:
	aY = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = aY
	aZ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = aZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = e1
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aZ
	Fn9060(m, a+2176, a+1424, a+1408)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto G
R:
	cQ = *(*int32)(unsafe.Add(b, uint32(u)+4))
	l = *(*int64)(unsafe.Add(b, uint32(d+cQ)+8))
	if l == 0 {
		goto D
	}
	if 18444492273895866367 < uint64(l) {
		goto al
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = l
	goto g
B:
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = eW
	Fn9207(m, a+2176, a+1488)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = eY
	Fn9207(m, a+2176, a+1472)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	hM = *(*float64)(unsafe.Add(b, uint32(a)+2176))
	Z = eZ
	L = base.B2i32(aS == 0) | base.B2i32(al != 0)
	ag = hM
	aa = X
	goto E
z:
	an = y & -129
	if an == 67 {
		goto ak
	}
	aW = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = aW
	aX = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = aX
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = eU
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aX
	Fn9878(m, a+2176, a+1456, a+1440)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto G
P:
	aT = int64(uint64(z)>>43) & 255
	goto Q
al:
	if l&4398046511104 != 0 {
		ao = a + 2176
		*(*int64)(unsafe.Add(b, uint32(ao)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ao))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2176)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto g
ai:
	a2 = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = a2
	a3 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = a3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = e5
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = a3
	Fn9878(m, a+2176, a+1392, a+1376)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto aj
i:
	b4 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = b4
	goto j
h:
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	if fp != 0 {
		goto am
	}
	if N == 0 {
		goto an
	}
am:
	Fn10117(m)
	b = m.M
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = fr
	Fn9116(m, a+2176, a+1232)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
an:
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = ft
	Fn10157(m, a+2176, a+1216, 622176, 4808328)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	bc = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = bd
	ce = *(*float64)(unsafe.Add(b, uint32(a)+2176))
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = ce
	be = bd & 4294967295
	if be == 72 {
		goto ao
	}
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = fv
	Fn9115(m, a+2176, a+1200)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = bf
	Fn10116(m, a+1184)
	b = m.M
ao:
	au = base.I32_trunc_sat_f64_u(ce)
	Q = d + au
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	hQ = *(*float64)(unsafe.Add(b, uint32(a)+2192))
	B = T
	g = 0
	p = fw
	t = hQ
H:
	if be != 72 {
		goto ap
	}
	av = *(*int32)(unsafe.Add(b, uint32(Q)))
	if av <= g {
		goto m
	}
	if uint32(av) <= uint32(g) {
		goto n
	}
	c8 = *(*int32)(unsafe.Add(b, uint32(Q)+8))
	if uint32(c8) <= uint32(g) {
		goto n
	}
	c9 = *(*int32)(unsafe.Add(b, uint32(Q)+4))
	q = *(*int64)(unsafe.Add(b, uint32(d+c9+g<<3)))
	if q == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(q) {
		goto aq
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = q
o:
	ab = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = ab
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = fF
	if base.I32_wrap_i64(ab) != 0 {
		bm = ab
		goto ar
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2000)) = base.F64_convert_i32_u(au)
	bk = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bk
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = fG
	Fn9424(m, a+2176, a+1120, g)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = bl
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = fH
	bm = bl
ar:
	S = g + 1
	s = bm
	ay = a + 2400
as:
	v = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = v
	C = s + -1
	az = base.I32_wrap_i64(C)
	e = *(*float64)(unsafe.Add(b, uint32(ay)))
	dh = base.B2i32(3 < uint64(C))
	if 3 < uint64(C) {
		goto p
	}
	switch az {
	default:
	case 1, 2:
		goto p
	case 3:
		goto at
	}
	bn = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(bn) {
		goto au
	}
	bo = bn
av:
	ac = bo
I:
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = ac
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = fO
	Fn9927(m, a+2176, 2, H+7349, a+1104, l2, a+1088, a+1072, 1, a+1928)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bp
	Fn9115(m, a+2176, a+1056)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = br
	Fn10116(m, a+1040)
	b = m.M
	D = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = D
	fP = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = fQ
	dk = Fn9956(m, a+1024, a+1008, 0)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if dk != 0 {
		goto aw
	}
ax:
	fR = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = fS
	Fn9957(m, a+2176, a+992)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = fW
	dn = Fn9958(m, a+976)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if dn == 0 {
		goto ay
	}
	fX = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = fY
	Fn9477(m, a+2176, a+960)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = f0
ay:
	bt = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bt
	Fn10157(m, a+2176, a+944, 183536, 4808400)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = bv
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = f2
	Fn10157(m, a+2176, a+928, 183536, 4808472)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bx
	Fn10157(m, a+2176, a+912, 97528, 4808544)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = bA
	f3 = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = f4
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bz
	Fn9900(m, a+2176, a+896, a+880)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = f6
	du = *(*int32)(unsafe.Add(b, uint32(a)+2312))
	if du == 0 {
		goto az
	}
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ga
	Fn9166(m, a+2176, a+864, 97528, a+848, 4808616, 1)
	b = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	E = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = E
	gb = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = gc
	dw = Fn9956(m, a+832, a+816, 0)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if dw == 0 {
		goto ax
	}
aw:
	gd = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	if gd != 0 {
		goto aA
	}
	hT = *(*float64)(unsafe.Add(b, uint32(a)+2368))
	if base.I32_trunc_sat_f64_u(hT) == 0 {
		goto aB
	}
aA:
	Fn10117(m)
	b = m.M
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = gf
	Fn9116(m, a+2176, a+800)
	b = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
aB:
	w = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = w
	if 3 < uint64(C) {
		goto q
	}
	switch az {
	default:
	case 1, 2:
		goto q
	case 3:
		goto aC
	}
	bB = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(bB) {
		goto aD
	}
	bC = bB
aE:
	ad = bC
J:
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = ad
	gh = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = gm
	Fn9927(m, a+2176, 2, H+7351, a+784, l2, a+768, a+752, 1, a+1856)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bD
	Fn9115(m, a+2176, a+736)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bF
	Fn10116(m, a+720)
	b = m.M
	F = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = F
	gn = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = gp
	dB = Fn9956(m, a+704, a+688, 0)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if dB != 0 {
		goto aF
	}
aG:
	gq = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = gr
	Fn9957(m, a+2176, a+672)
	b = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = gv
	dE = Fn9958(m, a+656)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if dE == 0 {
		goto aH
	}
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = gx
	Fn9477(m, a+2176, a+640)
	b = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = gz
aH:
	bH = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bH
	Fn10157(m, a+2176, a+624, 183536, 4808688)
	b = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = bJ
	gA = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = gB
	Fn10157(m, a+2176, a+608, 183536, 4808760)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bL
	Fn10157(m, a+2176, a+592, 97528, 4808832)
	b = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = bO
	gC = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = gD
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bN
	Fn9900(m, a+2176, a+576, a+560)
	b = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	gE = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = gF
	dL = *(*int32)(unsafe.Add(b, uint32(a)+2312))
	if dL == 0 {
		goto aI
	}
	gG = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = gJ
	Fn9166(m, a+2176, a+544, 97528, a+528, 4808904, 1)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	G = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = G
	gK = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = gL
	dN = Fn9956(m, a+512, a+496, 0)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if dN == 0 {
		goto aG
	}
aF:
	gM = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	if gM != 0 {
		goto aJ
	}
	hU = *(*float64)(unsafe.Add(b, uint32(a)+2368))
	if base.I32_trunc_sat_f64_u(hU) == 0 {
		goto aK
	}
aJ:
	Fn10117(m)
	b = m.M
	gN = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = gO
	Fn9116(m, a+2176, a+480)
	b = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
aK:
	*(*float64)(unsafe.Add(b, uint32(a)+2240)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = s
	if s == 0 {
		goto K
	}
	if s != 7 {
		goto aL
	}
	if base.I32_trunc_sat_f64_u(e) == 0 {
		goto K
	}
aL:
	gP = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = gQ
	Fn10157(m, a+2176, a+464, 594632, 4808976)
	b = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = bP
	gR = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = gS
	Fn10157(m, a+2176, a+448, 3152, 4809048)
	b = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = bR
	gT = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = gU
	Fn10157(m, a+2176, a+432, 183536, 4809120)
	b = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = bT
	gV = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = gW
	Fn10157(m, a+2352, a+416, 183536, 4809192)
	b = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = gY
	Fn10157(m, a+2176, a+400, 97528, 4809264)
	b = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = bW
	gZ = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = g0
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bV
	Fn9900(m, a+2176, a+384, a+368)
	b = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = g2
	dW = *(*int32)(unsafe.Add(b, uint32(a)+2376))
	if dW == 0 {
		goto aM
	}
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = g6
	Fn9166(m, a+2176, a+352, 97528, a+336, 4809336, 1)
	b = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ha
	Fn10157(m, a+2176, a+320, 139696, 4809408)
	b = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bX
	dZ = Fn10129(m, a+304, 98552, 18)
	b = m.M
	if dZ != 0 {
		goto aN
	}
	hb = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = hc
	Fn10157(m, a+2176, a+288, 139696, 4809480)
	b = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bZ
	d1 = Fn10129(m, a+272, 98512, 12)
	b = m.M
	if d1 == 0 {
		g = S
		goto H
	}
aN:
	hd = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = hd
	he = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = he
	Fn10157(m, a+2176, a+256, 597000, 4809552)
	b = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = b1
	Fn10157(m, a+2176, a+240, 596928, 4809624)
	b = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	hf = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = hf
	hg = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = hg
	if B == 6 {
		b3 = p
		ch = t
		goto aO
	}
	d4 = Fn10113(m, H+8323, l2)
	b = m.M
	b3 = 6
	ch = base.F64_convert_i32_u(d4)
aO:
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = i
	hh = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = hh
	hi = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = hi
	hj = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = hk
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = i
	hl = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = hm
	Fn5739(m, a+2176, a+224, l2, a+208, a+192, a+176, a+160)
	b = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	B = 6
	g = S
	p = b3
	t = ch
	goto H
X:
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = fj
	Fn9207(m, a+2176, a+1264)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = fl
	c1 = *(*int32)(unsafe.Add(b, uint32(O)))
	if uint32(c1) < 3 {
		goto r
	}
	c2 = *(*int32)(unsafe.Add(b, uint32(O)+8))
	if uint32(c2) <= 2 {
		goto r
	}
	c3 = *(*int32)(unsafe.Add(b, uint32(O)+4))
	o = *(*int64)(unsafe.Add(b, uint32(d+c3)+16))
	if o == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(o) {
		goto aP
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = o
s:
	bb = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	if 1 < uint64(bb+-1) {
		goto aQ
	}
	cc = *(*float64)(unsafe.Add(b, uint32(a)+2016))
	cd = float64(0)
	if base.F64_gt(cc, cd)|base.F64_lt(cc, cd) != 1 {
		goto t
	}
	goto h
Y:
	if n&4398046511104 != 0 {
		as = a + 2176
		*(*int64)(unsafe.Add(b, uint32(as)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(as))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2176)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto j
r:
	ba = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = ba
	goto s
aP:
	if o&4398046511104 != 0 {
		at = a + 2016
		*(*int64)(unsafe.Add(b, uint32(at)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(at))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2016)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto s
t:
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	af = fo
	aA = h
	goto aa
aQ:
	if bb == 0 {
		goto t
	}
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = fn
	c4 = Fn10003(m, a+1248)
	b = m.M
	if c4 != 0 {
		goto h
	}
	goto t
aM:
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = p
	*(*float64)(unsafe.Add(b, uint32(a)+2192)) = t
	Fn10017(m, 42, 96824)
	b = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = p
	*(*float64)(unsafe.Add(b, uint32(a)+2192)) = t
	Fn10017(m, 42, 96968)
	b = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = p
	*(*float64)(unsafe.Add(b, uint32(a)+2192)) = t
	Fn10017(m, 42, 96824)
	b = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = p
	*(*float64)(unsafe.Add(b, uint32(a)+2192)) = t
	Fn10017(m, 42, 96824)
	b = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bj = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = bj
	goto o
m:
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = p
	*(*float64)(unsafe.Add(b, uint32(a)+2192)) = t
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	if fC != 0 {
		goto aR
	}
	hS = *(*float64)(unsafe.Add(b, uint32(a)+2416))
	if base.I32_trunc_sat_f64_u(hS) == 0 {
		T = B
		f = x
		goto y
	}
aR:
	Fn10117(m)
	b = m.M
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = fE
	Fn9116(m, a+2176, a+1136)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	T = B
	f = x
	goto y
ap:
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = fy
	Fn9207(m, a+2256, a+1168)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	hR = *(*float64)(unsafe.Add(b, uint32(a)+2416))
	R = d + base.I32_trunc_sat_f64_u(hR)
	db = *(*int32)(unsafe.Add(b, uint32(R)))
	if uint32(db) < 3 {
		goto u
	}
	dc = *(*int32)(unsafe.Add(b, uint32(R)+8))
	if uint32(dc) <= 2 {
		goto u
	}
	dd = *(*int32)(unsafe.Add(b, uint32(R)+4))
	r = *(*int64)(unsafe.Add(b, uint32(d+dd)+16))
	if r == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(r) {
		goto aS
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = r
v:
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	if 1 < uint64(bi+-1) {
		goto aT
	}
	cf = *(*float64)(unsafe.Add(b, uint32(a)+1984))
	cg = float64(0)
	if base.F64_gt(cf, cg)|base.F64_lt(cf, cg) != 1 {
		goto w
	}
	goto m
aq:
	if q&4398046511104 != 0 {
		aw = a + 2176
		*(*int64)(unsafe.Add(b, uint32(aw)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2176)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto o
u:
	bh = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = bh
	goto v
aS:
	if r&4398046511104 != 0 {
		ax = a + 1984
		*(*int64)(unsafe.Add(b, uint32(ax)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ax))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1984)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto v
w:
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	S = g
	s = fB
	ay = a + 2256
	goto as
aT:
	if bi == 0 {
		goto w
	}
	fz = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = fA
	de = Fn10003(m, a+1152)
	b = m.M
	if de != 0 {
		goto m
	}
	goto w
p:
	ac = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto I
at:
	if base.F64_ge(e, float64(0)) == 0 {
		goto aU
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto p
	}
aU:
	fI = Fn9997(m, e)
	b = m.M
	ac = fI
	goto I
au:
	bo = 9221120237041090560
	goto av
q:
	ad = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto J
aC:
	if base.F64_ge(e, float64(0)) == 0 {
		goto aV
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto q
	}
aV:
	gg = Fn9997(m, e)
	b = m.M
	ad = gg
	goto J
aD:
	bC = 9221120237041090560
	goto aE
	goto F
}
func Fn5890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.M
	var cm, a, cn, co, x, cp, cq, cr, cs, ae, d, F, af, G, g, ag int32
	var ct, cu, cv, H, cw, cx, cy, ah, cz, cA, cB, cC, s, t, cD, ai int32
	var I, q, cE, cF, cG, cH, cI, cJ, aj, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, J, cS, cT, cU, ak, K, e, al, cV, cW, cX, cY, L, cZ, c0 int32
	var c1, am, c2, f, c3, an, c4, c5, ao, c6, c7, y, c8, c9, da, db int32
	var dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr int32
	var ds, dt, du, dv, dw, dx, dy, dz, dA, dB, ap, N, aq, dC, ar, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT int32
	var dU, as, at, au, i, dV, av, dW, dX, dY, dZ, d0, d1, d2, d3, d4 int32
	var z, d5, aw, d6, d7, d8, d9, ea, eb int32
	var c, ec, ed, ee, ef, ax, ay, eg, eh, ei, ej, O, k, ek, el, em int64
	var en, l, az, aA, eo, ep, eq, er, es, et, eu, aB, aC, aD, ev, aE int64
	var ew, ex, P, aF, aG, ey, ez, aH, aI, Q, aJ, A, u, eA, aK, aL int64
	var eB, aM, aN, aO, eC, eD, eE, eF, eG, eH, eI, n, aP, aQ, eJ, eK int64
	var aR, aS, eL, eM, aT, aU, eN, eO, eP, aV, R, eQ, aW, eR, eS, aX int64
	var S, T, eT, eU, eV, eW, aY, aZ, a0, eX, eY, eZ, e0, B, o, e1 int64
	var U, a1, e2, e3, V, e4, e5, W, p, a2, a3, e6, e7, r, e8, e9 int64
	var X, fa, fb, fc, fd, fe, ff, h, fg, fh, a4, a5, fi, fj, fk, fl int64
	var a6, a7, fm, fn, fo, fp, a8, a9, ba, fq, fr, fs, ft, bb, bc, fu int64
	var fv, fw, fx, fy, fz, bd, fA, fB, fC, fD, be, bf, fE, fF, bg, bh int64
	var bi, bj, fG, fH, fI, fJ, fK, fL, bk, bl, bm, bn, fM, fN, fO, fP int64
	var fQ, fR, bo, bp, fS, fT, fU, fV, bq, fW, fX, fY, fZ, br, bs, Y int64
	var f0, f1, f2, bt, bu, bv, bw, bx, f3, f4, f5, f6, v, by, bz, bA int64
	var bB, f7, f8, f9, ga, gb, C, gc, gd, ge, gf, gg, gh, gi, gj, gk int64
	var gl, bC, gm, gn, bD, bE, bF, gp, gq, gr, gs, gt, gu, gv, bG, bH int64
	var bI, gw, gx, gy, gz, gA, D, gB, gC, gD, gE, gF, gG, gH, gI, bJ int64
	var gJ, gK, gL, gM, bK, bL, bM, bN, gN, gO, gP, gQ, bO, bP, gR, gS int64
	var gT, gU, bQ, gV, bR, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6 int64
	var bS, bT, g7, g8, bU, bV, g9, ha, bW, bX, bY, bZ, hb, hc, hd, he int64
	var hf, hg, hh, b0, hi, hj, hk, hl, hm, hn, Z, b1, b2, j, ho, hp int64
	var hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA int64
	var hB, hC, b3, b4, hD, hE, hF, hG, hH, hI, aa, b5, hJ, b6, hK, ab float64
	var ac, hL, b7, b8, w, ad, E, b9, ca, cb, cc, cd, ce, hM, hN, cf float64
	var cg, hO, hP, ch, ci, hQ, hR, cj, ck, cl, hS, hT, hU, hV, hW float64
	_ = c6
	cm = m.G0
	a = cm - 4688
	m.G0 = a
	if 33030144 <= uint32(a+2624) {
		goto v
	}
	cn = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(cn-(a+2624)) < 131073 {
		goto v
	}
	Fn8678(m, a+2624)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
v:
	c = 0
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
	x = Fn10114(m, l2, 1)
	b = m.M
	ec = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = ed
	Fn10157(m, a+2608, a+1856, 127048, 5171424)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = ef
	Fn10157(m, a+2592, a+1840, 622128, 5171496)
	b = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	ax = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = ax
	hB = *(*float64)(unsafe.Add(b, uint32(a)+2592))
	ay = int64(*(*uint32)(unsafe.Add(b, uint32(a)+2600)))
	if ay == 72 {
		goto O
	}
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = eh
	Fn9115(m, a+2576, a+1824)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = ej
	Fn10116(m, a+1808)
	b = m.M
O:
	cs = 0
	ae = *(*int32)(unsafe.Add(b, _consts[53]))
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	F = d + x
	af = base.I32_trunc_sat_f64_u(hB)
	G = d + af
	O = 0
	g = cs
w:
	if ay != 72 {
		goto P
	}
	ag = *(*int32)(unsafe.Add(b, uint32(G)))
	if ag <= g {
		goto e
	}
	if uint32(ag) <= uint32(g) {
		goto f
	}
	ct = *(*int32)(unsafe.Add(b, uint32(G)+8))
	if uint32(ct) <= uint32(g) {
		goto f
	}
	cu = *(*int32)(unsafe.Add(b, uint32(G)+4))
	k = *(*int64)(unsafe.Add(b, uint32(d+cu+g<<3)))
	if k == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(k) {
		goto Q
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = k
g:
	aD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = aD
	ev = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = ev
	if base.I32_wrap_i64(aD) != 0 {
		goto R
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2160)) = base.F64_convert_i32_u(af)
	aE = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = aE
	ew = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = ew
	Fn9424(m, a+2544, a+1744, g)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
R:
	s = g + 1
h:
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = ex
	P = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = P
	aF = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = aF
	t = base.I32_wrap_i64(aF)
	if uint32(t+-80) < 12 {
		aM = P
		goto x
	}
	hE = *(*float64)(unsafe.Add(b, uint32(a)+2560))
	aG = 0
	if t == 72 {
		A = aG
		goto y
	}
	if t == 195 {
		A = aG
		goto y
	}
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = ez
	Fn9115(m, a+4672, a+1728)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = aH
	Fn10116(m, a+1712)
	b = m.M
	hF = *(*float64)(unsafe.Add(b, uint32(a)+2544))
	ai = base.I32_trunc_sat_f64_u(hF)
	Q = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	aJ = Q & 4294967295
	if aJ != 0 {
		goto z
	}
	if ai != 0 {
		goto z
	}
	A = Q
y:
	if t != 72 {
		aM = A
		goto x
	}
	I = base.I32_trunc_sat_f64_u(hE)
	q = d + I
	cE = *(*int32)(unsafe.Add(b, uint32(q)))
	if cE == 0 {
		goto i
	}
	cF = *(*int32)(unsafe.Add(b, uint32(q)+8))
	if cF == 0 {
		goto i
	}
	cG = *(*int32)(unsafe.Add(b, uint32(q)+4))
	u = *(*int64)(unsafe.Add(b, uint32(d+cG)))
	if u == 0 {
		goto i
	}
	if uint64(u) <= 18444492273895866367 {
		goto A
	}
	if u&4398046511104 == 0 {
		goto S
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
	eA = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))))
	aK = eA
T:
	if aK != 0 {
		goto A
	}
i:
	*(*float64)(unsafe.Add(b, uint32(a)+2128)) = base.F64_convert_i32_u(I)
	aL = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = aL
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = eB
	Fn9424(m, a+4672, a+1696, 0)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
A:
	cI = *(*int32)(unsafe.Add(b, uint32(q)))
	if uint32(cI) < 2 {
		goto B
	}
	cJ = *(*int32)(unsafe.Add(b, uint32(q)+8))
	if 1 < uint32(cJ) {
		goto U
	}
B:
	aV = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = aV
j:
	R = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = R
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = eQ
	if base.I32_wrap_i64(R) != 0 {
		aX = R
		goto V
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2080)) = base.F64_convert_i32_u(I)
	aW = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = aW
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = eR
	Fn9424(m, a+2512, a+1680, 1)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	aX = eS
V:
	hI = *(*float64)(unsafe.Add(b, uint32(a)+2512))
	J = 0
	aa = hI
	S = aX
	T = A
C:
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = S
	*(*float64)(unsafe.Add(b, uint32(a)+2528)) = aa
	if T != 0 {
		goto W
	}
	if J == 0 {
		goto X
	}
W:
	Fn10117(m)
	b = m.M
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = eU
	Fn9116(m, a+4672, a+1504)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
X:
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = eW
	Fn10157(m, a+4672, a+1488, 622176, 5171568)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	aY = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = aZ
	b5 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*float64)(unsafe.Add(b, uint32(a)+2512)) = b5
	a0 = aZ & 4294967295
	if a0 == 72 {
		goto Y
	}
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = eY
	Fn9115(m, a+2496, a+1472)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = e0
	Fn10116(m, a+1456)
	b = m.M
Y:
	ak = base.I32_trunc_sat_f64_u(b5)
	K = d + ak
	B = O
	e = 0
b:
	if a0 != 72 {
		goto Z
	}
	al = *(*int32)(unsafe.Add(b, uint32(K)))
	if al <= e {
		goto k
	}
	if uint32(al) <= uint32(e) {
		goto d
	}
	cV = *(*int32)(unsafe.Add(b, uint32(K)+8))
	if uint32(cV) <= uint32(e) {
		goto d
	}
	cW = *(*int32)(unsafe.Add(b, uint32(K)+4))
	o = *(*int64)(unsafe.Add(b, uint32(d+cW+e<<3)))
	if o == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(o) {
		goto aa
	}
	ab = base.F64_reinterpret_i64(o)
	V = 1
D:
	w = ab
	r = V
	f = e + 1
l:
	*(*float64)(unsafe.Add(b, uint32(a)+2480)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = r
	if r == 0 {
		goto E
	}
	if r != 7 {
		goto ab
	}
	if base.I32_trunc_sat_f64_u(w) == 0 {
		goto E
	}
ab:
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = e9
	Fn10157(m, a+4672, a+1376, 3152, 5171640)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	ad = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	X = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*uint8)(unsafe.Add(b, uint32(F)+16)) = uint8(X)
	*(*float64)(unsafe.Add(b, uint32(F)+8)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = X
	*(*float64)(unsafe.Add(b, uint32(a)+2464)) = ad
	an = base.I32_wrap_i64(X)
	if uint32(an) < 3 {
		goto ac
	}
	Fn10056(m, x)
	b = m.M
ac:
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = fb
	Fn10157(m, a+2432, a+1360, 594632, 5171712)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = ff
	Fn10157(m, a+2416, a+1344, 111736, 5171784)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(b, uint32(l8)))
	ao = a + 2416
	h = *(*int64)(unsafe.Add(b, uint32(l8)+8))
	c6 = base.B2i32(h == 0)
	if h == 0 {
		y = ao
		goto F
	}
	if h != 7 {
		goto ad
	}
	if base.I32_trunc_sat_f64_u(E) == 0 {
		y = ao
		goto F
	}
ad:
	fg = *(*int64)(unsafe.Add(b, uint32(l8)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(l8)))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = fh
	Fn10157(m, a+2368, a+1328, 678376, 5171856)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	y = a + 2368
F:
	a4 = *(*int64)(unsafe.Add(b, uint32(y)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(y)))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = a4
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = fj
	Fn10157(m, a+2384, a+1312, 183536, 5171928)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = fl
	Fn10157(m, a+4672, a+1296, 593888, 5172000)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = a7
	fm = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = fn
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = a6
	Fn9886(m, a+2352, a+1280, a+1264)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = fp
	Fn10157(m, a+4672, a+1248, 139696, 5172072)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = a8
	dc = Fn10129(m, a+1232, 598792, 12)
	b = m.M
	if dc == 0 {
		goto G
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	if 1 < uint64(ba+-1) {
		goto ae
	}
	b9 = *(*float64)(unsafe.Add(b, uint32(a)+2352))
	ca = float64(0)
	if base.F64_gt(b9, ca)|base.F64_lt(b9, ca) != 1 {
		goto m
	}
G:
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = fR
	Fn10157(m, a+4672, a+928, 139696, 5173152)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bo
	dr = Fn10129(m, a+912, 594400, 9)
	b = m.M
	if dr != 0 {
		goto n
	}
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = fV
	Fn5892(m, a+4672, a+896, a+880)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	if 1 < uint64(bq+-1) {
		goto af
	}
	cd = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	ce = float64(0)
	if base.F64_gt(cd, ce)|base.F64_lt(cd, ce) == 1 {
		goto n
	}
c:
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = g6
	Fn10157(m, a+4672, a+224, 139696, 5175240)
	b = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bS
	d0 = Fn10129(m, a+208, 98552, 18)
	b = m.M
	if d0 != 0 {
		goto ag
	}
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g8
	Fn10157(m, a+4672, a+192, 139696, 5175312)
	b = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bU
	d2 = Fn10129(m, a+176, 98512, 12)
	b = m.M
	if d2 == 0 {
		e = f
		goto b
	}
ag:
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ha
	Fn10157(m, a+4672, a+160, 597000, 5175384)
	b = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bW
	Fn10157(m, a+4672, a+144, 596928, 5175456)
	b = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = bY
	hb = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = hd
	he = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = he
	if h == 0 {
		goto H
	}
	if h != 7 {
		goto ah
	}
	if base.I32_trunc_sat_f64_u(E) == 0 {
		goto H
	}
ah:
	hf = *(*int64)(unsafe.Add(b, uint32(l8)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = hf
	hg = *(*int64)(unsafe.Add(b, uint32(l8)))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = hg
	Z = B
ai:
	if base.I32_wrap_i64(Z) == 6 {
		b2 = Z
		goto aj
	}
	b1 = 6
	d8 = Fn10113(m, ae+8215, x)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = b1
	*(*float64)(unsafe.Add(b, uint32(a)+2176)) = base.F64_convert_i32_u(d8)
	b2 = b1
aj:
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = j
	d9 = *(*int32)(unsafe.Add(b, uint32(F)))
	ho = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ho
	hp = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = hp
	hq = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = hq
	hr = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = hr
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = j
	hs = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = hs
	ht = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ht
	hu = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = hv
	hw = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = hw
	hx = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a))) = hx
	Fn5890(m, a+4672, a+96, d9, a+80, a+64, a+48, a+32, a+16, a)
	b = m.M
	ea = m.ExcPending
	if ea == 0 {
		B = b2
		e = f
		goto b
	}
a:
	return
f:
	aC = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = aC
	goto g
e:
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	if eq != 0 {
		goto ak
	}
	hD = *(*float64)(unsafe.Add(b, uint32(a)+2576))
	if base.I32_trunc_sat_f64_u(hD) == 0 {
		goto al
	}
ak:
	Fn10117(m)
	b = m.M
	er = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = es
	Fn9116(m, a+4672, a+1760)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
al:
	cB = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if cB == 0 {
		goto am
	}
	et = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = eu
an:
	m.G0 = a + 4688
	return
P:
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = el
	Fn9207(m, a+4672, a+1792)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = en
	hC = *(*float64)(unsafe.Add(b, uint32(a)+2576))
	H = d + base.I32_trunc_sat_f64_u(hC)
	cw = *(*int32)(unsafe.Add(b, uint32(H)))
	if uint32(cw) < 3 {
		goto o
	}
	cx = *(*int32)(unsafe.Add(b, uint32(H)+8))
	if uint32(cx) <= 2 {
		goto o
	}
	cy = *(*int32)(unsafe.Add(b, uint32(H)+4))
	l = *(*int64)(unsafe.Add(b, uint32(d+cy)+16))
	if l == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(l) {
		goto ao
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = l
p:
	aA = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	if 1 < uint64(aA+-1) {
		goto ap
	}
	b3 = *(*float64)(unsafe.Add(b, uint32(a)+2144))
	b4 = float64(0)
	if base.F64_gt(b3, b4)|base.F64_lt(b3, b4) != 1 {
		s = g
		goto h
	}
	goto e
Q:
	if k&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto g
o:
	az = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = az
	goto p
ao:
	if l&4398046511104 != 0 {
		ah = a + 2144
		*(*int64)(unsafe.Add(b, uint32(ah)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ah))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2144)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto p
ap:
	if aA == 0 {
		s = g
		goto h
	}
	eo = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = ep
	cz = Fn10003(m, a+1776)
	b = m.M
	if cz == 0 {
		s = g
		goto h
	}
	goto e
am:
	aB = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aB
	*(*int64)(unsafe.Add(b, uint32(l0))) = aB
	goto an
I:
	if aj != 67 {
		goto aq
	}
	aR = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = aR
	aS = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = aS
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = eM
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = aS
	Fn9060(m, a+4672, a+1536, a+1520)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
ar:
	eP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	hH = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	J = 0
	aa = hH
	S = eP
	T = aM
	goto C
as:
	aP = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = aP
	aQ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = aQ
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = eK
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = aQ
	Fn9060(m, a+4672, a+1600, a+1584)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto I
U:
	cN = *(*int32)(unsafe.Add(b, uint32(q)+4))
	n = *(*int64)(unsafe.Add(b, uint32(d+cN)+8))
	if n == 0 {
		goto B
	}
	if 18444492273895866367 < uint64(n) {
		goto at
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = n
	goto j
z:
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = eF
	Fn9207(m, a+4672, a+1664)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = eH
	Fn9207(m, a+4672, a+1648)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	hG = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	J = base.B2i32(aJ == 0) | base.B2i32(ai != 0)
	aa = hG
	S = eI
	T = Q
	goto C
x:
	aj = t & -129
	if aj == 67 {
		goto as
	}
	aN = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = aN
	aO = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = aO
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = eD
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aO
	Fn9878(m, a+4672, a+1632, a+1616)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto I
S:
	aK = int64(uint64(u)>>43) & 255
	goto T
at:
	if n&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto j
aq:
	aT = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = aT
	aU = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = aU
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = eO
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = aU
	Fn9878(m, a+4672, a+1568, a+1552)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto ar
k:
	hy = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	if hy != 0 {
		goto au
	}
	hW = *(*float64)(unsafe.Add(b, uint32(a)+2496))
	if base.I32_trunc_sat_f64_u(hW) == 0 {
		O = B
		g = s
		goto w
	}
au:
	Fn10117(m)
	b = m.M
	hz = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = hA
	Fn9116(m, a+4672, a+1408)
	b = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	O = B
	g = s
	goto w
Z:
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = e5
	Fn9207(m, a+4672, a+1440)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	ac = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	hL = *(*float64)(unsafe.Add(b, uint32(a)+2496))
	L = d + base.I32_trunc_sat_f64_u(hL)
	cZ = *(*int32)(unsafe.Add(b, uint32(L)))
	if uint32(cZ) < 3 {
		goto q
	}
	c0 = *(*int32)(unsafe.Add(b, uint32(L)+8))
	if uint32(c0) <= 2 {
		goto q
	}
	c1 = *(*int32)(unsafe.Add(b, uint32(L)+4))
	p = *(*int64)(unsafe.Add(b, uint32(d+c1)+16))
	if p == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(p) {
		goto av
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = p
r:
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	if 1 < uint64(a3+-1) {
		goto aw
	}
	b7 = *(*float64)(unsafe.Add(b, uint32(a)+2016))
	b8 = float64(0)
	if base.F64_gt(b7, b8)|base.F64_lt(b7, b8) != 1 {
		w = ac
		r = W
		f = e
		goto l
	}
	goto k
d:
	*(*float64)(unsafe.Add(b, uint32(a)+2032)) = base.F64_convert_i32_u(ak)
	a1 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = a1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = e2
	Fn9424(m, a+4672, a+1392, e)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	hK = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	ab = hK
	V = e3
	goto D
aa:
	if o&4398046511104 == 0 {
		goto ax
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	hJ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	b6 = hJ
	U = e1
ay:
	if base.I32_wrap_i64(U) != 0 {
		ab = b6
		V = U
		goto D
	}
	goto d
ax:
	b6 = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	U = int64(uint64(o)>>43) & 255
	goto ay
q:
	a2 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = a2
	goto r
av:
	if p&4398046511104 != 0 {
		am = a + 2016
		*(*int64)(unsafe.Add(b, uint32(am)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(am))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2016)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto r
aw:
	if a3 == 0 {
		w = ac
		r = W
		f = e
		goto l
	}
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = e7
	c2 = Fn10003(m, a+1424)
	b = m.M
	if c2 != 0 {
		goto k
	}
	w = ac
	r = W
	f = e
	goto l
E:
	Fn10017(m, 42, 96968)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if h == 0 {
		goto s
	}
	if h != 7 {
		goto az
	}
	if base.I32_trunc_sat_f64_u(E) == 0 {
		goto s
	}
az:
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = ft
	Fn10157(m, a+4672, a+1200, 111656, 5172144)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = bb
	Fn10157(m, a+2336, a+1184, 183536, 5172216)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = fv
	Fn10157(m, a+2320, a+1168, 111736, 5172288)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = fz
	Fn9886(m, a+2000, a+1152, a+1136)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	if 1 < uint64(bd+-1) {
		goto aA
	}
	cb = *(*float64)(unsafe.Add(b, uint32(a)+2000))
	cc = float64(0)
	if base.F64_gt(cb, cc)|base.F64_lt(cb, cc) != 1 {
		e = f
		goto b
	}
s:
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = fD
	Fn10157(m, a+4672, a+1104, 111656, 5172864)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = be
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = fF
	Fn10157(m, a+4672, a+1088, 111688, 5172936)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = bh
	bi = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = bi
	bj = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = bj
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = fH
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bg
	fI = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = fJ
	Fn5891(m, a+2304, a+1072, a+1056, a+1040, a+1024)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = fL
	Fn10157(m, a+4672, a+1008, 183536, 5173008)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = bk
	Fn10157(m, a+4672, a+992, 111736, 5173080)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = bn
	fM = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = fN
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bm
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = fP
	Fn9901(m, a+4672, a+976, a+960, a+944)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	e = f
	goto b
ae:
	if ba == 0 {
		goto m
	}
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = fr
	dd = Fn10003(m, a+1216)
	b = m.M
	if dd != 0 {
		goto G
	}
	goto m
aA:
	if bd == 0 {
		e = f
		goto b
	}
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = fB
	di = Fn10003(m, a+1120)
	b = m.M
	if di == 0 {
		e = f
		goto b
	}
	goto s
n:
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = fZ
	Fn10157(m, a+4672, a+848, 183536, 5173872)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = br
	Fn10157(m, a+4672, a+832, 368, 5173944)
	b = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = Y
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = f0
	if Y == 0 {
		goto aB
	}
	if Y != 7 {
		goto c
	}
	hM = *(*float64)(unsafe.Add(b, uint32(a)+2320))
	if base.I32_trunc_sat_f64_u(hM) != 0 {
		goto c
	}
aB:
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = f2
	Fn10157(m, a+4672, a+816, 594416, 5174016)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = bt
	Fn10157(m, a+4672, a+800, 183536, 5174088)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bv
	Fn10157(m, a+2288, a+784, 368, 5174160)
	b = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	dz = *(*int32)(unsafe.Add(b, uint32(a)+2296))
	if dz != 7 {
		goto aC
	}
	hN = *(*float64)(unsafe.Add(b, uint32(a)+2288))
	if base.I32_trunc_sat_f64_u(hN) == 0 {
		goto c
	}
aC:
	bx = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	if 1 < uint64(bx+-1) {
		goto aD
	}
	cf = *(*float64)(unsafe.Add(b, uint32(a)+2352))
	cg = float64(0)
	if base.F64_gt(cf, cg)|base.F64_lt(cf, cg) == 1 {
		goto c
	}
J:
	if h == 0 {
		goto t
	}
	if h != 7 {
		goto aE
	}
	if base.I32_trunc_sat_f64_u(E) == 0 {
		goto t
	}
aE:
	f5 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = f6
	Fn10157(m, a+4672, a+752, 263232, 5174232)
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = v
	by = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = by
	if v == 0 {
		goto K
	}
	hO = *(*float64)(unsafe.Add(b, uint32(a)+2320))
	ap = base.I32_trunc_sat_f64_u(hO)
	if v != 7 {
		goto aF
	}
	if ap == 0 {
		goto K
	}
aF:
	N = Fn10114(m, x, 1)
	b = m.M
	aq = d + N
	*(*uint8)(unsafe.Add(b, uint32(aq)+16)) = uint8(an)
	*(*float64)(unsafe.Add(b, uint32(aq)+8)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2288)) = base.F64_convert_i32_u(N)
	dC = Fn10113(m, ae+8216, N)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+2272)) = base.F64_convert_i32_u(dC)
	ar = base.I32_wrap_i64(v)
	if ar == 81 {
		goto aG
	}
	if ar != 72 {
		goto aH
	}
	dD = *(*int32)(unsafe.Add(b, uint32(d+ap)+12))
	if dD == 0 {
		goto aI
	}
	bz = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bz
	Fn10157(m, a+4672, a+592, 266656, 5174664)
	b = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	hP = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*float64)(unsafe.Add(b, uint32(a)+2208)) = hP
	bB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bB
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = gb
	Fn9870(m, a+2240, a+576, a+560, a+544)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
aJ:
	gi = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = gj
L:
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	if 1 < uint64(bJ+-1) {
		goto aK
	}
	cj = *(*float64)(unsafe.Add(b, uint32(a)+2256))
	ck = float64(0)
	if base.F64_gt(cj, ck)|base.F64_lt(cj, ck) != 1 {
		e = f
		goto b
	}
t:
	gL = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = gM
	Fn10157(m, a+4672, a+400, 183536, 5174808)
	b = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bK
	Fn10157(m, a+4672, a+384, 111736, 5174880)
	b = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = bM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = gO
	Fn10157(m, a+2272, a+368, 594416, 5174952)
	b = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	gP = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = gQ
	Fn10157(m, a+4672, a+352, 183536, 5175024)
	b = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = bO
	gR = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = gS
	Fn10157(m, a+2224, a+336, 594416, 5175096)
	b = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = gU
	Fn10157(m, a+4672, a+320, 593160, 5175168)
	b = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = bQ
	cl = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*float64)(unsafe.Add(b, uint32(a)+2208)) = cl
	as = 0
	at = Fn10106(m, as, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+at))) = as
	au = 3
	Fn9120(m, a+2192, au)
	b = m.M
	hS = *(*float64)(unsafe.Add(b, uint32(a)+2192))
	i = d + base.I32_trunc_sat_f64_u(hS)
	hT = *(*float64)(unsafe.Add(b, uint32(a)+2240))
	*(*float64)(unsafe.Add(b, uint32(i)+24)) = hT
	gV = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*uint8)(unsafe.Add(b, uint32(i)+17)) = uint8(bQ)
	*(*uint8)(unsafe.Add(b, uint32(i)+16)) = uint8(gV)
	dV = 72
	*(*uint8)(unsafe.Add(b, uint32(i)+18)) = uint8(dV)
	*(*float64)(unsafe.Add(b, uint32(i)+32)) = cl
	*(*float64)(unsafe.Add(b, uint32(i)+40)) = base.F64_convert_i32_u(at)
	*(*uint16)(unsafe.Add(b, uint32(i))) = uint16(au)
	av = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[56])))
	if av != 0 {
		goto aL
	}
	dW = Fn10115(m, 680336)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1920)) = base.F64_convert_i32_u(dW)
	bR = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bR
	gW = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = gY
	Fn9394(m, a+4672, a+304, 2437512, a+288)
	b = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
aM:
	gZ = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = g4
	Fn9901(m, a+4672, a+272, a+256, a+240)
	b = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	e = f
	goto b
af:
	if bq == 0 {
		goto c
	}
	fW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = fX
	dt = Fn10003(m, a+864)
	b = m.M
	if dt == 0 {
		goto c
	}
	goto n
aD:
	if bx == 0 {
		goto J
	}
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = f4
	dA = Fn10003(m, a+768)
	b = m.M
	if dA != 0 {
		goto c
	}
	goto J
M:
	gH = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = gI
	goto L
u:
	D = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = D
	gB = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = gE
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = D
	Fn9629(m, a+4672, a+640, a+624, a+608)
	b = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = gG
	goto M
K:
	Fn10017(m, 42, 97192)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	bG = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bG
	Fn10157(m, a+4672, a+480, 266656, 6281088)
	b = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	hR = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*float64)(unsafe.Add(b, uint32(a)+2192)) = hR
	bI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bI
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = gA
	Fn9870(m, a+2256, a+464, a+448, a+432)
	b = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto L
aG:
	gk = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = gl
	Fn8778(m, a+1952, a+736)
	b = m.M
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	if 1 < uint64(bC+-1) {
		goto aN
	}
	ch = *(*float64)(unsafe.Add(b, uint32(a)+1952))
	ci = float64(0)
	if base.F64_gt(ch, ci)|base.F64_lt(ch, ci) == 1 {
		goto N
	}
	goto u
aI:
	C = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = C
	gc = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = gf
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = C
	Fn9195(m, a+4672, a+528, a+512, a+496)
	b = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = gh
	goto aJ
N:
	bD = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bD
	Fn10157(m, a+4672, a+704, 266656, 5174736)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	hQ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*float64)(unsafe.Add(b, uint32(a)+2208)) = hQ
	bF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bF
	gp = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = gt
	Fn9870(m, a+4672, a+688, a+672, a+656)
	b = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	gu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = gv
	goto M
aN:
	if bC == 0 {
		goto u
	}
	gm = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = gn
	dH = Fn10003(m, a+720)
	b = m.M
	if dH == 0 {
		goto u
	}
	goto N
aK:
	if bJ == 0 {
		e = f
		goto b
	}
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = gK
	dO = Fn10003(m, a+416)
	b = m.M
	if dO == 0 {
		e = f
		goto b
	}
	goto t
aL:
	*(*uint16)(unsafe.Add(b, uint32(i)+6)) = uint16(av)
	goto aM
H:
	hU = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	hh = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	Fn9120(m, a+2208, 2)
	b = m.M
	hV = *(*float64)(unsafe.Add(b, uint32(a)+2208))
	z = d + base.I32_trunc_sat_f64_u(hV)
	*(*uint8)(unsafe.Add(b, uint32(z)+16)) = uint8(hh)
	*(*float64)(unsafe.Add(b, uint32(z)+24)) = hU
	d5 = 1
	*(*uint16)(unsafe.Add(b, uint32(z))) = uint16(d5)
	aw = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[57])))
	if aw != 0 {
		goto aO
	}
	d6 = Fn10115(m, 680376)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1904)) = base.F64_convert_i32_u(d6)
	b0 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = b0
	hi = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = hi
	hj = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = hk
	Fn9394(m, a+4672, a+128, 2437584, a+112)
	b = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
aP:
	hl = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = hm
	hn = int64(*(*uint32)(unsafe.Add(b, uint32(a)+2184)))
	Z = hn
	goto ai
aO:
	*(*uint16)(unsafe.Add(b, uint32(z)+6)) = uint16(aw)
	goto aP
}
func Fn6213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ct, b, cu, cv, cw, cx, cy, cz, cA, d, aw, N, e, ax, cB, cC int32
	var ay, cD, O, cE, cF, cG, az, cH, cI, cJ, cK, cL, cM, cN, aA, P int32
	var f, aB, cO, cP, aC, cQ, Q, cR, cS, cT, aD, aE, cU, cV, cW, y int32
	var cX, cY, cZ, c0, c1, c2, u, c3, c4, R, c5, c6, c7, c8, c9, da int32
	var db, aF, v, aG, dc, dd, de, z, A, df, dg, aH, dh, S, T, aI int32
	var U, h, aJ, di, dj, aK, dk, dl, dm, dn, do, aL, dp, V, dq, dr int32
	var ds, dt, aM, du, W, X, aN, Y, i, aO, dv, dw, aP, dx, dy, dz int32
	var dA, dB, aQ, dC, Z, dD, dE, dF, dG, dH, aa, dI, B, dJ, aR, dK int32
	var ab, ac, aS, ad, g, aT, dL, dM, aU, dN, dO, dP, dQ, dR, aV, dS int32
	var D, dT, dU, dV int32
	var c, aW, dW, dX, dY, dZ, aX, aY, d0, d1, d2, d3, E, j, d4, d5 int64
	var d6, d7, k, aZ, a0, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei int64
	var ej, ek, el, em, a1, en, a2, a3, eo, ep, a4, a5, l, eq, er, n int64
	var a6, a7, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, ae, af, a8 int64
	var a9, ba, bb, eD, eE, bc, bd, eF, eG, eH, eI, be, bf, bg, eJ, bh int64
	var bi, bj, bk, bl, eK, bm, eL, bn, eM, eN, eO, eP, eQ, eR, eS, eT int64
	var eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, bo, bp, bq, e5, e6 int64
	var e7, e8, e9, fa, fb, br, fc, fd, fe, ff, fg, bs, bt, fh, bu, fi int64
	var fj, fk, F, G, bv, bw, bx, by, fl, fm, bz, bA, o, fn, ag, bB int64
	var fo, fp, H, fq, fr, fs, ft, p, bC, bD, fu, fv, fw, bE, ah, bF int64
	var bG, fx, fy, fz, fA, bH, bI, fB, fC, fD, fE, fF, fG, fH, fI, fJ int64
	var ai, bJ, bK, bL, fK, fL, bM, bN, q, fM, aj, bO, fN, fO, I, fP int64
	var fQ, fR, fS, r, bP, bQ, fT, fU, fV, bR, ak, bS, bT, fW, fX, fY int64
	var fZ, bU, bV, f0, f1, f2, f3, f4, f5, f6, f7, f8, al, f9, ga, gb int64
	var bW, bX, gc, bY, gd, am, an, ao, bZ, b0, b1, ge, gf, gg, gh, ap int64
	var s, gi, aq, b2, gj, gk, ar, gl, gm, as, t, b3, b4, gn, gp, w int64
	var b5, b6, gq, gr, gs, gt, b7, b8, gu, gv, gw, gx, gy, gz, gA int64
	var gB, J, gC, b9, ca, gD, gE, x, gF, cb, cc, gG, cd, gH, gI, gJ float64
	var gK, gL, gM, gN, gO, gP, gQ, gR, ce, gS, K, cf, cg, gT, ch, gU float64
	var gV, gW, ci, gX, L, cj, ck, gY, cl, cm, cn, co, cp, gZ, g0, at float64
	var g1, cq, g2, au, av, cr, cs, C float64
	ct = m.G0
	b = ct - 4240
	m.G0 = b
	if 33030144 <= uint32(b+2192) {
		goto C
	}
	cu = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cu-(b+2192)) < 131073 {
		goto C
	}
	Fn8678(m, b+2192)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
C:
	c = 0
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
	aW = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c
	Fn9311(m, b+2176, b+1424, b+1408)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dX
	Fn10157(m, b+2160, b+1392, 147544, 4315128)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dZ
	Fn9920(m, b+2144, b+1376)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aX
	aY = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2152)))
	if aY == 72 {
		goto M
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = d1
	Fn9115(m, b+2128, b+1360)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = d3
	Fn10116(m, b+1344)
	a = m.M
M:
	cA = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	gB = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	aw = base.I32_trunc_sat_f64_u(gB)
	N = d + aw
	e = cA
	E = 0
	J = float64(0)
D:
	if aY != 72 {
		goto N
	}
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	if ax <= e {
		goto e
	}
	if uint32(ax) <= uint32(e) {
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(cB) <= uint32(e) {
		goto f
	}
	cC = *(*int32)(unsafe.Add(a, uint32(N)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+cC+e<<3)))
	if j == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(j) {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = j
g:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bX
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gc
	if base.I32_wrap_i64(bX) != 0 {
		goto P
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(aw)
	bY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bY
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gd
	Fn9424(m, b+2080, b+208, e)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
P:
	B = e + 1
h:
	am = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	Fn10157(m, b+1776, b+192, 261248, 4315200)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ao
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bZ
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bZ
	aR = 0
	b1 = ao & 4294967295
	if b1 == 72 {
		ab = aR
		goto Q
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gf
	Fn9115(m, b+2048, b+176)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gh
	Fn10116(m, b+160)
	a = m.M
	gZ = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	ab = base.I32_trunc_sat_f64_u(gZ)
Q:
	ac = d + ab
	g0 = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	aS = base.I32_trunc_sat_f64_u(g0)
	ad = d + aS
	g = aR
	ap = E
	at = J
R:
	if b1 != 72 {
		goto S
	}
	aT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aT <= g {
		goto i
	}
	if uint32(aT) <= uint32(g) {
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if uint32(dL) <= uint32(g) {
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	s = *(*int64)(unsafe.Add(a, uint32(d+dM+g<<3)))
	if s == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(s) {
		goto T
	}
	ar = 1
	au = base.F64_reinterpret_i64(s)
E:
	D = g + 1
	w = ar
	C = au
j:
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = w
	if base.I32_wrap_i64(w) != 1 {
		goto U
	}
	b5 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = b5
	b6 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = b6
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gt
	*(*int64)(unsafe.Add(a, uint32(b))) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b6
	Fn9292(m, b+1776, b+32, b+16, b)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
F:
	g = D
	ap = w
	at = C
	goto R
a:
	return
f:
	bW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bW
	goto g
e:
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = E
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	if ea != 0 {
		goto V
	}
	gD = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	if base.I32_trunc_sat_f64_u(gD) == 0 {
		goto W
	}
V:
	Fn10117(m)
	a = m.M
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ec
	Fn9116(m, b+1776, b+1296)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
W:
	cJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cJ != 9 {
		goto X
	}
	ed = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ee
	Fn8799(m, b+1776, b+1264)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = eg
Y:
	el = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = em
	Fn9920(m, b+1776, b+1248)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = a1
	en = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = en
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = a2
	a3 = a1 & 4294967295
	if a3 == 72 {
		goto Z
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ep
	Fn9115(m, b+1776, b+1232)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = a4
	Fn10116(m, b+1216)
	a = m.M
Z:
	gE = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	aA = base.I32_trunc_sat_f64_u(gE)
	P = d + aA
	f = 0
	x = float64(0)
G:
	if a3 != 72 {
		goto aa
	}
	aB = *(*int32)(unsafe.Add(a, uint32(P)))
	if aB <= f {
		goto k
	}
	if uint32(aB) <= uint32(f) {
		goto l
	}
	cO = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(cO) <= uint32(f) {
		goto l
	}
	cP = *(*int32)(unsafe.Add(a, uint32(P)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+cP+f<<3)))
	if l == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(l) {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = l
m:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bt
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = fh
	if base.I32_wrap_i64(bt) != 0 {
		goto ac
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(aA)
	bu = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bu
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fi
	Fn9424(m, b+1776, b+688, f)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = fk
ac:
	z = f + 1
	A = b + 2080
n:
	F = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = F
	G = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = F
	Fn10157(m, b+1776, b+672, 473552, 4315344)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bv
	Fn9921(m, b+2064, b+656)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bx
	aH = 0
	by = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2072)))
	if by == 72 {
		S = aH
		goto ad
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fm
	Fn9115(m, b+1776, b+640)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bz
	Fn10116(m, b+624)
	a = m.M
	gP = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	S = base.I32_trunc_sat_f64_u(gP)
ad:
	T = d + S
	gQ = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	aI = base.I32_trunc_sat_f64_u(gQ)
	U = d + aI
	h = aH
H:
	if by != 72 {
		goto ae
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if aJ <= h {
		goto o
	}
	if uint32(aJ) <= uint32(h) {
		goto c
	}
	di = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if uint32(di) <= uint32(h) {
		goto c
	}
	dj = *(*int32)(unsafe.Add(a, uint32(U)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+dj+h<<3)))
	if o == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(o) {
		goto af
	}
	H = 1
	K = base.F64_reinterpret_i64(o)
I:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = K
	V = h + 1
	ah = H
	ch = K
ag:
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ah
	if base.I32_wrap_i64(ah) != 1 {
		goto ah
	}
	bF = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bF
	bG = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bG
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bG
	Fn9292(m, b+1776, b+256, b+240, b+224)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	h = V
	goto H
N:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = d5
	Fn9207(m, b+1776, b+1328)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = d7
	gC = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	O = d + base.I32_trunc_sat_f64_u(gC)
	cE = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(cE) < 3 {
		goto p
	}
	cF = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(cF) <= 2 {
		goto p
	}
	cG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+cG)+16))
	if k == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(k) {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = k
q:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	if 1 < uint64(a0+-1) {
		goto aj
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	ca = float64(0)
	if base.F64_gt(b9, ca)|base.F64_lt(b9, ca) != 1 {
		B = e
		goto h
	}
	goto e
O:
	if j&4398046511104 != 0 {
		ay = b + 1776
		*(*int64)(unsafe.Add(a, uint32(ay)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ay))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto g
p:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = aZ
	goto q
ai:
	if k&4398046511104 != 0 {
		az = b + 1744
		*(*int64)(unsafe.Add(a, uint32(az)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(az))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto q
aj:
	if a0 == 0 {
		B = e
		goto h
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = d9
	cH = Fn10003(m, b+1312)
	a = m.M
	if cH == 0 {
		B = e
		goto h
	}
	goto e
X:
	eh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ei
	Fn10157(m, b+1776, b+1280, 46288, 4315272)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ek
	goto Y
l:
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bs
	goto m
k:
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	if eu != 0 {
		goto ak
	}
	gG = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	if base.I32_trunc_sat_f64_u(gG) == 0 {
		goto al
	}
ak:
	Fn10117(m)
	a = m.M
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ew
	Fn9116(m, b+1776, b+1168)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
al:
	cd = float64(0)
	if base.F64_gt(x, cd)|base.F64_lt(x, cd) != 1 {
		goto am
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ey
	Fn9551(m, b+1776, b+1152)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = eA
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	gH = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	cX = *(*int32)(unsafe.Add(a, uint32(y+base.I32_trunc_sat_f64_u(gH))))
	if cX != 0 {
		goto an
	}
am:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
ao:
	m.G0 = b + 4240
	return
aa:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = er
	Fn9207(m, b+1936, b+1200)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	gF = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	Q = d + base.I32_trunc_sat_f64_u(gF)
	cR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(cR) < 3 {
		goto r
	}
	cS = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(cS) <= 2 {
		goto r
	}
	cT = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+cT)+16))
	if n == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(n) {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = n
s:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if 1 < uint64(a7+-1) {
		goto aq
	}
	cb = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	cc = float64(0)
	if base.F64_gt(cb, cc)|base.F64_lt(cb, cc) != 1 {
		z = f
		A = b + 1936
		goto n
	}
	goto k
ab:
	if l&4398046511104 != 0 {
		aC = b + 1776
		*(*int64)(unsafe.Add(a, uint32(aC)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aC))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto m
r:
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = a6
	goto s
ap:
	if n&4398046511104 != 0 {
		aD = b + 1648
		*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto s
aq:
	aE = b + 1936
	if a7 == 0 {
		z = f
		A = aE
		goto n
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = et
	cU = Fn10003(m, b+1184)
	a = m.M
	if cU == 0 {
		z = f
		A = aE
		goto n
	}
	goto k
an:
	eB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eC
	Fn10157(m, b+1776, b+1136, 268120, 4315560)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ae
	Fn10157(m, b+1776, b+1120, 433736, 4315632)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = a9
	ba = 4691964660906196992
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ba
	bb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = a8
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eE
	Fn9870(m, b+1952, b+1104, b+1088, b+1072)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	bc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bc
	bd = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bc
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eG
	Fn8736(m, b+1776, b+1056, b+1040)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eI
	Fn10157(m, b+1776, b+1024, 368, 4315704)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 37
	u = y + l1
	gI = *(*float64)(unsafe.Add(a, uint32(u)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = gI
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(u)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bg
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eJ
	Fn10157(m, b+2096, b+1008, 128816, 4315776)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bh
	Fn10157(m, b+1776, b+992, 195976, 4315848)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bj
	R = Fn10106(m, 0, 2)
	a = m.M
	gJ = *(*float64)(unsafe.Add(a, uint32(u)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = gJ
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(u)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bl
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eK
	Fn10157(m, b+1776, b+976, 128816, 4315920)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	gK = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = gK
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bm
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eL
	Fn10157(m, b+1920, b+960, 196040, 4315992)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	gL = *(*float64)(unsafe.Add(a, uint32(u)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = gL
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(u)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bn
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eM
	Fn10157(m, b+1888, b+944, 128816, 4316064)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eO
	Fn10157(m, b+1872, b+928, 217264, 4316136)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eU
	Fn9870(m, b+1856, b+912, b+896, b+880)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = e2
	Fn9876(m, b+1472, b+864, b+848, b+832, b+816)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = e4
	Fn10112(m, R, 0, b+800)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y+R))) = 1
	bo = 4683242235163049984
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bo
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(R)
	bp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bp
	bq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bp
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bo
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e9
	Fn9876(m, b+1776, b+784, b+768, b+752, b+736)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	gM = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	aF = 2
	Fn9120(m, b+1824, aF)
	a = m.M
	gN = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	v = y + base.I32_trunc_sat_f64_u(gN)
	gO = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	*(*float64)(unsafe.Add(a, uint32(v)+24)) = gO
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(fb)
	*(*uint8)(unsafe.Add(a, uint32(v)+17)) = uint8(fa)
	*(*float64)(unsafe.Add(a, uint32(v)+32)) = gM
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(aF)
	aG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[58])))
	if aG != 0 {
		goto ar
	}
	dc = Fn10115(m, 478544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(dc)
	br = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = br
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fe
	Fn9394(m, b+1776, b+720, 2292792, b+704)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
as:
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fg
	goto ao
ar:
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(aG)
	goto as
o:
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if fF != 0 {
		goto at
	}
	if S == 0 {
		goto au
	}
at:
	Fn10117(m)
	a = m.M
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fH
	Fn9116(m, b+1776, b+576)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
au:
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fJ
	Fn10157(m, b+1776, b+560, 473568, 4315416)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ai
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bJ
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bJ
	aM = 0
	bL = ai & 4294967295
	if bL == 72 {
		W = aM
		goto av
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fL
	Fn9115(m, b+1776, b+544)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bM
	Fn10116(m, b+528)
	a = m.M
	gU = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	W = base.I32_trunc_sat_f64_u(gU)
av:
	X = d + W
	gV = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	aN = base.I32_trunc_sat_f64_u(gV)
	Y = d + aN
	i = aM
J:
	if bL != 72 {
		goto aw
	}
	aO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aO <= i {
		goto t
	}
	if uint32(aO) <= uint32(i) {
		goto d
	}
	dv = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(dv) <= uint32(i) {
		goto d
	}
	dw = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	q = *(*int64)(unsafe.Add(a, uint32(d+dw+i<<3)))
	if q == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(q) {
		goto ax
	}
	I = 1
	L = base.F64_reinterpret_i64(q)
K:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = L
	Z = i + 1
	ak = I
	cl = L
ay:
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ak
	if base.I32_wrap_i64(ak) == 1 {
		goto az
	}
	bS = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bS
	bT = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bT
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bT
	Fn9292(m, b+1776, b+416, b+400, b+384)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	i = Z
	goto J
ae:
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fr
	Fn9207(m, b+1776, b+608)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ft
	dm = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(dm) < 3 {
		goto u
	}
	dn = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(dn) <= 2 {
		goto u
	}
	do = *(*int32)(unsafe.Add(a, uint32(T)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+do)+16))
	if p == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(p) {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = p
v:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if 1 < uint64(bD+-1) {
		goto aB
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	cg = float64(0)
	if base.F64_gt(cf, cg)|base.F64_lt(cf, cg) != 1 {
		goto w
	}
	goto o
c:
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(aI)
	bB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bB
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fo
	Fn9424(m, b+1776, b+320, h)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	gS = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	H = fp
	K = gS
	goto I
af:
	if o&4398046511104 == 0 {
		goto aC
	}
	aK = b + 1776
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	gR = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	ag = fn
	ce = gR
aD:
	if base.I32_wrap_i64(ag) != 0 {
		H = ag
		K = ce
		goto I
	}
	goto c
aC:
	ag = int64(uint64(o)>>43) & 255
	ce = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto aD
u:
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bC
	goto v
aA:
	if p&4398046511104 != 0 {
		aL = b + 1616
		*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto v
w:
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fw
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bE
	gT = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	V = h
	ah = bE
	ch = gT
	goto ag
aB:
	if bD == 0 {
		goto w
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fv
	dp = Fn10003(m, b+592)
	a = m.M
	if dp != 0 {
		goto o
	}
	goto w
ah:
	bH = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bH
	bI = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bI
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bI
	Fn9292(m, b+1776, b+304, b+288, b+272)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	h = V
	goto H
t:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if f4 != 0 {
		goto aE
	}
	if W == 0 {
		goto aF
	}
aE:
	Fn10117(m)
	a = m.M
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f6
	Fn9116(m, b+1776, b+480)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
aF:
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = x
	cm = float64(0)
	if base.F64_gt(x, cm)|base.F64_lt(x, cm) != 0 {
		f = z
		goto G
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f8
	Fn10157(m, b+1776, b+464, 473592, 4315488)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = al
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = f9
	if 1 < uint64(al+-1) {
		goto aG
	}
	cn = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	co = float64(0)
	aa = base.F64_gt(cn, co) | base.F64_lt(cn, co)
L:
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 2
	cp = base.F64_convert_i32_s(aa)
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = cp
	f = z
	x = cp
	goto G
aw:
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fQ
	Fn9207(m, b+1776, b+512)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fS
	dz = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(dz) < 3 {
		goto x
	}
	dA = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if uint32(dA) <= 2 {
		goto x
	}
	dB = *(*int32)(unsafe.Add(a, uint32(X)+4))
	r = *(*int64)(unsafe.Add(a, uint32(d+dB)+16))
	if r == 0 {
		goto x
	}
	if 18444492273895866367 < uint64(r) {
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = r
y:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if 1 < uint64(bQ+-1) {
		goto aI
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	ck = float64(0)
	if base.F64_gt(cj, ck)|base.F64_lt(cj, ck) != 1 {
		goto z
	}
	goto t
d:
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(aN)
	bO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bO
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fN
	Fn9424(m, b+1776, b+432, i)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	gX = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	I = fO
	L = gX
	goto K
ax:
	if q&4398046511104 == 0 {
		goto aJ
	}
	aP = b + 1776
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aP))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	gW = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	aj = fM
	ci = gW
aK:
	if base.I32_wrap_i64(aj) != 0 {
		I = aj
		L = ci
		goto K
	}
	goto d
aJ:
	aj = int64(uint64(q)>>43) & 255
	ci = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto aK
x:
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bP
	goto y
aH:
	if r&4398046511104 != 0 {
		aQ = b + 1552
		*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aQ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto y
z:
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fV
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bR
	gY = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	Z = i
	ak = bR
	cl = gY
	goto ay
aI:
	if bQ == 0 {
		goto z
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fU
	dC = Fn10003(m, b+496)
	a = m.M
	if dC != 0 {
		goto t
	}
	goto z
az:
	bU = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bU
	bV = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bV
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bV
	Fn9292(m, b+1776, b+368, b+352, b+336)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	i = Z
	goto J
aG:
	if base.B2i32(al == 0) != 0 {
		aa = 0
		goto L
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gb
	dH = Fn10003(m, b+448)
	a = m.M
	aa = dH
	goto L
i:
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if gy != 0 {
		goto aL
	}
	if ab == 0 {
		e = B
		E = ap
		J = at
		goto D
	}
aL:
	Fn10117(m)
	a = m.M
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gA
	Fn9116(m, b+1776, b+112)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	e = B
	E = ap
	J = at
	goto D
S:
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gm
	Fn9207(m, b+1776, b+144)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	av = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	dP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(dP) < 3 {
		goto A
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if uint32(dQ) <= 2 {
		goto A
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	t = *(*int64)(unsafe.Add(a, uint32(d+dR)+16))
	if t == 0 {
		goto A
	}
	if 18444492273895866367 < uint64(t) {
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = t
B:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	if 1 < uint64(b4+-1) {
		goto aN
	}
	cr = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	cs = float64(0)
	if base.F64_gt(cr, cs)|base.F64_lt(cr, cs) != 1 {
		D = g
		w = as
		C = av
		goto j
	}
	goto i
b:
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_u(aS)
	b2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b2
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gj
	Fn9424(m, b+1776, b+96, g)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	g2 = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	ar = gk
	au = g2
	goto E
T:
	if s&4398046511104 == 0 {
		goto aO
	}
	aU = b + 1776
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aU))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	g1 = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	aq = gi
	cq = g1
aP:
	if base.I32_wrap_i64(aq) != 0 {
		ar = aq
		au = cq
		goto E
	}
	goto b
aO:
	aq = int64(uint64(s)>>43) & 255
	cq = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto aP
A:
	b3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = b3
	goto B
aM:
	if t&4398046511104 != 0 {
		aV = b + 1712
		*(*int64)(unsafe.Add(a, uint32(aV)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aV))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto B
aN:
	if b4 == 0 {
		D = g
		w = as
		C = av
		goto j
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gp
	dS = Fn10003(m, b+128)
	a = m.M
	if dS != 0 {
		goto i
	}
	D = g
	w = as
	C = av
	goto j
U:
	b7 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = b7
	b8 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = b8
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b8
	Fn9292(m, b+1776, b+80, b+64, b+48)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto F
	goto F
}
func Fn9806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var df, b, dg, dh, di, dj, aF, dk, dl, aG, dm, dn, aH, aI, V, F int32
	var do, dp, dq, dr, g, aJ, ds, G, dt, aK, aL, W, H, du, dv, dw int32
	var dx, h, aM, dy, I, dz, aN, dA, aO, aP, X, J, dB, dC, dD, dE int32
	var i, aQ, dF, K, dG, dH, dI, aR, aS, Y, L, dJ, dK, dL, dM, j int32
	var aT, dN, N, dO, dP, aU, aV, dQ, c, aW, dR, Z, k, O, aX, l int32
	var dS, dT, dU, dV, dW, aY, aZ, aa, dX, dY, dZ, d0, d1, d2, a0, n int32
	var d3, d4, d5, d6, d7, a1, a2, ab, d8, d9, ea, eb, ec, ed, a3, o int32
	var a4, ac, ee, ef, eg, eh, ei, a5, a6, ad, ej, ek, el, em, en, eo int32
	var ep, p, eq, a7, ae, er, es, et, eu, ev, ew, E, ex, a8, af, ey int32
	var ez, eA, eB, eC, eD, a9, ag, eE, eF, ba, ah, eG, eH, eI, eJ, eK int32
	var eL, bb, ai, eM, eN, eO, eP, eQ, eR, bc, aj, eS, eT, bd, ak, eU int32
	var eV, eW, eX, eY, eZ, be, bf, al, e0, e1, e2, e3, e4, e5, bg, am int32
	var e6, e7, bh, q, bi, an, e8, e9, fa, fb, fc, bj, bk, fd, f int32
	var d, fe, ff, fg, fh, fi, fj, bl, bm, fk, fl, bn, fm, fn, bo, fo int64
	var fp, bp, bq, fq, fr, br, bs, fs, ft, fu, fv, P, Q, bt, fw, bu int64
	var bv, fx, fy, fz, fA, bw, bx, by, bz, fB, fC, fD, fE, bA, fF, bB int64
	var bC, fG, fH, fI, fJ, bD, bE, fK, fL, fM, fN, bF, bG, ao, fO, r int64
	var fP, ap, bH, fQ, fR, R, fS, fT, fU, fV, fW, bI, s, bJ, bK, fX int64
	var fY, bL, bM, fZ, f0, f1, bN, aq, f2, bO, f3, f4, bP, bQ, t, f5 int64
	var ar, bR, f6, f7, S, f8, f9, ga, gb, gc, bS, u, bT, bU, gd, ge int64
	var bV, bW, gf, gg, gh, bX, as, gi, bY, gj, gk, bZ, b0, v, gl, gm int64
	var gn, gp, b1, b2, gq, b3, gr, gs, gt, w, gu, at, b4, gv, gw, au int64
	var b5, b6, gx, gy, gz, gA, b7, b8, gB, gC, gD, gE, gF, gG, gH, gI int64
	var gJ, gK, x, b9, gL, gM, ca, cb, cc, gN, gO, gP, gQ, cd, ce, gR int64
	var cf, gS, gT, gU, gV, gW, gX, gY, y, cg, ch, gZ, g0, ci, cj, g1 int64
	var g2, g3, ck, av, g4, cl, g5, cm, g6, cn, T, co, g7, g8, g9, ha int64
	var hb, hc, hd, he, z, cp, cq, hf, hg, hh, hi, cr, cs, hj, hk, hl int64
	var hm, ct, cu, hn, cv, ho, hp, hq, hr, hs, A, ht, aw, cw, hu, hv int64
	var ax, cx, cy, hw, hx, hy, hz, cz, cA, hA, hB, hC, hD, cB, cC, hE int64
	var hF, hG, hH, hI, hJ, hK, hL, B, cD, cE, hM, hN, hO, hP, cF, cG int64
	var hQ, hR, hS, hT, cH, cI, hU, cJ, hV, hW, hX, hY, hZ, h0, h1, C int64
	var h2, ay, cK, h3, h4, az, cL, cM, h5, h6, h7, h8, cN, cO, h9, ia int64
	var ib, ic, cP, cQ, id, ie, ig, ih, ii, ij, ik, il, cR, D, cS, cT int64
	var im, cU, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz int64
	var cV, cW, cX, cY, cZ, e, c0, iA, c1, iB, aA, iC, iD, iE, c2, iF float64
	var c3, iG, aB, iH, iI, iJ, c4, iK, iL, c5, iM, aC, iN, iO, iP, iQ float64
	var U, c6, iR, iS, iT, c7, iU, aD, c8, c9, iV, iW, iX, da, iY, aE float64
	var db, dc, iZ, dd, de float64
	_, _ = eq, ex
	df = m.G0
	b = df - 4736
	m.G0 = b
	if 33030144 <= uint32(b+2672) {
		goto A
	}
	dg = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dg-(b+2672)) < 131073 {
		goto A
	}
	Fn8678(m, b+2672)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
A:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = d
	fe = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fj
	Fn9694(m, b+2656, b+1632, b+1616, b+1600)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bl
	bm = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bl
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fl
	Fn9878(m, b+2464, b+1584, b+1568)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	if 1 < uint64(bn+-1) {
		goto S
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	cW = float64(0)
	if base.F64_gt(cV, cW)|base.F64_lt(cV, cW) == 1 {
		goto B
	}
	f = b + 2656
c:
	iy = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iz
	m.G0 = b + 4736
	return
a:
	return
B:
	bo = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bo
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fp
	bp = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bo
	Fn9878(m, b+2432, b+1536, b+1520)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if 1 < uint64(bq+-1) {
		goto T
	}
	cX = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	cY = float64(0)
	if base.F64_gt(cX, cY)|base.F64_lt(cX, cY) == 1 {
		goto C
	}
	f = b + 2656
	goto c
S:
	aF = b + 2656
	if bn == 0 {
		f = aF
		goto c
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fn
	dk = Fn10003(m, b+1552)
	a = m.M
	if dk == 0 {
		f = aF
		goto c
	}
	goto B
C:
	dn = 3
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<1)+uint32(_consts[60]))))
	V = aH * 12
	F = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[61])))
	do = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[62])))
	if uint32(do) <= uint32(F) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[61]))) = F + aI
	dp = *(*int32)(unsafe.Add(a, _consts[63]))
	dq = 72
	*(*uint8)(unsafe.Add(a, uint32(dp+int32(uint32(F)>>4)))) = uint8(dq)
	g = F
V:
	aJ = 0
	ds = *(*int32)(unsafe.Add(a, _consts[1]))
	G = ds + g
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = dn
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(G))) = aJ
	dt = 3
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<1)+uint32(_consts[60]))))
	W = aK * 12
	H = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[61])))
	du = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[62])))
	if uint32(du) <= uint32(H) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[61]))) = H + aL
	dv = *(*int32)(unsafe.Add(a, _consts[63]))
	dw = 72
	*(*uint8)(unsafe.Add(a, uint32(dv+int32(uint32(H)>>4)))) = uint8(dw)
	h = H
X:
	aM = 0
	dy = *(*int32)(unsafe.Add(a, _consts[1]))
	I = dy + h
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = dt
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(I))) = aM
	br = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = br
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = br
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ft
	Fn9878(m, b+2400, b+1488, b+1472)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fv
	aN = 0
	Fn10112(m, h, aN, b+1456)
	a = m.M
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = P
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = P
	Fn10112(m, h, 1, b+1440)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = P
	Fn10112(m, h, 2, b+1424)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_convert_i32_u(h)
	bt = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bt
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fw
	Fn10112(m, g, aN, b+1408)
	a = m.M
	dA = 3
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<1)+uint32(_consts[60]))))
	X = aO * 12
	J = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[61])))
	dB = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[62])))
	if uint32(dB) <= uint32(J) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[61]))) = J + aP
	dC = *(*int32)(unsafe.Add(a, _consts[63]))
	dD = 72
	*(*uint8)(unsafe.Add(a, uint32(dC+int32(uint32(J)>>4)))) = uint8(dD)
	i = J
Z:
	aQ = 0
	dF = *(*int32)(unsafe.Add(a, _consts[1]))
	K = dF + i
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = dA
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(K))) = aQ
	bu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bu
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bu
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fy
	Fn9878(m, b+2320, b+1392, b+1376)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fA
	Fn10112(m, i, 0, b+1360)
	a = m.M
	bw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bw
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bw
	Fn10112(m, i, 1, b+1344)
	a = m.M
	by = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = by
	bz = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = by
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fC
	Fn9878(m, b+2272, b+1328, b+1312)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fE
	Fn10112(m, i, 2, b+1296)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(i)
	bA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bA
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fF
	Fn10112(m, g, 1, b+1280)
	a = m.M
	dI = 3
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1)+uint32(_consts[60]))))
	Y = aR * 12
	L = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[61])))
	dJ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[62])))
	if uint32(dJ) <= uint32(L) {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[61]))) = L + aS
	dK = *(*int32)(unsafe.Add(a, _consts[63]))
	dL = 72
	*(*uint8)(unsafe.Add(a, uint32(dK+int32(uint32(L)>>4)))) = uint8(dL)
	j = L
ab:
	aT = 0
	dN = *(*int32)(unsafe.Add(a, _consts[1]))
	N = dN + j
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = dI
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(N))) = aT
	bB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bB
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bB
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fH
	Fn9878(m, b+2224, b+1264, b+1248)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fJ
	Fn10112(m, j, 0, b+1232)
	a = m.M
	bD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bD
	bE = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bD
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fL
	Fn9878(m, b+2192, b+1216, b+1200)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fN
	Fn10112(m, j, 1, b+1184)
	a = m.M
	bF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bF
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bF
	aU = 2
	Fn10112(m, j, aU, b+1168)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(j)
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ao
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fO
	Fn10112(m, g, aU, b+1152)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ao
	cZ = base.F64_convert_i32_u(g)
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = cZ
	aV = b + 2656
	dQ = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = g + c
	dR = *(*int32)(unsafe.Add(a, uint32(aW)))
	if dR == dQ {
		f = aV
		goto c
	}
	e = float64(0)
	Z = g
	c0 = cZ
	k = aW
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = e
	O = base.F64_gt(e, float64(-1)) & base.F64_lt(e, float64(4.294967296e+09))
	if O != 1 {
		goto ad
	}
	l = base.I32_trunc_sat_f64_u(e)
ae:
	if 2147483646 < uint32(l) {
		goto D
	}
	if base.F64_ne(e, base.F64_convert_i32_u(l)) != 0 {
		goto D
	}
	dS = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(dS) <= uint32(l) {
		goto d
	}
	dT = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(dT) <= uint32(l) {
		goto d
	}
	dU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	r = *(*int64)(unsafe.Add(a, uint32(c+dU+l<<3)))
	if r == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(r) {
		goto af
	}
	R = 1
	aA = base.F64_reinterpret_i64(r)
E:
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = aA
	bI = R
ag:
	aY = base.I32_wrap_i64(bI)
	if aY != 72 {
		goto ah
	}
	iC = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	aZ = base.I32_trunc_sat_f64_u(iC)
	aa = c + aZ
	dX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if dX == 0 {
		goto m
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if dY == 0 {
		goto m
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	s = *(*int64)(unsafe.Add(a, uint32(c+dZ)))
	if s == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(s) {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = s
n:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = aq
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = f2
	if base.I32_wrap_i64(aq) != 0 {
		bP = aq
		goto aj
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = base.F64_convert_i32_u(aZ)
	bO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bO
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = f3
	Fn9424(m, b+2576, b+1024, 0)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	bP = f4
aj:
	iE = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	bQ = bP
	c2 = iE
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bQ
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = e
	if O == 0 {
		goto al
	}
	n = base.I32_trunc_sat_f64_u(e)
am:
	if 2147483646 < uint32(n) {
		goto F
	}
	if base.F64_ne(e, base.F64_convert_i32_u(n)) != 0 {
		goto F
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(d3) <= uint32(n) {
		goto e
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(d4) <= uint32(n) {
		goto e
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	t = *(*int64)(unsafe.Add(a, uint32(c+d5+n<<3)))
	if t == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(t) {
		goto an
	}
	S = 1
	aB = base.F64_reinterpret_i64(t)
G:
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = aB
	bS = S
ao:
	a1 = base.I32_wrap_i64(bS)
	if a1 != 72 {
		goto ap
	}
	iH = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	a2 = base.I32_trunc_sat_f64_u(iH)
	ab = c + a2
	d8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(d8) < 2 {
		goto o
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if uint32(d9) <= 1 {
		goto o
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	u = *(*int64)(unsafe.Add(a, uint32(c+ea)+8))
	if u == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(u) {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = u
p:
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = as
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = gi
	if base.I32_wrap_i64(as) != 0 {
		bZ = as
		goto ar
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_u(a2)
	bY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bY
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gj
	Fn9424(m, b+2528, b+896, 1)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	bZ = gk
ar:
	iJ = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	b0 = bZ
	c4 = iJ
as:
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = b0
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = e
	if O == 0 {
		goto at
	}
	o = base.I32_trunc_sat_f64_u(e)
au:
	if 2147483646 < uint32(o) {
		goto H
	}
	if base.F64_ne(e, base.F64_convert_i32_u(o)) != 0 {
		goto H
	}
	a4 = base.I32_trunc_sat_f64_u(c0)
	ac = c + a4
	ee = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(ee) <= uint32(o) {
		goto q
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if uint32(ef) <= uint32(o) {
		goto q
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	v = *(*int64)(unsafe.Add(a, uint32(c+eg+o<<3)))
	if v == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(v) {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = v
r:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = b2
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = gq
	if base.I32_wrap_i64(b2) != 0 {
		goto aw
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(a4)
	b3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b3
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gr
	Fn9424(m, b+2480, b+848, o)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
aw:
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gt
ax:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+2504))
	if a5 != 72 {
		goto ay
	}
	iK = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	a6 = base.I32_trunc_sat_f64_u(iK)
	ad = c + a6
	ej = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(ej) < 3 {
		goto f
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if uint32(ek) < 3 {
		goto f
	}
	el = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	w = *(*int64)(unsafe.Add(a, uint32(c+el)+16))
	if w == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(w) {
		goto az
	}
	au = 1
	aC = base.F64_reinterpret_i64(w)
I:
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = au
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = aC
J:
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gK
	Fn9694(m, b+2624, b+752, b+736, b+720)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+2632))
	eq = base.B2i32(p != 72)
	if p != 72 {
		goto aA
	}
	iN = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	a7 = base.I32_trunc_sat_f64_u(iN)
	ae = c + a7
	er = *(*int32)(unsafe.Add(a, uint32(ae)))
	if er == 0 {
		goto s
	}
	es = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if es == 0 {
		goto s
	}
	et = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	x = *(*int64)(unsafe.Add(a, uint32(c+et)))
	if x == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(x) {
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = x
t:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ce
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = gR
	if base.I32_wrap_i64(ce) != 0 {
		goto aC
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(a7)
	cf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cf
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gS
	Fn9424(m, b+4720, b+640, 0)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = gU
aC:
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = gW
K:
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = gY
	E = *(*int32)(unsafe.Add(a, uint32(b)+2664))
	ex = base.B2i32(E != 72)
	if E != 72 {
		goto aD
	}
	iO = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	a8 = base.I32_trunc_sat_f64_u(iO)
	af = c + a8
	ey = *(*int32)(unsafe.Add(a, uint32(af)))
	if ey == 0 {
		goto u
	}
	ez = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if ez == 0 {
		goto u
	}
	eA = *(*int32)(unsafe.Add(a, uint32(af)+4))
	y = *(*int64)(unsafe.Add(a, uint32(c+eA)))
	if y == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(y) {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = y
v:
	av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = av
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = g4
	if base.I32_wrap_i64(av) != 0 {
		cn = av
		goto aF
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(a8)
	cl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cl
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = g5
	Fn9424(m, b+4720, b+560, 0)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = cm
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = g6
	cn = cm
aF:
	iQ = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	T = cn
	U = iQ
aG:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = T
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = U
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	co = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	if co != 1 {
		goto aH
	}
	if T != 1 {
		goto b
	}
	if base.F64_eq(c6, U) != 0 {
		goto g
	}
b:
	dd = base.F64_add(e, float64(1))
	de = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	bj = base.I32_trunc_sat_f64_u(de)
	bk = c + bj
	fd = *(*int32)(unsafe.Add(a, uint32(bk)))
	if base.F64_lt(dd, base.F64_convert_i32_u(fd)) != 0 {
		e = dd
		Z = bj
		c0 = de
		k = bk
		goto ac
	}
	f = aV
	goto c
T:
	aG = b + 2656
	if bq == 0 {
		f = aG
		goto c
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fr
	dm = Fn10003(m, b+1504)
	a = m.M
	if dm == 0 {
		f = aG
		goto c
	}
	goto C
U:
	dr = Fn10019(m, aI, 72)
	a = m.M
	g = dr
	goto V
W:
	dx = Fn10019(m, aL, 72)
	a = m.M
	h = dx
	goto X
Y:
	dE = Fn10019(m, aP, 72)
	a = m.M
	i = dE
	goto Z
aa:
	dM = Fn10019(m, aS, 72)
	a = m.M
	j = dM
	goto ab
ad:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aI
	}
	aX = 0
aJ:
	l = aX
	goto ae
aI:
	aX = -1
	goto aJ
D:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fV
	Fn9290(m, b+2592, b+1136, b+1120)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	bI = fW
	goto ag
d:
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(Z)
	bH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bH
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fQ
	Fn9424(m, b+4720, b+1104, l)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	iB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	R = fR
	aA = iB
	goto E
af:
	if r&4398046511104 == 0 {
		goto aK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
	fP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	iA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	ap = fP
	c1 = iA
aL:
	if base.I32_wrap_i64(ap) != 0 {
		R = ap
		aA = c1
		goto E
	}
	goto d
aK:
	ap = int64(uint64(r)>>43) & 255
	c1 = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto aL
m:
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = bN
	goto n
ah:
	if aY&-129 != 67 {
		goto aM
	}
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bJ
	bK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bK
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bK
	Fn9060(m, b+4720, b+1056, b+1040)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
aN:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	iD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	bQ = f1
	c2 = iD
	goto ak
ai:
	if s&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto n
aM:
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bL
	bM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bM
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bM
	Fn9878(m, b+4720, b+1088, b+1072)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto aN
al:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aO
	}
	a0 = 0
aP:
	n = a0
	goto am
aO:
	a0 = -1
	goto aP
F:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gb
	Fn9290(m, b+2544, b+1008, b+992)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	bS = gc
	goto ao
e:
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(Z)
	bR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bR
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = f6
	Fn9424(m, b+4720, b+976, n)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	iG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	S = f7
	aB = iG
	goto G
an:
	if t&4398046511104 == 0 {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	iF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	ar = f5
	c3 = iF
aR:
	if base.I32_wrap_i64(ar) != 0 {
		S = ar
		aB = c3
		goto G
	}
	goto e
aQ:
	ar = int64(uint64(t)>>43) & 255
	c3 = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto aR
o:
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = bX
	goto p
ap:
	if a1&-129 != 67 {
		goto aS
	}
	bT = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bT
	bU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bU
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bU
	Fn9060(m, b+4720, b+928, b+912)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
aT:
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	iI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	b0 = gh
	c4 = iI
	goto as
aq:
	if u&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto p
aS:
	bV = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bV
	bW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bW
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bW
	Fn9878(m, b+4720, b+960, b+944)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto aT
at:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aU
	}
	a3 = 0
aV:
	o = a3
	goto au
aU:
	a3 = -1
	goto aV
q:
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = b1
	goto r
H:
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gp
	Fn9290(m, b+2496, b+880, b+864)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto ax
av:
	if v&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto r
ay:
	if a5&-129 != 67 {
		goto aW
	}
	b5 = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = b5
	b6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = b6
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b6
	Fn9060(m, b+4720, b+800, b+784)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = gA
	goto J
f:
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(a6)
	b4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b4
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gv
	Fn9424(m, b+4720, b+768, 2)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	iM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	au = gw
	aC = iM
	goto I
az:
	if w&4398046511104 == 0 {
		goto aX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
	gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	iL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	at = gu
	c5 = iL
aY:
	if base.I32_wrap_i64(at) != 0 {
		au = at
		aC = c5
		goto I
	}
	goto f
aX:
	at = int64(uint64(w)>>43) & 255
	c5 = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto aY
aW:
	b7 = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = b7
	b8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = b8
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b8
	Fn9878(m, b+4720, b+832, b+816)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = gE
	goto J
s:
	cd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = cd
	goto t
aA:
	if p&-129 != 67 {
		goto aZ
	}
	b9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = b9
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gM
	ca = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b9
	Fn9060(m, b+2608, b+672, b+656)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto K
aB:
	if x&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto t
aZ:
	cb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cb
	cc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cc
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cc
	Fn9878(m, b+4720, b+704, b+688)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = gQ
	goto K
u:
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = ck
	goto v
aD:
	if E&-129 != 67 {
		goto a0
	}
	cg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = cg
	ch = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ch
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ch
	Fn9060(m, b+4720, b+592, b+576)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
a1:
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	iP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	T = g3
	U = iP
	goto aG
aE:
	if y&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto v
a0:
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ci
	cj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cj
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cj
	Fn9878(m, b+4720, b+624, b+608)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto a1
g:
	if p != 72 {
		goto a2
	}
	iR = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	ba = base.I32_trunc_sat_f64_u(iR)
	ah = c + ba
	eG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(eG) < 2 {
		goto w
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if uint32(eH) <= 1 {
		goto w
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	z = *(*int64)(unsafe.Add(a, uint32(c+eI)+8))
	if z == 0 {
		goto w
	}
	if 18444492273895866367 < uint64(z) {
		goto a3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = z
x:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = cu
	hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hn
	if base.I32_wrap_i64(cu) != 0 {
		goto a4
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(ba)
	cv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cv
	ho = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ho
	Fn9424(m, b+2560, b+416, 1)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
a4:
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = hq
L:
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hs
	if E != 72 {
		goto a5
	}
	iS = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	bb = base.I32_trunc_sat_f64_u(iS)
	ai = c + bb
	eM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if uint32(eM) < 2 {
		goto h
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if uint32(eN) < 2 {
		goto h
	}
	eO = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	A = *(*int64)(unsafe.Add(a, uint32(c+eO)+8))
	if A == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(A) {
		goto a6
	}
	ax = 1
	aD = base.F64_reinterpret_i64(A)
M:
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ax
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = aD
N:
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if cC != 1 {
		goto a7
	}
	if cB != 1 {
		goto b
	}
	if base.F64_eq(c8, c9) != 0 {
		goto i
	}
	goto b
aH:
	a9 = base.I32_wrap_i64(T)
	ag = base.I32_wrap_i64(co)
	if ag&-129 != 67 {
		goto a8
	}
	if a9&-129 == 67 {
		goto a9
	}
a8:
	if ag != a9 {
		goto b
	}
	if ag != 4 {
		goto ba
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ha
	eE = Fn10146(m, b+544, b+528)
	a = m.M
	if eE == 0 {
		goto g
	}
	goto b
ba:
	if base.I32_trunc_sat_f64_u(c6) != base.I32_trunc_sat_f64_u(U) {
		goto b
	}
	goto g
a9:
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = he
	eF = Fn10130(m, b+512, b+496)
	a = m.M
	if eF == 0 {
		goto b
	}
	goto g
w:
	ct = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = ct
	goto x
a2:
	if p&-129 != 67 {
		goto bb
	}
	cp = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cp
	cq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cq
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cq
	Fn9060(m, b+4720, b+448, b+432)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = hi
	goto L
a3:
	if z&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto x
bb:
	cr = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cr
	cs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cs
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cs
	Fn9878(m, b+4720, b+480, b+464)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = hm
	goto L
a5:
	if E&-129 != 67 {
		goto bc
	}
	cx = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cx
	cy = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cy
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cy
	Fn9060(m, b+4720, b+368, b+352)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = hz
	goto N
h:
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(bb)
	cw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cw
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hu
	Fn9424(m, b+4720, b+336, 1)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	iU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	ax = hv
	aD = iU
	goto M
a6:
	if A&4398046511104 == 0 {
		goto bd
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
	ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	iT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	aw = ht
	c7 = iT
be:
	if base.I32_wrap_i64(aw) != 0 {
		ax = aw
		aD = c7
		goto M
	}
	goto h
bd:
	aw = int64(uint64(A)>>43) & 255
	c7 = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto be
bc:
	cz = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cz
	cA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cA
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hB
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cA
	Fn9878(m, b+4720, b+400, b+384)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	hC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = hD
	goto N
i:
	if p != 72 {
		goto bf
	}
	iV = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	bd = base.I32_trunc_sat_f64_u(iV)
	ak = c + bd
	eU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if uint32(eU) < 3 {
		goto y
	}
	eV = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if uint32(eV) <= 2 {
		goto y
	}
	eW = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	B = *(*int64)(unsafe.Add(a, uint32(c+eW)+16))
	if B == 0 {
		goto y
	}
	if 18444492273895866367 < uint64(B) {
		goto bg
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = B
z:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = cI
	hU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hU
	if base.I32_wrap_i64(cI) != 0 {
		goto bh
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(bd)
	cJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cJ
	hV = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hV
	Fn9424(m, b+4720, b+192, 2)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hX
bh:
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = hZ
O:
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = h1
	be = *(*int32)(unsafe.Add(a, uint32(b)+2664))
	if be != 72 {
		goto bi
	}
	iW = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	bf = base.I32_trunc_sat_f64_u(iW)
	al = c + bf
	e0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(e0) < 3 {
		goto j
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if uint32(e1) < 3 {
		goto j
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	C = *(*int64)(unsafe.Add(a, uint32(c+e2)+16))
	if C == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(C) {
		goto bj
	}
	az = 1
	aE = base.F64_reinterpret_i64(C)
P:
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = aE
Q:
	db = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	dc = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if cQ != 1 {
		goto bk
	}
	if cP != 1 {
		goto b
	}
	if base.F64_eq(db, dc) != 0 {
		goto k
	}
	goto b
a7:
	bc = base.I32_wrap_i64(cB)
	aj = base.I32_wrap_i64(cC)
	if aj&-129 != 67 {
		goto bl
	}
	if bc&-129 == 67 {
		goto bm
	}
bl:
	if aj != bc {
		goto b
	}
	if aj != 4 {
		goto bn
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hH
	eS = Fn10146(m, b+320, b+304)
	a = m.M
	if eS == 0 {
		goto i
	}
	goto b
bm:
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hL
	eT = Fn10130(m, b+288, b+272)
	a = m.M
	if eT == 0 {
		goto b
	}
	goto i
bn:
	if base.I32_trunc_sat_f64_u(c8) == base.I32_trunc_sat_f64_u(c9) {
		goto i
	}
	goto b
y:
	cH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = cH
	goto z
bf:
	if p&-129 != 67 {
		goto bo
	}
	cD = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = cD
	cE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cE
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hN
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cE
	Fn9060(m, b+4720, b+224, b+208)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = hP
	goto O
bg:
	if B&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto z
bo:
	cF = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cF
	cG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cG
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cG
	Fn9878(m, b+4720, b+256, b+240)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = hT
	goto O
bi:
	if be&-129 != 67 {
		goto bp
	}
	cL = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cL
	cM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cM
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h6
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cM
	Fn9060(m, b+4720, b+144, b+128)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = h8
	goto Q
j:
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(bf)
	cK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cK
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h3
	Fn9424(m, b+4720, b+112, 2)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	iY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	az = h4
	aE = iY
	goto P
bj:
	if C&4398046511104 == 0 {
		goto bq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	iX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	ay = h2
	da = iX
br:
	if base.I32_wrap_i64(ay) != 0 {
		az = ay
		aE = da
		goto P
	}
	goto j
bq:
	ay = int64(uint64(C)>>43) & 255
	da = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto br
bp:
	cN = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cN
	cO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cO
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cO
	Fn9878(m, b+4720, b+176, b+160)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = ic
	goto Q
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = e
	if O == 0 {
		goto bs
	}
	q = base.I32_trunc_sat_f64_u(e)
bt:
	if 2147483646 < uint32(q) {
		goto R
	}
	if base.F64_ne(e, base.F64_convert_i32_u(q)) != 0 {
		goto R
	}
	iZ = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	bi = base.I32_trunc_sat_f64_u(iZ)
	an = c + bi
	e8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if uint32(e8) <= uint32(q) {
		goto bu
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if uint32(q) < uint32(e9) {
		goto bv
	}
bu:
	cR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = cR
l:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = cT
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = im
	if base.I32_wrap_i64(cT) != 0 {
		goto bw
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(bi)
	cU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cU
	in = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b))) = in
	Fn9424(m, b+4720, b, q)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = ip
bw:
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = ir
	f = b + 2560
	goto c
bk:
	bg = base.I32_wrap_i64(cP)
	am = base.I32_wrap_i64(cQ)
	if am&-129 != 67 {
		goto bx
	}
	if bg&-129 == 67 {
		goto by
	}
bx:
	if am != bg {
		goto b
	}
	if am != 4 {
		goto bz
	}
	id = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ih
	e6 = Fn10146(m, b+96, b+80)
	a = m.M
	if e6 == 0 {
		goto k
	}
	goto b
by:
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = il
	e7 = Fn10130(m, b+64, b+48)
	a = m.M
	if e7 == 0 {
		goto b
	}
	goto k
bz:
	if base.I32_trunc_sat_f64_u(db) == base.I32_trunc_sat_f64_u(dc) {
		goto k
	}
	goto b
bs:
	if base.F64_gt(e, float64(0)) != 0 {
		goto bA
	}
	bh = 0
bB:
	q = bh
	goto bt
bA:
	bh = -1
	goto bB
R:
	is = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iv
	Fn9290(m, b+4720, b+32, b+16)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = ix
	f = b + 2560
	goto c
bv:
	fa = *(*int32)(unsafe.Add(a, uint32(an)+4))
	D = *(*int64)(unsafe.Add(a, uint32(c+fa+q<<3)))
	if D == 0 {
		cS = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = cS
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = cS
		goto l
	}
	if !(18444492273895866367 < uint64(D)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = D
		goto l
	}
	if D&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto l
}
