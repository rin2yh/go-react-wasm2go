package p131

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p130"
	"unsafe"
)

func Fn1007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cU, b, cV, cW, az, c, i, cX, j, X, cY, aA, aB, aC, cZ, c0 int32
	var aD, k, c1, l, Y, c2, aE, aF, aG, c3, c4, c5, aH, n, c6, o int32
	var Z, c7, aI, aJ, aK, c8, c9, da, db, aL, p, dc, q, aa, dd, aM int32
	var aN, aO, de, df, aP, r, dg, s, ab, dh, aQ, aR, aS, di, dj, aT int32
	var t, dk, u, ac, dl, aU, aV, aW, dm, aX, dn, do, v, dp, aY, dq int32
	var dr, ds, aZ, w, dt, x, ad, du, a0, a1, a2, dv, a3, y, dw, z int32
	var ae, dx, a4, a5, a6, dy, dz, dA, a7, dB, dC, dD, g, a8, dE, a9 int32
	var A, dF, B, af, dG, ba, bb, bc, dH, dI, dJ, dK, bd, dL, dM, dN int32
	var h, C, be, D, dO, E, ag, dP, bf, bg, bh, dQ, bi, F, dR, G int32
	var ah, dS, bj, bk, bl, dT, dU, dV, dW, dX, dY, dZ, bm, H, d0, I int32
	var ai, d1, bn, bo, bp, d2, d3, d4, d5, bq, J, d6, K, aj, d7, br int32
	var bs, bt, d8, d9, bu, L, ea, N, ak, eb, bv, bw, bx, ec, ed, ee int32
	var by, bz, bA, ef, eg, eh, ei, ej, ek, bB, O, el, P, al, em, bC int32
	var bD, bE, en, eo, ep, eq, er, es, et, eu, ev, ew, bF, ex, ey, ez int32
	var d, eA, eB, eC, eD, bG, bH, eE, eF, eG, eH, eI, eJ, bI, bJ, bK int64
	var bL, eK, eL, eM, eN, eO, eP, bM, eQ, bN, eR, eS, bO, eT, bP, eU int64
	var eV, bQ, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, am, an int64
	var e8, e9, fa, fb, fc, fd, fe, ff, bR, bS, bT, bU, ao, fg, fh, fi int64
	var fj, fk, fl, bV, bW, bX, fm, bY, bZ, fn, fo, fp, fq, fr, b0, fs int64
	var ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI int64
	var fJ, fK, fL, fM, fN, fO, b1, b2, fP, fQ, fR, fS, fT, fU, fV, Q int64
	var fW, fX, fY, fZ, b3, b4, b5, b6, ap, b7, f0, f1, b8, b9, ca, f2 int64
	var f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi int64
	var gj, gk, cb, cc, gl, gm, gn, gp, cd, ce, cf, cg, gq, gr, gs, gt int64
	var ch, ci, R, gu, gv, cj, gw, gx, ck, gy, gz, gA, gB, gC, gD, gE int64
	var gF, gG, cl, cm, gH, gI, gJ, gK, gL, gM, cn, S, co, cp, cq, cr int64
	var cs, gN, gO, gP, gQ, gR, gS, aq, ar, ct, cu, gT, gU, gV, gW, T int64
	var gX, gY, gZ, g0, as, g1, cv, cw, g2, g3, g4, g5, g6, g7, cx, U int64
	var cy, g8, g9, cz, V, cA, ha, hb, cB, hc, hd, he, hf, cC, hg, hh int64
	var e, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, at, au, cD, cE, hs int64
	var ht, hu, hv, cF, hw, hx, hy, hz, cG, hA, hB, hC, hD, hE, hF, hG int64
	var hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW int64
	var cH, cI, cJ, hX, cK, cL, hY, hZ, h0, h1, h2, h3, h4, h5 int64
	var h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im float64
	var in, io, ip, iq, ir, av, is, cM, cN, aw, it, iu, iv, iw, ix, iy float64
	var iz, iA, iB, cO, cP, iC, iD, iE, iF, iG, iH, W, iI, iJ, iK, f float64
	var cQ, ax, cR, cS, ay, cT, iL, iM, iN, iO float64
	_ = dE
	cU = m.G0
	b = cU - 4432
	m.G0 = b
	if 33030144 <= uint32(b+2368) {
		goto j
	}
	cV = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(cV-(b+2368)) < 131073 {
		goto j
	}
	Fn8678(m, b+2368)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
j:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = d
	az = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	h6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eA == 7 {
		goto J
	}
	i = az
K:
	if i == 0 {
		j = az
		goto L
	}
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = cX
L:
	if j == 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[4])))
	if int32(uint32(X)>>16) != j {
		goto k
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	aA = c + cY
	aB = X & 65535
	aC = aB << 3
	eB = int64(*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = eB
	h7 = *(*float64)(unsafe.Add(a, uint32(aA+aC+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h7
M:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bG
	Fn10157(m, b+2320, b+1664, 125312, 3050952)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = eF
	aD = 0
	h8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	eG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eG == 7 {
		goto N
	}
	k = aD
O:
	if k == 0 {
		l = aD
		goto P
	}
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = c1
P:
	if l == 0 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[5])))
	if int32(uint32(Y)>>16) != l {
		goto l
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	aE = c + c2
	aF = Y & 65535
	aG = aF << 3
	eH = int64(*(*uint8)(unsafe.Add(a, uint32(aE+aF+aG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = eH
	h9 = *(*float64)(unsafe.Add(a, uint32(aE+aG+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h9
Q:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bI
	Fn10157(m, b+4416, b+1632, 263688, 3051096)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bK
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eL
	Fn9881(m, b+2304, b+1616, b+1600)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	aH = 0
	ia = *(*float64)(unsafe.Add(a, uint32(l2)))
	eM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eM == 7 {
		goto R
	}
	n = aH
S:
	if n == 0 {
		o = aH
		goto T
	}
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = c6
T:
	if o == 0 {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[6])))
	if int32(uint32(Z)>>16) != o {
		goto m
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	aI = c + c7
	aJ = Z & 65535
	aK = aJ << 3
	eN = int64(*(*uint8)(unsafe.Add(a, uint32(aI+aJ+aK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = eN
	ib = *(*float64)(unsafe.Add(a, uint32(aI+aK+Z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ib
U:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bM
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = eQ
	if base.I32_wrap_i64(bM) == 0 {
		goto V
	}
	bN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bN
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = eS
	bO = 4683347788279316480
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bN
	Fn9303(m, b+2272, b+1568, b+1552, 1558171334)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if eT != 1 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 1
	ic = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_add(ic, float64(2))
X:
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eZ
	Fn9166(m, b+4416, b+1504, 125312, b+1488, 3051240, 1)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = e3
	aL = 0
	id = *(*float64)(unsafe.Add(a, uint32(l2)))
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e4 == 7 {
		goto Y
	}
	p = aL
Z:
	if p == 0 {
		q = aL
		goto aa
	}
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = dc
aa:
	if q == 0 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[7])))
	if int32(uint32(aa)>>16) != q {
		goto n
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	aM = c + dd
	aN = aa & 65535
	aO = aN << 3
	e5 = int64(*(*uint8)(unsafe.Add(a, uint32(aM+aN+aO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e5
	ie = *(*float64)(unsafe.Add(a, uint32(aM+aO+aa&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ie
ab:
	am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = an
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fb
	Fn9870(m, b+2288, b+1456, b+1440, b+1424)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	aP = 0
	ig = *(*float64)(unsafe.Add(a, uint32(l2)))
	fc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fc == 7 {
		goto ac
	}
	r = aP
ad:
	if r == 0 {
		s = aP
		goto ae
	}
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = dg
ae:
	if s == 0 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[8])))
	if int32(uint32(ab)>>16) != s {
		goto o
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aQ = c + dh
	aR = ab & 65535
	aS = aR << 3
	fd = int64(*(*uint8)(unsafe.Add(a, uint32(aQ+aR+aS&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = fd
	ih = *(*float64)(unsafe.Add(a, uint32(aQ+aS+ab&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ih
af:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bR
	Fn10157(m, b+4416, b+1392, 125312, 3051456)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bT
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	if ao == 0 {
		goto ag
	}
	if ao != 7 {
		goto p
	}
	ii = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	if base.I32_trunc_sat_f64_u(ii) != 0 {
		goto p
	}
ag:
	fg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fh
	aT = 0
	ij = *(*float64)(unsafe.Add(a, uint32(l2)))
	fi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fi == 7 {
		goto ah
	}
	t = aT
ai:
	if t == 0 {
		u = aT
		goto aj
	}
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = dk
aj:
	if u == 0 {
		goto q
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[9])))
	if int32(uint32(ac)>>16) != u {
		goto q
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aU = c + dl
	aV = ac & 65535
	aW = aV << 3
	fj = int64(*(*uint8)(unsafe.Add(a, uint32(aU+aV+aW&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = fj
	ik = *(*float64)(unsafe.Add(a, uint32(aU+aW+ac&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ik
ak:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bW
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 37
	aX = c + l1
	il = *(*float64)(unsafe.Add(a, uint32(aX)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = il
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(aX)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bX
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fm
	Fn10157(m, b+2208, b+1360, 235568, 3051600)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bY = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bY
	bZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bZ
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fq
	Fn5571(m, b+2176, l1, b+1344, b+1328)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	im = *(*float64)(unsafe.Add(a, uint32(l3)))
	fr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Fn9120(m, b+2160, 2)
	a = m.M
	in = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	v = c + base.I32_trunc_sat_f64_u(in)
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(fr)
	*(*float64)(unsafe.Add(a, uint32(v)+24)) = im
	dp = 1
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(dp)
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	if aY != 0 {
		goto al
	}
	dq = Fn10115(m, 266160)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(dq)
	b0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = b0
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fu
	Fn9394(m, b+4416, b+1312, 2212368, b+1296)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
am:
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fy = *(*int64)(unsafe.Add(a, uint32(l2)))
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fx
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fE
	Fn9933(m, b+4416, b+1280, b+1264, b+1248, b+1232, b+1216)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
p:
	aZ = 0
	io = *(*float64)(unsafe.Add(a, uint32(l2)))
	fF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fF == 7 {
		goto an
	}
	w = aZ
ao:
	if w == 0 {
		x = aZ
		goto ap
	}
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = dt
ap:
	if x == 0 {
		goto r
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[11])))
	if int32(uint32(ad)>>16) != x {
		goto r
	}
	du = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	a0 = c + du
	a1 = ad & 65535
	a2 = a1 << 3
	fG = int64(*(*uint8)(unsafe.Add(a, uint32(a0+a1+a2&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = fG
	ip = *(*float64)(unsafe.Add(a, uint32(a0+a2+ad&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ip
aq:
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fK
	a3 = 0
	iq = *(*float64)(unsafe.Add(a, uint32(l2)))
	fL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fL == 7 {
		goto ar
	}
	y = a3
as:
	if y == 0 {
		z = a3
		goto at
	}
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = dw
at:
	if z == 0 {
		goto s
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[12])))
	if int32(uint32(ae)>>16) != z {
		goto s
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	a4 = c + dx
	a5 = ae & 65535
	a6 = a5 << 3
	fM = int64(*(*uint8)(unsafe.Add(a, uint32(a4+a5+a6&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = fM
	ir = *(*float64)(unsafe.Add(a, uint32(a4+a6+ae&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ir
au:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = b1
	Fn10157(m, b+4416, b+1168, 125312, 3051816)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = fQ
	dA = *(*int32)(unsafe.Add(a, uint32(b)+2344))
	if dA != 195 {
		goto b
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if fR != 1 {
		goto b
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	if base.F64_ge(av, float64(0)) == 0 {
		goto b
	}
	is = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	a7 = c + base.I32_trunc_sat_f64_u(is)
	dB = *(*int32)(unsafe.Add(a, uint32(a7)))
	if base.F64_lt(av, base.F64_convert_i32_s(dB)) == 0 {
		goto b
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(a7+base.I32_trunc_sat_f64_u(av))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 1
	cM = base.F64_convert_i32_u(dC)
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = cM
	aw = cM
av:
	if base.F64_eq(aw, float64(110)) != 0 {
		goto t
	}
	if base.F64_ne(aw, float64(109)) != 0 {
		h = 1
		goto c
	}
aw:
	hT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = hW
	Fn10155(m, b+4416, b+1120, 245448, 3052104, 1)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = cI
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 37
	bF = c + l1
	iO = *(*float64)(unsafe.Add(a, uint32(bF)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = iO
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(bF)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cJ
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = hX
	Fn10157(m, b+4416, b+1104, 235544, 3052176)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = cL
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = h1
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cK
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = h3
	Fn9876(m, b+1952, b+1088, b+1072, b+1056, b+1040)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = h5
	Fn10015(m, b+1024)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
J:
	i = base.I32_trunc_sat_f64_u(h6)
	goto K
k:
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = eD
	Fn9162(m, b+4416, b+1680, 245536, 3050880)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto M
N:
	k = base.I32_trunc_sat_f64_u(h8)
	goto O
l:
	eI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eJ
	Fn9162(m, b+4416, b+1648, 245536, 3051024)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto Q
R:
	n = base.I32_trunc_sat_f64_u(ia)
	goto S
m:
	eO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eP
	Fn9162(m, b+4416, b+1584, 245536, 3051168)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto U
u:
	hw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hx
	Fn10155(m, b+4416, b+720, 245448, 3052464, 1)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = hz
	iN = *(*float64)(unsafe.Add(a, uint32(C)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = iN
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(C)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cG
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hA
	Fn10157(m, b+2128, b+704, 236584, 3052536)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	hB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hC
	Fn10155(m, b+2112, b+688, 245536, 3052608, 1)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hE
	Fn10157(m, b+2096, b+672, 263688, 3052680)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hI
	Fn9881(m, b+2080, b+656, b+640)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hM = *(*int64)(unsafe.Add(a, uint32(l2)))
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hQ
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hL
	Fn9876(m, b+1904, b+624, b+608, b+592, b+576)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hS
	Fn10015(m, b+560)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	cF = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cF
	*(*int64)(unsafe.Add(a, uint32(l0))) = cF
	m.G0 = b + 4432
	return
d:
	hm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = hn
	bB = 0
	iL = *(*float64)(unsafe.Add(a, uint32(l2)))
	ho = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ho == 7 {
		goto ax
	}
	O = bB
ay:
	if O == 0 {
		P = bB
		goto az
	}
	el = int32(*(*uint16)(unsafe.Add(a, uint32(c+O)+6)))
	P = el
az:
	if P == 0 {
		goto w
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+P<<2&28)+uint32(_consts[13])))
	if int32(uint32(al)>>16) != P {
		goto w
	}
	em = *(*int32)(unsafe.Add(a, uint32(c+O)+12))
	bC = c + em
	bD = al & 65535
	bE = bD << 3
	hp = int64(*(*uint8)(unsafe.Add(a, uint32(bC+bD+bE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = hp
	iM = *(*float64)(unsafe.Add(a, uint32(bC+bE+al&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iM
x:
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = at
	cD = 4638989091168321536
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cD
	cE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	hs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cD
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b))) = hv
	Fn9876(m, b+4416, b+48, b+32, b+16, b)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto v
y:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hj
	Fn9068(m, b+4416, b+112, b+96, b+80)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = hl
	goto d
e:
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = hh
	goto y
z:
	cB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cB
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hf
	cC = 4658850669212467200
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cB
	Fn9898(m, b+2336, b+160, b+144, b+128)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	goto y
f:
	cz = 4688316893642096640
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cz
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = V
	cA = 4686004483249930240
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	Fn9329(m, b+4416, b+224, b+208)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = hb
	goto z
aA:
	Fn10017(m, 42, 96824)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn10017(m, 42, 96824)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bP
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eV
	bQ = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bP
	Fn9558(m, b+2032, b+1536, b+1520)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto X
Y:
	p = base.I32_trunc_sat_f64_u(id)
	goto Z
n:
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = e7
	Fn9162(m, b+4416, b+1472, 266136, 3051312)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto ab
ac:
	r = base.I32_trunc_sat_f64_u(ig)
	goto ad
o:
	fe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ff
	Fn9162(m, b+4416, b+1408, 245536, 3051384)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto af
ah:
	t = base.I32_trunc_sat_f64_u(ij)
	goto ai
q:
	fk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fl
	Fn9162(m, b+4416, b+1376, 245448, 3051528)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto ak
al:
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(aY)
	goto am
an:
	w = base.I32_trunc_sat_f64_u(io)
	goto ao
r:
	fH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fI
	Fn9162(m, b+4416, b+1200, 45304, 3051672)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto aq
ar:
	y = base.I32_trunc_sat_f64_u(iq)
	goto as
s:
	fN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fO
	Fn9162(m, b+4416, b+1184, 245536, 3051744)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto au
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_convert_i32_u(l1)
	C = c + l1
	ge = int64(*(*uint8)(unsafe.Add(a, uint32(C)+480)))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ge
	ix = *(*float64)(unsafe.Add(a, uint32(C)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = ix
	gf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = gg
	be = 0
	iy = *(*float64)(unsafe.Add(a, uint32(l2)))
	gh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gh == 7 {
		goto aB
	}
	D = be
aC:
	if D == 0 {
		E = be
		goto aD
	}
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = dO
aD:
	if E == 0 {
		goto A
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[14])))
	if int32(uint32(ag)>>16) != E {
		goto A
	}
	dP = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	bf = c + dP
	bg = ag & 65535
	bh = bg << 3
	gi = int64(*(*uint8)(unsafe.Add(a, uint32(bf+bg+bh&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = gi
	iz = *(*float64)(unsafe.Add(a, uint32(bf+bh+ag&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iz
aE:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = cb
	bi = 0
	iA = *(*float64)(unsafe.Add(a, uint32(l2)))
	gl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gl == 7 {
		goto aF
	}
	F = bi
aG:
	if F == 0 {
		G = bi
		goto aH
	}
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = dR
aH:
	if G == 0 {
		goto B
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[15])))
	if int32(uint32(ah)>>16) != G {
		goto B
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	bj = c + dS
	bk = ah & 65535
	bl = bk << 3
	gm = int64(*(*uint8)(unsafe.Add(a, uint32(bj+bk+bl&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = gm
	iB = *(*float64)(unsafe.Add(a, uint32(bj+bl+ah&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iB
aI:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cd
	Fn10157(m, b+4416, b+848, 125312, 3052392)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = cg
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gs
	Fn9870(m, b+4416, b+832, b+816, b+800)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ci
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = R
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ch
	Fn9870(m, b+1936, b+784, b+768, b+752)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if 1 < uint64(cj+-1) {
		goto aJ
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	cP = float64(0)
	if base.F64_gt(cO, cP)|base.F64_lt(cO, cP) != 1 {
		goto g
	}
	goto u
C:
	if base.I32_wrap_i64(Q) != g {
		h = g
		goto c
	}
	if a8 == 109 {
		goto aw
	}
	h = g
	goto c
t:
	a9 = 0
	it = *(*float64)(unsafe.Add(a, uint32(l2)))
	fW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fW == 7 {
		goto aK
	}
	A = a9
aL:
	if A == 0 {
		B = a9
		goto aM
	}
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = dF
aM:
	if B == 0 {
		goto D
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[16])))
	if int32(uint32(af)>>16) != B {
		goto D
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	ba = c + dG
	bb = af & 65535
	bc = bb << 3
	fX = int64(*(*uint8)(unsafe.Add(a, uint32(ba+bb+bc&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = fX
	iu = *(*float64)(unsafe.Add(a, uint32(ba+bc+af&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iu
aN:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = b3
	Fn10157(m, b+4416, b+992, 125312, 3051960)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = b5
	Fn9067(m, b+4416, b+976)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ap
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = b7
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ap
	if base.I32_wrap_i64(ap) != 4 {
		goto aO
	}
	b8 = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = b8
	b9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b9
	Fn9085(m, b+4416, b+960)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ca
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = f2
	bd = base.B2i32(ca == 1)
aP:
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if f3 != 1 {
		goto E
	}
	if bd == 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 1
	iv = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	iw = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_add(iv, iw)
aQ:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+2248))
	if dM == 0 {
		goto aA
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gb
	Fn9166(m, b+4416, b+912, 125312, b+896, 3052032, 1)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = gd
	h = 0
	goto c
aR:
	g = 1
	a8 = base.I32_trunc_sat_f64_u(cN)
	dE = base.B2i32(base.I32_wrap_i64(Q) != g)
	if base.I32_wrap_i64(Q) != g {
		goto C
	}
	if a8 != 110 {
		goto C
	}
	goto t
b:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fV
	Fn9869(m, b+2240, b+1152, b+1136)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if Q != 1 {
		goto aR
	}
	aw = cN
	goto av
aK:
	A = base.I32_trunc_sat_f64_u(it)
	goto aL
D:
	fY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fZ
	Fn9162(m, b+4416, b+1008, 245536, 3051888)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto aN
aO:
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = 4607182418800017408
	bd = 1
	goto aP
E:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = f7
	Fn9558(m, b+2192, b+944, b+928)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto aQ
aB:
	D = base.I32_trunc_sat_f64_u(iy)
	goto aC
A:
	gj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gk
	Fn9162(m, b+4416, b+880, 264936, 3052248)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto aE
aF:
	F = base.I32_trunc_sat_f64_u(iA)
	goto aG
B:
	gn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gp
	Fn9162(m, b+4416, b+864, 245536, 3052320)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto aI
g:
	if h == 0 {
		goto h
	}
	if base.I32_wrap_i64(ao) != 7 {
		goto aS
	}
	iC = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	if base.I32_trunc_sat_f64_u(iC) == 0 {
		goto d
	}
aS:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 4845873199050653695
	ck = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ck
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	if gy != ck {
		goto aT
	}
	iD = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	if base.F64_gt(iD, float64(9.007199254740991e+15)) != 0 {
		goto h
	}
	goto d
aJ:
	if cj == 0 {
		goto g
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gx
	dX = Fn10003(m, b+736)
	a = m.M
	if dX != 0 {
		goto u
	}
	goto g
h:
	bm = 0
	iE = *(*float64)(unsafe.Add(a, uint32(l2)))
	gD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gD == 7 {
		goto aU
	}
	H = bm
aV:
	if H == 0 {
		I = bm
		goto aW
	}
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = d0
aW:
	if I == 0 {
		goto F
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[17])))
	if int32(uint32(ai)>>16) != I {
		goto F
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	bn = c + d1
	bo = ai & 65535
	bp = bo << 3
	gE = int64(*(*uint8)(unsafe.Add(a, uint32(bn+bo+bp&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = gE
	iF = *(*float64)(unsafe.Add(a, uint32(bn+bp+ai&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iF
aX:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cl
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gK
	Fn9874(m, b+4416, b+496, b+480, b+464)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = gM
	cn = 4686476173738246144
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cn
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = S
	co = 4686004483249930240
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = S
	Fn9329(m, b+4416, b+448, b+432)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = cq
	cr = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = cr
	cs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cs
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cp
	Fn9898(m, b+2064, b+416, b+400, b+384)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if h != 0 {
		goto aY
	}
	bq = 0
	iG = *(*float64)(unsafe.Add(a, uint32(l2)))
	gP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gP == 7 {
		goto aZ
	}
	J = bq
a0:
	if J == 0 {
		K = bq
		goto a1
	}
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = d6
a1:
	if K == 0 {
		goto G
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[18])))
	if int32(uint32(aj)>>16) != K {
		goto G
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	br = c + d7
	bs = aj & 65535
	bt = bs << 3
	gQ = int64(*(*uint8)(unsafe.Add(a, uint32(br+bs+bt&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = gQ
	iH = *(*float64)(unsafe.Add(a, uint32(br+bt+aj&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iH
a2:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aq
	ct = 4639024275540410368
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ct
	cu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ar
	gT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ct
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gW
	Fn9876(m, b+4416, b+352, b+336, b+320, b+304)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto v
aT:
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gC
	dY = Fn10149(m, b+544, b+528)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if dY != 1 {
		goto d
	}
	goto h
aU:
	H = base.I32_trunc_sat_f64_u(iE)
	goto aV
F:
	gF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gG
	Fn9162(m, b+4416, b+512, 45304, 3052752)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto aX
aY:
	W = *(*float64)(unsafe.Add(a, uint32(l3)))
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if T != 1 {
		goto a3
	}
	if base.F64_ne(W, float64(16)) != 0 {
		goto i
	}
	goto e
aZ:
	J = base.I32_trunc_sat_f64_u(iG)
	goto a0
G:
	gR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gS
	Fn9162(m, b+4416, b+368, 264992, 3052824)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto a2
i:
	bu = 0
	iI = *(*float64)(unsafe.Add(a, uint32(l2)))
	gX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gX == 7 {
		goto a4
	}
	L = bu
a5:
	if L == 0 {
		N = bu
		goto a6
	}
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(c+L)+6)))
	N = ea
a6:
	if N == 0 {
		goto H
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+N<<2&28)+uint32(_consts[19])))
	if int32(uint32(ak)>>16) != N {
		goto H
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c+L)+12))
	bv = c + eb
	bw = ak & 65535
	bx = bw << 3
	gY = int64(*(*uint8)(unsafe.Add(a, uint32(bv+bw+bx&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = gY
	iJ = *(*float64)(unsafe.Add(a, uint32(bv+bx+ak&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iJ
a7:
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = as
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = g1
	if base.I32_wrap_i64(as) != 4 {
		goto a8
	}
	cv = 4656722014701092864
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cv
	cw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cw
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g3
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cw
	Fn9070(m, b+4416, 6, b+256, b+240)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = g5
	iK = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	ay = iK
a9:
	cT = float64(0)
	if base.F64_gt(ay, cT)|base.F64_lt(ay, cT) != 1 {
		goto e
	}
	if T != 1 {
		goto ba
	}
	if base.F64_eq(W, float64(2)) != 0 {
		goto I
	}
	goto f
a3:
	if base.I32_wrap_i64(T) != 1 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(W) == 16 {
		goto e
	}
	goto i
a4:
	L = base.I32_trunc_sat_f64_u(iI)
	goto a5
H:
	gZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g0
	Fn9162(m, b+4416, b+288, 244056, 3052896)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto a7
a8:
	if as == 1 {
		by = b + 2336
		goto bb
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g7
	Fn9067(m, b+4416, b+272)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	by = b + 4416
bb:
	f = *(*float64)(unsafe.Add(a, uint32(by)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto bc
	}
	bA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
bd:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 1
	cS = base.F64_convert_i32_u(bA & 2048)
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = cS
	ay = cS
	goto a9
bc:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		bz = 0
		goto be
	}
	cQ = float64(4.294967296e+09)
	ax = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), cQ)), f)
	if base.F64_lt(ax, float64(0)) != 0 {
		goto bf
	}
	cR = ax
bg:
	bz = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cR))
be:
	bA = bz
	goto bd
bf:
	cR = base.F64_add(ax, cQ)
	goto bg
I:
	cx = 4688316618764189696
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cx
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = U
	cy = 4686004483249930240
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	Fn9329(m, b+4416, b+192, b+176)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = g9
	goto z
ba:
	if base.I32_wrap_i64(T) != 1 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(W) != 2 {
		goto f
	}
	goto I
ax:
	O = base.I32_trunc_sat_f64_u(iL)
	goto ay
w:
	hq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hr
	Fn9162(m, b+4416, b+64, 264992, 3052968)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	goto x
	goto x
}
func Fn2346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var ca, a, cb, cc, d, u, f, cd, G, ce, cf, H, I, J, cg, ch int32
	var K, B, L, N, O, e, P, ci, cj, Q, ck, C, cl, cm, cn, R int32
	var co, cp, cq, cr, cs, ct, cu, cv, S, cw, cx, cy, cz, cA, cB, cC int32
	var cD, cE, cF, h, r, T, U, V, W, cG, cH, cI, X, Y, Z, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, aa, ab, cT, cU, cV, cW, ac int32
	var ad, cX, cY, cZ, ae, af, c0, c1, v, w, ag, ah, c2, c3, c4, c5 int32
	var c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, x int32
	var dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, D int32
	var dA, dB, dC, s, dD, dE, dF, dG, dH, y, z, ai, dI int32
	var c, aj, ak, al, dJ, am, an, dK, dL, dM, dN, dO, dP, dQ, dR, ao int64
	var ap, aq, dS, dT, ar, as, i, dU, dV, dW, dX, j, at, au, dY, dZ int64
	var d0, d1, d2, d3, d4, av, aw, ax, ay, az, aA, aB, d5, d6, d7, d8 int64
	var d9, ea, aC, aD, eb, ec, ed, ee, ef, eg, eh, ei, ej, aE, aF, aG int64
	var aH, aI, aJ, aK, o, aL, ek, el, em, en, eo, ep, eq, er, es, et int64
	var aM, eu, ev, ew, ex, aN, aO, aP, ey, aQ, ez, E, t, eA, eB, eC int64
	var eD, aR, eE, eF, eG, eH, eI, eJ, aS, eK, eL, eM, eN, eO, eP, eQ int64
	var eR, eS, eT, eU, eV, eW, eX, eY, eZ, aT, aU, aV, k, aW, aX, aY int64
	var e0, e1, e2, e3, e4, aZ, e5, e6, e7, a0, e8, e9, fa, fb, a1, a2 int64
	var a3, a4, fc, fd, fe, ff, fg, fh, a5, a6, a7, p, fi, fj, fk, fl int64
	var fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, a8, a9 int64
	var ba, q, bb, bc, fA, fB, fC, fD, bd, fE, fF, fG, fH, fI, fJ, fK int64
	var fL, fM, fN, be, bf, bg, l, bh, bi, bj, bk, bl, fO, fP, fQ, fR int64
	var bm, bn, bo, fS, bp, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3 int64
	var f4, f5, f6, f7, f8, f9, bq, br, ga, gb, A, bs, gc, gd, ge, gf int64
	var bt, bu, bv, gg, gh, gi, gj, gk, bw, bx, by, n, bz, bA, bB, bC int64
	var bD, gl, gm, bE, gn, gp, bF, bG, gq, gr, bH, bI, bJ, gs, gt, gu int64
	var bK, gv, gw, gx, gy, F, gz, bL, gA, gB, bM, gC, gD, gE, gF, gG int64
	var gH, gI, gJ, gK, gL, bN, bO, bP, bQ, gM, gN, gO, gP, gQ, gR, bR int64
	var bS, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6 int64
	var g7, bT, g8, g9, ha, hb, hc int64
	var hd, he, hf, bU, hg, bV, bW, hh, hi, hj, hk, bX, bY, bZ, hl, g float64
	var b0, b1, hm, hn, ho, b2, hp, b3, b4, b5, b6, b7, b8, b9, hq, hr float64
	var hs, ht float64
	ca = m.G0
	a = ca - 5024
	m.G0 = a
	if 33030144 <= uint32(a+2976) {
		goto p
	}
	cb = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(cb-(a+2976)) < 131073 {
		goto p
	}
	Fn8678(m, a+2976)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
p:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = c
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
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	u = Fn10114(m, l1, 2)
	b = m.M
	f = d + u
	hd = *(*float64)(unsafe.Add(b, uint32(l2)))
	*(*float64)(unsafe.Add(b, uint32(f)+8)) = hd
	aj = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*uint8)(unsafe.Add(b, uint32(f)+16)) = uint8(aj)
	if uint32(base.I32_wrap_i64(aj)) < 3 {
		goto w
	}
	Fn10056(m, u)
	b = m.M
w:
	he = *(*float64)(unsafe.Add(b, uint32(l3)))
	*(*float64)(unsafe.Add(b, uint32(f)+24)) = he
	ak = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*uint8)(unsafe.Add(b, uint32(f)+32)) = uint8(ak)
	if uint32(base.I32_wrap_i64(ak)) < 3 {
		goto x
	}
	Fn10056(m, u)
	b = m.M
x:
	cd = *(*int32)(unsafe.Add(b, uint32(f)))
	G = d + cd
	hf = *(*float64)(unsafe.Add(b, uint32(G)+uint32(_consts[20])))
	*(*float64)(unsafe.Add(b, uint32(a)+2960)) = hf
	al = int64(*(*uint8)(unsafe.Add(b, uint32(G)+uint32(_consts[21]))))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = al
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = dJ
	Fn10157(m, a+2944, a+1824, 127168, 5641008)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = am
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = dP
	Fn9876(m, a+2640, a+1808, a+1792, a+1776, a+1760)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	H = 0
	I = Fn10106(m, H, 2)
	b = m.M
	J = d + I
	*(*int32)(unsafe.Add(b, uint32(J))) = H
	*(*float64)(unsafe.Add(b, uint32(a)+2912)) = base.F64_convert_i32_u(I)
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = 72
	dQ = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = dR
	Fn10157(m, a+2640, a+1744, 726520, 5641080)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ao = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = ap
	bU = *(*float64)(unsafe.Add(b, uint32(a)+2640))
	*(*float64)(unsafe.Add(b, uint32(a)+2960)) = bU
	aq = ap & 4294967295
	if aq == 72 {
		goto y
	}
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = dT
	Fn9115(m, a+2640, a+1728)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = ar
	Fn10116(m, a+1712)
	b = m.M
y:
	K = base.I32_trunc_sat_f64_u(bU)
	B = d + K
	L = a + 2144
	N = a + 2208
	O = int32(*(*uint8)(unsafe.Add(b, _consts[22])))
	e = 0
c:
	if aq != 72 {
		goto z
	}
	P = *(*int32)(unsafe.Add(b, uint32(B)))
	if P <= e {
		goto e
	}
	if uint32(P) <= uint32(e) {
		goto f
	}
	ci = *(*int32)(unsafe.Add(b, uint32(B)+8))
	if uint32(ci) <= uint32(e) {
		goto f
	}
	cj = *(*int32)(unsafe.Add(b, uint32(B)+4))
	i = *(*int64)(unsafe.Add(b, uint32(d+cj+e<<3)))
	if i == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(i) {
		goto A
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = i
g:
	aP = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = aP
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = ey
	if base.I32_wrap_i64(aP) != 0 {
		goto B
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2624)) = base.F64_convert_i32_u(K)
	aQ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aQ
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = ez
	Fn9424(m, a+2880, a+1360, e)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
B:
	h = e + 1
h:
	E = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = E
	t = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = 2
	r = base.I32_wrap_i64(t)
	T = base.B2i32(2 < uint32(r&-5)) & base.B2i32(r&-129 != 67)
	*(*float64)(unsafe.Add(b, uint32(a)+2880)) = base.F64_convert_i32_u(T)
	hk = *(*float64)(unsafe.Add(b, uint32(a)+2864))
	U = base.I32_trunc_sat_f64_u(hk)
	V = 0
	W = base.B2i32(t&4294967295 == 7) & base.B2i32(U == V)
	if T == V {
		goto C
	}
	if W != 0 {
		goto D
	}
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = eB
	Fn10157(m, a+2848, a+1344, 721928, 5641152)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = eD
	Fn10157(m, a+2832, a+1328, 137896, 5641224)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	if 1 < uint64(aR+-1) {
		goto E
	}
	bX = *(*float64)(unsafe.Add(b, uint32(a)+2832))
	bY = float64(0)
	if base.F64_gt(bX, bY)|base.F64_lt(bX, bY) != 1 {
		goto i
	}
F:
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = fR
	Fn10157(m, a+2640, a+1296, 721928, 5641512)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = bm
	Fn10157(m, a+2640, a+1280, 137896, 5641584)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = bo
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = fS
	if base.I32_wrap_i64(bo) != 33 {
		goto G
	}
	c8 = *(*int32)(unsafe.Add(b, _consts[23]))
	if c8 != 0 {
		b2 = float64(87864)
		goto H
	}
	c9 = Fn9372(m)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	b2 = base.F64_convert_i32_u(c9)
H:
	*(*float64)(unsafe.Add(b, uint32(a)+2464)) = b2
	bp = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = bp
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = fU
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = bp
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = fV
	Fn9164(m, a+2640, a+1248, a+1232)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
I:
	hp = *(*float64)(unsafe.Add(b, uint32(a)+2640))
	if base.F64_eq(hp, float64(0)) != 0 {
		goto J
	}
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = fZ
	Fn10157(m, a+2800, a+1184, 721928, 5641656)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = f1
	Fn10157(m, a+2784, a+1168, 137896, 5641728)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(b, uint32(a)+2792))
	if dg != 9 {
		goto K
	}
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = f3
	Fn8799(m, a+2768, a+1136)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	x = a + 2768
q:
	A = *(*int64)(unsafe.Add(b, uint32(x)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = A
	bs = *(*int64)(unsafe.Add(b, uint32(x)))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = A
	if 1 < uint64(A+-1) {
		goto L
	}
	b3 = *(*float64)(unsafe.Add(b, uint32(a)+2816))
	b4 = float64(0)
	if base.F64_gt(b3, b4)|base.F64_lt(b3, b4) != 1 {
		goto j
	}
M:
	bE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = bE
	gn = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = gp
	bF = 4683509416488599552
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = bE
	Fn9903(m, a+2336, a+1104, a+1088)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	if 1 < uint64(bG+-1) {
		goto N
	}
	b5 = *(*float64)(unsafe.Add(b, uint32(a)+2336))
	b6 = float64(0)
	if base.F64_gt(b5, b6)|base.F64_lt(b5, b6) != 1 {
		goto k
	}
O:
	b7 = float64(1)
P:
	*(*float64)(unsafe.Add(b, uint32(a)+2848)) = b7
	bH = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bH
	bI = 4664559333583880192
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = bI
	bJ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = bJ
	gs = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = gt
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = bJ
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = gu
	Fn9913(m, a+2304, a+1056, a+1040)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	if 1 < uint64(bK+-1) {
		goto Q
	}
	b8 = *(*float64)(unsafe.Add(b, uint32(a)+2304))
	b9 = float64(0)
	if base.F64_gt(b8, b9)|base.F64_lt(b8, b9) == 1 {
		goto r
	}
s:
	dA = *(*int32)(unsafe.Add(b, uint32(a)+2728))
	if dA != 72 {
		goto R
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = 1
	hs = *(*float64)(unsafe.Add(b, uint32(a)+2720))
	dB = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(hs))))
	*(*float64)(unsafe.Add(b, uint32(a)+2832)) = base.F64_convert_i32_u(dB)
	s = a + 2832
l:
	gI = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(s)))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(s)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = gL
	ht = *(*float64)(unsafe.Add(b, uint32(a)+2848))
	dD = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(ht))+12))
	if dD == 0 {
		goto S
	}
	bN = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bN
	Fn10157(m, a+2640, a+928, 111680, 5642160)
	b = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = bP
	gM = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = gR
	Fn9874(m, a+2640, a+912, a+896, a+880)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = bS
	gS = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = gV
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bR
	Fn9870(m, a+2640, a+864, a+848, a+832)
	b = m.M
	dG = m.ExcPending
	if dG == 0 {
		gW = *(*int64)(unsafe.Add(b, uint32(a)+2648))
		*(*int64)(unsafe.Add(b, uint32(a)+2840)) = gW
		gX = *(*int64)(unsafe.Add(b, uint32(a)+2640))
		*(*int64)(unsafe.Add(b, uint32(a)+2832)) = gX
		e = h
		goto c
	}
a:
	return
f:
	aO = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = aO
	goto g
e:
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	if d0 != 0 {
		goto T
	}
	hh = *(*float64)(unsafe.Add(b, uint32(a)+2944))
	if base.I32_trunc_sat_f64_u(hh) == 0 {
		goto U
	}
T:
	Fn10117(m)
	b = m.M
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = d2
	Fn9116(m, a+2640, a+1664)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
U:
	d3 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = d4
	Fn10157(m, a+2640, a+1648, 721928, 5642304)
	b = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = av
	hi = *(*float64)(unsafe.Add(b, uint32(a)+2640))
	*(*float64)(unsafe.Add(b, uint32(a)+2960)) = hi
	cr = *(*int32)(unsafe.Add(b, uint32(J)+12))
	if cr == 0 {
		goto V
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = ax
	ay = 4681420344395825152
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = ay
	az = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = az
	Fn9303(m, a+2896, a+1632, a+1616, -2121884290)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	aA = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = aA
	aB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aB
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = d8
	Fn9870(m, a+2640, a+1600, a+1584, a+1568)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = ea
W:
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	if ef&4294967167 != 67 {
		goto X
	}
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = eh
Y:
	aE = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = aF
	aG = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = 4683509416488599552
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = 4664559333583880192
	S = a + 2640
	Fn10143(m, S, 3, a+1888)
	b = m.M
	aH = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = aI
	aJ = 4680774381314506752
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = aJ
	aK = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = aK
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = o
	aL = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = o
	Fn9511(m, S, a+1504, a+1488, a+1472, a+1456)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = el
	if base.I32_wrap_i64(av) == 0 {
		goto Z
	}
	em = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ep
	Fn9166(m, a+2640, a+1440, 137896, a+1424, 5642376, 1)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = er
	es = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = es
	et = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = et
	Fn10157(m, a+2640, a+1408, 721928, 5642448)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = aM
	hj = *(*float64)(unsafe.Add(b, uint32(a)+2640))
	*(*float64)(unsafe.Add(b, uint32(a)+2960)) = hj
	cz = 0
	cA = *(*int32)(unsafe.Add(b, _consts[24]))
	cB = Fn10113(m, cA+6399, u)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+2944)) = base.F64_convert_i32_u(cB)
	if base.I32_wrap_i64(aM) == cz {
		goto aa
	}
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = ex
	Fn9166(m, a+2928, a+1392, 244040, a+1376, 5644032, 1)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aN = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aN
	*(*int64)(unsafe.Add(b, uint32(l0))) = aN
	m.G0 = a + 5024
	return
z:
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = dV
	Fn9207(m, a+2640, a+1696)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = dX
	hg = *(*float64)(unsafe.Add(b, uint32(a)+2944))
	C = d + base.I32_trunc_sat_f64_u(hg)
	cl = *(*int32)(unsafe.Add(b, uint32(C)))
	if uint32(cl) < 3 {
		goto m
	}
	cm = *(*int32)(unsafe.Add(b, uint32(C)+8))
	if uint32(cm) <= 2 {
		goto m
	}
	cn = *(*int32)(unsafe.Add(b, uint32(C)+4))
	j = *(*int64)(unsafe.Add(b, uint32(d+cn)+16))
	if j == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(j) {
		goto ab
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = j
n:
	au = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	if 1 < uint64(au+-1) {
		goto ac
	}
	bV = *(*float64)(unsafe.Add(b, uint32(a)+2608))
	bW = float64(0)
	if base.F64_gt(bV, bW)|base.F64_lt(bV, bW) != 1 {
		h = e
		goto h
	}
	goto e
A:
	if i&4398046511104 != 0 {
		Q = a + 2640
		*(*int64)(unsafe.Add(b, uint32(Q)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2640)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto g
m:
	at = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = at
	goto n
ab:
	if j&4398046511104 != 0 {
		R = a + 2608
		*(*int64)(unsafe.Add(b, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2608)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto n
ac:
	if au == 0 {
		h = e
		goto h
	}
	dY = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = dZ
	co = Fn10003(m, a+1680)
	b = m.M
	if co == 0 {
		h = e
		goto h
	}
	goto e
V:
	aC = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = aC
	aD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = aD
	eb = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = ec
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = aD
	Fn9192(m, a+2640, a+1552, a+1536)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = ee
	goto W
X:
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = ej
	Fn9072(m, a+2640, a+1520)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto Y
aa:
	Fn10017(m, 42, 96824)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn10017(m, 42, 96824)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	if fJ&4294967167 != 67 {
		goto ad
	}
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = fL
ae:
	be = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = bf
	bg = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = 4694757695318654976
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = bg
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = l
	Fn10143(m, a+2640, 3, a+2048)
	b = m.M
	bh = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = bi
	bj = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = bj
	bk = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = l
	bl = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = l
	Fn9118(m, a+2032, a+304, a+288, a+272, a+256)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = fP
	Fn10015(m, a+240)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = fb
	hm = *(*float64)(unsafe.Add(b, uint32(a)+2848))
	cV = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(hm))+12))
	if cV == 0 {
		goto af
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = a1
	Fn10157(m, a+2640, a+224, 111680, 5642232)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = 37
	ac = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*float64)(unsafe.Add(b, uint32(a)+2768)) = base.F64_convert_i32_u(ac)
	ad = d + ac
	fc = int64(*(*uint8)(unsafe.Add(b, uint32(ad)+uint32(_consts[25]))))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = fc
	hn = *(*float64)(unsafe.Add(b, uint32(ad)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(b, uint32(a)+2752)) = hn
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	if fd&4294967167 != 67 {
		goto ag
	}
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = ff
ah:
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = a6
	*(*int64)(unsafe.Add(b, uint32(N))) = a6
	*(*int64)(unsafe.Add(b, uint32(N)+8)) = a5
	a7 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = a7
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = p
	Fn10143(m, a+2672, 3, a+2192)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = p
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = fl
	Fn9870(m, a+2656, a+192, a+176, a+160)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = fr
	Fn9870(m, a+2640, a+144, a+128, a+112)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = ft
	e = h
	goto c
t:
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = 37
	aa = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*float64)(unsafe.Add(b, uint32(a)+2848)) = base.F64_convert_i32_u(aa)
	ab = d + aa
	e4 = int64(*(*uint8)(unsafe.Add(b, uint32(ab)+uint32(_consts[27]))))
	hl = *(*float64)(unsafe.Add(b, uint32(ab)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(b, uint32(a)+2832)) = hl
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = e4
	switch r {
	case 0:
		goto ai
	case 1:
		g = float64(216)
		goto b
	case 2:
		goto aj
	case 3:
		goto u
	case 4:
		goto ak
	case 5:
		goto al
	case 6:
		goto am
	default:
	}
	if r == 67 {
		goto an
	}
	if r != 195 {
		goto u
	}
an:
	g = float64(2856)
b:
	*(*float64)(unsafe.Add(b, uint32(a)+2816)) = g
	aZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = aZ
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = e6
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aZ
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = e7
	Fn9886(m, a+2240, a+368, a+352)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	if 1 < uint64(a0+-1) {
		goto ao
	}
	b0 = *(*float64)(unsafe.Add(b, uint32(a)+2240))
	b1 = float64(0)
	if base.F64_gt(b0, b1)|base.F64_lt(b0, b1) == 1 {
		goto d
	}
	goto o
D:
	if U == 0 {
		goto d
	}
	goto t
C:
	if W == 0 {
		goto t
	}
	goto d
i:
	X = 0
	Y = Fn10106(m, X, 2)
	b = m.M
	Z = d + Y
	*(*int32)(unsafe.Add(b, uint32(Z))) = X
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = eH
	Fn10157(m, a+2816, a+592, 721928, 5641296)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = eJ
	Fn10157(m, a+2800, a+576, 731648, 5641368)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bZ = base.F64_convert_i32_u(Y)
	*(*float64)(unsafe.Add(b, uint32(a)+2592)) = bZ
	aS = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aS
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = eM
	Fn9212(m, a+2640, a+560, a+544)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+2784)) = bZ
	cM = *(*int32)(unsafe.Add(b, uint32(Z)+12))
	if cM == 0 {
		goto ap
	}
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = eO
	Fn10157(m, a+2752, a+528, 212672, 5641440)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = eS
	Fn9881(m, a+2768, a+512, a+496)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
aq:
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	if eV&4294967167 != 67 {
		goto ar
	}
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = eX
as:
	aT = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = aU
	aV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = 4694757214282317824
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = aV
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = k
	Fn10143(m, a+2736, 3, a+2544)
	b = m.M
	aW = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = k
	aX = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = k
	aY = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = k
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = e1
	Fn9118(m, a+2528, a+448, a+432, a+416, a+400)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = e3
	Fn10015(m, a+384)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	if aR == 0 {
		goto i
	}
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = eF
	cI = Fn10003(m, a+1312)
	b = m.M
	if cI != 0 {
		goto F
	}
	goto i
ap:
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = eU
	Fn8737(m, a+2768, a+480)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto aq
ar:
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = eZ
	Fn9072(m, a+2640, a+464)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto as
aj:
	g = float64(96584)
	goto b
u:
	g = float64(111656)
	goto b
ak:
	g = float64(96632)
	goto b
al:
	g = float64(96616)
	goto b
am:
	g = float64(96600)
	goto b
ai:
	g = float64(536)
	goto b
ao:
	if a0 == 0 {
		goto o
	}
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = e9
	cU = Fn10003(m, a+336)
	b = m.M
	if cU == 0 {
		goto o
	}
	goto d
af:
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = 37
	ae = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*float64)(unsafe.Add(b, uint32(a)+2816)) = base.F64_convert_i32_u(ae)
	af = d + ae
	fu = int64(*(*uint8)(unsafe.Add(b, uint32(af)+uint32(_consts[25]))))
	ho = *(*float64)(unsafe.Add(b, uint32(af)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(b, uint32(a)+2800)) = ho
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	if fv&4294967167 != 67 {
		goto at
	}
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = fx
au:
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = a9
	*(*int64)(unsafe.Add(b, uint32(L))) = a9
	*(*int64)(unsafe.Add(b, uint32(L)+8)) = a8
	ba = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = ba
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = q
	Fn10143(m, a+2640, 3, a+2128)
	b = m.M
	bb = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = q
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = fB
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bb
	Fn9870(m, a+2752, a+80, a+64, a+48)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	v = Fn10049(m, O, 72)
	b = m.M
	w = d + v
	*(*int64)(unsafe.Add(b, uint32(w)+8)) = 2
	ag = 16
	*(*int32)(unsafe.Add(b, uint32(w)+4)) = v + ag
	ah = 0
	*(*int32)(unsafe.Add(b, uint32(w))) = ah
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = fD
	Fn10109(m, v, ah, a+32)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(w))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = base.F64_convert_i32_u(v)
	bd = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bd
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a))) = fG
	Fn9301(m, a+2640, a+ag, a)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = fI
	e = h
	goto c
ag:
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = fh
	Fn9072(m, a+2640, a+208)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto ah
at:
	fy = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = fz
	Fn9072(m, a+2640, a+96)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto au
ad:
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = fN
	Fn9072(m, a+2640, a+320)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto ae
G:
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = fX
	dc = *(*int32)(unsafe.Add(b, _consts[29]))
	Fn9034(m, a+2640, a+1264, 9, dc)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto I
J:
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = f9
	Fn10157(m, a+2640, a+1216, 721928, 5641872)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = bq
	Fn10157(m, a+2640, a+1200, 137896, 5641944)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	ga = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = gb
	x = a + 2784
	goto q
K:
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = f5
	Fn10157(m, a+2640, a+1152, 46288, 5641800)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = f7
	x = a + 2768
	goto q
j:
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = gf
	Fn10157(m, a+2640, a+720, 721928, 5642016)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bt
	Fn10157(m, a+2640, a+704, 731648, 5642088)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = bv
	gg = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = gg
	if bv&4294967167 != 67 {
		goto av
	}
	gh = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = gi
aw:
	bw = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = bx
	by = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = 4694757695318654976
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = by
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = n
	Fn10143(m, a+2640, 3, a+2416)
	b = m.M
	bz = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = bA
	bB = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = bB
	bC = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = n
	bD = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = n
	Fn9118(m, a+2400, a+672, a+656, a+640, a+624)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = gm
	Fn10015(m, a+608)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if A == 0 {
		goto j
	}
	gc = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = gd
	dl = Fn10003(m, a+1120)
	b = m.M
	if dl != 0 {
		goto M
	}
	goto j
av:
	gj = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = gk
	Fn9072(m, a+2640, a+688)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto aw
k:
	b7 = float64(0)
	goto P
N:
	if bG == 0 {
		goto k
	}
	gq = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = gr
	ds = Fn10003(m, a+1072)
	b = m.M
	if ds != 0 {
		goto O
	}
	goto k
r:
	dv = *(*int32)(unsafe.Add(b, uint32(a)+2728))
	if dv != 72 {
		goto ax
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = 1
	hq = *(*float64)(unsafe.Add(b, uint32(a)+2720))
	dw = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(hq))))
	*(*float64)(unsafe.Add(b, uint32(a)+2832)) = base.F64_convert_i32_u(dw)
	D = a + 2832
v:
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = 1
	hr = *(*float64)(unsafe.Add(b, uint32(D)))
	*(*float64)(unsafe.Add(b, uint32(a)+2816)) = base.F64_add(hr, float64(-1))
	s = a + 2816
	goto l
Q:
	if bK == 0 {
		goto s
	}
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = gw
	du = Fn10003(m, a+1024)
	b = m.M
	if du == 0 {
		goto s
	}
	goto r
ax:
	gx = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = gy
	Fn9872(m, a+2640, a+1008)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = F
	gz = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = gz
	if base.I32_wrap_i64(F) != 4 {
		goto ay
	}
	bL = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = bL
	gA = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = gB
	bM = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bL
	Fn9070(m, a+2816, 1, a+976, a+960)
	b = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	s = a + 2816
	goto l
ay:
	if F == 1 {
		D = a + 2832
		goto v
	}
	gC = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = gD
	Fn9067(m, a+2640, a+992)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	D = a + 2640
	goto v
R:
	gE = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = gF
	Fn9872(m, a+2640, a+944)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = gH
	s = a + 2832
	goto l
S:
	gY = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = g3
	Fn9874(m, a+2640, a+816, a+800, a+784)
	b = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = g5
	y = Fn10049(m, O, 72)
	b = m.M
	z = d + y
	*(*int64)(unsafe.Add(b, uint32(z)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(z)+4)) = y + 16
	ai = 0
	*(*int32)(unsafe.Add(b, uint32(z))) = ai
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = g7
	Fn10109(m, y, ai, a+768)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(z))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2256)) = base.F64_convert_i32_u(y)
	bT = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bT
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = ha
	Fn9301(m, a+2640, a+752, a+736)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	hb = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = hc
	e = h
	goto c
}
func Fn5472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bM, b, bN, bO, p, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, K, L, ca, cb, y, cc int32
	var cd, ce, N, e, n, cf, O, cg, ch, P, f, ci, cj, Q, ck, cl int32
	var cm, cn, q, r, R, co, cp, S, c, T, cq, cr, U, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var V, c1, c2, c3, c4, c5, c6, c7, W, c8, c9, da, db, dc, dd, de int32
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du int32
	var dv, dw, dx int32
	var d, dy, dz, X, dA, dB, dC, dD, dE, Y, dF, dG, dH, dI, z, dJ int64
	var dK, dL, dM, dN, dO, dP, dQ, dR, A, dS, dT, dU, dV, dW, B, dX int64
	var dY, dZ, d0, d1, Z, aa, d2, d3, ab, ac, d4, d5, ad, d6, d7, d8 int64
	var d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, ae, el, em, en int64
	var eo, ep, eq, er, es, et, eu, ev, af, ew, ex, ey, ez, ag, eA, eB int64
	var eC, eD, eE, eF, eG, ah, eH, eI, eJ, eK, eL, eM, eN, eO, ai, eP int64
	var eQ, eR, eS, C, eT, eU, eV, eW, aj, ak, eX, eY, eZ, e0, e1, e2 int64
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, o, fh int64
	var s, fi, fj, fk, fl, fm, fn, fo, al, am, fp, fq, fr, fs, an, ft int64
	var fu, ao, ap, fv, fw, aq, ar, D, fx, fy, fz, fA, fB, fC, fD, as int64
	var g, at, au, av, aw, fE, fF, ax, h, ay, az, aA, aB, fG, fH, aC int64
	var i, aD, aE, aF, aG, fI, fJ, fK, fL, fM, fN, E, fO, fP, fQ, fR int64
	var fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, aH, f2, f3, aI, f4, aJ int64
	var f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, aK, gf, gg, gh, gi, F int64
	var G, gj, gk, gl, gm, aL, gn, gp, gq, gr, t, gs, aM, aN, gt, gu int64
	var gv, gw, gx, gy, aO, gz, gA, gB, gC, aP, gD, gE, gF, gG, aQ, gH int64
	var aR, aS, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, aT, gT, gU int64
	var aU, aV, u, gV, gW, aW, gX, gY, v, gZ, g0, g1, g2, aX, g3, g4 int64
	var aY, aZ, w, g5, g6, a0, g7, g8, x, g9, ha, hb, hc, a1, j, a2 int64
	var a3, a4, a5, hd, he, a6, k, a7, a8, a9, ba, hf, hg, bb, l, bc int64
	var bd, be, bf, hh, hi int64
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, hj, hk, hl, hm, hn, ho float64
	var hp, hq, H, hr, hs, ht, bq, hu, hv, hw, hx, hy, hz, I, J, br float64
	var bs, bt, bu, bv, bw, bx, hA, by, bz, hB, hC, bA, bB, bC, bD, hD float64
	var bE, bF, bG, bH, bI, bJ, bK, bL float64
	bM = m.G0
	b = bM - 5184
	m.G0 = b
	if 33030144 <= uint32(b+3120) {
		goto q
	}
	bN = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(bN-(b+3120)) < 131073 {
		goto q
	}
	Fn8678(m, b+3120)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
q:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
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
	p = Fn10114(m, 0, 1)
	a = m.M
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = dz
	Fn10157(m, b+3104, b+2080, 451944, 4029216)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	if 1 < uint64(X+-1) {
		goto F
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	bh = float64(0)
	if base.F64_gt(bg, bh)|base.F64_lt(bg, bh) == 1 {
		goto r
	}
f:
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = d3
	Fn10157(m, b+5168, b+1376, 451008, 4029720)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ab
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = d5
	Fn10157(m, b+5168, b+1360, 451040, 4029792)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = ad
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = d6
	hk = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d8
	Fn10157(m, b+5168, b+1344, 451704, 4029864)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	hl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	ea = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = eb
	Fn10157(m, b+3056, b+1328, 451944, 4029936)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	hm = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ee
	Fn10157(m, b+5168, b+1312, 444824, 4030008)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	hn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eh
	Fn10157(m, b+5168, b+1296, 450984, 4030080)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	ho = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	ej = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ek
	Fn10157(m, b+5168, b+1280, 134080, 4030152)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	if base.B2i32(ae == 0) == 0 {
		goto G
	}
	H = float64(1)
	y = 2
s:
	en = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eo
	Fn10157(m, b+5168, b+1248, 446664, 4030296)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	hr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	eq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = er
	Fn10157(m, b+5168, b+1232, 444368, 4030368)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	hs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	et = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eu
	Fn10157(m, b+5168, b+1216, 450968, 4030440)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	ht = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	N = 2
	Fn9120(m, b+3040, N)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	bq = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	n = e + base.I32_trunc_sat_f64_u(bq)
	cf = 49922
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(cf)
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = 4691518808941133824
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(N)
	O = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	if O != 0 {
		goto H
	}
	cg = Fn10115(m, 452584)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_convert_i32_u(cg)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = af
	ew = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ey
	Fn9394(m, b+5168, b+1200, 2266296, b+1184)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
I:
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	P = 3
	Fn9120(m, b+3024, P)
	a = m.M
	hu = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	f = e + base.I32_trunc_sat_f64_u(hu)
	ci = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ci)
	cj = 514
	*(*uint16)(unsafe.Add(a, uint32(f)+17)) = uint16(cj)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4683385171674660864
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(P)
	Q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	if Q != 0 {
		goto J
	}
	ck = Fn10115(m, 452616)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(ck)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ag
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eC
	Fn9394(m, b+5168, b+1168, 2266368, b+1152)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
K:
	eD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eE
	Fn10157(m, b+3008, b+1136, 447736, 4030512)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	q = Fn10049(m, cn, 72)
	a = m.M
	r = e + q
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q + 16
	R = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = R
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eG
	Fn10109(m, q, R, b+1120)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(q)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ah
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eJ
	Fn9309(m, b+5168, b+1104, b+1088)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	hv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	eK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	eL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eM
	Fn10157(m, b+5168, b+1072, 265600, 4030584)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	hw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	eN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	S = 13
	Fn9120(m, b+2992, S)
	a = m.M
	hx = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	c = e + base.I32_trunc_sat_f64_u(hx)
	hy = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = hy
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = hk
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(eO)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = hl
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(ad)
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = hm
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(d9)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = hn
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ec)
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = ho
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(ef)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = H
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(ei)
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = hr
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(c)+96)) = hs
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(ep)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = ht
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(es)
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = bq
	*(*uint8)(unsafe.Add(a, uint32(c)+89)) = uint8(ev)
	*(*uint8)(unsafe.Add(a, uint32(c)+90)) = uint8(ez)
	*(*uint8)(unsafe.Add(a, uint32(c)+91)) = uint8(eK)
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(eN)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = hv
	*(*float64)(unsafe.Add(a, uint32(c)+128)) = hw
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(S)
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	if T != 0 {
		goto L
	}
	cq = Fn10115(m, 452656)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(cq)
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ai
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eR
	Fn9394(m, b+5168, b+1056, 2266440, b+1040)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
M:
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eS
	C = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	U = e + p
	*(*uint8)(unsafe.Add(a, uint32(U)+16)) = uint8(C)
	hz = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(U)+8)) = hz
	if uint32(base.I32_wrap_i64(C)) < 3 {
		goto N
	}
	Fn10056(m, p)
	a = m.M
N:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eW
	Fn10157(m, b+5168, b+1024, 294368, 4030656)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = ak
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aj
	Fn9166(m, b+5168, b+1008, 294368, b+992, 2266512, 1)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = e0
	Fn10157(m, b+5168, b+976, 447736, 2266584)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = e4
	Fn10157(m, b+5168, b+960, 452776, 4030728)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = e6
	cw = *(*int32)(unsafe.Add(a, uint32(b)+3112))
	if cw == 0 {
		goto O
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fa
	Fn9166(m, b+5168, b+944, 296112, b+928, 4030800, 1)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fg
	Fn10157(m, b+5168, b+912, 449312, 4030872)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = o
	fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = fh
	if o == 0 {
		goto P
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	if o != 7 {
		s = o
		J = I
		goto t
	}
	if base.I32_trunc_sat_f64_u(I) != 0 {
		s = o
		J = I
		goto t
	}
P:
	s = 195
	J = float64(250056)
t:
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = s
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = s
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fk
	Fn9166(m, b+5168, b+896, 449312, b+880, 2266656, 1)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fo
	Fn10157(m, b+5168, b+864, 445600, 4030944)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = am
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = al
	Fn9166(m, b+5168, b+848, 445600, b+832, 2266728, 1)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fs
	Fn10157(m, b+2384, b+816, 444368, 2266800)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if 1 < uint64(an+-1) {
		goto Q
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	bs = float64(0)
	if base.F64_gt(br, bs)|base.F64_lt(br, bs) == 1 {
		goto u
	}
v:
	fK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fN
	Fn10157(m, b+5168, b+688, 451704, 2267088)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = E
	fO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = fO
	if 1 < uint64(E+-1) {
		goto R
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	bw = float64(0)
	if base.F64_gt(bv, bw)|base.F64_lt(bv, bw) != 1 {
		goto g
	}
w:
	fR = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fU
	Fn9166(m, b+5168, b+656, 451704, b+640, 2267160, 1)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
S:
	fV = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fW
	Fn10157(m, b+2352, b+624, 446664, 2267232)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fY
	cX = Fn10129(m, b+608, 452168, 4)
	a = m.M
	if cX == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 2
	fZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aH = f1 & 4294967167
	if aH == 67 {
		goto T
	}
	bx = float64(0)
U:
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = bx
	if aH != 67 {
		goto V
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f3
	Fn9872(m, b+5168, b+592)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = aI
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 4692333547057315840
	aJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aJ
	if aI != aJ {
		goto W
	}
	hA = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	V = base.F64_gt(hA, float64(500000))
X:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(V)
V:
	f9 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gc
	Fn9166(m, b+5168, b+544, 446664, b+528, 2267304, 1)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ge
	Fn10157(m, b+2336, b+512, 446664, 2267376)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	if 1 < uint64(aK+-1) {
		goto Y
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	bz = float64(0)
	if base.F64_gt(by, bz)|base.F64_lt(by, bz) == 1 {
		goto x
	}
d:
	gx = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gy
	Fn10157(m, b+2224, b+368, 446664, 2267448)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if 1 < uint64(aO+-1) {
		goto Z
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	bB = float64(0)
	if base.F64_gt(bA, bB)|base.F64_lt(bA, bB) != 1 {
		goto h
	}
i:
	gF = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gG
	Fn10157(m, b+5168, b+304, 444304, 2267592)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = aQ
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = gH
	if base.I32_wrap_i64(aQ) == 0 {
		goto aa
	}
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = aR
	aS = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aS
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aS
	Fn9166(m, b+5168, b+288, 451736, b+272, 4031376, 1)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = gL
j:
	gM = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if gM != 7 {
		goto ab
	}
	hD = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(hD) == 0 {
		goto ac
	}
ab:
	gN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gO
	Fn10157(m, b+2976, b+256, 451008, 2267664)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	gP = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gQ
	Fn10157(m, b+2960, b+240, 451040, 2267736)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gS
	Fn10157(m, b+2944, b+224, 451704, 2267808)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	if 1 < uint64(aT+-1) {
		goto ad
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	bF = float64(0)
	if base.F64_gt(bE, bF)|base.F64_lt(bE, bF) == 1 {
		goto y
	}
b:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	if 1 < uint64(aX+-1) {
		goto ae
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	bJ = float64(0)
	if base.F64_gt(bI, bJ)|base.F64_lt(bI, bJ) == 1 {
		goto z
	}
c:
	m.G0 = b + 5184
	return
a:
	return
k:
	bb = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bb
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = l
	bc = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bc
	bd = 4691510425164972032
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = bd
	be = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = l
	bf = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = l
	Fn9118(m, b+2848, b+1456, b+1440, b+1424, b+1408)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = hi
	Fn10015(m, b+1392)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	a6 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = a6
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = k
	a7 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = a7
	a8 = 4691513311382994944
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = a8
	a9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = k
	ba = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = k
	Fn9118(m, b+2688, b+1760, b+1744, b+1728, b+1712)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = hg
	Fn10015(m, b+1696)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	a1 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = a1
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = j
	a2 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = a2
	a3 = 4691514685772529664
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = a3
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = j
	a5 = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = j
	Fn9118(m, b+2608, b+1648, b+1632, b+1616, b+1600)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = he
	Fn10015(m, b+1584)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn10017(m, 42, 96824)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	aC = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = aC
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = i
	aD = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aD
	aE = 4691516197601017856
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = aE
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = i
	aG = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = i
	Fn9118(m, b+2528, b+1536, b+1520, b+1504, b+1488)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fJ
	Fn10015(m, b+1472)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	ax = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = ax
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = h
	ay = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = ay
	az = 4691511936993460224
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = az
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = h
	aB = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = h
	Fn9118(m, b+2768, b+1872, b+1856, b+1840, b+1824)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fH
	Fn10015(m, b+1808)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	as = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = as
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = g
	at = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = at
	au = 4691508501019623424
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = au
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = g
	aw = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = g
	Fn9118(m, b+2928, b+2048, b+2032, b+2016, b+2000)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = fF
	Fn10015(m, b+1984)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dC&4294967167 != 67 {
		goto ah
	}
	dD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = dE
	Fn10157(m, b+3088, b+1968, 444824, 4029288)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	if 1 < uint64(Y+-1) {
		goto ai
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	bj = float64(0)
	if base.F64_gt(bi, bj)|base.F64_lt(bi, bj) == 1 {
		goto C
	}
	goto k
F:
	if X == 0 {
		goto f
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = dB
	bQ = Fn10003(m, b+2064)
	a = m.M
	if bQ == 0 {
		goto f
	}
	goto r
C:
	dH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = dI
	Fn10157(m, b+5168, b+1936, 446664, 4029360)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = z
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = dJ
	if 1 < uint64(z+-1) {
		goto aj
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	bl = float64(0)
	if base.F64_gt(bk, bl)|base.F64_lt(bk, bl) == 1 {
		goto D
	}
l:
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = dR
	Fn10157(m, b+5168, b+1792, 444368, 4029504)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = A
	dS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = dS
	if 1 < uint64(A+-1) {
		goto ak
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	bn = float64(0)
	if base.F64_gt(bm, bn)|base.F64_lt(bm, bn) != 1 {
		goto m
	}
	goto A
ai:
	if Y == 0 {
		goto k
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = dG
	bS = Fn10003(m, b+1952)
	a = m.M
	if bS == 0 {
		goto k
	}
	goto C
D:
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dN
	Fn10157(m, b+3072, b+1904, 446664, 4029432)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = dP
	bW = Fn10129(m, b+1888, 452168, 4)
	a = m.M
	if bW == 0 {
		goto ag
	}
	goto l
aj:
	if z == 0 {
		goto l
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dL
	bU = Fn10003(m, b+1920)
	a = m.M
	if bU == 0 {
		goto l
	}
	goto D
m:
	dV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dW
	Fn10157(m, b+5168, b+1680, 447736, 4029576)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = B
	dX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = dX
	if 1 < uint64(B+-1) {
		goto al
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	bp = float64(0)
	if base.F64_gt(bo, bp)|base.F64_lt(bo, bp) != 1 {
		goto n
	}
	goto B
ak:
	if A == 0 {
		goto m
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = dU
	bY = Fn10003(m, b+1776)
	a = m.M
	if bY != 0 {
		goto A
	}
	goto m
n:
	d0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = d1
	Fn10157(m, b+5168, b+1568, 134096, 4029648)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = Z
	Fn8719(m, b+5168, b+1552)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	hj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	if base.F64_eq(hj, float64(0)) != 0 {
		goto af
	}
	goto f
al:
	if B == 0 {
		goto n
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dZ
	b0 = Fn10003(m, b+1664)
	a = m.M
	if b0 != 0 {
		goto B
	}
	goto n
G:
	hp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	K = 0
	L = base.B2i32(ae == 7) & base.B2i32(base.I32_trunc_sat_f64_u(hp) == K)
	if L != K {
		H = base.F64_convert_i32_u(L)
		y = 2
		goto s
	}
	el = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = em
	Fn10157(m, b+5168, b+1264, 134080, 4030224)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))))
	hq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	H = hq
	y = cb
	goto s
H:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(O)
	goto I
J:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(Q)
	goto K
L:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(T)
	goto M
u:
	ao = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ao
	ap = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ap
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ao
	Fn9166(m, b+5168, b+784, 446664, b+768, 2266872, 1)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ar
	Fn10157(m, b+5168, b+752, 451704, 2266944)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = D
	fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = fx
	if 1 < uint64(D+-1) {
		goto am
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) != 1 {
		goto o
	}
E:
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fD
	Fn9166(m, b+5168, b+720, 451704, b+704, 2267016, 1)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto S
Q:
	if an == 0 {
		goto v
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fu
	cD = Fn10003(m, b+800)
	a = m.M
	if cD == 0 {
		goto v
	}
	goto u
o:
	cH = *(*int32)(unsafe.Add(a, _consts[24]))
	cI = Fn10113(m, cH+3424, p)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(cI)
	goto E
am:
	if D == 0 {
		goto o
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fz
	cG = Fn10003(m, b+736)
	a = m.M
	if cG != 0 {
		goto E
	}
	goto o
g:
	cT = *(*int32)(unsafe.Add(a, _consts[24]))
	cU = Fn10113(m, cT+3425, p)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(cU)
	goto w
R:
	if E == 0 {
		goto g
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fQ
	cS = Fn10003(m, b+672)
	a = m.M
	if cS != 0 {
		goto w
	}
	goto g
T:
	bx = float64(1)
	goto U
W:
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f8
	cZ = Fn10149(m, b+576, b+560)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	V = base.B2i32(cZ == 1)
	goto X
x:
	gh = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gh
	gi = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gi
	Fn10157(m, b+5168, b+480, 97312, 4031160)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = F
	Fn10157(m, b+5168, b+464, 268376, 4031232)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gm
	Fn10157(m, b+5168, b+448, 222304, 4031304)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	hB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aL
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = hB
	if aL&4294967167 != 67 {
		goto an
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = gp
ao:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4682408805349195776
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 4691525131132993536
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = 4691524581377179648
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = gs
	hC = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 4691523344426598400
	W = b + 5168
	Fn10143(m, W, 5, b+2240)
	a = m.M
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = aN
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gw
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aM
	Fn9870(m, W, b+416, b+400, b+384)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto d
Y:
	if aK == 0 {
		goto d
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gg
	c3 = Fn10003(m, b+496)
	a = m.M
	if c3 == 0 {
		goto d
	}
	goto x
an:
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gr
	Fn9072(m, b+2320, b+432)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto ao
ac:
	Fn10017(m, 42, 96968)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn10017(m, 42, 96824)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	gB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gC
	Fn10157(m, b+2208, b+336, 445024, 2267520)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	if 1 < uint64(aP+-1) {
		goto ap
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) == 1 {
		goto i
	}
	goto j
Z:
	if aO == 0 {
		goto h
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gA
	da = Fn10003(m, b+352)
	a = m.M
	if da != 0 {
		goto i
	}
	goto h
ap:
	if aP == 0 {
		goto j
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gE
	dc = Fn10003(m, b+320)
	a = m.M
	if dc == 0 {
		goto j
	}
	goto i
y:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = aV
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gW
	Fn9870(m, b+2176, b+192, b+176, b+160)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	if 1 < uint64(aW+-1) {
		goto aq
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	bH = float64(0)
	if base.F64_gt(bG, bH)|base.F64_lt(bG, bH) != 1 {
		goto p
	}
	goto b
ad:
	if aT == 0 {
		goto b
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gU
	di = Fn10003(m, b+208)
	a = m.M
	if di == 0 {
		goto b
	}
	goto y
p:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = v
	gZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	Fn9166(m, b+5168, b+128, 451008, b+112, 2267880, 1)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto b
aq:
	if aW == 0 {
		goto p
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gY
	dk = Fn10003(m, b+144)
	a = m.M
	if dk != 0 {
		goto b
	}
	goto p
z:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = aZ
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g6
	Fn9870(m, b+2128, b+80, b+64, b+48)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	if 1 < uint64(a0+-1) {
		goto ar
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	bL = float64(0)
	if base.F64_gt(bK, bL)|base.F64_lt(bK, bL) != 1 {
		goto e
	}
	goto c
ae:
	if aX == 0 {
		goto c
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g4
	dm = Fn10003(m, b+96)
	a = m.M
	if dm == 0 {
		goto c
	}
	goto z
e:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = x
	g9 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hc
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn9166(m, b+5168, b+16, 451040, b, 2267952, 1)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto c
ar:
	if a0 == 0 {
		goto e
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g8
	do = Fn10003(m, b+32)
	a = m.M
	if do != 0 {
		goto c
	}
	goto e
	goto e
}
func Fn5558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bE, b, bF, bG, u, bH, bI, bJ, bK, bL, bM, bN, bO, l, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, C, i, b4 int32
	var D, b5, b6, b7, n, b8, b9, E, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, cl, cm, cn, d, o, co, F, cp, cq, G, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, H, I, cU, cV, cW, v int32
	var cX, J, e, cY, cZ, K, c0, c1, L, g, c2, c3, N, c4, c5, c6 int32
	var c7, c8, c9, da, db, dc, dd, O, P, de, df, dg, dh, di, dj, Q int32
	var f, dk, R, dl, dm, dn, S, h, p, do, q, w, dp, T, U, V int32
	var dq, dr, r, ds, dt, W, du, dv, j, dw, dx int32
	var c, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, X int64
	var dM, dN, dO, dP, dQ, dR, dS, dT, Y, Z, aa, ab, dU, dV, dW, dX int64
	var dY, dZ, d0, d1, ac, d2, d3, d4, d5, d6, d7, d8, d9, ad, ae, af int64
	var ag, ah, ai, aj, ak, al, am, an, ea, eb, ec, ed, ee, ef, eg, eh int64
	var ei, ej, ek, ao, el, em, en, eo, ep, ap, aq, ar, as, eq, er, at int64
	var au, av, aw, ax, ay, es, et, az, aA, aB, aC, aD, aE, eu, ev, ew int64
	var x, ex, ey, k, aF, aG, aH, aI, aJ, ez, eA, eB, eC, eD, eE, s int64
	var eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, aK, eP, eQ, aL, aM, y int64
	var z, eR, eS, eT, eU, eV, eW, aN, aO, aP, aQ, eX, eY, eZ, e0, e1 int64
	var e2, t, e3, e4, e5, e6, e7, e8, e9, fa, aR, fb, fc, fd, fe, aS int64
	var aT, aU, aV, aW, aX, ff, fg, aY, aZ, a0, a1, fh, fi, fj, fk, a2 int64
	var a3, a4, fl, a5, a6, fm, fn, fo, fp, fq, fr, a7, a8, a9, ba, bb int64
	var bc, fs, ft, bd, be, fu, fv, bf, bg, fw, bh, bi, fx, fy, fz, fA int64
	var fB, fC, fD, bj, fE, fF, fG, fH, fI, bk, fJ, fK, fL, fM, fN, fO int64
	var fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, bl, bm, f0, f1, f2 int64
	var f3, f4, f5, f6, f7, bn, bo, f8, f9, bp, ga, bq, br, gb, gc, gd int64
	var ge, gf, gg, bs, gh, gi, gj, gk, bt, gl, gm, gn, bu, gp, bv, gq int64
	var gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, A, B int64
	var gF, gG, gH, gI, gJ, gK, gL, gM, bw, gN, gO, gP, gQ, gR int64
	var gS, bx, by, gT, gU, gV, gW, bz, bA, bB, bC, gX, gY, gZ, g0, g1 float64
	var g2, g3, g4, bD, g5, g6, g7, g8, g9 float64
	bE = m.G0
	b = bE - 4576
	m.G0 = b
	if 33030144 <= uint32(b+2512) {
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(bF-(b+2512)) < 131073 {
		goto g
	}
	Fn8678(m, b+2512)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
g:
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
	u = Fn10114(m, l1, 1)
	a = m.M
	dy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = dz
	Fn10157(m, b+2496, b+1936, 3152, 6048096)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dB
	Fn10157(m, b+2480, b+1920, 139696, 6048168)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dD
	bJ = Fn10129(m, b+1904, 614936, 14)
	a = m.M
	if bJ == 0 {
		goto d
	}
	dE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = dF
	Fn10157(m, b+2448, b+1888, 3152, 6048240)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dH
	Fn10157(m, b+2432, b+1872, 594632, 6048312)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = dJ
	Fn10157(m, b+2416, b+1856, 139696, 6048384)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dL
	Fn5550(m, b+2464, b, b+1840)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	if X == 0 {
		goto d
	}
	if X != 7 {
		goto o
	}
	gS = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	if base.I32_trunc_sat_f64_u(gS) == 0 {
		goto d
	}
o:
	bO = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dN
	bP = Fn10129(m, b+1824, 135696, 8)
	a = m.M
	if bP == bO {
		goto c
	}
	dO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = dP
	Fn10157(m, b+4560, b+1808, 694432, 6048456)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = dT
	Fn10157(m, b+4560, b+1792, 3152, 6048528)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = Y
	Fn10157(m, b+4560, b+1776, 594632, 6048600)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aa
	Fn10157(m, b+2400, b+1760, 594416, 6048672)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dV
	Fn10157(m, b+2384, b+1744, 183536, 6048744)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dX
	Fn10157(m, b+2368, b+1728, 111736, 6048816)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d1
	Fn9886(m, b+2176, b+1712, b+1696)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	if 1 < uint64(ac+-1) {
		goto p
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	by = float64(0)
	if base.F64_gt(bx, by)|base.F64_lt(bx, by) == 1 {
		goto h
	}
c:
	Fn9120(m, b+4560, 2)
	a = m.M
	ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = ek
	gU = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	n = l + base.I32_trunc_sat_f64_u(gU)
	b8 = 195
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(b8)
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 4691221528484773888
	b9 = 1
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(b9)
	E = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[39])))
	if E != 0 {
		goto q
	}
	ca = Fn10115(m, 887256)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(ca)
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ao
	el = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = en
	Fn9394(m, b+4560, b+1488, 2601384, b+1472)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	j = b + 2448
e:
	gQ = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gR
	m.G0 = b + 4576
	return
a:
	return
r:
	Fn10017(m, 42, 96824)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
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
	eo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ep
	Fn10157(m, b+4560, b+1456, 3152, 6049320)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ap
	Fn10157(m, b+4560, b+1440, 139696, 6049392)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ar
	ce = Fn10129(m, b+1424, 595144, 12)
	a = m.M
	if ce == 0 {
		goto b
	}
	eq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = er
	Fn10157(m, b+4560, b+1408, 3152, 6049464)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = at
	Fn10157(m, b+4560, b+1392, 594632, 6049536)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = av
	Fn10157(m, b+4560, b+1376, 139696, 6049608)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ax
	ci = Fn10129(m, b+1360, 593944, 8)
	a = m.M
	if ci != 0 {
		goto b
	}
	es = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = et
	Fn10157(m, b+4560, b+1344, 3152, 6049680)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = az
	Fn10157(m, b+4560, b+1328, 594632, 6049752)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aB
	Fn10157(m, b+4560, b+1312, 594416, 6049824)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aD
	Fn10157(m, b+2400, b+1296, 183536, 6049896)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ev
	Fn10157(m, b+2384, b+1280, 111736, 6049968)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	o = d + u
	x = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = ew
	gV = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	*(*float64)(unsafe.Add(a, uint32(o)+8)) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = x
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto t
	}
	Fn10056(m, u)
	a = m.M
t:
	ex = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ey
	Fn10157(m, b+4560, b+1264, 677776, 6050040)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = k
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = aF
	if k == 0 {
		goto i
	}
	gW = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	F = base.I32_trunc_sat_f64_u(gW)
	if k != 7 {
		goto u
	}
	if F == 0 {
		goto i
	}
u:
	cp = *(*int32)(unsafe.Add(a, _consts[24]))
	cq = Fn10113(m, cp+7985, u)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(cq)
	G = base.I32_wrap_i64(k)
	if G == 81 {
		goto v
	}
	if G != 72 {
		goto w
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d+F)+12))
	if cr == 0 {
		goto x
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aG
	Fn10157(m, b+2352, b+1104, 296120, 6050112)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aI
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eC
	Fn9870(m, b+4560, b+1088, b+1072, b+1056)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = eE
y:
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = eM
j:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	if 1 < uint64(aR+-1) {
		goto z
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	bC = float64(0)
	if base.F64_gt(bB, bC)|base.F64_lt(bB, bC) == 1 {
		goto k
	}
b:
	gz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gA
	S = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	g7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	gB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gB == 7 {
		goto A
	}
	p = S
B:
	if p == 0 {
		q = S
		goto C
	}
	do = int32(*(*uint16)(unsafe.Add(a, uint32(h+p)+6)))
	q = do
C:
	if q == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(h+q<<2&28)+uint32(_consts[40])))
	if int32(uint32(w)>>16) != q {
		goto l
	}
	dp = *(*int32)(unsafe.Add(a, uint32(h+p)+12))
	T = h + dp
	U = w & 65535
	V = U << 3
	gC = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = gC
	g8 = *(*float64)(unsafe.Add(a, uint32(T+V+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g8
D:
	A = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	gF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gK
	Fn9876(m, b+4560, b+80, b+64, b+48, b+32)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	Fn9120(m, b+4560, 2)
	a = m.M
	gL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gM
	g9 = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	r = h + base.I32_trunc_sat_f64_u(g9)
	ds = 195
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(ds)
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = 4695741345908654080
	dt = 1
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(dt)
	W = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41])))
	if W != 0 {
		goto E
	}
	du = Fn10115(m, 887504)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(du)
	bw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bw
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b))) = gP
	Fn9394(m, b+4560, b+16, 2601672, b)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	j = b + 2496
	goto e
h:
	d4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = d5
	Fn10157(m, b+4560, b+1664, 694432, 6048888)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = d9
	Fn10157(m, b+4560, b+1648, 3152, 6048960)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ad
	Fn10157(m, b+4560, b+1632, 594632, 6049032)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = af
	Fn10157(m, b+4560, b+1616, 594416, 6049104)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ah
	Fn10157(m, b+4560, b+1600, 183536, 6049176)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aj
	Fn10157(m, b+4560, b+1584, 111736, 6049248)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = al
	C = 2
	Fn9120(m, b+2336, C)
	a = m.M
	gT = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	i = l + base.I32_trunc_sat_f64_u(gT)
	b4 = 1987
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(b4)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4693374784568819712
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(C)
	D = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[42])))
	if D != 0 {
		goto F
	}
	b5 = Fn10115(m, 887224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(b5)
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = an
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ec
	Fn9394(m, b+4560, b+1568, 2601312, b+1552)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
G:
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ei
	Fn9901(m, b+4560, b+1536, b+1520, b+1504)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto c
p:
	if ac == 0 {
		goto c
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = d3
	bX = Fn10003(m, b+1680)
	a = m.M
	if bX == 0 {
		goto c
	}
	goto h
F:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(D)
	goto G
q:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(E)
	j = b + 2448
	goto e
m:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = fa
	goto j
f:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = t
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = t
	Fn9626(m, b+4560, b+1152, b+1136, b+1120)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = e8
	goto m
i:
	Fn10017(m, 42, 97192)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aN
	Fn10157(m, b+2288, b+992, 296120, 6322056)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aP
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = e0
	Fn9870(m, b+4560, b+976, b+960, b+944)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = e2
	goto j
v:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eO
	Fn8778(m, b+2112, b+1248)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	if 1 < uint64(aK+-1) {
		goto H
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	bA = float64(0)
	if base.F64_gt(bz, bA)|base.F64_lt(bz, bA) == 1 {
		goto n
	}
	goto f
x:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = s
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = s
	Fn8725(m, b+4560, b+1040, b+1024, b+1008)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = eK
	goto y
n:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aL
	Fn10157(m, b+4560, b+1216, 296120, 6050184)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = y
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eU
	Fn9870(m, b+4560, b+1200, b+1184, b+1168)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = eW
	goto m
H:
	if aK == 0 {
		goto f
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eQ
	cv = Fn10003(m, b+1232)
	a = m.M
	if cv == 0 {
		goto f
	}
	goto n
k:
	fd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fe
	Fn10157(m, b+4560, b+912, 3152, 6050256)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aS
	Fn10157(m, b+4560, b+896, 594632, 6050328)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aU
	Fn10157(m, b+4560, b+880, 139696, 6050400)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aW
	cG = Fn10129(m, b+864, 595008, 3)
	a = m.M
	if cG != 0 {
		goto I
	}
	ff = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fg
	Fn10157(m, b+4560, b+848, 3152, 6050472)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aY
	Fn10157(m, b+4560, b+832, 594632, 6050544)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a0
	Fn10157(m, b+2368, b+816, 139696, 6050616)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fi
	cK = Fn10129(m, b+800, 594888, 5)
	a = m.M
	if cK == 0 {
		goto J
	}
I:
	fj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fk
	Fn10157(m, b+4560, b+784, 3152, 6050688)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a2
	Fn10157(m, b+4560, b+768, 594632, 6050760)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = a4
	fl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fl
	if base.I32_wrap_i64(a4) == 0 {
		goto s
	}
	a5 = 4693349152203997184
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = a5
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = a6
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a6
	Fn9166(m, b+4560, b+752, 139696, b+736, 6050832, 1)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = fp
	goto b
z:
	if aR == 0 {
		goto b
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fc
	cC = Fn10003(m, b+928)
	a = m.M
	if cC == 0 {
		goto b
	}
	goto k
J:
	fq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fr
	Fn10157(m, b+4560, b+720, 3152, 6050904)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a7
	Fn10157(m, b+4560, b+704, 594632, 6050976)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a9
	Fn10157(m, b+4560, b+688, 139696, 6051048)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bb
	cR = Fn10129(m, b+672, 135696, 8)
	a = m.M
	if cR == 0 {
		goto K
	}
	fs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ft
	Fn10157(m, b+4560, b+656, 694432, 6051120)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bd
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fv
	Fn9900(m, b+2304, b+640, b+624)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if bf == 0 {
		goto b
	}
	if bf != 7 {
		goto L
	}
	gX = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	if base.I32_trunc_sat_f64_u(gX) == 0 {
		goto b
	}
L:
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(H)
	I = d + H
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(I)+1120)))
	gY = *(*float64)(unsafe.Add(a, uint32(I)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = gY
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bg
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fw
	Fn10157(m, b+4560, b+608, 487464, 6051192)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bh
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fy
	Fn10157(m, b+2256, b+592, 139696, 6051264)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fA
	cW = Fn10129(m, b+576, 596928, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_s(cW)
	v = Fn10106(m, 0, 2)
	a = m.M
	fB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fC
	Fn10157(m, b+4560, b+560, 128032, 6051336)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	gZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	fD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	J = 3
	Fn9120(m, b+2224, J)
	a = m.M
	g0 = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	e = d + base.I32_trunc_sat_f64_u(g0)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(fD)
	cY = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(cY)
	cZ = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(cZ)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = gZ
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(J)
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	if K != 0 {
		goto M
	}
	c0 = Fn10115(m, 887336)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(c0)
	bj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bj
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fG
	Fn9394(m, b+4560, b+544, 2601456, b+528)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
N:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fI
	Fn10112(m, v, 0, b+512)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+v))) = 1
	L = 3
	Fn9120(m, b+2208, L)
	a = m.M
	g1 = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	g = d + base.I32_trunc_sat_f64_u(g1)
	c2 = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(c2)
	c3 = 18439
	*(*uint16)(unsafe.Add(a, uint32(g)+17)) = uint16(c3)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4695868889257476096
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = base.F64_convert_i32_u(v)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(L)
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	if N != 0 {
		goto O
	}
	c4 = Fn10115(m, 887376)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_u(c4)
	bk = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bk
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fL
	Fn9394(m, b+4560, b+496, 2601528, b+480)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
P:
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fT
	Fn9876(m, b+4560, b+464, b+448, b+432, b+416)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fX
	Fn10157(m, b+2336, b+400, 3152, 6051408)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fZ
	Fn10157(m, b+4560, b+384, 594632, 6051480)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bl
	Fn10157(m, b+2272, b+368, 594416, 6051552)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(b)+2360))
	if da == 0 {
		goto r
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f3
	Fn9166(m, b+4560, b+352, 887112, b+336, 6051624, 1)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f7
	Fn10157(m, b+4560, b+320, 694432, 6051696)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bn
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f9
	Fn9905(m, b+4560, b+304, b+288)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto b
K:
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(O)
	P = d + O
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(P)+1120)))
	g2 = *(*float64)(unsafe.Add(a, uint32(P)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bp
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ga
	Fn10157(m, b+4560, b+272, 592584, 6051768)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bq
	gb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gc
	Fn10157(m, b+2256, b+256, 3152, 6051840)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ge
	Fn10157(m, b+2240, b+240, 594632, 6051912)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gg
	Fn10157(m, b+4560, b+224, 139696, 6051984)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	g3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bs
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g3
	if bs&4294967167 != 67 {
		goto Q
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gi
R:
	bt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = 4662254757212061696
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gl
	g4 = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = 4687710100662517760
	Fn10143(m, b+2224, 3, b+1984)
	a = m.M
	gm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gn
	Fn10157(m, b+4560, b+192, 128032, 6052056)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bu
	bD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = bD
	Q = 3
	Fn9120(m, b+2192, Q)
	a = m.M
	g5 = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	f = d + base.I32_trunc_sat_f64_u(g5)
	dk = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(dk)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4695870057488580608
	g6 = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = g6
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(gp)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(bu)
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = bD
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(Q)
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	if R != 0 {
		goto S
	}
	dl = Fn10115(m, 887464)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(dl)
	bv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bv
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gs
	Fn9394(m, b+4560, b+176, 2601600, b+160)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
T:
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gy
	Fn9870(m, b+4560, b+144, b+128, b+112)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto b
M:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(K)
	goto N
O:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(N)
	goto P
Q:
	gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gk
	Fn9072(m, b+2032, b+208)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto R
S:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(R)
	goto T
A:
	p = base.I32_trunc_sat_f64_u(g7)
	goto B
l:
	gD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gE
	Fn9162(m, b+4560, b+96, 872064, 6052128)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto D
E:
	*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(W)
	j = b + 2496
	goto e
}
func Fn5581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cX, b, cY, cZ, aK, c, q, c0, r, X, c1, aL, aM, aN, c2, c3 int32
	var aO, s, c4, t, Y, c5, aP, aQ, aR, c6, c7, aS, u, c8, v, Z int32
	var c9, aT, aU, aV, da, db, dc, aW, w, dd, x, aa, de, aX, aY, aZ int32
	var df, a0, a1, y, dg, z, ab, dh, a2, a3, a4, di, dj, ac, dk, dl int32
	var dm, dn, do, dp, a5, h, dq, g, dr, a6, ad, a7, ds, dt, du, a8 int32
	var A, dv, B, ae, dw, a9, ba, bb, dx, dy, dz, dA, dB, dC, bc, l int32
	var i, dD, dE, dF, C, af, dG, bd, be, bf, dH, dI, dJ, dK, bg, dL int32
	var dM, dN, dO, dP, dQ, dR, dS, D, ag, dT, bh, bi, bj, dU, dV, E int32
	var ah, dW, bk, bl, bm, dX, dY, dZ, bn, d0, d1, d2, d3, d4, d5, bo int32
	var F, d6, G, ai, d7, bp, bq, br, d8, d9, bs, H, ea, I, aj, eb int32
	var bt, bu, bv, ec, ed, bw, J, ee, K, ak, ef, bx, by, bz, eg, eh int32
	var ei, bA, L, ej, N, al, ek, bB, bC, bD, el, em, bE, O, en, P int32
	var am, eo, bF, bG, bH, ep, eq, bI, bJ, Q, er, R, an, es, bK, bL int32
	var bM, et, eu, ev, n, S, ew, f, bN, ex, ey, ez, eA, eB, eC, eD int32
	var bO, e, eE, bP, eF, eG, bQ, T, eH, U, ao, eI, bR, bS, bT, eJ int32
	var eK, eL, bU, bV, bW, bX, V, eM, W, ap, eN, bY, bZ, b0, eO, eP int32
	var eQ int32
	var d, eR, eS, eT, eU, b1, b2, eV, eW, eX, eY, eZ, e0, aq, e1, e2 int64
	var e3, e4, e5, e6, e7, b3, b4, e8, e9, fa, fb, fc, ar, fd, fe, ff int64
	var fg, o, b5, fh, fi, fj, fk, b6, fl, b7, fm, fn, b8, b9, fo, fp int64
	var fq, fr, fs, ft, fu, fv, fw, fx, fy, ca, fz, fA, cb, fB, fC, fD int64
	var fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT int64
	var fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9 int64
	var cc, cd, ce, cf, cg, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk int64
	var ch, gl, gm, gn, gp, gq, ci, cj, ck, cl, as, cm, gr, gs, cn, co int64
	var gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, at int64
	var gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, cp, cq, gV int64
	var gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, au, g8, g9, ha int64
	var cr, hb, hc, hd, he, cs, ct, cu, cv, hf, hg, hh, hi, hj, hk, hl int64
	var hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB int64
	var hC, hD, hE, hF, hG, av, aw, hH, hI, hJ, hK, hL, hM, hN, hO, hP int64
	var hQ, hR, hS, ax, ay, hT, hU, hV, hW, hX, hY, hZ, h0, h1, cw, cx int64
	var h2, h3, h4, h5, h6, h7, cy, h8, h9, ia, ib, cz, ic, id, ie, ig int64
	var ih, ii, ij, ik, cA, cB, cC, il, az, cD, cE, cF, im, aA, cG, cH int64
	var in, io, ip, iq, ir, is, cI, it, iu, iv, iw, ix, iy, iz, aB, iA int64
	var cJ, cK, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, aC, aD int64
	var iN, iO, iP, iQ, iR, iS int64
	var iT, iU, iV, iW, aE, cL, iX, iY, iZ, cM, j, i0, i1, i2, i3, i4 float64
	var i5, i6, aF, i7, i8, i9, ja, jb, jc, cN, cO, jd, je, jf, jg, aG float64
	var jh, ji, jj, aH, jk, jl, jm, cP, cQ, jn, jo, jp, jq, jr, js, jt float64
	var ju, jv, jw, jx, jy, jz, p, jA, cR, cS, jB, jC, jD, jE, jF, jG float64
	var jH, jI, k, cT, aI, cU, cV, aJ, cW, jJ, jK float64
	cX = m.G0
	b = cX - 3888
	m.G0 = b
	if 33030144 <= uint32(b+1824) {
		goto h
	}
	cY = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(cY-(b+1824)) < 131073 {
		goto h
	}
	Fn8678(m, b+1824)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
h:
	d = 0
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
	aK = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	iT = *(*float64)(unsafe.Add(a, uint32(l2)))
	eR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eR == 7 {
		goto R
	}
	q = aK
S:
	if q == 0 {
		r = aK
		goto T
	}
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = c0
T:
	if r == 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[46])))
	if int32(uint32(X)>>16) != r {
		goto i
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	aL = c + c1
	aM = X & 65535
	aN = aM << 3
	eS = int64(*(*uint8)(unsafe.Add(a, uint32(aL+aM+aN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = eS
	iU = *(*float64)(unsafe.Add(a, uint32(aL+aN+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = iU
U:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = b1
	Fn10157(m, b+1776, b+1360, 125312, 3018408)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = eW
	aO = 0
	iV = *(*float64)(unsafe.Add(a, uint32(l2)))
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eX == 7 {
		goto V
	}
	s = aO
W:
	if s == 0 {
		t = aO
		goto X
	}
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = c4
X:
	if t == 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[47])))
	if int32(uint32(Y)>>16) != t {
		goto j
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aP = c + c5
	aQ = Y & 65535
	aR = aQ << 3
	eY = int64(*(*uint8)(unsafe.Add(a, uint32(aP+aQ+aR&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = eY
	iW = *(*float64)(unsafe.Add(a, uint32(aP+aR+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = iW
Y:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aq
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = e1
	if 1 < uint64(aq+-1) {
		goto Z
	}
	aE = float64(0)
	cL = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	if base.F64_gt(cL, aE)|base.F64_lt(cL, aE) != 1 {
		goto e
	}
	cM = aE
aa:
	j = cM
	ar = 0
ab:
	aW = 0
	i0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	fd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fd == 7 {
		goto ac
	}
	w = aW
ad:
	if w == 0 {
		x = aW
		goto ae
	}
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = dd
ae:
	if x == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[48])))
	if int32(uint32(aa)>>16) != x {
		goto k
	}
	de = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aX = c + de
	aY = aa & 65535
	aZ = aY << 3
	fe = int64(*(*uint8)(unsafe.Add(a, uint32(aX+aY+aZ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = fe
	i1 = *(*float64)(unsafe.Add(a, uint32(aX+aZ+aa&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = i1
af:
	o = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = o
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = o
	if o == 0 {
		goto l
	}
	i2 = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	a0 = base.I32_trunc_sat_f64_u(i2)
	if o != 7 {
		goto ag
	}
	if a0 == 0 {
		goto l
	}
ag:
	a1 = 0
	i3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	fh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fh == 7 {
		goto ah
	}
	y = a1
ai:
	if y == 0 {
		z = a1
		goto aj
	}
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = dg
aj:
	if z == 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[49])))
	if int32(uint32(ab)>>16) != z {
		goto m
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	a2 = c + dh
	a3 = ab & 65535
	a4 = a3 << 3
	fi = int64(*(*uint8)(unsafe.Add(a, uint32(a2+a3+a4&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = fi
	i4 = *(*float64)(unsafe.Add(a, uint32(a2+a4+ab&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = i4
ak:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = b6
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fl
	if base.I32_wrap_i64(b6) == 0 {
		goto al
	}
	b7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = b7
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fn
	b8 = 4683347788279316480
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = b7
	Fn8916(m, b+1712, b+1216, b+1200, 1558171334, 3018840)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	ac = base.I32_wrap_i64(b9)
	if ac == 58 {
		goto n
	}
	if ac == 195 {
		goto n
	}
	if ac != 67 {
		goto am
	}
n:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fr
	Fn9281(m, b+1696, b+1184, b+1168)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
o:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+1704))
	if dm != 58 {
		goto an
	}
	ca = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ca
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fA
	cb = 4683347788279316480
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ca
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fC
	Fn9241(m, b+1680, b+1088, b+1072, 1558171334, b+1056, 1)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
ao:
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fK
	dp = *(*int32)(unsafe.Add(a, uint32(b)+1688))
	if dp == 58 {
		goto ap
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = fM
aq:
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fW
	if base.I32_wrap_i64(o) != 195 {
		goto c
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	if fX != 1 {
		goto c
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	if base.F64_ge(aF, float64(0)) == 0 {
		goto c
	}
	a7 = c + a0
	ds = *(*int32)(unsafe.Add(a, uint32(a7)))
	if base.F64_lt(aF, base.F64_convert_i32_s(ds)) == 0 {
		goto c
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(a7+base.I32_trunc_sat_f64_u(aF))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(dt)
ar:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = f5
	a8 = 0
	i7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f6 == 7 {
		goto as
	}
	A = a8
at:
	if A == 0 {
		B = a8
		goto au
	}
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = dv
au:
	if B == 0 {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[50])))
	if int32(uint32(ae)>>16) != B {
		goto p
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	a9 = c + dw
	ba = ae & 65535
	bb = ba << 3
	f7 = int64(*(*uint8)(unsafe.Add(a, uint32(a9+ba+bb&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = f7
	i8 = *(*float64)(unsafe.Add(a, uint32(a9+bb+ae&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = i8
av:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cc
	Fn10157(m, b+3872, b+976, 125312, 3019056)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ce
	cg = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if cg != 72 {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = 1
	i9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dz = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(i9))))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_u(dz)
ax:
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	if gc != 1 {
		goto q
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	if gd != 1 {
		goto q
	}
	ja = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	jb = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	if base.F64_lt(ja, jb) != 0 {
		goto r
	}
b:
	bo = 0
	jl = *(*float64)(unsafe.Add(a, uint32(l2)))
	g4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if g4 == 7 {
		goto ay
	}
	F = bo
az:
	if F == 0 {
		G = bo
		goto aA
	}
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = d6
aA:
	if G == 0 {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[51])))
	if int32(uint32(ai)>>16) != G {
		goto s
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	bp = c + d7
	bq = ai & 65535
	br = bq << 3
	g5 = int64(*(*uint8)(unsafe.Add(a, uint32(bp+bq+br&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = g5
	jm = *(*float64)(unsafe.Add(a, uint32(bp+br+ai&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = jm
aB:
	au = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = au
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = g8
	if 1 < uint64(au+-1) {
		goto aC
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	cQ = float64(0)
	if base.F64_gt(cP, cQ)|base.F64_lt(cP, cQ) == 1 {
		goto t
	}
u:
	bs = 0
	jn = *(*float64)(unsafe.Add(a, uint32(l2)))
	hb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hb == 7 {
		goto aD
	}
	H = bs
aE:
	if H == 0 {
		I = bs
		goto aF
	}
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = ea
aF:
	if I == 0 {
		goto v
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[52])))
	if int32(uint32(aj)>>16) != I {
		goto v
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	bt = c + eb
	bu = aj & 65535
	bv = bu << 3
	hc = int64(*(*uint8)(unsafe.Add(a, uint32(bt+bu+bv&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = hc
	jo = *(*float64)(unsafe.Add(a, uint32(bt+bv+aj&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = jo
aG:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cs
	Fn10157(m, b+3872, b+656, 125312, 3019704)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cu
	bw = 0
	jp = *(*float64)(unsafe.Add(a, uint32(l2)))
	hf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hf == 7 {
		goto aH
	}
	J = bw
aI:
	if J == 0 {
		K = bw
		goto aJ
	}
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = ee
aJ:
	if K == 0 {
		goto w
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[53])))
	if int32(uint32(ak)>>16) != K {
		goto w
	}
	ef = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	bx = c + ef
	by = ak & 65535
	bz = by << 3
	hg = int64(*(*uint8)(unsafe.Add(a, uint32(bx+by+bz&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = hg
	jq = *(*float64)(unsafe.Add(a, uint32(bx+bz+ak&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = jq
aK:
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if hl != 1 {
		goto x
	}
	hm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hm != 1 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 1
	jr = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	js = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_add(jr, js)
aL:
	ht = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hy
	Fn9874(m, b+1552, b+592, b+576, b+560)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = hC
	bA = 0
	jt = *(*float64)(unsafe.Add(a, uint32(l2)))
	hD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hD == 7 {
		goto aM
	}
	L = bA
aN:
	if L == 0 {
		N = bA
		goto aO
	}
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(c+L)+6)))
	N = ej
aO:
	if N == 0 {
		goto y
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+N<<2&28)+uint32(_consts[54])))
	if int32(uint32(al)>>16) != N {
		goto y
	}
	ek = *(*int32)(unsafe.Add(a, uint32(c+L)+12))
	bB = c + ek
	bC = al & 65535
	bD = bC << 3
	hE = int64(*(*uint8)(unsafe.Add(a, uint32(bB+bC+bD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = hE
	ju = *(*float64)(unsafe.Add(a, uint32(bB+bD+al&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = ju
aP:
	av = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = av
	hH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hK
	Fn9870(m, b+3872, b+528, b+512, b+496)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = hO
	bE = 0
	jv = *(*float64)(unsafe.Add(a, uint32(l2)))
	hP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hP == 7 {
		goto aQ
	}
	O = bE
aR:
	if O == 0 {
		P = bE
		goto aS
	}
	en = int32(*(*uint16)(unsafe.Add(a, uint32(c+O)+6)))
	P = en
aS:
	if P == 0 {
		goto z
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+P<<2&28)+uint32(_consts[55])))
	if int32(uint32(am)>>16) != P {
		goto z
	}
	eo = *(*int32)(unsafe.Add(a, uint32(c+O)+12))
	bF = c + eo
	bG = am & 65535
	bH = bG << 3
	hQ = int64(*(*uint8)(unsafe.Add(a, uint32(bF+bG+bH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = hQ
	jw = *(*float64)(unsafe.Add(a, uint32(bF+bH+am&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = jw
aT:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ax
	hT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hW
	Fn9870(m, b+1648, b+464, b+448, b+432)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(l1)
	bI = c + l1
	hX = int64(*(*uint8)(unsafe.Add(a, uint32(bI)+608)))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = hX
	jx = *(*float64)(unsafe.Add(a, uint32(bI)+600))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = jx
	bJ = 0
	jy = *(*float64)(unsafe.Add(a, uint32(l2)))
	hY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hY == 7 {
		goto aU
	}
	Q = bJ
aV:
	if Q == 0 {
		R = bJ
		goto aW
	}
	er = int32(*(*uint16)(unsafe.Add(a, uint32(c+Q)+6)))
	R = er
aW:
	if R == 0 {
		goto A
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+R<<2&28)+uint32(_consts[56])))
	if int32(uint32(an)>>16) != R {
		goto A
	}
	es = *(*int32)(unsafe.Add(a, uint32(c+Q)+12))
	bK = c + es
	bL = an & 65535
	bM = bL << 3
	hZ = int64(*(*uint8)(unsafe.Add(a, uint32(bK+bL+bM&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = hZ
	jz = *(*float64)(unsafe.Add(a, uint32(bK+bM+an&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = jz
aX:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cw
	Fn10157(m, b+1584, b+400, 263688, 3020064)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h5
	Fn9881(m, b+3872, b+384, b+368)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h7
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	p = *(*float64)(unsafe.Add(a, uint32(b)+3872))
	n = b + 1440
	S = b + 352
	ew = m.G0
	f = ew - 48
	m.G0 = f
	bN = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if bN == 6 {
		goto aY
	}
	if bN != 33 {
		goto aZ
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(S)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = h9
	Fn8721(m, f+32, f+16)
	a = m.M
	ia = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = ib
	Fn8779(m, n, f)
	a = m.M
B:
	m.G0 = f + 48
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	if 1 < uint64(cz+-1) {
		goto a0
	}
	cR = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	cS = float64(0)
	if base.F64_gt(cR, cS)|base.F64_lt(cR, cS) == 1 {
		goto C
	}
D:
	Fn10017(m, 42, 243456)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
R:
	q = base.I32_trunc_sat_f64_u(iT)
	goto S
i:
	eT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = eU
	Fn9162(m, b+3872, b+1376, 245536, 3018336)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto U
V:
	s = base.I32_trunc_sat_f64_u(iV)
	goto W
j:
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = e0
	Fn9162(m, b+3872, b+1344, 264104, 3018480)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto Y
e:
	aS = 0
	iX = *(*float64)(unsafe.Add(a, uint32(l2)))
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e4 == 7 {
		goto a1
	}
	u = aS
a2:
	if u == 0 {
		v = aS
		goto a3
	}
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = c8
a3:
	if v == 0 {
		goto E
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[57])))
	if int32(uint32(Z)>>16) != v {
		goto E
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aT = c + c9
	aU = Z & 65535
	aV = aU << 3
	e5 = int64(*(*uint8)(unsafe.Add(a, uint32(aT+aU+aV&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = e5
	iY = *(*float64)(unsafe.Add(a, uint32(aT+aV+Z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = iY
a4:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = b3
	Fn10157(m, b+1760, b+1296, 263688, 3018624)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fb
	Fn9881(m, b+3872, b+1280, b+1264)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	iZ = *(*float64)(unsafe.Add(a, uint32(b)+3872))
	j = iZ
	ar = fc
	goto ab
Z:
	if aq == 0 {
		goto e
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = e3
	c7 = Fn10003(m, b+1328)
	a = m.M
	if c7 == 0 {
		goto e
	}
	cM = float64(0)
	goto aa
a1:
	u = base.I32_trunc_sat_f64_u(iX)
	goto a2
E:
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = e7
	Fn9162(m, b+3872, b+1312, 245536, 3018552)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto a4
ac:
	w = base.I32_trunc_sat_f64_u(i0)
	goto ad
k:
	ff = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fg
	Fn9162(m, b+3872, b+1248, 45304, 3018696)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto af
a5:
	Fn10017(m, 42, 96824)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn10017(m, 42, 96824)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn10017(m, 42, 97192)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	y = base.I32_trunc_sat_f64_u(i3)
	goto ai
m:
	fj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fk
	Fn9162(m, b+3872, b+1232, 245536, 3018768)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto ak
am:
	if b9 != 1 {
		goto a6
	}
	fs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fs == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 1
		i5 = *(*float64)(unsafe.Add(a, uint32(b)+1712))
		i6 = *(*float64)(unsafe.Add(a, uint32(l3)))
		*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_add(i5, i6)
		goto o
	}
a6:
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fw
	Fn9558(m, b+3872, b+1152, b+1136)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fy
	goto o
an:
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fG
	Fn9166(m, b+3872, b+1120, 125312, b+1104, 3018912, 1)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fI
	goto ao
ap:
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fO
	a5 = b + 3872
	h = b + 1040
	dq = m.G0
	g = dq - 32
	m.G0 = g
	dr = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dr != 58 {
		ad = h
		goto a7
	}
	fP = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(g))) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = fS
	a6 = g + 16
	Fn10127(m, a6, g)
	a = m.M
	ad = a6
a7:
	fT = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(a5)+8)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(a5))) = fU
	m.G0 = g + 32
	goto aq
c:
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = f1
	Fn9869(m, b+3872, b+1024, b+1008)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = f3
	goto ar
as:
	A = base.I32_trunc_sat_f64_u(i7)
	goto at
p:
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = f9
	Fn9162(m, b+3872, b+992, 245536, 3018984)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto av
aw:
	ga = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gb
	Fn9872(m, b+1728, b+960)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto ax
r:
	jc = *(*float64)(unsafe.Add(a, uint32(l2)))
	bc = base.I32_trunc_sat_f64_u(jc)
	gi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gi == 7 {
		goto a8
	}
	l = 0
a9:
	i = c + l
ba:
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gk
	Fn5579(m, b+3872, b+912)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	if 1 < uint64(ch+-1) {
		goto bb
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+3872))
	cO = float64(0)
	if base.F64_gt(cN, cO)|base.F64_lt(cN, cO) == 1 {
		goto b
	}
F:
	if l != 0 {
		goto bc
	}
	C = 0
bd:
	if C == 0 {
		goto G
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+3019128+C<<2&28)))
	if int32(uint32(af)>>16) != C {
		goto G
	}
	dG = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bd = c + dG
	be = af & 65535
	bf = be << 3
	gn = int64(*(*uint8)(unsafe.Add(a, uint32(bd+be+bf&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = gn
	jd = *(*float64)(unsafe.Add(a, uint32(bd+bf+af&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = jd
be:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ci
	Fn10157(m, b+3872, b+864, 125312, 3019200)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ck
	Fn9067(m, b+3872, b+848)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = as
	cm = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cm
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = as
	if base.I32_wrap_i64(as) != 4 {
		goto bf
	}
	cn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cn
	co = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cn
	Fn9085(m, b+1632, b+832)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	bg = base.B2i32(gt == 1)
bg:
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if gu != 1 {
		goto H
	}
	if bg == 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 1
	je = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	jf = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_add(je, jf)
bh:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+1672))
	if dM == 0 {
		goto a5
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gC
	Fn9166(m, b+1600, b+784, 125312, b+768, 3019272, 1)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = gE
	if cg != 72 {
		goto bi
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c+bc)))
	at = 1
	aG = base.F64_convert_i32_u(dO)
bj:
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = at
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = aG
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if gI != 1 {
		goto I
	}
	if at != 1 {
		goto I
	}
	jh = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	if base.F64_lt(jh, aG) == 0 {
		goto b
	}
bk:
	if l != 0 {
		goto bl
	}
	D = 0
bm:
	if D == 0 {
		goto J
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+3019344+D<<2&28)))
	if int32(uint32(ag)>>16) != D {
		goto J
	}
	dT = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bh = c + dT
	bi = ag & 65535
	bj = bi << 3
	gN = int64(*(*uint8)(unsafe.Add(a, uint32(bh+bi+bj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = gN
	ji = *(*float64)(unsafe.Add(a, uint32(bh+bj+ag&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = ji
bn:
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gR
	if l != 0 {
		goto bo
	}
	E = 0
bp:
	if E == 0 {
		goto K
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+3019416+E<<2&28)))
	if int32(uint32(ah)>>16) != E {
		goto K
	}
	dW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bk = c + dW
	bl = ah & 65535
	bm = bl << 3
	gS = int64(*(*uint8)(unsafe.Add(a, uint32(bk+bl+bm&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = gS
	jj = *(*float64)(unsafe.Add(a, uint32(bk+bm+ah&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = jj
bq:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cp
	Fn10157(m, b+3872, b+32, 125312, 3019488)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gW
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+1720))
	if dZ != 195 {
		goto d
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if gX != 1 {
		goto d
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	if base.F64_ge(aH, float64(0)) == 0 {
		goto d
	}
	jk = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	bn = c + base.I32_trunc_sat_f64_u(jk)
	d0 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if base.F64_lt(aH, base.F64_convert_i32_s(d0)) == 0 {
		goto d
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(bn+base.I32_trunc_sat_f64_u(aH))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(d1)
br:
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = g3
	goto ba
q:
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gh
	dB = Fn10149(m, b+944, b+928)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if dB != -1 {
		goto b
	}
	goto r
a8:
	l = bc
	goto a9
bb:
	if ch == 0 {
		goto F
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gm
	dE = Fn10003(m, b+896)
	a = m.M
	if dE != 0 {
		goto b
	}
	goto F
bc:
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	C = dF
	goto bd
G:
	gp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gq
	Fn9162(m, b+3872, b+880, 245536, 3019128)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto be
bf:
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = 4607182418800017408
	bg = 1
	goto bg
H:
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gy
	Fn9558(m, b+1616, b+816, b+800)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto bh
bi:
	gF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gG
	Fn9872(m, b+3872, b+752)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	jg = *(*float64)(unsafe.Add(a, uint32(b)+3872))
	at = gH
	aG = jg
	goto bj
I:
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gM
	dQ = Fn10149(m, b+736, b+720)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if dQ != -1 {
		goto b
	}
	goto bk
bl:
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	D = dS
	goto bm
J:
	gO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gP
	Fn9162(m, b+3872, b+64, 45304, 3019344)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto bn
bo:
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	E = dV
	goto bp
K:
	gT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gU
	Fn9162(m, b+3872, b+48, 245536, 3019416)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto bq
d:
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b))) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g1
	Fn9869(m, b+1664, b+16, b)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto br
ay:
	F = base.I32_trunc_sat_f64_u(jl)
	goto az
s:
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = g7
	Fn9162(m, b+3872, b+704, 264104, 3019560)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto aB
L:
	m.G0 = b + 3888
	return
t:
	cr = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cr
	*(*int64)(unsafe.Add(a, uint32(l0))) = cr
	goto L
aC:
	if au == 0 {
		goto u
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ha
	d9 = Fn10003(m, b+688)
	a = m.M
	if d9 == 0 {
		goto u
	}
	goto t
aD:
	H = base.I32_trunc_sat_f64_u(jn)
	goto aE
v:
	hd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = he
	Fn9162(m, b+3872, b+672, 245536, 3019632)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto aG
aH:
	J = base.I32_trunc_sat_f64_u(jp)
	goto aI
w:
	hh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hi
	Fn9162(m, b+3872, b+640, 45304, 3019776)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	goto aK
x:
	hn = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hq
	Fn9558(m, b+3872, b+624, b+608)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = hs
	goto aL
aM:
	L = base.I32_trunc_sat_f64_u(jt)
	goto aN
y:
	hF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hG
	Fn9162(m, b+3872, b+544, 262288, 3019848)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto aP
aQ:
	O = base.I32_trunc_sat_f64_u(jv)
	goto aR
z:
	hR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hS
	Fn9162(m, b+3872, b+480, 262288, 3019920)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto aT
aU:
	Q = base.I32_trunc_sat_f64_u(jy)
	goto aV
A:
	h0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h1
	Fn9162(m, b+3872, b+416, 245536, 3019992)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto aX
aY:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	ex = *(*int32)(unsafe.Add(a, _consts[0]))
	jA = *(*float64)(unsafe.Add(a, uint32(S)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex+base.I32_trunc_sat_f64_u(jA))))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(ey)+uint32(_consts[58]))))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(int32(uint32(ez)>>4) & 1)
	goto B
aZ:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	goto B
C:
	Fn9120(m, b+1536, 4)
	a = m.M
	ie = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ig
	Fn10157(m, b+1520, b+320, 376, 3020136)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	ih = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ik
	Fn9306(m, b+3872, b+304, b+288)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	cA = ar + -1
	if 3 < uint64(cA) {
		goto f
	}
	switch base.I32_wrap_i64(cA) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto bs
	}
	cB = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(cB) {
		goto bt
	}
	cC = cB
bu:
	az = cC
M:
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = az
	cD = cy + -1
	if 3 < uint64(cD) {
		goto g
	}
	switch base.I32_wrap_i64(cD) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto bv
	}
	cE = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(cE) {
		goto bw
	}
	cF = cE
bx:
	aA = cF
N:
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aA
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cH
	in = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = io
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cH
	Fn9895(m, b+3872, b+272, b+256, b+240, 2, b+1424)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	jB = *(*float64)(unsafe.Add(a, uint32(b)+3872))
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	bO = 5
	Fn9120(m, b+1504, bO)
	a = m.M
	jC = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	e = c + base.I32_trunc_sat_f64_u(jC)
	jD = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = jD
	eE = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(eE)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4683851639482744832
	iq = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(iq)
	jE = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = jE
	ir = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(ir)
	jF = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = jF
	is = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(is)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(ip)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bO)
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = jB
	bP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	if bP != 0 {
		goto by
	}
	eF = Fn10115(m, 265136)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(eF)
	cI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cI
	it = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iv
	Fn9394(m, b+3872, b+224, 2211576, b+208)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
bz:
	bQ = 0
	jG = *(*float64)(unsafe.Add(a, uint32(l2)))
	iw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iw == 7 {
		goto bA
	}
	T = bQ
bB:
	if T == 0 {
		U = bQ
		goto bC
	}
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(c+T)+6)))
	U = eH
bC:
	if U == 0 {
		goto O
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+U<<2&28)+uint32(_consts[60])))
	if int32(uint32(ao)>>16) != U {
		goto O
	}
	eI = *(*int32)(unsafe.Add(a, uint32(c+T)+12))
	bR = c + eI
	bS = ao & 65535
	bT = bS << 3
	ix = int64(*(*uint8)(unsafe.Add(a, uint32(bR+bS+bT&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = ix
	jH = *(*float64)(unsafe.Add(a, uint32(bR+bT+ao&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = jH
bD:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aB
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = iA
	if base.I32_wrap_i64(aB) != 4 {
		goto bE
	}
	cJ = 4643211215818981376
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cJ
	cK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cK
	iB = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iC
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cK
	Fn9070(m, b+3872, 6, b+160, b+144)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = iE
	jI = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	aJ = jI
bF:
	cW = float64(0)
	if base.F64_gt(aJ, cW)|base.F64_lt(aJ, cW) != 1 {
		goto bG
	}
	iH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = iI
	bX = 0
	jJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	iJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iJ == 7 {
		goto bH
	}
	V = bX
bI:
	if V == 0 {
		W = bX
		goto bJ
	}
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(c+V)+6)))
	W = eM
bJ:
	if W == 0 {
		goto P
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+W<<2&28)+uint32(_consts[61])))
	if int32(uint32(ap)>>16) != W {
		goto P
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c+V)+12))
	bY = c + eN
	bZ = ap & 65535
	b0 = bZ << 3
	iK = int64(*(*uint8)(unsafe.Add(a, uint32(bY+bZ+b0&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = iK
	jK = *(*float64)(unsafe.Add(a, uint32(bY+b0+ap&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = jK
Q:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aC
	iN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iQ
	Fn9870(m, b+3872, b+112, b+96, b+80)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
bG:
	iR = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iS
	goto L
a0:
	if cz == 0 {
		goto D
	}
	ic = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = id
	eA = Fn10003(m, b+336)
	a = m.M
	if eA == 0 {
		goto D
	}
	goto C
f:
	az = ar<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto M
bs:
	if base.F64_ge(j, float64(0)) == 0 {
		goto bK
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto f
	}
bK:
	il = Fn9997(m, j)
	a = m.M
	az = il
	goto M
bt:
	cC = 9221120237041090560
	goto bu
g:
	aA = cy<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto N
bv:
	if base.F64_ge(p, float64(0)) == 0 {
		goto bL
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto g
	}
bL:
	im = Fn9997(m, p)
	a = m.M
	aA = im
	goto N
bw:
	cF = 9221120237041090560
	goto bx
by:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(bP)
	goto bz
bA:
	T = base.I32_trunc_sat_f64_u(jG)
	goto bB
O:
	iy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iz
	Fn9162(m, b+3872, b+192, 244056, 3020208)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto bD
bE:
	if aB == 1 {
		bU = b + 1792
		goto bM
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iG
	Fn9067(m, b+3872, b+176)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	bU = b + 3872
bM:
	k = *(*float64)(unsafe.Add(a, uint32(bU)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto bN
	}
	bW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
bO:
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 1
	cV = base.F64_convert_i32_u(bW & 256)
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = cV
	aJ = cV
	goto bF
bN:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		bV = 0
		goto bP
	}
	cT = float64(4.294967296e+09)
	aI = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), cT)), k)
	if base.F64_lt(aI, float64(0)) != 0 {
		goto bQ
	}
	cU = aI
bR:
	bV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cU))
bP:
	bW = bV
	goto bO
bQ:
	cU = base.F64_add(aI, cT)
	goto bR
bH:
	V = base.I32_trunc_sat_f64_u(jJ)
	goto bI
P:
	iL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iM
	Fn9162(m, b+3872, b+128, 264488, 3020280)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto Q
	goto Q
}
func Fn6852(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var b2, a, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, d, j, ce int32
	var Y, cf, cg, ch, ci, cj, k, ck, Z, cl, cm, cn, co, cp, l, cq int32
	var aa, cr, cs, ct, e, cu, cv, ab, ac, ad, cw, cx, cy, cz, cA, cB int32
	var cC, cD, cE, cF, cG, n, o, ae, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var p, q, af, cP, ag, r, cQ, cR, cS, cT, ah, ai, cU, cV, cW, aj int32
	var s, cX, cY, cZ, t, ak, c0, c1, c2, c3, c4, u, v, al, c5, c6 int32
	var c7, c8, c9, da, db, dc, dd, am, g, de, df, J, dg, an, dh, di int32
	var dj, w, ao, dk, dl, dm, dn, do, x, y, ap, dp, dq, dr, ds, dt int32
	var du int32
	var c, dv, dw, dx, dy, aq, dz, dA, ar, as, dB, dC, dD, dE, dF, dG int64
	var dH, dI, dJ, dK, dL, dM, K, L, at, au, dN, dO, av, aw, dP, dQ int64
	var dR, ax, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, ay, az, d3 int64
	var d4, aA, aB, d5, d6, d7, aC, d8, d9, ea, eb, ec, ed, ee, ef, eg int64
	var eh, ei, aD, aE, ej, ek, aF, aG, el, em, en, aH, eo, ep, eq, er int64
	var es, et, eu, ev, ew, aI, aJ, ex, ey, ez, eA, eB, eC, eD, aK, aL int64
	var N, eE, eF, eG, eH, eI, aM, aN, aO, aP, aQ, aR, eJ, eK, eL, eM int64
	var eN, eO, eP, eQ, eR, eS, eT, eU, aS, aT, eV, eW, aU, aV, eX, eY int64
	var eZ, e0, aW, e1, e2, e3, e4, e5, aX, e6, e7, e8, e9, aY, aZ, a0 int64
	var a1, a2, a3, a4, a5, fa, fb, fc, fd, fe, ff, fg, fh, a6, fi, fj int64
	var fk, z, fl, a7, A, fm, fn, fo, B, fp, fq, fr, fs, ft, fu, a8 int64
	var fv, fw, a9, ba, bb, bc, bd, be, C, fx, bf, bg, bh, bi, fy, fz int64
	var fA, fB, fC, fD, fE, fF, bj, bk, D, fG, fH, fI, bl, E, fJ, bm int64
	var bn, F, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, bo, bp int64
	var fW, fX, fY, fZ, bq, br, O, P, f0, f1, f2, f3, f4, f5, bs, f6 int64
	var f7, f8, f9, ga, Q, R, gb, gc, gd, ge, bt, gf, gg, bu, bv, S int64
	var T, gh, gi, gj, gk, bw, gl, gm, gn, gp, gq, gr, bx, by, i, gs int64
	var gt, bz, G, gu, bA, bB, h, bC, gv, gw, gx, gy, gz, gA, H, bD int64
	var gB, gC, gD, I, bE, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO int64
	var bF, bG, gP, gQ, gR, gS, bH, bI, U, V, gT, gU, gV, gW, gX, gY int64
	var bJ, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd int64
	var W, X, he, hf, hg, hh, bK int64
	var bL, bM, hi, hj, hk, hl, hm, hn, f, ho, bN, bO, hp, bP, bQ, bR float64
	var hq, hr, bS, bT, hs, bU, ht, hu, bV, bW, bX, bY, bZ, b0, hv, hw float64
	var hx, hy, b1 float64
	b2 = m.G0
	a = b2 - 5168
	m.G0 = a
	if 33030144 <= uint32(a+3120) {
		goto e
	}
	b3 = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(b3-(a+3120)) < 131073 {
		goto e
	}
	Fn8678(m, a+3120)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = c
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
	dv = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = dw
	Fn10157(m, a+3088, a+2224, 214592, 4120080)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = dy
	Fn10157(m, a+3072, a+2208, 130528, 4120152)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	if 1 < uint64(aq+-1) {
		goto r
	}
	bL = *(*float64)(unsafe.Add(b, uint32(a)+3072))
	bM = float64(0)
	if base.F64_gt(bL, bM)|base.F64_lt(bL, bM) == 1 {
		goto f
	}
g:
	ar = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = ar
	as = 4682411554128265216
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = as
	dB = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = dC
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = ar
	Fn9900(m, a+3040, a+2176, a+2160)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = dE
	Fn10157(m, a+3024, a+2144, 214592, 4120224)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = dG
	Fn10157(m, a+3008, a+2128, 368, 4120296)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = dI
s:
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = dM
	Fn10157(m, a+2656, a+2112, 428544, 4120368)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = K
	Fn10157(m, a+2656, a+2096, 97880, 4120440)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = at
	dN = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = dO
	Fn10157(m, a+2656, a+2080, 214592, 4120512)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = av
	Fn9120(m, a+2656, 2)
	b = m.M
	dP = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = dQ
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	hi = *(*float64)(unsafe.Add(b, uint32(a)+3008))
	j = d + base.I32_trunc_sat_f64_u(hi)
	hj = *(*float64)(unsafe.Add(b, uint32(a)+3024))
	*(*float64)(unsafe.Add(b, uint32(j)+24)) = hj
	dR = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*uint8)(unsafe.Add(b, uint32(j)+16)) = uint8(dR)
	ce = 1
	*(*uint16)(unsafe.Add(b, uint32(j))) = uint16(ce)
	Y = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[62])))
	if Y != 0 {
		goto t
	}
	cf = Fn10115(m, 459912)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2640)) = base.F64_convert_i32_u(cf)
	ax = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = ax
	dS = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = dU
	Fn9394(m, a+2656, a+2064, 2272272, a+2048)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
u:
	dV = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = d0
	Fn9870(m, a+2976, a+2032, a+2016, a+2000)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = d2
	Fn10157(m, a+2656, a+1984, 98880, 4120584)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = ay
	d3 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = d4
	Fn10157(m, a+2656, a+1968, 214592, 4120656)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = aA
	Fn9120(m, a+2656, 2)
	b = m.M
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = d6
	hk = *(*float64)(unsafe.Add(b, uint32(a)+3008))
	k = d + base.I32_trunc_sat_f64_u(hk)
	hl = *(*float64)(unsafe.Add(b, uint32(a)+3024))
	*(*float64)(unsafe.Add(b, uint32(k)+24)) = hl
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*uint8)(unsafe.Add(b, uint32(k)+16)) = uint8(d7)
	ck = 1
	*(*uint16)(unsafe.Add(b, uint32(k))) = uint16(ck)
	Z = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[63])))
	if Z != 0 {
		goto v
	}
	cl = Fn10115(m, 459936)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2624)) = base.F64_convert_i32_u(cl)
	aC = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = aC
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = ea
	Fn9394(m, a+2656, a+1952, 2272344, a+1936)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
w:
	eb = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = eg
	Fn9870(m, a+2960, a+1920, a+1904, a+1888)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = ei
	Fn10157(m, a+2656, a+1872, 110696, 4120728)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = aD
	ej = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = ek
	Fn10157(m, a+2656, a+1856, 214592, 4120800)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = aF
	Fn9120(m, a+2656, 2)
	b = m.M
	el = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = em
	hm = *(*float64)(unsafe.Add(b, uint32(a)+3008))
	l = d + base.I32_trunc_sat_f64_u(hm)
	hn = *(*float64)(unsafe.Add(b, uint32(a)+3024))
	*(*float64)(unsafe.Add(b, uint32(l)+24)) = hn
	en = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*uint8)(unsafe.Add(b, uint32(l)+16)) = uint8(en)
	cq = 1
	*(*uint16)(unsafe.Add(b, uint32(l))) = uint16(cq)
	aa = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[64])))
	if aa != 0 {
		goto x
	}
	cr = Fn10115(m, 459960)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2608)) = base.F64_convert_i32_u(cr)
	aH = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = aH
	eo = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = eq
	Fn9394(m, a+2656, a+1840, 2272416, a+1824)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
y:
	er = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = ew
	Fn9870(m, a+2944, a+1808, a+1792, a+1776)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aI = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = aI
	f = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+3088)) = f
	*(*float64)(unsafe.Add(b, uint32(a)+3072)) = f
	e = d + l1
	aJ = int64(*(*uint8)(unsafe.Add(b, uint32(e)+64)))
	ho = *(*float64)(unsafe.Add(b, uint32(e)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+3056)) = ho
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = aJ
	cu = *(*int32)(unsafe.Add(b, uint32(e)))
	ex = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = eA
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = aJ
	eB = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = eB
	Fn6853(m, a+2928, cu, a+1760, a+1744, a+1728)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	ab = 0
	ac = Fn10106(m, ab, 2)
	b = m.M
	ad = d + ac
	*(*int32)(unsafe.Add(b, uint32(ad))) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+2912)) = base.F64_convert_i32_u(ac)
	eC = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = eD
	Fn10157(m, a+2656, a+1712, 214592, 4121304)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = aK
	Fn10157(m, a+2656, a+1696, 130528, 4121376)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = N
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = eE
	if 1 < uint64(N+-1) {
		goto z
	}
	bN = *(*float64)(unsafe.Add(b, uint32(a)+3072))
	bO = float64(0)
	if base.F64_gt(bN, bO)|base.F64_lt(bN, bO) == 1 {
		goto h
	}
c:
	aX = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	if 1 < uint64(aX+-1) {
		goto A
	}
	bP = *(*float64)(unsafe.Add(b, uint32(a)+2976))
	bQ = float64(0)
	if base.F64_gt(bP, bQ)|base.F64_lt(bP, bQ) == 1 {
		goto i
	}
d:
	z = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = z
	*(*float64)(unsafe.Add(b, uint32(a)+3088)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = z
	ag = *(*int32)(unsafe.Add(b, uint32(e)))
	bR = base.F64_convert_i32_u(ag)
	*(*float64)(unsafe.Add(b, uint32(a)+3072)) = bR
	r = d + ag
	fl = int64(*(*uint8)(unsafe.Add(b, uint32(r)+128)))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = fl
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = z
	hq = *(*float64)(unsafe.Add(b, uint32(r)+120))
	*(*float64)(unsafe.Add(b, uint32(a)+3056)) = hq
	*(*float64)(unsafe.Add(b, uint32(a)+3040)) = f
	*(*float64)(unsafe.Add(b, uint32(a)+3024)) = bR
	a7 = int64(*(*uint8)(unsafe.Add(b, uint32(r)+160)))
	hr = *(*float64)(unsafe.Add(b, uint32(r)+152))
	*(*float64)(unsafe.Add(b, uint32(a)+3008)) = hr
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = a7
	A = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = A
	fm = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = fm
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = A
	fn = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = fo
	Fn9870(m, a+2896, a+1280, a+1264, a+1248)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	B = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = B
	fp = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = fu
	Fn9876(m, a+2832, a+1232, a+1216, a+1200, a+1184)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	if 1 < uint64(a8+-1) {
		goto B
	}
	bS = *(*float64)(unsafe.Add(b, uint32(a)+2960))
	bT = float64(0)
	if base.F64_gt(bS, bT)|base.F64_lt(bS, bT) == 1 {
		goto j
	}
k:
	bt = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	if 1 < uint64(bt+-1) {
		goto C
	}
	bW = *(*float64)(unsafe.Add(b, uint32(a)+2976))
	bX = float64(0)
	if base.F64_gt(bW, bX)|base.F64_lt(bW, bX) == 1 {
		goto l
	}
m:
	bw = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	if 1 < uint64(bw+-1) {
		goto D
	}
	bY = *(*float64)(unsafe.Add(b, uint32(a)+2944))
	bZ = float64(0)
	if base.F64_gt(bY, bZ)|base.F64_lt(bY, bZ) == 1 {
		goto n
	}
o:
	ha = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = hd
	Fn10157(m, a+2656, a+48, 435256, 4122240)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = W
	he = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = he
	hf = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = hf
	hg = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = hg
	hh = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a))) = hh
	Fn9870(m, a+2656, a+32, a+16, a)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
b:
	bK = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bK
	*(*int64)(unsafe.Add(b, uint32(l0))) = bK
	m.G0 = a + 5168
	return
a:
	return
f:
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = 0
	goto s
r:
	if aq == 0 {
		goto g
	}
	dz = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = dA
	b7 = Fn10003(m, a+2192)
	b = m.M
	if b7 == 0 {
		goto g
	}
	goto f
t:
	*(*uint16)(unsafe.Add(b, uint32(j)+6)) = uint16(Y)
	goto u
v:
	*(*uint16)(unsafe.Add(b, uint32(k)+6)) = uint16(Z)
	goto w
x:
	*(*uint16)(unsafe.Add(b, uint32(l)+6)) = uint16(aa)
	goto y
h:
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = eI
	hp = *(*float64)(unsafe.Add(b, uint32(a)+3056))
	cz = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(hp))+12))
	if cz == 0 {
		goto E
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = aM
	Fn10157(m, a+2656, a+1664, 111680, 4121448)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = aP
	aQ = 4682411554128265216
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = aQ
	aR = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = aO
	eJ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	eK = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = eK
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = eJ
	Fn9900(m, a+2880, a+1648, a+1632)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = eM
	Fn10157(m, a+2864, a+1616, 214592, 4121520)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = eS
	Fn9870(m, a+2656, a+1600, a+1584, a+1568)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = eU
	goto c
z:
	if N == 0 {
		goto c
	}
	eF = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = eG
	cy = Fn10003(m, a+1680)
	b = m.M
	if cy == 0 {
		goto c
	}
	goto h
E:
	aS = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = aS
	aT = 4682411554128265216
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = aT
	eV = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	eW = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = eW
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = eV
	Fn9900(m, a+2656, a+1552, a+1536)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = aU
	Fn10157(m, a+2656, a+1520, 214592, 4121592)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = eY
	cG = int32(*(*uint8)(unsafe.Add(b, _consts[22])))
	n = Fn10049(m, cG, 72)
	b = m.M
	o = d + n
	*(*int64)(unsafe.Add(b, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(o)+4)) = n + 16
	ae = 0
	*(*int32)(unsafe.Add(b, uint32(o))) = ae
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = e0
	Fn10109(m, n, ae, a+1504)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(o))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2560)) = base.F64_convert_i32_u(n)
	aW = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = aW
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = e3
	Fn9301(m, a+2656, a+1488, a+1472)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = e5
	goto c
i:
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = e9
	Fn10157(m, a+2656, a+1440, 214592, 4121664)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aY
	Fn10157(m, a+2656, a+1424, 131176, 4121736)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = a0
	cL = *(*int32)(unsafe.Add(b, uint32(ad)+12))
	if cL == 0 {
		goto F
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = a3
	a4 = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = a4
	a5 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = a5
	Fn9303(m, a+3056, a+1408, a+1392, -378767545)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = ff
	Fn9870(m, a+2656, a+1376, a+1360, a+1344)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto d
A:
	if aX == 0 {
		goto d
	}
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = e7
	cI = Fn10003(m, a+1456)
	b = m.M
	if cI == 0 {
		goto d
	}
	goto i
F:
	cO = int32(*(*uint8)(unsafe.Add(b, _consts[22])))
	p = Fn10049(m, cO, 72)
	b = m.M
	q = d + p
	*(*int64)(unsafe.Add(b, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(q)+4)) = p + 16
	af = 0
	*(*int32)(unsafe.Add(b, uint32(q))) = af
	fg = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = fh
	Fn10109(m, p, af, a+1328)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(q))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2528)) = base.F64_convert_i32_u(p)
	a6 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = a6
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = fk
	Fn9301(m, a+2656, a+1312, a+1296)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto d
j:
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = a9
	Fn10157(m, a+2656, a+1152, 434816, 4121808)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = bc
	bd = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = bd
	*(*float64)(unsafe.Add(b, uint32(a)+3040)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = bd
	ah = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*float64)(unsafe.Add(b, uint32(a)+3024)) = base.F64_convert_i32_u(ah)
	ai = d + ah
	be = int64(*(*uint8)(unsafe.Add(b, uint32(ai)+144)))
	hs = *(*float64)(unsafe.Add(b, uint32(ai)+136))
	*(*float64)(unsafe.Add(b, uint32(a)+3008)) = hs
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = be
	C = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = C
	fx = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = fx
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = C
	Fn9881(m, a+2656, a+1136, a+1120)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = bg
	bh = 4683291163430486016
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = bh
	bi = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = bi
	fy = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = fB
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bg
	Fn9876(m, a+2656, a+1104, a+1088, a+1072, a+1056)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = fF
	Fn10157(m, a+2656, a+1040, 435256, 4121880)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = bk
	D = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = D
	*(*float64)(unsafe.Add(b, uint32(a)+3040)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = D
	aj = *(*int32)(unsafe.Add(b, uint32(e)))
	bU = base.F64_convert_i32_u(aj)
	*(*float64)(unsafe.Add(b, uint32(a)+3024)) = bU
	s = d + aj
	fG = int64(*(*uint8)(unsafe.Add(b, uint32(s)+176)))
	ht = *(*float64)(unsafe.Add(b, uint32(s)+168))
	*(*float64)(unsafe.Add(b, uint32(a)+3008)) = ht
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = fI
	*(*float64)(unsafe.Add(b, uint32(a)+2880)) = f
	*(*float64)(unsafe.Add(b, uint32(a)+2864)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = D
	bl = int64(*(*uint8)(unsafe.Add(b, uint32(s)+160)))
	hu = *(*float64)(unsafe.Add(b, uint32(s)+152))
	*(*float64)(unsafe.Add(b, uint32(a)+2816)) = hu
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = bl
	E = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bl
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = fJ
	bm = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = bm
	bn = 4681382961000480768
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = E
	Fn9870(m, a+2800, a+1024, a+1008, a+992)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	F = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = F
	fK = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = fP
	Fn9876(m, a+2784, a+976, a+960, a+944, a+928)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	fT = *(*int64)(unsafe.Add(b, uint32(l2)))
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = fV
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = fT
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = fS
	Fn9870(m, a+2656, a+912, a+896, a+880)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3088)) = f
	t = int32(*(*uint8)(unsafe.Add(b, uint32(e)+112)))
	bV = *(*float64)(unsafe.Add(b, uint32(e)+104))
	*(*float64)(unsafe.Add(b, uint32(a)+3072)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = base.I64_extend_i32_u(t)
	if t == 0 {
		goto p
	}
	ak = base.I32_trunc_sat_f64_u(bV)
	if t != 7 {
		goto G
	}
	if ak == 0 {
		goto p
	}
G:
	bo = 4691646352289955840
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = bo
	bp = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = bp
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = fX
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bp
	Fn9900(m, a+2656, a+864, a+848)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = fZ
	if t != 72 {
		goto H
	}
	c1 = *(*int32)(unsafe.Add(b, uint32(d+ak)+12))
	if c1 == 0 {
		goto I
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bq
	Fn10157(m, a+2656, a+768, 111680, 4121952)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = O
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = f3
	Fn9870(m, a+2656, a+752, a+736, a+720)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto b
B:
	if a8 == 0 {
		goto k
	}
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = fw
	cS = Fn10003(m, a+1168)
	b = m.M
	if cS == 0 {
		goto k
	}
	goto j
p:
	Fn10017(m, 42, 97192)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ga
	Fn10157(m, a+2656, a+832, 111680, 6233424)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = Q
	gb = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = ge
	Fn9870(m, a+2656, a+816, a+800, a+784)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto b
I:
	c4 = int32(*(*uint8)(unsafe.Add(b, _consts[22])))
	u = Fn10049(m, c4, 72)
	b = m.M
	v = d + u
	*(*int64)(unsafe.Add(b, uint32(v)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(v)+4)) = u + 16
	al = 0
	*(*int32)(unsafe.Add(b, uint32(v))) = al
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = f5
	Fn10109(m, u, al, a+704)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(v))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2384)) = base.F64_convert_i32_u(u)
	bs = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bs
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = f8
	Fn9301(m, a+2656, a+688, a+672)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto b
l:
	bu = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bu
	Fn10157(m, a+2656, a+640, 435256, 4122024)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = S
	gh = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = gk
	Fn9870(m, a+2656, a+624, a+608, a+592)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto b
C:
	if bt == 0 {
		goto m
	}
	gf = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = gg
	c9 = Fn10003(m, a+656)
	b = m.M
	if c9 == 0 {
		goto m
	}
	goto l
n:
	gn = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = gr
	Fn10157(m, a+2656, a+560, 435256, 4122096)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = by
	i = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = i
	*(*float64)(unsafe.Add(b, uint32(a)+3040)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = i
	am = *(*int32)(unsafe.Add(b, uint32(e)))
	b0 = base.F64_convert_i32_u(am)
	*(*float64)(unsafe.Add(b, uint32(a)+3024)) = b0
	g = d + am
	gs = int64(*(*uint8)(unsafe.Add(b, uint32(g)+128)))
	hv = *(*float64)(unsafe.Add(b, uint32(g)+120))
	*(*float64)(unsafe.Add(b, uint32(a)+3008)) = hv
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = gs
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = i
	*(*float64)(unsafe.Add(b, uint32(a)+2896)) = f
	*(*float64)(unsafe.Add(b, uint32(a)+2880)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = i
	gt = int64(*(*uint8)(unsafe.Add(b, uint32(g)+176)))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = gt
	hw = *(*float64)(unsafe.Add(b, uint32(g)+168))
	*(*float64)(unsafe.Add(b, uint32(a)+2864)) = hw
	*(*float64)(unsafe.Add(b, uint32(a)+2800)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = i
	bz = int64(*(*uint8)(unsafe.Add(b, uint32(g)+160)))
	hx = *(*float64)(unsafe.Add(b, uint32(g)+152))
	*(*float64)(unsafe.Add(b, uint32(a)+2768)) = hx
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = bz
	G = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bz
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = gu
	bA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = bA
	bB = 4686368696476631040
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = G
	Fn9870(m, a+2752, a+544, a+528, a+512)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = h
	bC = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = h
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = gA
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = h
	Fn9933(m, a+2736, a+496, a+480, a+464, a+448, a+432)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	J = Fn10106(m, 0, 2)
	b = m.M
	dg = *(*int32)(unsafe.Add(b, uint32(e)))
	an = d + dg
	hy = *(*float64)(unsafe.Add(b, uint32(an)+136))
	*(*float64)(unsafe.Add(b, uint32(a)+2720)) = hy
	H = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = H
	bD = int64(*(*uint8)(unsafe.Add(b, uint32(an)+144)))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = H
	gB = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = gB
	Fn9881(m, a+2304, a+416, a+400)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = gD
	Fn10112(m, J, 0, a+384)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+J))) = 1
	I = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = I
	*(*float64)(unsafe.Add(b, uint32(a)+2704)) = base.F64_convert_i32_u(J)
	bE = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bE
	gE = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = gF
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = I
	gG = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = gI
	Fn9876(m, a+2688, a+368, a+352, a+336, a+320)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	gM = *(*int64)(unsafe.Add(b, uint32(l2)))
	gN = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = gO
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = gM
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = gL
	Fn9870(m, a+2656, a+304, a+288, a+272)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3088)) = f
	w = int32(*(*uint8)(unsafe.Add(b, uint32(e)+112)))
	b1 = *(*float64)(unsafe.Add(b, uint32(e)+104))
	*(*float64)(unsafe.Add(b, uint32(a)+3072)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = base.I64_extend_i32_u(w)
	if w == 0 {
		goto q
	}
	ao = base.I32_trunc_sat_f64_u(b1)
	if w != 7 {
		goto J
	}
	if ao == 0 {
		goto q
	}
J:
	bF = 4691646352289955840
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = bF
	bG = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = bG
	gP = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = gQ
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bG
	Fn9900(m, a+2656, a+256, a+240)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = gS
	if w != 72 {
		goto K
	}
	dl = *(*int32)(unsafe.Add(b, uint32(d+ao)+12))
	if dl == 0 {
		goto L
	}
	bH = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bH
	Fn10157(m, a+2656, a+160, 111680, 4122168)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = U
	gT = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = gW
	Fn9870(m, a+2656, a+144, a+128, a+112)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto b
D:
	if bw == 0 {
		goto o
	}
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = gm
	dc = Fn10003(m, a+576)
	b = m.M
	if dc == 0 {
		goto o
	}
	goto n
q:
	Fn10017(m, 42, 97192)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = g3
	Fn10157(m, a+2800, a+224, 111680, 6233496)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = g9
	Fn9870(m, a+2656, a+208, a+192, a+176)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto b
L:
	do = int32(*(*uint8)(unsafe.Add(b, _consts[22])))
	x = Fn10049(m, do, 72)
	b = m.M
	y = d + x
	*(*int64)(unsafe.Add(b, uint32(y)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(y)+4)) = x + 16
	ap = 0
	*(*int32)(unsafe.Add(b, uint32(y))) = ap
	gX = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = gY
	Fn10109(m, x, ap, a+96)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(y))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2240)) = base.F64_convert_i32_u(x)
	bJ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bJ
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = g1
	Fn9301(m, a+2656, a+80, a+64)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) {
	a := m.M
	var ce, b, cf, cg, aa, ab, ch, ac, ad, ci, d, H, w, cj, ae, ck int32
	var af, cl, ag, cm, ah, cn, I, J, co, ai, cp, cq, cr, aj, cs, ct int32
	var cu, cv, cw, cx, ak, al, cy, cz, cA, cB, am, cC, cD, cE, cF, cG int32
	var an, k, cH, ao, cI, cJ, cK, cL, l, cM, i, ap, cN, K, aq, L int32
	var ar, cO, cP, cQ, j, cR, cS, cT, cU, cV, as, n, cW, at, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de int32
	var df, dg, dh, di, dj, dk, au, o, dl, av, dm, dn, do, dp, dq, dr int32
	var ds, dt, du, dv, aw, dw, ax, ay, dx, az, N, dy, dz, dA, dB, aA int32
	var dC, aB, aC, O, dD, dE, x, P, g, aD, p, dF, aE, dG, dH, Q int32
	var aF, q, aG, dI, dJ, e int32
	var c, dK, dL, r, aH, dM, aI, dN, dO, dP, aJ, aK, aL, dQ, dR, dS int64
	var aM, dT, aN, dU, aO, dV, dW, dX, dY, dZ, d0, d1, y, aP, aQ, t int64
	var d2, d3, d4, d5, aR, d6, d7, d8, d9, ea, z, eb, ec, ed, ee, ef int64
	var eg, h, aS, eh, ei, A, aT, aU, aV, ej, ek, el, em, en, eo, ep int64
	var eq, er, es, et, eu, ev, aW, aX, ew, ex, ey, ez, eA, eB, eC, eD int64
	var eE, eF, eG, aY, eH, eI, aZ, eJ, eK, eL, eM, eN, eO, eP, a0, eQ int64
	var eR, eS, eT, eU, eV, eW, R, S, eX, eY, eZ, e0, e1, e2, e3, e4 int64
	var e5, e6, a1, u, e7, e8, e9, a2, a3, a4, B, fa, fb, a5, fc, fd int64
	var fe, ff, fg, fh, a6, fi, fj, a7, fk, fl, fm, fn, fo, fp, fq, a8 int64
	var fr, fs, ft, fu, fv, fw, fx, T, U, fy, fz, fA, fB, fC, fD, fE int64
	var fF, fG, fH, fI, fJ, fK, a9, ba, bb, fL, fM, fN, fO, fP, bc, fQ int64
	var bd, fR, be, fS, fT, fU, fV, fW, bf, bg, fX, fY, fZ, f0, f1, f2 int64
	var bh, f3, f4, f5, f6, f7, bi, bj, f8, f9, ga, gb, gc, gd, bk, C int64
	var ge, gf, gg, bl, gh, gi, bm, gj, gk, bn, gl, gm, gn, gp, gq, gr int64
	var gs, gt, gu, gv, bo, gw, gx, gy, gz, gA, bp, gB, gC, gD, gE, gF int64
	var gG, gH, bq, gI, gJ, gK, gL, gM, gN, gO, V, W, gP, gQ, gR, gS int64
	var gT, gU, gV, gW, gX, gY, br, gZ, g0, bs, g1, g2, g3, g4, g5, bt int64
	var bu, bv, g6, g7, g8, g9, ha, hb, hc, hd, bw, he, hf, hg, hh, bx int64
	var hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, by, bz, hs, ht, hu, hv int64
	var hw, hx, hy, hz, bA, bB, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ int64
	var bC, bD, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, bE int64
	var hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, bF, h8, h9, ia, ib int64
	var ic int64
	var s, id, ie, ig, ih, ii, ij, ik, bG, D, f, il, X, im, v, in float64
	var Y, io, ip, Z, iq, bH, bI, bJ, bK, ir, is, bL, bM, E, bN, it float64
	var bO, bP, bQ, bR, bS, bT, iu, iv, iw, ix, iy, iz, bU, bV, bW, iA float64
	var iB, iC, bX, bY, bZ, iD, b0, b1, iE, b2, iF, iG, iH, b3, b4, iI float64
	var iJ, b5, b6, b7, F, iK, iL, iM, iN, iO, G, b8, b9, iP, iQ, iR float64
	var ca, cb, cc, cd, iS, iT, iU, iV, iW float64
	_, _, _, _ = cj, co, cr, cN
	ce = m.G0
	b = ce - 4352
	m.G0 = b
	if 33030144 <= uint32(b+2288) {
		goto q
	}
	cf = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(cf-(b+2288)) < 131073 {
		goto q
	}
	Fn8678(m, b+2288)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
q:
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
	dK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = dL
	s = *(*float64)(unsafe.Add(a, uint32(l6)))
	r = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if r != 1 {
		goto W
	}
	if base.F64_eq(s, float64(16)) != 0 {
		goto r
	}
s:
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_convert_i32_u(l1)
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = ac + l1
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(ad)+560)))
	ie = *(*float64)(unsafe.Add(a, uint32(ad)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aI
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dN
	Fn10157(m, b+4336, b+1728, 125360, 3048864)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = dP
	d = ac
X:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aJ
	if r != 1 {
		goto Y
	}
	if base.F64_eq(s, float64(16)) != 0 {
		goto t
	}
	if base.F64_eq(s, float64(10)) != 0 {
		goto u
	}
	if base.F64_eq(s, float64(8)) != 0 {
		goto v
	}
w:
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(l1)
	ah = d + l1
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(ah)+576)))
	ij = *(*float64)(unsafe.Add(a, uint32(ah)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = ij
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aO
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dV
	Fn10157(m, b+4336, b+1696, 125392, 3049152)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = dX
Z:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = dZ
	I = b + 2208
aa:
	d0 = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = d1
	J = b + 2224
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 1
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = y
	aP = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aP
	t = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	co = base.B2i32(t == y)
	if t == y {
		goto ac
	}
	if t != 7 {
		goto x
	}
	ik = *(*float64)(unsafe.Add(a, uint32(l7)))
	if base.I32_trunc_sat_f64_u(ik) != 0 {
		goto x
	}
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 9218868437227405312
ad:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = d5
	ai = d + l1
	bG = float64(0)
	D = bG
	f = bG
ae:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = D
	aR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = aR
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	if d6 != aR {
		goto af
	}
	il = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	if base.F64_lt(D, il) != 0 {
		goto y
	}
g:
	b8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	by = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bz != 1 {
		goto ag
	}
	if by != 1 {
		goto d
	}
	if base.F64_ne(b8, b9) != 0 {
		goto d
	}
	g = d
c:
	hS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = hT
	aD = 2
	Fn9120(m, b+4336, aD)
	a = m.M
	hU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = hV
	iS = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	p = g + base.I32_trunc_sat_f64_u(iS)
	dF = 7
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(dF)
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = 0
	iT = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	*(*float64)(unsafe.Add(a, uint32(p)+32)) = iT
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*uint8)(unsafe.Add(a, uint32(p)+17)) = uint8(hW)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[67])))
	if aE != 0 {
		goto ah
	}
	dG = Fn10115(m, 266072)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(dG)
	bE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bE
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hZ
	Fn9394(m, b+4336, b+848, 2212224, b+832)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	e = b + 2224
b:
	ib = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ic
	m.G0 = b + 4352
	return
a:
	return
r:
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_convert_i32_u(l1)
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = aa + l1
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(ab)+560)))
	id = *(*float64)(unsafe.Add(a, uint32(ab)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = id
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aH
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dM
	Fn10157(m, b+2192, b+1712, 125352, 3048792)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	d = aa
	goto X
W:
	if base.I32_wrap_i64(r) != 1 {
		goto s
	}
	if base.I32_trunc_sat_f64_u(s) != 16 {
		goto s
	}
	goto r
v:
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(l1)
	ag = d + l1
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(ag)+576)))
	ii = *(*float64)(unsafe.Add(a, uint32(ag)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = ii
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aN
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dU
	Fn10157(m, b+2144, b+1680, 125384, 3049080)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto Z
z:
	if w != 1 {
		goto w
	}
	if H != 8 {
		goto w
	}
	goto v
u:
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(l1)
	af = d + l1
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(af)+576)))
	ih = *(*float64)(unsafe.Add(a, uint32(af)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = ih
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aM
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dT
	Fn10157(m, b+2160, b+1664, 125376, 3049008)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	I = b + 2160
	goto aa
A:
	if w != 1 {
		goto z
	}
	if H != 10 {
		goto z
	}
	goto u
t:
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_convert_i32_u(l1)
	ae = d + l1
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(ae)+576)))
	ig = *(*float64)(unsafe.Add(a, uint32(ae)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = ig
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aL
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dQ
	Fn10157(m, b+4336, b+1648, 125352, 3048936)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = dS
	J = b + 2192
	goto ab
Y:
	H = base.I32_trunc_sat_f64_u(s)
	w = base.I32_wrap_i64(r)
	cj = base.B2i32(w != 1)
	if w != 1 {
		goto A
	}
	if H != 16 {
		goto A
	}
	goto t
x:
	d2 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = d3
	goto ad
y:
	z = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	cr = base.B2i32(z != 195)
	if z != 195 {
		goto h
	}
	eb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eb != 1 {
		goto h
	}
	X = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ge(X, float64(0)) == 0 {
		goto h
	}
	im = *(*float64)(unsafe.Add(a, uint32(l2)))
	aj = d + base.I32_trunc_sat_f64_u(im)
	cs = *(*int32)(unsafe.Add(a, uint32(aj)))
	if base.F64_lt(X, base.F64_convert_i32_s(cs)) == 0 {
		goto h
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aj+base.I32_trunc_sat_f64_u(X))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(ct)
ai:
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = eg
	h = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = h
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = aS
	v = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	if h != 1 {
		goto aj
	}
	if base.F64_eq(v, float64(95)) != 0 {
		goto B
	}
l:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = 4636526185122103296
	be = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = be
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if fS != be {
		goto ak
	}
	ix = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	if base.F64_ge(ix, float64(97)) != 0 {
		goto C
	}
al:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = 4634274385308418048
	bh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = bh
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if f3 != bh {
		goto am
	}
	iA = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	if base.F64_ge(iA, float64(65)) != 0 {
		goto D
	}
an:
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(l1)
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(ai)+592)))
	iD = *(*float64)(unsafe.Add(a, uint32(ai)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = iD
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = C
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gg
	Fn9870(m, b+1872, b+1392, b+1376, b+1360)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	if 1 < uint64(bl+-1) {
		goto ao
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	b1 = float64(0)
	if base.F64_gt(b0, b1)|base.F64_lt(b0, b1) == 1 {
		goto E
	}
F:
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = 9218868437227405312
m:
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	if gq != 1 {
		goto G
	}
	gr = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if gr != 1 {
		goto G
	}
	iF = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	iG = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.F64_ge(iF, iG) != 0 {
		goto H
	}
	F = f
I:
	bs = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if bs == 1 {
		bt = bs
		goto ap
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = g2
	Fn9067(m, b+4336, b+784)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = g4
	g5 = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	bt = g5
ap:
	if base.I32_wrap_i64(bt) != 4 {
		goto aq
	}
	bu = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bu
	bv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bv
	Fn9085(m, b+1808, b+768)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = g9
	Fn9070(m, b+4336, 0, b+752, b+736)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = hb
ar:
	hc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = hd
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	if base.I32_wrap_i64(bw) == 4 {
		goto as
	}
	if r&4294967295 != 4 {
		goto at
	}
as:
	he = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hh
	Fn9070(m, b+4336, 2, b+688, b+672)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bx
	hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = hi
	ay = base.B2i32(bx == 1)
au:
	if ay == 0 {
		goto J
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	if hn != 1 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 1
	iN = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	iO = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_add(iN, iO)
	G = F
n:
	D = base.F64_add(D, float64(1))
	f = G
	goto ae
af:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ea
	cp = Fn10149(m, b+1632, b+1616)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp != -1 {
		goto g
	}
	goto y
h:
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ef
	Fn9869(m, b+2240, b+1600, b+1584)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto ai
B:
	eh = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ei
	cv = Fn10129(m, b+1568, 125400, 4)
	a = m.M
	if cv != 0 {
		goto l
	}
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aT = A & 4294967295
	if aT != 4 {
		goto av
	}
	aU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aU
	aV = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aV
	ej = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ek = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ej
	Fn9070(m, b+4336, 1, b+608, b+592)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = em
aw:
	if z != 195 {
		goto i
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if ep != 1 {
		goto i
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	if base.F64_ge(Y, float64(0)) == 0 {
		goto i
	}
	io = *(*float64)(unsafe.Add(a, uint32(l2)))
	al = d + base.I32_trunc_sat_f64_u(io)
	cy = *(*int32)(unsafe.Add(a, uint32(al)))
	if base.F64_lt(Y, base.F64_convert_i32_s(cy)) == 0 {
		goto i
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(al+base.I32_trunc_sat_f64_u(Y))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_convert_i32_u(cz)
ax:
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ev
	if A != 1 {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 1
	ip = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_add(ip, float64(1))
az:
	if z != 195 {
		goto j
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if eA != 1 {
		goto j
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	if base.F64_ge(Z, float64(0)) == 0 {
		goto j
	}
	iq = *(*float64)(unsafe.Add(a, uint32(l2)))
	am = d + base.I32_trunc_sat_f64_u(iq)
	cC = *(*int32)(unsafe.Add(a, uint32(am)))
	if base.F64_lt(Z, base.F64_convert_i32_s(cC)) == 0 {
		goto j
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(am+base.I32_trunc_sat_f64_u(Z))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_convert_i32_u(cD)
aA:
	aY = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	if 1 < uint64(aY+-1) {
		goto aB
	}
	bH = *(*float64)(unsafe.Add(a, uint32(l9)))
	bI = float64(0)
	if base.F64_gt(bH, bI)|base.F64_lt(bH, bI) != 1 {
		goto o
	}
aC:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e6
	l = b + 464
	cM = m.G0
	i = cM - 32
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 2
	a1 = int64(*(*uint32)(unsafe.Add(a, uint32(l)+8)))
	if a1 == 1 {
		goto aD
	}
	bL = float64(0)
aE:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = bL
	if a1 != 1 {
		goto aF
	}
	bM = *(*float64)(unsafe.Add(a, uint32(l)))
	u = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = u
	e7 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(i))) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = e9
	ap = Fn10151(m, i+16, i)
	a = m.M
	if ap != 2 {
		j = ap
		goto e
	}
	cN = base.B2i32(base.I32_wrap_i64(u) == 2)
	if base.I32_wrap_i64(u) == 2 {
		goto aG
	}
	E = bM
aH:
	if base.I32_wrap_i64(u) == 2 {
		goto aI
	}
	a2 = u
aJ:
	K = base.I32_wrap_i64(a2)
	aq = K & -129
	if aq != 67 {
		goto K
	}
	if K != 1 {
		goto K
	}
	if base.F64_eq(E, float64(0)) != 0 {
		goto L
	}
	j = 0
e:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 2
	if j != 0 {
		goto aK
	}
	bN = float64(1)
aL:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = bN
aF:
	m.G0 = i + 32
	it = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	if base.F64_ne(it, float64(0)) != 0 {
		goto f
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = a4
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = B
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fb
	Fn9870(m, b+2000, b+448, b+432, b+416)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	if 1 < uint64(a5+-1) {
		goto aM
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	bP = float64(0)
	if base.F64_gt(bO, bP)|base.F64_lt(bO, bP) == 1 {
		goto M
	}
f:
	a7 = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	if 1 < uint64(a7+-1) {
		goto aN
	}
	bS = *(*float64)(unsafe.Add(a, uint32(l11)))
	bT = float64(0)
	if base.F64_gt(bS, bT)|base.F64_lt(bS, bT) == 1 {
		goto N
	}
O:
	fu = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fx
	Fn10157(m, b+4336, b+288, 125520, 3049296)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = U
	fy = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fF
	Fn9933(m, b+4336, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
k:
	if aT == 1 {
		a9 = A
		goto aO
	}
	fG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fH
	Fn9067(m, b+4336, b+48)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = fJ
	fK = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	a9 = fK
aO:
	if base.I32_wrap_i64(a9) != 4 {
		goto aP
	}
	ba = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ba
	bb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bb
	Fn9085(m, b+1936, b+32)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	fL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b))) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fO
	Fn9070(m, b+4336, 0, b+16, b)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = fP
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bc
	fQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = fQ
	G = f
	goto n
aj:
	if base.I32_wrap_i64(h) != 1 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(v) != 95 {
		goto l
	}
	goto B
av:
	if A == 1 {
		ak = l3
		goto aQ
	}
	en = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eo
	Fn9067(m, b+4336, b+624)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	ak = b + 4336
aQ:
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 1
	in = *(*float64)(unsafe.Add(a, uint32(ak)))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_add(in, float64(-1))
	goto aw
i:
	eq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = et
	Fn9869(m, b+2224, b+576, b+560)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto ax
ay:
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aW
	aX = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aX
	ew = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ex = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ew
	Fn9558(m, b+4336, b+544, b+528)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ez
	goto az
j:
	eB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eE
	Fn9869(m, b+4336, b+512, b+496)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = eG
	goto aA
o:
	aZ = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	if 1 < uint64(aZ+-1) {
		goto aR
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(l11)))
	bK = float64(0)
	if base.F64_gt(bJ, bK)|base.F64_lt(bJ, bK) == 1 {
		goto P
	}
Q:
	eT = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eW
	Fn10157(m, b+4336, b+144, 125448, 3049224)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	eX = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e4
	Fn9933(m, b+4336, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto k
aB:
	if aY == 0 {
		goto o
	}
	eH = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eI
	cF = Fn10003(m, b+480)
	a = m.M
	if cF != 0 {
		goto aC
	}
	goto o
P:
	eL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = eM
	an = 2
	Fn9120(m, b+4336, an)
	a = m.M
	eN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = eO
	ir = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	k = d + base.I32_trunc_sat_f64_u(ir)
	cH = 7
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(cH)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 0
	is = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = is
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(eP)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(an)
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	if ao != 0 {
		goto aS
	}
	cI = Fn10115(m, 265976)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(cI)
	a0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a0
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eS
	Fn9394(m, b+4336, b+176, 2212008, b+160)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	e = b + 2224
	goto b
aR:
	if aZ == 0 {
		goto Q
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l11)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eK
	cG = Fn10003(m, b+192)
	a = m.M
	if cG == 0 {
		goto Q
	}
	goto P
aS:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(ao)
	e = b + 2224
	goto b
aD:
	bL = float64(1)
	goto aE
aG:
	E = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bM))
	goto aH
L:
	ar = base.I32_trunc_sat_f64_u(E)
	if ar != 0 {
		goto aT
	}
	j = 1
	goto e
K:
	L = 0
	if K != 1 {
		j = L
		goto e
	}
	if aq != 67 {
		j = L
		goto e
	}
	if base.F64_ne(E, float64(0)) != 0 {
		j = L
		goto e
	}
	goto L
aI:
	a2 = 1
	goto aJ
aT:
	cO = 0
	cP = *(*int32)(unsafe.Add(a, _consts[0]))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP+ar)))
	j = base.B2i32(cQ == cO)
	goto e
aK:
	bN = float64(0)
	goto aL
M:
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fh
	Fn9886(m, b+1968, b+384, b+368)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	if 1 < uint64(a6+-1) {
		goto aU
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	bR = float64(0)
	if base.F64_gt(bQ, bR)|base.F64_lt(bQ, bR) == 1 {
		goto f
	}
	goto k
aM:
	if a5 == 0 {
		goto f
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fd
	cS = Fn10003(m, b+400)
	a = m.M
	if cS == 0 {
		goto f
	}
	goto M
aU:
	if a6 == 0 {
		goto k
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fj
	cU = Fn10003(m, b+352)
	a = m.M
	if cU == 0 {
		goto k
	}
	goto f
N:
	fm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = fn
	as = 2
	Fn9120(m, b+4336, as)
	a = m.M
	fo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = fp
	iu = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	n = d + base.I32_trunc_sat_f64_u(iu)
	cW = 7
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(cW)
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 0
	iv = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = iv
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(fq)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(as)
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	if at != 0 {
		goto aV
	}
	cX = Fn10115(m, 266008)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(cX)
	a8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a8
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ft
	Fn9394(m, b+4336, b+320, 2212080, b+304)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	e = b + 2224
	goto b
aN:
	if a7 == 0 {
		goto O
	}
	fk = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l11)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fl
	cV = Fn10003(m, b+336)
	a = m.M
	if cV == 0 {
		goto O
	}
	goto N
aV:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(at)
	e = b + 2224
	goto b
aP:
	iw = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_add(iw, float64(1))
	bd = 1
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bd
	fR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = fR
	G = f
	goto n
C:
	if base.I32_wrap_i64(h) != 4 {
		goto aW
	}
	bf = 4636526185122103296
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bf
	bg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bg
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bg
	Fn9070(m, b+4336, 1, b+1504, b+1488)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = f0
	iy = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	bW = iy
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_add(bW, float64(10))
	goto m
ak:
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fW
	c4 = Fn10149(m, b+1552, b+1536)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if 1 < uint32(c4) {
		goto al
	}
	goto C
aW:
	if h == 1 {
		bU = v
		goto aY
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = f2
	Fn9067(m, b+4336, b+1520)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	iz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	bU = iz
aY:
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 1
	bV = base.F64_add(bU, float64(-97))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = bV
	bW = bV
	goto aX
D:
	if base.I32_wrap_i64(h) != 4 {
		goto aZ
	}
	bi = 4634274385308418048
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bi
	bj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bj
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bj
	Fn9070(m, b+4336, 1, b+1424, b+1408)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = gb
	iB = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	bZ = iB
a0:
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_add(bZ, float64(10))
	goto m
am:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = f7
	c8 = Fn10149(m, b+1472, b+1456)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if 1 < uint32(c8) {
		goto an
	}
	goto D
aZ:
	if h == 1 {
		bX = v
		goto a1
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gd
	Fn9067(m, b+4336, b+1440)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	iC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	bX = iC
a1:
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 1
	bY = base.F64_add(bX, float64(-65))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = bY
	bZ = bY
	goto a0
E:
	if base.I32_wrap_i64(h) != 4 {
		goto a2
	}
	bm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bm
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = gk
	bn = 4631952216750555136
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bm
	Fn9070(m, b+2208, 1, b+1312, b+1296)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
a3:
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gp
	goto m
ao:
	if bl == 0 {
		goto F
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gi
	dd = Fn10003(m, b+1344)
	a = m.M
	if dd == 0 {
		goto F
	}
	goto E
a2:
	if h == 1 {
		b2 = v
		goto a4
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gm
	Fn9067(m, b+4336, b+1328)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	iE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	b2 = iE
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_add(b2, float64(-48))
	goto a3
H:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = 4621256167635550208
	bo = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = bo
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	if gw != bo {
		goto a5
	}
	iH = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	if base.F64_le(iH, float64(9)) != 0 {
		goto R
	}
a6:
	br = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if 1 < uint64(br+-1) {
		goto a7
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(l8)))
	b6 = float64(0)
	if base.F64_gt(b5, b6)|base.F64_lt(b5, b6) != 1 {
		goto g
	}
a8:
	b7 = float64(1)
a9:
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = 0
	F = b7
	goto I
G:
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gv
	dg = Fn10149(m, b+1280, b+1264)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if 1 < uint32(dg) {
		F = f
		goto I
	}
	goto H
R:
	bp = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	if 1 < uint64(bp+-1) {
		goto ba
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(l11)))
	b4 = float64(0)
	if base.F64_gt(b3, b4)|base.F64_lt(b3, b4) == 1 {
		goto S
	}
T:
	gL = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gO
	Fn10157(m, b+4336, b+1168, 125584, 3049368)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = W
	gP = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gY
	Fn9924(m, b+4336, b+1152, b+1136, b+1120, b+1104, b+1088, b+1072)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	b7 = f
	goto a9
a5:
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gA
	di = Fn10149(m, b+1248, b+1232)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if 0 < di {
		goto a6
	}
	goto R
S:
	gD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = gE
	au = 2
	Fn9120(m, b+4336, au)
	a = m.M
	gF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = gG
	iI = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	o = d + base.I32_trunc_sat_f64_u(iI)
	dl = 7
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(dl)
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = 0
	iJ = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	*(*float64)(unsafe.Add(a, uint32(o)+32)) = iJ
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*uint8)(unsafe.Add(a, uint32(o)+17)) = uint8(gH)
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(au)
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	if av != 0 {
		goto bb
	}
	dm = Fn10115(m, 266040)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(dm)
	bq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bq
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gK
	Fn9394(m, b+4336, b+1200, 2212152, b+1184)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	e = b + 2224
	goto b
ba:
	if bp == 0 {
		goto T
	}
	gB = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l11)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gC
	dk = Fn10003(m, b+1216)
	a = m.M
	if dk == 0 {
		goto T
	}
	goto S
bb:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(av)
	e = b + 2224
	goto b
a7:
	if br == 0 {
		goto g
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = g0
	dq = Fn10003(m, b+1056)
	a = m.M
	if dq == 0 {
		goto g
	}
	goto a8
aq:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	iK = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_add(iK, float64(1))
	goto ar
at:
	if bw == 1 {
		aw = b + 2128
		goto bc
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hk
	Fn9067(m, b+4336, b+720)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	aw = b + 4336
bc:
	iL = *(*float64)(unsafe.Add(a, uint32(aw)))
	if r == 1 {
		ax = l6
		goto bd
	}
	hl = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hm
	Fn9067(m, b+1776, b+704)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	ax = b + 1776
bd:
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 1
	iM = *(*float64)(unsafe.Add(a, uint32(ax)))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_mul(iL, iM)
	ay = 1
	goto au
J:
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hr
	Fn9558(m, b+2128, b+656, b+640)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	G = F
	goto n
U:
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = h3
	aF = 2
	Fn9120(m, b+4336, aF)
	a = m.M
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = h5
	iU = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	q = Q + base.I32_trunc_sat_f64_u(iU)
	iV = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	*(*float64)(unsafe.Add(a, uint32(q)+24)) = iV
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(h6)
	iW = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	*(*float64)(unsafe.Add(a, uint32(q)+32)) = iW
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*uint8)(unsafe.Add(a, uint32(q)+17)) = uint8(h7)
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(aF)
	aG = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[71])))
	if aG != 0 {
		goto be
	}
	dI = Fn10115(m, 266104)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(dI)
	bF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bF
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ia
	Fn9394(m, b+4336, b+816, 2212296, b+800)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	e = b + 2208
	goto b
d:
	if t == y {
		goto V
	}
	if t != 7 {
		goto bf
	}
	iP = *(*float64)(unsafe.Add(a, uint32(l7)))
	if base.I32_trunc_sat_f64_u(iP) == 0 {
		goto V
	}
bf:
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(bA) == 4 {
		goto bg
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if bB&4294967295 != 4 {
		goto bh
	}
bg:
	hA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hD
	Fn9070(m, b+4336, 1, b+944, b+928)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = hF
bi:
	bC = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	ca = *(*float64)(unsafe.Add(a, uint32(l7)))
	cb = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if bD != 1 {
		goto bj
	}
	x = base.B2i32(bC != 1) | base.F64_ne(cb, ca)
p:
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	if x != 0 {
		g = P
		goto c
	}
	cc = float64(0)
	if base.F64_gt(f, cc)|base.F64_lt(f, cc) != 0 {
		g = P
		goto c
	}
	Q = P
	goto U
ag:
	az = base.I32_wrap_i64(by)
	N = base.I32_wrap_i64(bz)
	if N&-129 != 67 {
		goto bk
	}
	if az&-129 == 67 {
		goto bl
	}
bk:
	if N != az {
		goto d
	}
	if N != 4 {
		goto bm
	}
	hs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = hv
	dy = Fn10146(m, b+1040, b+1024)
	a = m.M
	if dy != 0 {
		goto d
	}
	g = d
	goto c
bl:
	hw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = hz
	dz = Fn10130(m, b+1008, b+992)
	a = m.M
	if dz != 0 {
		g = d
		goto c
	}
	goto d
bm:
	if base.I32_trunc_sat_f64_u(b8) != base.I32_trunc_sat_f64_u(b9) {
		goto d
	}
	g = d
	goto c
V:
	cd = float64(0)
	if base.F64_gt(f, cd)|base.F64_lt(f, cd) != 1 {
		Q = d
		goto U
	}
	g = d
	goto c
bh:
	if bA == 1 {
		aA = l3
		goto bn
	}
	hG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = hH
	Fn9067(m, b+4336, b+976)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	aA = b + 4336
bn:
	iQ = *(*float64)(unsafe.Add(a, uint32(aA)))
	if bB == 1 {
		aB = b + 2272
		goto bo
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hJ
	Fn9067(m, b+1776, b+960)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	aB = b + 1776
bo:
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 1
	iR = *(*float64)(unsafe.Add(a, uint32(aB)))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_sub(iQ, iR)
	goto bi
bj:
	aC = base.I32_wrap_i64(bC)
	O = base.I32_wrap_i64(bD)
	if O&-129 != 67 {
		goto bp
	}
	if aC&-129 == 67 {
		hK = *(*int64)(unsafe.Add(a, uint32(b)+2248))
		*(*int64)(unsafe.Add(a, uint32(b)+888)) = hK
		hL = *(*int64)(unsafe.Add(a, uint32(b)+2240))
		*(*int64)(unsafe.Add(a, uint32(b)+880)) = hL
		hM = *(*int64)(unsafe.Add(a, uint32(l7)))
		*(*int64)(unsafe.Add(a, uint32(b)+864)) = hM
		hN = *(*int64)(unsafe.Add(a, uint32(l7)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+872)) = hN
		dD = Fn10130(m, b+880, b+864)
		a = m.M
		x = base.B2i32(dD == 0)
		goto p
	}
bp:
	if O != aC {
		g = d
		goto c
	}
	if O == 4 {
		hO = *(*int64)(unsafe.Add(a, uint32(b)+2248))
		*(*int64)(unsafe.Add(a, uint32(b)+920)) = hO
		hP = *(*int64)(unsafe.Add(a, uint32(b)+2240))
		*(*int64)(unsafe.Add(a, uint32(b)+912)) = hP
		hQ = *(*int64)(unsafe.Add(a, uint32(l7)))
		*(*int64)(unsafe.Add(a, uint32(b)+896)) = hQ
		hR = *(*int64)(unsafe.Add(a, uint32(l7)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+904)) = hR
		dE = Fn10146(m, b+912, b+896)
		a = m.M
		x = base.B2i32(dE != 0)
		goto p
	}
	x = base.B2i32(base.I32_trunc_sat_f64_u(cb) != base.I32_trunc_sat_f64_u(ca))
	goto p
ah:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(aE)
	e = b + 2224
	goto b
be:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(aG)
	e = b + 2208
	goto b
}
func Fn9990(m *base.Module, l0 int32) {
	Fn9843(m)
	Fn8702(m, l0)
	base.Wasm_trap_unreachable()
	for {
	}
}
