package p17

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p16"
	"unsafe"
)

func Fn92(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, dq, b, aj, bT, bn, bo, bp, bq, s, t, x, w, B, ak, al int32
	var aO, aP, bc, bd, be, bf, bg, br, bs, dr, ad, u, am, an, ds, dt int32
	var bt, bu, bv, du, aQ, aR, aS, aT, aU, dv, bh, bi, dw, bw, bx, dx int32
	var dy, bU, bV, dz, dA, bW, by, bz, aV, bX, dB, dC, bY, dD, bZ, dE int32
	var b0, b1, k, c, l, n, o, p, q, r, e, g, h, i, j, b2 int32
	var f, b3, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, b4, dP, b5, b6 int32
	var dQ, dR, dS, dT, dU, b7, dV, b8, b9, dW, dX, dY, dZ, ca, d0, cb int32
	var cc, d1, d2, d3, d4, bA, y, cd, ce, cf, cg, bB, bj, d5, d6, d7 int32
	var aW, bk, ch, d8, d9, ea, eb, bl, ec, bC, ci, C, ed, D, ee, ef int32
	var eg, eh, ei, cj, ej, ck, cl, ek, el, em, bD, F, G, en, eo, cm int32
	var ao, ep, eq, z, cn, bE, er, es, et, co, eu, ev, cp, cq, ew, ex int32
	var cr, bF, bG, aX, cs, ey, ez, ct, eA, cu, eB, cv, cw, aY, ae, aZ int32
	var a0, ap, aq, ar, a1, a2, a3, a4, a5, a6, as, a7, a8, a9, ba, cx int32
	var bb, eC, eD, eE, eF, eG, eH, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, eI, eJ, P, Q, R, S int32
	var T, U, V, W, X, I, J, K, L, N, Y, Z, aa, ab, O, eK int32
	var eL, eM, eN, eO, eP, eQ, eR, bH, bI, bJ, eS, cy, cz, bK, cA, cB int32
	var eT, bL, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int32
	var e8, e9, fa, fb, fc, fd int32
	var bM, af, fe, ff, fg, fh, fi, fj, fk, d, fl, fm, fn, cC, fo, fp float64
	var cD, fq, ag, cE, bN, cF, bO, fr, ah, cG, bP, cH, cI, bQ, cJ, fs float64
	var ft, fu, cK, cL, aM, fv, fw, aN, fx, H, fy, fz, fA, fB float64
	var v, cM, cN, fC, fD, fE, fF, fG, fH, cO, fI, fJ, fK, cP, fL, cQ int64
	var cR, cS, fM, cT, cU, cV, fN, fO, fP, fQ, fR, cW, cX, fS, fT, fU int64
	var fV, fW, fX, cY, cZ, c0, fY, fZ, f0, f1, c1, f2, f3, f4, f5, c2 int64
	var f6, f7, f8, f9, c3, ga, gb, c4, c5, c6, c7, c8, ac, gc, c9, da int64
	var E, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, db, dc, gn, gp, gq int64
	var gr, gs, gt, gu, gv, dd, bm, de, gw, gx, df, gy, dg, gz, gA, gB int64
	var dh, ai, di, dj, gC, gD, gE, gF, gG, gH, gI, gJ, bR, bS, dk, gK int64
	var gL, gM, gN, gO, dl, dm, gP, gQ, gR, gS, gT, gU, dn, gV, gW, gX int64
	var gY, gZ, g0, g1, g2, g3, g4, do, g5, g6, g7, g8, g9, ha, hb, hc int64
	var hd, dp, he, hf int64
	_, _, _, _, _, _, _, _, _ = dA, dB, dH, ev, ex, ey, eE, eG, eI
	A = 0
	dq = m.G0
	b = dq - 1680
	m.G0 = b
	aj = b + 1552
	bT = -1
	bn = A
	bo = A
	bp = A
	bq = A
	bM = float64(0)
	s = A
	t = A
	x = A
	w = A
	B = A
	ak = A
	al = A
	aO = A
	aP = A
	bc = A
	bd = A
	be = A
	bf = A
	bg = A
	br = A
	bs = A
u:
	switch bT + -1 {
	case 0:
		k = bn
		c = bo
		l = bp
		n = bq
		d = bM
		o = ak
		p = al
		q = aO
		r = aP
		e = bc
		g = bd
		h = be
		i = bf
		j = bg
		b2 = br
		f = bs
		goto g
	case 1:
		aY = bn
		ae = bo
		aZ = bp
		a0 = bq
		aM = bM
		ap = s
		aq = t
		ar = x
		a1 = w
		a2 = B
		a3 = ak
		a4 = al
		a5 = aO
		a6 = aP
		as = bc
		a7 = bd
		a8 = be
		a9 = bf
		ba = bg
		cx = br
		bb = bs
		goto h
	default:
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = v
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = v
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	u = ad + l1
	am = u + 4704
	an = u + 4696
	af = base.F64_convert_i32_u(l1)
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[1]))))
	if ds != 1 {
		goto v
	}
	fe = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[2])))
	if base.F64_eq(fe, float64(5)) != 0 {
		goto w
	}
v:
	dt = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dt == 0 {
		goto x
	}
	cM = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cM
	cN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+1652)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+1660)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cN
	fC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fD
	bt = b + 16
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if bu < 6 {
		goto i
	}
	if bu&2147483519 == 67 {
		goto i
	}
	ff = *(*float64)(unsafe.Add(a, uint32(bt)))
	if base.B2i32(bu != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ff) != 0) != 0 {
		bv = bt
		goto y
	}
i:
	bv = b
y:
	fE = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(bv)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fF
d:
	m.G0 = b + 1680
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	he = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hf
	goto d
A:
	if do == 0 {
		goto B
	}
	hc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hd
	goto d
a:
	eS = int32(m.ExcTag)
	hb = int64(m.ExcVals[0])
	m.ExcPending = 0
	if eS == 0 {
		goto C
	}
	m.ExcPending = 1
D:
	return
j:
	*(*int64)(unsafe.Add(a, uint32(O))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1544)) = H
	dm = int64(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*int64)(unsafe.Add(a, uint32(N))) = dm
	fy = *(*float64)(unsafe.Add(a, uint32(J)))
	*(*float64)(unsafe.Add(a, uint32(b)+1480)) = fy
	if dm != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+1652)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+1660)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = H
	Fn2501(m, 42, 67560)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto b
c:
	eI = 0
	eJ = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = eJ + -1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 4607182418800017408
	dl = 2
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dl
	fx = *(*float64)(unsafe.Add(a, uint32(b)+856))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = 2
	P = at
	Q = au
	R = av
	S = aw
	H = aN
	T = ax
	U = ay
	V = az
	W = aA
	X = aB
	I = aC
	J = aD
	K = aE
	L = aF
	N = aG
	Y = aH
	Z = aI
	aa = aJ
	ab = aK
	O = aL
	goto j
h:
	if cx != 0 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(as))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1480)) = aM
	gH = int64(*(*uint8)(unsafe.Add(a, uint32(ap))))
	*(*int64)(unsafe.Add(a, uint32(ar))) = gH
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = aq
	fv = *(*float64)(unsafe.Add(a, uint32(aq)))
	*(*float64)(unsafe.Add(a, uint32(b)+1448)) = fv
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+1652)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+1660)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = bb
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = aM
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gJ
	Fn2612(m, b+896, b+240, 99856, 1261016)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bR
	dk = int64(*(*uint8)(unsafe.Add(a, uint32(ae)+592)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dk
	fw = *(*float64)(unsafe.Add(a, uint32(ae)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = fw
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+1652)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+1660)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = bb
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bS
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dk
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gO
	Fn1689(m, b+880, b+224, b+208, b+192, b+176)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	eE = 0
	eF = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = eF + -1
	at = aY
	au = ae
	av = aZ
	aw = a0
	aN = aM
	ax = ap
	ay = aq
	az = ar
	aA = a1
	aB = a2
	aC = a3
	aD = a4
	aE = a5
	aF = a6
	aG = as
	aH = a7
	aI = a8
	aJ = a9
	aK = ba
	aL = bb
	goto c
g:
	if b2 != 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1544)) = d
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(b3) & 255
	fl = *(*float64)(unsafe.Add(a, uint32(p)))
	*(*float64)(unsafe.Add(a, uint32(b)+1480)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 4629700416936869888
	cV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cV
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	if fN != cV {
		goto H
	}
	fm = *(*float64)(unsafe.Add(a, uint32(b)+1496))
	if base.F64_lt(fm, float64(32)) != 0 {
		goto k
	}
I:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fT
J:
	if b3&255 != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1652)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1660)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = d
	Fn2501(m, 42, 67560)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto b
w:
	fG = int64(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[4]))))
	du = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[4]))) = uint8(du)
	fg = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[5]))) = 0
	fH = int64(*(*uint8)(unsafe.Add(a, uint32(u)+1632)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fH
	fh = *(*float64)(unsafe.Add(a, uint32(u)+1624))
	*(*float64)(unsafe.Add(a, uint32(b)+1528)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fG
	*(*float64)(unsafe.Add(a, uint32(b)+1512)) = fg
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[6]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cO
	fi = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(b)+1480)) = fi
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = aP
	aQ = b + 1488
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = aQ
	aR = u + 4496
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = aR
	aS = u + 4488
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = aS
	aT = u + 1632
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = aT
	aU = u + 1624
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+1652)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+1660)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cO
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fI
	Fn72(m, b+1296, b+784)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1544)) = af
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(u)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cP
	fj = *(*float64)(unsafe.Add(a, uint32(u)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+1480)) = fj
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = al
	bh = u + 2752
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = bh
	bi = u + 2744
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+1652)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+1660)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cP
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fL
	Fn2612(m, b+1280, b+768, 67848, 1245752)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cQ
	cS = int64(*(*uint8)(unsafe.Add(a, uint32(u)+672)))
	fk = *(*float64)(unsafe.Add(a, uint32(u)+664))
	*(*float64)(unsafe.Add(a, uint32(b)+1480)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = B
	bw = u + 672
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = bw
	bx = u + 664
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+1652)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+1660)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cS
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fM
	Fn2612(m, b+1264, b+752, 72416, 1245824)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	dy = 0
	bU = *(*int32)(unsafe.Add(a, _consts[3]))
	bV = bU + 1
	*(*int32)(unsafe.Add(a, _consts[3])) = bV
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = dy
	dz = *(*int32)(unsafe.Add(a, _consts[8]))
	if bU < dz {
		bZ = bV
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+1652)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+1660)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = af
	dA = 0
	bW = *(*int32)(unsafe.Add(a, _consts[3]))
	by = *(*int32)(unsafe.Add(a, _consts[8]))
	if bW <= by {
		bX = by
		goto L
	}
	bz = by
M:
	if bz != 0 {
		goto N
	}
	aV = 8
O:
	if aV < bW {
		bz = aV
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = aV
	bX = aV
L:
	dB = 0
	dC = *(*int32)(unsafe.Add(a, _consts[9]))
	bY = Fn906(m, dC, bX*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[9])) = bY
	if bY != 0 {
		goto P
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
l:
	dE = *(*int32)(unsafe.Add(a, _consts[9]))
	b0 = dE + bZ*164 + -164
	b1 = b + 804
	if b1 == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1
	k = ad
	c = u
	l = am
	n = an
	d = af
	o = bw
	p = bx
	q = bh
	r = bi
	e = aQ
	g = aR
	h = aS
	i = aT
	j = aU
	b2 = 0
	f = aj
	goto g
P:
	dD = *(*int32)(unsafe.Add(a, _consts[3]))
	bZ = dD
	goto l
N:
	aV = bz << 1
	goto O
Q:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	dH = 0
	dI = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = dI + -1
	cW = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cW
	cX = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = 1
	P = k
	Q = c
	R = l
	S = n
	H = d
	T = s
	U = t
	V = x
	W = w
	X = B
	I = o
	J = p
	K = q
	L = r
	N = e
	Y = g
	Z = h
	aa = i
	ab = j
	O = f
	goto j
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 4629700416936869888
	goto J
H:
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1652)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1660)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = d
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fR
	dF = Fn2606(m, b+736, b+720)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	if dF != 1 {
		goto I
	}
	goto k
K:
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1652)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1660)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = d
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fX
	Fn1531(m, b+1392, b+704, 72416, b+688, 1245896, 1)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	cY = int64(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*int64)(unsafe.Add(a, uint32(e))) = cY
	fn = *(*float64)(unsafe.Add(a, uint32(r)))
	*(*float64)(unsafe.Add(a, uint32(b)+1480)) = fn
	if cY != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1652)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1660)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = d
	Fn2501(m, 42, 67560)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto b
R:
	cZ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cZ
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1652)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1660)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = d
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cZ
	Fn1531(m, b+1248, b+672, 67848, b+656, 1245968, 1)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = f1
	cC = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(a, uint32(b)+1560)) = cC
	c1 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c1
	*(*float64)(unsafe.Add(a, uint32(b)+1496)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = c1
	dN = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = uint8(dN)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1652)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1660)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = d
	dO = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[14]))
	if b4 == dO {
		goto m
	}
	if uint32(l1) < uint32(b4) {
		goto S
	}
	dP = *(*int32)(unsafe.Add(a, _consts[15]))
	b5 = int32(uint32(l1) >> 5)
	b6 = dP + b5&134217472 + b5&224
	f2 = *(*int64)(unsafe.Add(a, uint32(b6)))
	f3 = *(*int64)(unsafe.Add(a, uint32(b6)+16))
	if f2&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(f3^-1) == 0 {
		goto m
	}
S:
	dQ = *(*int32)(unsafe.Add(a, _consts[16]))
	dR = 1
	*(*uint8)(unsafe.Add(a, uint32(dQ+int32(uint32(l1)>>9)))) = uint8(dR)
m:
	f4 = int64(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = f4
	fo = *(*float64)(unsafe.Add(a, uint32(j)))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = fo
	f5 = int64(*(*uint8)(unsafe.Add(a, uint32(g))))
	fp = *(*float64)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = fp
	c2 = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = f5
	dS = 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(dS)
	*(*int64)(unsafe.Add(a, uint32(f))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1544)) = d
	*(*int64)(unsafe.Add(a, uint32(j))) = c2
	dT = 7
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(dT)
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1652)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1660)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = d
	dU = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[14]))
	if b7 == dU {
		goto n
	}
	if uint32(l1) < uint32(b7) {
		goto T
	}
	dV = *(*int32)(unsafe.Add(a, _consts[15]))
	b8 = int32(uint32(l1) >> 5)
	b9 = dV + b8&134217472 + b8&224
	f6 = *(*int64)(unsafe.Add(a, uint32(b9)))
	f7 = *(*int64)(unsafe.Add(a, uint32(b9)+16))
	if f6&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(f7^-1) == 0 {
		goto n
	}
T:
	dW = *(*int32)(unsafe.Add(a, _consts[16]))
	dX = 1
	*(*uint8)(unsafe.Add(a, uint32(dW+int32(uint32(l1)>>9)))) = uint8(dX)
n:
	dY = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = uint8(dY)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1652)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1660)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = d
	dZ = 0
	ca = *(*int32)(unsafe.Add(a, _consts[14]))
	if ca == dZ {
		goto o
	}
	if uint32(l1) < uint32(ca) {
		goto U
	}
	d0 = *(*int32)(unsafe.Add(a, _consts[15]))
	cb = int32(uint32(l1) >> 5)
	cc = d0 + cb&134217472 + cb&224
	f8 = *(*int64)(unsafe.Add(a, uint32(cc)))
	f9 = *(*int64)(unsafe.Add(a, uint32(cc)+16))
	if f8&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(f9^-1) == 0 {
		goto o
	}
U:
	d1 = *(*int32)(unsafe.Add(a, _consts[16]))
	d2 = 1
	*(*uint8)(unsafe.Add(a, uint32(d1+int32(uint32(l1)>>9)))) = uint8(d2)
o:
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	d3 = 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(d3)
	c3 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2544)))
	*(*int64)(unsafe.Add(a, uint32(e))) = c3
	cD = *(*float64)(unsafe.Add(a, uint32(c)+2536))
	*(*float64)(unsafe.Add(a, uint32(b)+1480)) = cD
	if c3 == 1 {
		ag = cD
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1652)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1660)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = d
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gb
	Fn1001(m, b+1216, b+640)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	fq = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	ag = fq
V:
	if base.F64_lt(base.F64_abs(ag), float64(9.223372036854776e+18)) == 0 {
		goto W
	}
	y = B
	cd = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ag))
X:
	if cd&6 == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1652)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1660)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = d
	ce = 72
	cf = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(cf<<1)+uint32(_consts[20]))))
	bB = cf * 12
	bj = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[21])))
	d5 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[22])))
	if uint32(d5) <= uint32(bj) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[21]))) = bj + cg
	d6 = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*uint8)(unsafe.Add(a, uint32(d6+int32(uint32(bj)>>4)))) = uint8(ce)
	aW = bj
aa:
	bk = k + aW
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = aW + 16
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(bk))) = ch
	*(*int64)(unsafe.Add(a, uint32(bk)+8)) = 2
	c4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c4
	c5 = 4644530629772312576
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+1660)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1652)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c5
	Fn2574(m, aW, ch, b+624)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = 1
	c6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c6
	c7 = 4644530629772312576
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c7
	c8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c8
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(aW)
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1652)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1660)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c6
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c8
	Fn776(m, b+1184, b+608, b+592, b+576, b+560)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = da
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1652)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1660)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = E
	Fn984(m, b+1104, b+544, b+528, b+512, b+496)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1652)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1660)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = d
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ge
	Fn2499(m, b+480)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto b
W:
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1652)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1660)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = d
	if 9218868437227405311 < base.I64_reinterpret_f64(ag)&9223372036854775807 {
		bA = 0
		goto ab
	}
	cE = float64(4.294967296e+09)
	bN = base.F64_copysign(base.F64_sub(ag, base.F64_mul(base.F64_trunc(base.F64_mul(ag, float64(2.3283064365386963e-10))), cE)), ag)
	if base.F64_lt(bN, float64(0)) != 0 {
		goto ac
	}
	cF = bN
ad:
	bA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cF))
ab:
	y = bA
	cd = bA
	goto X
ac:
	cF = base.F64_add(bN, cE)
	goto ad
Y:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2544)))
	*(*int64)(unsafe.Add(a, uint32(f))) = 37
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(bl)
	*(*float64)(unsafe.Add(a, uint32(b)+1544)) = d
	bO = *(*float64)(unsafe.Add(a, uint32(c)+2536))
	*(*float64)(unsafe.Add(a, uint32(b)+1480)) = bO
	if bl == 1 {
		ah = bO
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1652)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1660)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = d
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gg
	Fn1001(m, b+1040, b+464)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	fr = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	ah = fr
ae:
	if base.F64_lt(base.F64_abs(ah), float64(9.223372036854776e+18)) == 0 {
		goto af
	}
	ci = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ah))
	C = w
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = 1
	cI = base.F64_convert_i32_s(ci | 4)
	*(*float64)(unsafe.Add(a, uint32(b)+1448)) = cI
	ed = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2544)) = uint8(ed)
	*(*float64)(unsafe.Add(a, uint32(c)+2536)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = j
	D = b + 1456
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1652)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1660)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = d
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gi
	Fn2612(m, b+1544, b+448, 69792, 1250360)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1652)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1660)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = f
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gk
	Fn510(m, b+1024, l1, b+432)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1652)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1660)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = d
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gm
	Fn2612(m, b+1008, b+416, 69792, 1260872)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1652)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1660)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = d
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = db
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gt
	Fn869(m, b+992, l1, b+400, b+384, b+368, b+352)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 37
	*(*float64)(unsafe.Add(a, uint32(c)+2536)) = bO
	*(*uint8)(unsafe.Add(a, uint32(c)+2544)) = uint8(bl)
	*(*float64)(unsafe.Add(a, uint32(b)+1544)) = d
	if uint32(bl) < 3 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1652)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1660)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = d
	ei = 0
	cj = *(*int32)(unsafe.Add(a, _consts[14]))
	if cj == ei {
		goto f
	}
	if uint32(l1) < uint32(cj) {
		goto ah
	}
	ej = *(*int32)(unsafe.Add(a, _consts[15]))
	ck = int32(uint32(l1) >> 5)
	cl = ej + ck&134217472 + ck&224
	gu = *(*int64)(unsafe.Add(a, uint32(cl)))
	gv = *(*int64)(unsafe.Add(a, uint32(cl)+16))
	if gu&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(gv^-1) == 0 {
		goto f
	}
ah:
	ek = *(*int32)(unsafe.Add(a, _consts[16]))
	el = 1
	*(*uint8)(unsafe.Add(a, uint32(ek+int32(uint32(l1)>>9)))) = uint8(el)
f:
	dd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dd
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bm
	de = 2
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1652)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1660)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = de
	Fn91(m, b+944, l1, b+336, b+320)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1544)) = d
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	bQ = *(*float64)(unsafe.Add(a, uint32(c)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+1576)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = base.I64_extend_i32_u(bD) & 255
	F = c + 576
	G = c + 568
	if 1 < uint32((bD+-1)&255) {
		goto ai
	}
	cJ = float64(0)
	if base.F64_gt(bQ, cJ)|base.F64_lt(bQ, cJ) == 1 {
		goto p
	}
	at = k
	au = c
	av = l
	aw = n
	aN = d
	ax = F
	ay = G
	az = D
	aA = C
	aB = y
	aC = o
	aD = p
	aE = q
	aF = r
	aG = e
	aH = g
	aI = h
	aJ = i
	aK = j
	aL = f
	goto c
Z:
	d7 = Fn2503(m, cg, ce)
	a = m.M
	aW = d7
	goto aa
af:
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1652)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1660)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = d
	if 9218868437227405311 < base.I64_reinterpret_f64(ah)&9223372036854775807 {
		bC = 0
		goto aj
	}
	cG = float64(4.294967296e+09)
	bP = base.F64_copysign(base.F64_sub(ah, base.F64_mul(base.F64_trunc(base.F64_mul(ah, float64(2.3283064365386963e-10))), cG)), ah)
	if base.F64_lt(bP, float64(0)) != 0 {
		goto ak
	}
	cH = bP
al:
	bC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cH))
aj:
	ci = bC
	C = bC
	goto ag
ak:
	cH = base.F64_add(bP, cG)
	goto al
p:
	*(*int64)(unsafe.Add(a, uint32(e))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1480)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = F
	df = int64(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = df
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = G
	fs = *(*float64)(unsafe.Add(a, uint32(G)))
	*(*float64)(unsafe.Add(a, uint32(b)+1448)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1652)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1660)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = df
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gy
	Fn2612(m, b+928, b+288, 99856, 1260944)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dg
	gz = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gz
	cm = base.I32_wrap_i64(dg)
	if cm != 33 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1652)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1660)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = d
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gB
	ao = b + 912
	ep = 0
	eq = m.G0
	z = eq - 48
	m.G0 = z
	cn = *(*int32)(unsafe.Add(a, _consts[0]))
	ft = *(*float64)(unsafe.Add(a, uint32(b+272)))
	bE = cn + base.I32_trunc_sat_f64_u(ft)
	er = *(*int32)(unsafe.Add(a, uint32(bE)))
	if er == ep {
		goto an
	}
	es = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	if es != 0 {
		goto ao
	}
an:
	dh = 0
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = dh
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = dh
e:
	dj = *(*int64)(unsafe.Add(a, uint32(z)+40))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = dj
	gC = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = gC
	co = base.I32_wrap_i64(dj)
	if co == 33 {
		goto ap
	}
	if co != 6 {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(ao))) = 4665034322607079424
q:
	m.G0 = z + 48
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1652)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1660)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = d
	gF = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gG
	eu = Fn2593(m, b+256, 7560, 8)
	a = m.M
	cL = base.F64_convert_i32_s(eu)
ar:
	if base.F64_eq(cL, float64(0)) != 0 {
		at = k
		au = c
		av = l
		aw = n
		aN = d
		ax = F
		ay = G
		az = D
		aA = C
		aB = y
		aC = o
		aD = p
		aE = q
		aF = r
		aG = e
		aH = g
		aI = h
		aJ = i
		aK = j
		aL = f
		goto c
	}
	ev = 0
	cp = *(*int32)(unsafe.Add(a, _consts[3]))
	cq = cp + 1
	*(*int32)(unsafe.Add(a, _consts[3])) = cq
	ew = *(*int32)(unsafe.Add(a, _consts[8]))
	if cp < ew {
		cu = cq
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1652)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1660)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = d
	ex = 0
	cr = *(*int32)(unsafe.Add(a, _consts[3]))
	bF = *(*int32)(unsafe.Add(a, _consts[8]))
	if cr <= bF {
		cs = bF
		goto as
	}
	bG = bF
at:
	if bG != 0 {
		goto au
	}
	aX = 8
av:
	if aX < cr {
		bG = aX
		goto at
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = aX
	cs = aX
as:
	ey = 0
	ez = *(*int32)(unsafe.Add(a, _consts[9]))
	ct = Fn906(m, ez, cs*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[9])) = ct
	if ct != 0 {
		goto aw
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	if bD&255 == 0 {
		at = k
		au = c
		av = l
		aw = n
		aN = d
		ax = F
		ay = G
		az = D
		aA = C
		aB = y
		aC = o
		aD = p
		aE = q
		aF = r
		aG = e
		aH = g
		aI = h
		aJ = i
		aK = j
		aL = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1652)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1660)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = d
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gx
	en = Fn2487(m, b+304)
	a = m.M
	if en == 0 {
		at = k
		au = c
		av = l
		aw = n
		aN = d
		ax = F
		ay = G
		az = D
		aA = C
		aB = y
		aC = o
		aD = p
		aE = q
		aF = r
		aG = e
		aH = g
		aI = h
		aJ = i
		aK = j
		aL = f
		goto c
	}
	goto p
am:
	if cm == 6 {
		goto ax
	}
	cK = float64(0)
ay:
	cL = cK
	goto ar
ao:
	et = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	ai = *(*int64)(unsafe.Add(a, uint32(cn+et)))
	if ai == 0 {
		di = 0
		*(*int64)(unsafe.Add(a, uint32(z)+40)) = di
		*(*int64)(unsafe.Add(a, uint32(z)+32)) = di
		goto e
	}
	if !(18444492273895866367 < uint64(ai)) {
		*(*int64)(unsafe.Add(a, uint32(z)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(z)+32)) = ai
		goto e
	}
	if ai&4398046511104 != 0 {
		Fn2482(m, z+32, ai)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = int64(uint64(ai)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(z)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(ai))
	goto e
aq:
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(ao))) = 4665051914793123840
	goto q
ap:
	gD = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(z))) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = gE
	Fn1283(m, z+32, z)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 195
	fu = *(*float64)(unsafe.Add(a, uint32(z)+32))
	*(*float64)(unsafe.Add(a, uint32(ao))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(fu))
	goto q
ax:
	cK = float64(1)
	goto ay
r:
	eB = *(*int32)(unsafe.Add(a, _consts[9]))
	cv = eB + cu*164 + -164
	cw = b + 804
	if cw == 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(cv))) = cw
	aY = k
	ae = c
	aZ = l
	a0 = n
	aM = d
	ap = F
	aq = G
	ar = D
	a1 = C
	a2 = y
	a3 = o
	a4 = p
	a5 = q
	a6 = r
	as = e
	a7 = g
	a8 = h
	a9 = i
	ba = j
	cx = 0
	bb = f
	goto h
aw:
	eA = *(*int32)(unsafe.Add(a, _consts[3]))
	cu = eA
	goto r
au:
	aX = bG << 1
	goto av
az:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	eG = 0
	eH = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = eH + -1
	at = aY
	au = ae
	av = aZ
	aw = a0
	aN = aM
	ax = ap
	ay = aq
	az = ar
	aA = a1
	aB = a2
	aC = a3
	aD = a4
	aE = a5
	aF = a6
	aG = as
	aH = a7
	aI = a8
	aJ = a9
	aK = ba
	aL = bb
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+1652)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+1660)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = O
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gS
	Fn1531(m, b+840, b+160, 72416, b+144, 1261088, 1)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = H
	dn = int64(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dn
	fz = *(*float64)(unsafe.Add(a, uint32(L)))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = fz
	if dn != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+1652)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+1660)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = H
	Fn2501(m, 42, 67560)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	goto b
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+1652)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+1660)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = O
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gY
	Fn1531(m, b+824, b+128, 67848, b+112, 1261160, 1)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+1652)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+1660)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = H
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g2
	Fn90(m, b+808, l1, b+96, b+80)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b)+1428))
	if eP != 1 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+1652)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+1660)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = H
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g4
	Fn2499(m, b+32)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	goto b
aB:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+1428))
	do = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if eR != 2 {
		goto A
	}
	if do == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+1652)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+1660)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = H
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g8
	bH = b + 64
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	if bI < 6 {
		goto s
	}
	if bI&2147483519 == 67 {
		goto s
	}
	fA = *(*float64)(unsafe.Add(a, uint32(bH)))
	if base.B2i32(bI != 7)|base.B2i32(base.I32_trunc_sat_f64_u(fA) != 0) != 0 {
		bJ = bH
		goto aC
	}
s:
	bJ = b + 48
aC:
	g9 = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(bJ)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ha
	goto d
C:
	cy = int32(hb)
	m.G0 = b
	cz = *(*int32)(unsafe.Add(a, uint32(cy+4)))
	bK = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = b + 804
	cB = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if cB == 0 {
		goto t
	}
	if cA == 0 {
		goto t
	}
	eT = *(*int32)(unsafe.Add(a, uint32(bK)))
	if eT == cA {
		goto aD
	}
	bL = 0
aE:
	if bL != 0 {
		fB = *(*float64)(unsafe.Add(a, uint32(b)+1672))
		eU = *(*int32)(unsafe.Add(a, uint32(b)+1668))
		eV = *(*int32)(unsafe.Add(a, uint32(b)+1664))
		eW = *(*int32)(unsafe.Add(a, uint32(b)+1660))
		eX = *(*int32)(unsafe.Add(a, uint32(b)+1656))
		eY = *(*int32)(unsafe.Add(a, uint32(b)+1652))
		eZ = *(*int32)(unsafe.Add(a, uint32(b)+1648))
		e0 = *(*int32)(unsafe.Add(a, uint32(b)+1644))
		e1 = *(*int32)(unsafe.Add(a, uint32(b)+1640))
		e2 = *(*int32)(unsafe.Add(a, uint32(b)+1636))
		e3 = *(*int32)(unsafe.Add(a, uint32(b)+1632))
		e4 = *(*int32)(unsafe.Add(a, uint32(b)+1628))
		e5 = *(*int32)(unsafe.Add(a, uint32(b)+1624))
		e6 = *(*int32)(unsafe.Add(a, uint32(b)+1620))
		e7 = *(*int32)(unsafe.Add(a, uint32(b)+1616))
		e8 = *(*int32)(unsafe.Add(a, uint32(b)+1612))
		e9 = *(*int32)(unsafe.Add(a, uint32(b)+1608))
		fa = *(*int32)(unsafe.Add(a, uint32(b)+1604))
		fb = *(*int32)(unsafe.Add(a, uint32(b)+1600))
		fc = *(*int32)(unsafe.Add(a, uint32(b)+1596))
		bT = bL
		bn = eV
		bo = eW
		bp = eY
		bq = eX
		bM = fB
		s = fc
		t = fb
		x = fa
		w = e9
		B = e8
		ak = e7
		al = e6
		aO = e5
		aP = e4
		bc = e3
		bd = e2
		be = e1
		bf = e0
		bg = eZ
		br = cz
		bs = eU
		goto u
	}
	Fn20(m, bK, cz)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	bL = cB
	goto aE
B:
	dp = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dp
	*(*int64)(unsafe.Add(a, uint32(l0))) = dp
	goto d
}
func Fn156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, cv, cw, cx, cy, ai, cz, cA, F, aj, ak, cB, cC, cD, cE, cF int64
	var cG, cH, cI, al, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int64
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, am, c6, c7, an, c8 int64
	var c9, ao, ap, da, db, dc, dd, de, df, dg, dh, aq, ar, k, di, dj int64
	var dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz int64
	var as, at, dA, au, dB, dC, dD, dE, dF, dG, dH, P, dI, av, dJ, dK int64
	var dL, dM, l, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ int64
	var d0, d1, d2, d3, d4, aw, ax, d5, ay, d6, d7, d8, d9, ea, eb, ec int64
	var ed, ee, az, aA, Q, ef, eg, eh, ei, ej, R, ek, el, em, n, en int64
	var eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD int64
	var eE, aB, aC, eF, aD, eG, eH, eI, aE, aF, eJ, eK, aG, aH, eL, eM int64
	var o, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1 int64
	var e2, aI, aJ, e3, aK, e4, e5, e6, aL, aM, e7, e8, e9, fa, fb, fc int64
	var aN, aO, fd, fe, aP, aQ, aR, aS, ff, fg, fh, fi, fj, fk, aT, aU int64
	var fl, fm, fn, fo, aV, aW, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy int64
	var fz, fA, aX, fB, aY, aZ, fC, fD, fE, fF, fG, fH, a0, a1, fI, fJ int64
	var a2, a3, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, p, fU, fV, fW int64
	var fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, a4 int64
	var a5, gc, a6, gd, ge, gf, gg, gh, gi, gj, S, gk, a7, gl, gm, gn int64
	var gp, a8, q, a9, ba, gq, bb, gr, gs, gt, gu, gv, gw, gx, gy, gz int64
	var gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, bc, bd, gM, gN int64
	var gO, gP, be, gQ, gR, bf, r, bg, bh, gS, bi, gT, gU, gV, gW, gX int64
	var gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd int64
	var he, hf, bj, bk, hg, hh, s, hi, hj, hk, hl, hm, hn, ho, hp, hq int64
	var hr, hs, ht, hu, hv, hw, hx, hy, hz, bl, bm, hA, bn, hB, hC, hD int64
	var hE, hF, hG, hH, bo, bp, T, hI, hJ, hK, t, hL, hM, hN, hO, hP int64
	var hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, bq, br, h3 int64
	var bs, h4, h5, h6, h7, h8, h9, ia, bt, bu, bv, ib, ic, bw int64
	var id, b, ie, ig, bx, ih, by, bz, U, G, ii, ij, ik, il, H, im int32
	var in, I, bA, bB, bC, g, bD, J, io, ip, iq, ir, is, h, it, iu int32
	var iv, iw, ix, iy, iz, iA, iB, V, iC, iD, iE, bE, u, bF, W, iF int32
	var iG, iH, bG, iI, iJ, iK, iL, iM, bH, bI, bJ, iN, bK, bL, v, bM int32
	var X, iO, iP, iQ, bN, iR, iS, iT, iU, iV, iW, iX, iY, bO, w, bP int32
	var Y, iZ, i0, i1, bQ, i2, i3, i4, i5, i6, i7, i8, i9, bR, x, bS int32
	var Z, ja, jb, jc, bT, jd, je, jf, jg, aa, jh, ji, jj, jk, bU, K int32
	var jl, jm, jn, jo, L, jp, ab, jq, jr, i, f, js, jt, ju, jv, jw int32
	var jx, bV, y, bW, ac, jy, jz, jA, bX, jB, jC, jD, jE, jF, bY, bZ int32
	var jG, b0, z, b1, ad, jH, jI, jJ, b2, jK, jL, jM, jN, jO, jP, jQ int32
	var b3, A, j, b4, b5, ae, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0 int32
	var j1, j2, b6, B, b7, af, j3, j4, j5, b8, j6, j7, j8, j9, ka, kb int32
	var b9, C, ca, ag, kc, kd, ke, cb, kf, kg, kh, ki, cc, kj, kk int32
	var cd, ce, kl, D, km, kn, e, ko, kp, kq, kr, ks, N, O, cf, cg float64
	var kt, ch, ci, cj, ck, ku, kv, kw, kx, E, ky, cl, kz, d, kA, kB float64
	var kC, cm, cn, kD, co, cp, kE, kF, ah, cq, kG, cr, cs, kH, kI, ct float64
	var kJ, cu float64
	_, _, _, _, _, _ = io, it, iu, iN, js, jt
	c = 0
	id = m.G0
	b = id - 2624
	m.G0 = b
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
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = cw
	Fn2612(m, b+2608, b+1984, 94336, 1166120)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(l2))) = cy
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(ai+-1) {
		goto ar
	}
	cd = *(*float64)(unsafe.Add(a, uint32(l3)))
	ce = float64(0)
	if base.F64_gt(cd, ce)|base.F64_lt(cd, ce) == 1 {
		goto L
	}
M:
	fz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fA
	Fn726(m, b+2368, b+864)
	a = m.M
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aX
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = fB
	ab = base.I32_wrap_i64(aX)
	if ab < 6 {
		goto i
	}
	kz = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	if base.B2i32(ab == 7)&base.B2i32(base.I32_trunc_sat_f64_u(kz) == 0) != 0 {
		goto i
	}
	if ab|128 == 195 {
		goto i
	}
	aY = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = aY
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aZ
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aZ
	Fn1127(m, b+2368, b+848, b+832)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = fF
as:
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = a0
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a0
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fJ
	Fn1168(m, l4, b+816, b+800)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 7
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = a2
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	js = base.B2i32(f != 72)
	jt = base.B2i32(f&-129 != 67)
	d = float64(0)
at:
	a3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = a3
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = a3
	if f != 72 {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 1
	kA = *(*float64)(unsafe.Add(a, uint32(l2)))
	ju = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(kA))))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_u(ju)
av:
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if fP != 1 {
		goto aw
	}
	kB = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	if base.F64_lt(d, kB) != 0 {
		goto N
	}
ax:
	bt = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if bt != 7 {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 2
	kJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	cc = base.I32_trunc_sat_f64_u(kJ)
	if cc != 0 {
		goto az
	}
	cu = float64(0)
aA:
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = cu
	if cc != 0 {
		goto O
	}
b:
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bw
	*(*int64)(unsafe.Add(a, uint32(l0))) = bw
	m.G0 = b + 2624
	return
a:
	return
aB:
	Fn2501(m, 42, 67560)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bx = b + 2368
	ih = 2
	by = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(by<<1)+uint32(_consts[20]))))
	U = by * 12
	G = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[21])))
	ii = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[22])))
	if uint32(ii) <= uint32(G) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[21]))) = G + bz
	ij = *(*int32)(unsafe.Add(a, _consts[23]))
	ik = 7
	*(*uint8)(unsafe.Add(a, uint32(ij+int32(uint32(G)>>4)))) = uint8(ik)
	H = G
aD:
	*(*int64)(unsafe.Add(a, uint32(bx)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bx))) = base.F64_convert_i32_u(H)
	im = 0
	in = *(*int32)(unsafe.Add(a, _consts[0]))
	I = in + H
	*(*uint16)(unsafe.Add(a, uint32(I)+2)) = uint16(ih)
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(im)
	*(*int64)(unsafe.Add(a, uint32(I)+4)) = 65536
	bA = H + 16
	bB = 2147483647
	if uint32(bA) < uint32(bB) {
		goto aE
	}
	bC = bB
aF:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bC
	F = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = F
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = aj
	*(*int64)(unsafe.Add(a, uint32(l3))) = aj
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	bD = base.I32_wrap_i64(F)
	kl = *(*float64)(unsafe.Add(a, uint32(l3)))
	J = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	io = base.B2i32(J != 72)
	D = float64(0)
aG:
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ak
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ak
	if J != 72 {
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 1
	km = *(*float64)(unsafe.Add(a, uint32(l4)))
	ip = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(km))))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_u(ip)
aI:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if cE != 1 {
		goto aJ
	}
	kn = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	if base.F64_lt(D, kn) == 0 {
		goto P
	}
aK:
	if J != 72 {
		goto aL
	}
	if base.F64_gt(D, float64(-1)) == 0 {
		goto Q
	}
	if base.F64_lt(D, float64(4.294967296e+09)) == 0 {
		goto Q
	}
	x = base.I32_trunc_sat_f64_u(D)
aM:
	if 2147483646 < uint32(x) {
		goto R
	}
	if base.F64_ne(D, base.F64_convert_i32_u(x)) != 0 {
		goto R
	}
	kw = *(*float64)(unsafe.Add(a, uint32(l4)))
	bS = base.I32_trunc_sat_f64_u(kw)
	Z = g + bS
	ja = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(ja) <= uint32(x) {
		goto j
	}
	jb = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if uint32(jb) <= uint32(x) {
		goto j
	}
	jc = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	o = *(*int64)(unsafe.Add(a, uint32(g+jc+x<<3)))
	if o == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(o) {
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = o
k:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = aJ
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = e3
	if base.I32_wrap_i64(aJ) != 0 {
		goto aO
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(bS)
	aK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aK
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = e4
	Fn1583(m, b+2544, b+1104, x)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
aO:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = e6
l:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+2568))
	if aa < 6 {
		goto m
	}
	kx = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	if base.B2i32(aa == 7)&base.B2i32(base.I32_trunc_sat_f64_u(kx) == 0) != 0 {
		goto m
	}
	if aa|128 == 195 {
		goto m
	}
	aL = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = aL
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aM
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aM
	Fn1127(m, b+2368, b+1088, b+1072)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = fa
aP:
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aN
	aO = 4679434626396061696
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aN
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fe
	Fn1168(m, b+2528, b+1056, b+1040)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	jj = *(*int32)(unsafe.Add(a, uint32(b)+2536))
	if jj != 1 {
		goto aQ
	}
	if bD == 72 {
		goto aR
	}
	if bD != 0 {
		goto aS
	}
	Fn2501(m, 42, 67560)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	if ai == 0 {
		goto M
	}
	cz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cA
	ig = Fn2487(m, b+1968)
	a = m.M
	if ig == 0 {
		goto M
	}
	goto L
aC:
	il = Fn2503(m, bz, 7)
	a = m.M
	H = il
	goto aD
aE:
	bC = bA
	goto aF
aT:
	Fn2501(m, 42, 67560)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	cC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cD
	Fn1690(m, b+2576, b+1952)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	goto aI
P:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	it = base.B2i32(h != 72)
	iu = base.B2i32(h&-129 != 67)
	e = float64(0)
aU:
	*(*float64)(unsafe.Add(a, uint32(l4))) = e
	al = 1
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = al
	cJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = cJ
	if h != 72 {
		goto aV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 1
	ko = *(*float64)(unsafe.Add(a, uint32(l2)))
	iv = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(ko))))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_u(iv)
aW:
	cO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if cO != 1 {
		goto S
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if cP != 1 {
		goto S
	}
	kp = *(*float64)(unsafe.Add(a, uint32(l4)))
	kq = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	if base.F64_lt(kp, kq) != 0 {
		goto T
	}
	goto b
aJ:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cI
	ir = Fn2606(m, b+1936, b+1920)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	if ir == -1 {
		goto aK
	}
	goto P
aX:
	Fn2501(m, 42, 67560)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cL
	Fn1690(m, b+2368, b+1904)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = cN
	goto aW
T:
	cU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cX
	Fn2612(m, b+2464, b+1856, 67016, 1469672)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = c3
	Fn1683(m, b+2432, b+1840, b+1824)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = c5
	Fn2612(m, b+2416, b+1808, 4392, 1469744)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+2424))
	if V < 6 {
		goto n
	}
	kr = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	if base.B2i32(V == 7)&base.B2i32(base.I32_trunc_sat_f64_u(kr) == 0) != 0 {
		goto n
	}
	if V|128 == 195 {
		goto n
	}
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = am
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = c7
	an = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = am
	Fn1127(m, b+2400, b+1792, b+1776)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
aY:
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ao
	ap = 4679434626396061696
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ao
	da = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = db
	Fn1168(m, b+2384, b+1760, b+1744)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	df = *(*int64)(unsafe.Add(a, uint32(l3)))
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = de
	Fn1682(m, b+2368, b+1728, b+1712, b+1696)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aq
	if h != 72 {
		goto aZ
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto U
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto U
	}
	u = base.I32_trunc_sat_f64_u(e)
a0:
	if 2147483646 < uint32(u) {
		goto V
	}
	if base.F64_ne(e, base.F64_convert_i32_u(u)) != 0 {
		goto V
	}
	ks = *(*float64)(unsafe.Add(a, uint32(l2)))
	bF = base.I32_trunc_sat_f64_u(ks)
	W = g + bF
	iF = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(iF) <= uint32(u) {
		goto o
	}
	iG = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if uint32(iG) <= uint32(u) {
		goto o
	}
	iH = *(*int32)(unsafe.Add(a, uint32(W)+4))
	k = *(*int64)(unsafe.Add(a, uint32(g+iH+u<<3)))
	if k == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(k) {
		goto a1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = k
p:
	at = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = at
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = dA
	if base.I32_wrap_i64(at) != 0 {
		goto a2
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(bF)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = au
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dB
	Fn1583(m, b+2368, b+1584, u)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = dD
a2:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = dF
q:
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dH
	Fn2612(m, b+2368, b+1568, 94352, 1166192)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = P
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = dI
	av = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	N = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	O = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	if P != 1 {
		goto a3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 2
	bH = base.B2i32(av != 1) | base.F64_ne(O, N)
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_u(bH)
	if bH != 0 {
		goto d
	}
r:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = Q
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = ef
	if 1 < uint64(Q+-1) {
		goto a4
	}
	ch = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	ci = float64(0)
	if base.F64_gt(ch, ci)|base.F64_lt(ch, ci) == 1 {
		goto W
	}
s:
	R = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = R
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = ek
	if 1 < uint64(R+-1) {
		goto a5
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	ck = float64(0)
	if base.F64_gt(cj, ck)|base.F64_lt(cj, ck) == 1 {
		goto X
	}
t:
	eL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = eM
	kv = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	e = base.F64_add(kv, float64(1))
	goto aU
S:
	cQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cT
	ix = Fn2606(m, b+1888, b+1872)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	if ix != -1 {
		goto b
	}
	goto T
n:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = c9
	goto aY
o:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = as
	goto p
aZ:
	if h&-129 != 67 {
		goto a6
	}
	do = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dr
	Fn1086(m, b+2368, b+1648, b+1632)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = dt
	goto q
U:
	if base.F64_gt(e, float64(0)) != 0 {
		goto a7
	}
	bE = 0
a8:
	u = bE
	goto a0
a7:
	bE = -1
	goto a8
V:
	di = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dl
	Fn1683(m, b+2368, b+1616, b+1600)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = dn
	goto q
a1:
	if k&4398046511104 != 0 {
		bG = b + 2368
		*(*int64)(unsafe.Add(a, uint32(bG)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto p
a6:
	du = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dx
	Fn1683(m, b+2368, b+1680, b+1664)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = dz
	goto q
e:
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+2472))
	if i7 == 0 {
		goto aX
	}
	aE = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = aE
	aF = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aF
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aF
	Fn1531(m, b+2368, b+1232, 94368, b+1216, 1166336, 1)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aG
	goto t
f:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aC
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = eF
	if base.I32_wrap_i64(aC) != 0 {
		goto a9
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u(bP)
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aD
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eG
	Fn1583(m, b+2448, b+1248, w)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
a9:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = eI
	goto e
u:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = aB
	goto f
ba:
	Fn2501(m, 42, 67560)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if h != 72 {
		goto bb
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto Y
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto Y
	}
	v = base.I32_trunc_sat_f64_u(e)
bc:
	if 2147483646 < uint32(v) {
		goto Z
	}
	if base.F64_ne(e, base.F64_convert_i32_u(v)) != 0 {
		goto Z
	}
	kt = *(*float64)(unsafe.Add(a, uint32(l2)))
	bM = base.I32_trunc_sat_f64_u(kt)
	X = g + bM
	iO = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(iO) <= uint32(v) {
		goto v
	}
	iP = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if uint32(iP) <= uint32(v) {
		goto v
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	l = *(*int64)(unsafe.Add(a, uint32(g+iQ+v<<3)))
	if l == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(l) {
		goto bd
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = l
w:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ax
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = d5
	if base.I32_wrap_i64(ax) != 0 {
		goto be
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(bM)
	ay = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ay
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = d6
	Fn1583(m, b+2368, b+1424, v)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = d8
be:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = ea
x:
	iV = *(*int32)(unsafe.Add(a, uint32(b)+2504))
	if iV == 0 {
		goto ba
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ee
	Fn1531(m, b+2368, b+1408, 94352, b+1392, 1166264, 1)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = az
	goto r
a3:
	bI = base.I32_wrap_i64(av)
	bJ = base.I32_wrap_i64(P)
	if bJ&-129 != 67 {
		goto bf
	}
	if bI&-129 == 67 {
		goto bg
	}
bf:
	if bJ == bI {
		goto bh
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4607182418800017408
	goto d
bg:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dM
	bK = Fn2594(m, b+1552, b+1536)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 2
	if bK != 0 {
		goto bi
	}
	cg = float64(1)
bj:
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = cg
	if bK != 0 {
		goto r
	}
	goto d
bh:
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 2
	iN = base.B2i32(base.I32_trunc_sat_f64_u(O) != base.I32_trunc_sat_f64_u(N))
	if base.I32_trunc_sat_f64_u(O) != base.I32_trunc_sat_f64_u(N) {
		goto bk
	}
	cf = float64(0)
bl:
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = cf
	if base.I32_trunc_sat_f64_u(O) != base.I32_trunc_sat_f64_u(N) {
		goto d
	}
	goto r
bk:
	cf = float64(1)
	goto bl
bi:
	cg = float64(0)
	goto bj
v:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = aw
	goto w
bb:
	if h&-129 != 67 {
		goto bm
	}
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dW
	Fn1086(m, b+2368, b+1488, b+1472)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = dY
	goto x
Y:
	if base.F64_gt(e, float64(0)) != 0 {
		goto bn
	}
	bL = 0
bo:
	v = bL
	goto bc
bn:
	bL = -1
	goto bo
Z:
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dQ
	Fn1683(m, b+2368, b+1456, b+1440)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = dS
	goto x
bd:
	if l&4398046511104 != 0 {
		bN = b + 2368
		*(*int64)(unsafe.Add(a, uint32(bN)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bN))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto w
bm:
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = d2
	Fn1683(m, b+2368, b+1520, b+1504)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = d4
	goto x
W:
	ei = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = ej
	goto s
a4:
	if Q == 0 {
		goto s
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = eh
	iX = Fn2487(m, b+1376)
	a = m.M
	if iX == 0 {
		goto s
	}
	goto W
X:
	if h != 72 {
		goto bp
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto aa
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto aa
	}
	w = base.I32_trunc_sat_f64_u(e)
bq:
	if 2147483646 < uint32(w) {
		goto ab
	}
	if base.F64_ne(e, base.F64_convert_i32_u(w)) != 0 {
		goto ab
	}
	ku = *(*float64)(unsafe.Add(a, uint32(l2)))
	bP = base.I32_trunc_sat_f64_u(ku)
	Y = g + bP
	iZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(iZ) <= uint32(w) {
		goto u
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(i0) <= uint32(w) {
		goto u
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	n = *(*int64)(unsafe.Add(a, uint32(g+i1+w<<3)))
	if n == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(n) {
		goto br
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = n
	goto f
a5:
	if R == 0 {
		goto t
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = em
	iY = Fn2487(m, b+1360)
	a = m.M
	if iY == 0 {
		goto t
	}
	goto X
bp:
	if h&-129 != 67 {
		goto bs
	}
	et = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ew
	Fn1086(m, b+2368, b+1312, b+1296)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = ey
	goto e
aa:
	if base.F64_gt(e, float64(0)) != 0 {
		goto bt
	}
	bO = 0
bu:
	w = bO
	goto bq
bt:
	bO = -1
	goto bu
ab:
	en = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eq
	Fn1683(m, b+2368, b+1280, b+1264)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = es
	goto e
br:
	if n&4398046511104 != 0 {
		bQ = b + 2368
		*(*int64)(unsafe.Add(a, uint32(bQ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bQ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto f
bs:
	ez = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = eC
	Fn1683(m, b+2368, b+1344, b+1328)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = eE
	goto e
j:
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = aI
	goto k
aL:
	if J&-129 != 67 {
		goto bv
	}
	eR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eU
	Fn1086(m, b+2368, b+1168, b+1152)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = eW
	goto l
Q:
	if base.F64_gt(D, float64(0)) != 0 {
		goto bw
	}
	bR = 0
bx:
	x = bR
	goto aM
bw:
	bR = -1
	goto bx
R:
	eN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eQ
	Fn1683(m, b+2560, b+1136, b+1120)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	goto l
aN:
	if o&4398046511104 != 0 {
		bT = b + 2368
		*(*int64)(unsafe.Add(a, uint32(bT)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bT))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto k
bv:
	eX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = e0
	Fn1683(m, b+2368, b+1200, b+1184)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = e2
	goto l
m:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = fc
	goto aP
y:
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = fy
	ky = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	cl = base.F64_add(ky, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = cl
	D = cl
	goto aG
aQ:
	if F&4294967295 == 0 {
		goto aT
	}
	aV = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aV
	aW = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = aW
	fp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fq = *(*int64)(unsafe.Add(a, uint32(l3)))
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fp
	Fn1126(m, b+2368, b+1024, b+1008, b+992)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = fu
	L = b + 2480
	goto y
aS:
	aT = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aT
	aU = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aU
	fl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aT
	Fn1126(m, b+2496, b+912, b+896, b+880)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	L = b + 2496
	goto y
aR:
	E = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	if base.F64_gt(E, float64(-1)) == 0 {
		goto ac
	}
	if base.F64_lt(E, float64(4.294967296e+09)) == 0 {
		goto ac
	}
	K = base.I32_trunc_sat_f64_u(E)
by:
	if 2147483646 < uint32(K) {
		goto ad
	}
	if base.F64_ne(E, base.F64_convert_i32_u(K)) != 0 {
		goto ad
	}
	aP = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aP
	aQ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aP
	Fn2578(m, base.I32_trunc_sat_f64_u(kl), K, b+928)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = 4607182418800017408
bz:
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = fk
	L = b + 2496
	goto y
ac:
	if base.F64_gt(E, float64(0)) != 0 {
		goto bA
	}
	bU = 0
bB:
	K = bU
	goto by
bA:
	bU = -1
	goto bB
ad:
	aR = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aR
	aS = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = aS
	ff = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aR
	Fn1126(m, b+2480, b+976, b+960, b+944)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	goto bz
i:
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = fH
	goto as
au:
	fL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fM
	Fn1690(m, b+2368, b+784)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = fO
	goto av
N:
	if f != 72 {
		goto bC
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto ae
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto ae
	}
	y = base.I32_trunc_sat_f64_u(d)
bD:
	if 2147483646 < uint32(y) {
		goto af
	}
	if base.F64_ne(d, base.F64_convert_i32_u(y)) != 0 {
		goto af
	}
	kC = *(*float64)(unsafe.Add(a, uint32(l2)))
	bW = base.I32_trunc_sat_f64_u(kC)
	ac = i + bW
	jy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(jy) <= uint32(y) {
		goto z
	}
	jz = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if uint32(jz) <= uint32(y) {
		goto z
	}
	jA = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	p = *(*int64)(unsafe.Add(a, uint32(i+jA+y<<3)))
	if p == 0 {
		goto z
	}
	if 18444492273895866367 < uint64(p) {
		goto bE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = p
A:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = a5
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = gc
	if base.I32_wrap_i64(a5) != 0 {
		goto bF
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = base.F64_convert_i32_u(bW)
	a6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a6
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gd
	Fn1583(m, b+2368, b+608, y)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = gf
bF:
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = gh
B:
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gj
	Fn2612(m, b+2368, b+592, 4392, 1166408)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = S
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = gk
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cm = *(*float64)(unsafe.Add(a, uint32(l4)))
	cn = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	if S != 1 {
		goto bG
	}
	if a7 != 1 {
		goto c
	}
	if base.F64_ne(cn, cm) != 0 {
		goto c
	}
ag:
	if f != 72 {
		goto bH
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto ah
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto ah
	}
	z = base.I32_trunc_sat_f64_u(d)
bI:
	if 2147483646 < uint32(z) {
		goto ai
	}
	if base.F64_ne(d, base.F64_convert_i32_u(z)) != 0 {
		goto ai
	}
	kD = *(*float64)(unsafe.Add(a, uint32(l2)))
	b1 = base.I32_trunc_sat_f64_u(kD)
	ad = i + b1
	jH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(jH) <= uint32(z) {
		goto bJ
	}
	jI = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if uint32(z) < uint32(jI) {
		goto bK
	}
bJ:
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = a8
g:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = ba
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = gq
	if base.I32_wrap_i64(ba) != 0 {
		goto bL
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(b1)
	bb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bb
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gr
	Fn1583(m, b+2512, b+448, z)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
bL:
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = gt
C:
	jO = *(*int32)(unsafe.Add(a, uint32(b)+2536))
	if jO == 0 {
		goto bM
	}
	bc = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bc
	bd = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bd
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gN
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bd
	Fn1531(m, b+2368, b+432, 94352, b+416, 1166480, 1)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = gP
	be = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(be+-1) {
		goto bN
	}
	co = *(*float64)(unsafe.Add(a, uint32(l5)))
	cp = float64(0)
	if base.F64_gt(co, cp)|base.F64_lt(co, cp) == 1 {
		goto aj
	}
	goto b
aw:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fT
	jw = Fn2606(m, b+768, b+752)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	if jw != -1 {
		goto ax
	}
	goto N
z:
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = a4
	goto A
bC:
	if f&-129 != 67 {
		goto bO
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f3
	Fn1086(m, b+2368, b+672, b+656)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = f5
	goto B
ae:
	if base.F64_gt(d, float64(0)) != 0 {
		goto bP
	}
	bV = 0
bQ:
	y = bV
	goto bD
bP:
	bV = -1
	goto bQ
af:
	fU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fX
	Fn1683(m, b+2368, b+640, b+624)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = fZ
	goto B
bE:
	if p&4398046511104 != 0 {
		bX = b + 2368
		*(*int64)(unsafe.Add(a, uint32(bX)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bX))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto A
bO:
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f9
	Fn1683(m, b+2368, b+704, b+688)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = gb
	goto B
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 2
	j2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	kF = *(*float64)(unsafe.Add(a, uint32(l3)))
	ah = base.F64_convert_i32_u(base.B2i32(j2 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(kF) != 0))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = ah
	cq = float64(0)
	if base.F64_gt(ah, cq)|base.F64_lt(ah, cq) != 0 {
		goto bR
	}
	if f != 72 {
		goto bS
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto ak
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto ak
	}
	B = base.I32_trunc_sat_f64_u(d)
bT:
	if 2147483646 < uint32(B) {
		goto al
	}
	if base.F64_ne(d, base.F64_convert_i32_u(B)) != 0 {
		goto al
	}
	kG = *(*float64)(unsafe.Add(a, uint32(l2)))
	b7 = base.I32_trunc_sat_f64_u(kG)
	af = i + b7
	j3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(j3) <= uint32(B) {
		goto D
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if uint32(j4) <= uint32(B) {
		goto D
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	s = *(*int64)(unsafe.Add(a, uint32(i+j5+B<<3)))
	if s == 0 {
		goto D
	}
	if 18444492273895866367 < uint64(s) {
		goto bU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = s
E:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bm
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hA
	if base.I32_wrap_i64(bm) != 0 {
		goto bV
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(b7)
	bn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bn
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hB
	Fn1583(m, b+2368, b+144, B)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hD
bV:
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = hF
F:
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hH
	Fn2612(m, b+2368, b+128, 88216, 1166624)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bo
bR:
	T = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = T
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = hI
	if 1 < uint64(T+-1) {
		goto bW
	}
	cr = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	cs = float64(0)
	if base.F64_gt(cr, cs)|base.F64_lt(cr, cs) != 1 {
		goto G
	}
am:
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ia
	kI = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	ct = base.F64_add(kI, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = ct
	d = ct
	goto at
bG:
	bY = base.I32_wrap_i64(a7)
	bZ = base.I32_wrap_i64(S)
	if bZ&-129 != 67 {
		goto bX
	}
	if bY&-129 == 67 {
		goto bY
	}
bX:
	if bZ != bY {
		goto c
	}
	if base.I32_trunc_sat_f64_u(cn) == base.I32_trunc_sat_f64_u(cm) {
		goto ag
	}
	goto c
bY:
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gp
	jG = Fn2594(m, b+576, b+560)
	a = m.M
	if jG == 0 {
		goto c
	}
	goto ag
bH:
	if f&-129 != 67 {
		goto bZ
	}
	gA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gD
	Fn1086(m, b+2368, b+512, b+496)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = gF
	goto C
ah:
	if base.F64_gt(d, float64(0)) != 0 {
		goto b0
	}
	b0 = 0
b1:
	z = b0
	goto bI
b0:
	b0 = -1
	goto b1
ai:
	gu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gx
	Fn1683(m, b+2368, b+480, b+464)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = gz
	goto C
bK:
	jJ = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	q = *(*int64)(unsafe.Add(a, uint32(i+jJ+z<<3)))
	if q == 0 {
		a9 = 0
		*(*int64)(unsafe.Add(a, uint32(b)+2376)) = a9
		*(*int64)(unsafe.Add(a, uint32(b)+2368)) = a9
		goto g
	}
	if !(18444492273895866367 < uint64(q)) {
		*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+2368)) = q
		goto g
	}
	if q&4398046511104 != 0 {
		b2 = b + 2368
		*(*int64)(unsafe.Add(a, uint32(b2)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b2))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto g
bZ:
	gG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gJ
	Fn1683(m, b+2368, b+544, b+528)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = gL
	goto C
b2:
	Fn2501(m, 42, 67560)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	Fn2501(m, 42, 67560)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	if f != 72 {
		goto b3
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto an
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto an
	}
	A = base.I32_trunc_sat_f64_u(d)
b4:
	if 2147483646 < uint32(A) {
		goto ao
	}
	if base.F64_ne(d, base.F64_convert_i32_u(A)) != 0 {
		goto ao
	}
	j = b + 2368
	kE = *(*float64)(unsafe.Add(a, uint32(l2)))
	b4 = base.I32_trunc_sat_f64_u(kE)
	b5 = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = b5 + b4
	jR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(jR) <= uint32(A) {
		goto b5
	}
	jS = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if uint32(A) < uint32(jS) {
		goto b6
	}
b5:
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bf
	*(*int64)(unsafe.Add(a, uint32(j))) = bf
h:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bh
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gS
	if base.I32_wrap_i64(bh) != 0 {
		goto b7
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(b4)
	bi = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bi
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gT
	Fn1583(m, b+2368, b+288, A)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gV
b7:
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = gX
H:
	jY = *(*int32)(unsafe.Add(a, uint32(b)+2520))
	if jY == 0 {
		goto b2
	}
	bj = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bj
	bk = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bk
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bk
	Fn1531(m, b+2368, b+272, 94368, b+256, 1166552, 1)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	goto b
bN:
	if be == 0 {
		goto b
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gR
	jQ = Fn2487(m, b+400)
	a = m.M
	if jQ == 0 {
		goto b
	}
	goto aj
b3:
	if f&-129 != 67 {
		goto b8
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g7
	Fn1086(m, b+2368, b+352, b+336)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = g9
	goto H
an:
	if base.F64_gt(d, float64(0)) != 0 {
		goto b9
	}
	b3 = 0
ca:
	A = b3
	goto b4
b9:
	b3 = -1
	goto ca
ao:
	gY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g1
	Fn1683(m, b+2368, b+320, b+304)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = g3
	goto H
b6:
	jT = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	r = *(*int64)(unsafe.Add(a, uint32(b5+jT+A<<3)))
	if r == 0 {
		bg = 0
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = bg
		*(*int64)(unsafe.Add(a, uint32(j))) = bg
		goto h
	}
	if !(18444492273895866367 < uint64(r)) {
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(j))) = r
		goto h
	}
	if r&4398046511104 != 0 {
		Fn2482(m, j, r)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto h
b8:
	ha = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hd
	Fn1683(m, b+2368, b+384, b+368)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = hf
	goto H
D:
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bl
	goto E
bS:
	if f&-129 != 67 {
		goto cb
	}
	ho = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hr
	Fn1086(m, b+2368, b+208, b+192)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = ht
	goto F
ak:
	if base.F64_gt(d, float64(0)) != 0 {
		goto cc
	}
	b6 = 0
cd:
	B = b6
	goto bT
cc:
	b6 = -1
	goto cd
al:
	hi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hl
	Fn1683(m, b+2368, b+176, b+160)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = hn
	goto F
bU:
	if s&4398046511104 != 0 {
		b8 = b + 2368
		*(*int64)(unsafe.Add(a, uint32(b8)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b8))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto E
cb:
	hu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hx
	Fn1683(m, b+2368, b+240, b+224)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = hz
	goto F
G:
	if f != 72 {
		goto ce
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto ap
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto ap
	}
	C = base.I32_trunc_sat_f64_u(d)
cf:
	if 2147483646 < uint32(C) {
		goto aq
	}
	if base.F64_ne(d, base.F64_convert_i32_u(C)) != 0 {
		goto aq
	}
	kH = *(*float64)(unsafe.Add(a, uint32(l2)))
	ca = base.I32_trunc_sat_f64_u(kH)
	ag = i + ca
	kc = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(kc) <= uint32(C) {
		goto I
	}
	kd = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if uint32(kd) <= uint32(C) {
		goto I
	}
	ke = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	t = *(*int64)(unsafe.Add(a, uint32(i+ke+C<<3)))
	if t == 0 {
		goto I
	}
	if 18444492273895866367 < uint64(t) {
		goto cg
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = t
J:
	br = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = br
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = h3
	if base.I32_wrap_i64(br) != 0 {
		goto ch
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(ca)
	bs = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bs
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b))) = h4
	Fn1583(m, b+2512, b, C)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
ch:
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = h6
K:
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(l3))) = h8
	goto am
bW:
	if T == 0 {
		goto G
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hK
	kb = Fn2487(m, b+112)
	a = m.M
	if kb != 0 {
		goto am
	}
	goto G
I:
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bq
	goto J
ce:
	if f&-129 != 67 {
		goto ci
	}
	hR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hU
	Fn1086(m, b+2368, b+64, b+48)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hW
	goto K
ap:
	if base.F64_gt(d, float64(0)) != 0 {
		goto cj
	}
	b9 = 0
ck:
	C = b9
	goto cf
cj:
	b9 = -1
	goto ck
aq:
	hL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hO
	Fn1683(m, b+2368, b+32, b+16)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hQ
	goto K
cg:
	if t&4398046511104 != 0 {
		cb = b + 2368
		*(*int64)(unsafe.Add(a, uint32(cb)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cb))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto J
ci:
	hX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h0
	Fn1683(m, b+2368, b+96, b+80)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = h2
	goto K
O:
	bu = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bu
	bv = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bv
	ib = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ic = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ic
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ib
	Fn1531(m, b+2368, b+736, 94352, b+720, 1166696, 1)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	goto b
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = 4607182418800017408
	if bt == 0 {
		goto aB
	}
	goto O
az:
	cu = float64(1)
	goto aA
}
func Fn383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, dW, dX, am, dY, dZ, d0, d1, d2, an, d3, d4, d5, d6, d7, d8 int64
	var d9, ea, ao, eb, ec, ap, ed, ee, ef, eg, aq, ar, eh, ei, as, at int64
	var ej, ek, au, el, em, en, eo, ep, eq, er, es, av, aw, et, eu, ax int64
	var ay, ev, ew, ex, ey, az, aA, ez, eA, aB, eB, eC, aC, aD, eD, eE int64
	var eF, eG, eH, eI, aE, aF, aG, aH, eJ, eK, aI, aJ, eL, eM, aK, eN int64
	var aL, eO, eP, eQ, eR, eS, aM, eT, eU, aN, eV, eW, aO, aP, eX, eY int64
	var aQ, eZ, e0, aR, e1, e2, aS, e3, e4, aT, e5, e6, e7, e8, e9, fa int64
	var aU, fb, fc, fd, fe, ff, fg, aV, aW, aX, fh, fi, fj, fk, fl, fm int64
	var fn, fo, fp, aY, fq, aZ, fr, fs, a0, ft, fu, fv, a1, fw, fx, fy int64
	var fz, fA, fB, fC, fD, fE, a2, a3, a4, fF, fG, fH, fI, fJ, fK, fL int64
	var a5, a6, fM, fN, a7, a8, fO, fP, fQ, fR, N, fS, fT, fU, fV, fW int64
	var fX, fY, a9, ba, bb, fZ, f0, f1, f2, f3, f4, f5, bc, bd, f6, f7 int64
	var be, bf, f8, f9, ga, O, gb, gc, gd, ge, gf, bg, bh, gg, gh, bi int64
	var gi, bj, gj, gk, bk, gl, gm, gn, bl, gp, gq, gr, gs, gt, gu, gv int64
	var gw, gx, gy, gz, gA, gB, gC, gD, gE, bm, gF, gG, gH, P, gI, gJ int64
	var gK, gL, u, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, v int64
	var bn, gY, gZ, g0, g1, bo, bp, g2, g3, Q, R, bq, br, g4, g5, bs int64
	var bt, bu, bv, bw, g6, bx, by, g7, g8, g9, ha, hb, hc, S, T, bz int64
	var bA, hd, he, hf, hg, hh, hi, hj, hk, bB, bC, hl, hm, hn, ho, hp int64
	var hq, hr, bD, bE, hs, ht, bF, bG, hu, hv, bH, bI, hw, hx, hy, hz int64
	var w, hA, hB, hC, hD, hE, hF, hG, hH, hI, U, hJ, hK, hL, hM, hN int64
	var bJ, bK, V, W, bL, bM, hO, hP, bN, bO, bP, bQ, bR, hQ, bS, bT int64
	var hR, hS, hT, hU, hV, hW, bU, bV, hX, hY, hZ, h0, h1, h2, h3, h4 int64
	var bW, bX, h5, h6, bY, h7, h8, h9, x, bZ, ia, ib, ic, id, ie, ig int64
	var ih, ii, y, b0, ij, ik, il, im, b1, b2, X, Y, b3, b4, in, io int64
	var b5, b6, b7, b8, b9, ip, Z, iq, ir, z, ca, cb, cc, is, it, iu int64
	var iv, iw, ix, iy, cd, ce, iz, iA, iB, iC, iD, iE, cf, iF, cg, iG int64
	var iH, ch, iI, iJ, iK, ci, iL, iM, iN, iO, iP, iQ, iR, cj, ck, iS int64
	var iT, iU, iV, iW, iX, iY, iZ, cl, cm, i0, i1, i2, i3, cn, co, i4 int64
	var i5, j, cp, cq, cr, i6, cs, ct, e, i7, i8 int64
	var i9, b, cu, cv, aa, A, ja, jb, jc, jd, f, je, cw, jf, cx, jg int32
	var jh, ji, jj, jk, jl, jm, s, jn, d, h, jo, jp, jq, cy, jr, js int32
	var jt, t, ju, jv, jw, jx, cz, jy, jz, k, jA, jB, jC, jD, jE, jF int32
	var jG, cA, jH, jI, l, jJ, jK, jL, ab, jM, jN, jO, cB, jP, cC, jQ int32
	var jR, jS, jT, jU, ac, jV, jW, ad, jX, jY, jZ, j0, j1, j2, j3, cD int32
	var j4, j5, j6, j7, j8, cE, cF, cG, j9, ka, kb, kc, cH, kd, ke, kf int32
	var kg, kh, ki, kj, cI, kk, kl, cJ, km, kn, ko, cK, cL, cM, kp, kq int32
	var kr, ks, kt, cN, cO, cP, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD int32
	var cQ, cR, kE, kF, cS, cT, cU, kG, cV, cW, ae, B, kH, kI, kJ, kK int32
	var C, kL, kM, D, cX, cY, cZ, kN, kO, kP, kQ, kR, kS, kT, c0, kU int32
	var kV, kW, kX, kY, kZ, k0, k1, k2, c1, c2, c3, k3, c4, c5, af, E int32
	var k4, k5, k6, k7, F, k8, k9, G, c6, c7, c8, la, lb, c9, lc, da int32
	var db, ag, H, ld, le, lf, lg, I, lh, li, J, dc, dd, de, i, lj int32
	var lk, df, ll, lm, ln, lo, lp, lq, lr, ls, lt, dg, lu, lv, lw, lx int32
	var ly, lz, lA, lB, lC, lD, dh, di, lE, lF, lG, lH, lI, lJ, lK, lL int32
	var dj, lM, dk, lN, dl, lO, dm, dn, lP, lQ, lR, lS, lT, lU, lV, lW int32
	var lX, lY, lZ, l5, do, dp, dq, l6, l7, l8, l9, ma, mb, mc, md, g int32
	var me, dr, ds, dt, ah, K, mf, mg, mh, n, L, du, mi, mj, mk, ml int32
	var mm int32
	var mn, mo, mp, mq, mr, dv, dw, ms, mt, mu, mv, dx, dy, mw, o, dz float64
	var ai, dA, mx, dB, dC, my, p, dD, aj, dE, dF, dG, q, dH, ak, dI float64
	var mz, mA, dJ, dK, mB, dL, dM, mC, mD, mE, mF, mG, dN, dO, mH, mI float64
	var dP, dQ, dR, dS, mJ, dT, r, dU, al, dV float64
	c = 0
	i9 = m.G0
	b = i9 - 3888
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = c
	cu = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(cu<<1)+uint32(_consts[20]))))
	aa = cu * 12
	A = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[21])))
	ja = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[22])))
	if uint32(ja) <= uint32(A) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[21]))) = A + cv
	jb = *(*int32)(unsafe.Add(a, _consts[23]))
	jc = 37
	*(*uint8)(unsafe.Add(a, uint32(jb+int32(uint32(A)>>4)))) = uint8(jc)
	f = A
D:
	je = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(je+f))) = l1
	cw = 0
	jf = *(*int32)(unsafe.Add(a, _consts[0]))
	cx = jf + f + cw
	*(*int64)(unsafe.Add(a, uint32(cx)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(cx)+16)) = uint8(cw)
	jg = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(jg+f)+4)) = 1
	dW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = dX
	Fn2612(m, b+3872, b+3040, 68920, 1207952)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	mn = *(*float64)(unsafe.Add(a, uint32(b)+3872))
	am = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = mn
	if base.I32_wrap_i64(am) != 1 {
		goto E
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = dZ
F:
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = 1
	mo = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = base.F64_add(mo, float64(1))
	d2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = d2
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = an
	if base.I32_wrap_i64(an) == 0 {
		goto G
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = d6
	Fn1531(m, b+3792, b+3008, 68920, b+2992, 1208024, 1)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = d8
	Fn2612(m, b+3872, b+2976, 92000, 1208096)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	jl = *(*int32)(unsafe.Add(a, uint32(b)+3880))
	if jl != 7 {
		goto q
	}
	mp = *(*float64)(unsafe.Add(a, uint32(b)+3872))
	if base.I32_trunc_sat_f64_u(mp) != 0 {
		goto q
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = ea
	Fn2612(m, b+3824, b+2672, 68448, 1208168)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+3832))
	if s|128 == 195 {
		goto H
	}
	jn = *(*int32)(unsafe.Add(a, _consts[0]))
	g = jn
b:
	i0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i1
	Fn2612(m, b+3872, b+176, 68448, 1212560)
	a = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = i3
	dr = 72
	ds = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(ds<<1)+uint32(_consts[20]))))
	ah = ds * 12
	K = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[21])))
	mf = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[22])))
	if uint32(mf) <= uint32(K) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[21]))) = K + dt
	mg = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*uint8)(unsafe.Add(a, uint32(mg+int32(uint32(K)>>4)))) = uint8(dr)
	n = K
J:
	L = g + n
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = n + 16
	du = 0
	*(*int32)(unsafe.Add(a, uint32(L))) = du
	cn = 4646500954609287168
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = cn
	co = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cn
	Fn2574(m, n, du, b+160)
	a = m.M
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i5
	Fn2575(m, n, 1, b+144)
	a = m.M
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 2
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = j
	cp = 4646500954609287168
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = cp
	cq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = cq
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = base.F64_convert_i32_u(n)
	cr = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cr
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i6
	Fn776(m, b+3872, b+128, b+112, b+96, b+80)
	a = m.M
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = ct
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	Fn984(m, b+3136, b+64, b+48, b+32, b+16)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b))) = i8
	Fn2499(m, b)
	a = m.M
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	jd = Fn2503(m, cv, 37)
	a = m.M
	f = jd
	goto D
a:
	return
E:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = d1
	Fn989(m, b+3856, b+3024)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	goto F
K:
	Fn2501(m, 42, 67560)
	a = m.M
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn2501(m, 42, 67560)
	a = m.M
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn2501(m, 42, 67560)
	a = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 3888
	return
d:
	lC = *(*int32)(unsafe.Add(a, uint32(k)))
	h5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = h6
	Fn169(m, b+3776, lC, b+1552)
	a = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = 37
	dh = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = base.F64_convert_i32_u(dh)
	di = d + dh
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(di)+uint32(_consts[26]))))
	mI = *(*float64)(unsafe.Add(a, uint32(di)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+3792)) = mI
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bY
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = h9
	Fn1680(m, b+3872, b+1536, b+1520)
	a = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = x
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = x
	if 1 < uint64(x+-1) {
		goto N
	}
	dP = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	dQ = float64(0)
	if base.F64_gt(dP, dQ)|base.F64_lt(dP, dQ) == 1 {
		goto r
	}
e:
	ih = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ii
	Fn2612(m, b+3872, b+1456, 94816, 1210688)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = y
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = y
	if 1 < uint64(y+-1) {
		goto O
	}
	dR = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	dS = float64(0)
	if base.F64_gt(dR, dS)|base.F64_lt(dR, dS) != 1 {
		goto f
	}
s:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = b1
	Fn2612(m, b+3872, b+1424, 69736, 1210760)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = X
	b3 = 4680792523256365056
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = b3
	b4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = X
	in = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = io
	Fn1682(m, b+3872, b+1408, b+1392, b+1376)
	a = m.M
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = b6
	lL = *(*int32)(unsafe.Add(a, uint32(k)))
	dj = d + lL
	mJ = *(*float64)(unsafe.Add(a, uint32(dj)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = mJ
	b7 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = b7
	b8 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = b8
	b9 = int64(*(*uint8)(unsafe.Add(a, uint32(dj)+784)))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = b8
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ip
	Fn1685(m, b+3840, b+1360, b+1344, b+1328)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	dT = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(Z)
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = dT
	dk = base.I32_wrap_i64(Z)
	if uint32(dk) < 3 {
		goto g
	}
	lN = 0
	dl = *(*int32)(unsafe.Add(a, _consts[14]))
	if dl == lN {
		goto g
	}
	if uint32(f) < uint32(dl) {
		goto P
	}
	lO = *(*int32)(unsafe.Add(a, _consts[15]))
	dm = int32(uint32(f) >> 5)
	dn = lO + dm&134217472 + dm&224
	iq = *(*int64)(unsafe.Add(a, uint32(dn)))
	ir = *(*int64)(unsafe.Add(a, uint32(dn)+16))
	if iq&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(ir^-1) == 0 {
		goto g
	}
P:
	lP = *(*int32)(unsafe.Add(a, _consts[16]))
	lQ = 1
	*(*uint8)(unsafe.Add(a, uint32(lP+int32(uint32(f)>>9)))) = uint8(lQ)
g:
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = dT
	lR = *(*int32)(unsafe.Add(a, _consts[28]))
	lS = Fn2579(m, lR+816, f)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3792)) = base.F64_convert_i32_u(lS)
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = z
	ca = 4678152595838074880
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = z
	cb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = cb
	cc = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = z
	is = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = is
	Fn1366(m, b+3760, b+1312, b+1296, b+1280)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	if dk == 0 {
		goto M
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = iw
	Fn1531(m, b+3872, b+1264, 98312, b+1248, 1210976, 1)
	a = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = iy
	cd = 4680792523256365056
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = cd
	ce = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = ce
	lW = *(*int32)(unsafe.Add(a, uint32(k)))
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = iA
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ce
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = iC
	Fn283(m, b+3872, lW, b+1232, b+1216, b+1200)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	iD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = iE
	Fn2612(m, b+3872, b+1184, 97256, 1211048)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = cf
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = iF
	if base.I32_wrap_i64(cf) == 0 {
		goto L
	}
	cg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = cg
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = iH
	ch = 4681489063872561152
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cg
	Fn1139(m, b+3664, b+1168, b+1152, 775144822)
	a = m.M
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	if iI == 1 {
		do = b + 3664
		goto Q
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = iK
	Fn1001(m, b+3856, b+1136)
	a = m.M
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	do = b + 3856
Q:
	r = *(*float64)(unsafe.Add(a, uint32(do)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto R
	}
	dq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
S:
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = base.F64_convert_i32_s(dq | 4)
	ci = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = ci
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = iM
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ci
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = iN
	Fn1531(m, b+3872, b+1120, 98264, b+1104, 1211120, 1)
	a = m.M
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = iR
	Fn2612(m, b+3872, b+1088, 72968, 1211192)
	a = m.M
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = ck
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = iT
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cj
	iU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = iV
	Fn586(m, b+3872, b+1072, b+1056, b+1040)
	a = m.M
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l9 == 0 {
		goto K
	}
	iW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = iZ
	Fn1531(m, b+3872, b+1024, 92000, b+1008, 1211264, 1)
	a = m.M
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = cm
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cl
	*(*int64)(unsafe.Add(a, uint32(l0))) = cm
	goto c
h:
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = 37
	c1 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = base.F64_convert_i32_u(c1)
	c2 = d + c1
	hl = int64(*(*uint8)(unsafe.Add(a, uint32(c2)+1136)))
	mD = *(*float64)(unsafe.Add(a, uint32(c2)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+3792)) = mD
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = hl
	c3 = b + 3760
	k3 = 2
	c4 = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(c4<<1)+uint32(_consts[20]))))
	af = c4 * 12
	E = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[21])))
	k4 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[22])))
	if uint32(k4) <= uint32(E) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[21]))) = E + c5
	k5 = *(*int32)(unsafe.Add(a, _consts[23]))
	k6 = 7
	*(*uint8)(unsafe.Add(a, uint32(k5+int32(uint32(E)>>4)))) = uint8(k6)
	F = E
U:
	*(*int64)(unsafe.Add(a, uint32(c3)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(c3))) = base.F64_convert_i32_u(F)
	k8 = 0
	k9 = *(*int32)(unsafe.Add(a, _consts[0]))
	G = k9 + F
	*(*uint16)(unsafe.Add(a, uint32(G)+2)) = uint16(k3)
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(k8)
	*(*int64)(unsafe.Add(a, uint32(G)+4)) = 65536
	c6 = F + 16
	c7 = 2147483647
	if uint32(c6) < uint32(c7) {
		goto V
	}
	c8 = c7
W:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = c8
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hr
	Fn2612(m, b+3872, b+608, 88152, 1208456)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = bD
	hs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ht
	Fn2612(m, b+3872, b+592, 72968, 1208528)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bF
	c9 = b + 3632
	lc = 4
	da = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	db = int32(*(*uint16)(unsafe.Add(a, uint32(da<<1)+uint32(_consts[20]))))
	ag = da * 12
	H = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[21])))
	ld = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[22])))
	if uint32(ld) <= uint32(H) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[21]))) = H + db
	le = *(*int32)(unsafe.Add(a, _consts[23]))
	lf = 7
	*(*uint8)(unsafe.Add(a, uint32(le+int32(uint32(H)>>4)))) = uint8(lf)
	I = H
Y:
	*(*int64)(unsafe.Add(a, uint32(c9)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(c9))) = base.F64_convert_i32_u(I)
	lh = 0
	li = *(*int32)(unsafe.Add(a, _consts[0]))
	J = li + I
	*(*uint16)(unsafe.Add(a, uint32(J)+2)) = uint16(lc)
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(lh)
	*(*int64)(unsafe.Add(a, uint32(J)+4)) = 65536
	dc = I + 16
	dd = 2147483647
	if uint32(dc) < uint32(dd) {
		goto Z
	}
	de = dd
aa:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = de
	mE = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	i = d + base.I32_trunc_sat_f64_u(mE)
	mF = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = mF
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(hu)
	mG = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = mG
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(hv)
	lj = 1799
	*(*uint16)(unsafe.Add(a, uint32(i)+18)) = uint16(lj)
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = bH
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = bH
	lk = 4
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(lk)
	df = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	if df != 0 {
		goto ab
	}
	ll = Fn2581(m, 98072)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(ll)
	bI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bI
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hy
	Fn1456(m, b+3872, b+576, 1063160, b+560)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
ac:
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hz
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = w
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hG
	Fn2439(m, b+3648, b+544, b+528, b+512, b+496, b+480)
	a = m.M
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	hH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hI
	Fn2612(m, b+3808, b+464, 94816, 1208600)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = U
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = hJ
	if 1 < uint64(U+-1) {
		goto ad
	}
	dN = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	dO = float64(0)
	if base.F64_gt(dN, dO)|base.F64_lt(dN, dO) != 1 {
		goto i
	}
t:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bJ
	Fn2612(m, b+3872, b+432, 69736, 1208672)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = V
	bL = 4679749636477419520
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = bL
	bM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = V
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hP
	Fn1682(m, b+3872, b+416, b+400, b+384)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = bO
	lt = *(*int32)(unsafe.Add(a, uint32(t)))
	dg = d + lt
	mH = *(*float64)(unsafe.Add(a, uint32(dg)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = mH
	bP = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = bP
	bQ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = bQ
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(dg)+784)))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bQ
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hQ
	Fn1685(m, b+3840, b+368, b+352, b+336)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	bS = 4679749636477419520
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = bS
	bT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bT
	lv = *(*int32)(unsafe.Add(a, uint32(t)))
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hS
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bT
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hU
	Fn283(m, b+3872, lv, b+320, b+304, b+288)
	a = m.M
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	hV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hW
	Fn2612(m, b+3872, b+272, 72968, 1209464)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = bV
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hY
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bU
	hZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h0
	Fn586(m, b+3872, b+256, b+240, b+224)
	a = m.M
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	lz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if lz == 0 {
		goto ae
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h4
	Fn1531(m, b+3872, b+208, 92000, b+192, 1209536, 1)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = bX
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bW
	*(*int64)(unsafe.Add(a, uint32(l0))) = bX
	goto c
j:
	gD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = 37
	cQ = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = base.F64_convert_i32_u(cQ)
	cR = d + cQ
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[26]))))
	mA = *(*float64)(unsafe.Add(a, uint32(cR)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+3792)) = mA
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bm
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = gH
	Fn1680(m, b+3872, b+2336, b+2320)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = P
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = gI
	if 1 < uint64(P+-1) {
		goto af
	}
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	dK = float64(0)
	if base.F64_gt(dJ, dK)|base.F64_lt(dJ, dK) == 1 {
		goto u
	}
k:
	gW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = gX
	Fn2612(m, b+3872, b+2192, 94816, 1212200)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = v
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = v
	if 1 < uint64(v+-1) {
		goto ag
	}
	dL = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	dM = float64(0)
	if base.F64_gt(dL, dM)|base.F64_lt(dL, dM) != 1 {
		goto l
	}
v:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = bo
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = g3
	Fn2612(m, b+3872, b+2160, 69736, 1212272)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = Q
	bq = 4679754584279744512
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = bq
	br = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = Q
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = g5
	Fn1682(m, b+3872, b+2144, b+2128, b+2112)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = bt
	kT = *(*int32)(unsafe.Add(a, uint32(l)))
	c0 = d + kT
	mC = *(*float64)(unsafe.Add(a, uint32(c0)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = mC
	bu = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = bu
	bv = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = bv
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(c0)+784)))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bv
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = g6
	Fn1685(m, b+3840, b+2096, b+2080, b+2064)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	bx = 4680792523256365056
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = bx
	by = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = by
	kV = *(*int32)(unsafe.Add(a, uint32(l)))
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = by
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ha
	Fn283(m, b+3872, kV, b+2048, b+2032, b+2016)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	hb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = hc
	Fn2612(m, b+3872, b+2000, 88264, 1212344)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = S
	Fn2612(m, b+3760, b+1984, 97288, 1212416)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bz
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = hg
	Fn1682(m, b+3872, b+1968, b+1952, b+1936)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k0 == 0 {
		goto ah
	}
	hh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = hk
	Fn1531(m, b+3872, b+1920, 92000, b+1904, 1212488, 1)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = bC
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bB
	*(*int64)(unsafe.Add(a, uint32(l0))) = bC
	goto c
ai:
	Fn2501(m, 42, 67560)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn2501(m, 42, 67560)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn2501(m, 42, 67560)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn2501(m, 42, 67560)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn2501(m, 42, 67560)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn2501(m, 42, 67560)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	f4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = f5
	Fn2612(m, b+3872, b+2960, 68448, 1212632)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bc
	cJ = Fn2593(m, b+2944, 88200, 10)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = base.F64_convert_i32_s(cJ)
	if cJ == 0 {
		goto an
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = f7
	Fn2612(m, b+3872, b+2928, 97256, 1212704)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = be
	Fn2612(m, b+3760, b+2912, 98264, 1212776)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	if f8 == 1 {
		cK = b + 3760
		goto ao
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = ga
	Fn1001(m, b+3872, b+2896)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	cK = b + 3872
ao:
	p = *(*float64)(unsafe.Add(a, uint32(cK)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto ap
	}
	cM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = base.F64_convert_i32_u(int32(uint32(cM^-1)>>2) & 1)
an:
	O = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = O
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = gb
	if 1 < uint64(O+-1) {
		goto ar
	}
	dF = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	dG = float64(0)
	if base.F64_gt(dF, dG)|base.F64_lt(dF, dG) == 1 {
		goto w
	}
m:
	gA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = gB
	Fn2612(m, b+3872, b+2688, 92000, 1213136)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	mz = *(*float64)(unsafe.Add(a, uint32(b)+3872))
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gC
	*(*float64)(unsafe.Add(a, uint32(l0))) = mz
	goto c
H:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	mq = *(*float64)(unsafe.Add(a, uint32(b)+3824))
	h = d + base.I32_trunc_sat_f64_u(mq)
	jo = *(*int32)(unsafe.Add(a, uint32(h)))
	switch jo + -4 {
	case 0:
		goto as
	case 1:
		goto at
	case 2:
		goto au
	default:
		g = d
		goto b
	case 6:
		goto av
	}
x:
	a5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = a5
	a6 = 4681496210698141696
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = a5
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = fN
	Fn1168(m, b+3280, b+2512, b+2496)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = a8
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = fQ
	Fn1682(m, b+3872, b+2480, b+2464, b+2448)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = N
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = fS
	if 1 < uint64(N+-1) {
		goto aw
	}
	dB = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	dC = float64(0)
	if base.F64_gt(dB, dC)|base.F64_lt(dB, dC) == 1 {
		goto y
	}
	goto j
n:
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = fL
	goto x
z:
	fo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fp
	Fn2612(m, b+3872, b+1728, 97256, 1209752)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = aY
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = fq
	if base.I32_wrap_i64(aY) == 0 {
		goto al
	}
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = aZ
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fs
	a0 = 4681489063872561152
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aZ
	Fn1139(m, b+3664, b+1712, b+1696, 775144822)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	if ft == 1 {
		cE = b + 3664
		goto ax
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fv
	Fn1001(m, b+3856, b+1680)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	cE = b + 3856
ax:
	o = *(*float64)(unsafe.Add(a, uint32(cE)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto ay
	}
	cG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
az:
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = base.F64_convert_i32_s(cG | 4)
	a1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = a1
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = a1
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fy
	Fn1531(m, b+3872, b+1664, 98264, b+1648, 1209824, 1)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = fA
	ka = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ka == 0 {
		goto ak
	}
	fB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fE
	Fn1531(m, b+3760, b+1632, 92000, b+1616, 1209896, 1)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	kc = *(*int32)(unsafe.Add(a, uint32(k)))
	cH = d + kc
	mx = *(*float64)(unsafe.Add(a, uint32(cH)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = mx
	a2 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = a2
	a3 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = a3
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(cH)+784)))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = a4
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = a3
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fH
	Fn1685(m, b+3840, b+1600, b+1584, b+1568)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fJ
	goto c
aA:
	if az == 0 {
		goto d
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fn
	j5 = Fn2487(m, b+1744)
	a = m.M
	if j5 == 0 {
		goto d
	}
	goto z
A:
	cC = d + ju
	eN = int64(*(*uint8)(unsafe.Add(a, uint32(cC)+928)))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = eN
	mt = *(*float64)(unsafe.Add(a, uint32(cC)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = mt
	jQ = 0
	jR = *(*int32)(unsafe.Add(a, _consts[28]))
	jS = Fn2579(m, jR+207, jQ)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = base.F64_convert_i32_u(jS)
	aL = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aL
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = eS
	Fn1694(m, b+3728, b+928, b+912, b+896)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+3736))
	if ac < 6 {
		goto o
	}
	mu = *(*float64)(unsafe.Add(a, uint32(b)+3728))
	if base.B2i32(ac == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mu) == 0) != 0 {
		goto o
	}
	if ac|128 == 195 {
		goto o
	}
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aM
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eU
	aN = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aM
	Fn1127(m, b+3712, b+880, b+864)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
aB:
	aO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aO
	aP = 4681470921930702848
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aO
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eY
	Fn1168(m, b+3696, b+848, b+832)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+3704))
	if ad < 6 {
		goto p
	}
	mv = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	if base.B2i32(ad == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mv) == 0) != 0 {
		goto p
	}
	if ad|128 == 195 {
		goto p
	}
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aQ
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = e0
	aR = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aQ
	Fn1127(m, b+3680, b+816, b+800)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
aC:
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = aS
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e4
	aT = 4681472571198144512
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aS
	Fn1168(m, b+3664, b+784, b+768)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e7
	Fn1682(m, b+3776, b+752, b+736, b+720)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	if 1 < uint64(aU+-1) {
		goto aD
	}
	dx = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	dy = float64(0)
	if base.F64_gt(dx, dy)|base.F64_lt(dx, dy) == 1 {
		goto B
	}
	goto h
as:
	if s != 195 {
		goto aE
	}
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	cB = jN
aF:
	if cB != 118 {
		g = d
		goto b
	}
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = aJ
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = eM
	aK = 4681470372174888960
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = aJ
	jP = Fn2594(m, b+2656, b+2640)
	a = m.M
	if jP == 0 {
		g = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
au:
	if s != 195 {
		goto aG
	}
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	cA = jF
aH:
	if cA != 115 {
		g = d
		goto b
	}
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = aA
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = eA
	aB = 4679754584279744512
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aA
	jH = Fn2594(m, b+2624, b+2608)
	a = m.M
	if jH == 0 {
		g = d
		goto b
	}
	eB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = eC
	Fn2612(m, b+3872, b+2592, 88248, 1211336)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = aD
	l = d + f
	jJ = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = aD
	Fn176(m, b+3872, jJ, b+2576)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = eI
	Fn2612(m, b+3872, b+2560, 97888, 1211408)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = aE
	ms = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+3624))
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = aG
	if ab < 6 {
		goto n
	}
	if base.B2i32(ab == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ms) == 0) != 0 {
		goto n
	}
	if ab|128 == 195 {
		goto n
	}
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = aH
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = eK
	aI = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = aH
	Fn1127(m, b+3872, b+2544, b+2528)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	goto x
av:
	if s != 195 {
		goto aI
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	cz = jw
aJ:
	if cz != 115 {
		g = d
		goto b
	}
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = at
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ek
	au = 4680797471058690048
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = at
	jy = Fn2594(m, b+1888, b+1872)
	a = m.M
	if jy == 0 {
		g = d
		goto b
	}
	el = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = em
	Fn2612(m, b+3808, b+1856, 88152, 1209608)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	k = d + f
	jA = *(*int32)(unsafe.Add(a, uint32(k)))
	en = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = eo
	Fn167(m, b+3648, jA, b+1840)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = es
	Fn2612(m, b+3872, b+1824, 97888, 1209680)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = av
	et = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = eu
	Fn168(m, b+3872, b+1808)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = ay
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ey = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ex
	Fn1682(m, b+3616, b+1792, b+1776, b+1760)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	if 1 < uint64(az+-1) {
		goto aA
	}
	dv = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	dw = float64(0)
	if base.F64_gt(dv, dw)|base.F64_lt(dv, dw) == 1 {
		goto z
	}
	goto d
at:
	if s != 195 {
		goto aK
	}
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	cy = jp
aL:
	if cy != 115 {
		g = d
		goto b
	}
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = ao
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ec
	ap = 4679749636477419520
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ao
	jr = Fn2594(m, b+992, b+976)
	a = m.M
	if jr == 0 {
		g = d
		goto b
	}
	ed = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eg
	Fn2612(m, b+3872, b+960, 97888, 1208240)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = aq
	eh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ei
	Fn2612(m, b+3744, b+944, 88152, 1208312)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	if as == 0 {
		goto aM
	}
	t = d + f
	ju = *(*int32)(unsafe.Add(a, uint32(t)))
	if as != 7 {
		goto A
	}
	mr = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	if base.I32_trunc_sat_f64_u(mr) != 0 {
		goto A
	}
aM:
	Fn2501(m, 42, 68376)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	jq = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	cy = jq
	goto aL
aI:
	jx = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	cz = jx
	goto aJ
aG:
	jG = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	cA = jG
	goto aH
aE:
	jO = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	cB = jO
	goto aF
o:
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = eW
	goto aB
p:
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = e2
	goto aC
B:
	j1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j1 == 0 {
		goto am
	}
	fd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fg
	Fn1531(m, b+3808, b+688, 92000, b+672, 1208384, 1)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(t)))
	cD = d + j3
	mw = *(*float64)(unsafe.Add(a, uint32(cD)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = mw
	aV = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = aV
	aW = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = aW
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(cD)+784)))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = aX
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aW
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fj
	Fn1685(m, b+3840, b+656, b+640, b+624)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fl
	goto c
aD:
	if aU == 0 {
		goto h
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fc
	j0 = Fn2487(m, b+704)
	a = m.M
	if j0 == 0 {
		goto h
	}
	goto B
ay:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		cF = 0
		goto aN
	}
	dz = float64(4.294967296e+09)
	ai = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), dz)), o)
	if base.F64_lt(ai, float64(0)) != 0 {
		goto aO
	}
	dA = ai
aP:
	cF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dA))
aN:
	cG = cF
	goto az
aO:
	dA = base.F64_add(ai, dz)
	goto aP
y:
	kh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if kh == 0 {
		goto aj
	}
	fV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = fY
	Fn1531(m, b+3728, b+2416, 92000, b+2400, 1211480, 1)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	kj = *(*int32)(unsafe.Add(a, uint32(l)))
	cI = d + kj
	my = *(*float64)(unsafe.Add(a, uint32(cI)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = my
	a9 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = a9
	ba = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = ba
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(cI)+784)))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = bb
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ba
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = f1
	Fn1685(m, b+3840, b+2384, b+2368, b+2352)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f3
	goto c
aw:
	if N == 0 {
		goto j
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = fU
	kg = Fn2487(m, b+2432)
	a = m.M
	if kg == 0 {
		goto j
	}
	goto y
ap:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		cL = 0
		goto aQ
	}
	dD = float64(4.294967296e+09)
	aj = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), dD)), p)
	if base.F64_lt(aj, float64(0)) != 0 {
		goto aR
	}
	dE = aj
aS:
	cL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dE))
aQ:
	cM = cL
	goto aq
aR:
	dE = base.F64_add(aj, dD)
	goto aS
w:
	ge = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = gf
	Fn2612(m, b+3872, b+2864, 92000, 1212848)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = bg
	gg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = gh
	Fn2612(m, b+3872, b+2848, 97256, 1212920)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = bi
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = gi
	if base.I32_wrap_i64(bi) == 0 {
		goto ai
	}
	bj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = bj
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = gk
	bk = 4681489063872561152
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bj
	Fn1139(m, b+3664, b+2832, b+2816, 775144822)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	if gl == 1 {
		cN = b + 3664
		goto aT
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = gn
	Fn1001(m, b+3872, b+2800)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	cN = b + 3872
aT:
	q = *(*float64)(unsafe.Add(a, uint32(cN)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto aU
	}
	cP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
aV:
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_convert_i32_s(cP | 4)
	bl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bl
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bl
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = gr
	Fn1531(m, b+3728, b+2784, 98264, b+2768, 1212992, 1)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = gt
	Fn2612(m, b+3712, b+2752, 72968, 1213064)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = gz
	Fn586(m, b+3872, b+2736, b+2720, b+2704)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	goto m
ar:
	if O == 0 {
		goto m
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = gd
	kp = Fn2487(m, b+2880)
	a = m.M
	if kp == 0 {
		goto m
	}
	goto w
aU:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		cO = 0
		goto aW
	}
	dH = float64(4.294967296e+09)
	ak = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), dH)), q)
	if base.F64_lt(ak, float64(0)) != 0 {
		goto aX
	}
	dI = ak
aY:
	cO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dI))
aW:
	cP = cO
	goto aV
aX:
	dI = base.F64_add(ak, dH)
	goto aY
u:
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = 37
	cS = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = base.F64_convert_i32_u(cS)
	cT = d + cS
	gL = int64(*(*uint8)(unsafe.Add(a, uint32(cT)+1136)))
	mB = *(*float64)(unsafe.Add(a, uint32(cT)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+3744)) = mB
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = gL
	cU = b + 3728
	kG = 2
	cV = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(cV<<1)+uint32(_consts[20]))))
	ae = cV * 12
	B = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[21])))
	kH = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[22])))
	if uint32(kH) <= uint32(B) {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[21]))) = B + cW
	kI = *(*int32)(unsafe.Add(a, _consts[23]))
	kJ = 7
	*(*uint8)(unsafe.Add(a, uint32(kI+int32(uint32(B)>>4)))) = uint8(kJ)
	C = B
a0:
	*(*int64)(unsafe.Add(a, uint32(cU)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cU))) = base.F64_convert_i32_u(C)
	kL = 0
	kM = *(*int32)(unsafe.Add(a, _consts[0]))
	D = kM + C
	*(*uint16)(unsafe.Add(a, uint32(D)+2)) = uint16(kG)
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(kL)
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = 65536
	cX = C + 16
	cY = 2147483647
	if uint32(cX) < uint32(cY) {
		goto a1
	}
	cZ = cY
a2:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = cZ
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = u
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = gR
	Fn1689(m, b+3776, b+2288, b+2272, b+2256, b+2240)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gV
	Fn517(m, b+3872, b+2224, b+2208)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	goto k
af:
	if P == 0 {
		goto k
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = gK
	kF = Fn2487(m, b+2304)
	a = m.M
	if kF == 0 {
		goto k
	}
	goto u
aZ:
	kK = Fn2503(m, cW, 7)
	a = m.M
	C = kK
	goto a0
a1:
	cZ = cX
	goto a2
l:
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = g1
	goto v
ag:
	if v == 0 {
		goto l
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = gZ
	kQ = Fn2487(m, b+2176)
	a = m.M
	if kQ != 0 {
		goto v
	}
	goto l
ah:
	Fn2501(m, 42, 67560)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	k7 = Fn2503(m, c5, 7)
	a = m.M
	F = k7
	goto U
V:
	c8 = c6
	goto W
X:
	lg = Fn2503(m, db, 7)
	a = m.M
	I = lg
	goto Y
Z:
	de = dc
	goto aa
ab:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(df)
	goto ac
i:
	hM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = hN
	goto t
ad:
	if U == 0 {
		goto i
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hL
	lq = Fn2487(m, b+448)
	a = m.M
	if lq != 0 {
		goto t
	}
	goto i
ae:
	Fn2501(m, 42, 67560)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ig
	Fn170(m, b+3872, b+1488, b+1472)
	a = m.M
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	goto e
N:
	if x == 0 {
		goto e
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ib
	lF = Fn2487(m, b+1504)
	a = m.M
	if lF == 0 {
		goto e
	}
	goto r
f:
	il = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = im
	goto s
O:
	if y == 0 {
		goto f
	}
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ik
	lI = Fn2487(m, b+1440)
	a = m.M
	if lI != 0 {
		goto s
	}
	goto f
R:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		dp = 0
		goto a3
	}
	dU = float64(4.294967296e+09)
	al = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), dU)), r)
	if base.F64_lt(al, float64(0)) != 0 {
		goto a4
	}
	dV = al
a5:
	dp = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dV))
a3:
	dq = dp
	goto S
a4:
	dV = base.F64_add(al, dU)
	goto a5
I:
	mh = Fn2503(m, dt, dr)
	a = m.M
	n = mh
	goto J
}
func Fn843(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, cY, b, aR, aS, d, c, e, f, i, C, ad, aT, D, cZ, c0 int32
	var c1, c2, G, c3, aU, aq, aV, ae, c4, aW, aX, c5, c6, aY, ar, as int32
	var V, aZ, c7, c8, a0, c9, a1, da, a2, a3, g, h, H, a4, j, db int32
	var dc, dd, de, df, dg, W, dh, di, dj, dk, a5, a6, a7, at, af, dl int32
	var dm, dn, do, I, dp, a8, ag, a9, dq, dr, ds, dt, ah, du, ai, ba int32
	var dv, dw, dx, dy, dz, dA, dB, bb, bc, bd, au, aj, dC, dD, dE, X int32
	var ak, be, dF, dG, dH, dI, dJ, av, dK, Y, J, dL, q, bf, bg, dM int32
	var al, bh, bi, bj, aw, am, dN, dO, dP, Z, an, bk, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, bl, d1, d2, d3, bm, ax, o, bn, d4 int32
	var d5, d6, d7, bo, ay, az, bp, d8, aa, d9, ea, eb, ec, ed, ee, ef int32
	var eg, eh, ei, ej, ek, aA, aB, el, em, en, eo, ep, bq, eq, er, E int32
	var F, es, et, ao, eu, ev, br, aC, aD, bs, ew, r, s, t, u, v int32
	var bt, w, ex, bu, aE, K, bv, bw, ey, ez, eA, bx, aF, by, bz, eB int32
	var eC, bA, bB, aG, bC, bD, eD, aH, eE, eF, eG, eH, eI, eJ, eK, eL int32
	var eM int32
	var k, bE, eN, eO, eP, eQ, eR, eS, eT, bF, eU, eV, eW, eX, bG, bH int64
	var eY, eZ, bI, e0, e1, e2, e3, e4, e5, bJ, bK, L, e6, e7, bL, e8 int64
	var e9, fa, fb, fc, fd, fe, ff, aI, fg, bM, bN, bO, bP, fh, fi, fj int64
	var fk, fl, fm, fn, bQ, fo, fp, fq, fr, bR, bS, bT, fs, ft, fu, fv int64
	var fw, fx, fy, fz, ab, fA, fB, bU, fC, fD, fE, fF, bV, bW, aJ, bX int64
	var bY, x, bZ, b0, b1, fG, b2, b3, l, fH, fI, fJ, fK, N, fL, aK int64
	var b4, fM, fN, b5, fO, fP, fQ, fR, fS, b6, b7, y, b8, b9, ca, fT int64
	var cb, cc, n, fU, fV, fW, fX, fY, fZ, f0, f1, cd, z, f2, f3, f4 int64
	var f5, f6, f7, f8, f9, ga, gb, gc, ce, cf, gd, ge, gf, gg, gh, gi int64
	var gj, gk, gl, gm, gn, cg, ch, gp, gq, ci, cj, gr, gs, gt, gu, gv int64
	var ck, gw, gx, gy, gz, gA, cl, A, gB, gC, gD, gE, gF, gG, gH, gI int64
	var gJ, gK, gL, cm, cn, gM, gN, gO, co, B, gP, gQ, gR, gS, gT, gU int64
	var gV, gW, gX, gY, gZ, cp, cq, g0, g1, g2, g3, g4, g5, cr, cs, g6 int64
	var g7, g8, g9, ct, cu, cv, ha, hb, cw, hc, hd, he, cx, hf, hg, hh int64
	var hi, hj, cy, hk, hl, cz, cA, hm, hn, cB, ho, hp, hq, cC, hr, hs int64
	var ht, hu, cD int64
	var O, cE, aL, cF, hv, cG, cH, P, hw, cI, cJ, cK, hx, hy, cL, ac float64
	var cM, cN, hz, ap, hA, hB, hC, hD, Q, cO, aM, cP, R, cQ, aN, cR float64
	var hE, S, cS, aO, cT, T, cU, aP, cV, U, cW, aQ, cX float64
	_, _, _, _, _, _ = c4, c6, c7, dK, el, eo
	p = 0
	cY = m.G0
	b = cY - 3072
	m.G0 = b
	aR = -1
	aS = p
	d = p
	c = p
	e = p
	f = p
	i = p
	C = p
	ad = p
	aT = p
y:
	if aR == 1 {
		g = aS
		h = C
		H = ad
		a4 = aT
		goto g
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = k
	D = l2 + 8
	bE = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if bE != 9 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = D
	cZ = ad & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(cZ)
	eN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eO
	Fn1099(m, b+2976, b+1608)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
A:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = eT
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = bF
	G = base.B2i32(bF == 1)
	if G == 0 {
		goto B
	}
	aU = b + 2992
C:
	O = *(*float64)(unsafe.Add(a, uint32(aU)))
	if base.F64_lt(base.F64_abs(O), float64(9.223372036854776e+18)) == 0 {
		goto D
	}
	aV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(O))
	ae = C
E:
	if aV&2 == 0 {
		r = D
		cy = bE
		s = e
		t = f
		u = i
		v = ae
		bt = G
		goto h
	}
	c4 = 0
	aW = *(*int32)(unsafe.Add(a, _consts[3]))
	aX = aW + 1
	*(*int32)(unsafe.Add(a, _consts[3])) = aX
	c5 = *(*int32)(unsafe.Add(a, _consts[8]))
	if aW < c5 {
		a1 = aX
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = ae
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = D
	c6 = 0
	aY = *(*int32)(unsafe.Add(a, _consts[3]))
	ar = *(*int32)(unsafe.Add(a, _consts[8]))
	if aY <= ar {
		aZ = ar
		goto F
	}
	as = ar
G:
	if as != 0 {
		goto H
	}
	V = 8
I:
	if V < aY {
		as = V
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = V
	aZ = V
F:
	c7 = 0
	c8 = *(*int32)(unsafe.Add(a, _consts[9]))
	a0 = Fn906(m, c8, aZ*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[9])) = a0
	if a0 != 0 {
		goto J
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cD = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cD
	*(*int64)(unsafe.Add(a, uint32(l0))) = cD
	m.G0 = b + 3072
	return
j:
	goto K
a:
	eC = int32(m.ExcTag)
	hu = int64(m.ExcVals[0])
	m.ExcPending = 0
	if eC == 0 {
		goto L
	}
	m.ExcPending = 1
M:
	return
h:
	w = bt & 1
	if w == 0 {
		goto N
	}
	bu = b + 2992
O:
	T = *(*float64)(unsafe.Add(a, uint32(bu)))
	if base.F64_lt(base.F64_abs(T), float64(9.223372036854776e+18)) == 0 {
		goto P
	}
	K = d
	bv = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(T))
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 1
	bw = bv & 4096
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = base.F64_convert_i32_u(bw)
	if bw == 0 {
		goto j
	}
	if base.I32_wrap_i64(cy) != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(w)
	Fn2501(m, 42, 67560)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	goto b
g:
	if a4 != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	j = H & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	eW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eX
	Fn2612(m, b+2672, b+1512, 4488, 1192256)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bG
T:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+2952))
	if dc != 7 {
		goto U
	}
	hv = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	if base.I32_trunc_sat_f64_u(hv) == 0 {
		goto k
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eZ
	Fn769(m, b+2656, l1, b+1496)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	if 1 < uint64(bI+-1) {
		goto V
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	cH = float64(0)
	if base.F64_gt(cG, cH)|base.F64_lt(cG, cH) == 1 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gZ
	Fn2612(m, b+2640, b+1464, 4488, 1192760)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = cp
	goto T
z:
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = D
	c1 = ad & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(c1)
	eP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = eQ
	Fn2612(m, b+2704, b+1624, 32800, 1192184)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = eS
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = C
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = D
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eV
	Fn1001(m, b+2688, b+1592)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	aU = b + 2688
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = C
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = D
	if 9218868437227405311 < base.I64_reinterpret_f64(O)&9223372036854775807 {
		aq = 0
		goto W
	}
	cE = float64(4.294967296e+09)
	aL = base.F64_copysign(base.F64_sub(O, base.F64_mul(base.F64_trunc(base.F64_mul(O, float64(2.3283064365386963e-10))), cE)), O)
	if base.F64_lt(aL, float64(0)) != 0 {
		goto X
	}
	cF = aL
Y:
	aq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cF))
W:
	aV = aq
	ae = aq
	goto E
X:
	cF = base.F64_add(aL, cE)
	goto Y
i:
	da = *(*int32)(unsafe.Add(a, _consts[9]))
	a2 = da + a1*164 + -164
	a3 = b + 1644
	if a3 == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	g = D
	h = ae
	H = G
	a4 = 0
	goto g
J:
	c9 = *(*int32)(unsafe.Add(a, _consts[3]))
	a1 = c9
	goto i
H:
	V = as << 1
	goto I
Z:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ct = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	if ct != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	es = H & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(es)
	Fn2501(m, 42, 67560)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto b
S:
	eo = 0
	ep = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = ep + -1
	g0 = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = g0
	g1 = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = g3
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	bq = H & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(bq)
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	g4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = g5
	Fn2612(m, b+1840, b+1576, 4488, 1198808)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(bq)
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cr
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = g9
	Fn711(m, b+1824, l1, b+1560, b+1544, b+1528)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	E = f
	F = i
	goto n
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = e5
	Fn2612(m, b+2624, b+1448, 4488, 1192832)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bJ
	dg = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	L = 7
	P = float64(0)
ab:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+2936))
	if dh != 7 {
		goto ac
	}
	hw = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	if base.I32_trunc_sat_f64_u(hw) == 0 {
		goto o
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = e7
	Fn832(m, b+3008, b+1432)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	if 1 < uint64(bL+-1) {
		goto ad
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	cJ = float64(0)
	if base.F64_gt(cI, cJ)|base.F64_lt(cI, cJ) == 1 {
		goto p
	}
	ab = L
	ac = P
c:
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fB
	Fn833(m, b+3024, b+1192)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	if 1 < uint64(bU+-1) {
		goto ae
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	cN = float64(0)
	if base.F64_gt(cM, cN)|base.F64_lt(cM, cN) != 1 {
		goto d
	}
o:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	if aJ == 0 {
		goto af
	}
	if aJ != 7 {
		goto q
	}
	hz = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	if base.I32_trunc_sat_f64_u(hz) != 0 {
		goto q
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	bb = 72
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(bc<<1)+uint32(_consts[20]))))
	au = bc * 12
	aj = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[21])))
	dC = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[22])))
	if uint32(dC) <= uint32(aj) {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[21]))) = aj + bd
	dD = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*uint8)(unsafe.Add(a, uint32(dD+int32(uint32(aj)>>4)))) = uint8(bb)
	X = aj
ah:
	ak = W + X
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = X + 16
	be = 0
	*(*int32)(unsafe.Add(a, uint32(ak))) = be
	bX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bX
	bY = 4639833516098453504
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bY
	Fn2574(m, X, be, b+152)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = 1
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = x
	bZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bZ
	b0 = 4639833516098453504
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = b0
	b1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_convert_i32_u(X)
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bZ
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b1
	Fn776(m, b+2512, b+136, b+120, b+104, b+88)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = b3
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn984(m, b+2432, b+72, b+56, b+40, b+24)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fI
	Fn2499(m, b+8)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto b
l:
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = e3
	goto k
V:
	if bI == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = e1
	de = Fn2487(m, b+1480)
	a = m.M
	if de == 0 {
		goto m
	}
	goto l
p:
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fb
	Fn2612(m, b+2608, b+1400, 87856, 1192904)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = fd
	a5 = base.I32_trunc_sat_f64_u(P)
	if L != 7 {
		goto ai
	}
	if a5 != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(a6<<1)+uint32(_consts[20]))))
	at = a6 * 12
	af = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[21])))
	dl = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[22])))
	if uint32(dl) <= uint32(af) {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[21]))) = af + a7
	dm = *(*int32)(unsafe.Add(a, _consts[23]))
	dn = 72
	*(*uint8)(unsafe.Add(a, uint32(dm+int32(uint32(af)>>4)))) = uint8(dn)
	I = af
al:
	dp = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = a8 + I
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = dp
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = 4
	a9 = I + 16
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	base.MemoryFill(m, a8+a9, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ff
	Fn2575(m, I, 0, b+1208)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W+I))) = 1
	cK = base.F64_convert_i32_u(I)
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = cK
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = aI
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = fg
	ab = aI
	ac = cK
	goto c
ad:
	if bL == 0 {
		ab = L
		ac = P
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = e9
	dj = Fn2487(m, b+1416)
	a = m.M
	if dj == 0 {
		ab = L
		ac = P
		goto c
	}
	goto p
r:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = fz
	ab = L
	ac = P
	goto c
aj:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bT
	Fn2612(m, b+2720, b+1272, 68512, 1471400)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fx
	Fn1682(m, b+2912, b+1256, b+1240, b+1224)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto r
ai:
	dr = *(*int32)(unsafe.Add(a, uint32(W+a5)+12))
	if dr == 0 {
		goto am
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bN
	Fn2612(m, b+2880, b+1384, 68512, 1192976)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bP
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fk
	Fn1682(m, b+2592, b+1368, b+1352, b+1336)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	hx = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	bR = fl
	cL = hx
an:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bR
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = cL
	goto r
ak:
	do = Fn2503(m, a7, 72)
	a = m.M
	I = do
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	ah = Fn2481(m, dg, 72)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	ai = W + ah
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ah + 16
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(ai))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fn
	Fn2575(m, ah, ba, b+1320)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = 1
	bQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(ah)
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bQ
	Fn1136(m, b+2576, b+1304, b+1288)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	hy = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	bR = fr
	cL = hy
	goto an
d:
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fF
	Fn2612(m, b+2544, b+1160, 4488, 1193048)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bV
	L = ab
	P = ac
	goto ab
ae:
	if bU == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fD
	dA = Fn2487(m, b+1176)
	a = m.M
	if dA != 0 {
		goto o
	}
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fK
	Fn2612(m, b+2368, b+1144, 87784, 1193120)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = N
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = fL
	ap = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	if N != 1 {
		goto ao
	}
	if base.F64_eq(ap, float64(27)) != 0 {
		goto s
	}
	if base.F64_eq(ap, float64(5)) != 0 {
		goto t
	}
	if base.F64_ne(ap, float64(3)) != 0 {
		goto e
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gL
	Fn2612(m, b+2080, b+936, 87856, 1197080)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cn
	Fn2612(m, b+2064, b+920, 72688, 1197152)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = gM
	hE = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = hE
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	gN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gO
	Fn770(m, b+2768, l1, b+904)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	eh = *(*int32)(unsafe.Add(a, _consts[28]))
	ei = Fn2579(m, eh+573, l1)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	co = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = co
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = base.F64_convert_i32_u(ei)
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = co
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = B
	gQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gX
	Fn771(m, b+2016, b+888, l1, b+872, b+856, b+840, b+824, b+808, b+792)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	aA = f
	aB = i
v:
	el = 0
	em = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = em + -1
	E = aA
	F = aB
	goto n
ag:
	dE = Fn2503(m, bd, bb)
	a = m.M
	X = dE
	goto ah
t:
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gc
	Fn2612(m, b+2272, b+776, 87856, 1196864)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ce
	bl = base.I32_wrap_i64(aJ)
	if bl != 9 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ge
	Fn1099(m, b+2256, b+744)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = gg
aq:
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	if gl != 1 {
		goto ar
	}
	bm = b + 2912
as:
	Q = *(*float64)(unsafe.Add(a, uint32(bm)))
	if base.F64_lt(base.F64_abs(Q), float64(9.223372036854776e+18)) == 0 {
		goto at
	}
	o = i
	bn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Q))
au:
	if bn&32 == 0 {
		aa = f
		goto w
	}
	cg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = cg
	ch = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cg
	Fn824(m, b+2192, b+712, b+696)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if bl != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	Fn2501(m, 42, 67560)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fX
	Fn2612(m, b+2336, b+472, 87856, 1193192)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = fZ
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f1
	Fn770(m, b+2848, l1, b+456)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	dW = *(*int32)(unsafe.Add(a, _consts[28]))
	dX = Fn2579(m, dW+574, l1)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	cd = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = cd
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_convert_i32_u(dX)
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cd
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = z
	f3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ga
	Fn772(m, b+2288, b+440, l1, b+424, b+408, b+392, b+376, b+360, b+344)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	aA = f
	aB = i
	goto v
e:
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aK
	b4 = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aK
	Y = b + 1128
	J = b + 1112
	dL = m.G0
	q = dL - 32
	m.G0 = q
	b5 = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if b5 != aK {
		goto aw
	}
	fO = *(*int64)(unsafe.Add(a, uint32(J)+8))
	hA = *(*float64)(unsafe.Add(a, uint32(Y)))
	hB = *(*float64)(unsafe.Add(a, uint32(J)))
	al = base.B2i32(fO == 1) & base.F64_eq(hA, hB)
f:
	m.G0 = q + 32
	if al != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	bh = 72
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(bi<<1)+uint32(_consts[20]))))
	aw = bi * 12
	am = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[21])))
	dN = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[22])))
	if uint32(dN) <= uint32(am) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[21]))) = am + bj
	dO = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*uint8)(unsafe.Add(a, uint32(dO+int32(uint32(am)>>4)))) = uint8(bh)
	Z = am
ay:
	an = W + Z
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = Z + 16
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(an))) = bk
	b6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = b6
	b7 = 4639868700470542336
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b7
	Fn2574(m, Z, bk, b+1096)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = 1
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = y
	b8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = b8
	b9 = 4639868700470542336
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = b9
	ca = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(Z)
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = b8
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ca
	Fn776(m, b+1984, b+1080, b+1064, b+1048, b+1032)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = cc
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = n
	Fn984(m, b+1904, b+1016, b+1000, b+984, b+968)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fV
	Fn2499(m, b+952)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto b
ao:
	av = base.I32_trunc_sat_f64_u(ap)
	dK = base.B2i32(base.I32_wrap_i64(N) != 1)
	if base.I32_wrap_i64(N) != 1 {
		goto az
	}
	if av == 27 {
		goto s
	}
az:
	if base.I32_wrap_i64(N) != 1 {
		goto aA
	}
	if av == 5 {
		goto t
	}
aA:
	if base.I32_wrap_i64(N) != 1 {
		goto e
	}
	if av == 3 {
		goto u
	}
	goto e
aw:
	bf = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bg = base.I32_wrap_i64(b5)
	if bg&-129 != 67 {
		goto aB
	}
	if bf&-129 == 67 {
		fP = *(*int64)(unsafe.Add(a, uint32(Y)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+24)) = fP
		fQ = *(*int64)(unsafe.Add(a, uint32(Y)))
		*(*int64)(unsafe.Add(a, uint32(q)+16)) = fQ
		fR = *(*int64)(unsafe.Add(a, uint32(J)))
		*(*int64)(unsafe.Add(a, uint32(q))) = fR
		fS = *(*int64)(unsafe.Add(a, uint32(J)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = fS
		dM = Fn2594(m, q+16, q)
		a = m.M
		al = dM
		goto f
	}
aB:
	if bg != bf {
		al = 0
		goto f
	}
	hC = *(*float64)(unsafe.Add(a, uint32(Y)))
	hD = *(*float64)(unsafe.Add(a, uint32(J)))
	al = base.B2i32(base.I32_trunc_sat_f64_u(hC) == base.I32_trunc_sat_f64_u(hD))
	goto f
ax:
	dP = Fn2503(m, bj, bh)
	a = m.M
	Z = dP
	goto ay
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gi
	Fn2612(m, b+2240, b+760, 32800, 1196936)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = gk
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gn
	Fn1001(m, b+2224, b+728)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	bm = b + 2224
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	if 9218868437227405311 < base.I64_reinterpret_f64(Q)&9223372036854775807 {
		ax = 0
		goto aC
	}
	cO = float64(4.294967296e+09)
	aM = base.F64_copysign(base.F64_sub(Q, base.F64_mul(base.F64_trunc(base.F64_mul(Q, float64(2.3283064365386963e-10))), cO)), Q)
	if base.F64_lt(aM, float64(0)) != 0 {
		goto aD
	}
	cP = aM
aE:
	ax = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cP))
aC:
	o = ax
	bn = ax
	goto au
aD:
	cP = base.F64_add(aM, cO)
	goto aE
w:
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	gz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gA
	Fn770(m, b+2800, l1, b+600)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	ea = *(*int32)(unsafe.Add(a, _consts[28]))
	eb = Fn2579(m, ea+574, l1)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	cl = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = cl
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_convert_i32_u(eb)
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cl
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = A
	gC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gJ
	Fn772(m, b+2096, b+584, l1, b+568, b+552, b+536, b+520, b+504, b+488)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	aA = aa
	aB = o
	goto v
av:
	ci = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ci
	cj = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ci
	Fn1139(m, b+2864, b+680, b+664, -1554927784)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	if gt != 1 {
		goto aF
	}
	bo = b + 2864
aG:
	R = *(*float64)(unsafe.Add(a, uint32(bo)))
	if base.F64_lt(base.F64_abs(R), float64(9.223372036854776e+18)) == 0 {
		goto aH
	}
	az = f
	bp = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(R))
aI:
	ck = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_s(bp & -33)
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ck
	Fn1531(m, b+2896, b+632, 32800, b+616, 1197008, 1)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	aa = az
	goto w
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gv
	Fn1001(m, b+2144, b+648)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	bo = b + 2144
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(j)
	if 9218868437227405311 < base.I64_reinterpret_f64(R)&9223372036854775807 {
		ay = 0
		goto aJ
	}
	cQ = float64(4.294967296e+09)
	aN = base.F64_copysign(base.F64_sub(R, base.F64_mul(base.F64_trunc(base.F64_mul(R, float64(2.3283064365386963e-10))), cQ)), R)
	if base.F64_lt(aN, float64(0)) != 0 {
		goto aK
	}
	cR = aN
aL:
	ay = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cR))
aJ:
	az = ay
	bp = ay
	goto aI
aK:
	cR = base.F64_add(aN, cQ)
	goto aL
aa:
	cu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cu
	cv = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	ao = H & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(ao)
	ha = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hb
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cu
	Fn1139(m, b+1808, b+328, b+312, -1554927784)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = cw
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = hc
	if cw != 1 {
		goto aM
	}
	br = b + 2864
aN:
	S = *(*float64)(unsafe.Add(a, uint32(br)))
	if base.F64_lt(base.F64_abs(S), float64(9.223372036854776e+18)) == 0 {
		goto aO
	}
	aD = e
	bs = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(S))
aP:
	cx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(ao)
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_s(bs & -3)
	hf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cx
	Fn1531(m, b+1776, b+280, 32800, b+264, 1198880, 1)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	hi = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = hj
	r = g
	cy = ct
	s = aD
	t = E
	u = F
	v = h
	bt = H
	goto h
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(ao)
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = he
	Fn1001(m, b+1744, b+296)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	br = b + 1744
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(ao)
	if 9218868437227405311 < base.I64_reinterpret_f64(S)&9223372036854775807 {
		aC = 0
		goto aQ
	}
	cS = float64(4.294967296e+09)
	aO = base.F64_copysign(base.F64_sub(S, base.F64_mul(base.F64_trunc(base.F64_mul(S, float64(2.3283064365386963e-10))), cS)), S)
	if base.F64_lt(aO, float64(0)) != 0 {
		goto aR
	}
	cT = aO
aS:
	aC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cT))
aQ:
	aD = aC
	bs = aC
	goto aP
aR:
	cT = base.F64_add(aO, cS)
	goto aS
N:
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(w)
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hl
	Fn1001(m, b+1728, b+248)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	bu = b + 1728
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(w)
	if 9218868437227405311 < base.I64_reinterpret_f64(T)&9223372036854775807 {
		aE = 0
		goto aT
	}
	cU = float64(4.294967296e+09)
	aP = base.F64_copysign(base.F64_sub(T, base.F64_mul(base.F64_trunc(base.F64_mul(T, float64(2.3283064365386963e-10))), cU)), T)
	if base.F64_lt(aP, float64(0)) != 0 {
		goto aU
	}
	cV = aP
aV:
	aE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cV))
aT:
	K = aE
	bv = aE
	goto Q
aU:
	cV = base.F64_add(aP, cU)
	goto aV
R:
	cz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cz
	cA = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(w)
	hm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hn
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cz
	Fn1139(m, b+1712, b+232, b+216, -1554927784)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = cB
	ho = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = ho
	if cB != 1 {
		goto aW
	}
	bx = b + 2864
aX:
	U = *(*float64)(unsafe.Add(a, uint32(bx)))
	if base.F64_lt(base.F64_abs(U), float64(9.223372036854776e+18)) == 0 {
		goto aY
	}
	by = c
	bz = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(U))
aZ:
	cC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_s(bz & -4097)
	hr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cC
	Fn1531(m, b+1680, b+184, 32800, b+168, 1198952, 1)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	goto j
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(w)
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hq
	Fn1001(m, b+1648, b+200)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	bx = b + 1648
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+3044)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3048)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3068)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+3067)) = uint8(w)
	if 9218868437227405311 < base.I64_reinterpret_f64(U)&9223372036854775807 {
		aF = 0
		goto a0
	}
	cW = float64(4.294967296e+09)
	aQ = base.F64_copysign(base.F64_sub(U, base.F64_mul(base.F64_trunc(base.F64_mul(U, float64(2.3283064365386963e-10))), cW)), U)
	if base.F64_lt(aQ, float64(0)) != 0 {
		goto a1
	}
	cX = aQ
a2:
	aF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cX))
a0:
	by = aF
	bz = aF
	goto aZ
a1:
	cX = base.F64_add(aQ, cW)
	goto a2
L:
	bA = int32(hu)
	m.G0 = b
	bB = *(*int32)(unsafe.Add(a, uint32(bA+4)))
	aG = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = b + 1644
	bD = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if bD == 0 {
		goto x
	}
	if bC == 0 {
		goto x
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aG)))
	if eD == bC {
		goto a3
	}
	aH = 0
a4:
	if aH != 0 {
		eE = *(*int32)(unsafe.Add(a, uint32(b)+3068))
		eF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3067)))
		eG = *(*int32)(unsafe.Add(a, uint32(b)+3060))
		eH = *(*int32)(unsafe.Add(a, uint32(b)+3056))
		eI = *(*int32)(unsafe.Add(a, uint32(b)+3052))
		eJ = *(*int32)(unsafe.Add(a, uint32(b)+3048))
		eK = *(*int32)(unsafe.Add(a, uint32(b)+3044))
		eL = *(*int32)(unsafe.Add(a, uint32(b)+3040))
		aR = aH
		aS = eE
		d = eK
		c = eL
		e = eJ
		f = eI
		i = eH
		C = eG
		ad = eF
		aT = bB
		goto y
	}
	Fn20(m, aG, bB)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	aH = bD
	goto a4
}
func Fn871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var c, w, aS, aT, aU, aV, aW, aX, aY, B, aZ, a0, R, S, d, n int64
	var T, a1, a2, a3, a4, a5, D, a6, a7, r, e, a8, a9, ba, bb, bc int64
	var bd, be, bf, bg, bh, bi, bj, f, bk, bl, bm, bn, bo, bp, bq, br int64
	var bs, bt, bu, bv, bw, bx, by, bz, U, V, bA, bB, W, bC, bD, bE int64
	var bF, bG, bH, bI, bJ, g, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int64
	var bU, bV, h, bW, bX, bY, bZ, X, b0, b1, Y, b2, b3, b4, Z, b5 int64
	var b6, b7, b8, b9, ca, cb, i, cc, cd, ce, cf, cg, ch, ci, cj, ck int64
	var cl, x, y, E, cm, cn, co, cp, cq, F, cr, cs, ct, cu, aa, ab int64
	var cv, cw, j, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ int64
	var G, cK, cL, cM, cN, H, cO, cP, cQ, cR, ac, ad, cS, cT, k, l int64
	var cU, cV, ae, cW, cX, af int64
	var cY, b, cZ, c0, c1, ag, ah, ai, c2, aj, z, c3, c4, c5, A, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, ak, al, am, di, dj int32
	var dk, dl, dm, dn, do, dp, dq, an, ao, ap, dr, ds, dt, du, dv, dw int32
	var aq, ar, dx, dy, dz, dA, dB, dC, dD, dE, dF, as, at, dG, dH, dI int32
	var dJ, dK int32
	var s, au, t, av, I, aw, ax, C, ay, J, o, dL, u, az, K, aA float64
	var v, aB, L, aC, aD, aE, dM, p, aF, N, aG, aH, aI, O, aJ, aK float64
	var aL, dN, q, aM, P, aN, aO, aP, Q, aQ, aR float64
	_, _, _, _, _, _, _ = c6, c7, da, di, dl, ds, dB
	c = 0
	cY = m.G0
	b = cY - 1584
	m.G0 = b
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
	s = *(*float64)(unsafe.Add(a, uint32(l9)))
	w = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = s
	if 1 < uint64(w+-1) {
		goto r
	}
	au = float64(0)
	if base.F64_gt(s, au)|base.F64_lt(s, au) == 1 {
		goto g
	}
	C = s
	B = w
e:
	*(*int64)(unsafe.Add(a, uint32(l9)+8)) = B
	*(*float64)(unsafe.Add(a, uint32(l9))) = C
	aZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = a0
	Fn2612(m, b+1568, b+1136, 87840, 1259792)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	R = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = R
	*(*float64)(unsafe.Add(a, uint32(l6))) = ay
	if base.I32_wrap_i64(R) != 7 {
		goto s
	}
	if base.I32_trunc_sat_f64_u(ay) == 0 {
		goto t
	}
s:
	aj = *(*int32)(unsafe.Add(a, _consts[28]))
	z = aj + 618
	S = 0
	d = S
	n = S
h:
	T = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = T
	a1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = a1
	if base.I32_wrap_i64(T) != 9 {
		goto u
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = a3
	Fn1099(m, b+1568, b+1104)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
v:
	J = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	D = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = J
	a6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = a7
	Fn2612(m, b+1568, b+1088, 87784, 1259936)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	r = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	if r == 1 {
		goto w
	}
	A = base.I32_trunc_sat_f64_u(o)
	c6 = base.B2i32(r&4294967295 != 1)
	if r&4294967295 != 1 {
		goto x
	}
	if base.B2i32(A == 0)|base.B2i32(A&-5 == 11) != 0 {
		goto d
	}
x:
	if r&4294967295 != 1 {
		goto y
	}
	if A == 23 {
		k = d
		l = n
		goto b
	}
y:
	if r&4294967295 != 1 {
		goto z
	}
	if A == 22 {
		goto i
	}
z:
	if r&4294967295 != 1 {
		goto f
	}
	if A != 24 {
		goto f
	}
A:
	if d == 6 {
		goto B
	}
	dB = Fn2579(m, z, l2)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
B:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = j
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	cz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cI
	Fn871(m, b+1568, b+224, l2, b+208, b+192, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cJ
	G = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = G
	if 1 < uint64(G+-1) {
		goto C
	}
	aK = *(*float64)(unsafe.Add(a, uint32(l9)))
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) == 1 {
		goto j
	}
k:
	aP = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	H = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = aP
	if uint64(H+-1) < 2 {
		Q = aP
		goto l
	}
	if H == 0 {
		goto c
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cP
	dG = Fn2487(m, b+64)
	a = m.M
	if dG != 0 {
		goto m
	}
c:
	k = 6
	l = n
b:
	cU = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cV
	Fn2612(m, b+1568, b, 87808, 1260440)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = ae
	*(*float64)(unsafe.Add(a, uint32(l6))) = aR
	if base.I32_wrap_i64(ae) != 7 {
		d = k
		n = l
		goto h
	}
	if base.I32_trunc_sat_f64_u(aR) != 0 {
		d = k
		n = l
		goto h
	}
t:
	dK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dK == 0 {
		goto D
	}
	cW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cX
E:
	m.G0 = b + 1584
	return
g:
	aU = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aV
	Fn2612(m, b+1552, b+1168, 88008, 1259720)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if aW == 1 {
		ag = b + 1552
		goto F
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aY
	Fn1001(m, b+1568, b+1152)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	ag = b + 1568
F:
	t = *(*float64)(unsafe.Add(a, uint32(ag)))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto G
	}
	ai = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
H:
	if ai&10256 != 0 {
		goto I
	}
	ax = float64(0)
J:
	C = ax
	B = 2
	goto e
r:
	if w == 0 {
		C = s
		B = 0
		goto e
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aT
	cZ = Fn2487(m, b+1184)
	a = m.M
	if cZ == 0 {
		C = s
		B = w
		goto e
	}
	goto g
a:
	return
G:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		ah = 0
		goto K
	}
	av = float64(4.294967296e+09)
	I = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), av)), t)
	if base.F64_lt(I, float64(0)) != 0 {
		goto L
	}
	aw = I
M:
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aw))
K:
	ai = ah
	goto H
L:
	aw = base.F64_add(I, av)
	goto M
I:
	ax = float64(1)
	goto J
u:
	a4 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = a5
	Fn2612(m, b+1568, b+1120, 32800, 1259864)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto v
i:
	by = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bz
	Fn2612(m, b+1568, b+928, 87856, 1260008)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = U
	bA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bB
	Fn2612(m, b+1568, b+912, 87936, 1260080)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = W
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bC
	if base.I32_wrap_i64(W) != 7 {
		goto N
	}
	dL = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	if base.I32_trunc_sat_f64_u(dL) == 0 {
		goto O
	}
N:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bE
	Fn2612(m, b+1472, b+896, 90656, 1260152)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	if bF == 1 {
		ak = b + 1472
		goto P
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bH
	Fn1001(m, b+1568, b+880)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	ak = b + 1568
P:
	u = *(*float64)(unsafe.Add(a, uint32(ak)))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto Q
	}
	am = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
R:
	if am&2 == 0 {
		goto S
	}
	if d == 6 {
		goto T
	}
	di = Fn2579(m, z, l2)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
T:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bJ
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = g
	bK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bT
	Fn871(m, b+1456, b+864, l2, b+848, b+832, b+816, b+800, b+784, b+768, b+752)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
U:
	x = 6
	y = n
V:
	E = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = E
	cm = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cm
	if 1 < uint64(E+-1) {
		goto W
	}
	aD = *(*float64)(unsafe.Add(a, uint32(l9)))
	aE = float64(0)
	if base.F64_gt(aD, aE)|base.F64_lt(aD, aE) == 1 {
		goto n
	}
o:
	aI = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	F = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = aI
	if uint64(F+-1) < 2 {
		O = aI
		goto p
	}
	if F == 0 {
		k = x
		l = y
		goto b
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cs
	dy = Fn2487(m, b+416)
	a = m.M
	if dy != 0 {
		goto q
	}
	k = x
	l = y
	goto b
d:
	if d == 6 {
		goto X
	}
	da = Fn2579(m, z, l2)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
X:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = f
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = f
	bm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bv
	Fn871(m, b+1568, b+1072, l2, b+1056, b+1040, b+1024, b+1008, b+992, b+976, b+960)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bx
	Fn828(m, b+1568, l2, float64(8), b+944)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto c
f:
	if d == 6 {
		goto Y
	}
	c7 = Fn2579(m, z, l2)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
Y:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = e
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	ba = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bj
	Fn871(m, b+1568, b+352, l2, b+336, b+320, b+304, b+288, b+272, b+256, b+240)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto c
w:
	if base.F64_eq(o, float64(15)) != 0 {
		goto d
	}
	if base.F64_eq(o, float64(0)) != 0 {
		goto d
	}
	if base.F64_eq(o, float64(11)) != 0 {
		goto d
	}
	if base.F64_eq(o, float64(23)) != 0 {
		k = d
		l = n
		goto b
	}
	if base.F64_eq(o, float64(22)) != 0 {
		goto i
	}
	if base.F64_eq(o, float64(24)) != 0 {
		goto A
	}
	goto f
q:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cu
	Fn2612(m, b+1568, b+400, 87824, 1260296)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aa
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cw
	Fn866(m, b+1568, l2, b+384, b+368)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	k = x
	l = y
	goto b
p:
	aJ = float64(0)
	if base.F64_gt(O, aJ)|base.F64_lt(O, aJ) != 1 {
		k = x
		l = y
		goto b
	}
	goto q
Z:
	Fn2501(m, 42, 67560)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	do = *(*int32)(unsafe.Add(a, uint32(b)+1496))
	if do == 0 {
		goto Z
	}
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = X
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b1
	Y = 4680966246093553664
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = X
	Fn1139(m, b+1456, b+656, b+640, 1683317157)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if b2 == 1 {
		an = b + 1456
		goto aa
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b4
	Fn1001(m, b+1296, b+624)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	an = b + 1296
aa:
	v = *(*float64)(unsafe.Add(a, uint32(an)))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto ab
	}
	ap = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
ac:
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_s(ap | 2)
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = Z
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Z
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b7
	Fn1531(m, b+1568, b+608, 90656, b+592, 1260224, 1)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = b9
	if d == 6 {
		goto ad
	}
	ds = Fn2579(m, z, l2)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
ad:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cb
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = i
	cc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cl
	Fn871(m, b+1568, b+576, l2, b+560, b+544, b+528, b+512, b+496, b+480, b+464)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto U
Q:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		al = 0
		goto ae
	}
	az = float64(4.294967296e+09)
	K = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), az)), u)
	if base.F64_lt(K, float64(0)) != 0 {
		goto af
	}
	aA = K
ag:
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aA))
ae:
	am = al
	goto R
af:
	aA = base.F64_add(K, az)
	goto ag
S:
	if n == 6 {
		goto ah
	}
	dl = Fn2579(m, aj+619, l2)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
ah:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bV
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h
	bW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bZ
	Fn870(m, b+1456, b+736, l2, b+720, b+704, b+688, b+672)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	x = d
	y = 6
	goto V
ab:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		ao = 0
		goto ai
	}
	aB = float64(4.294967296e+09)
	L = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), aB)), v)
	if base.F64_lt(L, float64(0)) != 0 {
		goto aj
	}
	aC = L
ak:
	ao = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aC))
ai:
	ap = ao
	goto ac
aj:
	aC = base.F64_add(L, aB)
	goto ak
n:
	if D == 1 {
		p = J
		goto al
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cq
	Fn1001(m, b+1568, b+432)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dM = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	p = dM
al:
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto am
	}
	ar = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
an:
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 1
	aH = base.F64_convert_i32_u(ar & 2048)
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = aH
	O = aH
	goto p
W:
	if E == 0 {
		goto o
	}
	cn = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = co
	dv = Fn2487(m, b+448)
	a = m.M
	if dv == 0 {
		goto o
	}
	goto n
am:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		aq = 0
		goto ao
	}
	aF = float64(4.294967296e+09)
	N = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), aF)), p)
	if base.F64_lt(N, float64(0)) != 0 {
		goto ap
	}
	aG = N
aq:
	aq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aG))
ao:
	ar = aq
	goto an
ap:
	aG = base.F64_add(N, aF)
	goto aq
m:
	cQ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cR
	Fn2612(m, b+1568, b+48, 87824, 1260368)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	cS = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cT
	Fn867(m, b+1568, l2, b+32, b+16)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto c
l:
	aQ = float64(0)
	if base.F64_gt(Q, aQ)|base.F64_lt(Q, aQ) != 1 {
		goto c
	}
	goto m
j:
	if D == 1 {
		q = J
		goto ar
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cN
	Fn1001(m, b+1568, b+80)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	dN = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	q = dN
ar:
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto as
	}
	at = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
at:
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 1
	aO = base.F64_convert_i32_u(at & 2048)
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = aO
	Q = aO
	goto l
C:
	if G == 0 {
		goto k
	}
	cK = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cL
	dE = Fn2487(m, b+96)
	a = m.M
	if dE == 0 {
		goto k
	}
	goto j
as:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		as = 0
		goto au
	}
	aM = float64(4.294967296e+09)
	P = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), aM)), q)
	if base.F64_lt(P, float64(0)) != 0 {
		goto av
	}
	aN = P
aw:
	as = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aN))
au:
	at = as
	goto at
av:
	aN = base.F64_add(P, aM)
	goto aw
D:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	goto E
}
func Fn912(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Y, cx, b, aU, d, e, f, c, aV, cy, cz, cA, cB, cC, cD, cE int32
	var aw, ag, cF, aW, I, ah, cG, cH, cI, ai, cJ, aj, aX, cK, cL, cM int32
	var ak, cN, al, aY, cO, cP, cQ, cR, aZ, cS, a0, a1, cT, a2, am, a3 int32
	var cU, a4, cV, cW, cX, cY, cZ, c0, c1, c2, a5, a6, c3, c4, a7, ax int32
	var ay, Z, a8, c5, c6, a9, c7, ba, c8, bb, bc, bd, c9, da, db, dc int32
	var dd, de, df, dg, dh, an, ao, di, k, dj, dk, dl, dm, ap, dn, aq int32
	var be, do, dp, az, x, J, bf, aA, dq, dr, ds, bg, dt, du, dv, dw int32
	var aa, dx, dy, dz, dA, n, bh, ar, bi, bj, aB, bk, K, q, bl, dB int32
	var dC, bm, dD, aC, L, y, dE, dF, dG, bn, dH, dI, dJ, dK, N, dL int32
	var bo, bp, g, dM, dN, dO, dP, ab, O, dQ, s, bq, br, dR, as, bs int32
	var dS, at, bt, P, r, j, bu, dT, dU, bv, dV, ac, dW, aD, Q, z int32
	var bw, aE, dX, dY, dZ, bx, d0, d1, d2, d3, l, ad, by, R, d4, d5 int32
	var i, bz, aF, d6, d7, d8, bA, d9, aG, S, A, bB, aH, ea, eb, ec int32
	var bC, ed, ee, ef, eg, ae, eh, aI, bD, bE, T, U, V, W, ei, ej int32
	var aJ, aK, aL, aM, ek, el, em, bF, bG, aN, bH, bI, en, aO, eo, ep int32
	var eq, er, es, et int32
	var h, eu, ev, bJ, ew, ex, ey, ez, eA, eB, eC, bK, eD, eE, eF, eG int64
	var t, bL, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, u, bM, eR, eS int64
	var eT, eU, eV, eW, eX, eY, eZ, e0, v, bN, e1, e2, e3, e4, e5, e6 int64
	var e7, e8, e9, fa, fb, fc, fd, aP, fe, bO, bP, bQ, X, bR, bS, ff int64
	var fg, fh, fi, bT, bU, fj, fk, fl, fm, bV, bW, fn, fo, fp, fq, fr int64
	var fs, ft, fu, fv, fw, bX, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG int64
	var fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW int64
	var fX, fY, fZ, w, bY, f0, f1, f2, B, f3, f4, f5, f6, f7, f8, f9 int64
	var ga, gb, gc, gd, ge, gf, gg, gh, gi, bZ, b0, gj, b1, gk, gl, gm int64
	var gn, gp, gq, gr, gs, gt, b2, b3, gu, gv, C, b4, b5, gw, b6, gx int64
	var au, b7, gy, gz, D, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK int64
	var gL, gM, gN, gO, gP, b8, b9, gQ, ca, gR, gS, gT, gU, gV, gW, gX int64
	var gY, gZ, g0, g1, g2, g3, cb, cc, g4, g5, cd, g6, g7, g8, g9, ha int64
	var E, ce, cf, hb, cg, hc, hd, he, av, hf, F, hg, hh, hi, hj, hk int64
	var hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, ch, ci, hw, cj, hx int64
	var hy, hz, hA, hB, hC, hD, ck, G, cl, cm, hE, hF, hG, hH, hI, hJ int64
	var hK, hL, hM, H, hN, aQ, cn, hO, hP, aR, hQ, hR, hS, hT, hU, hV int64
	var hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib int64
	var ic, id, ie, ig, ih, ii, ij, ik, il, im, in, co int64
	var cp, io, cq, ip, iq, ir, is, cr, it, iu, cs, iv, iw, ix, ct, iy float64
	var iz, o, iA, iB, iC, iD, iE, iF, af, iG, iH, iI, iJ, iK, cu, p float64
	var iL, iM, iN, cv, aS, iO, iP, cw, iQ, aT float64
	_, _, _, _, _, _, _, _ = cV, c4, c5, da, di, dy, dW, ei
	Y = 0
	cx = m.G0
	b = cx - 2912
	m.G0 = b
	aU = -1
	d = Y
	e = Y
	f = Y
	c = Y
	aV = Y
O:
	if aU == 1 {
		bd = aV
		goto w
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = h
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = h
	eu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = ev
	cz = *(*int32)(unsafe.Add(a, _consts[32]))
	if cz != 0 {
		cp = float64(57576)
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	cA = Fn1311(m)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cp = base.F64_convert_i32_u(cA)
P:
	bJ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bJ
	*(*float64)(unsafe.Add(a, uint32(b)+2488)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	ew = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bJ
	Fn1270(m, b+2504, b+1584, b+1568)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	io = *(*float64)(unsafe.Add(a, uint32(b)+2504))
	if base.F64_eq(io, float64(0)) != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	ez = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ez
	eA = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eC
	Fn1680(m, b+2472, b+1360, b+1344)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cq = *(*float64)(unsafe.Add(a, uint32(b)+2472))
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	if base.I32_wrap_i64(bK) != 0 {
		goto R
	}
	if base.I32_trunc_sat_f64_u(cq) == 0 {
		goto S
	}
R:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bK
	*(*float64)(unsafe.Add(a, uint32(l0))) = cq
e:
	m.G0 = b + 2912
	return
T:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	et = *(*int32)(unsafe.Add(a, uint32(b)+2684))
	if et != 2 {
		goto V
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(l0))) = in
	goto e
a:
	em = int32(m.ExcTag)
	il = int64(m.ExcVals[0])
	m.ExcPending = 0
	if em == 0 {
		goto W
	}
	m.ExcPending = 1
X:
	return
w:
	if bd != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	ft = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ft
	fu = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fw
	Fn1680(m, b+2200, b+976, b+960)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+2200))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = cs
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bX
	if base.I32_wrap_i64(bX) != 0 {
		goto Z
	}
	if base.I32_trunc_sat_f64_u(cs) == 0 {
		goto aa
	}
Z:
	da = 0
	db = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = db + -1
	iv = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*float64)(unsafe.Add(a, uint32(b)+2664)) = iv
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = fx
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = 2
	aJ = d
	aK = e
	aL = f
	aM = c
x:
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, _consts[35])) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, _consts[36])) = ii
	ek = *(*int32)(unsafe.Add(a, uint32(b)+2684))
	if ek != 1 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = aM
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ik
	Fn2499(m, b+240)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto T
Q:
	aP = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = aP
	fe = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = fe
	if aP == 0 {
		goto ab
	}
	if aP != 7 {
		goto y
	}
	iu = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.I32_trunc_sat_f64_u(iu) != 0 {
		goto y
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	bO = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bO
	bP = 4678164690465980416
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bP
	bQ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bQ
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = X
	Fn1374(m, b+2216, b+1552, b+1536, b+1520)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bR
	bS = 4679001418814717952
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bR
	fh = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fh
	fi = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fi
	Fn1142(m, b+2816, b+1504, b+1488, b+1472, 1512546099)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bT
	bU = 4679002518326345728
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bT
	fl = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fl
	fm = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fm
	Fn1142(m, b+2784, b+1456, b+1440, b+1424, -1892672149)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	bV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bV
	bW = 4679003617837973504
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bV
	fp = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fp
	fq = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fq
	Fn1142(m, b+2752, b+1408, b+1392, b+1376, -1535856657)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, _consts[36])) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, _consts[35])) = fs
y:
	c2 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[3]))
	a6 = a5 + 1
	*(*int32)(unsafe.Add(a, _consts[3])) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = c2
	c3 = *(*int32)(unsafe.Add(a, _consts[8]))
	if a5 < c3 {
		ba = a6
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	c4 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[3]))
	ax = *(*int32)(unsafe.Add(a, _consts[8]))
	if a7 <= ax {
		a8 = ax
		goto ac
	}
	ay = ax
ad:
	if ay != 0 {
		goto ae
	}
	Z = 8
af:
	if Z < a7 {
		ay = Z
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = Z
	a8 = Z
ac:
	c5 = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[9]))
	a9 = Fn906(m, c6, a8*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[9])) = a9
	if a9 != 0 {
		goto ag
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	eD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = eE
	Fn2612(m, b+2720, b+1328, 320, 1050552)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	ag = Fn2481(m, aw, 72)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	aW = 0
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = I + ag
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ag + 16
	*(*int32)(unsafe.Add(a, uint32(ah))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eG
	Fn2575(m, ag, aW, b+1312)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = 1
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = t
	bL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2408)) = base.F64_convert_i32_u(ag)
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = t
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bL
	Fn1066(m, b+2456, b+1296, b+1280, b+1264, b+1248)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	eK = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2464)))
	ip = *(*float64)(unsafe.Add(a, uint32(b)+2456))
	eL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eM
	Fn2612(m, b+2392, b+1232, 344, 1050624)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	ai = Fn2481(m, aw, 72)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	aj = I + ai
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ai + 16
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(aj))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eQ
	Fn2575(m, ai, aX, b+1216)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = 1
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = u
	bM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2328)) = base.F64_convert_i32_u(ai)
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = u
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bM
	Fn1066(m, b+2376, b+1200, b+1184, b+1168, b+1152)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	eU = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2384)))
	iq = *(*float64)(unsafe.Add(a, uint32(b)+2376))
	eV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eW
	Fn2612(m, b+2312, b+1136, 64208, 1050696)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	ak = Fn2481(m, aw, 72)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	al = I + ak
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = ak + 16
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(al))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = e0
	Fn2575(m, ak, aY, b+1120)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = 1
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = v
	bN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2248)) = base.F64_convert_i32_u(ak)
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = v
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bN
	Fn1066(m, b+2296, b+1104, b+1088, b+1072, b+1056)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+2304))
	ir = *(*float64)(unsafe.Add(a, uint32(b)+2296))
	cR = 4
	aZ = I + base.I32_trunc_sat_f64_u(ip)
	cS = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, _consts[43])) = cS
	if eK == 195 {
		goto ah
	}
	a0 = 5
ai:
	*(*int32)(unsafe.Add(a, _consts[44])) = a0
	a1 = I + base.I32_trunc_sat_f64_u(iq)
	cT = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, _consts[45])) = cT
	if eU == 195 {
		goto aj
	}
	a2 = 5
ak:
	*(*int32)(unsafe.Add(a, _consts[46])) = a2
	am = 4
	*(*float64)(unsafe.Add(a, _consts[47])) = base.F64_convert_i32_u(aZ + am)
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(a1 + am)
	a3 = I + base.I32_trunc_sat_f64_u(ir)
	*(*float64)(unsafe.Add(a, _consts[49])) = base.F64_convert_i32_u(a3 + am)
	cU = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, _consts[50])) = cU
	if cQ == 195 {
		goto al
	}
	a4 = 5
am:
	*(*int32)(unsafe.Add(a, _consts[51])) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	cV = 0
	is = *(*float64)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	m.Host.Op(m, base.I32_trunc_sat_f64_u(is), int32(3))
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	cr = *(*float64)(unsafe.Add(a, _consts[47]))
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = cr
	it = *(*float64)(unsafe.Add(a, _consts[53]))
	e4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = e5
	Fn2629(m, base.I32_trunc_sat_f64_u(cr), b+1040, base.I32_trunc_sat_f64_u(it))
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	e6 = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = e6
	e7 = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	e9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = e8
	Fn1687(m, b+2232, b+1024, b+1008, b+992)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fd
	goto e
ah:
	a0 = cR
	goto ai
aj:
	a2 = 4
	goto ak
al:
	a4 = am
	goto am
z:
	c8 = *(*int32)(unsafe.Add(a, _consts[9]))
	bb = c8 + ba*164 + -164
	bc = b + 1604
	if bc == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc
	bd = 0
	goto w
ag:
	c7 = *(*int32)(unsafe.Add(a, _consts[3]))
	ba = c7
	goto z
ae:
	Z = ay << 1
	goto af
an:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ei = 0
	ej = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = ej + -1
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = ig
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = 2
	aJ = T
	aK = U
	aL = V
	aM = W
	goto x
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	gu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gv
	Fn1582(m, b+2736, b+848)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	iE = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	bh = base.I32_trunc_sat_f64_u(iE)
	ar = n + bh
	bi = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bi < 1 {
		g = f
		goto ap
	}
	iF = *(*float64)(unsafe.Add(a, uint32(l1)))
	bj = base.I32_trunc_sat_f64_u(iF)
	aB = n + bj
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = 0
	q = f
	bl = bi
aq:
	if uint32(bl) <= uint32(K) {
		goto f
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if uint32(dB) <= uint32(K) {
		goto f
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	C = *(*int64)(unsafe.Add(a, uint32(n+dC+K<<3)))
	if C == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(C) {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = C
g:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = b5
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = gw
	if base.I32_wrap_i64(b5) != 0 {
		goto as
	}
	b6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = b6
	*(*float64)(unsafe.Add(a, uint32(b)+1992)) = base.F64_convert_i32_u(bh)
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b6
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gx
	Fn1583(m, b+2616, b+832, K)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
as:
	au = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = au
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = b7
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = au
	if bk != 72 {
		goto at
	}
	if au != 1 {
		goto h
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+2616))
	if base.F64_gt(af, float64(-1)) == 0 {
		goto A
	}
	if base.F64_lt(af, float64(4.294967296e+09)) == 0 {
		goto A
	}
	L = q
	y = base.I32_trunc_sat_f64_u(af)
au:
	if 2147483646 < uint32(y) {
		goto B
	}
	if base.F64_ne(af, base.F64_convert_i32_u(y)) != 0 {
		goto B
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aB)))
	if uint32(dE) <= uint32(y) {
		goto i
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if uint32(dF) <= uint32(y) {
		goto i
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	D = *(*int64)(unsafe.Add(a, uint32(n+dG+y<<3)))
	if D == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(D) {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = D
j:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = b9
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = gQ
	if base.I32_wrap_i64(b9) != 0 {
		goto aw
	}
	ca = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ca
	*(*float64)(unsafe.Add(a, uint32(b)+1944)) = base.F64_convert_i32_u(bj)
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ca
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gR
	Fn1583(m, b+1960, b+720, y)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = gT
aw:
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = gV
	N = L
k:
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = g1
	Fn913(m, b+1896, b+704, b+688, b+672)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	bo = K + 1
	bp = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bo < bp {
		K = bo
		q = N
		bl = bp
		goto aq
	}
	g = N
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	g2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = g3
	Fn1251(m, b+2520, b+656)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	dN = Fn1328(m)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)+2528))
	if dP != 7 {
		goto ax
	}
	iG = *(*float64)(unsafe.Add(a, uint32(b)+2520))
	if dN == base.I32_trunc_sat_f64_u(iG) {
		T = d
		U = e
		V = g
		W = c
		goto b
	}
ax:
	cb = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cb
	cc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cb
	ab = b + 640
	O = b + 624
	dQ = m.G0
	s = dQ - 32
	m.G0 = s
	cd = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	if cd != 1 {
		goto ay
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(O)+8))
	iH = *(*float64)(unsafe.Add(a, uint32(ab)))
	iI = *(*float64)(unsafe.Add(a, uint32(O)))
	as = base.B2i32(g6 == 1) & base.F64_eq(iH, iI)
l:
	m.G0 = s + 32
	if as != 0 {
		T = d
		U = e
		V = g
		W = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	bs = Fn2581(m, 64224)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = 72
	cu = base.F64_convert_i32_u(bs)
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = cu
	at = n + bs
	bt = *(*int32)(unsafe.Add(a, uint32(at)))
	if bt < 1 {
		T = d
		U = e
		V = g
		W = c
		goto b
	}
	P = 0
	r = d
	j = e
	bu = bt
az:
	if uint32(bu) <= uint32(P) {
		goto m
	}
	dT = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if uint32(dT) <= uint32(P) {
		goto m
	}
	dU = *(*int32)(unsafe.Add(a, uint32(at)+4))
	E = *(*int64)(unsafe.Add(a, uint32(n+dU+P<<3)))
	if E == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(E) {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = E
n:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = cf
	hb = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = hb
	if base.I32_wrap_i64(cf) != 0 {
		goto aB
	}
	cg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cg
	*(*float64)(unsafe.Add(a, uint32(b)+1832)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cg
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hc
	Fn1583(m, b+1848, b+608, P)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = he
aB:
	av = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = av
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = hf
	p = *(*float64)(unsafe.Add(a, uint32(b)+2616))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dW = base.B2i32(ac != 72)
	if ac != 72 {
		goto aC
	}
	if av != 1 {
		goto o
	}
	if base.F64_gt(p, float64(-1)) == 0 {
		goto C
	}
	if base.F64_lt(p, float64(4.294967296e+09)) == 0 {
		goto C
	}
	Q = r
	z = base.I32_trunc_sat_f64_u(p)
aD:
	if 2147483646 < uint32(z) {
		goto D
	}
	if base.F64_ne(p, base.F64_convert_i32_u(z)) != 0 {
		goto D
	}
	iL = *(*float64)(unsafe.Add(a, uint32(l1)))
	bw = base.I32_trunc_sat_f64_u(iL)
	aE = n + bw
	dX = *(*int32)(unsafe.Add(a, uint32(aE)))
	if uint32(dX) <= uint32(z) {
		goto p
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if uint32(dY) <= uint32(z) {
		goto p
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	F = *(*int64)(unsafe.Add(a, uint32(n+dZ+z<<3)))
	if F == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(F) {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = F
q:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = ci
	hw = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = hw
	if base.I32_wrap_i64(ci) != 0 {
		goto aF
	}
	cj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1784)) = base.F64_convert_i32_u(bw)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cj
	hx = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hx
	Fn1583(m, b+1800, b+496, z)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = hz
aF:
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hB
	l = Q
	ad = 1
r:
	by = *(*int32)(unsafe.Add(a, uint32(b)+2608))
	if by != 33 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hD
	R = b + 1736
	d4 = 0
	d5 = m.G0
	i = d5 - 48
	m.G0 = i
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	iM = *(*float64)(unsafe.Add(a, uint32(b+480)))
	aF = bz + base.I32_trunc_sat_f64_u(iM)
	d6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if d6 == d4 {
		goto aH
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if d7 != 0 {
		goto aI
	}
aH:
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = ck
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = ck
c:
	cm = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cm
	hE = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = hE
	bA = base.I32_wrap_i64(cm)
	if bA == 33 {
		goto aJ
	}
	if bA != 6 {
		goto aK
	}
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(R))) = 4665034322607079424
E:
	m.G0 = i + 48
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	hH = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hI
	d9 = Fn2593(m, b+464, 64280, 8)
	a = m.M
	aS = base.F64_convert_i32_s(d9)
aL:
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2584)) = aS
	if base.F64_eq(aS, float64(0)) != 0 {
		aI = j
		goto aM
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hM
	if ac != 72 {
		goto aN
	}
	if ad == 0 {
		goto F
	}
	if base.F64_gt(p, float64(-1)) == 0 {
		goto G
	}
	if base.F64_lt(p, float64(4.294967296e+09)) == 0 {
		goto G
	}
	S = j
	A = base.I32_trunc_sat_f64_u(p)
aO:
	if 2147483646 < uint32(A) {
		goto H
	}
	if base.F64_ne(p, base.F64_convert_i32_u(A)) != 0 {
		goto H
	}
	iO = *(*float64)(unsafe.Add(a, uint32(l1)))
	bB = base.I32_trunc_sat_f64_u(iO)
	aH = n + bB
	ea = *(*int32)(unsafe.Add(a, uint32(aH)))
	if uint32(ea) <= uint32(A) {
		goto d
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if uint32(eb) <= uint32(A) {
		goto d
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	H = *(*int64)(unsafe.Add(a, uint32(n+ec+A<<3)))
	if H == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(H) {
		goto aP
	}
	aT = base.F64_reinterpret_i64(H)
	aR = 1
I:
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+2536)) = aT
	ae = S
s:
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = id
	Fn913(m, b+1624, b+336, b+320, b+304)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	aI = ae
aM:
	bD = P + 1
	bE = *(*int32)(unsafe.Add(a, uint32(at)))
	if bD < bE {
		P = bD
		r = l
		j = aI
		bu = bE
		goto az
	}
	T = l
	U = aI
	V = g
	W = c
	goto b
Y:
	dy = 0
	dz = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = dz + -1
	b2 = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = b2
	b3 = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = 1
	aJ = d
	aK = e
	aL = f
	aM = c
	goto x
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	fy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fz
	Fn1165(m, b+2184, b+944)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	iw = *(*float64)(unsafe.Add(a, uint32(b)+2184))
	if base.F64_eq(iw, float64(0)) != 0 {
		goto aQ
	}
	fA = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = fA
	fB = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = fB
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	ix = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	dd = 0
	m.Host.Op(m, base.I32_trunc_sat_f64_u(ix), dd)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	ct = *(*float64)(unsafe.Add(a, _consts[47]))
	*(*float64)(unsafe.Add(a, uint32(b)+2632)) = ct
	iy = *(*float64)(unsafe.Add(a, _consts[53]))
	fE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fF
	Fn2629(m, base.I32_trunc_sat_f64_u(ct), b+928, base.I32_trunc_sat_f64_u(iy))
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	fG = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fG
	fH = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	fJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fI
	Fn1687(m, b+2168, b+912, b+896, b+880)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	fM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fN
	Fn1165(m, b+2152, b+864)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	iz = *(*float64)(unsafe.Add(a, uint32(b)+2152))
	if base.F64_eq(iz, float64(0)) != 0 {
		goto ao
	}
	dh = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	di = base.B2i32(ao != 72)
	o = float64(0)
	k = c
aS:
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = o
	if ao != 72 {
		goto aT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = 1
	iA = *(*float64)(unsafe.Add(a, uint32(l1)))
	dj = *(*int32)(unsafe.Add(a, uint32(an+base.I32_trunc_sat_f64_u(iA))))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = base.F64_convert_i32_u(dj)
aU:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	if fQ != 1 {
		goto J
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	if fR != 1 {
		goto J
	}
	iB = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	iC = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	if base.F64_lt(iB, iC) != 0 {
		goto K
	}
	T = d
	U = e
	V = f
	W = k
	goto b
aQ:
	fC = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = fC
	fD = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = fD
	goto aR
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = k
	fO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fP
	Fn1690(m, b+2720, b+288)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto aU
K:
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2600)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = k
	ap = Fn2481(m, dh, 72)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	aq = an + ap
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ap + 16
	be = 0
	*(*int32)(unsafe.Add(a, uint32(aq))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = k
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fZ
	Fn2575(m, ap, be, b+224)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = 1
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = w
	bY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2104)) = base.F64_convert_i32_u(ap)
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bY
	Fn1066(m, b+2584, b+208, b+192, b+176, b+160)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2568)) = o
	if ao != 72 {
		goto aV
	}
	if base.F64_gt(o, float64(-1)) == 0 {
		goto L
	}
	if base.F64_lt(o, float64(4.294967296e+09)) == 0 {
		goto L
	}
	x = base.I32_trunc_sat_f64_u(o)
	J = k
aW:
	if 2147483646 < uint32(x) {
		goto M
	}
	if base.F64_ne(o, base.F64_convert_i32_u(x)) != 0 {
		goto M
	}
	iD = *(*float64)(unsafe.Add(a, uint32(l1)))
	bf = base.I32_trunc_sat_f64_u(iD)
	aA = an + bf
	dq = *(*int32)(unsafe.Add(a, uint32(aA)))
	if uint32(dq) <= uint32(x) {
		goto t
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if uint32(dr) <= uint32(x) {
		goto t
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	B = *(*int64)(unsafe.Add(a, uint32(an+ds+x<<3)))
	if B == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(B) {
		goto aX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = B
u:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = b0
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = gj
	if base.I32_wrap_i64(b0) != 0 {
		goto aY
	}
	b1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+2072)) = base.F64_convert_i32_u(bf)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b1
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gk
	Fn1583(m, b+2536, b+48, x)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
aY:
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = gm
	aa = J
v:
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = aa
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b))) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gt
	Fn913(m, b+2024, b+32, b+16, b)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	o = base.F64_add(o, float64(1))
	k = aa
	goto aS
J:
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = k
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fV
	dl = Fn2606(m, b+272, b+256)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl != -1 {
		T = d
		U = e
		V = f
		W = k
		goto b
	}
	goto K
t:
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bZ
	goto u
aV:
	if ao&-129 != 67 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = k
	f7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ga
	Fn1086(m, b+2056, b+112, b+96)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = gc
	aa = k
	goto v
L:
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = k
	if base.F64_gt(o, float64(0)) != 0 {
		goto a0
	}
	az = 0
a1:
	x = az
	J = az
	goto aW
a0:
	az = -1
	goto a1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = J
	f3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f6
	Fn1683(m, b+2552, b+80, b+64)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	aa = J
	goto v
aX:
	if B&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+2904)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+2908)) = J
		bg = b + 2088
		*(*int64)(unsafe.Add(a, uint32(bg)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bg))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2088)) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto u
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = k
	gd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gg
	Fn1683(m, b+2040, b+144, b+128)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = gi
	aa = k
	goto v
f:
	b4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = b4
	goto g
ar:
	if C&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+2904)) = q
		*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
		bm = b + 2008
		*(*int64)(unsafe.Add(a, uint32(bm)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bm))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2008)) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto g
i:
	b8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = b8
	goto j
h:
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	gK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gN
	Fn1683(m, b+1912, b+784, b+768)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = gP
	N = q
	goto k
at:
	if bk&-129 != 67 {
		goto h
	}
	if au != 1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	gE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gH
	Fn1086(m, b+1928, b+816, b+800)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = gJ
	N = q
	goto k
A:
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	if base.F64_gt(af, float64(0)) != 0 {
		goto a2
	}
	aC = 0
a3:
	L = aC
	y = aC
	goto au
a2:
	aC = -1
	goto a3
B:
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	gA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gD
	Fn1683(m, b+2568, b+752, b+736)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	N = L
	goto k
av:
	if D&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+2900)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+2896)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+2904)) = L
		*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
		bn = b + 1976
		*(*int64)(unsafe.Add(a, uint32(bn)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bn))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1976)) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto j
ay:
	bq = *(*int32)(unsafe.Add(a, uint32(O)+8))
	br = base.I32_wrap_i64(cd)
	if br&-129 != 67 {
		goto a4
	}
	if bq&-129 == 67 {
		g7 = *(*int64)(unsafe.Add(a, uint32(ab)+8))
		*(*int64)(unsafe.Add(a, uint32(s)+24)) = g7
		g8 = *(*int64)(unsafe.Add(a, uint32(ab)))
		*(*int64)(unsafe.Add(a, uint32(s)+16)) = g8
		g9 = *(*int64)(unsafe.Add(a, uint32(O)))
		*(*int64)(unsafe.Add(a, uint32(s))) = g9
		ha = *(*int64)(unsafe.Add(a, uint32(O)+8))
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = ha
		dR = Fn2594(m, s+16, s)
		a = m.M
		as = dR
		goto l
	}
a4:
	if br != bq {
		as = 0
		goto l
	}
	iJ = *(*float64)(unsafe.Add(a, uint32(ab)))
	iK = *(*float64)(unsafe.Add(a, uint32(O)))
	as = base.B2i32(base.I32_trunc_sat_f64_u(iJ) == base.I32_trunc_sat_f64_u(iK))
	goto l
m:
	ce = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ce
	goto n
aA:
	if E&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+2900)) = r
		*(*int32)(unsafe.Add(a, uint32(b)+2896)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+2904)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
		bv = b + 1864
		*(*int64)(unsafe.Add(a, uint32(bv)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bv))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(E)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1864)) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto n
p:
	ch = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ch
	goto q
o:
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	hq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ht
	Fn1683(m, b+1752, b+560, b+544)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hv
	l = r
	ad = base.B2i32(av == 1)
	goto r
aC:
	if ac&-129 != 67 {
		goto o
	}
	if av != 1 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	hk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hn
	Fn1086(m, b+1768, b+592, b+576)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hp
	l = r
	ad = 1
	goto r
C:
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	if base.F64_gt(p, float64(0)) != 0 {
		goto a5
	}
	aD = 0
a6:
	Q = aD
	z = aD
	goto aD
a5:
	aD = -1
	goto a6
D:
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	hg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hj
	Fn1683(m, b+2600, b+528, b+512)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	l = Q
	ad = 1
	goto r
aE:
	if F&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+2900)) = Q
		*(*int32)(unsafe.Add(a, uint32(b)+2896)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+2904)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
		bx = b + 1816
		*(*int64)(unsafe.Add(a, uint32(bx)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bx))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(F)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto q
aG:
	if by == 6 {
		goto a7
	}
	cv = float64(0)
a8:
	aS = cv
	goto aL
aI:
	d8 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	G = *(*int64)(unsafe.Add(a, uint32(bz+d8)))
	if G == 0 {
		cl = 0
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = cl
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = cl
		goto c
	}
	if !(18444492273895866367 < uint64(G)) {
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = G
		goto c
	}
	if G&4398046511104 != 0 {
		Fn2482(m, i+32, G)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto c
aK:
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(R))) = 4665051914793123840
	goto E
aJ:
	hF = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = hG
	Fn1283(m, i+32, i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 195
	iN = *(*float64)(unsafe.Add(a, uint32(i)+32))
	*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(iN))
	goto E
a7:
	cv = float64(1)
	goto a8
F:
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	h2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h5
	Fn1683(m, b+1640, b+416, b+400)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = h7
	ae = j
	goto s
aN:
	if base.B2i32(ac&-129 == 67)&ad != 1 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	hW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hZ
	Fn1086(m, b+1656, b+448, b+432)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = h1
	ae = j
	goto s
G:
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	if base.F64_gt(p, float64(0)) != 0 {
		goto a9
	}
	aG = 0
ba:
	S = aG
	A = aG
	goto aO
a9:
	aG = -1
	goto ba
H:
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	hQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hT
	Fn1683(m, b+1672, b+384, b+368)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	hU = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = hV
	ae = S
	goto s
d:
	cn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1688)) = base.F64_convert_i32_u(bB)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cn
	hO = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hO
	Fn1583(m, b+1704, b+352, A)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	hP = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	iQ = *(*float64)(unsafe.Add(a, uint32(b)+1704))
	aT = iQ
	aR = hP
	goto I
aP:
	if H&4398046511104 == 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2896)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = c
	bC = b + 1720
	*(*int64)(unsafe.Add(a, uint32(bC)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bC))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(H)), float64(2.251799813685248e+15))
	hN = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	iP = *(*float64)(unsafe.Add(a, uint32(b)+1720))
	cw = iP
	aQ = hN
bc:
	if base.I32_wrap_i64(aQ) != 0 {
		aT = cw
		aR = aQ
		goto I
	}
	goto d
bb:
	cw = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	aQ = int64(uint64(H)>>43) & 255
	goto bc
W:
	bF = int32(il)
	m.G0 = b
	bG = *(*int32)(unsafe.Add(a, uint32(bF+4)))
	aN = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = b + 1604
	bI = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if bI == 0 {
		goto N
	}
	if bH == 0 {
		goto N
	}
	en = *(*int32)(unsafe.Add(a, uint32(aN)))
	if en == bH {
		goto bd
	}
	aO = 0
be:
	if aO != 0 {
		eo = *(*int32)(unsafe.Add(a, uint32(b)+2908))
		ep = *(*int32)(unsafe.Add(a, uint32(b)+2904))
		eq = *(*int32)(unsafe.Add(a, uint32(b)+2900))
		er = *(*int32)(unsafe.Add(a, uint32(b)+2896))
		aU = aO
		d = eq
		e = er
		f = ep
		c = eo
		aV = bG
		goto O
	}
	Fn20(m, aN, bG)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	aO = bI
	goto be
V:
	co = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = co
	*(*int64)(unsafe.Add(a, uint32(l0))) = co
	goto e
}
func Fn913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, n, c, o, p, d, q, r int32
	var s, t, u, v, e, f, w, x, g, h, i int64
	var y, z, A float64
	_ = l
	j = m.G0
	b = j - 112
	m.G0 = b
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	Fn914(m, b+96, b+48)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l3))) = v
	l = 0
	*(*int64)(unsafe.Add(a, _consts[44])) = 6
	y = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, _consts[47])) = y
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = n + base.I32_trunc_sat_f64_u(z)
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 195 {
		goto b
	}
	d = 5
c:
	*(*int32)(unsafe.Add(a, _consts[46])) = d
	*(*int32)(unsafe.Add(a, _consts[45])) = o
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(c + 4)
	e = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	Fn915(m, b+96, b+32, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, _consts[58]))
	m.Host.Op(m, base.I32_trunc_sat_f64_u(A), int32(3))
	a = m.M
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn916(m, b+96, b)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		i = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(l0))) = i
		m.G0 = b + 112
		return
	}
a:
	return
b:
	d = 4
	goto c
}
func Fn914(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, o, Q, R, p, d, q, r, S, T, U, V, W, s, t, X int64
	var Y, Z, aa, ab, ac, ad, ae, u, af, ag, ah, ai, v, w, x, y int64
	var aj, ak, al, am, z, A, an, ao, ap, aq, ar, as int64
	var at, b, j, f, au, av, c, B, k, aw, ax, ay, C, az, D, E int32
	var aA, aB, aC, aD, F, aE, G, H, l, g, aF, aG, aH, aI, h, aJ int32
	var aK, i, I, J, K, aL, aM, aN int32
	var aO, aP, aQ, n, L, N, O, P float64
	e = 0
	at = m.G0
	b = at - 384
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	o = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if o != 7 {
		goto g
	}
	aO = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aO) == 0 {
		goto a
	}
g:
	j = base.I32_wrap_i64(o)
	if j != 33 {
		goto h
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = R
	f = b + 320
	au = 0
	av = m.G0
	c = av - 48
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = *(*float64)(unsafe.Add(a, uint32(b+224)))
	k = B + base.I32_trunc_sat_f64_u(aP)
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if aw == au {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ax != 0 {
		goto j
	}
i:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = p
c:
	r = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	S = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = S
	C = base.I32_wrap_i64(r)
	if C == 33 {
		goto k
	}
	if C != 6 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665034322607079424
e:
	m.G0 = c + 48
	V = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
	az = Fn2593(m, b+208, 7576, 6)
	a = m.M
	n = base.F64_convert_i32_s(az)
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = n
	if base.F64_eq(n, float64(0)) != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = *(*int64)(unsafe.Add(a, _consts[59]))
	N = *(*float64)(unsafe.Add(a, _consts[60]))
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if t != 1 {
		goto n
	}
	if s != 1 {
		goto d
	}
	if base.F64_eq(L, N) != 0 {
		goto a
	}
d:
	ab = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	ac = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	Fn1686(m, b+304, b+160, b+144)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(u+-1) {
		goto o
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+304))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto a
	}
f:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	Fn912(m, b+368, b+112)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	F = b + 352
	aE = 2
	G = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[20]))))
	l = G * 12
	g = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[21])))
	aF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[22])))
	if uint32(aF) <= uint32(g) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[21]))) = g + H
	aG = *(*int32)(unsafe.Add(a, _consts[23]))
	aH = 7
	*(*uint8)(unsafe.Add(a, uint32(aG+int32(uint32(g)>>4)))) = uint8(aH)
	h = g
q:
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_convert_i32_u(h)
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	i = aK + h
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(aE)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aJ)
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 65536
	I = h + 16
	J = 2147483647
	if uint32(I) < uint32(J) {
		goto r
	}
	K = J
s:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = K
	v = 6
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = v
	w = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	y = 4682994845046800384
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	Fn1139(m, b+288, b+96, b+80, 132808088)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	Fn1148(m, b+256, b+64, b+48)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	z = 4682994845046800384
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = z
	A = 6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	an = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	Fn1714(m, l0, b+32, b+16, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
t:
	m.G0 = b + 384
	return
a:
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	goto t
h:
	n = base.F64_convert_i32_u(base.B2i32(2 < uint32(j&-5)) & base.B2i32(j&-129 != 67))
	goto m
j:
	ay = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = *(*int64)(unsafe.Add(a, uint32(B+ay)))
	if d == 0 {
		q = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = q
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
		goto c
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		Fn2482(m, c+32, d)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
l:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665051914793123840
	goto e
k:
	T = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = T
	U = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = U
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	aQ = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aQ))
	goto e
n:
	D = base.I32_wrap_i64(s)
	E = base.I32_wrap_i64(t)
	if E&-129 != 67 {
		goto u
	}
	if D&-129 == 67 {
		goto v
	}
u:
	if E != D {
		goto d
	}
	if base.I32_trunc_sat_f64_u(L) != base.I32_trunc_sat_f64_u(N) {
		goto d
	}
	goto a
v:
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Y
	Z = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Z
	aa = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aa
	aA = Fn2594(m, b+192, b+176)
	a = m.M
	if aA != 0 {
		goto a
	}
	goto d
b:
	return
o:
	if u == 0 {
		goto f
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	aC = Fn2487(m, b+128)
	a = m.M
	if aC != 0 {
		goto a
	}
	goto f
p:
	aI = Fn2503(m, H, 7)
	a = m.M
	h = aI
	goto q
r:
	K = I
	goto s
}
func Fn2482(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l1)), float64(2.251799813685248e+15))
	return
}
