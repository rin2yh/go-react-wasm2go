package p144

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p143"
	"unsafe"
)

func Fn2556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var cf, b, cg, ch, ci, K, c, al, cj, ck, cl, cm, e, am, cn, an int32
	var f, co, g, L, cp, ao, ap, aq, cq, cr, ar, h, cs, i, N, ct int32
	var as, at, au, cu, cv, av, j, cw, k, O, cx, aw, ax, ay, cy, cz int32
	var cA, cB, az, l, cC, n, P, cD, aA, aB, aC, cE, cF, aD, o, cG int32
	var p, Q, cH, aE, aF, aG, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var aH, q, cS, r, R, cT, aI, aJ, aK, cU, cV, cW, cX, cY, cZ, aL int32
	var s, c0, t, S, c1, aM, aN, aO, c2, c3, aP, u, c4, v, T, c5 int32
	var aQ, aR, aS, c6, c7, w, c8, c9, aT, da, db, dc, dd, de, df, aU int32
	var x, dg, y, U, dh, aV, aW, aX, di, dj, aY, z, dk, A, V, dl int32
	var aZ, a0, a1, dm, dn, B, do, a2, dp, dq, dr, ds, dt, a3, C, du int32
	var D, W, dv, a4, a5, a6, dw, dx, dy, a7, E, dz, F, X, dA, a8 int32
	var a9, ba, dB, dC, G, H, bb, dD, bc, I, dE, J, Y, dF, bd, be int32
	var bf, dG, dH, dI, dJ, dK, dL int32
	var d, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0 int64
	var bg, bh, d1, d2, d3, d4, d5, d6, d7, d8, Z, aa, d9, ea, eb, ec int64
	var ed, ee, ef, eg, eh, ei, ej, ek, el, em, ab, ac, bi, bj, en, eo int64
	var bk, ep, eq, bl, er, es, et, eu, ev, ew, bm, bn, ex, ey, ez, eA int64
	var eB, eC, bo, bp, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO int64
	var eP, eQ, bq, eR, br, eS, eT, bs, eU, eV, bt, bu, eW, eX, bv, eY int64
	var eZ, e0, e1, e2, e3, e4, e5, ad, ae, bw, bx, e6, e7, by, e8, e9 int64
	var fa, fb, fc, fd, bz, bA, fe, ff, fg, fh, fi, fj, bB, bC, bD, fk int64
	var fl, fm, fn, fo, bE, bF, bG, fp, fq, fr, fs, ft, fu, fv, fw, fx int64
	var fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN int64
	var bH, bI, bJ, fO, fP, fQ, fR, fS, fT, fU, bK, bL, fV, fW, fX, fY int64
	var fZ, bM, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, bN int64
	var bO, gd, ge, gf, gg, gh, gi, gj, gk, af, ag, bP, bQ, gl, gm, gn int64
	var gp, bR, bS, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, ah int64
	var ai, bT, bU, gC, gD, gE, gF, gG, gH, gI, gJ, bV, gK, gL, gM, gN int64
	var gO, gP, gQ, gR, gS, gT, gU, aj, ak, bW, bX, gV, gW, bY, gX, gY int64
	var gZ, g0 int64
	var bZ, b0, g1, g2, g3, g4, g5, g6, b1, b2, b3, b4, g7, g8, g9, ha float64
	var hb, b5, b6, b7, b8, b9, ca, hc, hd, cb, cc, he, hf, hg, hh, hi float64
	var hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, cd, ce float64
	cf = m.G0
	b = cf - 3888
	m.G0 = b
	if 33030144 <= uint32(b+1840) {
		goto h
	}
	cg = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cg-(b+1840)) < 131073 {
		goto h
	}
	Fn8678(m, b+1840)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
h:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = d
	ci = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if ci != 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l6))) = 0
A:
	dM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dN
	K = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	al = Fn10106(m, K, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+al))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(al)
	cj = *(*int32)(unsafe.Add(a, uint32(b)+1832))
	if cj == K {
		goto B
	}
	dO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dR
	Fn9166(m, b+1792, b+1376, 143416, b+1360, 3420600, 1)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cl == 0 {
		goto C
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	dT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dW
	Fn9166(m, b+1824, b+1344, 139696, b+1328, 3420672, 1)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	e = c + l1
	am = c + base.I32_trunc_sat_f64_u(bZ)
	cn = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	b0 = base.F64_convert_i32_u(l1)
i:
	an = 0
	g1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dX == 7 {
		goto D
	}
	f = an
E:
	if f == 0 {
		g = an
		goto F
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = co
F:
	if g == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+3420744+g<<2&28)))
	if int32(uint32(L)>>16) != g {
		goto j
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	ao = c + cp
	ap = L & 65535
	aq = ap << 3
	dY = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dY
	g2 = *(*float64)(unsafe.Add(a, uint32(ao+aq+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = g2
G:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bg
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = d2
	Fn9881(m, b+1776, b+1296, b+1280)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = d4
	ar = 0
	g3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d5 == 7 {
		goto H
	}
	h = ar
I:
	if h == 0 {
		i = ar
		goto J
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = cs
J:
	if i == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+3420816+i<<2&28)))
	if int32(uint32(N)>>16) != i {
		goto k
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	as = c + ct
	at = N & 65535
	au = at << 3
	d6 = int64(*(*uint8)(unsafe.Add(a, uint32(as+at+au&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = d6
	g4 = *(*float64)(unsafe.Add(a, uint32(as+au+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = g4
K:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = Z
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ea = *(*int64)(unsafe.Add(a, uint32(l2)))
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = d9
	ed = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ee
	Fn9876(m, b+1600, b+1248, b+1232, b+1216, b+1200)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ei
	av = 0
	g5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ej = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ej == 7 {
		goto L
	}
	j = av
M:
	if j == 0 {
		k = av
		goto N
	}
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = cw
N:
	if k == 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+3420888+k<<2&28)))
	if int32(uint32(O)>>16) != k {
		goto l
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	aw = c + cx
	ax = O & 65535
	ay = ax << 3
	ek = int64(*(*uint8)(unsafe.Add(a, uint32(aw+ax+ay&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ek
	g6 = *(*float64)(unsafe.Add(a, uint32(aw+ay+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = g6
O:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ab
	bi = 4628855992006737920
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bi
	bj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ab
	en = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = en
	Fn9870(m, b+1584, b+1168, b+1152, b+1136)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	if 1 < uint64(bk+-1) {
		goto P
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	b2 = float64(0)
	if base.F64_gt(b1, b2)|base.F64_lt(b1, b2) != 1 {
		goto d
	}
Q:
	bl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(bl+-1) {
		goto R
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(l4)))
	b4 = float64(0)
	if base.F64_gt(b3, b4)|base.F64_lt(b3, b4) == 1 {
		goto m
	}
n:
	aD = 0
	g9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ez = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ez == 7 {
		goto S
	}
	o = aD
T:
	if o == 0 {
		p = aD
		goto U
	}
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = cG
U:
	if p == 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+3421032+p<<2&28)))
	if int32(uint32(Q)>>16) != p {
		goto o
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	aE = c + cH
	aF = Q & 65535
	aG = aF << 3
	eA = int64(*(*uint8)(unsafe.Add(a, uint32(aE+aF+aG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eA
	ha = *(*float64)(unsafe.Add(a, uint32(aE+aG+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = ha
V:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bo
	eD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eE
	Fn9881(m, b+1600, b+1024, b+1008)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eG
W:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eI
X:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+1832))
	if cK == 0 {
		goto Y
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eM
	Fn9166(m, b+1600, b+992, 127168, b+976, 3421104, 1)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eQ
	Fn10157(m, b+1600, b+960, 127168, 3421176)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bq
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eR
	if base.I32_wrap_i64(bq) != 7 {
		goto b
	}
	hb = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	if base.I32_trunc_sat_f64_u(hb) != 0 {
		goto b
	}
	br = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(br+-1) {
		goto Z
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(l6)))
	b6 = float64(0)
	if base.F64_gt(b5, b6)|base.F64_lt(b5, b6) != 1 {
		goto e
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = dS
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = bZ
	ds = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if ds == 0 {
		goto aa
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bN
	Fn10157(m, b+1760, b+336, 111680, 3422040)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gg
	a3 = 0
	hr = *(*float64)(unsafe.Add(a, uint32(l2)))
	gh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gh == 7 {
		goto ab
	}
	C = a3
ac:
	if C == 0 {
		D = a3
		goto ad
	}
	du = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = du
ad:
	if D == 0 {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+3422112+D<<2&28)))
	if int32(uint32(W)>>16) != D {
		goto p
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	a4 = c + dv
	a5 = W & 65535
	a6 = a5 << 3
	gi = int64(*(*uint8)(unsafe.Add(a, uint32(a4+a5+a6&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gi
	hs = *(*float64)(unsafe.Add(a, uint32(a4+a6+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = hs
ae:
	af = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = af
	bP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bP
	bQ = 4682107539163185152
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ag
	gl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bP
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gp
	Fn9876(m, b+1600, b+304, b+288, b+272, b+256)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bS
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bR
	Fn9870(m, b+1600, b+240, b+224, b+208)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gv
af:
	gP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gQ
	bc = 0
	hv = *(*float64)(unsafe.Add(a, uint32(l2)))
	gR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gR == 7 {
		goto ag
	}
	I = bc
ah:
	if I == 0 {
		J = bc
		goto ai
	}
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(c+I)+6)))
	J = dE
ai:
	if J == 0 {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+3422256+J<<2&28)))
	if int32(uint32(Y)>>16) != J {
		goto q
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c+I)+12))
	bd = c + dF
	be = Y & 65535
	bf = be << 3
	gS = int64(*(*uint8)(unsafe.Add(a, uint32(bd+be+bf&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gS
	hw = *(*float64)(unsafe.Add(a, uint32(bd+bf+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = hw
aj:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aj
	bW = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bW
	bX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	gV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gV
	Fn9870(m, b+1408, b+48, b+32, b+16)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if 1 < uint64(bY+-1) {
		goto ak
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	ce = float64(0)
	if base.F64_gt(cd, ce)|base.F64_lt(cd, ce) == 1 {
		goto i
	}
f:
	gZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g0
	m.G0 = b + 3888
	return
a:
	return
B:
	Fn10017(m, 42, 96824)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn10017(m, 42, 96824)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn10017(m, 42, 96824)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	f = base.I32_trunc_sat_f64_u(g1)
	goto E
j:
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = d0
	Fn9162(m, b+1600, b+1312, 244960, 3420744)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto G
H:
	h = base.I32_trunc_sat_f64_u(g3)
	goto I
k:
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d8
	Fn9162(m, b+1600, b+1264, 280856, 3420816)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto K
L:
	j = base.I32_trunc_sat_f64_u(g5)
	goto M
l:
	el = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = em
	Fn9162(m, b+1600, b+1184, 264544, 3420888)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto O
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = 0
	goto X
P:
	if bk == 0 {
		goto d
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eq
	cA = Fn10003(m, b+1120)
	a = m.M
	if cA != 0 {
		goto Q
	}
	goto d
m:
	az = 0
	g7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	et = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if et == 7 {
		goto al
	}
	l = az
am:
	if l == 0 {
		n = az
		goto an
	}
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = cC
an:
	if n == 0 {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+3420960+n<<2&28)))
	if int32(uint32(P)>>16) != n {
		goto r
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	aA = c + cD
	aB = P & 65535
	aC = aB << 3
	eu = int64(*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eu
	g8 = *(*float64)(unsafe.Add(a, uint32(aA+aC+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = g8
ao:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bm
	ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ey
	Fn9881(m, b+1728, b+1072, b+1056)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto W
R:
	if bl == 0 {
		goto n
	}
	er = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = es
	cB = Fn10003(m, b+1104)
	a = m.M
	if cB == 0 {
		goto n
	}
	goto m
al:
	l = base.I32_trunc_sat_f64_u(g7)
	goto am
r:
	ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ew
	Fn9162(m, b+1600, b+1088, 289832, 3420960)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto ao
S:
	o = base.I32_trunc_sat_f64_u(g9)
	goto T
o:
	eB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eC
	Fn9162(m, b+1600, b+1040, 269568, 3421032)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto V
e:
	bs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(bs+-1) {
		goto ap
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(l4)))
	b8 = float64(0)
	if base.F64_gt(b7, b8)|base.F64_lt(b7, b8) == 1 {
		goto s
	}
c:
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fb
	Fn10157(m, b+1808, b+784, 111736, 3421320)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fd
	Fn10157(m, b+1600, b+768, 97528, 3421392)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bz
	cZ = Fn10129(m, b+752, 102208, 10)
	a = m.M
	if cZ != 0 {
		goto aq
	}
	fe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ff
	aL = 0
	he = *(*float64)(unsafe.Add(a, uint32(l2)))
	fg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fg == 7 {
		goto ar
	}
	s = aL
as:
	if s == 0 {
		t = aL
		goto at
	}
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = c0
at:
	if t == 0 {
		goto t
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+3421464+t<<2&28)))
	if int32(uint32(S)>>16) != t {
		goto t
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aM = c + c1
	aN = S & 65535
	aO = aN << 3
	fh = int64(*(*uint8)(unsafe.Add(a, uint32(aM+aN+aO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fh
	hf = *(*float64)(unsafe.Add(a, uint32(aM+aO+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = hf
au:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bB
	hg = *(*float64)(unsafe.Add(a, uint32(e)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = b0
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(e)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bD
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fk
	Fn10157(m, b+1680, b+496, 234368, 3421536)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	aP = 0
	hh = *(*float64)(unsafe.Add(a, uint32(l2)))
	fl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fl == 7 {
		goto av
	}
	u = aP
aw:
	if u == 0 {
		v = aP
		goto ax
	}
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = c4
ax:
	if v == 0 {
		goto u
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+3421608+v<<2&28)))
	if int32(uint32(T)>>16) != v {
		goto u
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aQ = c + c5
	aR = T & 65535
	aS = aR << 3
	fm = int64(*(*uint8)(unsafe.Add(a, uint32(aQ+aR+aS&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fm
	hi = *(*float64)(unsafe.Add(a, uint32(aQ+aS+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = hi
ay:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bE
	Fn10157(m, b+1648, b+464, 245768, 3421680)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	Fn9120(m, b+1632, 2)
	a = m.M
	hj = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	w = c + base.I32_trunc_sat_f64_u(hj)
	c8 = 195
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(c8)
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = 4688810711801921536
	c9 = 1
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(c9)
	aT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	if aT != 0 {
		goto az
	}
	da = Fn10115(m, 294968)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(da)
	bG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bG
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fr
	Fn9394(m, b+1600, b+448, 2221728, b+432)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
aA:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fv = *(*int64)(unsafe.Add(a, uint32(l2)))
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fu
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fB
	Fn9933(m, b+1600, b+416, b+400, b+384, b+368, b+352)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto b
Z:
	if br == 0 {
		goto e
	}
	eS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eT
	cN = Fn10003(m, b+944)
	a = m.M
	if cN != 0 {
		goto b
	}
	goto e
s:
	cP = *(*int32)(unsafe.Add(a, uint32(am)))
	if cP != 0 {
		goto c
	}
	bt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bt
	bu = 4633359591634108416
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bu
	eW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bt
	Fn9906(m, b+1552, b+912, b+896)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if 1 < uint64(bv+-1) {
		goto aB
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	ca = float64(0)
	if base.F64_gt(b9, ca)|base.F64_lt(b9, ca) != 1 {
		goto g
	}
	goto b
ap:
	if bs == 0 {
		goto c
	}
	eU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eV
	cO = Fn10003(m, b+928)
	a = m.M
	if cO == 0 {
		goto c
	}
	goto s
g:
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = e1
	aH = 0
	hc = *(*float64)(unsafe.Add(a, uint32(l2)))
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e2 == 7 {
		goto aC
	}
	q = aH
aD:
	if q == 0 {
		r = aH
		goto aE
	}
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = cS
aE:
	if r == 0 {
		goto v
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+3421248+r<<2&28)))
	if int32(uint32(R)>>16) != r {
		goto v
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	aI = c + cT
	aJ = R & 65535
	aK = aJ << 3
	e3 = int64(*(*uint8)(unsafe.Add(a, uint32(aI+aJ+aK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = e3
	hd = *(*float64)(unsafe.Add(a, uint32(aI+aK+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = hd
aF:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ad
	bw = 4636948397587169280
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bw
	bx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ad
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e6
	Fn9870(m, b+1520, b+848, b+832, b+816)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	if 1 < uint64(by+-1) {
		goto aG
	}
	cb = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	cc = float64(0)
	if base.F64_gt(cb, cc)|base.F64_lt(cb, cc) != 1 {
		goto c
	}
	goto b
aB:
	if bv == 0 {
		goto g
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eZ
	cR = Fn10003(m, b+880)
	a = m.M
	if cR != 0 {
		goto b
	}
	goto g
aC:
	q = base.I32_trunc_sat_f64_u(hc)
	goto aD
v:
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e5
	Fn9162(m, b+1600, b+864, 267832, 3421248)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto aF
aG:
	if by == 0 {
		goto c
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = e9
	cW = Fn10003(m, b+800)
	a = m.M
	if cW != 0 {
		goto b
	}
	goto c
aq:
	fC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fD
	dd = Fn10129(m, b+736, 123784, 5)
	a = m.M
	if dd != 0 {
		goto w
	}
	fE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fF
	de = Fn10129(m, b+720, 143552, 5)
	a = m.M
	if de != 0 {
		goto w
	}
	fG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fH
	df = Fn10129(m, b+704, 143568, 11)
	a = m.M
	if df == 0 {
		goto b
	}
w:
	fI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fJ
	aU = 0
	hk = *(*float64)(unsafe.Add(a, uint32(l2)))
	fK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fK == 7 {
		goto aH
	}
	x = aU
aI:
	if x == 0 {
		y = aU
		goto aJ
	}
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = dg
aJ:
	if y == 0 {
		goto x
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+3421752+y<<2&28)))
	if int32(uint32(U)>>16) != y {
		goto x
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aV = c + dh
	aW = U & 65535
	aX = aW << 3
	fL = int64(*(*uint8)(unsafe.Add(a, uint32(aV+aW+aX&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fL
	hl = *(*float64)(unsafe.Add(a, uint32(aV+aX+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = hl
aK:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bH
	hm = *(*float64)(unsafe.Add(a, uint32(e)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = hm
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = b0
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(e)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bJ
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fO
	Fn10157(m, b+1600, b+672, 234368, 3421824)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fQ
	aY = 0
	hn = *(*float64)(unsafe.Add(a, uint32(l2)))
	fR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fR == 7 {
		goto aL
	}
	z = aY
aM:
	if z == 0 {
		A = aY
		goto aN
	}
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = dk
aN:
	if A == 0 {
		goto y
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+3421896+A<<2&28)))
	if int32(uint32(V)>>16) != A {
		goto y
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aZ = c + dl
	a0 = V & 65535
	a1 = a0 << 3
	fS = int64(*(*uint8)(unsafe.Add(a, uint32(aZ+a0+a1&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fS
	ho = *(*float64)(unsafe.Add(a, uint32(aZ+a1+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = ho
aO:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bK
	Fn10157(m, b+1600, b+640, 245768, 3421968)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fY
	Fn9120(m, b+1616, 2)
	a = m.M
	hp = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	B = c + base.I32_trunc_sat_f64_u(hp)
	hq = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	*(*float64)(unsafe.Add(a, uint32(B)+24)) = hq
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(B)+16)) = uint8(fZ)
	do = 1
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(do)
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	if a2 != 0 {
		goto aP
	}
	dp = Fn10115(m, 294992)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(dp)
	bM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bM
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f2
	Fn9394(m, b+1600, b+624, 2221800, b+608)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
aQ:
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f5
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gc
	Fn9933(m, b+1600, b+592, b+576, b+560, b+544, b+528)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto b
ar:
	s = base.I32_trunc_sat_f64_u(he)
	goto as
t:
	fi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fj
	Fn9162(m, b+1600, b+512, 245448, 3421464)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto au
av:
	u = base.I32_trunc_sat_f64_u(hh)
	goto aw
u:
	fn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fo
	Fn9162(m, b+1600, b+480, 245536, 3421608)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto ay
az:
	*(*uint16)(unsafe.Add(a, uint32(w)+6)) = uint16(aT)
	goto aA
aH:
	x = base.I32_trunc_sat_f64_u(hk)
	goto aI
x:
	fM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fN
	Fn9162(m, b+1600, b+688, 245448, 3421752)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto aK
aL:
	z = base.I32_trunc_sat_f64_u(hn)
	goto aM
y:
	fT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fU
	Fn9162(m, b+1600, b+656, 245536, 3421896)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto aO
aP:
	*(*uint16)(unsafe.Add(a, uint32(B)+6)) = uint16(a2)
	goto aQ
aa:
	gw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gx
	a7 = 0
	ht = *(*float64)(unsafe.Add(a, uint32(l2)))
	gy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gy == 7 {
		goto aR
	}
	E = a7
aS:
	if E == 0 {
		F = a7
		goto aT
	}
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = dz
aT:
	if F == 0 {
		goto z
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+3422184+F<<2&28)))
	if int32(uint32(X)>>16) != F {
		goto z
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	a8 = c + dA
	a9 = X & 65535
	ba = a9 << 3
	gz = int64(*(*uint8)(unsafe.Add(a, uint32(a8+a9+ba&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gz
	hu = *(*float64)(unsafe.Add(a, uint32(a8+ba+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = hu
aU:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ah
	bT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bT
	bU = 4682107539163185152
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	gC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bT
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gF
	Fn9876(m, b+1600, b+176, b+160, b+144, b+128)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gH
	G = Fn10049(m, cn, 72)
	a = m.M
	H = c + G
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = G + 16
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = bb
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gJ
	Fn10109(m, G, bb, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(G)
	bV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bV
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gM
	Fn9301(m, b+1600, b+96, b+80)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gO
	goto af
ab:
	C = base.I32_trunc_sat_f64_u(hr)
	goto ac
p:
	gj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gk
	Fn9162(m, b+1600, b+320, 245008, 3422112)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto ae
aR:
	E = base.I32_trunc_sat_f64_u(ht)
	goto aS
z:
	gA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gB
	Fn9162(m, b+1600, b+192, 245008, 3422184)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto aU
ag:
	I = base.I32_trunc_sat_f64_u(hv)
	goto ah
q:
	gT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gU
	Fn9162(m, b+1600, b+64, 264544, 3422256)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto aj
ak:
	if bY == 0 {
		goto f
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b))) = gY
	dI = Fn10003(m, b)
	a = m.M
	if dI != 0 {
		goto i
	}
	goto f
	goto f
}
func Fn3533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var bo, b, bp, bq, c, ae, br, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var af, ag, P, ah, f, ai, bB, bC, bD, bE, Q, bF, bG, bH, aj, bI int32
	var h, ak, al, p, am, R, bJ, bK, bL, bM, bN, bO, bP, B, bQ, an int32
	var F, bR, ao, bS, bT, bU, bV, bW, bX, ap, q, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, aq, j, b7, ar, b8, b9, ca, as, k, cb, at, cc int32
	var cd, G, H, au, ce, cf, av, l, cg, aw, ch, ci, cj, ck, cl, cm int32
	var cn, co, cp, cq, cr, cs, ct, cu, cv, ax, w, ay, cw, cx, cy, az int32
	var x, aA, cz, cA, I, J, aB, cB, cC, aC, y, aD, cD, cE, cF, cG int32
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var d, aE, cT, cU, cV, cW, cX, cY, cZ, aF, c0, c1, c2, c3, aG, aH int64
	var c4, c5, K, c6, c7, c8, c9, da, db, dc, dd, aI, aJ, de, df, dg int64
	var dh, r, di, S, aK, dj, dk, T, dl, dm, U, s, aL, aM, dn, do int64
	var i, dp, V, t, dq, W, aN, dr, ds, dt, du, dv, dw, dx, dy, dz int64
	var dA, dB, dC, dD, dE, dF, z, dG, dH, u, dI, dJ, aO, aP, dK, dL int64
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, v, dW, dX, dY, dZ, d0 int64
	var aQ, X, d1, aR, d2, d3, aS, L, d4, d5, Y, d6, d7, d8, d9, ea int64
	var eb, ec, ed, aT, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep int64
	var aU, eq, er, es, et, eu, aV, ev, ew, ex, ey, ez, eA, eB, eC, eD int64
	var eE, eF, eG, aW, eH, eI, eJ, eK, eL, eM, eN, eO, eP, Z, n, eQ int64
	var eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, aX, aY, e4 int64
	var e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, C, aZ, fh, fi int64
	var aa, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, a0, ft, fu, fv, fw int64
	var fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, a1, fH, fI, fJ, fK, fL int64
	var a2, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, a3, fY, fZ int64
	var f0, f1, f2, f3, f4, f5, f6, o, f7, f8, f9, ga, gb, gc, gd, ge int64
	var gf, gg, gh, gi, gj, gk, a4, a5, gl, gm, gn, gp, gq, gr, a6, a7 int64
	var gs, gt, gu, gv, gw, a8, gx, gy, N, gz, gA, gB, gC, gD, gE, gF int64
	var gG, gH, gI, a9 int64
	var gJ, ba, bb, bc, bd, gK, gL, be, gM, ab, ac, gN, bf, bg, g, gO float64
	var gP, bh, gQ, gR, D, gS, gT, e, A, bi, gU, gV, O, bj, gW, gX float64
	var gY, gZ, g0, g1, g2, g3, g4, g5, ad, g6, g7, E, bk, bl, g8, g9 float64
	var ha, hb, hc, hd, he, hf, hg, hh, hi, hj, bm, bn float64
	_, _ = b4, ct
	bo = m.G0
	b = bo - 4304
	m.G0 = b
	if 33030144 <= uint32(b+2224) {
		goto t
	}
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bp-(b+2224)) < 131073 {
		goto t
	}
	Fn8678(m, b+2224)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
t:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = d
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = c + l2
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(ae)+32)))
	gJ = *(*float64)(unsafe.Add(a, uint32(ae)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aE
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cT
	Fn10157(m, b+2176, b+1696, 128408, 2935896)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cV
	Fn10157(m, b+2160, b+1680, 97528, 2935968)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cZ
	Fn9878(m, b+2208, b+1664, b+1648)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	if 1 < uint64(aF+-1) {
		goto G
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	bb = float64(0)
	if base.F64_gt(ba, bb)|base.F64_lt(ba, bb) != 1 {
		goto h
	}
H:
	aH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(aH+-1) {
		goto I
	}
	bc = *(*float64)(unsafe.Add(a, uint32(l6)))
	bd = float64(0)
	if base.F64_gt(bc, bd)|base.F64_lt(bc, bd) == 1 {
		goto u
	}
i:
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aI
	gK = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	aJ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2216)))
	if aJ == 72 {
		goto J
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = df
	Fn9115(m, b+2192, b+1520)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dh
	Fn10116(m, b+1504)
	a = m.M
J:
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[5]))
	af = bA + 1170
	ag = base.I32_trunc_sat_f64_u(gK)
	P = c + ag
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	f = bz
b:
	if aJ != 72 {
		goto K
	}
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if ai <= f {
		goto j
	}
	if uint32(ai) <= uint32(f) {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(bB) <= uint32(f) {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(P)+4))
	r = *(*int64)(unsafe.Add(a, uint32(c+bC+f<<3)))
	if r == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(r) {
		goto L
	}
	ab = base.F64_reinterpret_i64(r)
	T = 1
v:
	h = f + 1
	g = ab
	i = T
k:
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = i
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dp
	V = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ak = base.I32_wrap_i64(V)
	if ak != 72 {
		goto M
	}
	if i != 1 {
		goto l
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto w
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto w
	}
	p = base.I32_trunc_sat_f64_u(g)
N:
	if 2147483646 < uint32(p) {
		goto x
	}
	if base.F64_ne(g, base.F64_convert_i32_u(p)) != 0 {
		goto x
	}
	gO = *(*float64)(unsafe.Add(a, uint32(l5)))
	am = base.I32_trunc_sat_f64_u(gO)
	R = c + am
	bJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(bJ) <= uint32(p) {
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(bK) <= uint32(p) {
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(R)+4))
	t = *(*int64)(unsafe.Add(a, uint32(c+bL+p<<3)))
	if t == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(t) {
		goto O
	}
	z = 1
	D = base.F64_reinterpret_i64(t)
	B = 1
m:
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = z
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dG
	Fn8719(m, b+4288, b+1216)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	gS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if base.F64_eq(gS, float64(0)) != 0 {
		goto P
	}
	an = base.I32_trunc_sat_f64_u(D)
	F = c + an
	bR = base.I32_wrap_i64(i)
	gT = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	ao = base.I32_wrap_i64(z)
	e = float64(0)
	u = dH
	A = gT
Q:
	if ao == 72 {
		goto R
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dJ
	Fn9872(m, b+4288, b+672)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aO
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bi
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aP
	if aO != aP {
		goto S
	}
	if base.F64_lt(e, bi) != 0 {
		goto y
	}
z:
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = u
	f = h
	goto b
a:
	return
e:
	m.G0 = b + 4304
	return
h:
	bv = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bv == 0 {
		goto T
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c3
	goto e
G:
	if aF == 0 {
		goto h
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = c1
	bu = Fn10003(m, b+1632)
	a = m.M
	if bu != 0 {
		goto H
	}
	goto h
T:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto e
u:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = K
	c6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = K
	c8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dd
	Fn9933(m, b+4288, b+1600, b+1584, b+1568, b+1552, b+1536)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto i
I:
	if aH == 0 {
		goto i
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = c5
	bw = Fn10003(m, b+1616)
	a = m.M
	if bw == 0 {
		goto i
	}
	goto u
j:
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if gu != 0 {
		goto U
	}
	hj = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	if base.I32_trunc_sat_f64_u(hj) == 0 {
		goto V
	}
U:
	Fn10117(m)
	a = m.M
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gw
	Fn9116(m, b+4288, b+1456)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
V:
	a8 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 1 < uint64(a8+-1) {
		goto W
	}
	bm = *(*float64)(unsafe.Add(a, uint32(l7)))
	bn = float64(0)
	if base.F64_gt(bm, bn)|base.F64_lt(bm, bn) == 1 {
		goto A
	}
n:
	cS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cS == 0 {
		goto X
	}
	gH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gI
	goto e
K:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dm
	Fn9207(m, b+4288, b+1488)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	gN = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	Q = c + base.I32_trunc_sat_f64_u(gN)
	bF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(bF) < 3 {
		goto o
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(bG) <= 2 {
		goto o
	}
	bH = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	s = *(*int64)(unsafe.Add(a, uint32(c+bH)+16))
	if s == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(s) {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = s
p:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	if 1 < uint64(aM+-1) {
		goto Z
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) != 1 {
		h = f
		g = ac
		i = U
		goto k
	}
	goto j
c:
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(ag)
	aK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aK
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dj
	Fn9424(m, b+4288, b+1344, f)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	gM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	ab = gM
	T = dk
	goto v
L:
	if r&4398046511104 == 0 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
	di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	gL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	be = gL
	S = di
ab:
	if base.I32_wrap_i64(S) != 0 {
		ab = be
		T = S
		goto v
	}
	goto c
aa:
	be = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	S = int64(uint64(r)>>43) & 255
	goto ab
o:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aL
	goto p
Y:
	if s&4398046511104 != 0 {
		aj = b + 1952
		*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto p
Z:
	if aM == 0 {
		h = f
		g = ac
		i = U
		goto k
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = do
	bI = Fn10003(m, b+1472)
	a = m.M
	if bI != 0 {
		goto j
	}
	h = f
	g = ac
	i = U
	goto k
q:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	gR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	z = dF
	D = gR
	B = 1
	goto m
l:
	dA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dD
	Fn9878(m, b+4288, b+1296, b+1280)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	gQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	z = dE
	D = gQ
	B = base.I32_wrap_i64(i)
	goto m
M:
	if ak&-129 != 67 {
		goto l
	}
	if i != 1 {
		goto l
	}
	dw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dz
	Fn9060(m, b+4288, b+1328, b+1312)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto q
w:
	if base.F64_gt(g, float64(0)) != 0 {
		goto ac
	}
	al = 0
ad:
	p = al
	goto N
ac:
	al = -1
	goto ad
x:
	ds = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dv
	Fn9878(m, b+4288, b+1264, b+1248)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto q
d:
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(am)
	aN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aN
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dr
	Fn9424(m, b+4288, b+1232, p)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto q
O:
	if t&4398046511104 == 0 {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
	dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	gP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	W = dq
	bh = gP
af:
	if base.I32_wrap_i64(W) != 0 {
		z = W
		D = bh
		B = 1
		goto m
	}
	goto d
ae:
	W = int64(uint64(t)>>43) & 255
	bh = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto af
P:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if 1 < uint64(aZ+-1) {
		goto ag
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	bl = float64(0)
	if base.F64_gt(bk, bl)|base.F64_lt(bk, bl) != 1 {
		f = h
		goto b
	}
ah:
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(l9)+8)))
	ct = base.B2i32(aa != 72)
	if aa != 72 {
		goto ai
	}
	g8 = *(*float64)(unsafe.Add(a, uint32(l9)))
	cu = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(g8))+12))
	if cu == 0 {
		goto aj
	}
	fj = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fm
	Fn10157(m, b+4288, b+1088, 111680, 2936256)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fn
	g9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = g9
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = fp
	ha = *(*float64)(unsafe.Add(a, uint32(l5)))
	ax = 2
	Fn9120(m, b+4288, ax)
	a = m.M
	fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = fr
	hb = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	w = c + base.I32_trunc_sat_f64_u(hb)
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(V)
	*(*float64)(unsafe.Add(a, uint32(w)+24)) = ha
	hc = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	*(*float64)(unsafe.Add(a, uint32(w)+32)) = hc
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*uint8)(unsafe.Add(a, uint32(w)+17)) = uint8(fs)
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	if ay != 0 {
		goto ak
	}
	cw = Fn10115(m, 214680)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(cw)
	a0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a0
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fv
	Fn9394(m, b+4288, b+1072, 2191488, b+1056)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
al:
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	fz = *(*int64)(unsafe.Add(a, uint32(l9)))
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fy
	Fn9870(m, b+4288, b+1040, b+1024, b+1008)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
B:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+2040))
	if cG == 6 {
		goto am
	}
	cH = Fn10113(m, af, l2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(cH)
am:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = o
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = o
	gb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gi
	Fn3533(m, b+4288, b+912, l2, b+896, b+880, b+864, b+848, b+832, b+816, b+800)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if aa != 72 {
		goto an
	}
	hi = *(*float64)(unsafe.Add(a, uint32(l9)))
	cJ = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(hi))+12))
	if cJ == 0 {
		goto ao
	}
	gj = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gk
	Fn10157(m, b+4288, b+736, 212544, 2936400)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a4
	gl = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gm
	Fn9881(m, b+4288, b+720, b+704)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	f = h
	goto b
C:
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = L
	if 1 < uint64(L+-1) {
		goto ap
	}
	bj = float64(0)
	if base.F64_gt(O, bj)|base.F64_lt(O, bj) == 1 {
		goto D
	}
	C = u
	E = A
f:
	e = base.F64_add(e, float64(1))
	u = C
	A = E
	goto Q
g:
	X = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = X
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = d1
	if base.I32_wrap_i64(X) != 0 {
		aS = X
		goto aq
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(an)
	aR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aR
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d2
	Fn9424(m, b+2096, b+528, q)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	aS = d3
aq:
	gV = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	L = aS
	O = gV
	goto C
r:
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aQ
	goto g
s:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	gU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	L = d0
	O = gU
	goto C
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = e
	if base.F64_gt(e, float64(-1)) == 0 {
		goto E
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto E
	}
	q = base.I32_trunc_sat_f64_u(e)
as:
	if 2147483646 < uint32(q) {
		goto F
	}
	if base.F64_ne(e, base.F64_convert_i32_u(q)) != 0 {
		goto F
	}
	bY = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(bY) <= uint32(q) {
		goto r
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(bZ) <= uint32(q) {
		goto r
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	v = *(*int64)(unsafe.Add(a, uint32(c+b0+q<<3)))
	if v == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(v) {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = v
	goto g
R:
	bX = *(*int32)(unsafe.Add(a, uint32(F)))
	if base.F64_lt(e, base.F64_convert_i32_u(bX)) != 0 {
		goto ar
	}
	goto z
y:
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = e
	if ao&-129 != 67 {
		goto au
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dR
	Fn9060(m, b+4288, b+592, b+576)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto s
S:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dN
	bT = Fn10149(m, b+656, b+640)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT != -1 {
		goto z
	}
	goto y
au:
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dV
	Fn9878(m, b+4288, b+624, b+608)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto s
E:
	if base.F64_gt(e, float64(0)) != 0 {
		goto av
	}
	ap = 0
aw:
	q = ap
	goto as
av:
	ap = -1
	goto aw
F:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dZ
	Fn9878(m, b+4288, b+560, b+544)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto s
at:
	if v&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto g
D:
	Y = int64(*(*uint32)(unsafe.Add(a, uint32(l9)+8)))
	b4 = base.B2i32(Y != 72)
	if Y != 72 {
		goto ax
	}
	gW = *(*float64)(unsafe.Add(a, uint32(l9)))
	b5 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(gW))+12))
	if b5 == 0 {
		goto ay
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d9
	Fn10157(m, b+4288, b+400, 111680, 2936040)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ea
	gX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = gX
	eb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ec
	aq = 3
	Fn9120(m, b+2048, aq)
	a = m.M
	gY = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	j = c + base.I32_trunc_sat_f64_u(gY)
	gZ = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = gZ
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(bR)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(ed)
	b7 = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(b7)
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = g
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = e
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	if ar != 0 {
		goto az
	}
	b8 = Fn10115(m, 214600)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(b8)
	aT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aT
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eg
	Fn9394(m, b+4288, b+384, 2191344, b+368)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
aA:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	ek = *(*int64)(unsafe.Add(a, uint32(l9)))
	el = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ej
	Fn9870(m, b+4288, b+352, b+336, b+320)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
aB:
	g2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ey
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = g2
aC:
	if base.I32_wrap_i64(u) == 6 {
		Z = u
		ad = A
		goto aD
	}
	ck = Fn10113(m, af, l2)
	a = m.M
	Z = 6
	ad = base.F64_convert_i32_u(ck)
aD:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = n
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	eU = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e1
	Fn3533(m, b+4288, b+224, l2, b+208, b+192, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if Y != 72 {
		goto aE
	}
	g6 = *(*float64)(unsafe.Add(a, uint32(l9)))
	cm = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(g6))+12))
	if cm == 0 {
		goto aF
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e3
	Fn10157(m, b+4288, b+48, 212544, 2936184)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aX
	e4 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e5
	Fn9881(m, b+4288, b+32, b+16)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
aG:
	g7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = e8
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = g7
	C = Z
	E = ad
	goto f
ap:
	if L == 0 {
		C = u
		E = A
		goto f
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d5
	b3 = Fn10003(m, b+512)
	a = m.M
	if b3 == 0 {
		C = u
		E = A
		goto f
	}
	goto D
ax:
	ez = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eC
	Fn10157(m, b+4288, b+496, 111680, 6194760)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = e
	g3 = *(*float64)(unsafe.Add(a, uint32(l5)))
	eF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	av = 3
	Fn9120(m, b+2000, av)
	a = m.M
	g4 = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	l = c + base.I32_trunc_sat_f64_u(g4)
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(eF)
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = g3
	g5 = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = g5
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(eG)
	cg = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+18)) = uint8(cg)
	*(*float64)(unsafe.Add(a, uint32(l)+40)) = e
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(av)
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	if aw != 0 {
		goto aH
	}
	ch = Fn10115(m, 904080)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(ch)
	aW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aW
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eJ
	Fn9394(m, b+4288, b+480, 2936112, b+464)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
aI:
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	eN = *(*int64)(unsafe.Add(a, uint32(l9)))
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eM
	Fn9870(m, b+2112, b+448, b+432, b+416)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto aC
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = e
	en = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = eo
	as = 3
	Fn9120(m, b+2064, as)
	a = m.M
	g0 = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	k = c + base.I32_trunc_sat_f64_u(g0)
	g1 = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = g1
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(ep)
	cb = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+18)) = uint8(cb)
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = g
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = e
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(as)
	at = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	if at != 0 {
		goto aJ
	}
	cc = Fn10115(m, 214640)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(cc)
	aU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aU
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = es
	Fn9394(m, b+4288, b+304, 2191416, b+288)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
aK:
	G = Fn10049(m, ah, 72)
	a = m.M
	H = c + G
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = G + 16
	au = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = au
	et = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eu
	Fn10109(m, G, au, b+272)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	aV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aV
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(G)
	ev = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	ew = *(*int64)(unsafe.Add(a, uint32(l9)))
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ev
	Fn9301(m, b+4288, b+256, b+240)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto aB
az:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(ar)
	goto aA
aJ:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(at)
	goto aK
aH:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(aw)
	goto aI
aE:
	e9 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fa
	Fn10157(m, b+2080, b+96, 212544, 6194832)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fe
	Fn9881(m, b+4288, b+80, b+64)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fg
	C = Z
	E = ad
	goto f
aF:
	e6 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b))) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e7
	Fn8734(m, b+4288, b)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto aG
ag:
	if aZ == 0 {
		f = h
		goto b
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fi
	cs = Fn10003(m, b+1200)
	a = m.M
	if cs == 0 {
		f = h
		goto b
	}
	goto ah
ai:
	fP = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fS
	Fn10157(m, b+4288, b+1184, 111680, 6194904)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = fW
	hf = *(*float64)(unsafe.Add(a, uint32(l5)))
	aC = 2
	Fn9120(m, b+2016, aC)
	a = m.M
	hg = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	y = c + base.I32_trunc_sat_f64_u(hg)
	*(*uint8)(unsafe.Add(a, uint32(y)+16)) = uint8(V)
	*(*float64)(unsafe.Add(a, uint32(y)+24)) = hf
	hh = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	*(*float64)(unsafe.Add(a, uint32(y)+32)) = hh
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*uint8)(unsafe.Add(a, uint32(y)+17)) = uint8(fX)
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	if aD != 0 {
		goto aL
	}
	cD = Fn10115(m, 904120)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(cD)
	a3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = a3
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = f0
	Fn9394(m, b+4288, b+1168, 2936328, b+1152)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
aM:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	f4 = *(*int64)(unsafe.Add(a, uint32(l9)))
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = f3
	Fn9870(m, b+4288, b+1136, b+1120, b+1104)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto B
aj:
	fC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fD
	az = 2
	Fn9120(m, b+4288, az)
	a = m.M
	fE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fF
	hd = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	x = c + base.I32_trunc_sat_f64_u(hd)
	he = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	*(*float64)(unsafe.Add(a, uint32(x)+24)) = he
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*uint8)(unsafe.Add(a, uint32(x)+16)) = uint8(fG)
	*(*uint8)(unsafe.Add(a, uint32(x)+17)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(x)+32)) = g
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(az)
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	if aA != 0 {
		goto aN
	}
	cz = Fn10115(m, 214712)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(cz)
	a1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = a1
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fJ
	Fn9394(m, b+4288, b+992, 2191560, b+976)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
aO:
	I = Fn10049(m, ah, 72)
	a = m.M
	J = c + I
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = I + 16
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = aB
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fL
	Fn10109(m, I, aB, b+960)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	a2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(I)
	fM = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	fN = *(*int64)(unsafe.Add(a, uint32(l9)))
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fM
	Fn9301(m, b+4288, b+944, b+928)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto B
ak:
	*(*uint16)(unsafe.Add(a, uint32(w)+6)) = uint16(ay)
	goto al
aN:
	*(*uint16)(unsafe.Add(a, uint32(x)+6)) = uint16(aA)
	goto aO
aL:
	*(*uint16)(unsafe.Add(a, uint32(y)+6)) = uint16(aD)
	goto aM
an:
	gq = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gr
	Fn10157(m, b+4288, b+784, 212544, 6194976)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a6
	gs = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gt
	Fn9881(m, b+4288, b+768, b+752)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	f = h
	goto b
ao:
	gn = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gp
	Fn8734(m, b+4288, b+688)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	f = h
	goto b
A:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = N
	gz = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = N
	gB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gG
	Fn9933(m, b+4288, b+1424, b+1408, b+1392, b+1376, b+1360)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto n
W:
	if a8 == 0 {
		goto n
	}
	gx = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gy
	cQ = Fn10003(m, b+1440)
	a = m.M
	if cQ == 0 {
		goto n
	}
	goto A
X:
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a9
	*(*int64)(unsafe.Add(a, uint32(l0))) = a9
	goto e
}
func Fn4457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bN, b, bO, bP, c, W, n, bQ, bR, bS, bT, bU, X, h, Y, E int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, k, f, b3, b4, b5, Z, b6, aa int32
	var o, b7, p, F, b8, ab, ac, ad, b9, ca, ae, cb, af, q, cc, r int32
	var G, cd, ag, ah, ai, ce, cf, aj, cg, ak, s, ch, t, H, ci, al int32
	var am, an, cj, ck, ao, cl, ap, u, cm, v, I, cn, aq, ar, as, co int32
	var cp, cq, cr, cs, ct, cu, cv, cw, cx, l, g, cy, cz, cA, at, cB int32
	var cC, cD, cE, au, cF, av, cG, cH, cI, cJ, aw, cK, cL, cM, cN, cO int32
	var ax, cP, cQ, cR, ay, cS, cT, cU, cV, w, x, az, cW, cX, cY, cZ int32
	var c0, c1, c2, y, z, aA, c3, c4, c5, c6, c7, aB, aC, c8, c9, da int32
	var db, dc, aD, dd, de, df, aE, aF, dg, dh, di int32
	var d, J, dj, dk, dl, K, dm, dn, do, dp, dq, i, dr, ds, dt, du int64
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, aG, aH, dH, aI int64
	var dI, dJ, dK, aJ, aK, aL, aM, dL, dM, aN, dN, dO, dP, dQ, aO, dR int64
	var dS, aP, dT, dU, dV, dW, aQ, dX, dY, aR, dZ, d0, d1, d2, aS, d3 int64
	var d4, aT, d5, d6, d7, d8, d9, ea, aU, aV, eb, ec, ed, ee, ef, eg int64
	var eh, ei, ej, ek, el, em, L, N, en, eo, ep, eq, er, es, et, eu int64
	var ev, ew, O, P, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, Q, R int64
	var eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, aW, eR, eS, eT, aX, eU int64
	var eV, eW, eX, eY, aY, aZ, a0, a1, a2, a3, a4, j, a5, eZ, e0, a6 int64
	var e1, e2, a7, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, a8, fd, fe int64
	var a9, A, ba, ff, fg, fh, bb, fi, fj, bc, S, fk, fl, bd, fm, fn int64
	var be, T, fo, fp, bf, bg, bh, bi, fq, fr, fs, ft, fu, fv, fw, fx int64
	var bj, fy, fz, fA, fB, fC, fD, fE, B, bk, fF, fG, fH, U, bl, bm int64
	var bn, bo, fI, fJ, fK, fL, bp, bq, fM, fN, fO, fP, fQ, fR, fS, fT int64
	var fU, fV, br, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8 int64
	var f9, ga, gb, gc, gd, ge, C, bs, gf, gg, gh, D, bt, bu, gi, gj int64
	var bv, bw, bx, gk, by, gl, gm, gn, bz, gp, bA, bB, gq, gr, gs, gt int64
	var bC, bD, bE, bF, bG, gu, bH, gv, gw, gx, bI, gy, gz, gA, bJ int64
	var e, gB, gC, V, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO float64
	var bK, gP, gQ, gR, gS, gT, bL, gU, gV, gW, bM float64
	_ = bQ
	bN = m.G0
	b = bN - 4368
	m.G0 = b
	if 33030144 <= uint32(b+2256) {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bO-(b+2256)) < 131073 {
		goto h
	}
	Fn8678(m, b+2256)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
h:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = d
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	W = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	n = base.I32_wrap_i64(J)
	bQ = base.B2i32(n != 72)
	e = float64(0)
B:
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = e
	if n != 72 {
		goto C
	}
	gB = *(*float64)(unsafe.Add(a, uint32(l3)))
	bR = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(gB))))
	V = base.F64_convert_i32_u(bR)
	K = 1
D:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = V
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if dm != 1 {
		goto i
	}
	if K != 1 {
		goto i
	}
	gD = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	if base.F64_lt(gD, V) != 0 {
		goto j
	}
E:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+2248))
	if dc != 7 {
		goto F
	}
	gU = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	if base.I32_trunc_sat_f64_u(gU) == 0 {
		goto G
	}
F:
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bz
	gp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = gp
	aD = base.I32_wrap_i64(bz)
	if aD == 72 {
		goto H
	}
	if aD == 0 {
		goto I
	}
	bA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bA
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bB
	gq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gq
	Fn9166(m, b+4352, b+1552, 352, b+1536, 5927568, 1)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = gt
k:
	if J == 0 {
		goto l
	}
	if J != 7 {
		goto J
	}
	gW = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(gW) == 0 {
		goto l
	}
J:
	aE = 0
	aF = Fn10106(m, aE, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+aF))) = aE
	bM = base.F64_convert_i32_u(aF)
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = bM
	bH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bH
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = gx
	Fn9212(m, b+4352, b+1520, b+1504)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = bM
	bI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bI
	gy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bI
	Fn9899(m, b+4352, b+1488, b+1472)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
G:
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bJ
	*(*int64)(unsafe.Add(a, uint32(l0))) = bJ
	m.G0 = b + 4368
	return
a:
	return
K:
	Fn10017(m, 42, 97192)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	dj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dk
	Fn9872(m, b+4352, b+1648)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	gC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	V = gC
	K = dl
	goto D
j:
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = e
	if n != 72 {
		goto L
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto m
	}
	h = base.I32_trunc_sat_f64_u(e)
M:
	if 2147483646 < uint32(h) {
		goto n
	}
	if base.F64_ne(e, base.F64_convert_i32_u(h)) != 0 {
		goto n
	}
	gE = *(*float64)(unsafe.Add(a, uint32(l3)))
	Y = base.I32_trunc_sat_f64_u(gE)
	E = c + Y
	bV = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(bV) <= uint32(h) {
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(bW) <= uint32(h) {
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	i = *(*int64)(unsafe.Add(a, uint32(c+bX+h<<3)))
	if i == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(i) {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = i
f:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aH
	dH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = dH
	if base.I32_wrap_i64(aH) != 0 {
		goto O
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_u(Y)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aI
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dI
	Fn9424(m, b+2160, b+1360, h)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
O:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dK
g:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = aK
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aJ
	Fn10157(m, b+2192, b+1344, 139696, 5926632)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+2200))
	if k|128 != 195 {
		goto c
	}
	gF = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	f = c + base.I32_trunc_sat_f64_u(gF)
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	switch b3 + -5 {
	case 0:
		goto P
	default:
	case 3:
		goto Q
	case 6:
		goto R
	case 7:
		goto S
	}
c:
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eT
	Fn10157(m, b+4352, b+96, 139696, 5927064)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aX
	eU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = eU
	if aX&4294967167 != 67 {
		goto T
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = eW
U:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aZ
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = 4693644508515008512
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 4681425292198150144
	at = b + 4352
	Fn10143(m, at, 3, b+1936)
	a = m.M
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = a2
	a3 = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	a4 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = a4
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = j
	a5 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	Fn9118(m, at, b+64, b+48, b+32, b+16)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b))) = e0
	Fn10015(m, b)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dq
	bT = Fn10149(m, b+1632, b+1616)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT != -1 {
		goto E
	}
	goto j
e:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aG
	goto f
L:
	if n&-129 != 67 {
		goto V
	}
	dv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dy
	Fn9060(m, b+4352, b+1424, b+1408)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dA
	goto g
m:
	if base.F64_gt(e, float64(0)) != 0 {
		goto W
	}
	X = 0
X:
	h = X
	goto M
W:
	X = -1
	goto X
n:
	dr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = du
	Fn9878(m, b+2176, b+1392, b+1376)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto g
N:
	if i&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto f
V:
	dB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dE
	Fn9878(m, b+4352, b+1456, b+1440)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dG
	goto g
o:
	goto K
b:
	e = base.F64_add(e, float64(1))
	goto B
p:
	if bu != 7 {
		goto Y
	}
	gT = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	if base.I32_trunc_sat_f64_u(gT) == 0 {
		goto o
	}
Y:
	aB = 0
	aC = Fn10106(m, aB, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+aC))) = aB
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gj
	Fn10157(m, b+4352, b+768, 3152, 5927496)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bL = base.F64_convert_i32_u(aC)
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = bL
	bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bw
	bx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bv
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gk
	Fn9212(m, b+4352, b+752, b+736)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = bL
	by = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = by
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gn
	Fn9899(m, b+4352, b+720, b+704)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto b
q:
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = e
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = C
	gf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = C
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = C
	Fn9874(m, b+4352, b+816, b+800, b+784)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = D
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = D
	if D == 0 {
		goto o
	}
	bu = D
	goto p
r:
	if base.I32_wrap_i64(bm) != 72 {
		goto Z
	}
	gS = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	cY = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(gS))+12))
	if cY == 0 {
		goto aa
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bn
	Fn10157(m, b+4352, b+528, 111680, 5927280)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fL
	Fn10157(m, b+4352, b+512, 3152, 5927352)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bq
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bp
	Fn9870(m, b+4352, b+496, b+480, b+464)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fR
ab:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = f2
	goto b
s:
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = B
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bk
	fF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = B
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fF
	Fn9874(m, b+4352, b+656, b+640, b+624)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = U
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = U
	bm = U & 4294967295
	goto r
ac:
	cT = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bK))+12))
	if cT == 0 {
		goto ad
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bf
	Fn10157(m, b+4352, b+272, 111680, 5927208)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bh
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ft
	Fn9870(m, b+4352, b+256, b+240, b+224)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fv
ae:
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fE
	goto b
af:
	if l != 195 {
		goto ag
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	ay = cQ
ah:
	if ay != 114 {
		goto b
	}
	bd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bd
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fn
	be = 4695741552067084288
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bd
	cS = Fn10130(m, b+848, b+832)
	a = m.M
	if cS == 0 {
		goto b
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if T == 0 {
		goto q
	}
	if T != 7 {
		goto ai
	}
	gR = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	if base.I32_trunc_sat_f64_u(gR) == 0 {
		goto q
	}
ai:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fp
	bu = T
	goto p
aj:
	if l != 195 {
		goto ak
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	ax = cN
al:
	if ax != 114 {
		goto b
	}
	bb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bb
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fj
	bc = 4695741414628130816
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bb
	cP = Fn10130(m, b+688, b+672)
	a = m.M
	if cP == 0 {
		goto b
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if S == 0 {
		goto s
	}
	if S != 7 {
		goto am
	}
	gQ = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	if base.I32_trunc_sat_f64_u(gQ) == 0 {
		goto s
	}
am:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fl
	bm = S
	goto r
an:
	if l != 195 {
		goto ao
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	aw = cI
ap:
	if aw != 114 {
		goto b
	}
	a8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = a8
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fe
	a9 = 4691221528484773888
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a8
	cK = Fn10130(m, b+384, b+368)
	a = m.M
	if cK == 0 {
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+2248))
	if cL != 7 {
		goto b
	}
	gP = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	if base.I32_trunc_sat_f64_u(gP) != 0 {
		goto b
	}
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = e
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = A
	ff = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = A
	Fn9874(m, b+2240, b+352, b+336, b+320)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto b
aq:
	if l != 195 {
		goto ar
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	au = cD
as:
	if au != 107 {
		goto b
	}
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = a6
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e2
	a7 = 4695741345908654080
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a6
	cF = Fn10130(m, b+304, b+288)
	a = m.M
	if cF == 0 {
		goto b
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	av = *(*int32)(unsafe.Add(a, uint32(b)+2248))
	if av == 72 {
		goto ac
	}
	if av != 7 {
		goto at
	}
	if base.I32_trunc_sat_f64_u(bK) == 0 {
		goto b
	}
at:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e4
	Fn10157(m, b+2096, b+160, 111680, 6316728)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fa
	Fn9870(m, b+4352, b+144, b+128, b+112)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fc
	goto b
d:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eQ
	Fn10157(m, b+4352, b+864, 139696, 5927136)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aW
	eR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = eR
	l = base.I32_wrap_i64(aW)
	if l|128 != 195 {
		goto b
	}
	gO = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	g = c + base.I32_trunc_sat_f64_u(gO)
	cy = *(*int32)(unsafe.Add(a, uint32(g)))
	switch cy + -4 {
	case 0:
		goto aq
	default:
		goto b
	case 2:
		goto an
	case 3:
		goto aj
	case 8:
		goto af
	}
t:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = Q
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eI = *(*int64)(unsafe.Add(a, uint32(l2)))
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eH
	eL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eM
	Fn9876(m, b+4352, b+1280, b+1264, b+1248, b+1232)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = eO
	goto d
u:
	eF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eG
	Fn9162(m, b+4352, b+1296, 872408, 5926992)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto t
v:
	O = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = O
	ex = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ey = *(*int64)(unsafe.Add(a, uint32(l2)))
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ex
	eB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eC
	Fn9876(m, b+4352, b+1168, b+1152, b+1136, b+1120)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = eE
	goto d
w:
	ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ew
	Fn9162(m, b+4352, b+1184, 872384, 5926920)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto v
x:
	L = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = L
	en = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eo = *(*int64)(unsafe.Add(a, uint32(l2)))
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = en
	er = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = es
	Fn9876(m, b+4352, b+1056, b+1040, b+1024, b+1008)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = eu
	goto d
y:
	el = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = em
	Fn9162(m, b+4352, b+1072, 872360, 5926848)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto x
z:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aU
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ec
	Fn10157(m, b+2112, b+944, 664648, 5926776)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ef
	ej = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ek
	Fn9876(m, b+2144, b+928, b+912, b+896, b+880)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto d
A:
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ea
	Fn9162(m, b+4352, b+960, 872336, 5926704)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto z
Q:
	if k != 195 {
		goto au
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	ao = cj
av:
	if ao != 116 {
		goto c
	}
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aS
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = d4
	aT = 4693591388359491584
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aS
	cl = Fn10130(m, b+1328, b+1312)
	a = m.M
	if cl == 0 {
		goto c
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = d6
	ap = 0
	gM = *(*float64)(unsafe.Add(a, uint32(l2)))
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d7 == 7 {
		goto aw
	}
	u = ap
ax:
	if u == 0 {
		v = ap
		goto ay
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = cm
ay:
	if v == 0 {
		goto u
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+5926992+v<<2&28)))
	if int32(uint32(I)>>16) != v {
		goto u
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aq = c + cn
	ar = I & 65535
	as = ar << 3
	d8 = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = d8
	gN = *(*float64)(unsafe.Add(a, uint32(aq+as+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = gN
	goto t
S:
	if k != 195 {
		goto az
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	aj = ce
aA:
	if aj != 112 {
		goto c
	}
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aQ
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dY
	aR = 4693593930980130816
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aQ
	cg = Fn10130(m, b+1216, b+1200)
	a = m.M
	if cg == 0 {
		goto c
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = d0
	ak = 0
	gK = *(*float64)(unsafe.Add(a, uint32(l2)))
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d1 == 7 {
		goto aB
	}
	s = ak
aC:
	if s == 0 {
		t = ak
		goto aD
	}
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = ch
aD:
	if t == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+5926920+t<<2&28)))
	if int32(uint32(H)>>16) != t {
		goto w
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	al = c + ci
	am = H & 65535
	an = am << 3
	d2 = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = d2
	gL = *(*float64)(unsafe.Add(a, uint32(al+an+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = gL
	goto v
P:
	if k != 195 {
		goto aE
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	ae = b9
aF:
	if ae != 115 {
		goto c
	}
	aO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aO
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dS
	aP = 4688349878990929920
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aO
	cb = Fn10130(m, b+1104, b+1088)
	a = m.M
	if cb == 0 {
		goto c
	}
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dU
	af = 0
	gI = *(*float64)(unsafe.Add(a, uint32(l2)))
	dV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dV == 7 {
		goto aG
	}
	q = af
aH:
	if q == 0 {
		r = af
		goto aI
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = cc
aI:
	if r == 0 {
		goto y
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+5926848+r<<2&28)))
	if int32(uint32(G)>>16) != r {
		goto y
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ag = c + cd
	ah = G & 65535
	ai = ah << 3
	dW = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = dW
	gJ = *(*float64)(unsafe.Add(a, uint32(ag+ai+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = gJ
	goto x
R:
	if k != 195 {
		goto aJ
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	Z = b4
aK:
	if Z != 105 {
		goto c
	}
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aM
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dM
	aN = 4693956494939389952
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aM
	b6 = Fn10130(m, b+992, b+976)
	a = m.M
	if b6 == 0 {
		goto c
	}
	dN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dO
	aa = 0
	gG = *(*float64)(unsafe.Add(a, uint32(l2)))
	dP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dP == 7 {
		goto aL
	}
	o = aa
aM:
	if o == 0 {
		p = aa
		goto aN
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = b7
aN:
	if p == 0 {
		goto A
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+5926704+p<<2&28)))
	if int32(uint32(F)>>16) != p {
		goto A
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	ab = c + b8
	ac = F & 65535
	ad = ac << 3
	dQ = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = dQ
	gH = *(*float64)(unsafe.Add(a, uint32(ab+ad+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = gH
	goto z
aJ:
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	Z = b5
	goto aK
aL:
	o = base.I32_trunc_sat_f64_u(gG)
	goto aM
aE:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	ae = ca
	goto aF
aG:
	q = base.I32_trunc_sat_f64_u(gI)
	goto aH
az:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	aj = cf
	goto aA
aB:
	s = base.I32_trunc_sat_f64_u(gK)
	goto aC
au:
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	ao = ck
	goto av
aw:
	u = base.I32_trunc_sat_f64_u(gM)
	goto ax
T:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eY
	Fn9072(m, b+4352, b+80)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto U
ar:
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	au = cE
	goto as
ao:
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	aw = cJ
	goto ap
ak:
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	ax = cO
	goto al
ag:
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	ay = cR
	goto ah
ad:
	w = Fn10049(m, W, 72)
	a = m.M
	x = c + w
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = w + 16
	az = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fx
	Fn10109(m, w, az, b+208)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(w)
	bj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bj
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fA
	Fn9301(m, b+4352, b+192, b+176)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fC
	goto ae
Z:
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f4
	Fn10157(m, b+2080, b+608, 111680, 6316800)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = f6
	Fn10157(m, b+2064, b+592, 3152, 6316872)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gc
	Fn9870(m, b+4352, b+576, b+560, b+544)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ge
	goto b
aa:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fT
	Fn10157(m, b+2128, b+448, 3152, 5927424)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	y = Fn10049(m, W, 72)
	a = m.M
	z = c + y
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = y + 16
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = aA
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fV
	Fn10109(m, y, aA, b+432)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(y)
	br = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = br
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fY
	Fn9301(m, b+4352, b+416, b+400)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = f0
	goto ab
l:
	Fn10017(m, 42, 97192)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn10017(m, 42, 96824)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	gV = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gV))
	bC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bC
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bD
	bE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bE
	bF = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bF
	bG = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bG
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gu
	Fn9083(m, b+4352, b+1600, b+1584, b+1568)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn4981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ce, b, cf, cg, ch, d, n, g, q, ci, r, H, cj, ao, ap, aq int32
	var ck, cl, cm, ar, as, cn, co, cp, cq, cr, at, au, cs, ct, cu, av int32
	var s, cv, t, I, cw, aw, ax, ay, cx, az, u, cy, v, J, cz, aA int32
	var aB, aC, cA, cB, cC, cD, aD, aE, cE, cF, cG, cH, aF, K, aG, L int32
	var aH, f, aI, cI, cJ, aJ, cK, N, cL, cM, cN, aK, cO, cP, aL, aM int32
	var cQ, cR, cS, O, cT, cU, w, cV, x, P, cW, aN, aO, aP, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, aQ, c6, c7, y, c8, z, Q, c9, aR int32
	var aS, aT, da, db, dc, dd, aU, R, aV, S, aW, e, aX, de, df, aY int32
	var dg, T, dh, di, dj, aZ, a0, dk, dl, dm, h, o, dn, do, dp, dq int32
	var A, U, dr, a1, a2, a3, ds, dt, du, dv, dw, dx, dy, p, dz, B int32
	var V, dA, a4, a5, a6, dB, dC, dD, dE, dF int32
	var c, a7, dG, dH, dI, dJ, a8, a9, dK, dL, ba, dM, dN, bb, C, dO int64
	var dP, dQ, bc, bd, dR, dS, be, dT, dU, bf, bg, D, dV, dW, bh, dX int64
	var dY, dZ, d0, bi, E, d1, d2, d3, bj, bk, d4, d5, d6, d7, d8, d9 int64
	var ea, eb, bl, bm, ec, ed, ee, ef, eg, eh, W, X, bn, bo, ei, ej int64
	var ek, el, em, en, eo, ep, eq, er, Y, bp, F, es, bq, br, Z, aa int64
	var et, eu, ev, ew, bs, ex, bt, bu, ey, ez, eA, eB, eC, i, eD, eE int64
	var eF, eG, j, bv, bw, eH, eI, eJ, eK, eL, bx, G, eM, ab, eN, eO int64
	var eP, eQ, eR, by, bz, eS, eT, eU, eV, bA, bB, eW, eX, eY, eZ, bC int64
	var bD, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, bE, fa, fb, fc, fd int64
	var ac, fe, bF, ff, fg, fh, ad, fi, bG, fj, fk, fl, fm, fn, fo, fp int64
	var bH, bI, ae, af, bJ, bK, fq, fr, fs, ft, bL, bM, fu, bN, fv, fw int64
	var fx, fy, fz, k, fA, fB, l, bO, bP, fC, fD, fE, fF, fG, fH, fI int64
	var bQ, bR, fJ, bS, fK, ag, ah, bT, bU, fL, fM, bV, fN, fO, fP, fQ int64
	var fR, ai, aj, ak, al, fS, fT, fU, fV, bW, bX, fW, bY, fX, am, an int64
	var fY, fZ, f0, f1, f2, bZ, b0, f3, f4, f5, f6, f7, f8, f9, ga, gb int64
	var gc, gd, ge, gf, gg, gh, gi int64
	var gj, gk, gl, b1, b2, gm, b3, b4, b5, b6, gn, gp, gq, gr, gs, b7 float64
	var gt, gu, gv, gw, b8, b9, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG float64
	var gH, gI, gJ, ca, cb, gK, cc, cd, gL, gM float64
	ce = m.G0
	b = ce - 4048
	m.G0 = b
	if 33030144 <= uint32(b+2000) {
		goto q
	}
	cf = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cf-(b+2000)) < 131073 {
		goto q
	}
	Fn8678(m, b+2000)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
q:
	c = 0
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
	ch = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	n = Fn10114(m, l1, 2)
	a = m.M
	g = d + n
	gj = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = gj
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(a7)
	if uint32(base.I32_wrap_i64(a7)) < 3 {
		goto G
	}
	Fn10056(m, n)
	a = m.M
G:
	gk = *(*float64)(unsafe.Add(a, uint32(l2)))
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dG == 7 {
		goto H
	}
	q = 0
I:
	if q == 0 {
		r = ch
		goto J
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(d+q)+6)))
	r = ci
J:
	if r == 0 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(d+r<<2&28)+uint32(_consts[24])))
	if int32(uint32(H)>>16) != r {
		goto r
	}
	cj = *(*int32)(unsafe.Add(a, uint32(d+q)+12))
	ao = d + cj
	ap = H & 65535
	aq = ap << 3
	dH = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dH
	gl = *(*float64)(unsafe.Add(a, uint32(ao+aq+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = gl
K:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = a8
	dK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dL
	Fn9878(m, b+1984, b+1424, b+1408)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if 1 < uint64(ba+-1) {
		goto L
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	b2 = float64(0)
	if base.F64_gt(b1, b2)|base.F64_lt(b1, b2) == 1 {
		goto s
	}
t:
	bc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bc
	bd = 4691998883205611520
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bd
	dR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bc
	Fn9900(m, b+1936, b+1328, b+1312)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if 1 < uint64(be+-1) {
		goto M
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	b4 = float64(0)
	if base.F64_gt(b3, b4)|base.F64_lt(b3, b4) == 1 {
		goto u
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 37
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(at)
	au = d + at
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(au)+16)))
	gn = *(*float64)(unsafe.Add(a, uint32(au)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = gn
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = E
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = d1
	Fn9881(m, b+1904, b+1216, b+1200)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = d3
	Fn10157(m, b+1888, b+1184, 318752, 4326864)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bj
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d7
	Fn9870(m, b+1648, b+1168, b+1152, b+1136)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	av = 0
	gp = *(*float64)(unsafe.Add(a, uint32(l2)))
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d8 == 7 {
		goto N
	}
	s = av
O:
	if s == 0 {
		t = av
		goto P
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(d+s)+6)))
	t = cv
P:
	if t == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(d+t<<2&28)+uint32(_consts[25])))
	if int32(uint32(I)>>16) != t {
		goto v
	}
	cw = *(*int32)(unsafe.Add(a, uint32(d+s)+12))
	aw = d + cw
	ax = I & 65535
	ay = ax << 3
	d9 = int64(*(*uint8)(unsafe.Add(a, uint32(aw+ax+ay&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = d9
	gq = *(*float64)(unsafe.Add(a, uint32(aw+ay+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = gq
Q:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bl
	ec = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ed
	az = 0
	gr = *(*float64)(unsafe.Add(a, uint32(l2)))
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ee == 7 {
		goto R
	}
	u = az
S:
	if u == 0 {
		v = az
		goto T
	}
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(d+u)+6)))
	v = cy
T:
	if v == 0 {
		goto w
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+v<<2&28)+uint32(_consts[26])))
	if int32(uint32(J)>>16) != v {
		goto w
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d+u)+12))
	aA = d + cz
	aB = J & 65535
	aC = aB << 3
	ef = int64(*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ef
	gs = *(*float64)(unsafe.Add(a, uint32(aA+aC+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = gs
U:
	W = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = W
	Fn10157(m, b+1840, b+1088, 433736, 4327080)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bo
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = el
	Fn9870(m, b+1808, b+1072, b+1056, b+1040)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ep = *(*int64)(unsafe.Add(a, uint32(l3)))
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eo
	Fn9873(m, b+1856, b+1024, b+1008, b+992)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	Fn9120(m, b+1968, 2)
	a = m.M
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(Y)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = b7
	if uint32(base.I32_wrap_i64(Y)) < 3 {
		goto V
	}
	Fn10056(m, n)
	a = m.M
V:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 37
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(aD)
	aE = d + aD
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(aE)+16)))
	gt = *(*float64)(unsafe.Add(a, uint32(aE)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bp
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = F
	es = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = es
	Fn9881(m, b+1648, b+976, b+960)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bq
	Fn10157(m, b+1648, b+944, 427456, 4327152)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = Z
	et = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = Z
	ev = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ew
	Fn9870(m, b+1648, b+928, b+912, b+896)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bs
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ex
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bt
	bu = bs & 4294967295
	if bu == 72 {
		goto W
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ez
	Fn9115(m, b+1824, b+880)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eB
	Fn10116(m, b+864)
	a = m.M
W:
	gu = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	aF = base.I32_trunc_sat_f64_u(gu)
	K = d + aF
	aG = 0
	gv = *(*float64)(unsafe.Add(a, uint32(l2)))
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eC == 7 {
		goto X
	}
	L = aG
Y:
	aH = d + L
	f = aG
x:
	if bu != 72 {
		goto Z
	}
	aI = *(*int32)(unsafe.Add(a, uint32(K)))
	if aI <= f {
		goto d
	}
	if uint32(aI) <= uint32(f) {
		goto e
	}
	cI = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(cI) <= uint32(f) {
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+cJ+f<<3)))
	if i == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(i) {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = i
f:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bX
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fW
	if base.I32_wrap_i64(bX) != 0 {
		goto ab
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(aF)
	bY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bY
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fX
	Fn9424(m, b+1776, b+160, f)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
ab:
	p = f + 1
g:
	am = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = am
	fY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fZ
	if L != 0 {
		goto ac
	}
	B = 0
ad:
	if B == 0 {
		goto y
	}
	V = *(*int32)(unsafe.Add(a, uint32(d+4327224+B<<2&28)))
	if int32(uint32(V)>>16) != B {
		goto y
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	a4 = d + dA
	a5 = V & 65535
	a6 = a5 << 3
	f0 = int64(*(*uint8)(unsafe.Add(a, uint32(a4+a5+a6&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = f0
	gM = *(*float64)(unsafe.Add(a, uint32(a4+a6+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = gM
ae:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bZ
	f3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f3
	Fn9870(m, b+1712, b+128, b+112, b+96)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+1768))
	if dD != 1 {
		goto af
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b))) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gc
	Fn9292(m, b+1648, b+32, b+16, b)
	a = m.M
	dE = m.ExcPending
	if dE == 0 {
		f = p
		goto x
	}
a:
	return
H:
	q = base.I32_trunc_sat_f64_u(gk)
	goto I
r:
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dJ
	Fn9162(m, b+1648, b+1440, 143416, 4326792)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto K
h:
	m.G0 = b + 4048
	return
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 37
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(ar)
	as = d + ar
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(as)+112)))
	gm = *(*float64)(unsafe.Add(a, uint32(as)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = gm
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = C
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bb
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dQ
	Fn9870(m, l0, b+1376, b+1360, b+1344)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto h
L:
	if ba == 0 {
		goto t
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dN
	cm = Fn10003(m, b+1392)
	a = m.M
	if cm == 0 {
		goto t
	}
	goto s
u:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bg
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = D
	dV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dW
	Fn9870(m, b+1920, b+1280, b+1264, b+1248)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	if 1 < uint64(bh+-1) {
		goto ag
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	b6 = float64(0)
	if base.F64_gt(b5, b6)|base.F64_lt(b5, b6) != 1 {
		goto b
	}
ah:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d0
	goto h
M:
	if be == 0 {
		goto b
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dU
	cp = Fn10003(m, b+1296)
	a = m.M
	if cp == 0 {
		goto b
	}
	goto u
ag:
	if bh == 0 {
		goto b
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dY
	cr = Fn10003(m, b+1232)
	a = m.M
	if cr == 0 {
		goto b
	}
	goto ah
N:
	s = base.I32_trunc_sat_f64_u(gp)
	goto O
v:
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eb
	Fn9162(m, b+1648, b+1120, 143416, 4326936)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto Q
R:
	u = base.I32_trunc_sat_f64_u(gr)
	goto S
w:
	eg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eh
	Fn9162(m, b+1648, b+1104, 268120, 4327008)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto U
X:
	L = base.I32_trunc_sat_f64_u(gv)
	goto Y
e:
	bW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bW
	goto f
d:
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	if eJ != 0 {
		goto ai
	}
	gx = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	if base.I32_trunc_sat_f64_u(gx) == 0 {
		goto aj
	}
ai:
	Fn10117(m)
	a = m.M
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eL
	Fn9116(m, b+1648, b+816)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 37
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(aL)
	aM = d + aL
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(aM)+16)))
	gy = *(*float64)(unsafe.Add(a, uint32(aM)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bx
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = G
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eM
	Fn9881(m, b+1648, b+800, b+784)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ab
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = eN
	if ab == 0 {
		goto ak
	}
	if ab != 7 {
		goto z
	}
	gz = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	if base.I32_trunc_sat_f64_u(gz) != 0 {
		goto z
	}
ak:
	Fn10017(m, 42, 97192)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eE
	Fn9207(m, b+1648, b+848)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = eG
	gw = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	N = d + base.I32_trunc_sat_f64_u(gw)
	cL = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(cL) < 3 {
		goto i
	}
	cM = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(cM) <= 2 {
		goto i
	}
	cN = *(*int32)(unsafe.Add(a, uint32(N)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+cN)+16))
	if j == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(j) {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = j
j:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	if 1 < uint64(bw+-1) {
		goto am
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	b9 = float64(0)
	if base.F64_gt(b8, b9)|base.F64_lt(b8, b9) != 1 {
		p = f
		goto g
	}
	goto d
aa:
	if i&4398046511104 != 0 {
		aJ = b + 1648
		*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aJ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto f
i:
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bv
	goto j
al:
	if j&4398046511104 != 0 {
		aK = b + 1536
		*(*int64)(unsafe.Add(a, uint32(aK)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto j
am:
	if bw == 0 {
		p = f
		goto g
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eI
	cO = Fn10003(m, b+832)
	a = m.M
	if cO == 0 {
		p = f
		goto g
	}
	goto d
z:
	eO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = eP
	cS = 0
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	cT = Fn10113(m, O+4023, n)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(cT)
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eR
	Fn10157(m, b+1648, b+768, 368, 4327296)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = by
	gA = *(*float64)(unsafe.Add(a, uint32(l2)))
	eS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eS == 7 {
		goto an
	}
	w = 0
ao:
	if w == 0 {
		x = cS
		goto ap
	}
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(d+w)+6)))
	x = cV
ap:
	if x == 0 {
		goto A
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+x<<2&28)+uint32(_consts[27])))
	if int32(uint32(P)>>16) != x {
		goto A
	}
	cW = *(*int32)(unsafe.Add(a, uint32(d+w)+12))
	aN = d + cW
	aO = P & 65535
	aP = aO << 3
	eT = int64(*(*uint8)(unsafe.Add(a, uint32(aN+aO+aP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = eT
	gB = *(*float64)(unsafe.Add(a, uint32(aN+aP+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = gB
aq:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bA
	Fn10157(m, b+1792, b+736, 434952, 4327440)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eZ
	Fn9881(m, b+1648, b+720, b+704)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bC
	Fn9551(m, b+1760, b+688)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	e3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e2
	Fn9922(m, b+1696, b+672, b+656, b+640, b+624, b+608)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	if bE == 0 {
		goto B
	}
	if bE != 7 {
		goto ar
	}
	gC = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	if base.I32_trunc_sat_f64_u(gC) == 0 {
		goto B
	}
ar:
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fb
	Fn10157(m, b+1744, b+592, 427392, 4327512)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fd
	Fn10157(m, b+1728, b+576, 318968, 4327584)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ac
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fe
	if ac == 0 {
		goto C
	}
	if ac != 7 {
		goto as
	}
	gD = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if base.I32_trunc_sat_f64_u(gD) == 0 {
		goto C
	}
as:
	c4 = Fn10113(m, O+4024, n)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(c4)
	bF = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bF
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fh
	Fn9892(m, b+1648, b+560, b+544)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ad
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fi
	if ad == 0 {
		goto D
	}
	if ad != 7 {
		goto at
	}
	gE = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if base.I32_trunc_sat_f64_u(gE) == 0 {
		goto D
	}
at:
	aQ = 0
	c6 = Fn10113(m, O+4025, aQ)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(c6)
	bG = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bG
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fl
	Fn9892(m, b+1648, b+528, b+512)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	gF = *(*float64)(unsafe.Add(a, uint32(l2)))
	fm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fm == 7 {
		goto au
	}
	y = 0
av:
	if y == 0 {
		z = aQ
		goto aw
	}
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(d+y)+6)))
	z = c8
aw:
	if z == 0 {
		goto E
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d+z<<2&28)+uint32(_consts[28])))
	if int32(uint32(Q)>>16) != z {
		goto E
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(d+y)+12))
	aR = d + c9
	aS = Q & 65535
	aT = aS << 3
	fn = int64(*(*uint8)(unsafe.Add(a, uint32(aR+aS+aT&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fn
	gG = *(*float64)(unsafe.Add(a, uint32(aR+aT+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = gG
ax:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bH
	Fn10157(m, b+1648, b+480, 434816, 4328232)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = af
	bJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bJ
	bK = 4683467085290930176
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ae
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ft
	Fn9876(m, b+1680, b+464, b+448, b+432, b+416)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bM
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fu
	bN = bM & 4294967295
	if bN == 72 {
		goto ay
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fw
	Fn9115(m, b+1952, b+400)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fy
	Fn10116(m, b+384)
	a = m.M
ay:
	gH = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	aU = base.I32_trunc_sat_f64_u(gH)
	R = d + aU
	aV = 0
	gI = *(*float64)(unsafe.Add(a, uint32(l2)))
	fz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fz == 7 {
		goto az
	}
	S = aV
aA:
	aW = d + S
	e = aV
c:
	if bN != 72 {
		goto aB
	}
	aX = *(*int32)(unsafe.Add(a, uint32(R)))
	if aX <= e {
		goto k
	}
	if uint32(aX) <= uint32(e) {
		goto l
	}
	de = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(de) <= uint32(e) {
		goto l
	}
	df = *(*int32)(unsafe.Add(a, uint32(R)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+df+e<<3)))
	if k == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(k) {
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = k
m:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bR
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fJ
	if base.I32_wrap_i64(bR) != 0 {
		goto aD
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(aU)
	bS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bS
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fK
	Fn9424(m, b+1872, b+320, e)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
aD:
	h = e + 1
	o = b + 1872
n:
	ag = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ag
	Fn10157(m, b+1648, b+304, 111328, 4328304)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bT
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fM
	Fn9881(m, b+1456, b+288, b+272)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if 1 < uint64(bV+-1) {
		goto aE
	}
	cc = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	cd = float64(0)
	if base.F64_gt(cc, cd)|base.F64_lt(cc, cd) != 1 {
		e = h
		goto c
	}
aF:
	if S != 0 {
		goto aG
	}
	A = 0
aH:
	if A == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(d+4328376+A<<2&28)))
	if int32(uint32(U)>>16) != A {
		goto F
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	a1 = d + dr
	a2 = U & 65535
	a3 = a2 << 3
	fP = int64(*(*uint8)(unsafe.Add(a, uint32(a1+a2+a3&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fP
	gL = *(*float64)(unsafe.Add(a, uint32(a1+a3+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = gL
aI:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ai
	Fn10157(m, b+1648, b+224, 433072, 4328448)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ak
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fV
	Fn9870(m, b+1648, b+208, b+192, b+176)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	e = h
	goto c
an:
	w = base.I32_trunc_sat_f64_u(gA)
	goto ao
A:
	eU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eV
	Fn9162(m, b+1648, b+752, 268120, 4327368)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto aq
B:
	Fn10017(m, 42, 96968)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn10017(m, 42, 97192)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn10017(m, 42, 97192)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	y = base.I32_trunc_sat_f64_u(gF)
	goto av
E:
	fo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fp
	Fn9162(m, b+1648, b+496, 430584, 4328160)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto ax
az:
	S = base.I32_trunc_sat_f64_u(gI)
	goto aA
l:
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bQ
	goto m
k:
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	if fE != 0 {
		goto aJ
	}
	gK = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	if base.I32_trunc_sat_f64_u(gK) == 0 {
		goto aK
	}
aJ:
	Fn10117(m)
	a = m.M
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fG
	Fn9116(m, b+1648, b+336)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
aK:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fI
	goto h
aB:
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fB
	Fn9207(m, b+1664, b+368)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	gJ = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	T = d + base.I32_trunc_sat_f64_u(gJ)
	dh = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(dh) < 3 {
		goto o
	}
	di = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(di) <= 2 {
		goto o
	}
	dj = *(*int32)(unsafe.Add(a, uint32(T)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+dj)+16))
	if l == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(l) {
		goto aL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = l
p:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	if 1 < uint64(bP+-1) {
		goto aM
	}
	ca = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	cb = float64(0)
	if base.F64_gt(ca, cb)|base.F64_lt(ca, cb) != 1 {
		h = e
		o = b + 1664
		goto n
	}
	goto k
aC:
	if k&4398046511104 != 0 {
		aY = b + 1648
		*(*int64)(unsafe.Add(a, uint32(aY)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aY))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto m
o:
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bO
	goto p
aL:
	if l&4398046511104 != 0 {
		aZ = b + 1472
		*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aZ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto p
aM:
	a0 = b + 1664
	if bP == 0 {
		h = e
		o = a0
		goto n
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fD
	dk = Fn10003(m, b+352)
	a = m.M
	if dk == 0 {
		h = e
		o = a0
		goto n
	}
	goto k
aE:
	if bV == 0 {
		e = h
		goto c
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fO
	dp = Fn10003(m, b+256)
	a = m.M
	if dp == 0 {
		e = h
		goto c
	}
	goto aF
aG:
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(aW)+6)))
	A = dq
	goto aH
F:
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fR
	Fn9162(m, b+1648, b+240, 268120, 4328376)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto aI
ac:
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(aH)+6)))
	B = dz
	goto ad
y:
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f2
	Fn9162(m, b+1648, b+144, 480504, 4327224)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto ae
af:
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gi
	Fn9292(m, b+1648, b+80, b+64, b+48)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	f = p
	goto x
}
func Fn4997(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bw, b, bx, by, d, h, f, bz, bA, bB, bC, bD, bE, D, E, F int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, G, A, e, H, bO, bP, I int32
	var bQ, B, bR, bS, bT, J, bU, bV, bW, g, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var K, u, cj, L, N, ck, cl, cm, cn, O, i, co, P, cp, cq, Q int32
	var o, cr, R, cs, ct, cu, cv, S, v, cw, T, U, cx, cy, cz, cA int32
	var V, j, cB, W, cC, cD, X, p, cE, Y, cF, cG, cH, cI int32
	var c, Z, C, aa, q, ab, ac, ad, r, ae, af, ag, ah, s, ai, aj int64
	var ak, cJ, cK, k, al, am, cL, cM, cN, cO, an, ao, t, ap, aq, cP int64
	var cQ, ar, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, as, c1, at, au int64
	var c2, c3, c4, c5, l, c6, c7, c8, c9, n, av, aw, da, db, dc, dd int64
	var de, ax, ay, df, az, dg, aA, aB, dh, di, aC, aD, dj, dk, dl, dm int64
	var aE, dn, do, aF, aG, aH, aI, dp, dq, dr, ds, dt, du, dv, dw, dx int64
	var dy, dz, dA, dB, dC, aJ, dD, dE, dF, dG, dH, dI, aK, dJ, dK, dL int64
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1 int64
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, aL, aM, ed, ee, ef int64
	var eg, eh, ei, ej, ek, el, em, en, eo, aN, ep, eq, aO, aP, aQ, aR int64
	var er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, aS, eD, eE, eF int64
	var eG, eH, eI, aT, eJ, eK, eL, eM, eN, eO, aU, aV, eP, eQ, aW, eR int64
	var eS, w, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6 int64
	var e7, aX, aY, e8, e9, fa, fb, aZ, fc, fd, fe, x, ff, fg, fh, fi int64
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, a0, fx int64
	var fy, y, fz, fA, fB, fC, fD, fE, fF, fG, a1, a2, a3, fH, fI, fJ int64
	var a4, a5, fK, fL, fM, a6, fN, fO, fP, fQ, a7, fR, fS, fT, z, fU int64
	var fV, fW, fX, fY, fZ, a8, a9, f0, f1, f2, f3, f4, f5 int64
	var f6, ba, f7, f8, f9, bb, ga, gb, bc, bd, gc, be, bf, bg, bh, bi float64
	var bj, bk, bl, bm, bn, bo, bp, bq, gd, ge, gf, br, bs, gg, bt, gh float64
	var gi, bu, gj, gk, bv, gl float64
	bw = m.G0
	b = bw - 4816
	m.G0 = b
	if 33030144 <= uint32(b+2768) {
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bx-(b+2768)) < 131073 {
		goto i
	}
	Fn8678(m, b+2768)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
i:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = c
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	h = Fn10114(m, l1, 6)
	a = m.M
	f = d + h
	f6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = f6
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(Z)
	if uint32(base.I32_wrap_i64(Z)) < 3 {
		goto t
	}
	Fn10056(m, h)
	a = m.M
t:
	bz = *(*int32)(unsafe.Add(a, _consts[5]))
	bA = Fn10113(m, bz+7429, h)
	a = m.M
	bB = 6
	*(*uint8)(unsafe.Add(a, uint32(f)+80)) = uint8(bB)
	ba = base.F64_convert_i32_u(bA)
	*(*float64)(unsafe.Add(a, uint32(f)+72)) = ba
	C = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = ba
	Fn10056(m, h)
	a = m.M
	aa = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = C
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = q
	ab = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = q
	Fn8869(m, b+2272, b+1744, b+1728, b+1712)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	f7 = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(ac)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = f7
	if uint32(base.I32_wrap_i64(ac)) < 3 {
		goto u
	}
	Fn10056(m, h)
	a = m.M
u:
	ad = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ad
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = r
	ae = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = r
	af = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = r
	Fn8869(m, b+2736, b+1696, b+1680, b+1664)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	f8 = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = f8
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ag)
	if uint32(base.I32_wrap_i64(ag)) < 3 {
		goto v
	}
	Fn10056(m, h)
	a = m.M
v:
	ah = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ah
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = s
	ai = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = s
	aj = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = s
	Fn8869(m, b+2720, b+1648, b+1632, b+1616)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	f9 = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = f9
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*uint8)(unsafe.Add(a, uint32(f)+64)) = uint8(ak)
	if uint32(base.I32_wrap_i64(ak)) < 3 {
		goto w
	}
	Fn10056(m, h)
	a = m.M
w:
	D = 0
	E = Fn10106(m, D, 2)
	a = m.M
	F = d + E
	*(*int32)(unsafe.Add(a, uint32(F))) = D
	bb = base.F64_convert_i32_u(E)
	*(*float64)(unsafe.Add(a, uint32(f)+88)) = bb
	bF = 72
	*(*uint8)(unsafe.Add(a, uint32(f)+96)) = uint8(bF)
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = bb
	Fn10056(m, h)
	a = m.M
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cK
	Fn10157(m, b+2688, b+1600, 622488, 4646832)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = k
	al = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = al
	am = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = k
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = am
	Fn5544(m, b+2272, b+1584, h, b+1568, b+1552, b+1536, b+1520)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	an = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = an
	ao = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ao
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = t
	ap = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = t
	Fn9121(m, l0, b+1504, b+1488, b+1472)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if bJ == 0 {
		goto x
	}
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aq
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cQ
	ar = 4689201175868735488
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aq
	Fn9303(m, b+2672, b+1456, b+1440, -1178754091)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cU
	Fn9881(m, b+2272, b+1424, b+1408)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = cW
y:
	as = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = as
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = c1
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = at
	au = as & 4294967295
	if au == 72 {
		goto z
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c3
	Fn9115(m, b+2656, b+1376)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = c5
	Fn10116(m, b+1360)
	a = m.M
z:
	ga = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	G = base.I32_trunc_sat_f64_u(ga)
	A = d + G
	e = 0
b:
	if au != 72 {
		goto A
	}
	H = *(*int32)(unsafe.Add(a, uint32(A)))
	if H <= e {
		goto c
	}
	if uint32(H) <= uint32(e) {
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(bO) <= uint32(e) {
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+bP+e<<3)))
	if l == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(l) {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = l
e:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ay
	df = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = df
	if base.I32_wrap_i64(ay) != 0 {
		goto C
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(G)
	az = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = az
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dg
	Fn9424(m, b+2624, b+1296, e)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
C:
	g = e + 1
f:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aA
	dh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = di
	Fn10157(m, b+2272, b+1280, 622128, 4646904)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aC
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dk
	Fn9900(m, b+2592, b+1264, b+1248)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dm
	Fn8778(m, b+1968, b+1232)
	a = m.M
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	if 1 < uint64(aE+-1) {
		goto D
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	bf = float64(0)
	if base.F64_gt(be, bf)|base.F64_lt(be, bf) == 1 {
		goto j
	}
k:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dA
	Fn8803(m, b+2272, b+1120, b+1104)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = dC
E:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	if 1 < uint64(aJ+-1) {
		goto F
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	bh = float64(0)
	if base.F64_gt(bg, bh)|base.F64_lt(bg, bh) == 1 {
		goto l
	}
m:
	en = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eo
	Fn8778(m, b+1920, b+816)
	a = m.M
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	if 1 < uint64(aN+-1) {
		goto G
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	bl = float64(0)
	if base.F64_gt(bk, bl)|base.F64_lt(bk, bl) == 1 {
		goto n
	}
o:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eA
	Fn8803(m, b+2272, b+704, b+688)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = eC
H:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if 1 < uint64(aS+-1) {
		goto I
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	bn = float64(0)
	if base.F64_gt(bm, bn)|base.F64_lt(bm, bn) != 1 {
		e = g
		goto b
	}
J:
	eF = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eI
	Fn8778(m, b+1888, b+656)
	a = m.M
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	if 1 < uint64(aT+-1) {
		goto K
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	bp = float64(0)
	if base.F64_gt(bo, bp)|base.F64_lt(bo, bp) == 1 {
		goto p
	}
q:
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = fw
	a0 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = a0
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	bt = base.F64_convert_i32_u(S)
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = bt
	v = d + S
	fx = int64(*(*uint8)(unsafe.Add(a, uint32(v)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = a0
	gh = *(*float64)(unsafe.Add(a, uint32(v)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = fx
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = gh
	fy = int64(*(*uint8)(unsafe.Add(a, uint32(v)+1616)))
	gi = *(*float64)(unsafe.Add(a, uint32(v)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = fy
	Fn9120(m, b+2448, 2)
	a = m.M
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = y
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fE
	Fn9876(m, b+2432, b+288, b+272, b+256, b+240)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	T = 0
	U = Fn10106(m, T, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+U))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 72
	bu = base.F64_convert_i32_u(U)
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = bu
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fG
	Fn10157(m, b+2272, b+224, 622144, 4647552)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a1
	Fn10157(m, b+2272, b+208, 111736, 4647624)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = a3
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fJ
	gj = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	Fn10157(m, b+2272, b+192, 622144, 4647696)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a4
	Fn10157(m, b+2272, b+176, 128032, 4647768)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	gk = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	V = 3
	Fn9120(m, b+2272, V)
	a = m.M
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = fM
	bv = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	j = d + base.I32_trunc_sat_f64_u(bv)
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(a3)
	cB = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(cB)
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(fK)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4693593793541177344
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = gj
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = gk
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(V)
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	if W != 0 {
		goto L
	}
	cC = Fn10115(m, 622576)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(cC)
	a6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a6
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fP
	Fn9394(m, b+2272, b+160, 2378688, b+144)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
M:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	X = 2
	Fn9120(m, b+2336, X)
	a = m.M
	gl = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	p = d + base.I32_trunc_sat_f64_u(gl)
	cE = 72
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(cE)
	*(*uint8)(unsafe.Add(a, uint32(p)+17)) = uint8(fQ)
	*(*float64)(unsafe.Add(a, uint32(p)+32)) = bv
	*(*float64)(unsafe.Add(a, uint32(p)+24)) = bu
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(X)
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	if Y != 0 {
		goto N
	}
	cF = Fn10115(m, 622616)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(cF)
	a7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fT
	Fn9394(m, b+2272, b+128, 2378760, b+112)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
O:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = z
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fZ
	Fn9876(m, b+2272, b+96, b+80, b+64, b+48)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = a9
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f3
	*(*int64)(unsafe.Add(a, uint32(b))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a8
	Fn8759(m, b+2272, b+32, b+16, b)
	a = m.M
	cI = m.ExcPending
	if cI == 0 {
		f4 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
		*(*int64)(unsafe.Add(a, uint32(b)+2552)) = f4
		f5 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
		*(*int64)(unsafe.Add(a, uint32(b)+2544)) = f5
		e = g
		goto b
	}
a:
	return
x:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cY
	Fn9073(m, b+2272, b+1392)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = c0
	goto y
d:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ax
	goto e
c:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	if dc != 0 {
		goto P
	}
	gc = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	if base.I32_trunc_sat_f64_u(gc) == 0 {
		goto Q
	}
P:
	Fn10117(m)
	a = m.M
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = de
	Fn9116(m, b+2272, b+1312)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
Q:
	m.G0 = b + 4816
	return
A:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c7
	Fn9207(m, b+2272, b+1344)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = c9
	gb = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	B = d + base.I32_trunc_sat_f64_u(gb)
	bR = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(bR) < 3 {
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(bS) <= 2 {
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(B)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+bT)+16))
	if n == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(n) {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = n
h:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if 1 < uint64(aw+-1) {
		goto S
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	bd = float64(0)
	if base.F64_gt(bc, bd)|base.F64_lt(bc, bd) != 1 {
		g = e
		goto f
	}
	goto c
B:
	if l&4398046511104 != 0 {
		I = b + 2272
		*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto e
g:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = av
	goto h
R:
	if n&4398046511104 != 0 {
		J = b + 1984
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto h
S:
	if aw == 0 {
		g = e
		goto f
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = db
	bU = Fn10003(m, b+1328)
	a = m.M
	if bU == 0 {
		g = e
		goto f
	}
	goto c
j:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = aG
	aH = 4686342583075471360
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aH
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aI
	Fn9303(m, b+2560, b+1200, b+1184, -1535856657)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = du
	Fn9870(m, b+2272, b+1168, b+1152, b+1136)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = dw
	goto E
D:
	if aE == 0 {
		goto k
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = do
	bZ = Fn10003(m, b+1216)
	a = m.M
	if bZ == 0 {
		goto k
	}
	goto j
l:
	dF = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dI
	Fn8778(m, b+1936, b+1072)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if 1 < uint64(aK+-1) {
		goto T
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	bj = float64(0)
	if base.F64_gt(bi, bj)|base.F64_lt(bi, bj) == 1 {
		goto r
	}
s:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ec
	Fn10157(m, b+2272, b+912, 622128, 4647120)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aL
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ee
	Fn9900(m, b+2512, b+896, b+880)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ek
	Fn8759(m, b+2272, b+864, b+848, b+832)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = em
	e = g
	goto b
F:
	if aJ == 0 {
		goto m
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dE
	b3 = Fn10003(m, b+1088)
	a = m.M
	if b3 == 0 {
		goto m
	}
	goto l
r:
	dL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dO
	Fn10157(m, b+2528, b+1040, 3128, 4646976)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dU
	Fn10157(m, b+2480, b+1024, 622128, 4647048)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dY
	Fn9900(m, b+2464, b+1008, b+992)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	d2 = *(*int64)(unsafe.Add(a, uint32(l0)))
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d1
	Fn9876(m, b+2272, b+976, b+960, b+944, b+928)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = d8
	e = g
	goto b
T:
	if aK == 0 {
		goto s
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dK
	b4 = Fn10003(m, b+1056)
	a = m.M
	if b4 == 0 {
		goto s
	}
	goto r
n:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = aP
	aQ = 4686342583075471360
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aQ
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aR
	Fn9303(m, b+2544, b+784, b+768, -1535856657)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ew
	Fn9870(m, b+2576, b+752, b+736, b+720)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto H
G:
	if aN == 0 {
		goto o
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eq
	cc = Fn10003(m, b+800)
	a = m.M
	if cc == 0 {
		goto o
	}
	goto n
I:
	if aS == 0 {
		e = g
		goto b
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eE
	cg = Fn10003(m, b+672)
	a = m.M
	if cg == 0 {
		e = g
		goto b
	}
	goto J
p:
	eL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eO
	Fn10157(m, b+2272, b+624, 3128, 4647192)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = aV
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = eQ
	aW = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aW
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	bq = base.F64_convert_i32_u(K)
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aU
	u = d + K
	eR = int64(*(*uint8)(unsafe.Add(a, uint32(u)+1600)))
	gd = *(*float64)(unsafe.Add(a, uint32(u)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = gd
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aW
	ge = *(*float64)(unsafe.Add(a, uint32(u)+1608))
	eS = int64(*(*uint8)(unsafe.Add(a, uint32(u)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = eS
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = ge
	Fn9120(m, b+2400, 2)
	a = m.M
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = w
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eY
	Fn9876(m, b+2384, b+608, b+592, b+576, b+560)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	L = 0
	N = Fn10106(m, L, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+N))) = L
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e0
	Fn10157(m, b+2368, b+544, 622144, 4647264)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e2
	Fn10157(m, b+2272, b+528, 111736, 4647336)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e4
	gf = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	Fn10157(m, b+2352, b+512, 622144, 4647408)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e7
	Fn10157(m, b+2272, b+496, 128032, 4647480)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aX
	br = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = br
	O = 3
	Fn9120(m, b+2320, O)
	a = m.M
	bs = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	i = d + base.I32_trunc_sat_f64_u(bs)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(e5)
	co = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(co)
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(aX)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4693593793541177344
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = gf
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = br
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(O)
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	if P != 0 {
		goto U
	}
	cp = Fn10115(m, 622504)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(cp)
	aY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aY
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fa
	Fn9394(m, b+2272, b+480, 2378544, b+464)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
V:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	Q = 2
	Fn9120(m, b+2304, Q)
	a = m.M
	gg = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	o = d + base.I32_trunc_sat_f64_u(gg)
	cr = 72
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(cr)
	*(*uint8)(unsafe.Add(a, uint32(o)+17)) = uint8(fb)
	*(*float64)(unsafe.Add(a, uint32(o)+32)) = bs
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = base.F64_convert_i32_u(N)
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(Q)
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	if R != 0 {
		goto W
	}
	cs = Fn10115(m, 622544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(cs)
	aZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aZ
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fe
	Fn9394(m, b+2272, b+448, 2378616, b+432)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
X:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = x
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = x
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fk
	Fn9876(m, b+2288, b+416, b+400, b+384, b+368)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fs
	Fn9876(m, b+2272, b+352, b+336, b+320, b+304)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = fu
	e = g
	goto b
K:
	if aT == 0 {
		goto q
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eK
	ch = Fn10003(m, b+640)
	a = m.M
	if ch == 0 {
		goto q
	}
	goto p
U:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(P)
	goto V
W:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(R)
	goto X
L:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(W)
	goto M
N:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(Y)
	goto O
}
func Fn5163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b2, b, b3, b4, c, f, e, b5, b6, b7, b8, Z, i, b9, j, D int32
	var ca, aa, ab, ac, cb, ad, k, cc, l, E, cd, ae, af, ag, ce, cf int32
	var cg, ch, ci, cj, ah, n, ck, o, F, cl, ai, aj, ak, cm, cn, co int32
	var cp, al, am, cq, cr, cs, ct, cu, cv, an, p, cw, q, G, cx, ao int32
	var ap, aq, cy, cz, cA, cB, cC, cD, cE, ar, r, cF, s, H, cG, as int32
	var at, au, cH, cI, cJ, av, t, cK, u, I, cL, aw, ax, ay, cM, cN int32
	var cO, az, v, cP, w, J, cQ, aA, aB, aC, cR, aD, cS, cT, cU, cV int32
	var cW, cX, cY, aE, x, cZ, y, K, c0, aF, aG, aH, c1, c2, c3, c4 int32
	var c5, c6, c7, c8, c9, da, db, dc, aI, g, dd, z, L, de, aJ, aK int32
	var aL, aM, df, dg, dh, di, dj, dk, dl, aN, h, dm, A, N, dn, aO int32
	var aP, aQ, aR, do, dp, dq, dr, ds, dt, du, dv, aS, dw, dx, dy, dz int32
	var d, aT, aU, aV, aW, aX, dA, dB, dC, aY, dD, dE, dF, dG, dH, dI int64
	var dJ, B, aZ, dK, dL, dM, dN, dO, dP, a0, a1, dQ, dR, dS, dT, dU int64
	var dV, dW, dX, dY, dZ, d0, d1, a2, d2, d3, d4, d5, d6, d7, d8, d9 int64
	var ea, eb, O, P, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en int64
	var eo, a3, ep, eq, er, a4, a5, es, et, eu, ev, ew, ex, ey, ez, eA int64
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, Q, R, a6 int64
	var a7, eO, eP, eQ, eR, eS, eT, a8, a9, ba, eU, eV, bb, eW, eX, eY int64
	var eZ, e0, e1, e2, e3, S, T, bc, e4, e5, e6, bd, e7, e8, e9, fa int64
	var fb, fc, be, bf, bg, bh, fd, fe, ff, fg, fh, fi, fj, fk, bi, bj int64
	var bk, fl, fm, fn, fo, fp, fq, fr, fs, ft, bl, fu, fv, fw, fx, U int64
	var fy, fz, fA, fB, fC, bm, bn, fD, fE, fF, fG, fH, fI, bo, bp, bq int64
	var fJ, fK, fL, fM, fN, fO, fP, fQ, fR, V, fS, fT, fU, fV, fW, W int64
	var fX, fY, fZ, f0, f1, br, bs, f2, f3, X, f4, f5, f6, f7, f8, f9 int64
	var ga, gb, bt, gc, gd, ge, gf, gg, gh, bu, bv, gi, gj, Y, gk, gl int64
	var gm, gn, gp, gq, gr, gs, bw, gt, gu, gv, gw, gx, gy, bx, by, gz int64
	var gA, C, bz, gB, gC, gD, gE, gF, gG, gH, gI, bA, gJ, bB, bC, bD int64
	var bE, gK, gL, gM, gN, bF, bG, bH, gO, gP, gQ, gR, gS, gT, gU int64
	var gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, bI, bJ, g6, g7, g8 float64
	var g9, ha, hb, hc, bK, bL, hd, he, hf, bM, bN, hg, hh, hi, hj, bO float64
	var bP, bQ, bR, hk, hl, bS, bT, bU, bV, bW, bX, hm, hn, bY, bZ, ho float64
	var hp, b0, b1, hq, hr float64
	b2 = m.G0
	b = b2 - 3888
	m.G0 = b
	if 33030144 <= uint32(b+1824) {
		goto i
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(b3-(b+1824)) < 131073 {
		goto i
	}
	Fn8678(m, b+1824)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
i:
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
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	f = Fn10114(m, l1, 4)
	a = m.M
	e = c + f
	gV = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = gV
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(aT)
	if uint32(base.I32_wrap_i64(aT)) < 3 {
		goto F
	}
	Fn10056(m, f)
	a = m.M
F:
	gW = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = gW
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(aU)
	if uint32(base.I32_wrap_i64(aU)) < 3 {
		goto G
	}
	Fn10056(m, f)
	a = m.M
G:
	gX = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = gX
	aV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aV)
	if uint32(base.I32_wrap_i64(aV)) < 3 {
		goto H
	}
	Fn10056(m, f)
	a = m.M
H:
	gY = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = gY
	aW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(aW)
	if uint32(base.I32_wrap_i64(aW)) < 3 {
		goto I
	}
	Fn10056(m, f)
	a = m.M
I:
	gZ = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = gZ
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aX
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dA
	Fn10157(m, b+1792, b+1456, 97528, 3223320)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dC
	b6 = Fn10129(m, b+1440, 102208, 10)
	a = m.M
	if b6 == 0 {
		goto d
	}
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	g0 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aY
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dD
	Fn10157(m, b+1760, b+1424, 368, 3223392)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dF
	b8 = Fn10129(m, b+1408, 135208, 5)
	a = m.M
	if b8 == 0 {
		goto d
	}
	Z = 0
	g1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dG == 7 {
		goto J
	}
	i = Z
K:
	if i == 0 {
		j = Z
		goto L
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = b9
L:
	if j == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[33])))
	if int32(uint32(D)>>16) != j {
		goto j
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	aa = c + ca
	ab = D & 65535
	ac = ab << 3
	dH = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = dH
	g2 = *(*float64)(unsafe.Add(a, uint32(aa+ac+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = g2
M:
	B = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = B
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = B
	if B == 0 {
		goto k
	}
	if B != 7 {
		goto N
	}
	g3 = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	if base.I32_trunc_sat_f64_u(g3) == 0 {
		goto k
	}
N:
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dL
	ad = 0
	g4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dM == 7 {
		goto O
	}
	k = ad
P:
	if k == 0 {
		l = ad
		goto Q
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = cc
Q:
	if l == 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[34])))
	if int32(uint32(E)>>16) != l {
		goto l
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	ae = c + cd
	af = E & 65535
	ag = af << 3
	dN = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = dN
	g5 = *(*float64)(unsafe.Add(a, uint32(ae+ag+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = g5
R:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = a0
	dQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dR
	Fn10157(m, b+1696, b+1360, 45288, 3223608)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dV = *(*int64)(unsafe.Add(a, uint32(l2)))
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dU
	Fn9870(m, b+1680, b+1344, b+1328, b+1312)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = d1
	Fn9886(m, b+1600, b+1296, b+1280)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if 1 < uint64(a2+-1) {
		goto S
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	bJ = float64(0)
	if base.F64_gt(bI, bJ)|base.F64_lt(bI, bJ) == 1 {
		goto m
	}
d:
	a9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = a9
	ba = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ba
	eU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a9
	Fn9906(m, b+1536, b+912, b+896)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	if 1 < uint64(bb+-1) {
		goto T
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	bL = float64(0)
	if base.F64_gt(bK, bL)|base.F64_lt(bK, bL) != 1 {
		goto b
	}
U:
	eY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = eZ
	ar = 0
	hd = *(*float64)(unsafe.Add(a, uint32(l2)))
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e0 == 7 {
		goto V
	}
	r = ar
W:
	if r == 0 {
		s = ar
		goto X
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = cF
X:
	if s == 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[35])))
	if int32(uint32(H)>>16) != s {
		goto n
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	as = c + cG
	at = H & 65535
	au = at << 3
	e1 = int64(*(*uint8)(unsafe.Add(a, uint32(as+at+au&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = e1
	he = *(*float64)(unsafe.Add(a, uint32(as+au+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = he
Y:
	S = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = S
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	hf = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = hf
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bc
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e4
	Fn9870(m, b+1504, b+848, b+832, b+816)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	if 1 < uint64(bd+-1) {
		goto Z
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	bN = float64(0)
	if base.F64_gt(bM, bN)|base.F64_lt(bM, bN) != 1 {
		goto b
	}
aa:
	av = 0
	hg = *(*float64)(unsafe.Add(a, uint32(l2)))
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e9 == 7 {
		goto ab
	}
	t = av
ac:
	if t == 0 {
		u = av
		goto ad
	}
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = cK
ad:
	if u == 0 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[36])))
	if int32(uint32(I)>>16) != u {
		goto o
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aw = c + cL
	ax = I & 65535
	ay = ax << 3
	fa = int64(*(*uint8)(unsafe.Add(a, uint32(aw+ax+ay&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = fa
	hh = *(*float64)(unsafe.Add(a, uint32(aw+ay+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = hh
ae:
	be = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = be
	Fn10157(m, b+3872, b+768, 216864, 3224184)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bg
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fe
	Fn9881(m, b+1648, b+752, b+736)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fg
	az = 0
	hi = *(*float64)(unsafe.Add(a, uint32(l2)))
	fh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fh == 7 {
		goto af
	}
	v = az
ag:
	if v == 0 {
		w = az
		goto ah
	}
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = cP
ah:
	if w == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[37])))
	if int32(uint32(J)>>16) != w {
		goto p
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aA = c + cQ
	aB = J & 65535
	aC = aB << 3
	fi = int64(*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = fi
	hj = *(*float64)(unsafe.Add(a, uint32(aA+aC+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = hj
ai:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bi
	aD = *(*int32)(unsafe.Add(a, _consts[5]))
	cS = Fn10113(m, aD+1856, f)
	a = m.M
	bk = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fl
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_u(cS)
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fo = *(*int64)(unsafe.Add(a, uint32(l2)))
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bk
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fn
	Fn9876(m, b+1632, b+704, b+688, b+672, b+656)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ft
	Fn10157(m, b+1776, b+640, 268376, 3224400)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	if 1 < uint64(bl+-1) {
		goto aj
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	bP = float64(0)
	if base.F64_gt(bO, bP)|base.F64_lt(bO, bP) != 1 {
		goto g
	}
h:
	fD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fE
	aE = 0
	hk = *(*float64)(unsafe.Add(a, uint32(l2)))
	fF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fF == 7 {
		goto ak
	}
	x = aE
al:
	if x == 0 {
		y = aE
		goto am
	}
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = cZ
am:
	if y == 0 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[38])))
	if int32(uint32(K)>>16) != y {
		goto q
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aF = c + c0
	aG = K & 65535
	aH = aG << 3
	fG = int64(*(*uint8)(unsafe.Add(a, uint32(aF+aG+aH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = fG
	hl = *(*float64)(unsafe.Add(a, uint32(aF+aH+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = hl
an:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bo
	c2 = Fn10113(m, aD+1857, f)
	a = m.M
	bq = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bq
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fJ
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_u(c2)
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fM = *(*int64)(unsafe.Add(a, uint32(l2)))
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bq
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fL
	Fn9876(m, b+1616, b+560, b+544, b+528, b+512)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fR
	Fn10157(m, b+3872, b+496, 214592, 3224760)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = V
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fS
	if 1 < uint64(V+-1) {
		goto ao
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	bT = float64(0)
	if base.F64_gt(bS, bT)|base.F64_lt(bS, bT) == 1 {
		goto r
	}
e:
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f3
	Fn10157(m, b+3872, b+416, 214592, 3224976)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = X
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = f4
	if 1 < uint64(X+-1) {
		goto ap
	}
	bW = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	bX = float64(0)
	if base.F64_gt(bW, bX)|base.F64_lt(bW, bX) == 1 {
		goto s
	}
t:
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gj
	Fn10157(m, b+3872, b+320, 214592, 3225264)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = Y
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gk
	if 1 < uint64(Y+-1) {
		goto aq
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	bZ = float64(0)
	if base.F64_gt(bY, bZ)|base.F64_lt(bY, bZ) == 1 {
		goto u
	}
v:
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gA
	Fn10157(m, b+3872, b+224, 268376, 3225552)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = C
	bz = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = C
	if 1 < uint64(C+-1) {
		goto ar
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	b1 = float64(0)
	if base.F64_gt(b0, b1)|base.F64_lt(b0, b1) != 1 {
		goto f
	}
w:
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gI
	Fn10015(m, b+176)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	m.G0 = b + 3888
	return
b:
	dv = *(*int32)(unsafe.Add(a, uint32(e)))
	aS = c + dv
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(aS)+16)))
	hq = *(*float64)(unsafe.Add(a, uint32(aS)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bA
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gJ
	Fn10157(m, b+3872, b+144, 376, 3225696)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bB
	Fn8763(m, b+1488, b+128)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bD
	bE = 4688572804973461504
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bD
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gN
	Fn9218(m, b+3872, b+112, b+96, b+80)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bG
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bH
	hr = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	gO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gQ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bH
	gR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gU
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto c
J:
	i = base.I32_trunc_sat_f64_u(g1)
	goto K
j:
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dJ
	Fn9162(m, b+3872, b+1392, 262272, 3223464)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto M
as:
	Fn10017(m, 42, 96824)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn10017(m, 42, 96824)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn10017(m, 42, 97192)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	k = base.I32_trunc_sat_f64_u(g4)
	goto P
l:
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dP
	Fn9162(m, b+3872, b+1376, 262328, 3223536)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto R
m:
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = d5
	Fn9907(m, b+3872, b+1248)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = d7
	ah = 0
	g6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d8 == 7 {
		goto au
	}
	n = ah
av:
	if n == 0 {
		o = ah
		goto aw
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = ck
aw:
	if o == 0 {
		goto x
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[39])))
	if int32(uint32(F)>>16) != o {
		goto x
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ai = c + cl
	aj = F & 65535
	ak = aj << 3
	d9 = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = d9
	g7 = *(*float64)(unsafe.Add(a, uint32(ai+ak+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = g7
ax:
	O = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = P
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ef
	Fn9870(m, b+1664, b+1216, b+1200, b+1184)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	eg = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = eg
	g8 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = g8
	co = *(*int32)(unsafe.Add(a, uint32(b)+1672))
	if co == 0 {
		goto at
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ek
	Fn9166(m, b+3872, b+1168, 129200, b+1152, 3223752, 1)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 37
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(al)
	am = c + al
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(am)+16)))
	g9 = *(*float64)(unsafe.Add(a, uint32(am)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = a3
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ep
	Fn10157(m, b+1728, b+1136, 376, 3223824)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = er
	Fn8763(m, b+1584, b+1120)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = a4
	a5 = 4688573217290321920
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = a4
	es = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ev
	Fn9218(m, b+1712, b+1104, b+1088, b+1072)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ez
	Fn9881(m, b+3872, b+1056, b+1040)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = eB
	cu = *(*int32)(unsafe.Add(a, uint32(b)+1784))
	if cu == 0 {
		goto as
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eF
	Fn9166(m, b+3872, b+1024, 124488, b+1008, 3223896, 1)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = eJ
	an = 0
	ha = *(*float64)(unsafe.Add(a, uint32(l2)))
	eK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eK == 7 {
		goto ay
	}
	p = an
az:
	if p == 0 {
		q = an
		goto aA
	}
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = cw
aA:
	if q == 0 {
		goto y
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[40])))
	if int32(uint32(G)>>16) != q {
		goto y
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ao = c + cx
	ap = G & 65535
	aq = ap << 3
	eL = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = eL
	hb = *(*float64)(unsafe.Add(a, uint32(ao+aq+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = hb
aB:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = Q
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = a6
	a7 = 4681533044337672192
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = R
	eO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a6
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eR
	Fn9876(m, b+3872, b+976, b+960, b+944, b+928)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eT
	hc = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = hc
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(a8)
	if uint32(base.I32_wrap_i64(a8)) < 3 {
		goto b
	}
	Fn10056(m, f)
	a = m.M
	goto b
S:
	if a2 == 0 {
		goto d
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d3
	ci = Fn10003(m, b+1264)
	a = m.M
	if ci == 0 {
		goto d
	}
	goto m
au:
	n = base.I32_trunc_sat_f64_u(g6)
	goto av
x:
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eb
	Fn9162(m, b+3872, b+1232, 269176, 3223680)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto ax
ay:
	p = base.I32_trunc_sat_f64_u(ha)
	goto az
y:
	eM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eN
	Fn9162(m, b+3872, b+992, 245008, 3223968)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto aB
T:
	if bb == 0 {
		goto b
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eX
	cE = Fn10003(m, b+880)
	a = m.M
	if cE == 0 {
		goto b
	}
	goto U
V:
	r = base.I32_trunc_sat_f64_u(hd)
	goto W
n:
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e3
	Fn9162(m, b+3872, b+864, 281152, 3224040)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto Y
Z:
	if bd == 0 {
		goto b
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = e8
	cJ = Fn10003(m, b+800)
	a = m.M
	if cJ == 0 {
		goto b
	}
	goto aa
ab:
	t = base.I32_trunc_sat_f64_u(hg)
	goto ac
o:
	fb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fc
	Fn9162(m, b+3872, b+784, 245536, 3224112)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto ae
af:
	v = base.I32_trunc_sat_f64_u(hi)
	goto ag
p:
	fj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fk
	Fn9162(m, b+3872, b+720, 268336, 3224256)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto ai
g:
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fx
	Fn10157(m, b+3872, b+608, 268408, 3224472)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = U
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fy
	if 1 < uint64(U+-1) {
		goto aC
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	bR = float64(0)
	if base.F64_gt(bQ, bR)|base.F64_lt(bQ, bR) == 1 {
		goto h
	}
z:
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fC
	Fn10157(m, b+3872, b+160, 214592, 3224544)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bn
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bm
	*(*int64)(unsafe.Add(a, uint32(l0))) = bn
	goto c
aj:
	if bl == 0 {
		goto g
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fv
	cV = Fn10003(m, b+624)
	a = m.M
	if cV != 0 {
		goto h
	}
	goto g
aC:
	if U == 0 {
		goto z
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fA
	cX = Fn10003(m, b+592)
	a = m.M
	if cX != 0 {
		goto h
	}
	goto z
ak:
	x = base.I32_trunc_sat_f64_u(hk)
	goto al
q:
	fH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fI
	Fn9162(m, b+3872, b+576, 268336, 3224616)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto an
r:
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fW
	Fn10157(m, b+3872, b+464, 268376, 3224832)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = W
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fX
	if 1 < uint64(W+-1) {
		goto aD
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	bV = float64(0)
	if base.F64_gt(bU, bV)|base.F64_lt(bU, bV) == 1 {
		goto e
	}
A:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f1
	Fn10157(m, b+3872, b+432, 214592, 3224904)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bs
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
	*(*int64)(unsafe.Add(a, uint32(l0))) = bs
	goto c
ao:
	if V == 0 {
		goto e
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fU
	c5 = Fn10003(m, b+480)
	a = m.M
	if c5 == 0 {
		goto e
	}
	goto r
aD:
	if W == 0 {
		goto A
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fZ
	c7 = Fn10003(m, b+448)
	a = m.M
	if c7 != 0 {
		goto e
	}
	goto A
s:
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ga
	Fn10157(m, b+1744, b+384, 268424, 3225048)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b)+1768))
	if dc == 0 {
		goto aE
	}
	aI = 0
	hm = *(*float64)(unsafe.Add(a, uint32(l2)))
	gb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gb == 7 {
		goto aF
	}
	g = aI
aG:
	if g == 0 {
		z = aI
		goto aH
	}
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	z = dd
aH:
	if z == 0 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[41])))
	if int32(uint32(L)>>16) != z {
		goto B
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	de = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	aJ = c + de
	aK = L & 65535
	aL = 3
	aM = aK << (uint(aL) % 32)
	hn = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	*(*float64)(unsafe.Add(a, uint32(aJ+aM+L&65528)+8)) = hn
	*(*uint8)(unsafe.Add(a, uint32(aJ+aK+aM&524224))) = uint8(bt)
	if uint32(base.I32_wrap_i64(bt)) < uint32(aL) {
		goto C
	}
	Fn10056(m, g)
	a = m.M
C:
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gh
	Fn10157(m, b+3872, b+336, 214592, 3225192)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bv
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(l0))) = bv
	goto c
ap:
	if X == 0 {
		goto t
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f6
	da = Fn10003(m, b+400)
	a = m.M
	if da == 0 {
		goto t
	}
	goto s
aE:
	Fn10017(m, 42, 96824)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	g = base.I32_trunc_sat_f64_u(hm)
	goto aG
B:
	gc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gf
	Fn9166(m, b+3872, b+368, 245536, b+352, 3225120, 1)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto C
u:
	gn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gr
	Fn10157(m, b+1744, b+288, 268424, 3225336)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+1768))
	if dl == 0 {
		goto aI
	}
	aN = 0
	ho = *(*float64)(unsafe.Add(a, uint32(l2)))
	gs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gs == 7 {
		goto aJ
	}
	h = aN
aK:
	if h == 0 {
		A = aN
		goto aL
	}
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	A = dm
aL:
	if A == 0 {
		goto D
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[42])))
	if int32(uint32(N)>>16) != A {
		goto D
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	dn = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	aO = c + dn
	aP = N & 65535
	aQ = 3
	aR = aP << (uint(aQ) % 32)
	hp = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	*(*float64)(unsafe.Add(a, uint32(aO+aR+N&65528)+8)) = hp
	*(*uint8)(unsafe.Add(a, uint32(aO+aP+aR&524224))) = uint8(bw)
	if uint32(base.I32_wrap_i64(bw)) < uint32(aQ) {
		goto E
	}
	Fn10056(m, h)
	a = m.M
E:
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gy
	Fn10157(m, b+3872, b+240, 214592, 3225480)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = by
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(l0))) = by
	goto c
aq:
	if Y == 0 {
		goto v
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gm
	dj = Fn10003(m, b+304)
	a = m.M
	if dj == 0 {
		goto v
	}
	goto u
aI:
	Fn10017(m, 42, 96824)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	h = base.I32_trunc_sat_f64_u(ho)
	goto aK
D:
	gt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gw
	Fn9166(m, b+3872, b+272, 245536, b+256, 3225408, 1)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto E
f:
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gE
	Fn10157(m, b+1744, b+192, 268376, 3225624)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gG
	goto w
ar:
	if C == 0 {
		goto f
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gC
	ds = Fn10003(m, b+208)
	a = m.M
	if ds != 0 {
		goto w
	}
	goto f
	goto f
}
func Fn5648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aT, b, aU, aV, aW, aX, aY, aZ, a0, a1, N, j, k, a2, l, D int32
	var a3, O, P, Q, a4, a5, a6, a7, R, S, E, n, a8, a9, ba, bb int32
	var d, T, bc, o, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var U, V, F, p, bp, bq, br, bs, e, W, bt, q, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, X, r int32
	var s, bM, t, G, bN, Y, Z, aa, bO, bP, bQ, bR, ab, ac, H, u int32
	var bS, bT, bU, bV, f, ad, bW, v, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, ae, af, I, w, b7, b8, b9, ca, g, ag, cb, x, cc, cd int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, ah, ai, J, y, cQ, cR, cS, cT, h, aj int32
	var cU, z, cV, cW, cX, cY, cZ, c0, c1, c2, c3, ak, al, K, A, c4 int32
	var c5, c6, c7, i, am, c8, B, c9, da, db, dc, dd, de, df, dg, dh int32
	var di int32
	var c, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx int64
	var dy, an, dz, dA, dB, ao, dC, dD, ap, aq, dE, dF, dG, dH, dI, dJ int64
	var dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ int64
	var d0, d1, ar, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee int64
	var ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu int64
	var as, ev, ew, ex, ey, ez, eA, eB, at, au, av, aw, eC, eD, eE, eF int64
	var eG, eH, eI, eJ, C, ax, eK, eL, eM, eN, eO, eP, ay, eQ, eR, eS int64
	var az, eT, eU, aA, aB, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5 int64
	var e6, e7, e8, e9, fa, fb, fc, fd, fe, aC, ff, fg, fh, fi, fj, fk int64
	var fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA int64
	var fB, fC, fD, fE, fF, aD, fG, fH, fI, fJ, fK, fL, fM, aE, aF, aG int64
	var aH, fN, fO, L, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0 int64
	var f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg int64
	var gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx int64
	var gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN int64
	var gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3 int64
	var g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj int64
	var hk, aI, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy int64
	var hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, aJ, hK, hL, hM, aK int64
	var hN, hO, aL, aM, aN, aO, hP, hQ, aP, aQ, aR, aS float64
	aT = m.G0
	b = aT - 4768
	m.G0 = b
	if 33030144 <= uint32(b+2720) {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aU-(b+2720)) < 131073 {
		goto d
	}
	Fn8678(m, b+2720)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = c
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
	dj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dk
	Fn10157(m, b+2704, b+2176, 3152, 6145512)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = dm
	Fn10157(m, b+2688, b+2160, 139696, 6145584)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = do
	aY = Fn10129(m, b+2144, 595240, 10)
	a = m.M
	if aY != 0 {
		goto l
	}
	dp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = dq
	Fn10157(m, b+2672, b+2128, 3152, 6145656)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = ds
	Fn10157(m, b+2656, b+2112, 139696, 6145728)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = du
	a1 = Fn10129(m, b+2096, 595144, 12)
	a = m.M
	if a1 == 0 {
		goto m
	}
l:
	N = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	hN = *(*float64)(unsafe.Add(a, uint32(l2)))
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dv == 7 {
		goto n
	}
	k = N
o:
	if k == 0 {
		l = N
		goto p
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(j+k)+6)))
	l = a2
p:
	if l == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(j+l<<2&28)+uint32(_consts[43])))
	if int32(uint32(D)>>16) != l {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j+k)+12))
	O = j + a3
	P = D & 65535
	Q = P << 3
	dw = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = dw
	hO = *(*float64)(unsafe.Add(a, uint32(O+Q+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = hO
q:
	an = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = an
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = dz
	if base.I32_wrap_i64(an) != 11 {
		goto r
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dB
	Fn8778(m, b+2208, b+1824)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	if 1 < uint64(ao+-1) {
		goto s
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) == 1 {
		goto f
	}
g:
	c3 = 2
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<1)+uint32(_consts[44]))))
	K = ak * 12
	A = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[45])))
	c4 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[46])))
	if uint32(c4) <= uint32(A) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[45]))) = A + al
	c5 = *(*int32)(unsafe.Add(a, _consts[47]))
	c6 = 72
	*(*uint8)(unsafe.Add(a, uint32(c5+int32(uint32(A)>>4)))) = uint8(c6)
	i = A
u:
	am = 0
	c8 = *(*int32)(unsafe.Add(a, _consts[1]))
	B = c8 + i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = c3
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(B))) = am
	ho = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = hp
	Fn10157(m, b+2624, b+1552, 3152, 6146592)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = hr
	Fn10157(m, b+2608, b+1536, 594632, 6146664)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ht
	Fn10157(m, b+2592, b+1520, 594416, 6146736)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = hv
	Fn10157(m, b+2576, b+1504, 183536, 6146808)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hx
	Fn10157(m, b+2560, b+1488, 111736, 6146880)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = hz
	Fn10112(m, i, 0, b+1472)
	a = m.M
	hA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hB
	Fn10157(m, b+2544, b+1456, 3152, 6146952)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hD
	Fn10157(m, b+2528, b+1440, 3152, 6147024)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hF
	Fn10157(m, b+2512, b+1424, 183536, 6147096)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hH
	Fn10157(m, b+2496, b+1408, 111736, 6147168)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = hJ
	Fn10112(m, i, 1, b+1392)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(i)
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = hM
	Fn8951(m, b+2640, b+1376, b+1360)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
b:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	m.G0 = b + 4768
	return
a:
	return
m:
	eA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eB
	Fn10157(m, b+2224, b+1344, 3152, 6147240)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = at
	Fn10157(m, b+2224, b+1328, 139696, 6147312)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = av
	bG = Fn10129(m, b+1312, 594400, 9)
	a = m.M
	if bG != 0 {
		goto v
	}
	eC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eD
	Fn10157(m, b+2640, b+1296, 3152, 6147384)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eF
	Fn10157(m, b+2624, b+1280, 139696, 6147456)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eH
	bJ = Fn10129(m, b+1264, 595872, 11)
	a = m.M
	if bJ == 0 {
		goto w
	}
v:
	eI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eJ
	Fn10157(m, b+2224, b+1248, 594632, 6147528)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = C
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = C
	if 1 < uint64(C+-1) {
		goto x
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) == 1 {
		goto h
	}
	goto b
n:
	k = base.I32_trunc_sat_f64_u(hN)
	goto o
e:
	dx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = dy
	Fn9162(m, b+2224, b+2080, 693592, 6145800)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto q
r:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = d8
	Fn10157(m, b+2416, b+2064, 663496, 6326376)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = 2
	U = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[44]))))
	F = U * 12
	p = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[45])))
	bp = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[46])))
	if uint32(bp) <= uint32(p) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[45]))) = p + V
	bq = *(*int32)(unsafe.Add(a, _consts[47]))
	br = 72
	*(*uint8)(unsafe.Add(a, uint32(bq+int32(uint32(p)>>4)))) = uint8(br)
	e = p
z:
	W = 0
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	q = bt + e
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(q))) = W
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ea
	Fn10157(m, b+2384, b+2048, 3152, 6326448)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ec
	Fn10157(m, b+2368, b+2032, 594632, 6326520)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ee
	Fn10157(m, b+2352, b+2016, 594416, 6326592)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = eg
	Fn10157(m, b+2336, b+2000, 183536, 6326664)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ei
	Fn10157(m, b+2320, b+1984, 111736, 6326736)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ek
	Fn10112(m, e, 0, b+1968)
	a = m.M
	el = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = em
	Fn10157(m, b+2304, b+1952, 3152, 6326808)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eo
	Fn10157(m, b+2288, b+1936, 3152, 6326880)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eq
	Fn10157(m, b+2272, b+1920, 183536, 6326952)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = es
	Fn10157(m, b+2256, b+1904, 111736, 6327024)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = eu
	Fn10112(m, e, 1, b+1888)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(e)
	as = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = as
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ez
	Fn9870(m, b+2224, b+1872, b+1856, b+1840)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto b
f:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ap
	Fn10157(m, b+2608, b+1792, 663496, 6145872)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = dF
	a7 = 2
	R = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[44]))))
	E = R * 12
	n = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[45])))
	a8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[46])))
	if uint32(a8) <= uint32(n) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[45]))) = n + S
	a9 = *(*int32)(unsafe.Add(a, _consts[47]))
	ba = 72
	*(*uint8)(unsafe.Add(a, uint32(a9+int32(uint32(n)>>4)))) = uint8(ba)
	d = n
B:
	T = 0
	bc = *(*int32)(unsafe.Add(a, _consts[1]))
	o = bc + d
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	dG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = dH
	Fn10157(m, b+2576, b+1776, 3152, 6145944)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dJ
	Fn10157(m, b+2560, b+1760, 594632, 6146016)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dL
	Fn10157(m, b+2544, b+1744, 594416, 6146088)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dN
	Fn10157(m, b+2528, b+1728, 183536, 6146160)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dP
	Fn10157(m, b+2512, b+1712, 111736, 6146232)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dR
	Fn10112(m, d, 0, b+1696)
	a = m.M
	dS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dT
	Fn10157(m, b+2496, b+1680, 3152, 6146304)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dV
	Fn10157(m, b+2480, b+1664, 3152, 6146376)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dX
	Fn10157(m, b+2464, b+1648, 183536, 6146448)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dZ
	Fn10157(m, b+2448, b+1632, 111736, 6146520)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = d1
	Fn10112(m, d, 1, b+1616)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(d)
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ar
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = d6
	Fn9870(m, b+2640, b+1600, b+1584, b+1568)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
s:
	if ao == 0 {
		goto g
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = dD
	a5 = Fn10003(m, b+1808)
	a = m.M
	if a5 == 0 {
		goto g
	}
	goto f
A:
	bb = Fn10019(m, S, 72)
	a = m.M
	d = bb
	goto B
y:
	bs = Fn10019(m, V, 72)
	a = m.M
	e = bs
	goto z
c:
	cP = 2
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[44]))))
	J = ah * 12
	y = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[45])))
	cQ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[46])))
	if uint32(cQ) <= uint32(y) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[45]))) = y + ai
	cR = *(*int32)(unsafe.Add(a, _consts[47]))
	cS = 72
	*(*uint8)(unsafe.Add(a, uint32(cR+int32(uint32(y)>>4)))) = uint8(cS)
	h = y
D:
	aj = 0
	cU = *(*int32)(unsafe.Add(a, _consts[1]))
	z = cU + h
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(z))) = aj
	g3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = g4
	Fn10157(m, b+2560, b+752, 594632, 6148248)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = g6
	Fn10157(m, b+2544, b+736, 183536, 6148320)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = g8
	Fn10157(m, b+2528, b+720, 111736, 6148392)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ha
	Fn10112(m, h, 0, b+704)
	a = m.M
	hb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hc
	Fn10157(m, b+2512, b+688, 3152, 6148464)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = he
	Fn10157(m, b+2496, b+672, 594416, 6148536)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hg
	Fn10157(m, b+2480, b+656, 183536, 6148608)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hi
	Fn10157(m, b+2464, b+640, 111736, 6148680)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hk
	Fn10112(m, h, 1, b+624)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_convert_i32_u(h)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aI
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hn
	Fn8951(m, b+2576, b+608, b+592)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto b
w:
	fL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fM
	Fn10157(m, b+2224, b+576, 3152, 6148752)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aE
	Fn10157(m, b+2224, b+560, 139696, 6148824)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aG
	cm = Fn10129(m, b+544, 598792, 12)
	a = m.M
	if cm == 0 {
		goto E
	}
	fN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fO
	Fn10157(m, b+2608, b+528, 594632, 6148896)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = L
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = fP
	if 1 < uint64(L+-1) {
		goto F
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	aS = float64(0)
	if base.F64_gt(aR, aS)|base.F64_lt(aR, aS) == 1 {
		goto i
	}
	goto b
h:
	X = 0
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	hP = *(*float64)(unsafe.Add(a, uint32(l2)))
	eM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eM == 7 {
		goto G
	}
	s = X
H:
	if s == 0 {
		t = X
		goto I
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(r+s)+6)))
	t = bM
I:
	if t == 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(r+t<<2&28)+uint32(_consts[48])))
	if int32(uint32(G)>>16) != t {
		goto j
	}
	bN = *(*int32)(unsafe.Add(a, uint32(r+s)+12))
	Y = r + bN
	Z = G & 65535
	aa = Z << 3
	eN = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = eN
	hQ = *(*float64)(unsafe.Add(a, uint32(Y+aa+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = hQ
J:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ay
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = eQ
	if base.I32_wrap_i64(ay) != 11 {
		goto K
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eS
	Fn8778(m, b+2192, b+992)
	a = m.M
	az = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if 1 < uint64(az+-1) {
		goto L
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	aQ = float64(0)
	if base.F64_gt(aP, aQ)|base.F64_lt(aP, aQ) == 1 {
		goto k
	}
	goto c
x:
	if C == 0 {
		goto b
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eL
	bL = Fn10003(m, b+1232)
	a = m.M
	if bL == 0 {
		goto b
	}
	goto h
G:
	s = base.I32_trunc_sat_f64_u(hP)
	goto H
j:
	eO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eP
	Fn9162(m, b+2224, b+1216, 693592, 6147600)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto J
K:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fl
	Fn10157(m, b+2384, b+1200, 663496, 6327096)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = fn
	b6 = 2
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[44]))))
	I = ae * 12
	w = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[45])))
	b7 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[46])))
	if uint32(b7) <= uint32(w) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[45]))) = w + af
	b8 = *(*int32)(unsafe.Add(a, _consts[47]))
	b9 = 72
	*(*uint8)(unsafe.Add(a, uint32(b8+int32(uint32(w)>>4)))) = uint8(b9)
	g = w
N:
	ag = 0
	cb = *(*int32)(unsafe.Add(a, _consts[1]))
	x = cb + g
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(x))) = ag
	fo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fp
	Fn10157(m, b+2352, b+1184, 594632, 6327168)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fr
	Fn10157(m, b+2336, b+1168, 183536, 6327240)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ft
	Fn10157(m, b+2320, b+1152, 111736, 6327312)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fv
	Fn10112(m, g, 0, b+1136)
	a = m.M
	fw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fx
	Fn10157(m, b+2304, b+1120, 3152, 6327384)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fz
	Fn10157(m, b+2288, b+1104, 594416, 6327456)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fB
	Fn10157(m, b+2272, b+1088, 183536, 6327528)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fD
	Fn10157(m, b+2256, b+1072, 111736, 6327600)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fF
	Fn10112(m, g, 1, b+1056)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(g)
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aD
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fK
	Fn9870(m, b+2592, b+1040, b+1024, b+1008)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto b
k:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aA
	Fn10157(m, b+2544, b+960, 663496, 6147672)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = eW
	bR = 2
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[44]))))
	H = ab * 12
	u = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[45])))
	bS = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[46])))
	if uint32(bS) <= uint32(u) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[45]))) = u + ac
	bT = *(*int32)(unsafe.Add(a, _consts[47]))
	bU = 72
	*(*uint8)(unsafe.Add(a, uint32(bT+int32(uint32(u)>>4)))) = uint8(bU)
	f = u
P:
	ad = 0
	bW = *(*int32)(unsafe.Add(a, _consts[1]))
	v = bW + f
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(v))) = ad
	eX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eY
	Fn10157(m, b+2512, b+944, 594632, 6147744)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = e0
	Fn10157(m, b+2496, b+928, 183536, 6147816)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = e2
	Fn10157(m, b+2480, b+912, 111736, 6147888)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = e4
	Fn10112(m, f, 0, b+896)
	a = m.M
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = e6
	Fn10157(m, b+2464, b+880, 3152, 6147960)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e8
	Fn10157(m, b+2448, b+864, 594416, 6148032)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fa
	Fn10157(m, b+2432, b+848, 183536, 6148104)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fc
	Fn10157(m, b+2416, b+832, 111736, 6148176)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fe
	Fn10112(m, f, 1, b+816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(f)
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aC
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fj
	Fn9870(m, b+2576, b+800, b+784, b+768)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto b
L:
	if az == 0 {
		goto c
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eU
	bP = Fn10003(m, b+976)
	a = m.M
	if bP == 0 {
		goto c
	}
	goto k
O:
	bV = Fn10019(m, ac, 72)
	a = m.M
	f = bV
	goto P
M:
	ca = Fn10019(m, af, 72)
	a = m.M
	g = ca
	goto N
E:
	gp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gq
	Fn10157(m, b+2608, b+272, 3152, 6149688)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gs
	Fn10157(m, b+2592, b+256, 139696, 6149760)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gu
	cC = Fn10129(m, b+240, 603312, 13)
	a = m.M
	if cC == 0 {
		goto b
	}
	gv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gw
	Fn10155(m, b+2576, b+224, 693616, 6149832, 1)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gA
	Fn10157(m, b+2544, b+208, 3152, 6149904)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gC
	Fn10157(m, b+2528, b+192, 111656, 6149976)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gE
	Fn10157(m, b+2512, b+176, 183536, 6150048)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gG
	Fn10157(m, b+2496, b+160, 111736, 6150120)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gK
	Fn10157(m, b+2464, b+144, 3152, 6150192)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gM
	Fn10157(m, b+2448, b+128, 111688, 6150264)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gO
	Fn10157(m, b+2416, b+112, 3152, 6150336)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gQ
	Fn10157(m, b+2400, b+96, 3152, 6150408)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gS
	Fn10157(m, b+2384, b+80, 183536, 6150480)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gU
	Fn10157(m, b+2368, b+64, 111736, 6150552)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b))) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g2
	Fn5647(m, b+2224, b+48, b+32, b+16, b)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto b
i:
	fS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fT
	Fn10155(m, b+2576, b+496, 693616, 6148968, 1)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fX
	Fn10157(m, b+2544, b+480, 3152, 6149040)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fZ
	Fn10157(m, b+2528, b+464, 111656, 6149112)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f1
	Fn10157(m, b+2512, b+448, 183536, 6149184)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f3
	Fn10157(m, b+2496, b+432, 111736, 6149256)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f7
	Fn10157(m, b+2464, b+416, 3152, 6149328)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f9
	Fn10157(m, b+2448, b+400, 111688, 6149400)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	ga = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gb
	Fn10157(m, b+2416, b+384, 594632, 6149472)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gd
	Fn10157(m, b+2400, b+368, 183536, 6149544)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gf
	Fn10157(m, b+2384, b+352, 111736, 6149616)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gn
	Fn5647(m, b+2224, b+336, b+320, b+304, b+288)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto b
F:
	if L == 0 {
		goto b
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fR
	co = Fn10003(m, b+512)
	a = m.M
	if co == 0 {
		goto b
	}
	goto i
C:
	cT = Fn10019(m, ai, 72)
	a = m.M
	h = cT
	goto D
t:
	c7 = Fn10019(m, al, 72)
	a = m.M
	i = c7
	goto u
}
func Fn7598(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, B, e, k, l, C, n, f, o, D, E, F, G, H int32
	var I, J, g, i, p, K, L, N, O, P, Q, R, S, h, j, q int32
	var T int32
	var c, r, d, s, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int64
	var ag, ah, t, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, u, at int64
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int64
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, v, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1 int64
	var a2, w, x, y float64
	z = m.G0
	b = z - 2720
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(A-(b+672)) < 131073 {
		goto d
	}
	Fn8678(m, b+672)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	k = Fn10114(m, l1, 1)
	a = m.M
	l = e + k
	a2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(l)+8)) = a2
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto h
	}
	Fn10056(m, k)
	a = m.M
h:
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	n = e + C
	w = *(*float64)(unsafe.Add(a, uint32(n)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = w
	f = int32(*(*uint8)(unsafe.Add(a, uint32(n)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = base.I64_extend_i32_u(f)
	if f == 0 {
		goto e
	}
	o = base.I32_trunc_sat_f64_u(w)
	if f != 7 {
		goto i
	}
	if o == 0 {
		goto e
	}
i:
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	E = Fn10113(m, D+5165, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 6
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	s = 7
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(E)
	Fn9311(m, b+624, b+480, b+464)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if f == 81 {
		goto j
	}
	if f != 72 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(e+o)+12))
	if G == 0 {
		goto l
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = V
	Fn10157(m, b+592, b+240, 221528, 4532568)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	Fn9876(m, b+608, b+224, b+208, b+192, b+176)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
m:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
f:
	m.G0 = b + 2720
	return
a:
	return
g:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a1
	goto f
b:
	S = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	h = Fn10049(m, S, 72)
	a = m.M
	j = e + h
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = h + 16
	q = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	aP = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aQ
	Fn10109(m, h, q, b+336)
	a = m.M
	aR = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aS
	Fn10109(m, h, 1, b+320)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(h)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	aT = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aZ
	Fn8959(m, b+608, b+304, b+288, b+272, b+256)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto g
e:
	Fn10017(m, 42, 97192)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	Fn10157(m, b+576, b+64, 221528, 6258408)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aO
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto f
j:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = as
	Fn8778(m, b+512, b+448)
	a = m.M
	u = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(u+-1) {
		goto n
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+512))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto c
	}
	goto b
l:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	g = Fn10049(m, J, 72)
	a = m.M
	i = e + g
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g + 16
	p = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	ae = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	Fn10109(m, g, p, b+160)
	a = m.M
	ag = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	Fn10109(m, g, 1, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(g)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	ai = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	Fn9194(m, b+608, b+128, b+112, b+96, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto m
c:
	av = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aw
	Fn10157(m, b+592, b+416, 221528, 4532640)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aE
	Fn9876(m, b+608, b+400, b+384, b+368, b+352)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto g
n:
	if u == 0 {
		goto b
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = au
	L = Fn10003(m, b+432)
	a = m.M
	if L == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn9694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var bP, a, bQ, bR, bS, bT, bU, bV, bW, bX, x, bY, bZ, y, f, z int32
	var b0, b1, A, i, b2, b3, b4, n, b5, b6, b7, b8, b9, ca, cb, cc int32
	var cd, B, o, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, cu, cv, p, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF int32
	var cG, cH, cI, cJ, q, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, C int32
	var cU, cV, cW, cX, d, cY, D, E, r, j, cZ, c0, c1, c2, g, F int32
	var c3, k, c4 int32
	var c, c5, c6, c7, c8, c9, da, db, dc, G, dd, de, df, dg, dh, di int64
	var H, dj, dk, dl, dm, dn, do, s, dp, l, I, dq, dr, ds, dt, du int64
	var dv, t, e, J, K, dw, dx, dy, dz, dA, dB, u, h, L, dC, dD int64
	var N, dE, dF, O, dG, dH, P, Q, dI, dJ, dK, dL, dM, dN, R, dO int64
	var dP, S, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, T, U, d0, d1 int64
	var V, d2, d3, W, X, d4, d5, Y, d6, Z, aa, d7, d8, d9, ea, eb int64
	var ec, ed, ee, ab, ac, ef, eg, eh, ei, ej, ek, el, em, ad, en, eo int64
	var ae, af, ep, eq, ag, ah, ai, aj, er, es, et, eu, ak, al, ev, ew int64
	var am, an, ao, ap, ex, ey, aq, ez, eA, ar, eB, eC, as, eD, eE, eF int64
	var eG, eH, eI, eJ, eK, eL, eM, at, eN, eO, au, eP, eQ, av, aw, eR int64
	var eS, eT, eU, eV, eW, ax, ay, eX, eY, az, eZ, e0, e1, e2, e3, e4 int64
	var e5, e6, e7, e8, e9, fa, aA, v, fb, aB, aC, fc, fd, aD, aE, aF int64
	var aG, fe, ff, aH, fg, fh, aI, aJ, fi, fj, aK, fk, aL, aM, fl, fm int64
	var fn, fo, fp, fq, fr, fs, ft, fu, aN, fv, fw, aO, fx, fy, aP, aQ int64
	var fz, fA, fB, fC, fD, fE, aR, aS, fF, fG, aT, fH, fI, fJ, fK, fL int64
	var fM, fN, fO, fP, fQ, fR, fS, aU, w, fT, aV, aW, fU, fV, aX, fW int64
	var aY, aZ, fX, fY, fZ, f0, f1, f2, f3, f4, a0, f5, f6, a1, a2, f7 int64
	var f8, a3, f9, a4, a5, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk int64
	var gl, gm, gn int64
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl float64
	var gp, gq, gr, bm, bn, bo, bp, bq, gs, br, bs, bt, bu, bv, bw, bx float64
	var by, bz, bA, gt, bB, bC, bD, bE, gu, gv, gw, bF, gx, gy, bG, bH float64
	var gz, bI, bJ, bK, bL, gA, gB, gC, bM, gD, gE, gF, bN, bO, gG float64
	bP = m.G0
	a = bP - 4176
	m.G0 = a
	if 33030144 <= uint32(a+2128) {
		goto w
	}
	bQ = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(bQ-(a+2128)) < 131073 {
		goto w
	}
	Fn8678(m, a+2128)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
w:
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
	c5 = *(*int64)(unsafe.Add(b, _consts[49]))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = c5
	c6 = *(*int64)(unsafe.Add(b, _consts[50]))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = c6
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = c
	Fn9881(m, a+2112, a+1616, a+1600)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = c8
	bT = Fn10129(m, a+1584, 1142184, 3)
	b = m.M
	if bT == 0 {
		goto X
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = 0
Y:
	db = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = dc
	G = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if 1 < uint64(G+-1) {
		goto Z
	}
	a6 = *(*float64)(unsafe.Add(b, uint32(l2)))
	a7 = float64(0)
	if base.F64_gt(a6, a7)|base.F64_lt(a6, a7) == 1 {
		goto x
	}
y:
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = 0
aa:
	dh = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = di
	H = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if 1 < uint64(H+-1) {
		goto ab
	}
	a8 = *(*float64)(unsafe.Add(b, uint32(l3)))
	a9 = float64(0)
	if base.F64_gt(a8, a9)|base.F64_lt(a8, a9) == 1 {
		goto z
	}
A:
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = 0
ac:
	s = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = s
	dp = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = dp
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = l
	I = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = I
	if 1 < uint64(s+-1) {
		goto ad
	}
	ba = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	bb = float64(0)
	if base.F64_gt(ba, bb)|base.F64_lt(ba, bb) == 1 {
		goto B
	}
ae:
	f = 0
	e = 195
i:
	J = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	if 1 < uint64(J+-1) {
		goto af
	}
	bd = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	be = float64(0)
	if base.F64_gt(bd, be)|base.F64_lt(bd, be) == 1 {
		goto C
	}
ag:
	i = 0
	h = 195
j:
	L = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	if 1 < uint64(L+-1) {
		goto ah
	}
	bg = *(*float64)(unsafe.Add(b, uint32(a)+2096))
	bh = float64(0)
	if base.F64_gt(bg, bh)|base.F64_lt(bg, bh) != 1 {
		goto k
	}
ai:
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = eI
	Fn9878(m, a+1808, a+1392, a+1376)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(b, uint32(a)+1816))
	if cs != 0 {
		goto b
	}
	gt = *(*float64)(unsafe.Add(b, uint32(a)+1808))
	if base.I32_trunc_sat_f64_u(gt) != 0 {
		goto b
	}
	d = a + 2080
c:
	cY = 3
	D = int32(*(*uint8)(unsafe.Add(b, _consts[51])))
	E = int32(*(*uint16)(unsafe.Add(b, uint32(D<<1)+uint32(_consts[44]))))
	r = D * 12
	j = *(*int32)(unsafe.Add(b, uint32(r)+uint32(_consts[45])))
	cZ = *(*int32)(unsafe.Add(b, uint32(r)+uint32(_consts[46])))
	if uint32(cZ) <= uint32(j) {
		goto aj
	}
	*(*int32)(unsafe.Add(b, uint32(r)+uint32(_consts[45]))) = j + E
	c0 = *(*int32)(unsafe.Add(b, _consts[47]))
	c1 = 72
	*(*uint8)(unsafe.Add(b, uint32(c0+int32(uint32(j)>>4)))) = uint8(c1)
	g = j
ak:
	F = 0
	c3 = *(*int32)(unsafe.Add(b, _consts[1]))
	k = c3 + g
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = F
	*(*int32)(unsafe.Add(b, uint32(k)+8)) = cY
	*(*int32)(unsafe.Add(b, uint32(k)+4)) = g + 16
	*(*int32)(unsafe.Add(b, uint32(k))) = F
	gi = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = gj
	Fn10109(m, g, 0, a+32)
	b = m.M
	gk = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = gl
	Fn10109(m, g, 1, a+16)
	b = m.M
	gm = *(*int64)(unsafe.Add(b, uint32(d)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(d)))
	*(*int64)(unsafe.Add(b, uint32(a))) = gn
	Fn10109(m, g, 2, a)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_u(g)
	m.G0 = a + 4176
	return
a:
	return
X:
	c9 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = da
	goto Y
x:
	df = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = dg
	Fn9685(m, a+2080, a+1552)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto aa
Z:
	if G == 0 {
		goto y
	}
	dd = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = de
	bU = Fn10003(m, a+1568)
	b = m.M
	if bU == 0 {
		goto y
	}
	goto x
z:
	dl = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = dm
	Fn9769(m, a+1936, a+1520)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = do
	goto ac
ab:
	if H == 0 {
		goto A
	}
	dj = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = dk
	bW = Fn10003(m, a+1536)
	b = m.M
	if bW == 0 {
		goto A
	}
	goto z
B:
	ds = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = dv
	Fn9878(m, a+1936, a+1488, a+1472)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	bc = *(*float64)(unsafe.Add(b, uint32(a)+1936))
	y = base.I32_trunc_sat_f64_u(bc)
	t = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	if base.I32_wrap_i64(t) != 0 {
		goto al
	}
	if y == 0 {
		goto ae
	}
al:
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = t
	*(*float64)(unsafe.Add(b, uint32(a)+2032)) = bc
	f = base.B2i32(y != 0)
	e = t
	goto i
ad:
	x = 0
	if s == 0 {
		f = x
		e = l
		goto i
	}
	dq = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = dr
	bY = Fn10003(m, a+1504)
	b = m.M
	if bY == 0 {
		f = x
		e = l
		goto i
	}
	goto B
C:
	dy = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = dB
	Fn9878(m, a+1936, a+1440, a+1424)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	bf = *(*float64)(unsafe.Add(b, uint32(a)+1936))
	A = base.I32_trunc_sat_f64_u(bf)
	u = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	if base.I32_wrap_i64(u) != 0 {
		goto am
	}
	if A == 0 {
		goto ag
	}
am:
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = u
	*(*float64)(unsafe.Add(b, uint32(a)+2016)) = bf
	i = base.B2i32(A != 0)
	h = u
	goto j
af:
	K = 195
	z = 0
	if J == 0 {
		i = z
		h = K
		goto j
	}
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = dx
	b0 = Fn10003(m, a+1456)
	b = m.M
	if b0 == 0 {
		i = z
		h = K
		goto j
	}
	goto C
D:
	Fn10017(m, 42, 1110960)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = eM
	Fn9878(m, a+1968, a+784, a+768)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	if 1 < uint64(at+-1) {
		goto an
	}
	bB = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	bC = float64(0)
	if base.F64_gt(bB, bC)|base.F64_lt(bB, bC) != 1 {
		goto l
	}
e:
	aN = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	if 1 < uint64(aN+-1) {
		goto ao
	}
	bI = *(*float64)(unsafe.Add(b, uint32(a)+2048))
	bJ = float64(0)
	if base.F64_gt(bI, bJ)|base.F64_lt(bI, bJ) != 1 {
		goto m
	}
	d = a + 2048
	goto c
k:
	N = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	if 1 < uint64(N+-1) {
		goto ap
	}
	bi = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	bj = float64(0)
	if base.F64_gt(bi, bj)|base.F64_lt(bi, bj) == 1 {
		goto E
	}
f:
	U = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	if 1 < uint64(U+-1) {
		goto aq
	}
	bn = *(*float64)(unsafe.Add(b, uint32(a)+2032))
	bo = float64(0)
	if base.F64_gt(bn, bo)|base.F64_lt(bn, bo) == 1 {
		goto F
	}
d:
	ad = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	if 1 < uint64(ad+-1) {
		goto ar
	}
	bt = *(*float64)(unsafe.Add(b, uint32(a)+2016))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) == 1 {
		goto G
	}
H:
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = 4697656489005809664
n:
	aq = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	if 1 < uint64(aq+-1) {
		goto as
	}
	bv = *(*float64)(unsafe.Add(b, uint32(a)+2048))
	bw = float64(0)
	if base.F64_gt(bv, bw)|base.F64_lt(bv, bw) != 1 {
		goto o
	}
	goto b
ah:
	if L == 0 {
		goto k
	}
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = dD
	b2 = Fn10003(m, a+1408)
	b = m.M
	if b2 != 0 {
		goto ai
	}
	goto k
E:
	O = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	if 1 < uint64(O+-1) {
		goto at
	}
	bk = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	bl = float64(0)
	if base.F64_gt(bk, bl)|base.F64_lt(bk, bl) != 1 {
		goto f
	}
au:
	n = *(*int32)(unsafe.Add(b, uint32(a)+2072))
	if n < 6 {
		goto p
	}
	gp = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	if base.B2i32(n == 7)&base.B2i32(base.I32_trunc_sat_f64_u(gp) == 0) != 0 {
		goto p
	}
	if n|128 == 195 {
		goto p
	}
	P = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = P
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = Q
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = dJ
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = Q
	Fn9293(m, a+1936, a+1328, a+1312)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = dL
av:
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = R
	dO = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = dP
	S = 4697520424441872384
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = R
	Fn9233(m, a+2000, a+1296, a+1280)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	if dQ != 1 {
		goto I
	}
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	if dR != 1 {
		goto I
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = 1
	gq = *(*float64)(unsafe.Add(b, uint32(a)+2000))
	gr = *(*float64)(unsafe.Add(b, uint32(a)+2048))
	*(*float64)(unsafe.Add(b, uint32(a)+1984)) = base.F64_add(gq, gr)
aw:
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = dZ
	Fn9878(m, a+1936, a+1232, a+1216)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	bm = *(*float64)(unsafe.Add(b, uint32(a)+1936))
	T = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	if base.I32_wrap_i64(T) != 0 {
		goto ax
	}
	if base.I32_trunc_sat_f64_u(bm) == 0 {
		goto f
	}
ax:
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = T
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = bm
	goto n
ap:
	if N == 0 {
		goto f
	}
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = dF
	b3 = Fn10003(m, a+1360)
	b = m.M
	if b3 == 0 {
		goto f
	}
	goto E
at:
	if O == 0 {
		goto f
	}
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = dH
	b4 = Fn10003(m, a+1344)
	b = m.M
	if b4 == 0 {
		goto f
	}
	goto au
p:
	dM = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = dN
	goto av
I:
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = dV
	Fn9558(m, a+1984, a+1264, a+1248)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto aw
J:
	ak = 4697520424441872384
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = ak
	al = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = al
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = ew
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = al
	Fn9879(m, a+1936, a+1008, a+992)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = an
	ao = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = ao
	ap = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = ap
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = ey
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = am
	Fn9874(m, a+2096, a+976, a+960, a+944)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto n
q:
	Fn10017(m, 42, 1110960)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if e == 0 {
		goto q
	}
	if (base.B2i32(e != 7)|f)&1 != 0 {
		goto J
	}
	goto q
g:
	if (base.B2i32(e != 7)|f)&1 == 0 {
		goto q
	}
	goto J
K:
	Fn10017(m, 42, 1110960)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn10017(m, 42, 1110960)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	V = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	if 1 < uint64(V+-1) {
		goto ay
	}
	bp = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	bq = float64(0)
	if base.F64_gt(bp, bq)|base.F64_lt(bp, bq) == 1 {
		goto M
	}
	goto r
aq:
	if U == 0 {
		goto d
	}
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = d1
	b9 = Fn10003(m, a+1200)
	b = m.M
	if b9 == 0 {
		goto d
	}
	goto F
M:
	if e == 0 {
		goto L
	}
	if (base.B2i32(e != 7)|f)&1 == 0 {
		goto L
	}
	W = 4697520424441872384
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = W
	X = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = X
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = d5
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = X
	Fn9879(m, a+1936, a+1168, a+1152)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = Y
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = d6
	if Y != 1 {
		goto az
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = 1
	gs = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	*(*float64)(unsafe.Add(b, uint32(a)+2000)) = base.F64_add(gs, float64(1))
aA:
	eb = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = ee
	Fn9877(m, a+1856, a+1104, a+1088)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	br = *(*float64)(unsafe.Add(b, uint32(a)+1856))
	ab = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	bs = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	ac = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	if ac != 1 {
		goto aB
	}
	if ab != 1 {
		goto d
	}
	if base.F64_eq(br, bs) != 0 {
		goto g
	}
	goto d
ay:
	if V == 0 {
		goto r
	}
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = d3
	ca = Fn10003(m, a+1184)
	b = m.M
	if ca == 0 {
		goto r
	}
	goto M
az:
	Z = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = Z
	aa = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = aa
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = d8
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = aa
	Fn9558(m, a+1936, a+1136, a+1120)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = ea
	goto aA
aB:
	B = base.I32_wrap_i64(ab)
	o = base.I32_wrap_i64(ac)
	if o&-129 != 67 {
		goto aC
	}
	if B&-129 == 67 {
		goto aD
	}
aC:
	if o != B {
		goto d
	}
	if o != 4 {
		goto aE
	}
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ei
	ce = Fn10146(m, a+1072, a+1056)
	b = m.M
	if ce == 0 {
		goto g
	}
	goto d
aE:
	if base.I32_trunc_sat_f64_u(br) == base.I32_trunc_sat_f64_u(bs) {
		goto g
	}
	goto d
aD:
	ej = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = em
	cf = Fn10130(m, a+1040, a+1024)
	b = m.M
	if cf == 0 {
		goto d
	}
	goto g
G:
	if h == 0 {
		goto K
	}
	if (base.B2i32(h != 7)|i)&1 == 0 {
		goto K
	}
	ae = 4697520424441872384
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = ae
	af = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = af
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = eq
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = af
	Fn9879(m, a+1936, a+912, a+896)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = ah
	ai = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = ai
	aj = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = aj
	er = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = es
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ag
	Fn9874(m, a+1936, a+880, a+864, a+848)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = eu
	goto n
ar:
	if ad == 0 {
		goto H
	}
	en = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = eo
	cg = Fn10003(m, a+928)
	b = m.M
	if cg == 0 {
		goto H
	}
	goto G
o:
	ar = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	if 1 < uint64(ar+-1) {
		goto aF
	}
	bx = *(*float64)(unsafe.Add(b, uint32(a)+2016))
	by = float64(0)
	if base.F64_gt(bx, by)|base.F64_lt(bx, by) != 1 {
		goto s
	}
	goto b
as:
	if aq == 0 {
		goto o
	}
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = eA
	co = Fn10003(m, a+832)
	b = m.M
	if co != 0 {
		goto b
	}
	goto o
s:
	as = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	if 1 < uint64(as+-1) {
		goto aG
	}
	bz = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	bA = float64(0)
	if base.F64_gt(bz, bA)|base.F64_lt(bz, bA) == 1 {
		goto N
	}
	goto b
aF:
	if ar == 0 {
		goto s
	}
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = eC
	cp = Fn10003(m, a+816)
	b = m.M
	if cp != 0 {
		goto b
	}
	goto s
N:
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = 4697656523365548032
	goto b
aG:
	if as == 0 {
		goto b
	}
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = eE
	cq = Fn10003(m, a+800)
	b = m.M
	if cq == 0 {
		goto b
	}
	goto N
h:
	cP = *(*int32)(unsafe.Add(b, uint32(a)+1976))
	if cP != 0 {
		goto aH
	}
	gD = *(*float64)(unsafe.Add(b, uint32(a)+1968))
	if base.I32_trunc_sat_f64_u(gD) == 0 {
		goto aI
	}
aH:
	w = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = w
	fT = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = fT
	if w == 0 {
		goto aJ
	}
	if w != 7 {
		goto O
	}
	gE = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	if base.I32_trunc_sat_f64_u(gE) != 0 {
		goto O
	}
aJ:
	Fn10017(m, 42, 1110960)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn10017(m, 42, 1110960)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	au = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	if 1 < uint64(au+-1) {
		goto aK
	}
	bD = *(*float64)(unsafe.Add(b, uint32(a)+2048))
	bE = float64(0)
	if base.F64_gt(bD, bE)|base.F64_lt(bD, bE) == 1 {
		goto Q
	}
t:
	cA = *(*int32)(unsafe.Add(b, uint32(a)+1976))
	if cA != 0 {
		goto aL
	}
	gx = *(*float64)(unsafe.Add(b, uint32(a)+1968))
	if base.I32_trunc_sat_f64_u(gx) == 0 {
		goto aM
	}
aL:
	v = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = v
	fb = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = fb
	if v == 0 {
		goto aN
	}
	if v != 7 {
		goto R
	}
	gy = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	if base.I32_trunc_sat_f64_u(gy) != 0 {
		goto R
	}
aN:
	Fn10017(m, 42, 1110960)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	if at == 0 {
		goto l
	}
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = eO
	cu = Fn10003(m, a+752)
	b = m.M
	if cu != 0 {
		goto e
	}
	goto l
Q:
	p = *(*int32)(unsafe.Add(b, uint32(a)+2104))
	if p < 6 {
		goto u
	}
	gu = *(*float64)(unsafe.Add(b, uint32(a)+2096))
	if base.B2i32(p == 7)&base.B2i32(base.I32_trunc_sat_f64_u(gu) == 0) != 0 {
		goto u
	}
	if p|128 == 195 {
		goto u
	}
	av = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = av
	aw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = aw
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = eS
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aw
	Fn9293(m, a+1936, a+720, a+704)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = eU
aO:
	ax = 4697520424441872384
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = ax
	ay = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = ay
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = eY
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = ay
	Fn9233(m, a+1936, a+688, a+672)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = az
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = eZ
	if az != 1 {
		goto S
	}
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	if e0 != 1 {
		goto S
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = 1
	gv = *(*float64)(unsafe.Add(b, uint32(a)+2000))
	gw = *(*float64)(unsafe.Add(b, uint32(a)+2048))
	*(*float64)(unsafe.Add(b, uint32(a)+1984)) = base.F64_add(gv, gw)
aP:
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = fa
	Fn9878(m, a+1936, a+624, a+608)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	bF = *(*float64)(unsafe.Add(b, uint32(a)+1936))
	aA = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	if base.I32_wrap_i64(aA) != 0 {
		goto aQ
	}
	if base.I32_trunc_sat_f64_u(bF) == 0 {
		goto t
	}
aQ:
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = aA
	*(*float64)(unsafe.Add(b, uint32(a)+2064)) = bF
	goto e
aK:
	if au == 0 {
		goto t
	}
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = eQ
	cv = Fn10003(m, a+736)
	b = m.M
	if cv == 0 {
		goto t
	}
	goto Q
u:
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = eW
	goto aO
S:
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = e4
	Fn9558(m, a+1936, a+656, a+640)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = e6
	goto aP
aM:
	aH = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	if 1 < uint64(aH+-1) {
		goto aR
	}
	bG = *(*float64)(unsafe.Add(b, uint32(a)+2032))
	bH = float64(0)
	if base.F64_gt(bG, bH)|base.F64_lt(bG, bH) == 1 {
		goto T
	}
	goto e
R:
	aB = 4697520424441872384
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = aB
	aC = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = aC
	fc = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = fd
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aC
	Fn9879(m, a+1936, a+592, a+576)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = aE
	aF = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = aF
	aG = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aG
	fe = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ff
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aD
	Fn9874(m, a+2064, a+560, a+544, a+528)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto e
T:
	if e == 0 {
		goto P
	}
	if (base.B2i32(e != 7)|f)&1 == 0 {
		goto P
	}
	aI = 4697520424441872384
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = aI
	aJ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = aJ
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = fj
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aJ
	Fn9879(m, a+1936, a+496, a+480)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = aK
	fk = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = fk
	if aK != 1 {
		goto aS
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = 1
	gz = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	*(*float64)(unsafe.Add(b, uint32(a)+2000)) = base.F64_add(gz, float64(1))
aT:
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = fs
	Fn9877(m, a+1936, a+432, a+416)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = fu
	goto e
aR:
	if aH == 0 {
		goto e
	}
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = fh
	cE = Fn10003(m, a+512)
	b = m.M
	if cE == 0 {
		goto e
	}
	goto T
aS:
	aL = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = aL
	aM = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = aM
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = fm
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aM
	Fn9558(m, a+1936, a+464, a+448)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = fo
	goto aT
m:
	aO = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	if 1 < uint64(aO+-1) {
		goto aU
	}
	bK = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	bL = float64(0)
	if base.F64_gt(bK, bL)|base.F64_lt(bK, bL) == 1 {
		goto U
	}
	goto h
ao:
	if aN == 0 {
		goto m
	}
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = fw
	cI = Fn10003(m, a+400)
	b = m.M
	if cI == 0 {
		goto m
	}
	d = a + 2048
	goto c
U:
	q = *(*int32)(unsafe.Add(b, uint32(a)+2104))
	if q < 6 {
		goto v
	}
	gA = *(*float64)(unsafe.Add(b, uint32(a)+2096))
	if base.B2i32(q == 7)&base.B2i32(base.I32_trunc_sat_f64_u(gA) == 0) != 0 {
		goto v
	}
	if q|128 == 195 {
		goto v
	}
	aP = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = aP
	aQ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = aQ
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = fA
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aQ
	Fn9293(m, a+1936, a+368, a+352)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = fC
aV:
	aR = 4697520424441872384
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = aR
	aS = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = aS
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = fG
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aS
	Fn9233(m, a+1936, a+336, a+320)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = aT
	fH = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = fH
	if aT != 1 {
		goto V
	}
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	if fI != 1 {
		goto V
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = 1
	gB = *(*float64)(unsafe.Add(b, uint32(a)+2000))
	gC = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	*(*float64)(unsafe.Add(b, uint32(a)+1984)) = base.F64_add(gB, gC)
aW:
	fP = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = fS
	Fn9878(m, a+1936, a+272, a+256)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	bM = *(*float64)(unsafe.Add(b, uint32(a)+1936))
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	if base.I32_wrap_i64(aU) != 0 {
		goto aX
	}
	if base.I32_trunc_sat_f64_u(bM) == 0 {
		goto h
	}
aX:
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = aU
	*(*float64)(unsafe.Add(b, uint32(a)+2048)) = bM
	d = a + 2048
	goto c
aU:
	if aO == 0 {
		goto h
	}
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = fy
	cJ = Fn10003(m, a+384)
	b = m.M
	if cJ == 0 {
		goto h
	}
	goto U
v:
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = fE
	goto aV
V:
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = fM
	Fn9558(m, a+1936, a+304, a+288)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = fO
	goto aW
aI:
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	if 1 < uint64(a0+-1) {
		goto aY
	}
	bN = *(*float64)(unsafe.Add(b, uint32(a)+2016))
	bO = float64(0)
	if base.F64_gt(bN, bO)|base.F64_lt(bN, bO) == 1 {
		goto W
	}
	d = a + 2048
	goto c
O:
	aV = 4697520424441872384
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = aV
	aW = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = aW
	fU = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = fV
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aW
	Fn9879(m, a+1936, a+240, a+224)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = aX
	fW = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = fW
	if aX != 1 {
		goto aZ
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = 1
	gF = *(*float64)(unsafe.Add(b, uint32(a)+2000))
	*(*float64)(unsafe.Add(b, uint32(a)+1984)) = base.F64_add(gF, float64(1))
a0:
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = f4
	Fn9877(m, a+2048, a+176, a+160)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	d = a + 2048
	goto c
aZ:
	aY = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = aY
	aZ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = aZ
	fX = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = fY
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aZ
	Fn9558(m, a+1936, a+208, a+192)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = f0
	goto a0
W:
	if h == 0 {
		goto D
	}
	if (base.B2i32(h != 7)|i)&1 == 0 {
		goto D
	}
	a1 = 4697520424441872384
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = a1
	a2 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = a2
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f8
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = a2
	Fn9879(m, a+1936, a+128, a+112)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = a3
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = f9
	if a3 != 1 {
		goto a1
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = 1
	gG = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	*(*float64)(unsafe.Add(b, uint32(a)+2000)) = base.F64_add(gG, float64(1))
a2:
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = gh
	Fn9877(m, a+2048, a+64, a+48)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	d = a + 2048
	goto c
aY:
	C = a + 2048
	if a0 == 0 {
		d = C
		goto c
	}
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = f6
	cU = Fn10003(m, a+144)
	b = m.M
	if cU == 0 {
		d = C
		goto c
	}
	goto W
a1:
	a4 = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = a4
	a5 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = a5
	ga = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = gb
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a5
	Fn9558(m, a+1936, a+96, a+80)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = gd
	goto a2
aj:
	c2 = Fn10019(m, E, 72)
	b = m.M
	g = c2
	goto ak
}
